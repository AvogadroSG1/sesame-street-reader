package textstat

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// goldenFile mirrors scripts/golden.py's output.
type goldenFile struct {
	Generator map[string]string         `json:"generator"`
	Cases     map[string]map[string]any `json:"cases"`
}

const floatTolerance = 1e-9

func loadGolden(t *testing.T) goldenFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "golden.json"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var golden goldenFile
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatalf("decode golden: %v", err)
	}
	return golden
}

// TestAnalyzeMatchesTextstatGolden checks every fixture against every metric
// produced by the Python reference. Counts must be equal; floats agree to 1e-9.
func TestAnalyzeMatchesTextstatGolden(t *testing.T) {
	golden := loadGolden(t)
	for fixture, want := range golden.Cases {
		t.Run(fixture, func(t *testing.T) {
			t.Parallel()
			raw, err := os.ReadFile(filepath.Join("testdata", fixture))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			report := Analyze(string(raw))
			for _, metric := range MetricNames {
				if metric == "text_standard" {
					// Golden stores the float under text_standard_float.
					assertFloat(t, metric, report.TextStandard, want["text_standard_float"])
					continue
				}
				if metric == "text_standard_label" {
					assertString(t, metric, report.TextStandardLabel, want["text_standard"])
					continue
				}
				got, ok := report.Value(metric)
				if !ok {
					t.Fatalf("Value(%q) unknown", metric)
				}
				switch v := got.(type) {
				case float64:
					assertFloat(t, metric, v, want[metric])
				case int:
					assertInt(t, metric, v, want[metric])
				default:
					t.Fatalf("unexpected type %T for %s", got, metric)
				}
			}
		})
	}
}

func assertFloat(t *testing.T, name string, got float64, wantAny any) {
	t.Helper()
	want, ok := wantAny.(float64)
	if !ok {
		t.Fatalf("%s: golden value %v is not a number", name, wantAny)
	}
	// Written as "not within tolerance" so a NaN result fails: every comparison with NaN is false.
	if !(math.Abs(got-want) <= floatTolerance) {
		t.Errorf("%s = %.17g, want %.17g", name, got, want)
	}
}

func assertInt(t *testing.T, name string, got int, wantAny any) {
	t.Helper()
	want, ok := wantAny.(float64)
	if !ok || got != int(want) {
		t.Errorf("%s = %d, want %v", name, got, wantAny)
	}
}

func assertString(t *testing.T, name, got string, wantAny any) {
	t.Helper()
	if want, _ := wantAny.(string); got != want {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}
