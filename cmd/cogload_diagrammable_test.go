package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func TestCogloadDiagrammableProseTableAndJSON(t *testing.T) {
	t.Parallel()
	docMetric := cogload.DiagrammableProseDensity{
		Available:              true,
		Value:                  30.0,
		Score:                  6.0,
		RawScore:               6.0,
		ControlFlowUnits:       5,
		StateTransitionUnits:   0,
		EntityInteractionUnits: 0,
		Diagrams:               0,
		DiagramFreeSections:    1,
		DensestBlock: &cogload.DensestDiagrammableBlock{
			Score:            6.0,
			Value:            30.0,
			ControlFlowUnits: 5,
			Line:             3,
			Text:             "If the request fails, retry up to three…",
		},
		DensestSection: &cogload.DensestDiagrammableSection{
			Title:    "Retry & Failover Flow",
			Line:     1,
			Score:    6.0,
			Value:    30.0,
			Diagrams: 0,
		},
	}
	secMetric := cogload.DiagrammableProseDensity{
		Available:        true,
		Value:            30.0,
		Score:            6.0,
		RawScore:         6.0,
		ControlFlowUnits: 5,
		Diagrams:         0,
	}
	blockMetric := cogload.BlockDiagrammableProse{
		Available:        true,
		Value:            30.0,
		Score:            6.0,
		RawScore:         6.0,
		ControlFlowUnits: 5,
	}
	report := cogload.Report{
		Words:               20,
		Sentences:           2,
		DiagramFreeSections: 1,
		DiagrammableProse:   docMetric,
		Sections: []cogload.Section{{
			Title: "Retry & Failover Flow", Line: 1, Words: 20, Sentences: 2,
			DiagrammableProse: secMetric,
		}},
		Blocks: []cogload.Block{{
			Line: 3, Kind: cogload.KindParagraph, Section: 0, Words: 20,
			DiagrammableProse: blockMetric,
			Sentences:         []cogload.Sentence{{Line: 3, Text: "If the request fails, retry up to three times; otherwise, redirect to login."}},
		}},
	}

	out, err := writeCogloadTableToString(report, 2)
	if err != nil {
		t.Fatalf("writeCogloadTable() error = %v", err)
	}
	for _, want := range []string{
		"Diagrammable Prose Density",
		"30.00",
		"CF: 5, ST: 0, EI: 0; 0 diagrams; 1 diagram-free section",
		"worst block 6.00, line 3: If the request fails, retry up to three…",
		"worst section 6.00, line 1: Retry & Failover Flow",
		"DIAGRAMMABLE",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("table output does not contain %q:\n%s", want, out)
		}
	}

	var buf bytes.Buffer
	if err := writeCogloadJSON(&buf, report, nil, preferences.PreferencesPayload{}); err != nil {
		t.Fatalf("writeCogloadJSON() error = %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	doc := got["document"].(map[string]any)["diagrammable_prose"].(map[string]any)
	if doc["status"] != "ok" || doc["value"] != float64(30) || doc["score"] != float64(6) ||
		doc["raw_score"] != float64(6) || doc["control_flow_units"] != float64(5) ||
		doc["state_transition_units"] != float64(0) || doc["entity_interaction_units"] != float64(0) ||
		doc["diagrams"] != float64(0) || doc["diagram_free_sections"] != float64(1) {
		t.Errorf("document diagrammable_prose = %+v", doc)
	}
	if _, hasReason := doc["reason"]; hasReason {
		t.Errorf("ok diagrammable_prose should omit reason: %+v", doc)
	}
	if doc["densest_block"].(map[string]any)["line"] != float64(3) {
		t.Errorf("densest_block = %+v", doc["densest_block"])
	}
	if doc["densest_section"].(map[string]any)["title"] != "Retry & Failover Flow" {
		t.Errorf("densest_section = %+v", doc["densest_section"])
	}
	sec := got["sections"].([]any)[0].(map[string]any)["diagrammable_prose"].(map[string]any)
	if sec["status"] != "ok" || sec["value"] != float64(30) || sec["diagrams"] != float64(0) {
		t.Errorf("section diagrammable_prose = %+v", sec)
	}
	blk := got["blocks"].([]any)[0].(map[string]any)["diagrammable_prose"].(map[string]any)
	if blk["status"] != "ok" || blk["value"] != float64(30) || blk["control_flow_units"] != float64(5) {
		t.Errorf("block diagrammable_prose = %+v", blk)
	}
}

func TestCogloadDiagrammableProseUnavailableOmitsMetricFields(t *testing.T) {
	t.Parallel()
	unavailable := cogload.DiagrammableProseDensity{Reason: "GLiNER weights missing"}
	unavailableBlock := cogload.BlockDiagrammableProse{Reason: "GLiNER weights missing"}
	report := cogload.Report{
		DiagrammableProse: unavailable,
		Sections:          []cogload.Section{{Title: "Alpha", Line: 1, DiagrammableProse: unavailable}},
		Blocks:            []cogload.Block{{Line: 3, DiagrammableProse: unavailableBlock}},
	}

	out, err := writeCogloadTableToString(report, 2)
	if err != nil {
		t.Fatalf("writeCogloadTable() error = %v", err)
	}
	if !strings.Contains(out, "unavailable  GLiNER weights missing") {
		t.Errorf("table missing unavailable basis:\n%s", out)
	}

	var buf bytes.Buffer
	if err := writeCogloadJSON(&buf, report, nil, preferences.PreferencesPayload{}); err != nil {
		t.Fatalf("writeCogloadJSON() error = %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	for name, raw := range map[string]any{
		"document": got["document"].(map[string]any)["diagrammable_prose"],
		"section":  got["sections"].([]any)[0].(map[string]any)["diagrammable_prose"],
		"block":    got["blocks"].([]any)[0].(map[string]any)["diagrammable_prose"],
	} {
		obj := raw.(map[string]any)
		if obj["status"] != "unavailable" || obj["reason"] != "GLiNER weights missing" {
			t.Errorf("%s diagrammable_prose = %+v", name, obj)
		}
		if len(obj) != 2 {
			t.Errorf("%s unavailable diagrammable_prose has extra keys: %+v", name, obj)
		}
	}
}
