package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"
)

func TestTextTablePadsShortRowsAndDropsExtraCells(t *testing.T) {
	t.Parallel()
	table := textTable{
		columns: []tableColumn{{header: "A"}, {header: "B", right: true}, {header: "C"}},
		rows:    [][]string{{"x"}, {"yy", "1", "z", "extra"}},
	}
	var out bytes.Buffer
	w := &lineWriter{out: &out}
	table.write(w)
	if w.err != nil {
		t.Fatalf("write error = %v", w.err)
	}
	want := "A   B  C\n" +
		"x" + strings.Repeat(" ", 6) + "\n" +
		"yy  1  z\n"
	if out.String() != want {
		t.Fatalf("table = %q, want %q", out.String(), want)
	}
}

func TestCogloadTableAlignsEastAsianWideTitles(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "# 日本語\n\nOne two.\n")
	out, err := executeCogload(t, path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	// 日本語 is six terminal columns wide, so its column is seven wide.
	want := "LINE  SECTION  WORDS  SENTENCES  MEAN SENTENCE LENGTH  FK GRADE       MTLD  MEAN T-UNIT LENGTH  CLAUSES PER T-UNIT  ACTION DENSITY  LIST-AS-PROSE  ENTITY CHURN  PROSE COMPARISON  DIAGRAMMABLE\n" +
		"   1  日本語       2          1                  2.00     -3.01  too short         unavailable         unavailable     unavailable    unavailable   unavailable              0.00   unavailable\n"
	if !strings.Contains(out, want) {
		t.Fatalf("table does not align wide titles:\n%s\nwant rows:\n%s", out, want)
	}
}

func TestCogloadTableShowsControlCharactersAsQuestionMarks(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md", "# \x1b[31mRed\x1b[0m\n\nPlain \x1b[1mbold\x1b[0m words here.\n")
	out, err := executeCogload(t, path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if strings.ContainsRune(out, '\x1b') {
		t.Fatalf("table still contains an escape character:\n%q", out)
	}
	for _, want := range []string{"?[31mRed?[0m", "line 3: Plain ?[1mbold?[0m words here."} {
		if !strings.Contains(out, want) {
			t.Errorf("table does not contain %q:\n%s", want, out)
		}
	}
}

func TestCogloadTableShowsLongestSentence(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "doc.md",
		"Short one here.\nThis second sentence is the longest of them all.\n\nTiny.\n")
	out, err := executeCogload(t, path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	// The VALUE column is as wide as "unavailable", the Mean T-Unit Length of this
	// Document with no sidecar.
	want := "Max Sentence Length" + strings.Repeat(" ", 32) + "9  line 2: This second sentence is the longest of them…"
	if !strings.Contains(out, want) {
		t.Fatalf("table has no longest-sentence row %q:\n%s", want, out)
	}
}

func TestCogloadTableLongestSentenceWithNoSentences(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "empty.md", "# Only a heading\n")
	out, err := executeCogload(t, path)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if !strings.Contains(out, "no sentences") {
		t.Fatalf("table does not say there are no sentences:\n%s", out)
	}
}

func TestCogloadJSONReportsMaxSentenceLength(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   struct {
			Words int    `json:"words"`
			Line  int    `json:"line"`
			Text  string `json:"text"`
		}
	}{
		{
			name:   "longest sentence with ellipsis",
			source: "Short one here.\nThis second sentence is the longest of them all.\n\nTiny.\n",
			want: struct {
				Words int    `json:"words"`
				Line  int    `json:"line"`
				Text  string `json:"text"`
			}{Words: 9, Line: 2, Text: "This second sentence is the longest of them…"},
		},
		{
			name:   "empty document",
			source: "",
			want: struct {
				Words int    `json:"words"`
				Line  int    `json:"line"`
				Text  string `json:"text"`
			}{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := writeTemp(t, "doc.md", tt.source)
			out, err := executeCogload(t, "--json", path)
			if err != nil {
				t.Fatalf("cogload error = %v", err)
			}
			var got struct {
				Document struct {
					MaxSentenceLength struct {
						Words int    `json:"words"`
						Line  int    `json:"line"`
						Text  string `json:"text"`
					} `json:"max_sentence_length"`
				} `json:"document"`
			}
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("output is not JSON: %v\n%s", err, out)
			}
			if got.Document.MaxSentenceLength != tt.want {
				t.Fatalf("max_sentence_length = %+v, want %+v", got.Document.MaxSentenceLength, tt.want)
			}
		})
	}
}

func TestCogloadWidthHelperMeasuresTerminalColumns(t *testing.T) {
	t.Parallel()
	if got := runewidth.StringWidth("日本語"); got != 6 {
		t.Fatalf("StringWidth(日本語) = %d, want 6", got)
	}
}
