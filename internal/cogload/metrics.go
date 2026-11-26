package cogload

// MeanSentenceLength is the mean number of Words per Sentence in the Document:
// total Words divided by total Sentences. A Document with no Sentences has a
// mean of 0.
func (r Report) MeanSentenceLength() float64 {
	return meanSentenceLength(r.Words, r.Sentences)
}

// MeanSentenceLength is the mean number of Words per Sentence in the Section:
// total Words divided by total Sentences. A Section with no Sentences has a
// mean of 0.
func (s Section) MeanSentenceLength() float64 {
	return meanSentenceLength(s.Words, s.Sentences)
}

// meanSentenceLength divides words by sentences, reporting 0 rather than NaN
// when there are no sentences.
func meanSentenceLength(words, sentences int) float64 {
	if sentences == 0 {
		return 0
	}
	return float64(words) / float64(sentences)
}

// MaxSentence is the longest Sentence of a Document, by Word count.
type MaxSentence struct {
	// Words is the number of Words in the Sentence, or 0 when the Document has
	// no Sentences.
	Words int
	// Line is the 1-based line where the Sentence starts, or 0 when there is none.
	Line int
	// Text is the Sentence's visible text, or its opening Words followed by "…"
	// when it has more than eight Words.
	Text string
}

// LongestSentence returns the Sentence with the most Words. The first Sentence
// in document order wins a tie. A Document with no Sentences returns the zero
// MaxSentence.
func (r Report) LongestSentence() MaxSentence {
	var longest *Sentence
	for _, block := range r.Blocks {
		for i := range block.Sentences {
			if s := &block.Sentences[i]; longest == nil || len(s.Words) > len(longest.Words) {
				longest = s
			}
		}
	}
	if longest == nil {
		return MaxSentence{}
	}
	return MaxSentence{
		Words: len(longest.Words),
		Line:  longest.Line,
		Text:  openingText(longest.Text, longest.wordEnds),
	}
}
