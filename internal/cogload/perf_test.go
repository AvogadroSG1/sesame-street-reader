package cogload

import (
	"strings"
	"testing"
	"time"
)

// TestLongSentenceStaysFast guards against quadratic work in building the
// display text of one long Sentence.
func TestLongSentenceStaysFast(t *testing.T) {
	t.Parallel()
	source := []byte(strings.Repeat("word ", 30000) + "end.\n")
	start := time.Now()
	report, err := Analyze(source)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	longest := report.LongestSentence()
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("analysing a 30,000-Word Sentence took %v, want at most 2s", elapsed)
	}
	if longest.Words != 30001 {
		t.Fatalf("Words = %d, want 30001", longest.Words)
	}
	if want := strings.Repeat("word ", 7) + "word…"; longest.Text != want {
		t.Fatalf("Text = %q, want %q", longest.Text, want)
	}
}

func TestMidLineSentenceReportsItsLine(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte("First line.\nTiny. This second sentence starts mid-line here and goes on for a while now.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	got := report.LongestSentence()
	want := MaxSentence{Words: 13, Line: 2, Text: "This second sentence starts mid-line here and goes…"}
	if got != want {
		t.Fatalf("LongestSentence() = %+v, want %+v", got, want)
	}
}
