package cogload

import (
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
	"golang.org/x/text/cases"
)

// ChurnStatus reports whether an entity transition rate can be computed.
type ChurnStatus string

const (
	// ChurnOK means at least two Entity-bearing Sentences make a rate available.
	ChurnOK ChurnStatus = "ok"
	// ChurnTooShort means fewer than two Entity-bearing Sentences were found.
	ChurnTooShort ChurnStatus = "too short"
)

// EntityLayerChurn summarizes distinct Entities and transitions in a Document or Section.
type EntityLayerChurn struct {
	Available            bool
	Reason               string
	MeanDistinctEntities float64
	MaxDistinctEntities  int
	Transitions          int
	TransitionStatus     ChurnStatus
	TransitionRate       float64
	DensestEntitiesBlock *DensestEntitiesBlock
	MostTransitionsBlock *MostTransitionsBlock
}

// BlockEntityLayerChurn summarizes Entities in one Prose Block.
type BlockEntityLayerChurn struct {
	Available        bool
	Reason           string
	DistinctEntities int
	Transitions      int
	TransitionStatus ChurnStatus
	TransitionRate   float64
}

// DensestEntitiesBlock is the Prose Block with the most distinct Entities.
type DensestEntitiesBlock struct {
	DistinctEntities int
	Line             int
	Text             string
}

// MostTransitionsBlock is the Prose Block with the most Churn Transitions.
type MostTransitionsBlock struct {
	Transitions    int
	TransitionRate float64
	Line           int
	Text           string
}

func unavailableEntityLayerChurn(reason string) EntityLayerChurn {
	return EntityLayerChurn{Reason: reason}
}

func unavailableBlockEntityLayerChurn(reason string) BlockEntityLayerChurn {
	return BlockEntityLayerChurn{Reason: reason}
}

// measureEntityLayerChurn discovers Entity mentions and summarizes them at every scope.
func (w *walker) measureEntityLayerChurn() {
	if !w.syntaxParsed {
		w.markEntityLayerChurnUnavailable(w.syntaxReason)
		return
	}
	caps := w.result.SyntaxCapabilities
	if !caps.Spacy.Available || !caps.Gliner.Available {
		var reasons []string
		if !caps.Spacy.Available {
			reason := caps.Spacy.Reason
			if reason == "" {
				reason = "spaCy capability is unavailable"
			}
			reasons = append(reasons, "spaCy: "+reason)
		}
		if !caps.Gliner.Available {
			reason := caps.Gliner.Reason
			if reason == "" {
				reason = "GLiNER capability is unavailable"
			}
			reasons = append(reasons, "GLiNER: "+reason)
		}
		w.markEntityLayerChurnUnavailable(strings.Join(reasons, "; "))
		return
	}

	sectionTallies := make([]entityChurnTally, len(w.result.Sections))
	var document entityChurnTally
	for i := range w.result.Blocks {
		block := &w.result.Blocks[i]
		var blockTally entityChurnTally
		for j := range block.Sentences {
			sentence := &block.Sentences[j]
			mentions := sentenceEntityMentions(sentence, w.entityVocabulary)
			sentence.entityMentions = mentions
			sentence.Entities = make([]string, 0, len(mentions))
			for _, mention := range mentions {
				sentence.Entities = append(sentence.Entities, mention.name)
			}
			sentence.PrimaryEntity = primaryEntity(mentions, sentence.NsubjSpan)
			blockTally.addSentence(*sentence)
		}
		blockTally.setWorstBlocks(block)
		block.EntityLayerChurn = blockTally.blockMetric()
		sectionTallies[block.Section].addBlock(blockTally)
		document.addBlock(blockTally)
	}
	w.result.EntityLayerChurn = document.metric()
	for i := range w.result.Sections {
		w.result.Sections[i].EntityLayerChurn = sectionTallies[i].metric()
	}
}

func (w *walker) markEntityLayerChurnUnavailable(reason string) {
	w.result.EntityLayerChurn = unavailableEntityLayerChurn(reason)
	for i := range w.result.Sections {
		w.result.Sections[i].EntityLayerChurn = unavailableEntityLayerChurn(reason)
	}
	for i := range w.result.Blocks {
		w.result.Blocks[i].EntityLayerChurn = unavailableBlockEntityLayerChurn(reason)
		for j := range w.result.Blocks[i].Sentences {
			w.result.Blocks[i].Sentences[j].Entities = nil
			w.result.Blocks[i].Sentences[j].entityMentions = nil
			w.result.Blocks[i].Sentences[j].PrimaryEntity = ""
		}
	}
}

type entityMention struct {
	start, end int
	name       string
	label      string
}

func sentenceEntityMentions(sentence *Sentence, vocab *vocabulary.Vocabulary) []entityMention {
	text := []rune(sentence.syntaxText)
	byteOffsets := make([]int, len(text)+1)
	runeIndex := 0
	for byteOffset := range sentence.syntaxText {
		byteOffsets[runeIndex] = byteOffset
		runeIndex++
	}
	byteOffsets[len(text)] = len(sentence.syntaxText)
	masked := maskedSyntaxCharacters(sentence.syntaxAt, len(text))
	ignores := vocab.EntityIgnores()
	var patterns []entityPattern
	for _, spelling := range vocab.Entities() {
		if len(spelling.Words) == 0 {
			continue
		}
		spellingText := strings.Join(spelling.Words, " ")
		lastWord := vocabulary.Fold(spelling.Words[len(spelling.Words)-1])
		patterns = append(patterns, entityPattern{
			text:      spellingText,
			folded:    vocabulary.Fold(spellingText),
			lastWord:  lastWord,
			canonical: spelling.Canonical,
		})
	}
	var foldedText foldedEntityText
	if len(patterns) > 0 {
		foldedText = foldEntityText(text)
	}
	var mentions []entityMention
	var vocabSpans []SyntaxSpan
	for pos := 0; pos < len(text); {
		if masked[pos] || (pos > 0 && !masked[pos-1] && entityWordRune(text[pos-1])) {
			pos++
			continue
		}
		bestEnd := -1
		var bestPattern entityPattern
		for _, pattern := range patterns {
			end, ok := phraseRunesEnd(sentence.syntaxText, text, byteOffsets, foldedText, pos, pattern, masked)
			if !ok || overlapsMasked(pos, end, masked) {
				continue
			}
			spanText := sentence.syntaxText[byteOffsets[pos]:byteOffsets[end]]
			if ignoredEntity(spanText, pattern.canonical, ignores) {
				continue
			}
			if end > bestEnd {
				bestEnd = end
				bestPattern = pattern
			}
		}
		if bestEnd < 0 {
			pos++
			continue
		}
		vocabSpans = append(vocabSpans, SyntaxSpan{Start: pos, End: bestEnd})
		mentions = append(mentions, entityMention{
			start: pos,
			end:   bestEnd,
			name:  bestPattern.canonical,
			label: overlappingGlinerLabel(pos, bestEnd, sentence.syntaxEntities, len(text), masked),
		})
		pos = bestEnd
	}
	for _, entity := range sentence.syntaxEntities {
		start, end := entity.Start, entity.End
		if start < 0 || end <= start || end > len(text) || overlapsMasked(start, end, masked) ||
			overlapsSortedMention(start, end, vocabSpans) {
			continue
		}
		name := strings.TrimSpace(entity.Normalized)
		if name == "" {
			continue
		}
		entityText := entity.Text
		if entityText == "" {
			entityText = string(text[start:end])
		}
		canonical := canonicalEntityName(entityText, name, patterns)
		if ignoredEntity(entityText, name, ignores) || ignoredEntity(entityText, canonical, ignores) {
			continue
		}
		mentions = append(mentions, entityMention{
			start: start,
			end:   end,
			name:  canonical,
			label: strings.ToLower(strings.TrimSpace(entity.Label)),
		})
	}
	slices.SortStableFunc(mentions, func(a, b entityMention) int {
		if a.start != b.start {
			return a.start - b.start
		}
		return a.end - b.end
	})
	unique := mentions[:0]
	for _, mention := range mentions {
		if len(unique) > 0 && unique[len(unique)-1].start == mention.start && unique[len(unique)-1].end == mention.end {
			continue
		}
		unique = append(unique, mention)
	}
	return unique
}

func overlappingGlinerLabel(start, end int, entities []EntitySpan, textLen int, masked []bool) string {
	bestLabel := ""
	bestOverlap := 0
	bestScore := -1.0
	for _, entity := range entities {
		if entity.Start < 0 || entity.End <= entity.Start || entity.End > textLen || overlapsMasked(entity.Start, entity.End, masked) {
			continue
		}
		label := strings.ToLower(strings.TrimSpace(entity.Label))
		if label == "" {
			continue
		}
		ovStart := max(start, entity.Start)
		ovEnd := min(end, entity.End)
		overlap := ovEnd - ovStart
		if overlap <= 0 {
			continue
		}
		if overlap > bestOverlap || (overlap == bestOverlap && entity.Score > bestScore) {
			bestOverlap = overlap
			bestScore = entity.Score
			bestLabel = label
		}
	}
	return bestLabel
}

type entityPattern struct {
	text      string
	folded    string
	lastWord  string
	canonical string
}

type foldedEntityText struct {
	text        string
	runeOffsets []int
	runeEnds    []int
}

func foldEntityText(text []rune) foldedEntityText {
	var builder strings.Builder
	builder.Grow(len(text))
	runeOffsets := make([]int, len(text)+1)
	caser := cases.Fold()
	var srcBuf [utf8.UTFMax]byte
	var dstBuf [16]byte
	for i, r := range text {
		runeOffsets[i] = builder.Len()
		if r < utf8.RuneSelf {
			if r >= 'A' && r <= 'Z' {
				r += 'a' - 'A'
			}
			builder.WriteByte(byte(r))
			continue
		}
		if r == '’' {
			builder.WriteByte('\'')
			continue
		}
		n := utf8.EncodeRune(srcBuf[:], r)
		caser.Reset()
		nDst, _, err := caser.Transform(dstBuf[:], srcBuf[:n], true)
		if err == nil {
			builder.Write(dstBuf[:nDst])
		} else {
			builder.WriteString(vocabulary.Fold(string(r)))
		}
	}
	runeOffsets[len(text)] = builder.Len()
	folded := builder.String()

	runeEnds := make([]int, len(folded)+1)
	for i := range runeEnds {
		runeEnds[i] = -1
	}
	runeEnds[0] = 0
	for i := 1; i < len(runeOffsets); i++ {
		runeEnds[runeOffsets[i]] = i
	}
	return foldedEntityText{text: folded, runeOffsets: runeOffsets, runeEnds: runeEnds}
}

func phraseRunesEnd(source string, text []rune, byteOffsets []int, foldedText foldedEntityText, start int, pattern entityPattern, masked []bool) (int, bool) {
	foldedStart := foldedText.runeOffsets[start]
	foldedEnd := foldedStart + len(pattern.folded)
	if pattern.folded == "" || foldedEnd > len(foldedText.text) ||
		!strings.HasPrefix(foldedText.text[foldedStart:], pattern.folded) {
		return 0, false
	}
	end := foldedText.runeEnds[foldedEnd]
	if end < 0 {
		return 0, false
	}
	if end < len(text) && !masked[end] {
		if len(pattern.lastWord) >= 3 && endsInSibilant(pattern.lastWord) && end+2 <= len(text) &&
			entityEqualFold(source[byteOffsets[end]:byteOffsets[end+2]], "es") &&
			(end+2 == len(text) || masked[end+2] || !entityWordRune(text[end+2])) {
			return end + 2, true
		}
		if end+1 <= len(text) &&
			entityEqualFold(source[byteOffsets[end]:byteOffsets[end+1]], "s") &&
			(end+1 == len(text) || masked[end+1] || !entityWordRune(text[end+1])) {
			return end + 1, true
		}
	}
	if end < len(text) && !masked[end] && entityWordRune(text[end]) {
		return 0, false
	}
	return end, true
}

func canonicalEntityName(entityText, normalized string, patterns []entityPattern) string {
	candidate := stripEntityDeterminer(entityText)
	foldedNormalized := vocabulary.Fold(strings.TrimSpace(normalized))
	for _, pattern := range patterns {
		if entityMatchesPattern(candidate, pattern) || foldedNormalized == pattern.folded {
			return pattern.canonical
		}
	}
	return normalized
}

func stripEntityDeterminer(text string) string {
	text = strings.TrimSpace(text)
	for _, determiner := range []string{"the", "a", "an"} {
		if len(text) <= len(determiner) || !strings.EqualFold(text[:len(determiner)], determiner) {
			continue
		}
		space, size := utf8.DecodeRuneInString(text[len(determiner):])
		if unicode.IsSpace(space) {
			return strings.TrimSpace(text[len(determiner)+size:])
		}
	}
	return text
}

func entityMatchesPattern(candidate string, pattern entityPattern) bool {
	candidate = strings.TrimSpace(candidate)
	if candidate == "" {
		return false
	}
	if entityEqualFold(candidate, pattern.text) ||
		entityHasFoldedStemSuffix(candidate, pattern.text, "s") ||
		entityHasFoldedStemSuffix(candidate, pattern.text, "S") ||
		entityHasFoldedStemSuffix(candidate, pattern.text, "'s") ||
		entityHasFoldedStemSuffix(candidate, pattern.text, "'S") ||
		entityHasFoldedStemSuffix(candidate, pattern.text, "’s") ||
		entityHasFoldedStemSuffix(candidate, pattern.text, "’S") {
		return true
	}
	return len(pattern.lastWord) >= 3 && endsInSibilant(pattern.lastWord) &&
		(entityHasFoldedStemSuffix(candidate, pattern.text, "es") ||
			entityHasFoldedStemSuffix(candidate, pattern.text, "eS") ||
			entityHasFoldedStemSuffix(candidate, pattern.text, "Es") ||
			entityHasFoldedStemSuffix(candidate, pattern.text, "ES"))
}

func entityHasFoldedStemSuffix(candidate, pattern, suffix string) bool {
	stem, ok := strings.CutSuffix(candidate, suffix)
	return ok && entityEqualFold(stem, pattern)
}
func entityEqualFold(text, phrase string) bool {
	return vocabulary.Fold(text) == vocabulary.Fold(phrase)
}

func ignoredEntity(text, normalized string, ignores []vocabulary.Spelling) bool {
	for _, spelling := range ignores {
		phrase := strings.Join(spelling.Words, " ")
		if entityEqualFold(text, phrase) || entityEqualFold(normalized, phrase) {
			return true
		}
	}
	return false
}

func entityWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_'
}

func maskedSyntaxCharacters(origins []span, textLength int) []bool {
	masked := make([]bool, textLength)
	if len(origins) > textLength {
		origins = origins[:textLength]
	}
	for start := 0; start < len(origins); {
		end := start + 1
		for end < len(origins) && origins[end] == origins[start] {
			end++
		}
		if end-start > 1 {
			for i := start; i < end; i++ {
				masked[i] = true
			}
		}
		start = end
	}
	return masked
}

func overlapsMasked(start, end int, masked []bool) bool {
	for i := start; i < end; i++ {
		if i < 0 || i >= len(masked) || masked[i] {
			return true
		}
	}
	return false
}

func overlapsSortedMention(start, end int, mentions []SyntaxSpan) bool {
	index := sort.Search(len(mentions), func(i int) bool {
		return mentions[i].End > start
	})
	return index < len(mentions) && mentions[index].Start < end
}

func primaryEntity(mentions []entityMention, subject *SyntaxSpan) string {
	if subject != nil && subject.End > subject.Start {
		for _, mention := range mentions {
			if mention.start < subject.End && subject.Start < mention.end {
				return mention.name
			}
		}
	}
	if len(mentions) > 0 {
		return mentions[0].name
	}
	return ""
}

type entityChurnTally struct {
	blocks           int
	distinctTotal    int
	maxDistinct      int
	transitions      int
	rateTotal        float64
	eligible         int
	densest          *DensestEntitiesBlock
	most             *MostTransitionsBlock
	distinctNames    map[string]struct{}
	entityBearing    int
	lastPrimary      string
	blockTransitions int
	blockDensest     *DensestEntitiesBlock
	blockMost        *MostTransitionsBlock
}

func (t *entityChurnTally) addSentence(sentence Sentence) {
	if t.distinctNames == nil {
		t.distinctNames = make(map[string]struct{})
	}
	for _, name := range sentence.Entities {
		t.distinctNames[entityFoldKey(name)] = struct{}{}
	}
	if sentence.PrimaryEntity == "" {
		return
	}
	primary := entityFoldKey(sentence.PrimaryEntity)
	if t.entityBearing > 0 && primary != t.lastPrimary {
		t.blockTransitions++
	}
	t.entityBearing++
	t.lastPrimary = primary
}

func (t *entityChurnTally) addBlock(block entityChurnTally) {
	t.blocks++
	distinct := len(block.distinctNames)
	t.distinctTotal += distinct
	if distinct > t.maxDistinct {
		t.maxDistinct = distinct
	}
	t.transitions += block.blockTransitions
	if block.entityBearing >= 2 {
		t.rateTotal += float64(block.blockTransitions) / float64(block.entityBearing-1)
		t.eligible++
	}
	if block.blockDensest != nil && (t.densest == nil || block.blockDensest.DistinctEntities > t.densest.DistinctEntities) {
		t.densest = block.blockDensest
	}
	if block.blockMost != nil && (t.most == nil || block.blockMost.Transitions > t.most.Transitions) {
		t.most = block.blockMost
	}
}

// entityFoldKey returns the full Unicode case-folded identity of an Entity.
func entityFoldKey(s string) string {
	return vocabulary.Fold(s)
}

func (t *entityChurnTally) setWorstBlocks(block *Block) {
	if len(t.distinctNames) > 0 {
		t.blockDensest = &DensestEntitiesBlock{
			DistinctEntities: len(t.distinctNames),
			Line:             block.Line,
			Text:             block.opening,
		}
	}
	if t.blockTransitions > 0 {
		t.blockMost = &MostTransitionsBlock{
			Transitions:    t.blockTransitions,
			TransitionRate: float64(t.blockTransitions) / float64(t.entityBearing-1),
			Line:           block.Line,
			Text:           block.opening,
		}
	}
}

func (t entityChurnTally) blockMetric() BlockEntityLayerChurn {
	metric := BlockEntityLayerChurn{
		Available:        true,
		DistinctEntities: len(t.distinctNames),
		Transitions:      t.blockTransitions,
		TransitionStatus: ChurnTooShort,
	}
	if t.entityBearing >= 2 {
		metric.TransitionStatus = ChurnOK
		metric.TransitionRate = float64(t.blockTransitions) / float64(t.entityBearing-1)
	}
	return metric
}

func (t entityChurnTally) metric() EntityLayerChurn {
	metric := EntityLayerChurn{
		Available:            true,
		MaxDistinctEntities:  t.maxDistinct,
		Transitions:          t.transitions,
		TransitionStatus:     ChurnTooShort,
		DensestEntitiesBlock: t.densest,
		MostTransitionsBlock: t.most,
	}
	if t.blocks > 0 {
		metric.MeanDistinctEntities = float64(t.distinctTotal) / float64(t.blocks)
	}
	if t.eligible > 0 {
		metric.TransitionStatus = ChurnOK
		metric.TransitionRate = t.rateTotal / float64(t.eligible)
	}
	return metric
}
