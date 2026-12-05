package cogload

import (
	"strings"
	"unicode"

	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

const (
	comparisonMarkerWeight      = 1.5
	repeatedAttributeSlotWeight = 1.0
	specTokenWeight             = 0.5
	tablePresentFactor          = 0.5
	tableAbsentFactor           = 1.0
)

// ProseComparisonDensity summarizes Prose Comparison & Pseudo-Table Density for
// a Document or Section.
type ProseComparisonDensity struct {
	// Value is the density per 100 Words: (Score / Words) * 100, or 0 when Words == 0.
	Value float64
	// Score is the total weighted cue score after the Section table-presence factor.
	Score float64
	// RawScore is the weighted cue score before the Section table-presence factor.
	RawScore float64
	// ComparisonMarkers is the count of matched Comparison Markers.
	ComparisonMarkers int
	// RepeatedAttributeSlots is the count of Repeated Attribute Slot repeats.
	RepeatedAttributeSlots int
	// SpecTokens is the count of matched Spec Tokens.
	SpecTokens int
	// Tables is the number of Markdown tables in this scope.
	Tables int
	// TableFreeSections is the count of prose-bearing Sections with zero tables.
	TableFreeSections int
	// DensestBlock is the Prose Block with the highest Score (first wins a tie),
	// or nil when no Prose Block has a positive Score. Populated on Document.
	DensestBlock *DensestComparisonBlock
	// DensestSection is the Section with the highest Score (first wins a tie),
	// or nil when no Section has a positive Score. Populated on Document.
	DensestSection *DensestComparisonSection
}

// BlockProseComparison summarizes Prose Comparison & Pseudo-Table Density for
// one Prose Block.
type BlockProseComparison struct {
	Value                  float64
	Score                  float64
	RawScore               float64
	ComparisonMarkers      int
	RepeatedAttributeSlots int
	SpecTokens             int
}

// DensestComparisonBlock is the Prose Block with the highest Prose Comparison Score.
type DensestComparisonBlock struct {
	Score                  float64
	Value                  float64
	ComparisonMarkers      int
	RepeatedAttributeSlots int
	SpecTokens             int
	Line                   int
	Text                   string
}

// DensestComparisonSection is the Section with the highest Prose Comparison Score.
type DensestComparisonSection struct {
	Title  string
	Line   int
	Score  float64
	Value  float64
	Tables int
}

// comparisonPhrases lists the closed Comparison Marker lexicon ordered longest-first
// so multi-word markers (such as "instead of" or "in contrast to") match before
// shorter prefixes ("instead", "in contrast").
var comparisonPhrases = [][]string{
	{"on", "the", "other", "hand"},
	{"in", "contrast", "to"},
	{"as", "opposed", "to"},
	{"instead", "of"},
	{"rather", "than"},
	{"compared", "to"},
	{"compared", "with"},
	{"in", "contrast"},
	{"by", "contrast"},
	{"whereas"},
	{"while"},
	{"instead"},
	{"unlike"},
	{"versus"},
	{"vs."},
	{"vs"},
	{"alternatively"},
	{"conversely"},
}

// slotMetaNouns are ultra-generic nouns excluded from Repeated Attribute Slots.
var slotMetaNouns = map[string]bool{
	"thing":   true,
	"way":     true,
	"time":    true,
	"case":    true,
	"example": true,
	"part":    true,
	"one":     true,
}

// slotAssignmentVerbs are copular/assignment verbs that form a slot-value pair
// immediately after a candidate attribute noun (e.g. "SLA is 99.9%", "auth uses OAuth").
var slotAssignmentVerbs = map[string]bool{
	"is":       true,
	"are":      true,
	"uses":     true,
	"requires": true,
	"supports": true,
}

// specUnitSuffixes are technical and SI unit suffixes that turn a leading number
// token (such as "200ms", "10MB", "5s", "3x") into a Spec Token.
var specUnitSuffixes = map[string]bool{
	"ns":   true,
	"us":   true,
	"µs":   true,
	"μs":   true,
	"ms":   true,
	"s":    true,
	"sec":  true,
	"secs": true,
	"min":  true,
	"mins": true,
	"hr":   true,
	"hrs":  true,
	"h":    true,
	"d":    true,
	"b":    true,
	"kb":   true,
	"mb":   true,
	"gb":   true,
	"tb":   true,
	"pb":   true,
	"kib":  true,
	"mib":  true,
	"gib":  true,
	"tib":  true,
	"bps":  true,
	"kbps": true,
	"mbps": true,
	"gbps": true,
	"rps":  true,
	"qps":  true,
	"ops":  true,
	"tps":  true,
	"hz":   true,
	"khz":  true,
	"mhz":  true,
	"ghz":  true,
	"px":   true,
	"x":    true,
	"k":    true,
	"m":    true,
}

func (w *walker) measureProseComparison() {
	entityNames := declaredEntityNames(w.entityVocabulary)
	blocks := w.result.Blocks
	sections := w.result.Sections

	// Per-block marker counts, spec token counts, and per-sentence attribute slots.
	type blockCounts struct {
		markers int
		slots   int
		specs   int
	}
	counts := make([]blockCounts, len(blocks))

	// listItemSlots tracks, for each listGroup, the ordered list of distinct
	// listItems and the slot lemmas seen in each item.
	type listItemRecord struct {
		firstBlock int
		slots      map[string]struct{}
	}
	listItemsByGroup := make(map[int][]*listItemRecord)
	listItemIndex := make(map[int]map[int]*listItemRecord)

	for bi := range blocks {
		block := &blocks[bi]
		paragraphSlotSentences := make(map[string]int)

		var itemRec *listItemRecord
		if block.Kind == KindListItem && block.listGroup > 0 {
			byItem := listItemIndex[block.listGroup]
			if byItem == nil {
				byItem = make(map[int]*listItemRecord)
				listItemIndex[block.listGroup] = byItem
			}
			itemRec = byItem[block.listItem]
			if itemRec == nil {
				itemRec = &listItemRecord{firstBlock: bi, slots: make(map[string]struct{})}
				byItem[block.listItem] = itemRec
				listItemsByGroup[block.listGroup] = append(listItemsByGroup[block.listGroup], itemRec)
			}
		}

		for si := range block.Sentences {
			sent := &block.Sentences[si]
			counts[bi].markers += countComparisonMarkers(sent.Words)
			specFlags := findSpecTokens(sent, w.vocab)
			for _, isSpec := range specFlags {
				if isSpec {
					counts[bi].specs++
				}
			}
			sentSlots := extractAttributeSlots(sent, specFlags, w.vocab, w.lemmatizer, entityNames)
			if itemRec != nil {
				for slot := range sentSlots {
					itemRec.slots[slot] = struct{}{}
				}
			} else {
				for slot := range sentSlots {
					paragraphSlotSentences[slot]++
				}
			}
		}

		if itemRec == nil {
			for _, occurrences := range paragraphSlotSentences {
				if occurrences >= 2 {
					counts[bi].slots += occurrences - 1
				}
			}
		}
	}

	// Count Repeated Attribute Slots across sibling list items in each Markdown list,
	// attributing each repeat to the sibling list item's first Prose Block so that
	// block counts sum cleanly to Section and Document totals.
	for _, items := range listItemsByGroup {
		seen := make(map[string]bool)
		for _, item := range items {
			for slot := range item.slots {
				if seen[slot] {
					counts[item.firstBlock].slots++
				} else {
					seen[slot] = true
				}
			}
		}
	}

	// Compute per-block, per-section, and document scores and densities.
	var doc ProseComparisonDensity
	doc.Tables = w.result.Tables

	for bi := range blocks {
		block := &blocks[bi]
		sec := &sections[block.Section]
		factor := tableAbsentFactor
		if sec.Tables > 0 {
			factor = tablePresentFactor
		}

		c := counts[bi]
		raw := float64(comparisonMarkerWeight*float64(c.markers)) +
			float64(repeatedAttributeSlotWeight*float64(c.slots)) +
			float64(specTokenWeight*float64(c.specs))
		score := float64(raw * factor)
		density := 0.0
		if block.Words > 0 {
			density = (score / float64(block.Words)) * 100
		}

		block.ProseComparison = BlockProseComparison{
			Value:                  density,
			Score:                  score,
			RawScore:               raw,
			ComparisonMarkers:      c.markers,
			RepeatedAttributeSlots: c.slots,
			SpecTokens:             c.specs,
		}

		sec.ProseComparison.ComparisonMarkers += c.markers
		sec.ProseComparison.RepeatedAttributeSlots += c.slots
		sec.ProseComparison.SpecTokens += c.specs
		sec.ProseComparison.RawScore += raw
		sec.ProseComparison.Score += score

		if score > 0 && (doc.DensestBlock == nil || score > doc.DensestBlock.Score) {
			doc.DensestBlock = &DensestComparisonBlock{
				Score:                  score,
				Value:                  density,
				ComparisonMarkers:      c.markers,
				RepeatedAttributeSlots: c.slots,
				SpecTokens:             c.specs,
				Line:                   block.Line,
				Text:                   block.opening,
			}
		}
	}

	for si := range sections {
		sec := &sections[si]
		sec.ProseComparison.Tables = sec.Tables
		if sec.Words > 0 {
			sec.ProseComparison.Value = (sec.ProseComparison.Score / float64(sec.Words)) * 100
			if sec.Tables == 0 {
				doc.TableFreeSections++
			}
		}

		doc.ComparisonMarkers += sec.ProseComparison.ComparisonMarkers
		doc.RepeatedAttributeSlots += sec.ProseComparison.RepeatedAttributeSlots
		doc.SpecTokens += sec.ProseComparison.SpecTokens
		doc.RawScore += sec.ProseComparison.RawScore
		doc.Score += sec.ProseComparison.Score

		if sec.ProseComparison.Score > 0 && (doc.DensestSection == nil || sec.ProseComparison.Score > doc.DensestSection.Score) {
			doc.DensestSection = &DensestComparisonSection{
				Title:  sec.Title,
				Line:   sec.Line,
				Score:  sec.ProseComparison.Score,
				Value:  sec.ProseComparison.Value,
				Tables: sec.Tables,
			}
		}
	}

	if w.result.Words > 0 {
		doc.Value = (doc.Score / float64(w.result.Words)) * 100
	}
	w.result.ProseComparison = doc
}

func declaredEntityNames(v *vocabulary.Vocabulary) map[string]bool {
	if v == nil {
		return nil
	}
	entities := v.Entities()
	if len(entities) == 0 {
		return nil
	}
	names := make(map[string]bool, len(entities))
	for _, e := range entities {
		if len(e.Words) == 1 {
			names[vocabulary.Fold(e.Words[0])] = true
		}
		if e.Canonical != "" {
			names[vocabulary.Fold(e.Canonical)] = true
		}
	}
	return names
}

func isVocabIdentifier(vocab *vocabMatcher, w Word) bool {
	if vocab == nil || vocab.identifiers == nil || w.Kind != WordKindIdentifier {
		return false
	}
	node := vocab.identifiers.nodes[w.Text]
	return node != nil && len(node.terms) > 0
}

func countComparisonMarkers(words []Word) int {
	count := 0
	for i := 0; i < len(words); {
		if words[i].Kind != WordKindWord || words[i].Immutable {
			i++
			continue
		}
		matched := 0
		for _, phrase := range comparisonPhrases {
			if matchComparisonPhrase(words, i, phrase) {
				matched = len(phrase)
				break
			}
		}
		if matched > 0 {
			count++
			i += matched
		} else {
			i++
		}
	}
	return count
}

func matchComparisonPhrase(words []Word, start int, phrase []string) bool {
	if start+len(phrase) > len(words) {
		return false
	}
	for k, target := range phrase {
		w := words[start+k]
		if w.Kind != WordKindWord || w.Immutable || w.Lower != target {
			return false
		}
	}
	return true
}

func findSpecTokens(sent *Sentence, vocab *vocabMatcher) []bool {
	flags := make([]bool, len(sent.Words))
	for i, w := range sent.Words {
		flags[i] = isSpecToken(sent, i, w, vocab)
	}
	return flags
}

func isSpecToken(sent *Sentence, idx int, w Word, vocab *vocabMatcher) bool {
	if w.Kind == WordKindCode {
		return true
	}
	if w.Immutable || isVocabIdentifier(vocab, w) {
		return false
	}
	rawChunk := wordVisibleChunk(sent, idx)
	rawToken, prefix := splitChunkToken(rawChunk)

	// 1. Prose CLI flags (e.g. --timeout, --dry-run).
	if isCLIFlag(rawToken) {
		return true
	}

	// 2. Key=value or colon-scoped permission/config tokens (e.g. max_retries=3, read:org).
	if isKeyValueToken(rawToken) || isColonScopedToken(rawToken) {
		return true
	}

	// 3. Numeric limits, percentages, thresholds, or numeric+unit tokens.
	if w.Kind == WordKindNumber {
		if strings.HasSuffix(rawToken, "%") {
			return true
		}
		if hasLeadingComparator(rawToken, prefix) {
			return true
		}
		return false
	}
	if isNumericWithUnit(w.Lower) {
		return true
	}
	return false
}

func wordVisibleChunk(sent *Sentence, idx int) string {
	if idx < 0 || idx >= len(sent.wordEnds) {
		return ""
	}
	prevEnd := 0
	if idx > 0 {
		prevEnd = sent.wordEnds[idx-1]
	}
	end := sent.wordEnds[idx]
	if prevEnd < 0 || end < prevEnd || end > len(sent.visible) {
		return ""
	}
	return sent.visible[prevEnd:end]
}

// splitChunkToken splits the visible chunk ending at a Word into the preceding
// text (spaces/punctuation/comparators) and the token itself.
func splitChunkToken(chunk string) (rawToken, prefix string) {
	trimmed := strings.TrimRightFunc(chunk, unicode.IsSpace)
	lastSpace := strings.LastIndexFunc(trimmed, unicode.IsSpace)
	if lastSpace < 0 {
		return trimmed, ""
	}
	return trimmed[lastSpace+1:], trimmed[:lastSpace]
}

func trimOpeners(s string) string {
	return strings.TrimLeftFunc(s, isOpener)
}

func isCLIFlag(rawToken string) bool {
	s := trimOpeners(rawToken)
	if !strings.HasPrefix(s, "--") || len(s) < 3 {
		return false
	}
	return isASCIILetter(s[2])
}

func isKeyValueToken(rawToken string) bool {
	s := strings.TrimFunc(rawToken, func(r rune) bool {
		return isOpener(r) || isTrailingNoise(r)
	})
	if strings.Contains(s, "://") {
		return false
	}
	left, right, ok := strings.Cut(s, "=")
	if !ok || left == "" || right == "" {
		return false
	}
	// Reject bare comparison operators like <= or >= where left is empty or symbol.
	if !isASCIILetter(left[0]) {
		return false
	}
	for i := range len(left) {
		c := left[i]
		if !isASCIILetter(c) && !isASCIIDigit(c) && c != '_' && c != '-' && c != '.' {
			return false
		}
	}
	return strings.ContainsFunc(right, isWordRune)
}

func isColonScopedToken(rawToken string) bool {
	s := strings.TrimFunc(rawToken, func(r rune) bool {
		return isOpener(r) || isTrailingNoise(r)
	})
	if strings.Contains(s, "://") {
		return false
	}
	left, right, ok := strings.Cut(s, ":")
	if !ok || left == "" || right == "" {
		return false
	}
	if !isASCIILetter(left[0]) || (!isASCIILetter(right[0]) && right[0] != '*') {
		return false
	}
	for i := range len(left) {
		c := left[i]
		if !isASCIILetter(c) && !isASCIIDigit(c) && c != '_' && c != '-' {
			return false
		}
	}
	for i := range len(right) {
		c := right[i]
		if !isASCIILetter(c) && !isASCIIDigit(c) && c != '_' && c != '-' && c != '*' && c != ':' {
			return false
		}
	}
	return true
}

func hasLeadingComparator(rawToken, prefix string) bool {
	s := trimOpeners(rawToken)
	for _, op := range []string{"<=", ">=", "<", ">", "≤", "≥"} {
		if strings.HasPrefix(s, op) {
			return true
		}
	}
	p := strings.TrimSpace(prefix)
	for _, op := range []string{"<=", ">=", "<", ">", "≤", "≥"} {
		if strings.HasSuffix(p, op) {
			return true
		}
	}
	return false
}

func isNumericWithUnit(lower string) bool {
	if len(lower) < 2 || !isASCIIDigit(lower[0]) {
		return false
	}
	i := 0
	for i < len(lower) && (isASCIIDigit(lower[i]) || lower[i] == '.' || lower[i] == ',') {
		i++
	}
	if i == 0 || i >= len(lower) {
		return false
	}
	suffix := lower[i:]
	return specUnitSuffixes[suffix]
}

func extractAttributeSlots(
	sent *Sentence,
	specFlags []bool,
	vocab *vocabMatcher,
	lemmatizer Lemmatizer,
	entityNames map[string]bool,
) map[string]struct{} {
	slots := make(map[string]struct{})
	words := sent.Words
	for i, w := range words {
		if w.Immutable || isVocabIdentifier(vocab, w) {
			continue
		}
		// Inline key=value token (e.g. "timeout=5s", "auth=OAuth"): treat key as slot.
		rawToken, _ := splitChunkToken(wordVisibleChunk(sent, i))
		if isKeyValueToken(rawToken) {
			s := strings.TrimFunc(rawToken, func(r rune) bool {
				return isOpener(r) || isTrailingNoise(r)
			})
			key, _, _ := strings.Cut(s, "=")
			keyLower := strings.ToLower(key)
			if len(keyLower) >= 2 && !slotMetaNouns[keyLower] && !entityNames[keyLower] {
				slot := lemmaOf(lemmatizer, keyLower)
				if !slotMetaNouns[slot] && !entityNames[slot] {
					slots[slot] = struct{}{}
				}
			}
			continue
		}

		if w.Kind != WordKindWord {
			continue
		}
		slot := w.Lemma
		if slot == "" {
			slot = w.Lower
		}
		if slot == "" || slotMetaNouns[slot] || entityNames[w.Lower] || entityNames[slot] {
			continue
		}

		// Inspect the gap immediately after word i in Sentence.visible.
		gap := gapAfterWord(sent, i)
		if hasSlotPunctuation(gap) {
			// Explicit "Label: value" or "Label = value" accepts NN/NNS/NNP/NNPS
			// because capitalized slot labels (e.g. "Auth: OAuth", "SLA: 99.9%")
			// are often tagged NNP by prose/v3.
			if w.POS == "NN" || w.POS == "NNS" || w.POS == "NNP" || w.POS == "NNPS" {
				slots[slot] = struct{}{}
			}
			continue
		}

		// For non-punctuated slot-value followers (verb, number, or Spec Token),
		// require a common noun (NN/NNS) and no clause-breaking punctuation in gap.
		if w.POS != "NN" && w.POS != "NNS" {
			continue
		}
		if i+1 >= len(words) || strings.ContainsAny(gap, ",;.") {
			continue
		}
		next := words[i+1]
		if (next.Kind == WordKindWord && slotAssignmentVerbs[next.Lower]) ||
			next.Kind == WordKindNumber ||
			specFlags[i+1] {
			slots[slot] = struct{}{}
		}
	}
	return slots
}

func gapAfterWord(sent *Sentence, idx int) string {
	if idx < 0 || idx >= len(sent.wordEnds) {
		return ""
	}
	start := sent.wordEnds[idx]
	if start < 0 || start >= len(sent.visible) {
		return ""
	}
	end := len(sent.visible)
	if idx+1 < len(sent.wordEnds) {
		nextEnd := sent.wordEnds[idx+1]
		if nextEnd <= len(sent.visible) && nextEnd >= start {
			// Stop before the next word's visible text starts.
			nextChunk := sent.visible[start:nextEnd]
			rawNext, prefix := splitChunkToken(nextChunk)
			if prefix != "" {
				return prefix
			}
			// No space between word i and word i+1: return text before rawNext.
			end = start + len(nextChunk) - len(rawNext)
		}
	}
	if end < start {
		return ""
	}
	return sent.visible[start:end]
}

func hasSlotPunctuation(gap string) bool {
	trimmed := strings.TrimSpace(gap)
	return strings.HasPrefix(trimmed, ":") || strings.HasPrefix(trimmed, "=")
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}
