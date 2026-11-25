package textstat

import (
	"slices"
	"testing"
)

// Expected values come from textstat 0.7.13 (scripts/golden.py era) via
// list_words / remove_punctuation, so they pin the Python behavior.

func TestRemovePunctuation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		text         string
		rmApostrophe bool
		want         string
	}{
		{name: "keeps contraction apostrophes", text: "Don't we'll they've", rmApostrophe: false, want: "Don't we'll they've"},
		{name: "drops quote apostrophes", text: "'quoted' dogs'", rmApostrophe: false, want: "quoted dogs"},
		{name: "drops every apostrophe when asked", text: "Don't 'tis", rmApostrophe: true, want: "Dont tis"},
		{name: "drops hyphens and dashes", text: "well-known—fancy", rmApostrophe: false, want: "wellknownfancy"},
		{name: "keeps unicode letters and marks digits", text: "naïve café ½ x_y", rmApostrophe: false, want: "naïve café ½ x_y"},
		{name: "keeps unicode whitespace", text: "a\u00a0b", rmApostrophe: false, want: "a\u00a0b"},
		{name: "contraction apostrophes need lowercase endings", text: "DON'T 'TIS", rmApostrophe: false, want: "DONT TIS"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := removePunctuation(tt.text, tt.rmApostrophe); got != tt.want {
				t.Errorf("removePunctuation(%q, %v) = %q, want %q", tt.text, tt.rmApostrophe, got, tt.want)
			}
		})
	}
}

func TestListWords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		text string
		opts tokenOpts
		want []string
	}{
		{
			name: "default keeps contractions and case",
			text: "It's 'ok', isn't it?",
			opts: defaultTokens,
			want: []string{"It's", "ok", "isn't", "it"},
		},
		{
			name: "lowercase applies after punctuation removal",
			text: "rock 'n' roll; 'TIS THE 'Season' DON'T",
			opts: lowerTokens,
			want: []string{"rock", "n", "roll", "tis", "the", "season", "dont"},
		},
		{
			name: "raw split keeps punctuation",
			text: "Hi—  “fancy” café!",
			opts: rawTokens,
			want: []string{"Hi—", "“fancy”", "café!"},
		},
		{
			name: "strict removes apostrophes",
			text: "Don't stop",
			opts: strictTokens,
			want: []string{"Dont", "stop"},
		},
		{
			name: "splits on unicode and python separators",
			text: "Tabs\tand   spaces\r\nA\x1cSplit",
			opts: defaultTokens,
			want: []string{"Tabs", "and", "spaces", "A", "Split"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := listWords(tt.text, tt.opts); !slices.Equal(got, tt.want) {
				t.Errorf("listWords(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

func TestPyLower(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		text string
		want string
	}{
		{name: "ascii", text: "HeLLo", want: "hello"},
		{name: "unicode letters", text: "ÉCOLE Ångström", want: "école ångström"},
		{name: "dotted capital i expands like python", text: "İstanbul", want: "i\u0307stanbul"},
		{name: "final sigma at end of word", text: "ΟΔΟΣ", want: "οδος"},
		{name: "sigma inside a word stays medial", text: "ΣΟΦΙΑ", want: "σοφια"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := pyLower(tt.text); got != tt.want {
				t.Errorf("pyLower(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

func TestWordRuneMatchesPythonWordClass(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		r    rune
		want bool
	}{
		{name: "ascii letter", r: 'a', want: true},
		{name: "underscore", r: '_', want: true},
		{name: "digit", r: '7', want: true},
		{name: "accented letter", r: 'é', want: true},
		{name: "vulgar fraction", r: '½', want: true},
		{name: "punctuation", r: '!', want: false},
		{name: "combining mark is not a word character", r: '\u0307', want: false},
		{name: "apostrophe is not a word character", r: '\'', want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := isWordRune(tt.r); got != tt.want {
				t.Errorf("isWordRune(%q) = %v, want %v", tt.r, got, tt.want)
			}
		})
	}
}

func TestIsSpaceIncludesPythonSeparators(t *testing.T) {
	t.Parallel()
	for _, r := range []rune{' ', '\t', '\n', '\r', '\f', '\v', '\u00a0', '\u2003', '\u001c', '\u001f'} {
		if !isSpace(r) {
			t.Errorf("isSpace(%U) = false, want true", r)
		}
	}
	for _, r := range []rune{'a', '\u200b', '\u180e'} {
		if isSpace(r) {
			t.Errorf("isSpace(%U) = true, want false", r)
		}
	}
}
