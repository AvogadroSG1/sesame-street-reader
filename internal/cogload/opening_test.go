package cogload

import "testing"

func TestOpeningWords(t *testing.T) {
	t.Parallel()
	// Word ends for "ab cd, ef" are at 2, 5 and 8 bytes, with the comma left out.
	tests := []struct {
		name  string
		text  string
		ends  []int
		words int
		want  string
	}{
		{name: "no words is whole", text: "", ends: nil, words: 8, want: ""},
		{name: "fewer words than the count is whole", text: "ab cd, ef", ends: []int{2, 5, 8}, words: 8, want: "ab cd, ef"},
		{name: "exactly the count is whole", text: "ab cd, ef", ends: []int{2, 5, 8}, words: 3, want: "ab cd, ef"},
		{name: "cut after the first word", text: "ab cd, ef", ends: []int{2, 5, 8}, words: 1, want: "ab…"},
		{name: "cut leaves out trailing punctuation", text: "ab cd, ef", ends: []int{2, 5, 8}, words: 2, want: "ab cd…"},
		{name: "zero words gives only the ellipsis", text: "ab cd", ends: []int{2, 5}, words: 0, want: "…"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := openingWords(tt.text, 0, len(tt.text), tt.ends, tt.words); got != tt.want {
				t.Fatalf("openingWords(%q, %v, %d) = %q, want %q", tt.text, tt.ends, tt.words, got, tt.want)
			}
		})
	}
}

func TestOpeningTextCutsAtEightWords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "exactly eight words is shown whole",
			source: "One two three four five six seven eight.\n",
			want:   "One two three four five six seven eight.",
		},
		{
			name:   "nine words is cut after the eighth",
			source: "One two three four five six seven eight nine.\n",
			want:   "One two three four five six seven eight…",
		},
		{
			name:   "punctuation after the eighth word is left out",
			source: "One two three four five six seven eight, nine.\n",
			want:   "One two three four five six seven eight…",
		},
		{
			name:   "a Code Span among the first eight is one word",
			source: "Run `go test` then check the output of every case now.\n",
			want:   "Run `go test` then check the output of every…",
		},
		{
			name:   "a dash between words separates them",
			source: "alpha—beta gamma delta epsilon zeta eta theta iota.\n",
			want:   "alpha—beta gamma delta epsilon zeta eta theta…",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if got := report.LongestSentence().Text; got != tt.want {
				t.Fatalf("text = %q, want %q", got, tt.want)
			}
		})
	}
}
