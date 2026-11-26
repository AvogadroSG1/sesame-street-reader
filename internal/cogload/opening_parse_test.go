package cogload

import "testing"

// TestOpeningTextThroughParsing runs real Markdown through Analyze, so the Word
// ends come from the tokenizer rather than from hand-built offsets.
func TestOpeningTextThroughParsing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "a bare URL as the eighth Word keeps its trailing slash",
			source: "One two three four five six seven https://example.com/ nine.\n",
			want:   "One two three four five six seven https://example.com/…",
		},
		{
			name:   "an autolinked URL as the eighth Word is not cut inside",
			source: "One two three four five six seven <https://example.com/x> nine.\n",
			want:   "One two three four five six seven https://example.com/x…",
		},
		{
			name:   "a Code Span as the eighth Word keeps its backticks and trims what follows",
			source: "One two three four five six seven `x.y`, eight nine.\n",
			want:   "One two three four five six seven `x.y`…",
		},
		{
			name:   "an abbreviation as the eighth Word keeps its period",
			source: "One two three four five six seven e.g. nine.\n",
			want:   "One two three four five six seven e.g.…",
		},
		{
			name:   "a number with a percent sign as the eighth Word keeps the sign",
			source: "One two three four five six seven 50% nine.\n",
			want:   "One two three four five six seven 50%…",
		},
		{
			name:   "C++ and C# keep their trailing symbols",
			source: "C++ and C# are languages used widely by many engineers today.\n",
			want:   "C++ and C# are languages used widely by…",
		},
		{
			name:   "a sentence that opens with punctuation glued to its first Word",
			source: "Tiny. \"One two three four five six seven eight nine.\"\n",
			want:   "\"One two three four five six seven eight…",
		},
		{
			name:   "a sentence that opens with a punctuation-only token",
			source: "Tiny. ~ one two three four five six seven eight nine.\n",
			want:   "~ one two three four five six seven eight…",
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

func TestOpeningWordsWithNoWordsIsEmpty(t *testing.T) {
	t.Parallel()
	for _, n := range []int{-1, 0, 8} {
		if got := openingWords("~", 0, 1, nil, n); got != "" {
			t.Errorf("openingWords with no Words and n=%d = %q, want \"\"", n, got)
		}
	}
}
