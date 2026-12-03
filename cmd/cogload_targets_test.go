package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestCogloadTargetsAllRows(t *testing.T) {
	report := cogload.Report{
		Words: 10, Sentences: 3, ProseWords: 10, Syllables: 10,
		Blocks:                   []cogload.Block{{Words: 10, Sentences: []cogload.Sentence{{Words: make([]cogload.Word, 4)}}}},
		MTLD:                     cogload.MTLD{Status: cogload.MTLDOK, Value: 12.5},
		NominalizationDensity:    cogload.NominalizationDensity{Value: 2.5},
		MeanTUnitLength:          cogload.MeanTUnitLength{Available: true, Value: 3.5},
		ClausesPerTUnit:          cogload.ClausesPerTUnit{Available: true, Value: 4.5},
		RequirementActionDensity: cogload.RequirementActionDensity{Available: true, Value: 5.5},
		ListAsProse:              cogload.ListAsProse{Available: true, Value: 6.5},
		EntityLayerChurn:         cogload.EntityLayerChurn{Available: true, MeanDistinctEntities: 3.83, TransitionStatus: cogload.ChurnOK, TransitionRate: .75},
		ProseComparison:          cogload.ProseComparisonDensity{Value: 7.5},
		DiagrammableProse:        cogload.DiagrammableProseDensity{Available: true, Value: 8.5},
	}
	target := func(v any, source string) preferences.Target { return preferences.Target{Value: v, Source: source} }
	prefs := preferences.PreferencesPayload{Targets: map[string]any{
		"mean_sentence_length": target(1.666, "user"), "flesch_kincaid_grade": target(-3.0, "project"),
		"max_sentence_length": target(int64(3), "user"), "paragraph_length": map[string]any{"mean": target(6.0, "user"), "max": target(int64(8), "project")},
		"mtld": target(10.0, "user"), "nominalization_density": target(1.0, "user"),
		"mean_t_unit_length": target(2.0, "user"), "clauses_per_t_unit": target(3.0, "user"),
		"requirement_action_density": target(4.0, "user"), "list_as_prose": target(5.0, "user"),
		"entity_layer_churn": map[string]any{"mean_distinct_entities": target(3.0, "user"), "transition_rate": target(.5, "project")},
		"prose_comparison":   target(6.0, "user"), "diagrammable_prose": target(7.0, "user"),
	}}
	plain := documentTable(report, preferences.PreferencesPayload{}, 2)
	if len(plain.columns) != 3 || plain.rows[3][1] != "10.00" {
		t.Fatalf("plain table: %#v", plain)
	}
	table := documentTable(report, prefs, 2)
	if len(table.columns) != 6 || len(table.rows) != 13 {
		t.Fatalf("shape: %#v", table)
	}
	want := [][]string{
		{"Mean Sentence Length", "3.33", "1.67", "+1.67", "user preferences"},
		{"Flesch-Kincaid Grade Level", "-2.49", "-3.00", "+0.51", "project config"},
		{"Max Sentence Length", "4", "3", "+1", "user preferences"},
		{"Paragraph Length", "10.00 / 10", "6.00 / 8", "+4.00 / +2", "user preferences / project config"},
		{"MTLD", "12.50", "10.00", "+2.50", "user preferences"},
		{"Nominalization Density", "2.50", "1.00", "+1.50", "user preferences"},
		{"Mean T-Unit Length", "3.50", "2.00", "+1.50", "user preferences"},
		{"Clauses per T-Unit", "4.50", "3.00", "+1.50", "user preferences"},
		{"Requirement / Action Density", "5.50", "4.00", "+1.50", "user preferences"},
		{"List-as-Prose / Enumeration Density", "6.50", "5.00", "+1.50", "user preferences"},
		{"Entity / Layer Churn", "3.83 / 0.75", "3.00 / 0.50", "+0.83 / +0.25", "user preferences / project config"},
		{"Prose Comparison & Pseudo-Table Density", "7.50", "6.00", "+1.50", "user preferences"},
		{"Diagrammable Prose Density", "8.50", "7.00", "+1.50", "user preferences"},
	}
	for i, row := range table.rows {
		if !reflect.DeepEqual(row[:5], want[i]) || row[5] != plain.rows[i][2] {
			t.Errorf("row %d = %#v; want %#v, basis %q", i, row, want[i], plain.rows[i][2])
		}
	}
	for _, tc := range []struct {
		precision    int
		target, diff string
	}{{0, "2", "+2"}, {1, "1.7", "+1.7"}, {2, "1.67", "+1.67"}, {3, "1.666", "+1.667"}} {
		row := documentTable(report, prefs, tc.precision).rows[0]
		if row[2] != tc.target || row[3] != tc.diff {
			t.Errorf("precision %d: %#v", tc.precision, row)
		}
	}
	var plainOut, targetOut bytes.Buffer
	if err := writeCogloadTable(&plainOut, report, 2); err != nil {
		t.Fatal(err)
	}
	if err := writeCogloadTableWithPreferences(&targetOut, report, prefs, 2); err != nil {
		t.Fatal(err)
	}
	plainSections := strings.SplitN(plainOut.String(), "Sections:", 2)[1]
	targetSections := strings.SplitN(targetOut.String(), "Sections:", 2)[1]
	if plainSections != targetSections {
		t.Fatal("Sections table changed")
	}
}

func TestCogloadTargetsUnmeasurableAndPartial(t *testing.T) {
	target := func(v any) preferences.Target { return preferences.Target{Value: v, Source: "user"} }
	prefs := preferences.PreferencesPayload{Targets: map[string]any{
		"mean_sentence_length": target(10.0), "flesch_kincaid_grade": target(-1.0), "max_sentence_length": target(int64(2)),
		"paragraph_length": map[string]any{"max": target(int64(8))},
		"mtld":             target(80.0), "mean_t_unit_length": target(1.0), "clauses_per_t_unit": target(1.0),
		"requirement_action_density": target(1.0), "list_as_prose": target(1.0), "diagrammable_prose": target(1.0),
		"entity_layer_churn": map[string]any{"mean_distinct_entities": target(3.0), "transition_rate": target(.5)},
	}}
	report := cogload.Report{MTLD: cogload.MTLD{Status: cogload.MTLDTooShort}, EntityLayerChurn: cogload.EntityLayerChurn{Available: true, MeanDistinctEntities: 3.83, TransitionStatus: cogload.ChurnTooShort}}
	table := documentTable(report, prefs, 2)
	for index, want := range map[int]string{0: "-10.00", 1: "-", 2: "-2", 3: "- / -8", 4: "-", 6: "-", 7: "-", 8: "-", 9: "-", 10: "+0.83 / -", 12: "-"} {
		if got := table.rows[index][3]; got != want {
			t.Errorf("%s diff = %q, want %q", table.rows[index][0], got, want)
		}
	}
	if got := table.rows[3][2]; got != "- / 8" {
		t.Errorf("partial target = %q", got)
	}
	if got := table.rows[3][4]; got != "user preferences" {
		t.Errorf("partial source = %q", got)
	}
	if got := table.rows[10][4]; got != "user preferences" {
		t.Errorf("same source = %q", got)
	}
	if got := table.rows[1][2]; got != "-1.00" {
		t.Errorf("unavailable target = %q", got)
	}
	report.EntityLayerChurn.Available = false
	if got := documentTable(report, prefs, 2).rows[10][3]; got != "-" {
		t.Errorf("unavailable composite = %q", got)
	}
}

func TestCogloadTargetsConfigAndExit(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("SESAME_SIDECAR_NO_DAEMON", "1")
	t.Setenv("SESAME_SIDECAR_PYTHON", filepath.Join(dir, "nonexistent-python"))
	exporter := tracetest.NewInMemoryExporter()
	shutdown, err := setupTelemetry(context.Background(), telemetryOptions{SpanExporter: exporter, MetricReader: sdkmetric.NewManualReader()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := shutdown(context.Background()); err != nil {
			t.Errorf("telemetry shutdown: %v", err)
		}
	})
	assertNoSidecar := func() {
		t.Helper()
		foundAnalyze := false
		for _, span := range exporter.GetSpans() {
			if span.Name == "cogload.syntax.start" {
				t.Fatal("sidecar started before preferences validation failed")
			}
			if span.Name == "cogload.analyze" {
				foundAnalyze = true
			}
		}
		if !foundAnalyze {
			t.Fatal("missing cogload.analyze span; fail-fast check is not observing command telemetry")
		}
	}
	doc := filepath.Join(dir, "doc.md")
	config := filepath.Join(dir, "cogload-preferences.toml")
	if err := os.WriteFile(doc, []byte("One two three.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte("[targets]\nunknown = 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := executeCogload(t, doc); err == nil || ExitCode(err) != exitFailure || !strings.Contains(err.Error(), config) {
		t.Fatalf("invalid config error = %v", err)
	}
	assertNoSidecar()
	if err := os.WriteFile(config, []byte("[targets]\nmtld=2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	hiddenDir := filepath.Join(dir, ".sesame-street-reader")
	if err := os.Mkdir(hiddenDir, 0700); err != nil {
		t.Fatal(err)
	}
	hidden := filepath.Join(hiddenDir, "cogload-preferences.toml")
	if err := os.WriteFile(hidden, []byte("[targets]\nmtld=1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{doc}, {"--json", doc}} {
		_, err := executeCogload(t, args...)
		if err == nil || ExitCode(err) != exitFailure || !strings.Contains(err.Error(), hidden) || !strings.Contains(err.Error(), config) {
			t.Errorf("collision %v: error = %v; want exit 1 naming %q and %q", args, err, hidden, config)
		}
		assertNoSidecar()
	}
	if err := os.Remove(hidden); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte("[targets]\nmean_sentence_length=1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := executeCogload(t, doc)
	if err != nil || !strings.Contains(out, "+2.00") {
		t.Fatalf("diagnostic targets: output %q, error %v", out, err)
	}
}
