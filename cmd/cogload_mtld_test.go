package cmd

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
)

// mtldJSON is the mtld object of one Document or Section in cogload --json.
type mtldJSON struct {
	Status        string   `json:"status"`
	Value         *float64 `json:"value"`
	EligibleWords int      `json:"eligible_words"`
}

// cogloadMTLDs returns the Document's MTLD and each Section's, from --json output.
func cogloadMTLDs(t *testing.T, out string) (mtldJSON, []mtldJSON) {
	t.Helper()
	var payload struct {
		Document struct {
			MTLD mtldJSON `json:"mtld"`
		} `json:"document"`
		Sections []struct {
			MTLD mtldJSON `json:"mtld"`
		} `json:"sections"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, out)
	}
	sections := make([]mtldJSON, len(payload.Sections))
	for i, s := range payload.Sections {
		sections[i] = s.MTLD
	}
	return payload.Document.MTLD, sections
}

func TestCogloadJSONLeavesOutTheValueOfATooShortMTLD(t *testing.T) {
	t.Parallel()
	out, err := executeCogload(t, "--json", writeTemp(t, "doc.md", "Only a few words here.\n"))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if strings.Contains(out, `"value": null`) {
		t.Fatalf("stdout holds a null value:\n%s", out)
	}
	doc, sections := cogloadMTLDs(t, out)
	if doc.Status != "too_short" || doc.Value != nil || doc.EligibleWords != 5 {
		t.Fatalf("document MTLD = %+v, want too_short with no value over 5 words", doc)
	}
	if len(sections) != 1 || sections[0].Status != "too_short" || sections[0].Value != nil {
		t.Fatalf("section MTLD = %+v, want one too_short section with no value", sections)
	}
}

func TestCogloadJSONGivesTheValueOfAMeasuredMTLD(t *testing.T) {
	t.Parallel()
	// Fifteen copies of a 8-word sentence: 120 eligible Words of few types.
	text := strings.Repeat("Lake tree dog farm farm tree lake road.\n\n", 15)
	out, err := executeCogload(t, "--json", writeTemp(t, "doc.md", text))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	doc, _ := cogloadMTLDs(t, out)
	if doc.Status != "ok" || doc.Value == nil || *doc.Value <= 0 || doc.EligibleWords != 120 {
		t.Fatalf("document MTLD = %+v, want ok with a positive value over 120 Words", doc)
	}
}

func TestCogloadTableShowsUndefinedForAllDistinctWords(t *testing.T) {
	t.Parallel()
	// 100 different words, none repeated, so no factor completes.
	var words []string
	for i := range 100 {
		words = append(words, fmt.Sprintf("w%c%c", 'a'+i/26, 'a'+i%26))
	}
	text := strings.Join(words, " ") + ".\n"
	out, err := executeCogload(t, writeTemp(t, "doc.md", text))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if !strings.Contains(out, "MTLD") || !strings.Contains(out, "undefined") || !strings.Contains(out, "100 eligible words") {
		t.Fatalf("table does not show an undefined MTLD over 100 words:\n%s", out)
	}
}

func TestMTLDCellNamesEachStatus(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		m    cogload.MTLD
		want string
	}{
		{name: "ok shows the value", m: cogload.MTLD{Status: cogload.MTLDOK, Value: 7.53}, want: "7.53"},
		{name: "too short", m: cogload.MTLD{Status: cogload.MTLDTooShort}, want: "too short"},
		{name: "undefined", m: cogload.MTLD{Status: cogload.MTLDUndefined}, want: "undefined"},
		{name: "unknown status is a question mark", m: cogload.MTLD{Status: "surprise"}, want: "?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := mtldCell(tt.m, 2); got != tt.want {
				t.Fatalf("mtldCell() = %q, want %q", got, tt.want)
			}
		})
	}
}
