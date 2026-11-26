package cogload

// blockOpening returns the opening text of a Prose Block from its classified
// tokens and visible text. Its Words are the same Words that its Sentences hold.
func blockOpening(infos []tokenInfo, visible string) string {
	var ends []int // visible offsets just after the block's first Words
	for _, info := range infos {
		if info.isWord {
			ends = appendOpeningEnd(ends, wordEnd(info))
		}
	}
	return openingWords(visible, 0, len(visible), ends, openingWordCount)
}

// MaxBlock is the Prose Block with the most Words.
type MaxBlock struct {
	// Words is the number of Words in the block.
	Words int
	// Line is the 1-based line where the block's text starts.
	Line int
	// Text is the block's opening Words: its whole text when it has eight Words
	// or fewer, otherwise the text up to the eighth Word followed by "…".
	Text string
}

// ParagraphLength summarises the Prose Blocks of a Document.
type ParagraphLength struct {
	// Blocks is the number of Prose Blocks.
	Blocks int
	// Mean is the mean number of Words per Prose Block, or 0 when there are none.
	Mean float64
	// Max is the block with the most Words. The first block wins a tie. It is the
	// zero MaxBlock when there are no blocks.
	Max MaxBlock
}

// ParagraphLength returns the block count, the mean Words per block and the
// longest block of the Document. The Words are summed from the blocks themselves.
func (r Report) ParagraphLength() ParagraphLength {
	summary := ParagraphLength{Blocks: len(r.Blocks)}
	if len(r.Blocks) == 0 {
		return summary
	}
	total, longest := 0, 0
	for i, block := range r.Blocks {
		total += block.Words
		if block.Words > r.Blocks[longest].Words {
			longest = i
		}
	}
	summary.Mean = float64(total) / float64(len(r.Blocks))
	block := r.Blocks[longest]
	summary.Max = MaxBlock{Words: block.Words, Line: block.Line, Text: block.opening}
	return summary
}
