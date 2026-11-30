package cogload

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SyntaxParser gives the syntax of Sentences and syntax-backed spans. It receives
// the text as read by the parser, matched Immutable Term spans, and masked Code
// Span / URL ranges in that text's character coordinates.
type SyntaxParser interface {
	ParseWithSpans(ctx context.Context, sentences []string, immutableSpans, codeSpans [][]SyntaxSpan) ([]SyntaxResult, error)
}

// SyntaxModelCapability describes whether one optional syntax model is available.
type SyntaxModelCapability struct {
	Available bool
	Model     string
	Revision  string
	Reason    string
}

// SyntaxCapabilities reports independent availability for syntax-backed models.
type SyntaxCapabilities struct {
	Spacy  SyntaxModelCapability
	Gliner SyntaxModelCapability
}

// SyntaxCapabilityProvider optionally reports model availability after parsing.
type SyntaxCapabilityProvider interface {
	SyntaxCapabilities() SyntaxCapabilities
}

// InlineEnumeration is a parsed chain of three or more parallel items.
type InlineEnumeration struct {
	Start int
	End   int
	Items int
}

// EntitySpan is a normalized GLiNER entity within one Sentence.
type EntitySpan struct {
	Text       string
	Normalized string
	Label      string
	Start      int
	End        int
	Score      float64
}

// ControlFlow holds per-Sentence control-flow structural counts extracted by
// the syntax parser.
type ControlFlow struct {
	CondClauses  int
	WhenClauses  int
	MaxCondDepth int
	ElseBranches int
	RetryLoops   int
	ParallelOps  int
}

// StateTransitionFromTo is an explicit "from X to Y" transition span pair in a Sentence.
type StateTransitionFromTo struct {
	From         SyntaxSpan
	To           SyntaxSpan
	HasStateNoun bool
}

// StateTransitionTo is an explicit "to/into STATE" target span in a Sentence.
type StateTransitionTo struct {
	To           SyntaxSpan
	HasStateNoun bool
}

// StateTransitionState is a state-token span for an EARS while guard or
// standalone lifecycle predicate in a Sentence.
type StateTransitionState struct {
	State SyntaxSpan
	Exit  bool
}

// StateTransitions holds per-Sentence state-transition span primitives in
// syntaxText rune coordinates.
type StateTransitions struct {
	FromTo       []StateTransitionFromTo
	ToState      []StateTransitionTo
	EarsWhile    []StateTransitionState
	LifecycleOps []StateTransitionState
}

// EntityInteraction is a directed predicate-argument interaction frame in
// syntaxText rune coordinates.
type EntityInteraction struct {
	Predicate      string
	SubjectSpan    *SyntaxSpan
	SubjectPronoun bool
	ObjectSpans    []SyntaxSpan
	RecipientSpans []SyntaxSpan
	PredicateGroup int
}

// SyntaxResult is the parse of one Sentence.
type SyntaxResult struct {
	// Fragment reports whether the Sentence has no T-unit.
	Fragment bool
	// TUnits lists the T-units in order. It is empty for a fragment.
	TUnits []SyntaxTUnit
	// ActionUnits is the number of distinct action predicates in the Sentence.
	ActionUnits int
	// InlineEnumerations lists the Sentence's 3-or-more-item coordination chains.
	InlineEnumerations []InlineEnumeration
	// Entities are normalized GLiNER spans when GLiNER is available.
	Entities []EntitySpan
	// GlinerError reports an inference error without affecting spaCy results.
	GlinerError string
	// NsubjSpan is the root clause's grammatical subject span, when present.
	NsubjSpan *SyntaxSpan
	// ControlFlow holds control-flow branching, loop, and parallelism counts.
	ControlFlow ControlFlow
	// StateTransitions holds state-transition span primitives in syntaxText coordinates.
	StateTransitions StateTransitions
	// EntityInteractions holds directed predicate-argument interaction frames.
	EntityInteractions []EntityInteraction
}

// SyntaxTUnit is one T-unit as a parser found it. Start and End are character
// offsets within the Sentence text, End exclusive.
type SyntaxTUnit struct {
	Clauses int
	Start   int
	End     int
}

// SyntaxSpan is a half-open character range within one Sentence's syntax text.
type SyntaxSpan struct {
	Start int
	End   int
}

// syntaxPlaceholder replaces each Code Span and bare URL in the text the parser
// reads, so that its contents do not confuse the parse.
const syntaxPlaceholder = "CODE"

// defaultSyntaxReason is the reason the syntax metrics are unavailable when an
// Analyzer has no parser and was not given one.
const defaultSyntaxReason = "no syntax parser is configured"

// TUnit is one T-unit of a Sentence.
type TUnit struct {
	// Clauses is the number of Clauses in the T-unit.
	Clauses int
	// Text is the T-unit's text as the parser read it, with each Code Span and
	// bare URL shown as CODE.
	Text string
	// opening is the T-unit's text as written, in full when it has eight Words or
	// fewer, otherwise up to its eighth Word followed by "…".
	opening string
	// line is the 1-based source line where the T-unit's first character is. It is
	// the line of its Sentence when the T-unit has no text.
	line int
}

// tokenLine locates a token of a Sentence: end is the visible offset, relative to
// the Sentence, just after the token, and line is the 1-based source line where the
// token starts.
type tokenLine struct {
	end  int
	line int
}

// lineAt returns the source line of the token that holds the character at visible
// offset at, relative to the Sentence. A character between tokens takes the line
// of the token after it. A Sentence with no token map gives its own line.
func (s *Sentence) lineAt(at int) int {
	i := sort.Search(len(s.tokenLines), func(i int) bool { return s.tokenLines[i].end > at })
	if i == len(s.tokenLines) {
		return s.Line
	}
	return s.tokenLines[i].line
}

// WithSyntaxParser sets the parser that gives each Sentence its fragment flag and
// T-units. All Sentences of a document go to the parser in one batch. A parser
// error leaves the syntax metrics unavailable, with the error as the reason.
func WithSyntaxParser(p SyntaxParser) Option {
	return func(a *Analyzer) {
		a.syntax = p
	}
}

// WithSyntaxUnavailable sets no parser. The syntax metrics are then unavailable,
// with the given reason. It is for callers that know why no parser can run.
func WithSyntaxUnavailable(reason string) Option {
	return func(a *Analyzer) {
		a.syntax = nil
		a.syntaxReason = reason
	}
}

func syntaxSpansForVisible(terms, syntaxAt []span, origin int) []SyntaxSpan {
	if len(terms) == 0 {
		return nil
	}

	out := make([]SyntaxSpan, 0, len(terms))
	next := 0
	for _, term := range terms {
		start, end := term.start-origin, term.end-origin
		for next < len(syntaxAt) && syntaxAt[next].end <= start {
			next++
		}
		first := next
		for next < len(syntaxAt) && syntaxAt[next].start < end {
			next++
		}
		if first < next {
			out = append(out, SyntaxSpan{Start: first, End: next})
		}
	}
	return out
}

// syntaxTargets returns the Sentences of the document in order, with the text the
// parser reads, its matched Immutable Term spans, and its masked Code Span / URL
// ranges.
func (w *walker) syntaxTargets() ([]*Sentence, []string, [][]SyntaxSpan, [][]SyntaxSpan) {
	var targets []*Sentence
	var texts []string
	var immutableSpans, codeSpans [][]SyntaxSpan
	for i := range w.result.Blocks {
		sentences := w.result.Blocks[i].Sentences
		for j := range sentences {
			targets = append(targets, &sentences[j])
			texts = append(texts, sentences[j].syntaxText)
			immutableSpans = append(immutableSpans, sentences[j].immutableSpans)
			codeSpans = append(codeSpans, sentences[j].codeSpans)
		}
	}
	return targets, texts, immutableSpans, codeSpans
}

// parseSyntax gives every Sentence of the document its fragment flag and T-units,
// in one batch. With no parser, or after a parser error, the walker keeps the
// reason and the syntax metrics are unavailable. Only a done context is an error.
func (w *walker) parseSyntax() error {
	if w.syntax == nil {
		return nil
	}
	targets, texts, immutableSpans, codeSpans := w.syntaxTargets()
	if len(texts) == 0 {
		// An empty document still probes a configured parser so its availability
		// matches documents that contain Sentences.
		targets, texts, immutableSpans, codeSpans = nil, nil, nil, nil
	}
	results, err := w.syntax.ParseWithSpans(w.ctx, texts, immutableSpans, codeSpans)
	if provider, ok := w.syntax.(SyntaxCapabilityProvider); ok {
		w.result.SyntaxCapabilities = provider.SyntaxCapabilities()
	}
	if err == nil && len(results) != len(texts) {
		err = fmt.Errorf("the syntax parser returned %d results for %d sentences", len(results), len(texts))
	}
	if err != nil {
		if ctxErr := w.ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		w.syntaxReason = err.Error()
		return nil
	}
	for _, result := range results {
		if result.GlinerError != "" {
			w.result.SyntaxCapabilities.Gliner.Available = false
			w.result.SyntaxCapabilities.Gliner.Reason = result.GlinerError
			break
		}
	}
	for i, target := range targets {
		target.setSyntax(results[i], texts[i])
	}
	w.syntaxParsed = true
	return nil
}

// syntaxSpansForMasked returns each contiguous run of characters that shares a
// source atom, as used by Code Span and URL placeholders.
func syntaxSpansForMasked(origins []span, textLength int) []SyntaxSpan {
	masked := maskedSyntaxCharacters(origins, textLength)
	var spans []SyntaxSpan
	for start := 0; start < len(masked); {
		if !masked[start] {
			start++
			continue
		}
		end := start + 1
		for end < len(masked) && masked[end] {
			end++
		}
		spans = append(spans, SyntaxSpan{Start: start, End: end})
		start = end
	}
	return spans
}

// setSyntax stores a parse of the Sentence. text is the text the parser read, which
// is the Sentence's syntaxText. A T-unit span outside the text is clipped, so a bad
// parse cannot panic.
func (s *Sentence) setSyntax(r SyntaxResult, text string) {
	s.Fragment = r.Fragment
	s.ActionUnits = r.ActionUnits
	s.InlineEnumerations = append(s.InlineEnumerations[:0], r.InlineEnumerations...)
	s.syntaxEntities = append(s.syntaxEntities[:0], r.Entities...)
	s.Entities = nil
	s.PrimaryEntity = ""
	if r.NsubjSpan == nil {
		s.NsubjSpan = nil
	} else {
		s.NsubjSpan = &SyntaxSpan{Start: r.NsubjSpan.Start, End: r.NsubjSpan.End}
	}
	s.ControlFlow = r.ControlFlow
	s.StateTransitions = StateTransitions{
		FromTo:       append([]StateTransitionFromTo(nil), r.StateTransitions.FromTo...),
		ToState:      append([]StateTransitionTo(nil), r.StateTransitions.ToState...),
		EarsWhile:    append([]StateTransitionState(nil), r.StateTransitions.EarsWhile...),
		LifecycleOps: append([]StateTransitionState(nil), r.StateTransitions.LifecycleOps...),
	}
	if len(r.EntityInteractions) > 0 {
		s.EntityInteractions = make([]EntityInteraction, len(r.EntityInteractions))
		for i, item := range r.EntityInteractions {
			copied := EntityInteraction{
				Predicate:      item.Predicate,
				SubjectPronoun: item.SubjectPronoun,
				ObjectSpans:    append([]SyntaxSpan(nil), item.ObjectSpans...),
				RecipientSpans: append([]SyntaxSpan(nil), item.RecipientSpans...),
				PredicateGroup: item.PredicateGroup,
			}
			if item.SubjectSpan != nil {
				copied.SubjectSpan = &SyntaxSpan{Start: item.SubjectSpan.Start, End: item.SubjectSpan.End}
			}
			s.EntityInteractions[i] = copied
		}
	} else {
		s.EntityInteractions = nil
	}
	runes := []rune(text)
	for _, t := range r.TUnits {
		start, end := clipSpan(t.Start, t.End, len(runes))
		s.TUnits = append(s.TUnits, s.newTUnit(t.Clauses, string(runes[start:end]), start, end))
	}
}

// newTUnit returns a T-unit of the Sentence whose parser text is the characters from
// start to end of its syntaxText. Its opening is the same span of the visible text,
// with Code Spans as written. Its Words are the Sentence's Words that end inside the
// span, so Words are counted by the same rules as everywhere else.
func (s *Sentence) newTUnit(clauses int, parsed string, start, end int) TUnit {
	unit := TUnit{Clauses: clauses, Text: parsed, line: s.Line}
	if start == end {
		return unit
	}
	from, to := trimSpan(s.visible, s.syntaxAt[start].start, s.syntaxAt[end-1].end)
	unit.line = s.lineAt(from)
	var ends []int
	for _, e := range s.wordEnds {
		if e > from && e <= to {
			ends = appendOpeningEnd(ends, e)
		}
	}
	if len(ends) == 0 {
		// openingWords shows nothing for a span with no Words; a T-unit's text is shown anyway.
		unit.opening = collapse(s.visible[from:to])
	} else {
		unit.opening = openingWords(s.visible, from, to, ends, openingWordCount)
	}
	return unit
}

// resolveSyntaxSpan maps a half-open character span in syntaxText rune
// coordinates back to the original visible text. For a masked Code Span
// placeholder ("CODE"), it strips the enclosing backticks and reports
// isCodeSpan == true.
func (s *Sentence) resolveSyntaxSpan(sp SyntaxSpan) (text string, isCodeSpan bool, ok bool) {
	if sp.Start < 0 || sp.End <= sp.Start || sp.End > len(s.syntaxAt) {
		return "", false, false
	}
	visStart := s.syntaxAt[sp.Start].start
	visEnd := s.syntaxAt[sp.End-1].end
	if visStart < 0 || visStart >= visEnd || visEnd > len(s.visible) {
		return "", false, false
	}
	raw := strings.TrimSpace(s.visible[visStart:visEnd])
	if raw == "" {
		return "", false, false
	}
	isMaskedAtom := sp.End-sp.Start > 1 && s.syntaxAt[sp.Start] == s.syntaxAt[sp.End-1]
	if isMaskedAtom {
		for i := sp.Start + 1; i < sp.End-1; i++ {
			if s.syntaxAt[i] != s.syntaxAt[sp.Start] {
				isMaskedAtom = false
				break
			}
		}
	}
	if isMaskedAtom && len(raw) >= 2 && raw[0] == '`' && raw[len(raw)-1] == '`' {
		inner := strings.TrimSpace(raw[1 : len(raw)-1])
		return inner, true, inner != ""
	}
	return raw, false, true
}

// clipSpan limits a character span to a text of n characters.
func clipSpan(start, end, n int) (int, int) {
	start = min(max(start, 0), n)
	end = min(max(end, start), n)
	return start, end
}

// trimSpan moves the span visible[from:to] inward past leading and trailing
// whitespace and the separators ";", "," and ":", so that a T-unit's text starts and
// ends with its own words. A quote, bracket or backtick is kept, as it belongs to
// the words it opens or closes.
func trimSpan(visible string, from, to int) (int, int) {
	for from < to {
		r, size := utf8.DecodeRuneInString(visible[from:to])
		if !isTrimmable(r) {
			break
		}
		from += size
	}
	for to > from {
		r, size := utf8.DecodeLastRuneInString(visible[from:to])
		if !isTrimmable(r) {
			break
		}
		to -= size
	}
	return from, to
}

// isTrimmable reports whether trimSpan drops r from the edge of a T-unit.
func isTrimmable(r rune) bool {
	return unicode.IsSpace(r) || strings.ContainsRune(";,:", r)
}

// releaseSyntaxScratch drops temporary offset maps and raw GLiNER spans once
// Entity mentions and T-units have been measured. The Sentence's Text and metrics remain.
func (w *walker) releaseSyntaxScratch() {
	for i := range w.result.Blocks {
		sentences := w.result.Blocks[i].Sentences
		for j := range sentences {
			sentences[j].visible = ""
			sentences[j].wordEnds = nil
			sentences[j].syntaxAt = nil
			sentences[j].syntaxEntities = nil
			sentences[j].entityMentions = nil
			sentences[j].codeSpans = nil
			sentences[j].tokenLines = nil
		}
	}
}

// syntaxChar is one character the parser reads, with the span of visible text it
// came from. The characters of a placeholder all come from the atom it stands for.
type syntaxChar struct {
	r  rune
	at span
}

// syntaxText returns the text of a Sentence as the parser reads it: the visible
// text from start to end, with each Code Span and URL replaced by the placeholder
// and whitespace collapsed. tokens are the Sentence's tokens. It also returns the
// span of visible text that each character of the result came from, relative to
// start, so a span of the parser's text maps back to the text as written.
func syntaxText(visible string, start, end int, tokens []tokenInfo) (string, []span) {
	var chars []syntaxChar
	pos := start
	for _, info := range tokens {
		for _, atom := range info.atoms {
			chars = appendVisible(chars, visible, pos, atom.start)
			for _, r := range syntaxPlaceholder {
				chars = append(chars, syntaxChar{r: r, at: atom})
			}
			pos = atom.end
		}
	}
	chars = appendVisible(chars, visible, pos, end)
	return collapseChars(chars, start)
}

// appendVisible adds the characters of visible from one offset up to another, each
// with its own span.
func appendVisible(chars []syntaxChar, visible string, from, to int) []syntaxChar {
	for i := from; i < to; {
		r, size := utf8.DecodeRuneInString(visible[i:to])
		chars = append(chars, syntaxChar{r: r, at: span{start: i, end: i + size}})
		i += size
	}
	return chars
}

// collapseChars joins the characters as collapse does: each run of whitespace
// becomes one space, and leading and trailing whitespace is dropped. A space keeps
// the span of the first whitespace character of its run. The spans returned are
// relative to origin.
func collapseChars(chars []syntaxChar, origin int) (string, []span) {
	var b strings.Builder
	var at []span
	pending := false
	var gap span
	for _, c := range chars {
		if unicode.IsSpace(c.r) {
			if !pending {
				pending, gap = true, c.at
			}
			continue
		}
		if pending && b.Len() > 0 {
			b.WriteByte(' ')
			at = append(at, gap)
		}
		pending = false
		b.WriteRune(c.r)
		at = append(at, c.at)
	}
	for i := range at {
		at[i] = span{start: at[i].start - origin, end: at[i].end - origin}
	}
	return b.String(), at
}

// MeanTUnitLength is the Mean T-Unit Length of a Document or Section, with the
// counts it is computed from.
type MeanTUnitLength struct {
	// Available reports whether the Sentences were parsed. When it is false,
	// Reason says why, and the other fields are zero.
	Available bool
	// Reason is why the metric is unavailable.
	Reason string
	// Value is the Words of the non-fragment Sentences divided by TUnits. It is 0
	// when there are no T-units.
	Value float64
	// TUnits is the number of T-units.
	TUnits int
	// Clauses is the number of Clauses in the T-units.
	Clauses int
	// FragmentsExcluded is the number of Sentences left out as fragments.
	FragmentsExcluded int
}

// unavailableTUnits is the Mean T-Unit Length when the Sentences were not parsed.
func unavailableTUnits(reason string) MeanTUnitLength {
	return MeanTUnitLength{Reason: reason}
}

// tunitTally adds up the T-unit counts of some Sentences.
type tunitTally struct {
	words, tunits, clauses, fragments int
}

func (t *tunitTally) add(s Sentence) {
	if s.Fragment {
		t.fragments++
		return
	}
	t.words += len(s.Words)
	t.tunits += len(s.TUnits)
	for _, unit := range s.TUnits {
		t.clauses += unit.Clauses
	}
}

func (t tunitTally) metric() MeanTUnitLength {
	m := MeanTUnitLength{
		Available:         true,
		TUnits:            t.tunits,
		Clauses:           t.clauses,
		FragmentsExcluded: t.fragments,
	}
	if t.tunits > 0 {
		m.Value = float64(t.words) / float64(t.tunits)
	}
	return m
}
