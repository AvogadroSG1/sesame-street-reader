package cmd

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// executeCogload executes a fresh cogload command so flag state never leaks between
// cases. It returns stdout and the Execute error.
func executeCogload(t *testing.T, args ...string) (string, error) {
	t.Helper()
	command := newCogloadCommand()
	var stdout bytes.Buffer
	command.SetOut(&stdout)
	command.SetErr(&stdout)
	command.SetArgs(args)
	err := command.Execute()
	return stdout.String(), err
}

func TestCogloadTableShowsDocumentAndSections(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "Intro words.\n\n# Alpha\n\nAlpha words here.\n")
	out, err := executeCogload(t, path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	// The VALUE column is as wide as "unavailable", the Mean T-Unit Length of this
	// Document with no sidecar. The METRIC column is as wide as "Nominalization Density".
	want := "Document: 5 words, 2 sentences\n\n" +
		"METRIC                        VALUE  BASIS\n" +
		"Mean Sentence Length           2.50  2 sentences\n" +
		"Max Sentence Length               3  line 5: Alpha words here.\n" +
		"Paragraph Length               2.50  2 blocks; longest 3 words, line 5: Alpha words here.\n" +
		"MTLD                      too short  5 eligible words\n" +
		"Nominalization Density         0.00  0 of 5 words; 0 exempt\n" +
		"Mean T-Unit Length      unavailable  the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'mise run setup'\n" +
		"Clauses per T-Unit      unavailable  the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'mise run setup'\n\n" +
		"Sections: 2\n\n" +
		"LINE  SECTION     WORDS  SENTENCES  MEAN SENTENCE LENGTH       MTLD  MEAN T-UNIT LENGTH  CLAUSES PER T-UNIT\n" +
		"   1  (untitled)      2          1                  2.00  too short         unavailable         unavailable\n" +
		"   3  Alpha           3          1                  3.00  too short         unavailable         unavailable\n"
	if out != want {
		t.Fatalf("table = %q, want %q", out, want)
	}
}

// fieldsOfRow returns the whitespace-separated fields of the first output line
// that has word as one of its fields.
func fieldsOfRow(t *testing.T, out, word string) []string {
	t.Helper()
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if slices.Contains(fields, word) {
			return fields
		}
	}
	t.Fatalf("no table row contains %q in:\n%s", word, out)
	return nil
}

func TestCogloadTableReportsMeanSentenceLengthAtPrecision(t *testing.T) {
	t.Parallel()
	// The untitled Section has 6 Words in 2 Sentences, Alpha has 10 Words in 2,
	// and the Document has 16 Words in 4.
	path := writeTemp(t, "doc.md",
		"Intro has four words. Short one.\n\n# Alpha\n\nOne two three four five six. One two three four.\n")
	tests := []struct {
		name          string
		args          []string
		document      string
		documentCount string
		alpha         string
		untitled      string
	}{
		{name: "default is two decimals", args: nil, document: "4.00", documentCount: "4", alpha: "5.00", untitled: "3.00"},
		{name: "zero decimals", args: []string{"--precision", "0"}, document: "4", documentCount: "4", alpha: "5", untitled: "3"},
		{name: "four decimals", args: []string{"--precision", "4"}, document: "4.0000", documentCount: "4", alpha: "5.0000", untitled: "3.0000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out, err := executeCogload(t, append(tt.args, path)...)
			if err != nil {
				t.Fatalf("cogload error = %v", err)
			}
			document := fieldsOfRow(t, out, "Mean")
			// Fields: Mean Sentence Length VALUE COUNT sentences
			if got := document[3]; got != tt.document {
				t.Errorf("Document Mean Sentence Length = %s, want %s\n%s", got, tt.document, out)
			}
			if got := document[4]; got != tt.documentCount {
				t.Errorf("Document sentence count = %s, want %s\n%s", got, tt.documentCount, out)
			}
			alpha := fieldsOfRow(t, out, "Alpha")
			// Fields: LINE SECTION WORDS SENTENCES MEAN
			if got := alpha[4]; got != tt.alpha {
				t.Errorf("Alpha mean = %s, want %s\n%s", got, tt.alpha, out)
			}
			untitled := fieldsOfRow(t, out, "(untitled)")
			if got := untitled[4]; got != tt.untitled {
				t.Errorf("untitled mean = %s, want %s\n%s", got, tt.untitled, out)
			}
		})
	}
}

func TestCogloadTableShowsZeroForNoSentences(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "empty.md", "")
	out, err := executeCogload(t, path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if strings.Contains(out, "NaN") {
		t.Fatalf("table has NaN:\n%s", out)
	}
	if got := fieldsOfRow(t, out, "Mean")[3]; got != "0.00" {
		t.Fatalf("Document Mean Sentence Length = %s, want 0.00\n%s", got, out)
	}
}

func TestCogloadPrecisionMustBeNonNegative(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "Words.\n")
	_, err := executeCogload(t, "--precision", "-1", path)
	if err == nil {
		t.Fatal("cogload error = nil, want usage error")
	}
	if got := ExitCode(err); got != exitUsage {
		t.Fatalf("ExitCode() = %d, want %d (err: %v)", got, exitUsage, err)
	}
}

func TestCogloadJSONReportsMeanSentenceLength(t *testing.T) {
	t.Parallel()
	// Document: 10 Words in 3 Sentences. Untitled: 4 in 1. Alpha: 6 in 2.
	// Empty: no Words and no Sentences.
	path := writeTemp(t, "doc.md",
		"One two three four.\n\n# Alpha\n\nOne two. Three four five six.\n\n# Empty\n")
	out, err := executeCogload(t, "--json", path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	// Decoding into float64 fields also checks the values are plain JSON numbers.
	var got struct {
		Document struct {
			MeanSentenceLength float64 `json:"mean_sentence_length"`
		} `json:"document"`
		Sections []struct {
			MeanSentenceLength float64 `json:"mean_sentence_length"`
		} `json:"sections"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON with numeric means: %v\n%s", err, out)
	}
	if want := 10.0 / 3.0; got.Document.MeanSentenceLength != want {
		t.Errorf("document mean = %v, want %v", got.Document.MeanSentenceLength, want)
	}
	wantSections := []float64{4, 3, 0}
	if len(got.Sections) != len(wantSections) {
		t.Fatalf("got %d sections, want %d:\n%s", len(got.Sections), len(wantSections), out)
	}
	for i, want := range wantSections {
		if got := got.Sections[i].MeanSentenceLength; got != want {
			t.Errorf("section %d mean = %v, want %v", i, got, want)
		}
	}
	if strings.Contains(out, `"mean_sentence_length": null`) || strings.Contains(out, `"mean_sentence_length": "`) {
		t.Fatalf("mean_sentence_length is not a plain number:\n%s", out)
	}
}

func TestCogloadJSONIsOneObject(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "# Alpha\n\n- one two\n")
	out, err := executeCogload(t, "--json", path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	var got struct {
		Document struct {
			Words     int `json:"words"`
			Sentences int `json:"sentences"`
		} `json:"document"`
		Sections []struct {
			Title     string `json:"title"`
			Line      int    `json:"line"`
			Sentences int    `json:"sentences"`
			Words     int    `json:"words"`
		} `json:"sections"`
		Blocks []struct {
			Line    int    `json:"line"`
			Kind    string `json:"kind"`
			Section int    `json:"section"`
			Words   int    `json:"words"`
		} `json:"blocks"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if got.Document.Words != 2 || got.Document.Sentences != 1 {
		t.Errorf("document = %+v, want 2 words and 1 sentence", got.Document)
	}
	if len(got.Sections) != 1 || got.Sections[0].Title != "Alpha" || got.Sections[0].Line != 1 ||
		got.Sections[0].Words != 2 || got.Sections[0].Sentences != 1 {
		t.Errorf("sections = %+v, want one Alpha section at line 1 with 2 words and 1 sentence", got.Sections)
	}
	if len(got.Blocks) != 1 || got.Blocks[0].Kind != "list_item" || got.Blocks[0].Line != 3 || got.Blocks[0].Section != 0 {
		t.Errorf("blocks = %+v, want one list_item at line 3 in section 0", got.Blocks)
	}
}

func TestCogloadJSONPrintsEmptyListsAsArrays(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "empty.md", "# Only a heading\n")
	out, err := executeCogload(t, "--json", path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if !strings.Contains(out, `"blocks": []`) {
		t.Fatalf("output has no empty blocks array:\n%s", out)
	}
}

func TestCogloadRequiresExactlyOneFile(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "Words.\n")
	tests := []struct {
		name string
		args []string
	}{
		{name: "no file", args: nil},
		{name: "two files", args: []string{path, path}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := executeCogload(t, tt.args...)
			if err == nil {
				t.Fatal("cogload error = nil, want usage error")
			}
			if got := ExitCode(err); got != exitUsage {
				t.Fatalf("ExitCode() = %d, want %d (err: %v)", got, exitUsage, err)
			}
		})
	}
}

func TestCogloadRuntimeErrorsNameTheFile(t *testing.T) {
	t.Parallel()
	invalid := writeTemp(t, "bad.md", "\xff\xfe not utf-8")
	tests := []struct {
		name string
		path string
	}{
		{name: "missing file", path: filepath.Join(t.TempDir(), "absent.md")},
		{name: "invalid utf-8", path: invalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := executeCogload(t, tt.path)
			if err == nil {
				t.Fatal("cogload error = nil, want runtime error")
			}
			if !strings.Contains(err.Error(), tt.path) {
				t.Errorf("error %q does not name %s", err, tt.path)
			}
			if got := ExitCode(err); got != exitFailure {
				t.Fatalf("ExitCode() = %d, want %d (err: %v)", got, exitFailure, err)
			}
		})
	}
}

func TestCogloadCommandRecordsSpanThroughRootHooks(t *testing.T) {
	exporter := installTestExporter(t)
	path := writeTemp(t, "doc.md", "Words here.\n")

	if err := executeRoot(t, "cogload", "--json", path); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	spans := exporter.GetSpans()
	if len(spans) != 2 {
		t.Fatalf("exported %d spans, want 2 (command span and cogload.analyze)", len(spans))
	}
	names := map[string]bool{}
	for _, span := range spans {
		names[span.Name] = true
	}
	for _, want := range []string{"cogload", "cogload.analyze"} {
		if !names[want] {
			t.Fatalf("exported span names %v, missing %q", names, want)
		}
	}
}
