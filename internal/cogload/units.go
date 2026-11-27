package cogload

import (
	"strings"

	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

// vocabMatcher holds the spellings of one Vocabulary that a run matches against.
// A nil matcher matches nothing.
type vocabMatcher struct {
	identifiers *spellingIndex
	canonicals  *spellingIndex
	immutables  *spellingIndex
}

func newVocabMatcher(v *vocabulary.Vocabulary) *vocabMatcher {
	if v == nil {
		return nil
	}
	return &vocabMatcher{
		identifiers: newSpellingIndex(v.Identifiers(), true),
		canonicals:  newSpellingIndex(v.Canonicals(), false),
		immutables:  newSpellingIndex(v.Immutables(), false),
	}
}

// spellingIndex finds the spellings that start at a token without scanning them
// all. It is a word trie kept in a hash map: each key is the first words of a
// spelling joined by single spaces. A node is a prefix when a longer spelling
// starts with those words, and it holds the spellings that are exactly those
// words. Identifiers are keyed exactly. Other spellings are keyed folded.
type spellingIndex struct {
	exact bool
	nodes map[string]*indexNode
}

type indexNode struct {
	prefix bool
	terms  []vocabulary.Spelling
}

func newSpellingIndex(spellings []vocabulary.Spelling, exact bool) *spellingIndex {
	ix := &spellingIndex{exact: exact, nodes: map[string]*indexNode{}}
	for _, s := range spellings {
		for n := 1; n <= len(s.Words); n++ {
			key := strings.Join(s.Words[:n], " ")
			node := ix.nodes[key]
			if node == nil {
				node = &indexNode{}
				ix.nodes[key] = node
			}
			if n < len(s.Words) {
				node.prefix = true
			} else {
				node.terms = append(node.terms, s)
			}
		}
	}
	return ix
}

// tokenForm is the reading of one word token that matching compares. Each is
// computed once per Prose Block.
type tokenForm struct {
	word   string // wordText, as written
	folded string // word, folded by vocabulary.Fold
	ident  string // identifierForm
}

// raw returns the form that is compared with the token's own text, for the
// exact or the folded comparison.
func (f tokenForm) raw(exact bool) string {
	if exact {
		return f.ident
	}
	return f.word
}

// key returns the form that is compared with a spelling's word.
func (f tokenForm) key(exact bool) string {
	if exact {
		return f.ident
	}
	return f.folded
}

// readForms returns the form of each word token of a block. Other tokens have
// the zero form.
func readForms(infos []tokenInfo) []tokenForm {
	forms := make([]tokenForm, len(infos))
	for i, info := range infos {
		if !info.isWord || info.code || info.url {
			continue
		}
		word := wordText(info.token)
		forms[i] = tokenForm{word: word, folded: vocabulary.Fold(word), ident: identifierForm(info.token)}
	}
	return forms
}

// identifierForm returns a token's text for exact matching: its opening brackets
// and quotes, and its closing punctuation and sentence enders, are removed.
// Other punctuation is kept, so "C++", "C#" and ".NET" are whole Identifiers.
func identifierForm(t token) string {
	if t.code || t.url {
		return t.text
	}
	trimmed := strings.TrimLeftFunc(t.text, isOpener)
	return strings.TrimRightFunc(trimmed, func(r rune) bool {
		return isTrailingNoise(r) || strings.ContainsRune(sentenceEnders, r)
	})
}

// matchKind is the kind of Vocabulary spelling that matched.
type matchKind int

const (
	identifierMatch matchKind = iota + 1
	canonicalMatch
	immutableMatch
)

// vocabHit is the longest Vocabulary match at one token. tokens is 0 when
// nothing matches. immutable reports whether an Immutable Term covers the same
// tokens as the hit.
type vocabHit struct {
	tokens    int
	kind      matchKind
	canonical string
	immutable bool
}

// unit is one Word read from one token, or from a run of tokens that the
// Vocabulary merged into one Word. Sentences are built from units.
type unit struct {
	first                 int // index of the first token of the Word
	end                   int // visible offset just after the Word
	word                  Word
	immutableTermStart    bool
	immutableTermEnd      bool
	immutableTermRange    span
	hasImmutableTermRange bool
}

// buildUnits reads the Words of one Prose Block, scanning its tokens from left
// to right. At each word token the longest Vocabulary match wins. A Canonical
// Preferred Term or Identifier match becomes one Word. An Immutable Term match
// keeps one Word per token and marks each Word Immutable. Other word tokens are
// one Word each. Punctuation and non-word tokens are not units.
func buildUnits(infos []tokenInfo, visible string, m *vocabMatcher) []unit {
	var forms []tokenForm
	if m != nil {
		forms = readForms(infos)
	}
	units := make([]unit, 0, len(infos))
	for p := 0; p < len(infos); {
		if !infos[p].isWord {
			p++
			continue
		}
		var hit vocabHit
		if m != nil {
			hit = m.longest(infos, forms, p)
		}
		switch {
		case hit.tokens == 0:
			units = append(units, singleUnit(infos, p, false))
			p++
		case hit.kind == immutableMatch:
			for q := p; q < p+hit.tokens; q++ {
				word := singleUnit(infos, q, true)
				word.immutableTermStart = q == p
				word.immutableTermEnd = q == p+hit.tokens-1
				units = append(units, word)
			}
			p += hit.tokens
		default:
			word := mergedUnit(infos, forms, visible, p, hit)
			if hit.immutable {
				last := p + hit.tokens - 1
				start, _ := formSpan(infos[p], forms[p].raw(false))
				_, end := formSpan(infos[last], forms[last].raw(false))
				word.immutableTermStart = true
				word.immutableTermEnd = true
				word.immutableTermRange = span{start: start, end: end}
				word.hasImmutableTermRange = true
			}
			units = append(units, word)
			p += hit.tokens
		}
	}
	return units
}

// longest returns the longest match that starts at token p. On a tie of length,
// an Identifier beats a canonical spelling and a canonical spelling beats an
// Immutable Term. Between canonical spellings of one length, the lower canonical
// term wins.
func (m *vocabMatcher) longest(infos []tokenInfo, forms []tokenForm, p int) vocabHit {
	identifiers, _ := m.identifiers.longest(infos, forms, p)
	canonicals, canonical := m.canonicals.longest(infos, forms, p)
	immutables, _ := m.immutables.longest(infos, forms, p)
	switch {
	case identifiers > 0 && identifiers >= canonicals && identifiers >= immutables:
		return vocabHit{tokens: identifiers, kind: identifierMatch, immutable: immutables == identifiers}
	case canonicals > 0 && canonicals >= immutables:
		return vocabHit{tokens: canonicals, kind: canonicalMatch, canonical: canonical, immutable: immutables == canonicals}
	case immutables > 0:
		return vocabHit{tokens: immutables, kind: immutableMatch, immutable: true}
	}
	return vocabHit{}
}

// longest returns the most tokens taken by a spelling in the index that matches
// from token p, and the canonical term of the spelling that takes them. Among
// spellings that take the same number of tokens, the lower canonical term wins.
// The index is walked one token at a time, keeping only the prefixes that some
// spelling starts with, so the cost depends on the words in the text rather than
// on the number of spellings.
func (ix *spellingIndex) longest(infos []tokenInfo, forms []tokenForm, p int) (int, string) {
	best, canonical := 0, ""
	prefixes := []string{""}
	for n := 1; p+n-1 < len(infos); n++ {
		i := p + n - 1
		if !infos[i].isWord || infos[i].code || infos[i].url {
			break
		}
		form := forms[i].key(ix.exact)
		lastForms := candidates(form, ix.exact, true)
		plainForms := candidates(form, ix.exact, false)
		var next []string
		for _, prefix := range prefixes {
			for _, c := range lastForms {
				node := ix.nodes[joinWords(prefix, c)]
				if node == nil {
					continue
				}
				for _, s := range node.terms {
					if spanLength(infos, forms, p, s.Words, ix.exact) != n {
						continue
					}
					if n > best || (n == best && s.Canonical < canonical) {
						best, canonical = n, s.Canonical
					}
				}
			}
			for _, c := range plainForms {
				key := joinWords(prefix, c)
				if node := ix.nodes[key]; node != nil && node.prefix {
					next = append(next, key)
				}
			}
		}
		if len(next) == 0 {
			break
		}
		prefixes = next
	}
	return best, canonical
}

// joinWords joins a prefix of spelling words and the next word.
func joinWords(prefix, word string) string {
	if prefix == "" {
		return word
	}
	return prefix + " " + word
}

// candidates returns the words that a token's form may stand for in a spelling.
// For an exact form it is the form itself. For a folded form it is the form and,
// for a possessive "'s", the word before it. A last word also stands for the
// word before a plural "s" or "es". The index and spanLength check each candidate
// exactly, so this list only needs to hold every word that could match.
func candidates(form string, exact, last bool) []string {
	if exact {
		return []string{form}
	}
	out := []string{form}
	if base, ok := strings.CutSuffix(form, "'s"); ok {
		out = append(out, base)
	}
	if last {
		if base, ok := strings.CutSuffix(form, "s"); ok {
			out = append(out, base)
		}
		if base, ok := strings.CutSuffix(form, "es"); ok {
			out = append(out, base)
		}
	}
	return out
}

// spanLength returns how many tokens from p on read as the words, or 0 when they
// do not. Each token must be a word token that is not a Code Span or URL. The
// tokens must be adjacent. No token but the first may begin with punctuation,
// and no token but the last may end with punctuation or end a Sentence. So a
// match never crosses the end of a Sentence or of a block.
func spanLength(infos []tokenInfo, forms []tokenForm, p int, words []string, exact bool) int {
	if p+len(words) > len(infos) {
		return 0
	}
	for k, want := range words {
		i := p + k
		info := infos[i]
		if !info.isWord || info.code || info.url {
			return 0
		}
		if k > 0 {
			prev := infos[i-1]
			if endsSentence(infos, i-1) || forms[i-1].raw(exact) != prev.text {
				return 0
			}
			if !strings.HasPrefix(info.text, forms[i].raw(exact)) {
				return 0
			}
		}
		if !sameWord(forms[i].raw(exact), forms[i].key(exact), want, exact, k == len(words)-1) {
			return 0
		}
	}
	return len(words)
}

// sameWord compares the original token with a folded vocabulary word. Inflection
// suffixes are removed from the original token before its stem is folded.
func sameWord(raw, folded, want string, exact, last bool) bool {
	if exact {
		return raw == want
	}
	if folded == want {
		return true
	}
	if foldedStemMatchesSuffix(raw, want, "'s") ||
		foldedStemMatchesSuffix(raw, want, "'S") ||
		foldedStemMatchesSuffix(raw, want, "’s") ||
		foldedStemMatchesSuffix(raw, want, "’S") {
		return true
	}
	if !last {
		return false
	}
	if foldedStemMatchesSuffix(raw, want, "s") || foldedStemMatchesSuffix(raw, want, "S") {
		return true
	}
	return len(want) >= 3 && endsInSibilant(want) &&
		(foldedStemMatchesSuffix(raw, want, "es") ||
			foldedStemMatchesSuffix(raw, want, "eS") ||
			foldedStemMatchesSuffix(raw, want, "Es") ||
			foldedStemMatchesSuffix(raw, want, "ES"))
}

func foldedStemMatchesSuffix(word, want, suffix string) bool {
	stem, ok := strings.CutSuffix(word, suffix)
	return ok && vocabulary.Fold(stem) == want
}

// endsInSibilant reports whether a word ends in s, x, z, ch or sh.
func endsInSibilant(word string) bool {
	for _, end := range []string{"s", "x", "z", "ch", "sh"} {
		if strings.HasSuffix(word, end) {
			return true
		}
	}
	return false
}

// singleUnit is the Word of one word token.
func singleUnit(infos []tokenInfo, p int, immutable bool) unit {
	info := infos[p]
	word := newWord(info)
	word.Immutable = immutable
	return unit{first: p, end: wordEnd(info), word: word}
}

// mergedUnit is the one Word of the tokens from p on that a match took. Its Text
// is the source text from the first token's word to the last token's word, and
// an Identifier has kind identifier. Any other match is a word that records its
// canonical term.
func mergedUnit(infos []tokenInfo, forms []tokenForm, visible string, p int, hit vocabHit) unit {
	exact := hit.kind == identifierMatch
	last := p + hit.tokens - 1
	start, _ := formSpan(infos[p], forms[p].raw(exact))
	_, end := formSpan(infos[last], forms[last].raw(exact))
	text := visible[start:end]
	kind := WordKindWord
	if exact {
		kind = WordKindIdentifier
	}
	return unit{
		first: p,
		end:   end,
		word: Word{
			Text:      text,
			Lower:     strings.ToLower(strings.ReplaceAll(text, "’", "'")),
			Kind:      kind,
			Canonical: hit.canonical,
			Immutable: hit.immutable,
		},
	}
}

// formSpan returns the visible offsets of a token's form within the token. The
// form is found after any leading punctuation the token carries.
func formSpan(info tokenInfo, form string) (start, end int) {
	offset := 0
	if i := strings.Index(info.text, form); i > 0 {
		offset = i
	}
	start = info.start + offset
	return start, start + len(form)
}
