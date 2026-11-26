package cogload

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

// sentenceTexts analyses source and returns the text of each Sentence in order.
func sentenceTexts(t *testing.T, source string) []string {
	t.Helper()
	report, err := Analyze([]byte(source))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	var texts []string
	for _, block := range report.Blocks {
		for _, s := range block.Sentences {
			texts = append(texts, s.Text)
		}
	}
	return texts
}

func TestSentenceSplitting(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "empty input has no sentences",
			source: "",
			want:   nil,
		},
		{
			name:   "a run of punctuation alone is not a sentence",
			source: "...",
			want:   nil,
		},
		{
			name:   "the end of a block ends a sentence with no terminator",
			source: "Done",
			want:   []string{"Done"},
		},
		{
			name:   "a zero-word run before a sentence is dropped",
			source: "!!! Hello.",
			want:   []string{"Hello."},
		},
		{
			name:   "a period in an abbreviation does not end a sentence",
			source: "Use e.g. this. Then go.",
			want:   []string{"Use e.g. this.", "Then go."},
		},
		{
			name:   "a never-final abbreviation before a capital does not end a sentence",
			source: "Mr. Smith arrived. He sat.",
			want:   []string{"Mr. Smith arrived.", "He sat."},
		},
		{
			name:   "a sometimes-final abbreviation ends a sentence before an uppercase word",
			source: "We left at 5 p.m. Then rain fell.",
			want:   []string{"We left at 5 p.m.", "Then rain fell."},
		},
		{
			name:   "a sometimes-final abbreviation before a lowercase word does not end a sentence",
			source: "We left at 5 p.m. and rain fell.",
			want:   []string{"We left at 5 p.m. and rain fell."},
		},
		{
			name:   "a sometimes-final abbreviation at the end of a block ends a sentence",
			source: "We use the U.S.",
			want:   []string{"We use the U.S."},
		},
		{
			name:   "No. before a number does not end a sentence",
			source: "No. 5 is it.",
			want:   []string{"No. 5 is it."},
		},
		{
			name:   "No. before an uppercase word ends a sentence",
			source: "No. It works!",
			want:   []string{"No.", "It works!"},
		},
		{
			name:   "a parenthesised abbreviation does not end a sentence",
			source: "(e.g.) more words.",
			want:   []string{"(e.g.) more words."},
		},
		{
			name:   "decimals and versions do not end a sentence",
			source: "Latency rose 3.5 percent. Version v1.2 fixed it.",
			want:   []string{"Latency rose 3.5 percent.", "Version v1.2 fixed it."},
		},
		{
			name:   "a period inside a dotted name does not end a sentence",
			source: "Edit config.yaml and example.com",
			want:   []string{"Edit config.yaml and example.com"},
		},
		{
			name:   "a period ending a dotted name at a word boundary ends a sentence",
			source: "Visit example.com. Then stop.",
			want:   []string{"Visit example.com.", "Then stop."},
		},
		{
			name:   "closing quotes after a terminator still end the sentence",
			source: `He said "stop." Then left.`,
			want:   []string{`He said "stop."`, "Then left."},
		},
		{
			name:   "an ellipsis ends a sentence",
			source: "Wait... Then go.",
			want:   []string{"Wait...", "Then go."},
		},
		{
			name:   "a mixed run of terminators ends a sentence",
			source: "Really?! Yes.",
			want:   []string{"Really?!", "Yes."},
		},
		{
			name:   "a Code Span followed by a period ends a sentence",
			source: "Run `make`. Done now",
			want:   []string{"Run `make`.", "Done now"},
		},
		{
			name:   "contractions and questions",
			source: "Don't panic! Is it down? It isn't.",
			want:   []string{"Don't panic!", "Is it down?", "It isn't."},
		},
		{
			name:   "a quote after a question ends the sentence and pins two Sentences",
			source: `"Is it?" she asked.`,
			want:   []string{`"Is it?"`, "she asked."},
		},
		{
			name:   "a number with a period is not a list marker, so it ends a Sentence",
			source: "Step 1. Install it.",
			want:   []string{"Step 1.", "Install it."},
		},
		{
			name:   "a spaced em dash stays in the Sentence text",
			source: "Use v2 — not v1.",
			want:   []string{"Use v2 — not v1."},
		},
		{
			name:   "the Sentence text is the visible text, with the first Sentence ending at its period",
			source: "One two three four five six seven. Two.",
			want:   []string{"One two three four five six seven.", "Two."},
		},
		{
			name:   "link text appears without its URL",
			source: "See [the design doc](https://example.com/a) now.",
			want:   []string{"See the design doc now."},
		},
		{
			name:   "a soft line break does not end a sentence",
			source: "First line\nsecond line.",
			want:   []string{"First line second line."},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, sentenceTexts(t, tt.source)); diff != "" {
				t.Errorf("sentences of %q (-want +got):\n%s", tt.source, diff)
			}
		})
	}
}

func TestSentenceLinesAndWordsAgreeWithBlocks(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte("First line here.\nSecond line here.\n\n- one two\n- three\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	var lines []int
	for _, block := range report.Blocks {
		words := 0
		for _, s := range block.Sentences {
			lines = append(lines, s.Line)
			words += len(s.Words)
		}
		if words != block.Words {
			t.Errorf("block at line %d: sentence words = %d, block words = %d", block.Line, words, block.Words)
		}
	}
	if diff := cmp.Diff([]int{1, 2, 4, 5}, lines); diff != "" {
		t.Errorf("sentence lines (-want +got):\n%s", diff)
	}
	if report.Sentences != 4 {
		t.Errorf("Sentences = %d, want 4", report.Sentences)
	}
}

func TestWordsCarryTheirKindAndLowercaseForm(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte("The Config.yaml file.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	words := report.Blocks[0].Sentences[0].Words
	want := []Word{
		{Text: "The", Lower: "the", Kind: WordKindWord},
		{Text: "Config.yaml", Lower: "config.yaml", Kind: WordKindIdentifier},
		{Text: "file", Lower: "file", Kind: WordKindWord},
	}
	if diff := cmp.Diff(want, words, ignoreWordLemma, ignoreWordPOS); diff != "" {
		t.Errorf("words (-want +got):\n%s", diff)
	}
}

func TestWordTextAndLowerAreCleaned(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte("Don't panic! (see logs.) Don\u2019t U.S. e.g. `make test` https://example.com/x.y\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	var got []Word
	for _, s := range report.Blocks[0].Sentences {
		got = append(got, s.Words...)
	}
	want := []Word{
		{Text: "Don't", Lower: "don't", Kind: WordKindWord},
		{Text: "panic", Lower: "panic", Kind: WordKindWord},
		{Text: "see", Lower: "see", Kind: WordKindWord},
		{Text: "logs", Lower: "logs", Kind: WordKindWord},
		{Text: "Don\u2019t", Lower: "don't", Kind: WordKindWord},
		{Text: "U.S.", Lower: "u.s.", Kind: WordKindWord},
		{Text: "e.g.", Lower: "e.g.", Kind: WordKindWord},
		{Text: "make test", Lower: "make test", Kind: WordKindCode},
		{Text: "https://example.com/x.y", Lower: "https://example.com/x.y", Kind: WordKindIdentifier},
	}
	if diff := cmp.Diff(want, got, ignoreWordLemma, ignoreWordPOS); diff != "" {
		t.Errorf("words (-want +got):\n%s", diff)
	}
}

func TestSentenceTextKeepsDashesAndBackticks(t *testing.T) {
	t.Parallel()
	got := sentenceTexts(t, "Run `make test` now \u2014 twice.\n")
	want := []string{"Run `make test` now \u2014 twice."}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("sentences (-want +got):\n%s", diff)
	}
}

func TestSentenceLinesInCRLFListItemsAndBlockquotes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   []int
	}{
		{
			name:   "CRLF line endings",
			source: "First.\r\n\r\n- Second item.\r\n\r\n> Third quote.\r\n",
			want:   []int{1, 3, 5},
		},
		{
			name:   "list items",
			source: "- one two\n- three four\n",
			want:   []int{1, 2},
		},
		{
			name:   "blockquote lines",
			source: "> First.\n> Second.\n",
			want:   []int{1, 2},
		},
		{
			name:   "a sentence that wraps starts on its first line",
			source: "Alpha beta\ngamma delta.\n",
			want:   []int{1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			var got []int
			for _, block := range report.Blocks {
				for _, s := range block.Sentences {
					got = append(got, s.Line)
				}
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("sentence lines (-want +got):\n%s", diff)
			}
		})
	}
}
