package cogload

// openingWordCount is how many Words a shown text keeps before it is cut short.
const openingWordCount = 8

// openingWords returns the collapsed text of visible[start:end], cut after its
// nth Word and followed by "…" when more Words follow. ends holds the visible
// offset just after each Word of that span, in order, so the cut never falls
// inside a Word or after its trailing punctuation. Only the first n+1 ends are
// needed, so ends may be shorter than the Word count (see appendOpeningEnd).
//
// The checks run in this order, and the first that applies decides the result:
//  1. No Words gives "", whatever n is.
//  2. n Words or fewer gives the whole span.
//  3. Otherwise n of zero or less gives "…" alone.
//  4. Otherwise the span up to the nth Word, followed by "…".
//
// The span starts at a non-space rune, and each end follows a non-space rune, so
// collapsing a prefix of the span gives a prefix of the collapsed span.
func openingWords(visible string, start, end int, ends []int, n int) string {
	switch {
	case len(ends) == 0:
		return ""
	case len(ends) <= n:
		return collapse(visible[start:end])
	case n <= 0:
		return "…"
	}
	return collapse(visible[start:ends[n-1]]) + "…"
}

// appendOpeningEnd records a Word's visible end while a span is read. It keeps
// at most openingWordCount+1 ends, which is all that openingWords needs to tell
// whether a cut is due and where it falls.
func appendOpeningEnd(ends []int, end int) []int {
	if len(ends) > openingWordCount {
		return ends
	}
	return append(ends, end)
}
