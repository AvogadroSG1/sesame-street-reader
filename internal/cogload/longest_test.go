package cogload

import "testing"

func TestLongestSentence(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   MaxSentence
	}{
		{
			name:   "empty document has no sentence",
			source: "",
			want:   MaxSentence{},
		},
		{
			name:   "heading only has no sentence",
			source: "# Alpha\n",
			want:   MaxSentence{},
		},
		{
			name:   "the longest sentence wins over earlier shorter ones",
			source: "Short one here.\nThis second sentence is the longest of them all.\n\nTiny.\n",
			want:   MaxSentence{Words: 9, Line: 2, Text: "This second sentence is the longest of them…"},
		},
		{
			name:   "a tie goes to the first sentence",
			source: "Alpha beta gamma.\n\nDelta epsilon zeta.\n",
			want:   MaxSentence{Words: 3, Line: 1, Text: "Alpha beta gamma."},
		},
		{
			name:   "a longer sentence later in the document wins over a shorter one before it",
			source: "One two.\n\n# Beta\n\n- Three four five\n- Six\n",
			want:   MaxSentence{Words: 3, Line: 5, Text: "Three four five"},
		},
		{
			name:   "a sentence of eight words is shown whole",
			source: "One two three four five six seven eight.\n",
			want:   MaxSentence{Words: 8, Line: 1, Text: "One two three four five six seven eight."},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if got := report.LongestSentence(); got != tt.want {
				t.Fatalf("LongestSentence() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
