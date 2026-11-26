package cogload

import (
	"slices"
	"strings"
)

// nominalizationMinimumWords is the number of Words a Prose Block needs before
// its Nominalization Density is measured.
const nominalizationMinimumWords = 20

// nominalizationTopCount is the number of most frequent lemmas the Document lists.
const nominalizationTopCount = 5

// nominalTags are the Penn Treebank tags of a noun.
var nominalTags = map[string]bool{"NN": true, "NNS": true, "NNP": true, "NNPS": true}

// NominalizationStatus says whether a Prose Block has a Nominalization Density.
type NominalizationStatus string

const (
	// NominalizationOK means the block has a density.
	NominalizationOK NominalizationStatus = "ok"
	// NominalizationTooShort means the block has fewer Words than the minimum.
	NominalizationTooShort NominalizationStatus = "too_short"
)

// BlockNominalization is the Nominalization Density of one Prose Block.
type BlockNominalization struct {
	// Status says whether Value holds a density.
	Status NominalizationStatus
	// Value is the density, Nominalizations per Word times 100. It is meaningful
	// only when Status is NominalizationOK.
	Value float64
	// Nominalizations is the number of Nominalizations in the block, counting
	// each occurrence. Immutable Terms are not counted.
	Nominalizations int
	// Lemmas are the distinct lemmas of the block's Nominalizations, in order of
	// first appearance.
	Lemmas []string
}

// LemmaCount is a lemma and how many times it occurs.
type LemmaCount struct {
	Lemma string
	Count int
}

// DensestBlock is the Prose Block with the highest Nominalization Density.
type DensestBlock struct {
	// Line is the 1-based line where the block's text starts.
	Line int
	// Value is the block's density.
	Value float64
	// Lemmas are the block's distinct Nominalization lemmas, in order of first
	// appearance.
	Lemmas []string
}

// NominalizationDensity is the Nominalization Density of a Document.
type NominalizationDensity struct {
	// Value is the Nominalizations per Word times 100, over every Word of the
	// Document. A Document with no Words has a value of 0.
	Value float64
	// Nominalizations is the number of Nominalizations in the Document.
	Nominalizations int
	// Exempted is the number of Words that are Nominalizations apart from being
	// Immutable Terms.
	Exempted int
	// UntaggedSentences is the number of Sentences whose tokens could not be
	// aligned with their Words, so that none of their Words has a POS.
	UntaggedSentences int
	// Top lists up to five lemmas, most frequent first; equal counts are ordered
	// alphabetically.
	Top []LemmaCount
	// DensestBlock is the block with the highest density among blocks that have
	// status ok and at least one Nominalization. The first block wins a tie. It is
	// nil when no such block exists.
	DensestBlock *DensestBlock
}

// isNominalCandidate reports whether a Word passes the Nominalization definition
// apart from the Immutable Term exemption: it is a Word of kind word, tagged as a
// noun, whose lemma is not an exception and has a base form in the lexicon. For a
// hyphenated lemma, such as "cost-reduction", the part after the last hyphen is
// the one checked against the exceptions and the base-word check.
func isNominalCandidate(word Word, lexicon baseLexicon) bool {
	if word.Kind != WordKindWord || !nominalTags[word.POS] || word.Lemma == "" {
		return false
	}
	checked := lemmaAfterLastHyphen(word.Lemma)
	return !nominalizationExceptions[checked] && hasBaseForm(checked, lexicon)
}

// lemmaAfterLastHyphen returns the part of a lemma after its last hyphen, or the
// whole lemma when it has no hyphen.
func lemmaAfterLastHyphen(lemma string) string {
	if i := strings.LastIndexByte(lemma, '-'); i >= 0 {
		return lemma[i+1:]
	}
	return lemma
}

// measureNominalizations sets the Nominalization Density of each block and
// returns the Document's. The Document's total Words are the blocks' Words.
func measureNominalizations(blocks []Block, lexicon baseLexicon) NominalizationDensity {
	var doc NominalizationDensity
	counts := map[string]int{}
	words := 0
	for i := range blocks {
		block := &blocks[i]
		seen := map[string]bool{}
		var lemmas []string
		count := 0
		for _, sentence := range block.Sentences {
			for _, word := range sentence.Words {
				if !isNominalCandidate(word, lexicon) {
					continue
				}
				if word.Immutable {
					doc.Exempted++
					continue
				}
				count++
				counts[word.Lemma]++
				if !seen[word.Lemma] {
					seen[word.Lemma] = true
					lemmas = append(lemmas, word.Lemma)
				}
			}
		}
		block.Nominalization = BlockNominalization{
			Status:          NominalizationTooShort,
			Nominalizations: count,
			Lemmas:          lemmas,
		}
		if block.Words >= nominalizationMinimumWords {
			block.Nominalization.Status = NominalizationOK
			block.Nominalization.Value = density(count, block.Words)
		}
		words += block.Words
		doc.Nominalizations += count
	}
	doc.Value = density(doc.Nominalizations, words)
	doc.Top = topLemmas(counts)
	doc.DensestBlock = densestBlock(blocks)
	return doc
}

// density is the count per Word times 100, or 0 when there are no Words.
func density(count, words int) float64 {
	if words == 0 {
		return 0
	}
	return float64(count) / float64(words) * 100
}

// topLemmas returns up to nominalizationTopCount lemmas, by count descending and
// then alphabetically.
func topLemmas(counts map[string]int) []LemmaCount {
	top := make([]LemmaCount, 0, len(counts))
	for lemma, count := range counts {
		top = append(top, LemmaCount{Lemma: lemma, Count: count})
	}
	slices.SortFunc(top, func(a, b LemmaCount) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return strings.Compare(a.Lemma, b.Lemma)
	})
	return top[:min(len(top), nominalizationTopCount)]
}

// densestBlock returns the block with the highest density among blocks that
// have status ok and at least one Nominalization. The first block wins a tie.
func densestBlock(blocks []Block) *DensestBlock {
	var best *DensestBlock
	for _, block := range blocks {
		n := block.Nominalization
		if n.Status != NominalizationOK || n.Nominalizations == 0 {
			continue
		}
		if best == nil || n.Value > best.Value {
			best = &DensestBlock{Line: block.Line, Value: n.Value, Lemmas: n.Lemmas}
		}
	}
	return best
}
