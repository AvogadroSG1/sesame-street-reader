package cogload

import (
	"strings"
	"testing"
)

// TestParagraphLengthOfHandBuiltReport checks that a Report built by hand, with
// no analysed text behind its Blocks, summarises without panicking.
func TestParagraphLengthOfHandBuiltReport(t *testing.T) {
	t.Parallel()
	report := Report{Blocks: []Block{{Words: 1}}}
	got := report.ParagraphLength()
	want := ParagraphLength{Blocks: 1, Mean: 1, Max: MaxBlock{Words: 1}}
	if got != want {
		t.Fatalf("ParagraphLength() = %+v, want %+v", got, want)
	}
}

func TestParagraphOpeningThroughParsing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   MaxBlock
	}{
		{
			name:   "the eighth Word is just before a soft line break in a list item",
			source: "- One two three four five six seven eight\n  nine ten.\n",
			want:   MaxBlock{Words: 10, Line: 1, Text: "One two three four five six seven eight…"},
		},
		{
			name:   "a block whose first token is not a Word keeps that token",
			source: "-- One two three four five six seven eight nine.\n",
			want:   MaxBlock{Words: 9, Line: 1, Text: "-- One two three four five six seven eight…"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if got := report.ParagraphLength().Max; got != tt.want {
				t.Fatalf("Max = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestLargeBlockStaysFast guards against quadratic work in one large Prose Block.
func TestLargeBlockStaysFast(t *testing.T) {
	const words = 100000
	var summary ParagraphLength
	assertNoQuadraticGrowth(t, words/4, func(n int) error {
		report, err := Analyze(largeBlock(n))
		if err != nil {
			return err
		}
		if n == words {
			summary = report.ParagraphLength()
		}
		return nil
	})
	if got := summary.Max.Words; got != words+1 {
		t.Fatalf("Words = %d, want %d", got, words+1)
	}
}

// largeBlock returns a Prose Block of the given number of Words, ending in a period.
func largeBlock(words int) []byte {
	return []byte(strings.Repeat("word ", words) + "end.\n")
}
