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
