package textstat

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goldenFile mirrors scripts/golden.py's output.
type goldenFile struct {
	Generator map[string]string         `json:"generator"`
	Cases     map[string]map[string]any `json:"cases"`
}

const floatTolerance = 1e-9

// goldenKeys maps a metric name to the reference's key for it where they differ:
// the reference calls the grade number text_standard_float and the label text_standard.
var goldenKeys = map[string]string{
	"text_standard":       "text_standard_float",
	"text_standard_label": "text_standard",
}

func loadGolden(t *testing.T) goldenFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "golden.json"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	// Keep numbers as written, so 10 and 10.0 stay apart: the reference's own
	// spelling says whether a metric is a count or a float.
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var golden goldenFile
	if err := decoder.Decode(&golden); err != nil {
		t.Fatalf("decode golden: %v", err)
	}
	return golden
}

// TestAnalyzeMatchesTextstatGolden checks every fixture against every metric
// produced by the Python reference. Counts and strings must be equal and of the
// reference's type; floats agree to 1e-9.
func TestAnalyzeMatchesTextstatGolden(t *testing.T) {
	golden := loadGolden(t)
	fractional := fractionalKeys(golden)
	for fixture, want := range golden.Cases {
		t.Run(fixture, func(t *testing.T) {
			t.Parallel()
			raw, err := os.ReadFile(filepath.Join("testdata", fixture))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			report := Analyze(string(raw))
			// Read every metric through Value, the lookup the CLI uses, under
			// the reference's key for it.
			for _, metric := range MetricNames {
				key := metric
				if alias, ok := goldenKeys[metric]; ok {
					key = alias
				}
				got, ok := report.Value(metric)
				if !ok {
					t.Fatalf("Value(%q) unknown", metric)
				}
				assertMetric(t, metric, got, want[key], fractional[key])
			}
		})
	}
}

// TestMetricNamesMatchGoldenKeys checks the public metric list against the
// reference's own keys, so a metric left out of MetricNames, or listed twice,
// fails here and not only when someone asks the CLI for it.
func TestMetricNamesMatchGoldenKeys(t *testing.T) {
	t.Parallel()
	golden := loadGolden(t)
	listed := map[string]bool{}
	for _, name := range MetricNames {
		if listed[name] {
			t.Errorf("MetricNames lists %q twice", name)
		}
		listed[name] = true
	}
	if len(golden.Cases) == 0 {
		t.Fatal("the golden file has no cases")
	}
	for fixture, metrics := range golden.Cases {
		wanted := map[string]bool{}
		for name := range listed {
			key := name
			if alias, ok := goldenKeys[name]; ok {
				key = alias
			}
			wanted[key] = true
			if _, ok := metrics[key]; !ok {
				t.Errorf("%s: MetricNames lists %q, which the reference does not produce", fixture, name)
			}
		}
		for key := range metrics {
			if !wanted[key] {
				t.Errorf("%s: MetricNames is missing the reference metric %q", fixture, key)
			}
		}
	}
}

// fractionalKeys reports which reference keys hold a float: those written with
// a fraction in at least one fixture. One fixture is not enough to tell, because
// the reference writes a clamped grade as 1 and any other grade as 5.0.
func fractionalKeys(golden goldenFile) map[string]bool {
	fractional := map[string]bool{}
	for _, metrics := range golden.Cases {
		for key, value := range metrics {
			if number, ok := value.(json.Number); ok && strings.ContainsAny(number.String(), ".eE") {
				fractional[key] = true
			}
		}
	}
	return fractional
}

// assertMetric compares a metric with its reference value, and its Go type
// with the reference's type: a string for a string, a float64 (to 1e-9) for a
// key that holds floats, and an int for a key that only ever holds counts.
func assertMetric(t *testing.T, name string, got, want any, fractional bool) {
	t.Helper()
	switch want := want.(type) {
	case string:
		if text, ok := got.(string); !ok || text != want {
			t.Errorf("%s = %#v, want the string %q", name, got, want)
		}
	case json.Number:
		if !fractional {
			count, err := want.Int64()
			if err != nil {
				t.Fatalf("%s: golden count %s: %v", name, want, err)
			}
			if n, ok := got.(int); !ok || int64(n) != count {
				t.Errorf("%s = %#v, want the int %d", name, got, count)
			}
			return
		}
		value, err := want.Float64()
		if err != nil {
			t.Fatalf("%s: golden value %s: %v", name, want, err)
		}
		f, ok := got.(float64)
		// Written as "not within tolerance" so a NaN result fails: every comparison with NaN is false.
		if !ok || !(math.Abs(f-value) <= floatTolerance) {
			t.Errorf("%s = %#v, want the float64 %.17g", name, got, value)
		}
	default:
		t.Fatalf("%s: golden value %#v is neither a string nor a number", name, want)
	}
}
