package cmd

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

// clausesReport is a Document with 12 Clauses in 8 T-units, whose densest T-unit
// has 3 Clauses on line 10, and a Section with 7 Clauses in 3 T-units.
func clausesReport() cogload.Report {
	return cogload.Report{
		Sections: []cogload.Section{{
			Title:           "Beta",
			Line:            5,
			ClausesPerTUnit: cogload.ClausesPerTUnit{Available: true, TUnits: 3, Clauses: 7, Value: 7.0 / 3.0},
		}},
		ClausesPerTUnit: cogload.ClausesPerTUnit{
			Available: true,
			TUnits:    8,
			Clauses:   12,
			Value:     1.5,
			Densest: &cogload.DensestTUnit{
				Clauses: 3,
				Line:    10,
				Text:    "The service that handles payments failed when the…",
			},
		},
	}
}

// rowOf returns the output line that starts with prefix, with its fields joined by
// single spaces, so that column padding does not matter.
func rowOf(t *testing.T, out, prefix string) string {
	t.Helper()
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, prefix) {
			return strings.Join(strings.Fields(line), " ")
		}
	}
	t.Fatalf("no row starts with %q in:\n%s", prefix, out)
	return ""
}

func TestCogloadTableShowsClausesPerTUnitRow(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	if err := writeCogloadTable(&out, clausesReport(), 2); err != nil {
		t.Fatalf("writeCogloadTable() error = %v", err)
	}
	want := "Clauses per T-Unit 1.50 12 clauses in 8 T-units; densest 3 clauses, line 10: The service that handles payments failed when the…"
	if got := rowOf(t, out.String(), "Clauses per T-Unit"); got != want {
		t.Fatalf("row = %q, want %q", got, want)
	}
}

func TestCogloadTableShowsClausesPerTUnitColumnForSections(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	if err := writeCogloadTable(&out, clausesReport(), 2); err != nil {
		t.Fatalf("writeCogloadTable() error = %v", err)
	}
	header := rowOf(t, out.String(), "LINE")
	if !strings.HasSuffix(header, "ACTION DENSITY LIST-AS-PROSE ENTITY CHURN PROSE COMPARISON DIAGRAMMABLE") {
		t.Fatalf("header = %q, want DIAGRAMMABLE after PROSE COMPARISON", header)
	}
	fields := fieldsOfRow(t, out.String(), "Beta")
	if got := fields[len(fields)-6]; got != "2.33" {
		t.Fatalf("Beta clauses per T-unit = %s, want 2.33\n%s", got, out.String())
	}
	if got := fields[len(fields)-5]; got != "unavailable" {
		t.Fatalf("Beta action density = %s, want unavailable without a sidecar\n%s", got, out.String())
	}
	if got := fields[len(fields)-4]; got != "unavailable" {
		t.Fatalf("Beta list-as-prose = %s, want unavailable without a sidecar\n%s", got, out.String())
	}
	if got := fields[len(fields)-3]; got != "unavailable" {
		t.Fatalf("Beta entity churn = %s, want unavailable without a sidecar\n%s", got, out.String())
	}
	if got := fields[len(fields)-2]; got != "0.00" {
		t.Fatalf("Beta prose comparison = %s, want 0.00\n%s", got, out.String())
	}
	if got := fields[len(fields)-1]; got != "unavailable" {
		t.Fatalf("Beta diagrammable = %s, want unavailable without a sidecar\n%s", got, out.String())
	}
}

func TestCogloadTableShowsNoDensestTUnitWithoutOne(t *testing.T) {
	t.Parallel()
	report := clausesReport()
	report.ClausesPerTUnit = cogload.ClausesPerTUnit{Available: true}
	var out bytes.Buffer
	if err := writeCogloadTable(&out, report, 2); err != nil {
		t.Fatalf("writeCogloadTable() error = %v", err)
	}
	want := "Clauses per T-Unit 0.00 0 clauses in 0 T-units"
	if got := rowOf(t, out.String(), "Clauses per T-Unit"); got != want {
		t.Fatalf("row = %q, want %q", got, want)
	}
}

// clausesJSON is the part of the --json object that holds Clauses per T-Unit.
type clausesJSON struct {
	Document struct {
		Clauses map[string]any `json:"clauses_per_t_unit"`
	} `json:"document"`
	Sections []struct {
		Clauses map[string]any `json:"clauses_per_t_unit"`
	} `json:"sections"`
}

func decodeClausesJSON(t *testing.T, report cogload.Report) clausesJSON {
	t.Helper()
	var out bytes.Buffer
	if err := writeCogloadJSON(&out, report, nil, preferences.PreferencesPayload{}); err != nil {
		t.Fatalf("writeCogloadJSON() error = %v", err)
	}
	var got clausesJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
	}
	return got
}

func TestCogloadJSONReportsClausesPerTUnit(t *testing.T) {
	t.Parallel()
	got := decodeClausesJSON(t, clausesReport())

	doc := got.Document.Clauses
	if doc["status"] != "ok" || doc["value"] != 1.5 {
		t.Fatalf("document clauses_per_t_unit = %v, want status ok and value 1.5", doc)
	}
	densest, ok := doc["densest"].(map[string]any)
	if !ok || densest["clauses"] != float64(3) || densest["line"] != float64(10) ||
		densest["text"] != "The service that handles payments failed when the…" {
		t.Fatalf("densest = %v, want 3 clauses, line 10", doc["densest"])
	}
	if len(got.Sections) != 1 {
		t.Fatalf("sections = %d, want 1", len(got.Sections))
	}
	section := got.Sections[0].Clauses
	if value, ok := section["value"].(float64); !ok || math.Abs(value-7.0/3.0) > 1e-9 || section["status"] != "ok" {
		t.Fatalf("section clauses_per_t_unit = %v, want status ok and value 2.33", section)
	}
	if _, ok := section["densest"]; ok {
		t.Fatalf("section clauses_per_t_unit has densest = %v, want none", section["densest"])
	}
}

func TestCogloadJSONOmitsDensestWithNoTUnits(t *testing.T) {
	t.Parallel()
	report := clausesReport()
	report.ClausesPerTUnit = cogload.ClausesPerTUnit{Available: true}
	doc := decodeClausesJSON(t, report).Document.Clauses
	if doc["status"] != "ok" || doc["value"] != float64(0) {
		t.Fatalf("document clauses_per_t_unit = %v, want status ok and value 0", doc)
	}
	if _, ok := doc["densest"]; ok {
		t.Fatalf("densest = %v, want it omitted with no T-units", doc["densest"])
	}
}

func TestCogloadJSONClausesPerTUnitUnavailable(t *testing.T) {
	t.Parallel()
	report := clausesReport()
	report.ClausesPerTUnit = cogload.ClausesPerTUnit{Reason: "the Python sidecar failed: boom"}
	report.Sections[0].ClausesPerTUnit = cogload.ClausesPerTUnit{Reason: "the Python sidecar failed: boom"}
	got := decodeClausesJSON(t, report)
	for name, m := range map[string]map[string]any{"document": got.Document.Clauses, "section": got.Sections[0].Clauses} {
		if m["status"] != "unavailable" || m["reason"] != "the Python sidecar failed: boom" {
			t.Errorf("%s clauses_per_t_unit = %v, want unavailable with the reason", name, m)
		}
		for _, key := range []string{"value", "densest"} {
			if _, ok := m[key]; ok {
				t.Errorf("%s clauses_per_t_unit has %s = %v, want none", name, key, m[key])
			}
		}
	}
}

func TestCogloadClausesPerTUnitIsUnavailableWithoutSidecar(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "It works.\n")
	out, err := executeCogload(t, "--json", path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	var got clausesJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v\n%s", err, out)
	}
	if got.Document.Clauses["status"] != "unavailable" {
		t.Fatalf("document clauses_per_t_unit = %v, want unavailable", got.Document.Clauses)
	}
}
