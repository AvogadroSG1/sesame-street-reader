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
