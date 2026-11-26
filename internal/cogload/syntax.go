package cogload

import (
	"context"
	"fmt"
	"strings"
)

// SyntaxParser gives the syntax of Sentences: whether each is a fragment, and its
// T-units. The text of each Sentence has each Code Span and bare URL replaced by
// the placeholder CODE, and keeps all other punctuation. Parse returns one result
// per text, in order.
type SyntaxParser interface {
	Parse(ctx context.Context, sentences []string) ([]SyntaxResult, error)
}

// SyntaxResult is the parse of one Sentence.
type SyntaxResult struct {
	// Fragment reports whether the Sentence has no T-unit.
	Fragment bool
	// TUnits lists the T-units in order. It is empty for a fragment.
	TUnits []SyntaxTUnit
}

// SyntaxTUnit is one T-unit as a parser found it. Start and End are character
// offsets within the Sentence text, End exclusive.
type SyntaxTUnit struct {
	Clauses int
	Start   int
	End     int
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

// syntaxTargets returns the Sentences of the document in order, with the text the
// parser reads for each.
func (w *walker) syntaxTargets() ([]*Sentence, []string) {
	var targets []*Sentence
	var texts []string
	for i := range w.result.Blocks {
		sentences := w.result.Blocks[i].Sentences
		for j := range sentences {
			targets = append(targets, &sentences[j])
			texts = append(texts, sentences[j].syntaxText)
		}
	}
	return targets, texts
}

// parseSyntax gives every Sentence of the document its fragment flag and T-units,
// in one batch. With no parser, or after a parser error, the walker keeps the
// reason and the syntax metrics are unavailable. Only a done context is an error.
func (w *walker) parseSyntax() error {
	if w.syntax == nil {
		return nil
	}
	targets, texts := w.syntaxTargets()
	if len(texts) == 0 {
		w.syntaxParsed = true
		return nil
	}
	results, err := w.syntax.Parse(w.ctx, texts)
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
	for i, target := range targets {
		target.setSyntax(results[i], texts[i])
	}
	w.syntaxParsed = true
	return nil
}

// setSyntax stores a parse of the Sentence. text is the text the parser read. A
// T-unit span outside the text is clipped, so a bad parse cannot panic.
func (s *Sentence) setSyntax(r SyntaxResult, text string) {
	s.Fragment = r.Fragment
	runes := []rune(text)
	for _, t := range r.TUnits {
		start, end := clipSpan(t.Start, t.End, len(runes))
		s.TUnits = append(s.TUnits, TUnit{Clauses: t.Clauses, Text: string(runes[start:end])})
	}
}

// clipSpan limits a character span to a text of n characters.
func clipSpan(start, end, n int) (int, int) {
	start = min(max(start, 0), n)
	end = min(max(end, start), n)
	return start, end
}

// syntaxText returns the text of a Sentence as the parser reads it: the visible
// text from start to end, with each Code Span and URL replaced by the placeholder
// and whitespace collapsed. tokens are the Sentence's tokens.
func syntaxText(visible string, start, end int, tokens []tokenInfo) string {
	var b strings.Builder
	pos := start
	for _, info := range tokens {
		for _, atom := range info.atoms {
			b.WriteString(visible[pos:atom.start])
			b.WriteString(syntaxPlaceholder)
			pos = atom.end
		}
	}
	b.WriteString(visible[pos:end])
	return collapse(b.String())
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
