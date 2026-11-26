package cogload

import "testing"

func TestParagraphLength(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   ParagraphLength
	}{
		{
			name:   "empty document has no blocks",
			source: "",
			want:   ParagraphLength{},
		},
		{
			name:   "heading only has no blocks",
			source: "# Alpha\n",
			want:   ParagraphLength{},
		},
		{
			name:   "mean is total Words over the block count",
			source: "One two.\n\nOne two three.\n\nOne two three four.\n",
			want:   ParagraphLength{Blocks: 3, Mean: 3, Max: MaxBlock{Words: 4, Line: 5, Text: "One two three four."}},
		},
		{
			name:   "a tie goes to the first block",
			source: "Alpha beta gamma.\n\nDelta epsilon zeta.\n",
			want:   ParagraphLength{Blocks: 2, Mean: 3, Max: MaxBlock{Words: 3, Line: 1, Text: "Alpha beta gamma."}},
		},
		{
			name:   "a list item can be the longest block",
			source: "Short.\n\n- One two three four five six seven\n- Two\n",
			want: ParagraphLength{
				Blocks: 3,
				Mean:   3,
				Max:    MaxBlock{Words: 7, Line: 3, Text: "One two three four five six seven"},
			},
		},
		{
			name:   "the cut can fall in a later Sentence of the block",
			source: "One two three. Four five six seven eight nine ten.\n",
			want: ParagraphLength{
				Blocks: 1,
				Mean:   10,
				Max:    MaxBlock{Words: 10, Line: 1, Text: "One two three. Four five six seven eight…"},
			},
		},
		{
			name:   "a block's text is collapsed across its lines",
			source: "One two\nthree four\n  five six seven eight nine\n",
			want: ParagraphLength{
				Blocks: 1,
				Mean:   9,
				Max:    MaxBlock{Words: 9, Line: 1, Text: "One two three four five six seven eight…"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if got := report.ParagraphLength(); got != tt.want {
				t.Fatalf("ParagraphLength() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
