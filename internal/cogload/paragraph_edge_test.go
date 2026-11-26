package cogload

import (
	"strings"
	"testing"
	"time"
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
	t.Parallel()
	source := []byte(strings.Repeat("word ", 200000) + "end.\n")
	start := time.Now()
	report, err := Analyze(source)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	summary := report.ParagraphLength()
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("analysing a 200,000-Word block took %v, want at most 2s", elapsed)
	}
	if summary.Max.Words != 200001 {
		t.Fatalf("Words = %d, want 200001", summary.Max.Words)
	}
}
