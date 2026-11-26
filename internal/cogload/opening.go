package cogload

// openingWordCount is how many Words a shown text keeps before it is cut short.
const openingWordCount = 8

// openingWords returns text up to and including its nth Word, followed by "…"
// when more Words follow. wordEnds holds, for each Word of text, the byte offset
// just after that Word, so the cut never falls inside a Word or after its
// trailing punctuation.
//
// The checks run in this order, and the first that applies decides the result:
//  1. No Words gives "", whatever n is.
//  2. n Words or fewer gives text, whole.
//  3. Otherwise n of zero or less gives "…" alone.
//  4. Otherwise the text up to the nth Word, followed by "…".
func openingWords(text string, wordEnds []int, n int) string {
	switch {
	case len(wordEnds) == 0:
		return ""
	case len(wordEnds) <= n:
		return text
	case n <= 0:
		return "…"
	}
	return text[:wordEnds[n-1]] + "…"
}

// openingText is the display text of a Sentence or a Prose Block: its first
// openingWordCount Words, or the whole text when it has no more.
func openingText(text string, wordEnds []int) string {
	return openingWords(text, wordEnds, openingWordCount)
}
