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

// TestMetricNamesMatchGoldenKeys checks the public metric list against the
// reference's own keys, so a metric left out of MetricNames, or listed twice,
// fails here and not only when someone asks the CLI for it. The reference calls
// the grade number text_standard_float and the label text_standard.
func TestMetricNamesMatchGoldenKeys(t *testing.T) {
	t.Parallel()
	golden := loadGolden(t)
	aliases := map[string]string{
		"text_standard_float": "text_standard",
		"text_standard":       "text_standard_label",
	}
	listed := map[string]bool{}
	for _, name := range MetricNames {
		if listed[name] {
			t.Errorf("MetricNames lists %q twice", name)
		}
		listed[name] = true
		if _, ok := (Report{}).Value(name); !ok {
			t.Errorf("Value(%q) is unknown although MetricNames lists it", name)
		}
	}
	if len(golden.Cases) == 0 {
		t.Fatal("the golden file has no cases")
	}
	for fixture, metrics := range golden.Cases {
		want := map[string]bool{}
		for key := range metrics {
			if alias, ok := aliases[key]; ok {
				key = alias
			}
			want[key] = true
		}
		for name := range want {
			if !listed[name] {
				t.Errorf("%s: MetricNames is missing the reference metric %q", fixture, name)
			}
		}
		for name := range listed {
			if !want[name] {
				t.Errorf("%s: MetricNames lists %q, which the reference does not produce", fixture, name)
			}
		}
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
