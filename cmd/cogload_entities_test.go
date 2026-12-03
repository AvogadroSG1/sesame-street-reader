package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func TestCogloadEntityChurnTableAndJSON(t *testing.T) {
	t.Parallel()
	metric := cogload.EntityLayerChurn{
		Available:            true,
		MeanDistinctEntities: 2,
		MaxDistinctEntities:  3,
		Transitions:          2,
		TransitionStatus:     cogload.ChurnOK,
		TransitionRate:       0.5,
		DensestEntitiesBlock: &cogload.DensestEntitiesBlock{DistinctEntities: 3, Line: 9, Text: "Knowledge Layer updates Trust Layer…"},
		MostTransitionsBlock: &cogload.MostTransitionsBlock{Transitions: 2, TransitionRate: 1, Line: 9, Text: "Knowledge Layer updates Trust Layer…"},
	}
	blockMetric := cogload.BlockEntityLayerChurn{
		Available: true, DistinctEntities: 2, Transitions: 1,
		TransitionStatus: cogload.ChurnOK, TransitionRate: 1,
	}
	report := cogload.Report{
		EntityLayerChurn: metric,
		Sections: []cogload.Section{{
			Title: "Alpha", Line: 1, EntityLayerChurn: metric,
		}},
		Blocks: []cogload.Block{{
			Line: 9, EntityLayerChurn: blockMetric,
			Sentences: []cogload.Sentence{{
				Line: 9, Text: "Knowledge Layer updates Trust Layer.",
				Entities:      []string{"Knowledge Layer", "Trust Layer"},
				PrimaryEntity: "Knowledge Layer",
			}},
		}},
	}
	out, err := writeCogloadTableToString(report, 2)
	if err != nil {
		t.Fatalf("writeCogloadTable() error = %v", err)
	}
	for _, want := range []string{"Entity / Layer Churn", "2.00 / 0.50", "2 transitions", "line 9", "most transitions 2"} {
		if !strings.Contains(out, want) {
			t.Errorf("table output does not contain %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "ENTITY CHURN") {
		t.Errorf("section table has no ENTITY CHURN column:\n%s", out)
	}

	var output bytes.Buffer
	if err := writeCogloadJSON(&output, report, nil, preferences.PreferencesPayload{}); err != nil {
		t.Fatalf("writeCogloadJSON() error = %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatalf("JSON output is invalid: %v\n%s", err, output.String())
	}
	document := got["document"].(map[string]any)["entity_layer_churn"].(map[string]any)
	if document["status"] != "ok" || document["mean_distinct_entities"] != float64(2) ||
		document["max_distinct_entities"] != float64(3) || document["transitions"] != float64(2) ||
		document["transition_status"] != "ok" || document["transition_rate"] != float64(0.5) {
		t.Errorf("document entity churn = %+v", document)
	}
	sections := got["sections"].([]any)
	if sections[0].(map[string]any)["entity_layer_churn"].(map[string]any)["transition_rate"] != float64(0.5) {
		t.Errorf("section entity churn = %+v", sections[0])
	}
	blocks := got["blocks"].([]any)
	block := blocks[0].(map[string]any)
	if block["entity_layer_churn"].(map[string]any)["distinct_entities"] != float64(2) {
		t.Errorf("block entity churn = %+v", block["entity_layer_churn"])
	}
	sentence := block["sentences"].([]any)[0].(map[string]any)
	if sentence["primary_entity"] != "Knowledge Layer" || !equalJSONStrings(sentence["entities"], []string{"Knowledge Layer", "Trust Layer"}) {
		t.Errorf("sentence entity fields = %+v", sentence)
	}
}

func TestCogloadUnavailableAndTooShortEntityChurnJSON(t *testing.T) {
	t.Parallel()
	unavailable := cogload.EntityLayerChurn{Reason: "GLiNER unavailable"}
	tooShort := cogload.EntityLayerChurn{Available: true, TransitionStatus: cogload.ChurnTooShort}
	unavailableBlock := cogload.BlockEntityLayerChurn{Reason: "GLiNER unavailable"}
	shortBlock := cogload.BlockEntityLayerChurn{Available: true, TransitionStatus: cogload.ChurnTooShort}
	var output bytes.Buffer
	if err := writeCogloadJSON(&output, cogload.Report{
		EntityLayerChurn: unavailable,
		Sections:         []cogload.Section{{EntityLayerChurn: tooShort}},
		Blocks: []cogload.Block{{
			EntityLayerChurn: unavailableBlock,
			Sentences:        []cogload.Sentence{{Line: 1, Text: "Alpha appears."}},
		}, {
			EntityLayerChurn: shortBlock,
			Sentences:        []cogload.Sentence{{Line: 2, Text: "Beta appears."}},
		}},
	}, nil, preferences.PreferencesPayload{}); err != nil {
		t.Fatalf("writeCogloadJSON() error = %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatalf("JSON output is invalid: %v", err)
	}
	doc := got["document"].(map[string]any)["entity_layer_churn"].(map[string]any)
	if doc["status"] != "unavailable" || doc["reason"] != "GLiNER unavailable" || doc["transition_rate"] != nil {
		t.Errorf("unavailable JSON = %+v", doc)
	}
	section := got["sections"].([]any)[0].(map[string]any)["entity_layer_churn"].(map[string]any)
	if section["transition_status"] != "too short" || section["transition_rate"] != nil {
		t.Errorf("too-short section JSON = %+v", section)
	}
	blocks := got["blocks"].([]any)
	unavailableJSON := blocks[0].(map[string]any)["entity_layer_churn"].(map[string]any)
	unavailableSentence := blocks[0].(map[string]any)["sentences"].([]any)[0].(map[string]any)
	if unavailableJSON["status"] != "unavailable" || unavailableSentence["entities"] != nil || unavailableSentence["primary_entity"] != nil {
		t.Errorf("unavailable block/sentence JSON = %+v / %+v", unavailableJSON, unavailableSentence)
	}
	shortJSON := blocks[1].(map[string]any)["entity_layer_churn"].(map[string]any)
	shortSentence := blocks[1].(map[string]any)["sentences"].([]any)[0].(map[string]any)
	if shortJSON["transition_status"] != "too short" || shortJSON["transition_rate"] != nil ||
		!equalJSONStrings(shortSentence["entities"], []string{}) || shortSentence["primary_entity"] != nil {
		t.Errorf("too-short block/sentence JSON = %+v / %+v", shortJSON, shortSentence)
	}
}

func writeCogloadTableToString(report cogload.Report, precision int) (string, error) {
	var output bytes.Buffer
	if err := writeCogloadTable(&output, report, precision); err != nil {
		return "", err
	}
	return output.String(), nil
}

func equalJSONStrings(value any, want []string) bool {
	got, ok := value.([]any)
	if !ok || len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
