package cmd

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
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
	// The VALUE column is as wide as "unavailable". The METRIC column is as wide as
	// "Prose Comparison & Pseudo-Table Density".
	want := "Document: 5 words, 2 sentences\n\n" +
		"METRIC                                         VALUE  BASIS\n" +
		"Mean Sentence Length                            2.50  2 sentences\n" +
		"Flesch-Kincaid Grade Level                      1.91  5 words, 2 sentences; 7 syllables in 5 prose words\n" +
		"Max Sentence Length                                3  line 5: Alpha words here.\n" +
		"Paragraph Length                                2.50  2 blocks; longest 3 words, line 5: Alpha words here.\n" +
		"MTLD                                       too short  5 eligible words\n" +
		"Nominalization Density                          0.00  0 of 5 words; 0 exempt\n" +
		"Mean T-Unit Length                       unavailable  the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'sesame-street-reader sidecar install'\n" +
		"Clauses per T-Unit                       unavailable  the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'sesame-street-reader sidecar install'\n" +
		"Requirement / Action Density             unavailable  the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'sesame-street-reader sidecar install'\n" +
		"List-as-Prose / Enumeration Density      unavailable  the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'sesame-street-reader sidecar install'\n" +
		"Entity / Layer Churn                     unavailable  the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'sesame-street-reader sidecar install'\n" +
		"Prose Comparison & Pseudo-Table Density         0.00  score 0.00 (0 markers, 0 slots, 0 spec tokens); 0 tables\n" +
		"Diagrammable Prose Density               unavailable  the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'sesame-street-reader sidecar install'\n\n" +
		"Sections: 2\n\n" +
		"LINE  SECTION     WORDS  SENTENCES  MEAN SENTENCE LENGTH  FK GRADE       MTLD  MEAN T-UNIT LENGTH  CLAUSES PER T-UNIT  ACTION DENSITY  LIST-AS-PROSE  ENTITY CHURN  PROSE COMPARISON  DIAGRAMMABLE\n" +
		"   1  (untitled)      2          1                  2.00      2.89  too short         unavailable         unavailable     unavailable    unavailable   unavailable              0.00   unavailable\n" +
		"   3  Alpha           3          1                  3.00      1.31  too short         unavailable         unavailable     unavailable    unavailable   unavailable              0.00   unavailable\n"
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

func TestCogloadJSONReportsActionDensityAndSentenceDetails(t *testing.T) {
	t.Parallel()
	densest := &cogload.DensestActionSentence{
		ActionUnits: 3,
		Line:        2,
		Text:        "Validate the input, persist the event, and emit…",
	}
	metric := cogload.RequirementActionDensity{
		Available: true,
		Value:     3,
		Total:     3,
		Densest:   densest,
	}
	blockMetric := cogload.BlockActionDensity{Available: true, Mean: 3, Max: 3, Total: 3}
	report := cogload.Report{
		RequirementActionDensity: metric,
		Sections: []cogload.Section{{
			Title:                    "Alpha",
			RequirementActionDensity: metric,
		}},
		Blocks: []cogload.Block{{
			Line:          2,
			Kind:          cogload.KindParagraph,
			Section:       0,
			ActionDensity: blockMetric,
			Sentences: []cogload.Sentence{{
				Line:        2,
				Text:        densest.Text,
				ActionUnits: 3,
			}},
		}},
	}
	var output bytes.Buffer
	if err := writeCogloadJSON(&output, report, nil, preferences.PreferencesPayload{}); err != nil {
		t.Fatalf("writeCogloadJSON() error = %v", err)
	}
	var got struct {
		Document struct {
			RequirementActionDensity struct {
				Status  string   `json:"status"`
				Value   *float64 `json:"value"`
				Total   *int     `json:"total"`
				Densest struct {
					ActionUnits int    `json:"action_units"`
					Line        int    `json:"line"`
					Text        string `json:"text"`
				} `json:"densest"`
			} `json:"requirement_action_density"`
		} `json:"document"`
		Sections []struct {
			RequirementActionDensity struct {
				Status string `json:"status"`
				Total  *int   `json:"total"`
			} `json:"requirement_action_density"`
		} `json:"sections"`
		Blocks []struct {
			RequirementActionDensity struct {
				Status string   `json:"status"`
				Mean   *float64 `json:"mean"`
				Max    *int     `json:"max"`
				Total  *int     `json:"total"`
			} `json:"requirement_action_density"`
			Sentences []struct {
				Line        int    `json:"line"`
				Text        string `json:"text"`
				ActionUnits *int   `json:"action_units"`
			} `json:"sentences"`
		} `json:"blocks"`
	}
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatalf("JSON output is invalid: %v\n%s", err, output.String())
	}
	document := got.Document.RequirementActionDensity
	if document.Status != "ok" || document.Value == nil || *document.Value != 3 ||
		document.Total == nil || *document.Total != 3 || document.Densest.ActionUnits != 3 ||
		document.Densest.Line != 2 || document.Densest.Text != densest.Text {
		t.Errorf("document action density = %+v, want populated status/value/count/densest", document)
	}
	if len(got.Sections) != 1 || got.Sections[0].RequirementActionDensity.Status != "ok" ||
		got.Sections[0].RequirementActionDensity.Total == nil || *got.Sections[0].RequirementActionDensity.Total != 3 {
		t.Errorf("section action density = %+v, want status ok and total 3", got.Sections)
	}
	if len(got.Blocks) != 1 {
		t.Fatalf("got %d blocks, want 1", len(got.Blocks))
	}
	block := got.Blocks[0]
	if block.RequirementActionDensity.Status != "ok" || block.RequirementActionDensity.Mean == nil ||
		*block.RequirementActionDensity.Mean != 3 || block.RequirementActionDensity.Max == nil ||
		*block.RequirementActionDensity.Max != 3 || block.RequirementActionDensity.Total == nil ||
		*block.RequirementActionDensity.Total != 3 {
		t.Errorf("block action density = %+v, want status ok, mean/max/total 3", block.RequirementActionDensity)
	}
	if len(block.Sentences) != 1 || block.Sentences[0].Line != 2 || block.Sentences[0].Text != densest.Text ||
		block.Sentences[0].ActionUnits == nil || *block.Sentences[0].ActionUnits != 3 {
		t.Errorf("block sentences = %+v, want line/text/action_units 2/expected/3", block.Sentences)
	}
}

func TestCogloadJSONOmitsUnavailableActionValues(t *testing.T) {
	t.Parallel()
	metric := cogload.RequirementActionDensity{Reason: "sidecar unavailable"}
	blockMetric := cogload.BlockActionDensity{Reason: "sidecar unavailable"}
	var output bytes.Buffer
	if err := writeCogloadJSON(&output, cogload.Report{
		RequirementActionDensity: metric,
		Sections: []cogload.Section{{
			RequirementActionDensity: metric,
		}},
		Blocks: []cogload.Block{{
			ActionDensity: blockMetric,
			Sentences:     []cogload.Sentence{{Line: 1, Text: "The service runs."}},
		}},
	}, nil, preferences.PreferencesPayload{}); err != nil {
		t.Fatalf("writeCogloadJSON() error = %v", err)
	}
	var got struct {
		Document struct {
			Action struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
				Total  *int     `json:"total"`
				Reason string   `json:"reason"`
			} `json:"requirement_action_density"`
		} `json:"document"`
		Blocks []struct {
			Action struct {
				Status string   `json:"status"`
				Mean   *float64 `json:"mean"`
				Max    *int     `json:"max"`
				Total  *int     `json:"total"`
				Reason string   `json:"reason"`
			} `json:"requirement_action_density"`
			Sentences []struct {
				ActionUnits *int `json:"action_units"`
			} `json:"sentences"`
		} `json:"blocks"`
	}
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatalf("JSON output is invalid: %v", err)
	}
	if got.Document.Action.Status != "unavailable" || got.Document.Action.Value != nil ||
		got.Document.Action.Total != nil || got.Document.Action.Reason != "sidecar unavailable" {
		t.Errorf("document action density = %+v, want unavailable without value/count", got.Document.Action)
	}
	if len(got.Blocks) != 1 || got.Blocks[0].Action.Status != "unavailable" ||
		got.Blocks[0].Action.Mean != nil || got.Blocks[0].Action.Max != nil ||
		got.Blocks[0].Action.Total != nil || got.Blocks[0].Action.Reason != "sidecar unavailable" {
		t.Errorf("block action density = %+v, want unavailable without mean/max/total", got.Blocks)
	}
	if len(got.Blocks) == 1 && (len(got.Blocks[0].Sentences) != 1 ||
		got.Blocks[0].Sentences[0].ActionUnits != nil) {
		t.Errorf("unavailable sentence action_units = %+v, want omitted", got.Blocks[0].Sentences)
	}
}

func TestCogloadTableShowsFleschKincaidGradeAfterMeanSentenceLength(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		source    string
		args      []string
		wantValue string
		wantBasis string
	}{
		{
			name:      "standard prose default precision",
			source:    "Complex documentation requires careful organization. The cat sat on a mat.\n",
			wantValue: "11.23",
			wantBasis: "11 words, 2 sentences; 23 syllables in 11 prose words",
		},
		{
			name:      "tiny document singular nouns and precision 1",
			source:    "Go.\n",
			args:      []string{"--precision", "1"},
			wantValue: "-3.4",
			wantBasis: "1 word, 1 sentence; 1 syllable in 1 prose word",
		},
		{
			name:      "empty document shows n/a",
			source:    "",
			wantValue: "n/a",
			wantBasis: "0 words, 0 sentences; 0 syllables in 0 prose words",
		},
		{
			name:      "code-only document shows n/a",
			source:    "`foo` 123 us-east-1.\n",
			wantValue: "n/a",
			wantBasis: "3 words, 1 sentence; 0 syllables in 0 prose words",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := writeTemp(t, "doc.md", tt.source)
			out, err := executeCogload(t, append(tt.args, path)...)
			if err != nil {
				t.Fatalf("cogload error = %v", err)
			}
			lines := strings.Split(out, "\n")
			meanIdx := slices.IndexFunc(lines, func(line string) bool {
				return strings.Contains(line, "Mean Sentence Length")
			})
			if meanIdx < 0 || meanIdx+1 >= len(lines) {
				t.Fatalf("missing Mean Sentence Length row in:\n%s", out)
			}
			fkLine := lines[meanIdx+1]
			for _, want := range []string{"Flesch-Kincaid Grade Level", tt.wantValue, tt.wantBasis} {
				if !strings.Contains(fkLine, want) {
					t.Errorf("line after Mean Sentence Length = %q, want %q", fkLine, want)
				}
			}
		})
	}
}

func TestCogloadJSONReportsFleschKincaidGrade(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "mixed.md", "The system uses `rate_limit` in us-east-1 for 100 requests per second.\n")
	out, err := executeCogload(t, "--json", path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	var got struct {
		Document struct {
			Words              int      `json:"words"`
			Sentences          int      `json:"sentences"`
			ProseWords         int      `json:"prose_words"`
			Syllables          int      `json:"syllables"`
			FleschKincaidGrade *float64 `json:"flesch_kincaid_grade"`
		} `json:"document"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out)
	}
	if got.Document.Words != 11 || got.Document.Sentences != 1 ||
		got.Document.ProseWords != 8 || got.Document.Syllables != 12 {
		t.Errorf("document counts = %+v, want words=11 sentences=1 prose_words=8 syllables=12", got.Document)
	}
	if got.Document.FleschKincaidGrade == nil {
		t.Fatalf("flesch_kincaid_grade omitted, want 6.4")
	}
	if diff := *got.Document.FleschKincaidGrade - 6.4; diff < -1e-9 || diff > 1e-9 {
		t.Errorf("flesch_kincaid_grade = %v, want 6.4", *got.Document.FleschKincaidGrade)
	}

	for _, tc := range []struct {
		name   string
		source string
	}{
		{name: "empty document", source: ""},
		{name: "code-only document", source: "`foo` 123 us-east-1.\n"},
	} {
		t.Run(tc.name+" omits flesch_kincaid_grade", func(t *testing.T) {
			t.Parallel()
			p := writeTemp(t, "unmeasurable.md", tc.source)
			jOut, err := executeCogload(t, "--json", p)
			if err != nil {
				t.Fatalf("cogload --json error = %v", err)
			}
			var doc struct {
				Document map[string]any `json:"document"`
			}
			if err := json.Unmarshal([]byte(jOut), &doc); err != nil {
				t.Fatalf("output is not valid JSON: %v\n%s", err, jOut)
			}
			if _, exists := doc.Document["flesch_kincaid_grade"]; exists {
				t.Errorf("document.flesch_kincaid_grade exists (%v), want omitted", doc.Document["flesch_kincaid_grade"])
			}
		})
	}
}

func TestCogloadSectionsFleschKincaidGradeTableAndJSON(t *testing.T) {
	t.Parallel()
	source := "Go.\n\n" +
		"# Complex\n\n" +
		"Complex documentation requires careful organization.\n\n" +
		"# Code Only\n\n" +
		"`foo` 123 us-east-1.\n\n" +
		"# Empty\n"
	path := writeTemp(t, "sections.md", source)

	jsonOut, err := executeCogload(t, "--json", path)
	if err != nil {
		t.Fatalf("cogload --json error = %v", err)
	}
	var got struct {
		Sections []struct {
			Title              string   `json:"title"`
			Words              int      `json:"words"`
			Sentences          int      `json:"sentences"`
			ProseWords         int      `json:"prose_words"`
			Syllables          int      `json:"syllables"`
			FleschKincaidGrade *float64 `json:"flesch_kincaid_grade"`
		} `json:"sections"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, jsonOut)
	}
	wantSections := []struct {
		title      string
		words      int
		sentences  int
		proseWords int
		syllables  int
		hasGrade   bool
		grade      float64
		prec2      string
		prec1      string
	}{
		{title: "", words: 1, sentences: 1, proseWords: 1, syllables: 1, hasGrade: true, grade: -3.4, prec2: "-3.40", prec1: "-3.4"},
		{title: "Complex", words: 5, sentences: 1, proseWords: 5, syllables: 17, hasGrade: true, grade: 26.48, prec2: "26.48", prec1: "26.5"},
		{title: "Code Only", words: 3, sentences: 1, proseWords: 0, syllables: 0, hasGrade: false, prec2: "n/a", prec1: "n/a"},
		{title: "Empty", words: 0, sentences: 0, proseWords: 0, syllables: 0, hasGrade: false, prec2: "n/a", prec1: "n/a"},
	}
	if len(got.Sections) != len(wantSections) {
		t.Fatalf("got %d sections, want %d:\n%s", len(got.Sections), len(wantSections), jsonOut)
	}
	for i, want := range wantSections {
		s := got.Sections[i]
		if s.Title != want.title || s.Words != want.words || s.Sentences != want.sentences ||
			s.ProseWords != want.proseWords || s.Syllables != want.syllables {
			t.Errorf("sections[%d] = %+v, want title=%q words=%d sentences=%d prose_words=%d syllables=%d",
				i, s, want.title, want.words, want.sentences, want.proseWords, want.syllables)
		}
		if !want.hasGrade {
			if s.FleschKincaidGrade != nil {
				t.Errorf("sections[%d].flesch_kincaid_grade = %v, want omitted", i, *s.FleschKincaidGrade)
			}
			continue
		}
		if s.FleschKincaidGrade == nil {
			t.Errorf("sections[%d].flesch_kincaid_grade omitted, want %v", i, want.grade)
			continue
		}
		if diff := *s.FleschKincaidGrade - want.grade; diff < -1e-9 || diff > 1e-9 {
			t.Errorf("sections[%d].flesch_kincaid_grade = %v, want %v", i, *s.FleschKincaidGrade, want.grade)
		}
	}

	for _, tc := range []struct {
		name      string
		args      []string
		precision int
	}{
		{name: "default precision", args: nil, precision: 2},
		{name: "precision 1", args: []string{"--precision", "1"}, precision: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tableOut, err := executeCogload(t, append(tc.args, path)...)
			if err != nil {
				t.Fatalf("cogload error = %v", err)
			}
			lines := strings.Split(tableOut, "\n")
			headerIdx := slices.IndexFunc(lines, func(line string) bool {
				return strings.Contains(line, "MEAN SENTENCE LENGTH  FK GRADE       MTLD")
			})
			if headerIdx < 0 {
				t.Fatalf("missing section header with FK GRADE between MEAN SENTENCE LENGTH and MTLD:\n%s", tableOut)
			}
			header := lines[headerIdx]
			fkEnd := strings.Index(header, "FK GRADE") + len("FK GRADE")
			for i, want := range wantSections {
				rowIdx := headerIdx + 1 + i
				if rowIdx >= len(lines) {
					t.Fatalf("missing section row %d in:\n%s", i, tableOut)
				}
				row := lines[rowIdx]
				expected := want.prec2
				if tc.precision == 1 {
					expected = want.prec1
				}
				var grade float64
				if got.Sections[i].FleschKincaidGrade != nil {
					grade = *got.Sections[i].FleschKincaidGrade
				}
				wantCell := fkGradeCell(got.Sections[i].FleschKincaidGrade != nil, grade, tc.precision)
				if wantCell != expected {
					t.Errorf("section %d fkGradeCell = %q, want %q", i, wantCell, expected)
				}
				// Right-alignment: the cell must end at the exact column where "FK GRADE" ends.
				if len(row) < fkEnd {
					t.Fatalf("row %d shorter than FK GRADE end %d: %q", i, fkEnd, row)
				}
				gotAligned := row[fkEnd-len("FK GRADE") : fkEnd]
				wantAligned := strings.Repeat(" ", len("FK GRADE")-len(wantCell)) + wantCell
				if gotAligned != wantAligned {
					t.Errorf("row %d FK GRADE cell = %q, want right-aligned %q\nrow: %q", i, gotAligned, wantAligned, row)
				}
			}
		})
	}
}

func TestFKGradeCellNormalizesNegativeZero(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		precision int
		want      string
	}{
		{precision: 0, want: "0"},
		{precision: 1, want: "0.0"},
		{precision: 2, want: "0.00"},
		{precision: 5, want: "-0.00143"},
	} {
		if got := fkGradeCell(true, -0.00143, tc.precision); got != tc.want {
			t.Errorf("fkGradeCell(true, -0.00143, %d) = %q, want %q", tc.precision, got, tc.want)
		}
	}
	if got := fkGradeCell(false, 0, 2); got != "n/a" {
		t.Errorf("fkGradeCell(false, 0, 2) = %q, want %q", got, "n/a")
	}

	// 68 monosyllabic words across 7 sentences gives FK grade -0.00142857...
	source := "Go go go go go go go go go go. Go go go go go go go go go go. " +
		"Go go go go go go go go go go. Go go go go go go go go go go. " +
		"Go go go go go go go go go go. Go go go go go go go go go. " +
		"Go go go go go go go go go.\n"
	path := writeTemp(t, "nearzero.md", source)

	jsonOut, err := executeCogload(t, "--json", path)
	if err != nil {
		t.Fatalf("cogload --json error = %v", err)
	}
	var got struct {
		Document struct {
			FleschKincaidGrade *float64 `json:"flesch_kincaid_grade"`
		} `json:"document"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, jsonOut)
	}
	if got.Document.FleschKincaidGrade == nil || *got.Document.FleschKincaidGrade >= 0 {
		t.Fatalf("json flesch_kincaid_grade = %v, want negative float", got.Document.FleschKincaidGrade)
	}

	for _, tc := range []struct {
		precision string
		want      string
		forbid    string
	}{
		{precision: "0", want: " 0 ", forbid: "-0"},
		{precision: "1", want: " 0.0 ", forbid: "-0.0"},
		{precision: "2", want: " 0.00 ", forbid: "-0.00"},
		{precision: "5", want: " -0.00143 ", forbid: ""},
	} {
		tableOut, err := executeCogload(t, "--precision", tc.precision, path)
		if err != nil {
			t.Fatalf("cogload --precision %s error = %v", tc.precision, err)
		}
		lines := strings.Split(tableOut, "\n")
		meanIdx := slices.IndexFunc(lines, func(line string) bool {
			return strings.Contains(line, "Mean Sentence Length")
		})
		if meanIdx < 0 || meanIdx+1 >= len(lines) {
			t.Fatalf("missing Mean Sentence Length row in:\n%s", tableOut)
		}
		fkLine := lines[meanIdx+1]
		if !strings.Contains(fkLine, tc.want) {
			t.Errorf("precision %s FK row = %q, want %q", tc.precision, fkLine, tc.want)
		}
		if tc.forbid != "" && strings.Contains(tableOut, tc.forbid) {
			t.Errorf("precision %s table contains %q:\n%s", tc.precision, tc.forbid, tableOut)
		}
	}
}
