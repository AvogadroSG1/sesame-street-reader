package syllable

import (
	"strings"
	"testing"
)

func TestCMUDictSyllables(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		word      string
		wantCount int
		wantOK    bool
	}{
		{name: "multi-syllable entry", word: "wonderful", wantCount: 3, wantOK: true},
		{name: "contraction entry", word: "don't", wantCount: 1, wantOK: true},
		{name: "first pronunciation wins", word: "a", wantCount: 1, wantOK: true},
		{name: "miss", word: "blorptastic", wantCount: 0, wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			count, ok := CMUDictSyllables(tt.word)
			if count != tt.wantCount || ok != tt.wantOK {
				t.Errorf("CMUDictSyllables(%q) = (%d, %v), want (%d, %v)", tt.word, count, ok, tt.wantCount, tt.wantOK)
			}
		})
	}
}

func TestParseCMUDictRejectsMalformedLines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "well formed", input: "cat\t1\ndog\t1\n", wantErr: false},
		{name: "missing tab", input: "cat 1\n", wantErr: true},
		{name: "non numeric count", input: "cat\tone\n", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := parseCMUDict(strings.NewReader(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("parseCMUDict() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
