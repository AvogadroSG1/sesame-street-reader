package cogload

// RequirementActionDensity is the mean number of Action Units per Sentence in a
// Document or Section.
type RequirementActionDensity struct {
	// Available reports whether the Sentences were parsed. When false, Reason says why.
	Available bool
	// Reason is why the metric is unavailable.
	Reason string
	// Value is total Action Units divided by Sentences, or 0 when there are none.
	Value float64
	// Total is the number of Action Units.
	Total int
	// Densest is the first Sentence with the most Action Units, when any has one.
	Densest *DensestActionSentence
}

// DensestActionSentence is the Sentence with the most Action Units.
type DensestActionSentence struct {
	// ActionUnits is the number of distinct action predicates in the Sentence.
	ActionUnits int
	// Line is the 1-based line where the Sentence starts.
	Line int
	// Text is the Sentence's opening Words.
	Text string
}

// BlockActionDensity is the mean and maximum number of Action Units per Sentence
// in one Prose Block.
type BlockActionDensity struct {
	// Available reports whether the Sentences were parsed. When false, Reason says why.
	Available bool
	// Reason is why the metric is unavailable.
	Reason string
	// Mean is Action Units divided by Sentences, or 0 when there are none.
	Mean float64
	// Max is the greatest number of Action Units in any Sentence.
	Max int
	// Total is the number of Action Units.
	Total int
}

// unavailableActionDensity is the metric when the Sentences were not parsed.
func unavailableActionDensity(reason string) RequirementActionDensity {
	return RequirementActionDensity{Reason: reason}
}

// unavailableBlockActionDensity is the block metric when its Sentences were not parsed.
func unavailableBlockActionDensity(reason string) BlockActionDensity {
	return BlockActionDensity{Reason: reason}
}

// measureActionDensity sets document, section, and block action density summaries.
func (w *walker) measureActionDensity() {
	if !w.syntaxParsed {
		w.result.RequirementActionDensity = unavailableActionDensity(w.syntaxReason)
		for i := range w.result.Sections {
			w.result.Sections[i].RequirementActionDensity = unavailableActionDensity(w.syntaxReason)
		}
		for i := range w.result.Blocks {
			w.result.Blocks[i].ActionDensity = unavailableBlockActionDensity(w.syntaxReason)
		}
		return
	}

	sectionTotals := make([]actionTally, len(w.result.Sections))
	var document actionTally
	for i := range w.result.Blocks {
		block := &w.result.Blocks[i]
		var tally actionTally
		for _, sentence := range block.Sentences {
			tally.add(sentence)
			sectionTotals[block.Section].add(sentence)
			document.add(sentence)
		}
		block.ActionDensity = tally.blockMetric()
	}
	w.result.RequirementActionDensity = document.metric()
	for i := range w.result.Sections {
		w.result.Sections[i].RequirementActionDensity = sectionTotals[i].metric()
	}
}

type actionTally struct {
	total     int
	sentences int
	max       int
	densest   *DensestActionSentence
}

func (t *actionTally) add(sentence Sentence) {
	t.total += sentence.ActionUnits
	t.sentences++
	if sentence.ActionUnits > t.max {
		t.max = sentence.ActionUnits
		if t.densest == nil {
			t.densest = &DensestActionSentence{}
		}
		*t.densest = DensestActionSentence{
			ActionUnits: sentence.ActionUnits,
			Line:        sentence.Line,
			Text:        sentence.opening,
		}
	}
}

func (t actionTally) metric() RequirementActionDensity {
	metric := RequirementActionDensity{Available: true, Total: t.total, Densest: t.densest}
	if t.sentences > 0 {
		metric.Value = float64(t.total) / float64(t.sentences)
	}
	return metric
}

func (t actionTally) blockMetric() BlockActionDensity {
	metric := BlockActionDensity{Available: true, Total: t.total, Max: t.max}
	if t.sentences > 0 {
		metric.Mean = float64(t.total) / float64(t.sentences)
	}
	return metric
}
