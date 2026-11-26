package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

const paragraphDoc = "One two three four five.\n\n- One two\n- One two three\n\n# Heading\n\n" +
	"One two three four five six seven eight nine ten.\n"

func TestCogloadTableShowsParagraphLength(t *testing.T) {
	t.Parallel()
	out, err := executeCogload(t, writeTemp(t, "doc.md", paragraphDoc))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	want := "4 blocks; longest 10 words, line 8: One two three four five six seven eight…"
	if !strings.Contains(out, want) {
		t.Fatalf("table has no paragraph basis %q:\n%s", want, out)
	}
	if got := fieldsOfRow(t, out, "Paragraph")[2]; got != "5.00" {
		t.Fatalf("Paragraph Length mean = %s, want 5.00\n%s", got, out)
	}
}

func TestCogloadTableParagraphLengthWithNoBlocks(t *testing.T) {
	t.Parallel()
	out, err := executeCogload(t, writeTemp(t, "empty.md", "# Only a heading\n"))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if !strings.Contains(out, "0 blocks") {
		t.Fatalf("table does not say there are no blocks:\n%s", out)
	}
	if got := fieldsOfRow(t, out, "Paragraph")[2]; got != "0.00" {
		t.Fatalf("Paragraph Length mean = %s, want 0.00\n%s", got, out)
	}
}

func TestCogloadJSONReportsParagraphLength(t *testing.T) {
	t.Parallel()
	type longest struct {
		Words int    `json:"words"`
		Line  int    `json:"line"`
		Text  string `json:"text"`
	}
	var got struct {
		Document struct {
			ParagraphLength struct {
				Blocks int     `json:"blocks"`
				Mean   float64 `json:"mean"`
				Max    longest `json:"max"`
			} `json:"paragraph_length"`
		} `json:"document"`
	}
	out, err := executeCogload(t, "--json", writeTemp(t, "doc.md", paragraphDoc))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON with numeric mean: %v\n%s", err, out)
	}
	want := longest{Words: 10, Line: 8, Text: "One two three four five six seven eight…"}
	if got.Document.ParagraphLength.Blocks != 4 || got.Document.ParagraphLength.Mean != 5 ||
		got.Document.ParagraphLength.Max != want {
		t.Fatalf("paragraph_length = %+v, want 4 blocks, mean 5, max %+v", got.Document.ParagraphLength, want)
	}

	out, err = executeCogload(t, "--json", writeTemp(t, "empty.md", ""))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if !strings.Contains(out, `"paragraph_length": {`) || strings.Contains(out, "NaN") {
		t.Fatalf("empty document paragraph_length malformed:\n%s", out)
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("empty output is not JSON: %v\n%s", err, out)
	}
	if got.Document.ParagraphLength.Blocks != 0 || got.Document.ParagraphLength.Mean != 0 ||
		got.Document.ParagraphLength.Max != (longest{}) {
		t.Fatalf("empty paragraph_length = %+v, want zeros", got.Document.ParagraphLength)
	}
}
