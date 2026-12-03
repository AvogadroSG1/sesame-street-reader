package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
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

func TestCogloadJSONAllTargetLevels(t *testing.T) {
	target := func(v any) preferences.Target {
		return preferences.Target{Value: v, Source: "project", Path: "/config"}
	}
	prefs := preferences.PreferencesPayload{Files: []preferences.File{{Source: "project", Path: "/config"}}, Targets: map[string]any{
		"mean_sentence_length": target(1.0), "flesch_kincaid_grade": target(1.0),
		"max_sentence_length": target(int64(3)),
		"paragraph_length":    map[string]any{"mean": target(1.0), "max": target(int64(3))},
		"mtld":                target(1.0), "nominalization_density": target(1.0),
		"mean_t_unit_length": target(1.0), "clauses_per_t_unit": target(1.0),
		"requirement_action_density": target(1.0), "list_as_prose": target(1.0),
		"entity_layer_churn": map[string]any{"mean_distinct_entities": target(1.0), "transition_rate": target(1.0)},
		"prose_comparison":   target(1.0), "diagrammable_prose": target(1.0),
	}}
	churn := cogload.EntityLayerChurn{Available: true, MeanDistinctEntities: 2.5, TransitionStatus: cogload.ChurnOK, TransitionRate: .25}
	section := cogload.Section{
		Words: 10, Sentences: 2, ProseWords: 10, Syllables: 10,
		MTLD:                     cogload.MTLD{Status: cogload.MTLDOK, Value: 2},
		MeanTUnitLength:          cogload.MeanTUnitLength{Available: true, Value: 3},
		ClausesPerTUnit:          cogload.ClausesPerTUnit{Available: true, Value: 4},
		RequirementActionDensity: cogload.RequirementActionDensity{Available: true, Value: 5},
		ListAsProse:              cogload.ListAsProse{Available: true, Value: 6},
		EntityLayerChurn:         churn, ProseComparison: cogload.ProseComparisonDensity{Value: 7},
		DiagrammableProse: cogload.DiagrammableProseDensity{Available: true, Value: 8},
	}
	report := cogload.Report{
		Words: 10, Sentences: 2, ProseWords: 10, Syllables: 10, Sections: []cogload.Section{section},
		Blocks: []cogload.Block{{
			Words: 10, Sentences: []cogload.Sentence{{Words: make([]cogload.Word, 4), ActionUnits: 3}},
			Nominalization:    cogload.BlockNominalization{Status: cogload.NominalizationOK, Value: 2},
			ActionDensity:     cogload.BlockActionDensity{Available: true, Mean: 3},
			EntityLayerChurn:  cogload.BlockEntityLayerChurn{Available: true, DistinctEntities: 4, TransitionStatus: cogload.ChurnOK, TransitionRate: .5},
			ProseComparison:   cogload.BlockProseComparison{Value: 5},
			DiagrammableProse: cogload.BlockDiagrammableProse{Available: true, Value: 6},
		}},
		MTLD: section.MTLD, NominalizationDensity: cogload.NominalizationDensity{Value: 9},
		MeanTUnitLength: section.MeanTUnitLength, ClausesPerTUnit: section.ClausesPerTUnit,
		RequirementActionDensity: section.RequirementActionDensity, ListAsProse: section.ListAsProse,
		EntityLayerChurn: churn, ProseComparison: section.ProseComparison, DiagrammableProse: section.DiagrammableProse,
	}
	root, raw := targetJSON(t, report, prefs)
	expectedPrefs, err := json.Marshal(prefs)
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(expectedPrefs))
	decoder.UseNumber()
	var expected any
	if err := decoder.Decode(&expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(root["preferences"], expected) {
		t.Fatalf("preferences = %v; want %v", root["preferences"], expected)
	}
	doc := root["document"].(map[string]any)["targets"].(map[string]any)
	sec := root["sections"].([]any)[0].(map[string]any)["targets"].(map[string]any)
	block := root["blocks"].([]any)[0].(map[string]any)
	sent := block["sentences"].([]any)[0].(map[string]any)
	if sent["words"] != json.Number("4") {
		t.Fatalf("sentence words = %v", sent["words"])
	}
	for _, tc := range []struct {
		name    string
		targets map[string]any
		want    map[string]float64
		source  bool
	}{
		{"document", doc, map[string]float64{
			"mean_sentence_length": 4, "flesch_kincaid_grade": -2.84, "max_sentence_length": 1,
			"paragraph_length.mean": 9, "paragraph_length.max": 7, "mtld": 1,
			"nominalization_density": 8, "mean_t_unit_length": 2, "clauses_per_t_unit": 3,
			"requirement_action_density": 4, "list_as_prose": 5,
			"entity_layer_churn.mean_distinct_entities": 1.5, "entity_layer_churn.transition_rate": -.75,
			"prose_comparison": 6, "diagrammable_prose": 7,
		}, true},
		{"section", sec, map[string]float64{
			"mean_sentence_length": 4, "flesch_kincaid_grade": -2.84, "mtld": 1,
			"mean_t_unit_length": 2, "clauses_per_t_unit": 3, "requirement_action_density": 4,
			"list_as_prose": 5, "entity_layer_churn.mean_distinct_entities": 1.5,
			"entity_layer_churn.transition_rate": -.75, "prose_comparison": 6, "diagrammable_prose": 7,
		}, false},
		{"block", block["targets"].(map[string]any), map[string]float64{
			"paragraph_length.max": 7, "nominalization_density": 1, "requirement_action_density": 2,
			"entity_layer_churn.mean_distinct_entities": 3, "entity_layer_churn.transition_rate": -.5,
			"prose_comparison": 4, "diagrammable_prose": 5,
		}, false},
		{"sentence", sent["targets"].(map[string]any), map[string]float64{
			"max_sentence_length": 1, "requirement_action_density": 2,
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			leaves := flattenTargetLeaves(tc.targets)
			if len(leaves) != len(tc.want) {
				t.Fatalf("leaves = %v; want %v", leaves, tc.want)
			}
			for key, diff := range tc.want {
				leaf, ok := leaves[key]
				if !ok {
					t.Errorf("missing %s", key)
					continue
				}
				wantTarget := json.Number("1")
				if key == "max_sentence_length" || key == "paragraph_length.max" {
					wantTarget = "3"
				}
				if leaf["target"] != wantTarget {
					t.Errorf("%s target = %v, want %v", key, leaf["target"], wantTarget)
				}
				got, err := leaf["diff"].(json.Number).Float64()
				if err != nil || math.Abs(got-diff) > 1e-12 {
					t.Errorf("%s diff = %v, want %v", key, leaf["diff"], diff)
				}
				if _, ok := leaf["source"]; ok != tc.source || (ok && leaf["source"] != "project") {
					t.Errorf("%s source = %v", key, leaf["source"])
				}
				if key == "max_sentence_length" || key == "paragraph_length.max" {
					for _, field := range []string{"target", "diff"} {
						if _, err := leaf[field].(json.Number).Int64(); err != nil {
							t.Errorf("%s.%s is not an integer: %v", key, field, leaf[field])
						}
					}
				}
			}
		})
	}
	// Struct field order is the metric order, not lexical map order.
	raw = raw[strings.Index(raw, `"document": {`):]
	raw = raw[strings.Index(raw, `"targets": {`):]
	if strings.Index(raw, `"mean_sentence_length": {`) > strings.Index(raw, `"max_sentence_length": {`) {
		t.Fatal("targets are not in metric order")
	}
}

func TestCogloadJSONTargetsUnmeasurableAndOmission(t *testing.T) {
	target := func(v any) preferences.Target { return preferences.Target{Value: v, Source: "user"} }
	prefs := preferences.PreferencesPayload{Targets: map[string]any{
		"mean_sentence_length": target(math.Copysign(0, -1)), "flesch_kincaid_grade": target(1.0),
		"mtld": target(1.0), "mean_t_unit_length": target(1.0), "clauses_per_t_unit": target(1.0),
		"requirement_action_density": target(1.0), "list_as_prose": target(1.0),
		"nominalization_density": target(1.0), "diagrammable_prose": target(1.0),
		"entity_layer_churn": map[string]any{"mean_distinct_entities": target(1.0), "transition_rate": target(1.0)},
	}}
	churn := cogload.EntityLayerChurn{Available: true, MeanDistinctEntities: 2, TransitionStatus: cogload.ChurnTooShort}
	report := cogload.Report{
		MTLD: cogload.MTLD{Status: cogload.MTLDTooShort}, EntityLayerChurn: churn,
		Sections: []cogload.Section{{MTLD: cogload.MTLD{Status: cogload.MTLDTooShort}, EntityLayerChurn: churn}},
		Blocks: []cogload.Block{{
			Nominalization:   cogload.BlockNominalization{Status: cogload.NominalizationTooShort},
			EntityLayerChurn: cogload.BlockEntityLayerChurn{Available: true, DistinctEntities: 2, TransitionStatus: cogload.ChurnTooShort},
			Sentences:        []cogload.Sentence{{Words: make([]cogload.Word, 2), ActionUnits: 5}},
		}},
	}
	root, raw := targetJSON(t, report, prefs)
	if strings.Contains(raw, `"target": -0`) || strings.Contains(raw, `"diff": -0`) {
		t.Fatal("signed zero in target output")
	}
	doc := root["document"].(map[string]any)["targets"].(map[string]any)
	sec := root["sections"].([]any)[0].(map[string]any)["targets"].(map[string]any)
	block := root["blocks"].([]any)[0].(map[string]any)
	sent := block["sentences"].([]any)[0].(map[string]any)
	for _, tc := range []struct {
		name       string
		targets    map[string]any
		unmeasured []string
	}{
		{"document", doc, []string{"flesch_kincaid_grade", "mtld", "mean_t_unit_length", "clauses_per_t_unit", "requirement_action_density", "list_as_prose", "entity_layer_churn.transition_rate", "diagrammable_prose"}},
		{"section", sec, []string{"flesch_kincaid_grade", "mtld", "mean_t_unit_length", "clauses_per_t_unit", "requirement_action_density", "list_as_prose", "entity_layer_churn.transition_rate", "diagrammable_prose"}},
		{"block", block["targets"].(map[string]any), []string{"nominalization_density", "requirement_action_density", "entity_layer_churn.transition_rate", "diagrammable_prose"}},
		{"sentence", sent["targets"].(map[string]any), []string{"requirement_action_density"}},
	} {
		leaves := flattenTargetLeaves(tc.targets)
		for _, key := range tc.unmeasured {
			if leaf, ok := leaves[key]; !ok || leaf["target"] == nil || leaf["diff"] != nil {
				t.Errorf("%s %s = %v; want target with no diff", tc.name, key, leaf)
			}
		}
	}
	for _, targets := range []map[string]any{doc, sec, block["targets"].(map[string]any)} {
		if leaf := flattenTargetLeaves(targets)["entity_layer_churn.mean_distinct_entities"]; leaf["diff"] != json.Number("1") {
			t.Errorf("measurable churn mean = %v", leaf)
		}
	}
	report.MTLD.Status = cogload.MTLDUndefined
	report.Sections[0].MTLD.Status = cogload.MTLDUndefined
	report.EntityLayerChurn.Available = false
	report.Sections[0].EntityLayerChurn.Available = false
	report.Blocks[0].EntityLayerChurn.Available = false
	unavailable, _ := targetJSON(t, report, prefs)
	for _, span := range []map[string]any{
		unavailable["document"].(map[string]any),
		unavailable["sections"].([]any)[0].(map[string]any),
		unavailable["blocks"].([]any)[0].(map[string]any),
	} {
		leaves := flattenTargetLeaves(span["targets"].(map[string]any))
		for _, key := range []string{"entity_layer_churn.mean_distinct_entities", "entity_layer_churn.transition_rate"} {
			if leaf := leaves[key]; leaf == nil || leaf["diff"] != nil {
				t.Errorf("unavailable churn %s = %v", key, leaf)
			}
		}
		if mtld := leaves["mtld"]; mtld != nil && mtld["diff"] != nil {
			t.Errorf("undefined MTLD = %v", mtld)
		}
	}
	for _, pref := range []preferences.PreferencesPayload{{}, {Targets: map[string]any{"paragraph_length": map[string]any{"mean": target(2.0)}}}} {
		root, _ := targetJSON(t, report, pref)
		payload := root["preferences"].(map[string]any)
		if payload["files"] == nil || payload["targets"] == nil {
			t.Fatalf("null preferences: %v", payload)
		}
		section := root["sections"].([]any)[0].(map[string]any)
		block := root["blocks"].([]any)[0].(map[string]any)
		sentence := block["sentences"].([]any)[0].(map[string]any)
		for name, span := range map[string]map[string]any{"section": section, "block": block, "sentence": sentence} {
			if _, exists := span["targets"]; exists {
				t.Fatalf("inapplicable %s targets emitted: %v", name, span["targets"])
			}
		}
		doc := root["document"].(map[string]any)
		if len(pref.Targets) == 0 {
			if _, exists := doc["targets"]; exists {
				t.Fatalf("empty document targets emitted: %v", doc["targets"])
			}
		} else {
			raw := doc["targets"].(map[string]any)
			if len(raw) != 1 {
				t.Fatalf("unexpected top-level document.targets keys: %v", raw)
			}
			pl, ok := raw["paragraph_length"].(map[string]any)
			if !ok || len(pl) != 1 || pl["mean"] == nil {
				t.Fatalf("unexpected paragraph_length target object: %v", raw)
			}
		}
	}
}

func targetJSON(t *testing.T, report cogload.Report, prefs preferences.PreferencesPayload) (map[string]any, string) {
	t.Helper()
	var out bytes.Buffer
	if err := writeCogloadJSON(&out, report, nil, prefs); err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(strings.NewReader(out.String()))
	decoder.UseNumber()
	var root map[string]any
	if err := decoder.Decode(&root); err != nil {
		t.Fatal(err)
	}
	return root, out.String()
}

func flattenTargetLeaves(targets map[string]any) map[string]map[string]any {
	leaves := make(map[string]map[string]any)
	for key, value := range targets {
		object := value.(map[string]any)
		if _, ok := object["target"]; ok {
			leaves[key] = object
			continue
		}
		for child, leaf := range flattenTargetLeaves(object) {
			leaves[key+"."+child] = leaf
		}
	}
	return leaves
}
