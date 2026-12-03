package preferences_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func writeFile(t *testing.T, path, contents string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func parseText(t *testing.T, text string) (map[string]any, error) {
	t.Helper()
	return preferences.ParseFile(writeFile(t, filepath.Join(t.TempDir(), "cogload-preferences.toml"), text))
}

func TestMetricsCanonicalOrder(t *testing.T) {
	want := []string{
		"mean_sentence_length", "flesch_kincaid_grade", "max_sentence_length",
		"paragraph_length.mean", "paragraph_length.max", "mtld", "nominalization_density",
		"mean_t_unit_length", "clauses_per_t_unit", "requirement_action_density", "list_as_prose",
		"entity_layer_churn.mean_distinct_entities", "entity_layer_churn.transition_rate",
		"prose_comparison", "diagrammable_prose",
	}
	got := make([]string, len(preferences.Metrics))
	for i, metric := range preferences.Metrics {
		got[i] = metric.Key
		wantInteger := metric.Key == "max_sentence_length" || metric.Key == "paragraph_length.max"
		if metric.Integer != wantInteger {
			t.Errorf("%s Integer = %v, want %v", metric.Key, metric.Integer, wantInteger)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("metric order = %v, want %v", got, want)
	}
}

func TestParseFileAllCanonicalLeaves(t *testing.T) {
	input := `[targets]
mean_sentence_length = 20
flesch_kincaid_grade = -1.5
max_sentence_length = 28
mtld = 80.25
nominalization_density = 100
mean_t_unit_length = 18
clauses_per_t_unit = 1.6
requirement_action_density = 1.5
list_as_prose = 0
prose_comparison = 1
 diagrammable_prose = 0.5
paragraph_length.mean = 65
paragraph_length.max = 90
[targets.entity_layer_churn]
mean_distinct_entities = 3.0
transition_rate = 0.35
`
	got, err := parseText(t, input)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]float64{
		"mean_sentence_length": 20, "flesch_kincaid_grade": -1.5, "max_sentence_length": 28,
		"paragraph_length.mean": 65, "paragraph_length.max": 90, "mtld": 80.25,
		"nominalization_density": 100, "mean_t_unit_length": 18, "clauses_per_t_unit": 1.6,
		"requirement_action_density": 1.5, "list_as_prose": 0,
		"entity_layer_churn.mean_distinct_entities": 3, "entity_layer_churn.transition_rate": 0.35,
		"prose_comparison": 1, "diagrammable_prose": 0.5,
	}
	if len(got) != len(want) {
		t.Fatalf("parsed %d keys: %#v; want %d", len(got), got, len(want))
	}
	for key, expected := range want {
		value, ok := got[key]
		if !ok {
			t.Errorf("missing %s", key)
			continue
		}
		var number float64
		switch n := value.(type) {
		case int64:
			number = float64(n)
		case float64:
			number = n
		default:
			t.Errorf("%s type = %T, want int64 or float64", key, value)
			continue
		}
		if number != expected {
			t.Errorf("%s = %v, want %v", key, value, expected)
		}
		if key == "max_sentence_length" || key == "paragraph_length.max" {
			if _, ok := value.(int64); !ok {
				t.Errorf("integer %s has type %T", key, value)
			}
		}
	}
}

func TestParseFileEquivalentCompositeSyntaxAndEmptyTables(t *testing.T) {
	dotted, err := parseText(t, "[targets]\nparagraph_length.mean = 65.5\nentity_layer_churn.transition_rate = 0.35\n")
	if err != nil {
		t.Fatal(err)
	}
	tables, err := parseText(t, "[targets.paragraph_length]\nmean = 65.5\n[targets.entity_layer_churn]\ntransition_rate = 0.35\n")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dotted, tables) {
		t.Fatalf("dotted = %#v, tables = %#v", dotted, tables)
	}
	for _, text := range []string{"", "# only a comment\n", "[targets]\n", "[targets.paragraph_length]\n[targets.entity_layer_churn]\n"} {
		got, err := parseText(t, text)
		if err != nil || len(got) != 0 {
			t.Errorf("ParseFile(%q) = %#v, %v, want empty", text, got, err)
		}
	}
}

func TestParseFileDottedTableRedeclaration(t *testing.T) {
	invalid := []string{
		"[targets]\nparagraph_length.mean = 65\n[targets.paragraph_length]\nmax = 90\n",
		"[targets]\nentity_layer_churn.transition_rate = 0.5\n[targets.entity_layer_churn]\nmean_distinct_entities = 3\n",
		"targets.mtld = 80\n[targets]\nmean_sentence_length = 20\n",
		"targets.paragraph_length.mean = 65\n[targets.paragraph_length]\nmax = 90\n",
	}
	for _, text := range invalid {
		if _, err := parseText(t, text); err == nil {
			t.Errorf("accepted dotted table redeclaration: %q", text)
		}
	}
	valid := []string{
		"[targets.paragraph_length]\nmean = 65\n[targets]\nmtld = 80\n",
		"[targets]\nparagraph_length.mean = 65\nparagraph_length.max = 90\n",
		"targets.paragraph_length.mean = 65\ntargets.paragraph_length.max = 90\n",
		"[targets]\nparagraph_length = { mean = 65, max = 90 }\nmtld = 80\n",
		"[targets]\n# paragraph_length.mean = 65\n[targets.paragraph_length]\nmax = 90\n",
	}
	for _, text := range valid {
		if _, err := parseText(t, text); err != nil {
			t.Errorf("rejected valid table ordering %q: %v", text, err)
		}
	}
}

func TestParseFileDomains(t *testing.T) {
	cases := []struct {
		key     string
		valid   []string
		invalid []string
	}{
		{"mean_sentence_length", []string{"0", "0.5"}, []string{"-0.1"}},
		{"flesch_kincaid_grade", []string{"-1000", "-1.5", "0", "1000"}, nil},
		{"max_sentence_length", []string{"0", "28"}, []string{"-1", "28.0", "28.5"}},
		{"paragraph_length.mean", []string{"0", "0.5"}, []string{"-0.1"}},
		{"paragraph_length.max", []string{"0", "90"}, []string{"-1", "90.0", "90.5"}},
		{"mtld", []string{"0", "0.5"}, []string{"-0.1"}},
		{"nominalization_density", []string{"0", "100", "99.9"}, []string{"-0.1", "100.1"}},
		{"mean_t_unit_length", []string{"0", "0.5"}, []string{"-0.1"}},
		{"clauses_per_t_unit", []string{"0", "0.5"}, []string{"-0.1"}},
		{"requirement_action_density", []string{"0", "0.5"}, []string{"-0.1"}},
		{"list_as_prose", []string{"0", "100", "99.9"}, []string{"-0.1", "100.1"}},
		{"entity_layer_churn.mean_distinct_entities", []string{"0", "0.5"}, []string{"-0.1"}},
		{"entity_layer_churn.transition_rate", []string{"0", "1", "0.5"}, []string{"-0.1", "1.01"}},
		{"prose_comparison", []string{"0", "0.5"}, []string{"-0.1"}},
		{"diagrammable_prose", []string{"0", "0.5"}, []string{"-0.1"}},
	}
	for _, tc := range cases {
		for _, value := range tc.valid {
			t.Run(tc.key+"/valid/"+value, func(t *testing.T) {
				got, err := parseText(t, "targets."+tc.key+" = "+value+"\n")
				if err != nil || len(got) != 1 {
					t.Fatalf("valid value %s: got %#v, %v", value, got, err)
				}
			})
		}
		bad := append(append([]string{}, tc.invalid...), "nan", "+nan", "-nan", "inf", "+inf", "-inf", `"1"`, "true", "[1]")
		for _, value := range bad {
			t.Run(tc.key+"/invalid/"+value, func(t *testing.T) {
				if _, err := parseText(t, "targets."+tc.key+" = "+value+"\n"); err == nil {
					t.Fatalf("accepted %s = %s", tc.key, value)
				}
			})
		}
	}
}

func TestParseFileRejectsUnknownSchemaAndMalformedTOML(t *testing.T) {
	bad := []string{
		`mode = "override"`, `targets.unknown_metric = 10`, `targets.Mean_Sentence_Length = 18`,
		`Targets.mean_sentence_length = 18`, `targets.paragraph_length.Mean = 1`,
		`targets.paragraph_length.extra = 1`, `targets.entity_layer_churn.extra = 1`,
		`targets.paragraph_length = 60`, `targets.entity_layer_churn = 2.0`, `targets = 1`,
		`[other]` + "\nx = 1", `[targets` + "\nmean_sentence_length = 18",
		"[targets]\nmean_sentence_length = 1\nmean_sentence_length = 2\n",
	}
	for _, input := range bad {
		t.Run(input, func(t *testing.T) {
			path := writeFile(t, filepath.Join(t.TempDir(), "cogload-preferences.toml"), input)
			_, err := preferences.ParseFile(path)
			if err == nil || !strings.Contains(err.Error(), path) {
				t.Fatalf("ParseFile(%q) error = %v, want error naming file", input, err)
			}
		})
	}
	missing := filepath.Join(t.TempDir(), "missing.toml")
	if _, err := preferences.ParseFile(missing); err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("missing file error = %v, want file path", err)
	}
}

func TestParseFileRejectsRedefinedCompositeAndInvalidUTF8(t *testing.T) {
	for name, text := range map[string]string{
		"paragraph scalar redefinition": "[targets]\nparagraph_length.mean = 65\nparagraph_length = 60\n",
		"entity scalar redefinition":    "[targets]\nentity_layer_churn.transition_rate = 0.5\nentity_layer_churn = 2\n",
		"utf16 bom":                     "\xff\xfe# comment\n",
		"invalid utf8":                  "# comment \xff\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, filepath.Join(t.TempDir(), "cogload-preferences.toml"), text)
			if _, err := preferences.ParseFile(path); err == nil || !strings.Contains(err.Error(), path) {
				t.Fatalf("ParseFile(%q) error = %v; want path-qualified validation error", name, err)
			}
		})
	}
}

func TestParseFileRejectsHeaderAndDottedTableConflicts(t *testing.T) {
	for name, text := range map[string]string{
		"dotted then header":        "[targets]\nparagraph_length.mean = 65\n[targets.paragraph_length]\nmax = 90\n",
		"header then dotted":        "[targets.paragraph_length]\nmean = 65\n[targets]\nparagraph_length.max = 90\n",
		"quoted dotted then header": "[targets]\n\"paragraph_length\".mean = 65 # comment\n[targets.paragraph_length]\nmax = 90\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, filepath.Join(t.TempDir(), "cogload-preferences.toml"), text)
			if _, err := preferences.ParseFile(path); err == nil || !strings.Contains(err.Error(), path) {
				t.Fatalf("ParseFile(%q) error = %v; want rejection naming file", name, err)
			}
		})
	}
	for name, text := range map[string]string{
		"subtable then parent header": "[targets.paragraph_length]\nmean = 65\n[targets]\nmtld = 80\n",
		"multiple dotted siblings":    "[targets]\nparagraph_length.mean = 65\nparagraph_length.max = 90\n",
		"subtable multiple keys":      "[targets.paragraph_length]\nmean = 65 # first\nmax = 90\n",
	} {
		t.Run(name, func(t *testing.T) {
			got, err := parseText(t, text)
			if err != nil || len(got) != 2 {
				t.Fatalf("ParseFile(%q) = %#v, %v; want 2 targets", name, got, err)
			}
		})
	}
}

func TestParseFileStrictInlineTableAndTOMLFeatures(t *testing.T) {
	invalid := map[string]string{
		"inline paragraph extended by dotted":      "[targets]\nparagraph_length = { mean = 65 }\nparagraph_length.max = 90\n",
		"inline paragraph extended by header":      "[targets]\nparagraph_length = { mean = 65 }\n[targets.paragraph_length]\nmax = 90\n",
		"inline entity extended by dotted":         "[targets]\nentity_layer_churn = { transition_rate = 0.5 }\nentity_layer_churn.mean_distinct_entities = 3\n",
		"inline entity extended by header":         "[targets]\nentity_layer_churn = { transition_rate = 0.5 }\n[targets.entity_layer_churn]\nmean_distinct_entities = 3\n",
		"inline root targets extended by dotted":   "targets = { mtld = 80 }\ntargets.mean_sentence_length = 20\n",
		"inline root targets extended by header":   "targets = { mtld = 80 }\n[targets]\nmean_sentence_length = 20\n",
		"reverse header then inline paragraph":     "[targets.paragraph_length]\nmean = 65\n[targets]\nparagraph_length = { max = 90 }\n",
		"reverse dotted then inline paragraph":     "[targets]\nparagraph_length.mean = 65\nparagraph_length = { max = 90 }\n",
		"reverse header then inline entity":        "[targets.entity_layer_churn]\ntransition_rate = 0.5\n[targets]\nentity_layer_churn = { mean_distinct_entities = 3 }\n",
		"reverse dotted then inline root targets":  "targets.mtld = 80\ntargets = { mean_sentence_length = 20 }\n",
		"escaped quoted inline paragraph dotted":   "[targets]\n\"paragraph_\\u006cength\" = { mean = 65 }\nparagraph_length.max = 90\n",
		"literal quoted inline paragraph header":   "[targets]\n'paragraph_length' = { mean = 65 }\n[targets.\"paragraph_length\"]\nmax = 90\n",
		"escaped quoted inline entity dotted":      "[targets]\n\"entity_layer_\\u0063hurn\" = { transition_rate = 0.5 }\nentity_layer_churn.mean_distinct_entities = 3\n",
		"literal quoted dotted entity then header": "[targets]\n'entity_layer_churn'.transition_rate = 0.5\n[targets.'entity_layer_churn']\nmean_distinct_entities = 3\n",
		"quoted literal dotted leaf":               "[targets]\n\"paragraph_length.mean\" = 65\n",
		"array of tables targets":                  "[[targets]]\nmtld = 80\n",
		"array of tables composite":                "[[targets.paragraph_length]]\nmean = 65\n",
	}
	for name, text := range invalid {
		t.Run("reject/"+name, func(t *testing.T) {
			path := writeFile(t, filepath.Join(t.TempDir(), "cogload-preferences.toml"), text)
			if _, err := preferences.ParseFile(path); err == nil || !strings.Contains(err.Error(), path) {
				t.Fatalf("ParseFile(%q) error = %v; want path-qualified rejection", name, err)
			}
		})
	}

	valid := map[string]struct {
		text string
		want map[string]any
	}{
		"intact inline root and composites": {
			text: "targets = { mtld = 80, paragraph_length = { mean = 65, max = 90 }, entity_layer_churn = { mean_distinct_entities = 3, transition_rate = 0.5 } }\n",
			want: map[string]any{
				"mtld": 80.0, "paragraph_length.mean": 65.0, "paragraph_length.max": int64(90),
				"entity_layer_churn.mean_distinct_entities": 3.0, "entity_layer_churn.transition_rate": 0.5,
			},
		},
		"bom and crlf": {
			text: "\xef\xbb\xbf[targets]\r\nmtld = 5_0.0\r\nmax_sentence_length = 0x1F\r\n",
			want: map[string]any{"mtld": 50.0, "max_sentence_length": int64(31)},
		},
		"child before parent header": {
			text: "[targets.entity_layer_churn]\ntransition_rate = 0.25\n[targets]\nmax_sentence_length = 30\n",
			want: map[string]any{"entity_layer_churn.transition_rate": 0.25, "max_sentence_length": int64(30)},
		},
	}
	for name, tc := range valid {
		t.Run("accept/"+name, func(t *testing.T) {
			got, err := parseText(t, tc.text)
			if err != nil {
				t.Fatalf("ParseFile(%q): %v", name, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ParseFile(%q) = %#v, want %#v", name, got, tc.want)
			}
		})
	}
}

func TestParseFileSizeLimitNonregularAndSymlink(t *testing.T) {
	dir := t.TempDir()
	const limit = 1 << 20
	body := "[targets]\nmtld = 50\n"
	exactPad := strings.Repeat("a", limit-len(body)-2)
	exactPath := writeFile(t, filepath.Join(dir, "exact.toml"), body+"#"+exactPad+"\n")
	if info, err := os.Stat(exactPath); err != nil || info.Size() != limit {
		t.Fatalf("exact fixture size = %v, err = %v", info, err)
	}
	got, err := preferences.ParseFile(exactPath)
	if err != nil || got["mtld"] != 50.0 {
		t.Fatalf("exact 1 MiB file failed: %#v, %v", got, err)
	}

	overPath := writeFile(t, filepath.Join(dir, "over.toml"), body+"#"+exactPad+"x\n")
	if info, err := os.Stat(overPath); err != nil || info.Size() != limit+1 {
		t.Fatalf("over fixture size = %v, err = %v", info, err)
	}
	if _, err := preferences.ParseFile(overPath); err == nil || !strings.Contains(err.Error(), overPath) || !strings.Contains(err.Error(), "1048576") {
		t.Fatalf("over-limit error = %v; want path and 1048576", err)
	}

	if _, err := preferences.ParseFile(dir); err == nil || !strings.Contains(err.Error(), dir) {
		t.Fatalf("directory error = %v; want nonregular rejection naming path", err)
	}

	link := filepath.Join(dir, "link.toml")
	if err := os.Symlink(exactPath, link); err != nil {
		t.Fatal(err)
	}
	got, err = preferences.ParseFile(link)
	if err != nil || got["mtld"] != 50.0 {
		t.Fatalf("symlink to regular file = %#v, %v", got, err)
	}

	dangling := filepath.Join(dir, "dangling.toml")
	if err := os.Symlink(filepath.Join(dir, "nope.toml"), dangling); err != nil {
		t.Fatal(err)
	}
	if _, err := preferences.ParseFile(dangling); err == nil || !strings.Contains(err.Error(), dangling) {
		t.Fatalf("dangling symlink error = %v; want path-qualified error", err)
	}
}
