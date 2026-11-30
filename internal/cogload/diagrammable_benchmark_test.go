package cogload_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type diagrammableBenchmarkCorpus struct {
	Description string                     `json:"description"`
	FrozenAt    string                     `json:"frozen_at"`
	FrozenBy    string                     `json:"frozen_by"`
	RatingScale map[string]string          `json:"rating_scale"`
	Cases       []diagrammableBenchmarkRow `json:"cases"`
}

type diagrammableBenchmarkRow struct {
	ID               string `json:"id"`
	Stratum          string `json:"stratum"`
	Family           string `json:"family"`
	Source           string `json:"source"`
	SourceKind       string `json:"source_kind"`
	Verbatim         *bool  `json:"verbatim"`
	Rating           *int   `json:"rating"`
	ExpectedDiagrams *int   `json:"expected_diagrams"`
	PairedWith       string `json:"paired_with,omitempty"`
	Markdown         string `json:"markdown"`
	Note             string `json:"note"`
}

func decodeDiagrammableBenchmarkCorpus(raw []byte) (diagrammableBenchmarkCorpus, error) {
	var corpus diagrammableBenchmarkCorpus
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&corpus); err != nil {
		return corpus, fmt.Errorf("unmarshal benchmark corpus: %w", err)
	}
	return corpus, nil
}

func loadDiagrammableBenchmarkCorpus(t *testing.T) diagrammableBenchmarkCorpus {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "diagrammable_benchmark.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read benchmark corpus %s: %v", path, err)
	}
	corpus, err := decodeDiagrammableBenchmarkCorpus(raw)
	if err != nil {
		t.Fatal(err)
	}
	return corpus
}

func extractMarkdownSection(doc, headingLine string) (string, bool) {
	lines := strings.Split(doc, "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimRight(line, "\r") == headingLine {
			start = i
			break
		}
	}
	if start < 0 {
		return "", false
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		trimmed := strings.TrimLeft(lines[i], " ")
		if strings.HasPrefix(trimmed, "#") {
			end = i
			break
		}
	}
	return strings.TrimSpace(strings.Join(lines[start:end], "\n")), true
}

func validateDiagrammableBenchmarkCorpus(corpus diagrammableBenchmarkCorpus, repoRoot string) []string {
	var errs []string
	addErr := func(format string, args ...any) {
		errs = append(errs, fmt.Sprintf(format, args...))
	}

	if strings.TrimSpace(corpus.Description) == "" {
		addErr("corpus description must be non-empty")
	}
	if strings.TrimSpace(corpus.FrozenAt) == "" || strings.TrimSpace(corpus.FrozenBy) == "" {
		addErr("corpus must record human sign-off metadata (frozen_at=%q, frozen_by=%q)", corpus.FrozenAt, corpus.FrozenBy)
	}
	for _, k := range []string{"0", "1", "2", "3"} {
		if strings.TrimSpace(corpus.RatingScale[k]) == "" {
			addErr("rating_scale missing key %q", k)
		}
	}
	if len(corpus.Cases) < 54 {
		addErr("len(cases) = %d, want at least 54 (40 prototype + 8 expanded real-repo + 6 adversarial negatives)", len(corpus.Cases))
	}

	validStrata := map[string]int{
		"A_positive":             0,
		"B_already_diagrammed":   0,
		"C_table_worthy":         0,
		"D_linear_list":          0,
		"E_negative_or_cli_trap": 0,
	}
	byID := make(map[string]diagrammableBenchmarkRow, len(corpus.Cases))
	for _, c := range corpus.Cases {
		if strings.TrimSpace(c.ID) == "" {
			addErr("case has empty id")
			continue
		}
		if _, dup := byID[c.ID]; dup {
			addErr("duplicate case id %q", c.ID)
		}
		byID[c.ID] = c

		if _, ok := validStrata[c.Stratum]; !ok {
			addErr("%s: invalid stratum %q", c.ID, c.Stratum)
		} else {
			validStrata[c.Stratum]++
		}
		if strings.TrimSpace(c.Family) == "" {
			addErr("%s: empty family", c.ID)
		}
		if strings.TrimSpace(c.Markdown) == "" {
			addErr("%s: empty markdown", c.ID)
		}
		if strings.TrimSpace(c.Note) == "" {
			addErr("%s: empty note", c.ID)
		}
		if c.Verbatim == nil {
			addErr("%s: missing verbatim field", c.ID)
		}
		if c.Rating == nil {
			addErr("%s: missing rating field", c.ID)
		} else if *c.Rating < 0 || *c.Rating > 3 {
			addErr("%s: rating %d out of [0,3]", c.ID, *c.Rating)
		}
		if c.ExpectedDiagrams == nil {
			addErr("%s: missing expected_diagrams field", c.ID)
		} else if *c.ExpectedDiagrams < 0 {
			addErr("%s: expected_diagrams %d < 0", c.ID, *c.ExpectedDiagrams)
		}
		if c.Rating != nil {
			switch c.Stratum {
			case "A_positive":
				if *c.Rating < 2 || *c.Rating > 3 {
					addErr("%s: A_positive rating = %d, want 2 or 3", c.ID, *c.Rating)
				}
			case "B_already_diagrammed":
				if *c.Rating != 1 {
					addErr("%s: B_already_diagrammed rating = %d, want 1", c.ID, *c.Rating)
				}
			case "C_table_worthy", "D_linear_list":
				if *c.Rating != 0 {
					addErr("%s: %s rating = %d, want 0", c.ID, c.Stratum, *c.Rating)
				}
			case "E_negative_or_cli_trap":
				if c.PairedWith == "" && *c.Rating != 0 {
					addErr("%s: unpaired E_negative_or_cli_trap rating = %d, want 0", c.ID, *c.Rating)
				}
				if c.PairedWith != "" && *c.Rating != 3 {
					addErr("%s: paired E_negative_or_cli_trap rating = %d, want 3", c.ID, *c.Rating)
				}
			}
		}
		switch c.SourceKind {
		case "real_repo":
			if !strings.HasPrefix(c.Source, "repo:") {
				addErr("%s: real_repo case must have repo: source, got %q", c.ID, c.Source)
			}
			if c.Verbatim == nil || !*c.Verbatim {
				addErr("%s: real_repo case must have verbatim=true", c.ID)
			}
		case "synthetic":
			if c.Verbatim != nil && *c.Verbatim {
				addErr("%s: synthetic case must have verbatim=false", c.ID)
			}
		default:
			addErr("%s: invalid source_kind %q", c.ID, c.SourceKind)
		}
	}

	for stratum, count := range validStrata {
		if count == 0 {
			addErr("stratum %s has 0 cases", stratum)
		}
	}

	var (
		bPairs        int
		ePairedTraps  int
		realRepoCount int
		verbatimCount int
		repoFilesSeen = map[string]bool{}
	)
	for _, c := range corpus.Cases {
		if c.PairedWith != "" {
			target, ok := byID[c.PairedWith]
			if !ok {
				addErr("%s: paired_with %q not found", c.ID, c.PairedWith)
			} else {
				if target.Stratum != "A_positive" {
					addErr("%s: paired_with %q has stratum %q, want A_positive", c.ID, c.PairedWith, target.Stratum)
				}
				// Paired perturbation must preserve the base case's prose body.
				baseLines := strings.SplitN(strings.TrimSpace(target.Markdown), "\n", 2)
				if len(baseLines) == 2 {
					baseBody := strings.TrimSpace(baseLines[1])
					if baseBody != "" && !strings.Contains(c.Markdown, baseBody) {
						addErr("%s: paired_with %q prose body not preserved in paired markdown", c.ID, c.PairedWith)
					}
				}
			}
		}
		if c.Stratum == "B_already_diagrammed" {
			if c.PairedWith == "" || c.ExpectedDiagrams == nil || *c.ExpectedDiagrams < 1 {
				addErr("%s: B_already_diagrammed must set paired_with and expected_diagrams >= 1", c.ID)
			}
			bPairs++
		}
		if c.Stratum == "E_negative_or_cli_trap" && c.PairedWith != "" {
			if c.ExpectedDiagrams == nil || *c.ExpectedDiagrams != 0 {
				addErr("%s: paired CLI/badge trap must have expected_diagrams == 0", c.ID)
			}
			ePairedTraps++
		}
		if c.SourceKind == "real_repo" {
			realRepoCount++
			relPath := strings.TrimPrefix(c.Source, "repo:")
			if idx := strings.IndexByte(relPath, '#'); idx >= 0 {
				relPath = relPath[:idx]
			}
			repoFilesSeen[relPath] = true
			if c.Verbatim != nil && *c.Verbatim {
				verbatimCount++
				fullPath := filepath.Join(repoRoot, filepath.FromSlash(relPath))
				docBytes, err := os.ReadFile(fullPath)
				if err != nil {
					addErr("%s: read source doc %s: %v", c.ID, fullPath, err)
					continue
				}
				firstLine := strings.SplitN(strings.TrimSpace(c.Markdown), "\n", 2)[0]
				wantSection, ok := extractMarkdownSection(string(docBytes), firstLine)
				if !ok {
					addErr("%s: heading %q not found in %s", c.ID, firstLine, relPath)
					continue
				}
				if strings.TrimSpace(c.Markdown) != wantSection {
					addErr("%s: verbatim markdown does not match full section %q in %s", c.ID, firstLine, relPath)
				}
			}
		}
	}

	if bPairs < 4 {
		addErr("B_already_diagrammed pairs = %d, want >= 4", bPairs)
	}
	if ePairedTraps < 4 {
		addErr("E_negative_or_cli_trap paired traps = %d, want >= 4", ePairedTraps)
	}
	if realRepoCount < 8 {
		addErr("real_repo cases = %d, want >= 8", realRepoCount)
	}
	if verbatimCount != realRepoCount {
		addErr("verbatim real_repo cases = %d, want all %d real_repo cases verbatim", verbatimCount, realRepoCount)
	}
	requiredRepoDocs := []string{
		"docs/example_bad/example_bad.md",
		"docs/legacy_examples/always_bad.md",
		"docs/legacy_examples/good.md",
		"docs/legacy_examples/support.md",
	}
	for _, doc := range requiredRepoDocs {
		if !repoFilesSeen[doc] {
			addErr("required real-repo source document %q missing from corpus", doc)
		}
	}
	return errs
}

func TestDiagrammableBenchmarkCorpusSchemaAndCoverage(t *testing.T) {
	t.Parallel()
	corpus := loadDiagrammableBenchmarkCorpus(t)
	repoRoot := filepath.Join("..", "..")
	for _, errMsg := range validateDiagrammableBenchmarkCorpus(corpus, repoRoot) {
		t.Error(errMsg)
	}
}

func TestDiagrammableBenchmarkCorpusValidatorRejectsCorruptMutations(t *testing.T) {
	t.Parallel()
	repoRoot := filepath.Join("..", "..")
	base := loadDiagrammableBenchmarkCorpus(t)

	cloneCases := func() diagrammableBenchmarkCorpus {
		c := base
		c.Cases = append([]diagrammableBenchmarkRow(nil), base.Cases...)
		return c
	}

	t.Run("missing rating field rejected", func(t *testing.T) {
		t.Parallel()
		mut := cloneCases()
		mut.Cases[0].Rating = nil
		errs := validateDiagrammableBenchmarkCorpus(mut, repoRoot)
		if len(errs) == 0 {
			t.Fatal("expected error for missing rating, got none")
		}
	})

	t.Run("wrong pair target rejected", func(t *testing.T) {
		t.Parallel()
		mut := cloneCases()
		for i := range mut.Cases {
			if mut.Cases[i].PairedWith != "" {
				mut.Cases[i].PairedWith = "dp-20" // C_table_worthy, not A_positive
				break
			}
		}
		errs := validateDiagrammableBenchmarkCorpus(mut, repoRoot)
		if len(errs) == 0 {
			t.Fatal("expected error for wrong paired_with target, got none")
		}
	})

	t.Run("truncated verbatim section rejected", func(t *testing.T) {
		t.Parallel()
		mut := cloneCases()
		for i := range mut.Cases {
			if mut.Cases[i].Verbatim != nil && *mut.Cases[i].Verbatim {
				mut.Cases[i].Markdown = mut.Cases[i].Markdown[:len(mut.Cases[i].Markdown)/2]
				break
			}
		}
		errs := validateDiagrammableBenchmarkCorpus(mut, repoRoot)
		if len(errs) == 0 {
			t.Fatal("expected error for truncated verbatim section, got none")
		}
	})
}
