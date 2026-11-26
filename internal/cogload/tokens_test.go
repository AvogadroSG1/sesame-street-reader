package cogload

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

// proseWords returns the Words of plain prose, for the Word rules without the
// Markdown parser.
func proseWords(text string) []Word {
	tokens, _ := tokenize([]segment{{text: text, kind: segmentProse}})
	var words []Word
	for _, info := range classifyTokens(tokens) {
		if info.isWord {
			words = append(words, newWord(info))
		}
	}
	return words
}

// countWords counts the Words of plain prose.
func countWords(text string) int {
	return len(proseWords(text))
}

func TestCountWords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		text string
		want int
	}{
		{name: "empty", text: "", want: 0},
		{name: "plain words", text: "Intro paragraph here.", want: 3},
		{name: "punctuation alone is not a word", text: "-- ... ?!", want: 0},
		{name: "digits are words", text: "2024 is 4 digits", want: 4},
		{name: "non-ASCII letters are words", text: "café naïve", want: 2},
		{name: "non-breaking space separates", text: "one two", want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := countWords(tt.text); got != tt.want {
				t.Errorf("countWords(%q) = %d, want %d", tt.text, got, tt.want)
			}
		})
	}
}

func TestWordKinds(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		text string
		want []WordKind
	}{
		{name: "plain word", text: "rate", want: []WordKind{WordKindWord}},
		{name: "hyphenated compound is one word", text: "rate-limiting", want: []WordKind{WordKindWord}},
		{name: "contraction is one word", text: "Don't isn't", want: []WordKind{WordKindWord, WordKindWord}},
		{name: "integer", text: "5", want: []WordKind{WordKindNumber}},
		{name: "decimal is a number, not an identifier", text: "3.5", want: []WordKind{WordKindNumber}},
		{name: "thousands separator", text: "1,000", want: []WordKind{WordKindNumber}},
		{name: "percentage", text: "50%", want: []WordKind{WordKindNumber}},
		{name: "em dash separates", text: "alpha—beta", want: []WordKind{WordKindWord, WordKindWord}},
		{name: "en dash separates", text: "2019–2021", want: []WordKind{WordKindNumber, WordKindNumber}},
		{name: "underscore identifier", text: "p99_latency", want: []WordKind{WordKindIdentifier}},
		{name: "slash identifier", text: "and/or", want: []WordKind{WordKindIdentifier}},
		{name: "internal dot identifier", text: "config.yaml", want: []WordKind{WordKindIdentifier}},
		{name: "internal dot with digits identifier", text: "example.com", want: []WordKind{WordKindIdentifier}},
		{name: "version identifier", text: "v1.2", want: []WordKind{WordKindIdentifier}},
		{name: "mixed letters and digits", text: "maxRetries2", want: []WordKind{WordKindIdentifier}},
		{name: "OAuth2 is mixed", text: "OAuth2", want: []WordKind{WordKindIdentifier}},
		{name: "hyphen with digit segment", text: "us-east-1", want: []WordKind{WordKindIdentifier}},
		{name: "abbreviation is a word, not an identifier", text: "e.g.", want: []WordKind{WordKindWord}},
		{name: "abbreviation with a trailing comma", text: "i.e.,", want: []WordKind{WordKindWord}},
		{name: "bare punctuation is not a word", text: "... ?!", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []WordKind
			for _, w := range proseWords(tt.text) {
				got = append(got, w.Kind)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("kinds of %q (-want +got):\n%s", tt.text, diff)
			}
		})
	}
}

func TestCodeSpanAndURLAreOneWordEach(t *testing.T) {
	t.Parallel()
	segments := []segment{
		{text: "call", offset: 0, kind: segmentProse},
		{text: " ", offset: 4, kind: segmentProse},
		{text: "POST /v1/events", offset: 6, kind: segmentCode},
		{text: " see ", offset: 22, kind: segmentProse},
		{text: "https://example.com/x.y", offset: 27, kind: segmentURL},
		{text: " ", offset: 50, kind: segmentProse},
		{text: "x", offset: 51, kind: segmentCode},
		{text: ".", offset: 54, kind: segmentProse},
	}
	tokens, _ := tokenize(segments)
	got := classifyTokens(tokens)
	var kinds []WordKind
	for _, info := range got {
		if info.isWord {
			kinds = append(kinds, info.kind)
		}
	}
	wantKinds := []WordKind{WordKindWord, WordKindCode, WordKindWord, WordKindIdentifier, WordKindCode}
	if diff := cmp.Diff(wantKinds, kinds); diff != "" {
		t.Errorf("kinds (-want +got):\n%s", diff)
	}
	// The trailing "." glued to a Code Span is prose and stays part of that token's tail.
	last := got[len(got)-1]
	if last.tail != "." {
		t.Errorf("tail after code span = %q, want %q", last.tail, ".")
	}
}

func TestTokenOffsetsPointAtTheirFirstCharacter(t *testing.T) {
	t.Parallel()
	segments := []segment{
		{text: "one two", offset: 10, kind: segmentProse},
		{text: " ", offset: 17, kind: segmentProse},
		{text: "three", offset: 30, kind: segmentProse},
	}
	var offsets []int
	tokens, _ := tokenize(segments)
	for _, tok := range tokens {
		offsets = append(offsets, tok.offset)
	}
	if diff := cmp.Diff([]int{10, 14, 30}, offsets); diff != "" {
		t.Errorf("offsets (-want +got):\n%s", diff)
	}
}
