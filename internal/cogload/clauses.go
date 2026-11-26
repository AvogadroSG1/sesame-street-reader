package cogload

// ClausesPerTUnit is the Clauses per T-Unit of a Document or Section: its Clauses
// divided by its T-units, with the counts it is computed from.
type ClausesPerTUnit struct {
	// Available reports whether the Sentences were parsed. When it is false,
	// Reason says why, and the other fields are zero.
	Available bool
	// Reason is why the metric is unavailable.
	Reason string
	// Value is Clauses divided by TUnits. It is 0 when there are no T-units.
	Value float64
	// TUnits is the number of T-units.
	TUnits int
	// Clauses is the number of Clauses in the T-units.
	Clauses int
	// Densest is the T-unit with the most Clauses in the Document, the first in
	// document order on a tie. It is nil when there are no T-units, and it is nil
	// for every Section.
	Densest *DensestTUnit
}

// DensestTUnit is the T-unit with the most Clauses in a Document.
type DensestTUnit struct {
	// Clauses is the number of Clauses in the T-unit.
	Clauses int
	// Line is the 1-based line where the Sentence holding the T-unit starts.
	Line int
	// Text is the T-unit's text as written, in full when it has eight Words or
	// fewer, otherwise up to its eighth Word followed by "…".
	Text string
}

// unavailableClauses is the Clauses per T-Unit when the Sentences were not parsed.
func unavailableClauses(reason string) ClausesPerTUnit {
	return ClausesPerTUnit{Reason: reason}
}

// clausesMetric is the Clauses per T-Unit of the tallied Sentences.
func (t tunitTally) clausesMetric() ClausesPerTUnit {
	m := ClausesPerTUnit{
		Available: true,
		TUnits:    t.tunits,
		Clauses:   t.clauses,
	}
	if t.tunits > 0 {
		m.Value = float64(t.clauses) / float64(t.tunits)
	}
	return m
}

// densestTUnit returns the T-unit with the most Clauses in the Prose Blocks, in
// document order, so the first T-unit wins a tie. Fragments are left out, as the
// tally leaves them out, and so is a T-unit with no text to show. It returns nil
// when there is no such T-unit.
func densestTUnit(blocks []Block) *DensestTUnit {
	var densest *DensestTUnit
	for _, block := range blocks {
		for _, sentence := range block.Sentences {
			if sentence.Fragment {
				continue
			}
			for _, unit := range sentence.TUnits {
				if unit.opening == "" {
					continue
				}
				if densest == nil || unit.Clauses > densest.Clauses {
					densest = &DensestTUnit{Clauses: unit.Clauses, Line: sentence.Line, Text: unit.opening}
				}
			}
		}
	}
	return densest
}
