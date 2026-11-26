package cogload

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestInlineBreaksAndTransparency(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   int // Words in the document
	}{
		{name: "br tag is a word break", source: "foo<br>bar baz.\n", want: 3},
		{name: "self-closing br is a word break", source: "foo<br/>bar\n", want: 2},
		{name: "image is a word break", source: "a ![x](y) b\n", want: 2},
		{name: "image glued to words is a word break", source: "foo![x](y)bar\n", want: 2},
		{name: "other inline HTML is transparent", source: "foo<b>bar</b> baz\n", want: 2},
		{name: "a bare closing tag is transparent", source: "foo</b>bar\n", want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if report.Words != tt.want {
				t.Errorf("Words = %d, want %d", report.Words, tt.want)
			}
		})
	}
}

func TestDoubleHyphenBetweenWordsSeparates(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		text string
		want []string
	}{
		{name: "unspaced double hyphen", text: "word--word", want: []string{"word", "word"}},
		{name: "triple hyphen", text: "a---b", want: []string{"a", "b"}},
		{name: "single hyphen is a compound", text: "rate-limiting", want: []string{"rate-limiting"}},
		{name: "leading double hyphen is not a separator", text: "--flag here", want: []string{"flag", "here"}},
		{name: "spaced double hyphen is not a word", text: "a -- b", want: []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, w := range proseWords(tt.text) {
				got = append(got, w.Text)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("words of %q (-want +got):\n%s", tt.text, diff)
			}
		})
	}
}

func TestCharacterReferencesAreReadAsTheirCharacters(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		source        string
		wantSentences int
		wantWords     int
		wantText      string // Text of the first Sentence
	}{
		{name: "named space is a word break", source: "Latency&nbsp;rose.\n", wantSentences: 1, wantWords: 2, wantText: "Latency rose."},
		{name: "decimal period ends a Sentence", source: "Latency&nbsp;rose&#46; We restarted.\n", wantSentences: 2, wantWords: 4, wantText: "Latency rose."},
		{name: "hexadecimal period ends a Sentence", source: "Latency rose&#x2E; We restarted.\n", wantSentences: 2, wantWords: 4, wantText: "Latency rose."},
		{name: "named ampersand is a character in the Sentence", source: "Tom &amp; Jerry.\n", wantSentences: 1, wantWords: 2, wantText: "Tom & Jerry."},
		{name: "reference glued to a word stays in the word", source: "rose&#46;x\n", wantSentences: 1, wantWords: 1, wantText: "rose.x"},
		{name: "unknown reference is kept as written", source: "&notareference; here.\n", wantSentences: 1, wantWords: 2, wantText: "&notareference; here."},
		{name: "reference without a semicolon is kept as written", source: "Tom &amp Jerry.\n", wantSentences: 1, wantWords: 3, wantText: "Tom &amp Jerry."},
		{name: "reference inside a Code Span is literal", source: "Use `&amp;` here.\n", wantSentences: 1, wantWords: 3, wantText: "Use `&amp;` here."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if report.Sentences != tt.wantSentences || report.Words != tt.wantWords {
				t.Errorf("Sentences = %d, Words = %d, want %d and %d", report.Sentences, report.Words, tt.wantSentences, tt.wantWords)
			}
			if got := report.Blocks[0].Sentences[0].Text; got != tt.wantText {
				t.Errorf("first Sentence Text = %q, want %q", got, tt.wantText)
			}
		})
	}
}

func TestCharacterReferenceLinesAreSourceLines(t *testing.T) {
	t.Parallel()
	// The reference on line 1 is resolved, so the Sentence on line 2 must still be
	// reported on line 2, not on a line worked out from the shorter resolved text.
	report, err := Analyze([]byte("Latency&nbsp;rose&#46;\nWe restarted.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	sentences := report.Blocks[0].Sentences
	if len(sentences) != 2 {
		t.Fatalf("Sentences = %d, want 2", len(sentences))
	}
	if sentences[0].Line != 1 || sentences[1].Line != 2 {
		t.Errorf("Sentence lines = %d and %d, want 1 and 2", sentences[0].Line, sentences[1].Line)
	}
}

func TestInvalidNumericReferencesAreReplacementCharacters(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   string // Text of the Sentence
	}{
		{name: "zero is U+FFFD", source: "One &#0; two.\n", want: "One � two."},
		{name: "beyond Unicode is U+FFFD", source: "One &#x110000; two.\n", want: "One � two."},
		{name: "a surrogate is U+FFFD", source: "One &#xD800; two.\n", want: "One � two."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			// The replacement character is neither a letter nor a digit, so it is not a Word.
			if report.Words != 2 || report.Sentences != 1 {
				t.Errorf("Words = %d, Sentences = %d, want 2 and 1", report.Words, report.Sentences)
			}
			if got := report.Blocks[0].Sentences[0].Text; got != tt.want {
				t.Errorf("Sentence Text = %q, want %q", got, tt.want)
			}
		})
	}
}
