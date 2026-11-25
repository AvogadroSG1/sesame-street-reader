package textstat

import (
	"testing"
)

func TestCountSentences(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		text string
		want int
	}{
		{name: "empty text has no sentences", text: "", want: 0},
		{name: "whitespace only still reports one", text: "   ", want: 1},
		{name: "lone period still reports one", text: ".", want: 1},
		{name: "short fragments are ignored", text: "Hi. There! ok? Yes.", want: 1},
		{name: "ellipsis run is one terminator", text: "One two three. Four five six seven. Hi! Ok...", want: 2},
		{name: "abbreviations split sentences", text: "Mr. Smith went to Washington, D.C. today.", want: 1},
		{name: "fragments of two words are dropped", text: "a b. c d. e f g h.", want: 1},
		{name: "single word", text: "word", want: 1},
		{name: "repeated short sentences", text: "No. No. No. Yes indeed here.", want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := countSentences(tt.text); got != tt.want {
				t.Errorf("countSentences(%q) = %d, want %d", tt.text, got, tt.want)
			}
		})
	}
}

func TestCountSyllables(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		word string
		want int
	}{
		{name: "empty", word: "", want: 0},
		{name: "cmudict hit", word: "wonderful", want: 3},
		{name: "cmudict is case insensitive", word: "ABACUS", want: 3},
		{name: "contraction is in cmudict", word: "don't", want: 1},
		{name: "unicode word counted as one syllable", word: "Ångström", want: 1},
		{name: "cmudict miss uses pyphen", word: "blorptastic", want: 3},
		{name: "longer cmudict miss", word: "xylophonic", want: 4},
		{name: "leading apostrophe removed as punctuation", word: "'tis", want: 1},
		{name: "two letter abbreviation", word: "tv", want: 2},
		{name: "single letter", word: "a", want: 1},
		{name: "contraction with pronoun", word: "I'm", want: 1},
		{name: "diaeresis-free accented word", word: "naïve", want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := countSyllables(tt.word); got != tt.want {
				t.Errorf("countSyllables(%q) = %d, want %d", tt.word, got, tt.want)
			}
		})
	}
}
