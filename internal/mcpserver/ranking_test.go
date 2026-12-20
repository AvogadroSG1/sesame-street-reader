package mcpserver_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"
)

const rankedDocument = `# One

a b.

# Two

a b c d e f g h.

# Three

a b c d.

# Four

a b c d e f g h i j k l.

# Five

a b c d e f.
`

// Without a Target Value a metric ranks Sections by raw value, the top three
// only, ties broken by position. Rankings cover the whole Document.
func TestSectionIndexRanksTheTopThreeByRawValue(t *testing.T) {
	dir := t.TempDir()
	writeDoc(t, dir, "doc.md", rankedDocument)
	h := startHost(t, dir, isolated(t), nil)
	response := callMeasure(t, h, "doc.md")
	if gjson.Get(response, "result.isError").Bool() {
		t.Fatalf("measurement failed: %s", response)
	}
	structured := gjson.Get(response, "result.structuredContent")
	if got := structured.Get("section_count").Int(); got != 5 {
		t.Fatalf("section_count = %d, want 5", got)
	}
	want := map[int]float64{3: 12, 1: 8, 4: 6} // positions of the three longest means
	ranked := map[int]float64{}
	for _, row := range structured.Get("sections").Array() {
		for _, entry := range row.Get("ranked").Array() {
			if entry.Get("metric").String() != "mean_sentence_length" {
				continue
			}
			if entry.Get("rank_by").String() != "raw_value" || entry.Get("diff").Exists() || entry.Get("target").Exists() {
				t.Errorf("entry without a Target Value = %s", entry.Raw)
			}
			ranked[int(row.Get("position").Int())] = entry.Get("value").Float()
		}
	}
	if len(ranked) != len(want) {
		t.Fatalf("ranked %v, want %v", ranked, want)
	}
	for position, value := range want {
		if ranked[position] != value {
			t.Errorf("Section %d ranked %v, want %v", position, ranked[position], value)
		}
	}
	if rule := structured.Get("ranking_rule").String(); rule == "" {
		t.Error("the result does not state the ranking rule")
	}
}

// With a Target Value the rank is by absolute difference and the row shows the
// signed difference. A Target Value stays diagnostic.
func TestSectionIndexRanksByAbsoluteDifferenceFromATarget(t *testing.T) {
	dir := t.TempDir()
	writeDoc(t, dir, "doc.md", rankedDocument)
	vars := isolated(t)
	configDir := filepath.Join(vars["XDG_CONFIG_HOME"], "sesame-street-reader")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "cogload-preferences.toml"), []byte("[targets]\nmean_sentence_length = 6\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := startHost(t, dir, vars, nil)
	response := callMeasure(t, h, "doc.md")
	diffs := map[int]float64{}
	for _, row := range gjson.Get(response, "result.structuredContent.sections").Array() {
		for _, entry := range row.Get("ranked").Array() {
			if entry.Get("metric").String() == "mean_sentence_length" {
				if entry.Get("rank_by").String() != "target_difference" || entry.Get("target").Float() != 6 {
					t.Errorf("entry with a Target Value = %s", entry.Raw)
				}
				diffs[int(row.Get("position").Int())] = entry.Get("diff").Float()
			}
		}
	}
	// Means are 2, 8, 4, 12 and 6. Absolute differences are 4, 2, 2, 6 and 0, so
	// Sections 3, 0 and the earlier of the tied 1 and 2 rank.
	want := map[int]float64{3: 6, 0: -4, 1: 2}
	if len(diffs) != len(want) {
		t.Fatalf("diffs = %v, want %v", diffs, want)
	}
	for position, diff := range want {
		if diffs[position] != diff {
			t.Errorf("Section %d diff = %v, want %v", position, diffs[position], diff)
		}
	}
}
