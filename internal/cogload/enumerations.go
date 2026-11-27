package cogload

// ListAsProse is the percentage of Sentences containing one or more inline
// enumerations, alongside their total count and the densest Sentence.
type ListAsProse struct {
	Available           bool
	Reason              string
	Value               float64
	EnumeratedSentences int
	InlineEnumerations  int
	Densest             *DensestEnumerationSentence
}

// DensestEnumerationSentence is the Sentence with the most enumeration chains,
// then the greatest item count in any chain. The first Sentence wins a tie.
type DensestEnumerationSentence struct {
	InlineEnumerations int
	MaxItems           int
	Line               int
	Text               string
}

// BlockListAsProse counts enumerated Sentences and inline enumeration chains in
// one Prose Block.
type BlockListAsProse struct {
	Available           bool
	Reason              string
	EnumeratedSentences int
	InlineEnumerations  int
}

// measureListAsProse sets Document, Section, and Prose Block enumeration metrics.
func (w *walker) measureListAsProse() {
	if !w.syntaxParsed {
		w.result.ListAsProse = unavailableListAsProse(w.syntaxReason)
		for i := range w.result.Sections {
			w.result.Sections[i].ListAsProse = unavailableListAsProse(w.syntaxReason)
		}
		for i := range w.result.Blocks {
			w.result.Blocks[i].ListAsProse = unavailableBlockListAsProse(w.syntaxReason)
		}
		return
	}

	sectionTallies := make([]enumerationTally, len(w.result.Sections))
	var document enumerationTally
	for i := range w.result.Blocks {
		block := &w.result.Blocks[i]
		var blockTally enumerationTally
		for _, sentence := range block.Sentences {
			blockTally.add(sentence)
			sectionTallies[block.Section].add(sentence)
			document.add(sentence)
		}
		block.ListAsProse = blockTally.blockMetric()
	}
	w.result.ListAsProse = document.metric()
	for i := range w.result.Sections {
		w.result.Sections[i].ListAsProse = sectionTallies[i].metric()
	}
}

func unavailableListAsProse(reason string) ListAsProse {
	return ListAsProse{Reason: reason}
}

func unavailableBlockListAsProse(reason string) BlockListAsProse {
	return BlockListAsProse{Reason: reason}
}

type enumerationTally struct {
	sentences           int
	enumeratedSentences int
	inlineEnumerations  int
	densest             *DensestEnumerationSentence
}

func (t *enumerationTally) add(sentence Sentence) {
	t.sentences++
	count := len(sentence.InlineEnumerations)
	if count == 0 {
		return
	}
	t.enumeratedSentences++
	t.inlineEnumerations += count

	maxItems := 0
	for _, enumeration := range sentence.InlineEnumerations {
		if enumeration.Items > maxItems {
			maxItems = enumeration.Items
		}
	}
	if t.densest != nil && (count < t.densest.InlineEnumerations ||
		(count == t.densest.InlineEnumerations && maxItems <= t.densest.MaxItems)) {
		return
	}
	t.densest = &DensestEnumerationSentence{
		InlineEnumerations: count,
		MaxItems:           maxItems,
		Line:               sentence.Line,
		Text:               sentence.opening,
	}
}

func (t enumerationTally) metric() ListAsProse {
	metric := ListAsProse{
		Available:           true,
		EnumeratedSentences: t.enumeratedSentences,
		InlineEnumerations:  t.inlineEnumerations,
		Densest:             t.densest,
	}
	if t.sentences > 0 {
		metric.Value = float64(t.enumeratedSentences) / float64(t.sentences) * 100
	}
	return metric
}

func (t enumerationTally) blockMetric() BlockListAsProse {
	return BlockListAsProse{
		Available:           true,
		EnumeratedSentences: t.enumeratedSentences,
		InlineEnumerations:  t.inlineEnumerations,
	}
}
