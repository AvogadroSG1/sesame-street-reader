package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func TestCogloadTableShowsEnumerationDensity(t *testing.T) {
	t.Parallel()
	densest := &cogload.DensestEnumerationSentence{
		InlineEnumerations: 2,
		MaxItems:           4,
		Line:               3,
		Text:               "Track CPU, memory, disk, and network.",
	}
	report := cogload.Report{
		Words:     10,
		Sentences: 2,
		ListAsProse: cogload.ListAsProse{
			Available:           true,
			Value:               50,
			EnumeratedSentences: 1,
			InlineEnumerations:  2,
			Densest:             densest,
		},
		Sections: []cogload.Section{{
			Title:       "Alpha",
			ListAsProse: cogload.ListAsProse{Available: true, Value: 50},
		}},
	}
	var output bytes.Buffer
	if err := writeCogloadTable(&output, report, 2); err != nil {
		t.Fatalf("writeCogloadTable() error = %v", err)
	}
	for _, want := range []string{
		"List-as-Prose / Enumeration Density",
		"50.00",
		"1 of 2 sentences (2 enumerations); densest 2 enumerations (max 4 items), line 3:",
		"LIST-AS-PROSE",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("table output does not contain %q:\n%s", want, output.String())
		}
	}
}

func TestCogloadJSONReportsEnumerationDensity(t *testing.T) {
	t.Parallel()
	text := "Track CPU, memory, disk, and network."
	report := cogload.Report{
		Sentences: 2,
		ListAsProse: cogload.ListAsProse{
			Available:           true,
			Value:               50,
			EnumeratedSentences: 1,
			InlineEnumerations:  2,
			Densest: &cogload.DensestEnumerationSentence{
				InlineEnumerations: 2,
				MaxItems:           4,
				Line:               3,
				Text:               text,
			},
		},
		Sections: []cogload.Section{{ListAsProse: cogload.ListAsProse{
			Available:           true,
			Value:               50,
			EnumeratedSentences: 1,
			InlineEnumerations:  2,
		}}},
		Blocks: []cogload.Block{{
			ListAsProse: cogload.BlockListAsProse{
				Available:           true,
				EnumeratedSentences: 1,
				InlineEnumerations:  2,
			},
			Sentences: []cogload.Sentence{{
				Line:               3,
				Text:               text,
				InlineEnumerations: []cogload.InlineEnumeration{{Items: 3}, {Items: 4}},
			}},
		}},
	}
	var output bytes.Buffer
	if err := writeCogloadJSON(&output, report, nil, preferences.PreferencesPayload{}); err != nil {
		t.Fatalf("writeCogloadJSON() error = %v", err)
	}
	var got struct {
		Document struct {
			ListAsProse struct {
				Status              string   `json:"status"`
				Value               *float64 `json:"value"`
				EnumeratedSentences *int     `json:"enumerated_sentences"`
				InlineEnumerations  *int     `json:"inline_enumerations"`
				Densest             struct {
					InlineEnumerations int    `json:"inline_enumerations"`
					MaxItems           int    `json:"max_items"`
					Line               int    `json:"line"`
					Text               string `json:"text"`
				} `json:"densest"`
			} `json:"list_as_prose"`
		} `json:"document"`
		Sections []struct {
			ListAsProse struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"list_as_prose"`
		} `json:"sections"`
		Blocks []struct {
			ListAsProse struct {
				Status              string `json:"status"`
				EnumeratedSentences *int   `json:"enumerated_sentences"`
				InlineEnumerations  *int   `json:"inline_enumerations"`
			} `json:"list_as_prose"`
			Sentences []struct {
				InlineEnumerations *int `json:"inline_enumerations"`
			} `json:"sentences"`
		} `json:"blocks"`
	}
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatalf("JSON output is invalid: %v\n%s", err, output.String())
	}
	document := got.Document.ListAsProse
	if document.Status != "ok" || document.Value == nil || *document.Value != 50 ||
		document.EnumeratedSentences == nil || *document.EnumeratedSentences != 1 ||
		document.InlineEnumerations == nil || *document.InlineEnumerations != 2 ||
		document.Densest.InlineEnumerations != 2 || document.Densest.MaxItems != 4 ||
		document.Densest.Line != 3 || document.Densest.Text != text {
		t.Errorf("document list_as_prose = %+v, want populated summary and densest Sentence", document)
	}
	if len(got.Sections) != 1 || got.Sections[0].ListAsProse.Status != "ok" ||
		got.Sections[0].ListAsProse.Value == nil || *got.Sections[0].ListAsProse.Value != 50 {
		t.Errorf("section list_as_prose = %+v, want status ok and value 50", got.Sections)
	}
	if len(got.Blocks) != 1 || got.Blocks[0].ListAsProse.Status != "ok" ||
		got.Blocks[0].ListAsProse.EnumeratedSentences == nil || *got.Blocks[0].ListAsProse.EnumeratedSentences != 1 ||
		got.Blocks[0].ListAsProse.InlineEnumerations == nil || *got.Blocks[0].ListAsProse.InlineEnumerations != 2 ||
		len(got.Blocks[0].Sentences) != 1 || got.Blocks[0].Sentences[0].InlineEnumerations == nil ||
		*got.Blocks[0].Sentences[0].InlineEnumerations != 2 {
		t.Errorf("block list_as_prose = %+v, want available summary and sentence count", got.Blocks)
	}
}

func TestCogloadJSONOmitsUnavailableEnumerationCounts(t *testing.T) {
	t.Parallel()
	reason := "spaCy is unavailable"
	var output bytes.Buffer
	if err := writeCogloadJSON(&output, cogload.Report{
		ListAsProse: cogload.ListAsProse{Reason: reason},
		Sections:    []cogload.Section{{ListAsProse: cogload.ListAsProse{Reason: reason}}},
		Blocks: []cogload.Block{{
			ListAsProse: cogload.BlockListAsProse{Reason: reason},
			Sentences:   []cogload.Sentence{{Text: "A sentence."}},
		}},
	}, nil, preferences.PreferencesPayload{}); err != nil {
		t.Fatalf("writeCogloadJSON() error = %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(output.Bytes(), &payload); err != nil {
		t.Fatalf("JSON output is invalid: %v\n%s", err, output.String())
	}
	document := payload["document"].(map[string]any)["list_as_prose"].(map[string]any)
	block := payload["blocks"].([]any)[0].(map[string]any)
	blockMetric := block["list_as_prose"].(map[string]any)
	sentence := block["sentences"].([]any)[0].(map[string]any)
	if document["status"] != "unavailable" || document["reason"] != reason || document["value"] != nil {
		t.Errorf("document list_as_prose = %v, want unavailable without value", document)
	}
	if blockMetric["status"] != "unavailable" || blockMetric["reason"] != reason ||
		blockMetric["enumerated_sentences"] != nil || sentence["inline_enumerations"] != nil {
		t.Errorf("block list_as_prose = %v, sentence = %v, want omitted counts", blockMetric, sentence)
	}
}
