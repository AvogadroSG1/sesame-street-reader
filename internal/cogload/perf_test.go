package cogload

import (
	"strings"
	"testing"
)

// TestLongSentenceStaysFast guards against quadratic work in building the
// display text of one long Sentence.
func TestLongSentenceStaysFast(t *testing.T) {
	const words = 30000
	var longest MaxSentence
	assertNoQuadraticGrowth(t, words/4, func(n int) error {
		report, err := Analyze(longSentence(n))
		if err != nil {
			return err
		}
		if n == words {
			longest = report.LongestSentence()
		}
		return nil
	})
	if longest.Words != 30001 {
		t.Fatalf("Words = %d, want 30001", longest.Words)
	}
	if want := strings.Repeat("word ", 7) + "word…"; longest.Text != want {
		t.Fatalf("Text = %q, want %q", longest.Text, want)
	}
}

// longSentence returns a Document with one Sentence of the given number of Words.
func longSentence(words int) []byte {
	return []byte(strings.Repeat("word ", words) + "end.\n")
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
