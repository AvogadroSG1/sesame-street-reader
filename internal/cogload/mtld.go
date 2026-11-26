package cogload

import "slices"

// mtldThreshold is the type-token ratio below which an MTLD factor completes.
const mtldThreshold = 0.72

// mtldMinimumWords is the number of eligible Words a Document or Section needs
// before its MTLD is measured.
const mtldMinimumWords = 100

// MTLDStatus says whether an MTLD has a value.
type MTLDStatus string

const (
	// MTLDOK means the MTLD has a value.
	MTLDOK MTLDStatus = "ok"
	// MTLDTooShort means the text has fewer eligible Words than the minimum.
	MTLDTooShort MTLDStatus = "too_short"
	// MTLDUndefined means every eligible type is distinct, so no factor
	// completes and the MTLD has no value.
	MTLDUndefined MTLDStatus = "undefined"
)

// MTLD is the lexical diversity of a Document or a Section, measured by
// McCarthy and Jarvis (2010).
type MTLD struct {
	// Status says whether Value holds a measurement.
	Status MTLDStatus
	// Value is the MTLD. It is meaningful only when Status is MTLDOK.
	Value float64
	// EligibleWords is the number of Words that take part in the measurement.
	EligibleWords int
}

// measureMTLD measures the MTLD of the types of the eligible Words, in document
// order. A text under the minimum is too short, and a text whose factors do not
// complete in one direction is undefined.
func measureMTLD(types []string) MTLD {
	m := MTLD{EligibleWords: len(types)}
	if len(types) < mtldMinimumWords {
		m.Status = MTLDTooShort
		return m
	}
	value, ok := mtldValue(types)
	if !ok {
		m.Status = MTLDUndefined
		return m
	}
	m.Status = MTLDOK
	m.Value = value
	return m
}

// mtldValue is the mean of the forward and the backward MTLD of the types. It
// reports false when the factors of either direction are 0.
func mtldValue(types []string) (float64, bool) {
	reversed := slices.Clone(types)
	slices.Reverse(reversed)
	forward := mtldFactors(types)
	backward := mtldFactors(reversed)
	if forward == 0 || backward == 0 {
		return 0, false
	}
	n := float64(len(types))
	return (n/forward + n/backward) / 2, true
}

// mtldFactors counts the factors of one pass over the types. The running
// type-token ratio is kept; each time it drops below the threshold one factor
// completes and the count starts again. The words left over add a partial
// factor, (1 - ratio) / (1 - threshold). The result is 0 when no factor
// completes and every type is distinct.
func mtldFactors(types []string) float64 {
	factors := 0.0
	seen := map[string]struct{}{}
	n := 0
	for _, t := range types {
		seen[t] = struct{}{}
		n++
		if float64(len(seen))/float64(n) < mtldThreshold {
			factors++
			seen = map[string]struct{}{}
			n = 0
		}
	}
	if n > 0 {
		factors += (1 - float64(len(seen))/float64(n)) / (1 - mtldThreshold)
	}
	return factors
}
