package features

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

type benchmarkCorpusFile struct {
	Cases []benchmarkCaseRow `json:"cases"`
}

type benchmarkCaseRow struct {
	ID               string `json:"id"`
	Stratum          string `json:"stratum"`
	Family           string `json:"family"`
	Source           string `json:"source"`
	SourceKind       string `json:"source_kind"`
	Verbatim         bool   `json:"verbatim"`
	Rating           int    `json:"rating"`
	ExpectedDiagrams int    `json:"expected_diagrams"`
	PairedWith       string `json:"paired_with,omitempty"`
	Markdown         string `json:"markdown"`
}

type benchmarkEvalResult struct {
	Row      benchmarkCaseRow
	Diagrams int
	Status   string
	Value    float64
	Score    float64
	RawScore float64
	CF       int
	ST       int
	EI       int
}

func TestDiagrammableBenchmarkHardGatesAndCalibration(t *testing.T) {
	sidecarPython := strings.TrimSpace(os.Getenv("SESAME_SIDECAR_PYTHON"))
	if sidecarPython == "" {
		t.Skip("SESAME_SIDECAR_PYTHON is not set; skipping sidecar-backed benchmark gate")
	}

	raw, err := os.ReadFile(filepath.Join("..", "testdata", "diagrammable_benchmark.json"))
	if err != nil {
		t.Fatalf("read benchmark corpus: %v", err)
	}
	var corpus benchmarkCorpusFile
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatalf("unmarshal benchmark corpus: %v", err)
	}
	if len(corpus.Cases) < 48 {
		t.Fatalf("expected >= 48 benchmark cases, got %d", len(corpus.Cases))
	}

	workDir := t.TempDir()
	configDir := filepath.Join(workDir, "config")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatalf("mkdir config: %v", err)
	}

	results := make([]benchmarkEvalResult, 0, len(corpus.Cases))
	byID := make(map[string]benchmarkEvalResult, len(corpus.Cases))

	for _, row := range corpus.Cases {
		mdPath := filepath.Join(workDir, row.ID+".md")
		if err := os.WriteFile(mdPath, []byte(row.Markdown+"\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", row.ID, err)
		}
		cmd := exec.Command(binary, "cogload", "--json", mdPath)
		cmd.Dir = workDir
		cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+configDir)
		// Parse stdout alone: stderr carries telemetry exporter errors (under
		// mise the OTLP endpoint is set with no collector), and a line written
		// before the JSON hides the whole document from gjson.
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: cogload --json failed: %v\nstdout: %s\nstderr: %s", row.ID, err, out, stderr.String())
		}
		doc := gjson.GetBytes(out, "document")
		dp := doc.Get("diagrammable_prose")
		status := dp.Get("status").String()
		if status != "ok" {
			t.Fatalf("%s: diagrammable_prose.status = %q (reason=%q), want \"ok\"", row.ID, status, dp.Get("reason").String())
		}
		res := benchmarkEvalResult{
			Row:      row,
			Diagrams: int(doc.Get("diagrams").Int()),
			Status:   status,
			Value:    dp.Get("value").Float(),
			Score:    dp.Get("score").Float(),
			RawScore: dp.Get("raw_score").Float(),
			CF:       int(dp.Get("control_flow_units").Int()),
			ST:       int(dp.Get("state_transition_units").Int()),
			EI:       int(dp.Get("entity_interaction_units").Int()),
		}
		results = append(results, res)
		byID[row.ID] = res
	}

	// Hard CI Gate #1: 100% exact match on expected_diagrams across all 48 cases.
	for _, r := range results {
		if r.Diagrams != r.Row.ExpectedDiagrams {
			t.Errorf("Hard Gate #1 FAIL %s (%s): diagrams = %d, want %d",
				r.Row.ID, r.Row.Stratum, r.Diagrams, r.Row.ExpectedDiagrams)
		}
	}

	// Hard CI Gate #2: 100% pass on paired perturbation invariants.
	for _, r := range results {
		if r.Row.PairedWith == "" {
			continue
		}
		base, ok := byID[r.Row.PairedWith]
		if !ok {
			t.Errorf("Hard Gate #2 FAIL %s: paired_with %q not found", r.Row.ID, r.Row.PairedWith)
			continue
		}
		if base.Value <= 0 {
			t.Errorf("Hard Gate #2 FAIL %s: base partner %s has value=%.4f, want > 0", r.Row.ID, base.Row.ID, base.Value)
			continue
		}
		switch r.Row.Stratum {
		case "B_already_diagrammed":
			want := base.Value * 0.5
			if math.Abs(r.Value-want) > 1e-6 || !(r.Value < base.Value) {
				t.Errorf("Hard Gate #2 FAIL %s (paired with %s): B value=%.6f, want 0.5 * %.6f = %.6f",
					r.Row.ID, base.Row.ID, r.Value, base.Value, want)
			}
		case "E_negative_or_cli_trap":
			if r.Diagrams != 0 {
				t.Errorf("Hard Gate #2 FAIL %s: paired trap diagrams=%d, want 0", r.Row.ID, r.Diagrams)
			}
			if math.Abs(r.Value-base.Value) > 1e-6 {
				t.Errorf("Hard Gate #2 FAIL %s (paired with %s): E trap value=%.6f, want 1.0 * %.6f",
					r.Row.ID, base.Row.ID, r.Value, base.Value)
			}
		}
	}

	// Provisional Calibration Targets (spec §6.2–§6.3): report separately for real_repo vs synthetic (do NOT hard-fail CI).
	reportSubset := func(label string, subset []benchmarkEvalResult) {
		if len(subset) == 0 {
			return
		}
		ratings := make([]float64, len(subset))
		values := make([]float64, len(subset))
		var posVals, negVals []float64
		for i, r := range subset {
			ratings[i] = float64(r.Row.Rating)
			values[i] = r.Value
			if r.Row.Stratum == "A_positive" {
				posVals = append(posVals, r.Value)
			}
			if r.Row.Rating == 0 {
				negVals = append(negVals, r.Value)
			}
		}
		rho := spearmanRho(ratings, values)
		auc := rocAUC(posVals, negVals)
		medA := median(posVals)
		perStratum := map[string][2]int{} // [fp, total]
		for _, r := range subset {
			if r.Row.Rating == 0 {
				st := perStratum[r.Row.Stratum]
				st[1]++
				if len(posVals) > 0 && r.Value >= medA {
					st[0]++
				}
				perStratum[r.Row.Stratum] = st
			}
		}
		fpCount := 0
		for _, v := range negVals {
			if len(posVals) > 0 && v >= medA {
				fpCount++
			}
		}
		fpRate := 0.0
		if len(negVals) > 0 {
			fpRate = float64(fpCount) / float64(len(negVals)) * 100
		}
		stratumSummary := make([]string, 0, 3)
		for _, stratum := range []string{"C_table_worthy", "D_linear_list", "E_negative_or_cli_trap"} {
			st := perStratum[stratum]
			if st[1] == 0 {
				continue
			}
			pct := float64(st[0]) / float64(st[1]) * 100
			stratumSummary = append(stratumSummary, fmt.Sprintf("%s=%d/%d (%.1f%%)", stratum, st[0], st[1], pct))
		}
		t.Logf("Calibration [%s n=%d]: Spearman rho=%.3f (target>=0.75), ROC-AUC=%.3f (target>=0.90), rating-0 FP>=median(A)=%d/%d (%.1f%%, target<=10%%, median(A)=%.2f) [%s]",
			label, len(subset), rho, auc, fpCount, len(negVals), fpRate, medA, strings.Join(stratumSummary, ", "))
	}

	var realSubset, synthSubset []benchmarkEvalResult
	protoNegZero, protoNegTotal := 0, 0
	for _, r := range results {
		if r.Row.SourceKind == "real_repo" {
			realSubset = append(realSubset, r)
		} else {
			synthSubset = append(synthSubset, r)
		}
		if r.Row.Rating == 0 && r.Row.ID >= "dp-20" && r.Row.ID <= "dp-36" {
			protoNegTotal++
			if r.Value == 0 {
				protoNegZero++
			} else {
				t.Logf("Prototype rating-0 non-zero: %s (%s) value=%.2f (CF=%d ST=%d EI=%d)",
					r.Row.ID, r.Row.Stratum, r.Value, r.CF, r.ST, r.EI)
			}
		}
		if r.Row.Rating == 0 && r.Row.ID >= "dp-49" && r.Row.ID <= "dp-54" && r.Value != 0 {
			t.Errorf("Adversarial everyday-prose negative %s (%s) must score 0.00, got %.2f (CF=%d ST=%d EI=%d)",
				r.Row.ID, r.Row.Stratum, r.Value, r.CF, r.ST, r.EI)
		}
	}
	reportSubset("overall", results)
	reportSubset("real_repo", realSubset)
	reportSubset("synthetic", synthSubset)
	t.Logf("Prototype rating-0 negatives clean (dp-20..dp-36): %d/%d at 0.00", protoNegZero, protoNegTotal)
}

func averageRanks(xs []float64) []float64 {
	type pair struct {
		val float64
		idx int
	}
	n := len(xs)
	ps := make([]pair, n)
	for i, v := range xs {
		ps[i] = pair{val: v, idx: i}
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].val < ps[j].val })
	ranks := make([]float64, n)
	for i := 0; i < n; {
		j := i + 1
		for j < n && ps[j].val == ps[i].val {
			j++
		}
		avg := float64(i+1+j) / 2.0
		for k := i; k < j; k++ {
			ranks[ps[k].idx] = avg
		}
		i = j
	}
	return ranks
}

func spearmanRho(x, y []float64) float64 {
	if len(x) != len(y) || len(x) < 2 {
		return 0
	}
	rx := averageRanks(x)
	ry := averageRanks(y)
	var mx, my float64
	for i := range rx {
		mx += rx[i]
		my += ry[i]
	}
	n := float64(len(rx))
	mx /= n
	my /= n
	var num, dx2, dy2 float64
	for i := range rx {
		dx := rx[i] - mx
		dy := ry[i] - my
		num += dx * dy
		dx2 += dx * dx
		dy2 += dy * dy
	}
	if dx2 == 0 || dy2 == 0 {
		return 0
	}
	return num / math.Sqrt(dx2*dy2)
}

func rocAUC(pos, neg []float64) float64 {
	if len(pos) == 0 || len(neg) == 0 {
		return 0
	}
	wins := 0.0
	for _, p := range pos {
		for _, n := range neg {
			switch {
			case p > n:
				wins += 1.0
			case p == n:
				wins += 0.5
			}
		}
	}
	return wins / float64(len(pos)*len(neg))
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	cp := append([]float64(nil), xs...)
	sort.Float64s(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2.0
}
