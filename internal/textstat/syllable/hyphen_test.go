package syllable

import (
	"slices"
	"testing"
)

// Expected positions come from pyphen 0.18.1 with lang en_US (left=2, right=2).
func TestPositionsMatchPyphen(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		word string
		want []int
	}{
		{name: "two breaks", word: "wonderful", want: []int{3, 6}},
		{name: "invented word", word: "blorptastic", want: []int{5, 8}},
		{name: "three breaks", word: "xylophonic", want: []int{2, 4, 8}},
		{name: "hyphen is not a break point", word: "self-contained", want: []int{4, 5, 8}},
		{name: "left minimum drops early break", word: "something", want: []int{4}},
		{name: "no breaks for short word", word: "a", want: nil},
		{name: "unicode without patterns", word: "naïve", want: nil},
		{name: "case folded before lookup", word: "ABACUS", want: []int{3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := Positions(tt.word); !slices.Equal(got, tt.want) {
				t.Errorf("Positions(%q) = %v, want %v", tt.word, got, tt.want)
			}
		})
	}
}

func TestUnescapeHex(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		match string
		want  string
	}{
		{name: "valid escape", match: "^^e9", want: "é"},
		{name: "invalid escape stays literal", match: "^^zz", want: "^^zz"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := unescapeHex(tt.match); got != tt.want {
				t.Errorf("unescapeHex(%q) = %q, want %q", tt.match, got, tt.want)
			}
		})
	}
}
