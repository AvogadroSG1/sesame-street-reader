package cogload

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// WordKind is the kind of a Word. Later pieces read it to decide how a Word
// is measured.
type WordKind string

const (
	// WordKindWord is an ordinary word, including contractions and compounds.
	WordKindWord WordKind = "word"
	// WordKindNumber is a number such as 5, 3.5, 1,000 or 50%.
	WordKindNumber WordKind = "number"
	// WordKindIdentifier is a name found by pattern or by a bare URL, such as
	// us-east-1, config.yaml or https://example.com.
	WordKindIdentifier WordKind = "identifier"
	// WordKindCode is a Code Span.
	WordKindCode WordKind = "code"
)

// token is a run of visible text between whitespace, dashes or an unspaced
// "--". A Code Span or URL is atomic and is a Word of its own: it never splits,
// and a second atomic piece always starts a new token, so `foo`/`bar` is two
// Words. Prose glued to an atomic piece sticks to it, on either side.
type token struct {
	text   string // visible text of the token, without Code Span backticks
	head   string // prose before the atomic piece; "" when the token has none
	tail   string // prose after the atomic piece, or all of text when there is none
	offset int    // source offset where the token starts
	start  int    // byte offset of the token in the block's visible text
	end    int    // byte offset just after the token in the block's visible text
	code   bool   // contains a Code Span
	url    bool   // contains a bare URL
	atoms  []span // visible offsets of each Code Span and URL in the token, in order
}

// span is a half-open range of byte offsets.
type span struct {
	start, end int
}

// tokenInfo is a token with its reading as a Word. A token that is only
// punctuation is not a Word, but it can still end a Sentence.
type tokenInfo struct {
	token
	isWord bool
	kind   WordKind
}

// tokenize splits the segments of one block into tokens. It also returns the
// block's visible text, with Code Spans in backticks and line breaks as spaces.
// Each token records where it sits in that text.
func tokenize(segments []segment) ([]token, string) {
	var z tokenizer
	for _, seg := range segments {
		if seg.kind == segmentProse {
			z.prose(seg)
		} else {
			z.atomic(seg)
		}
	}
	z.finish()
	return z.tokens, z.visible.String()
}

type tokenizer struct {
	tokens  []token
	visible strings.Builder
	cur     tokenBuilder
}

// prose reads ordinary text one character at a time. Whitespace, dashes and an
// unspaced "--" between words end the token.
func (z *tokenizer) prose(seg segment) {
	s := seg.text
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case unicode.IsSpace(r) || isDash(r):
			z.separator(s[i : i+size])
			i += size
		case r == '-' && z.hyphensSeparate(s[i:]):
			n := hyphenRun(s[i:])
			z.separator(s[i : i+n])
			i += n
		default:
			z.word(s[i:i+size], seg.offset+i)
			i += size
		}
	}
}

// hyphensSeparate reports whether the hyphens at the start of rest join two
// words, as in "word--word".
func (z *tokenizer) hyphensSeparate(rest string) bool {
	if !z.cur.active || !isWordRune(z.cur.last) {
		return false
	}
	n := hyphenRun(rest)
	if n < 2 {
		return false
	}
	next, _ := utf8.DecodeRuneInString(rest[n:])
	return isWordRune(next)
}

func hyphenRun(s string) int {
	n := 0
	for n < len(s) && s[n] == '-' {
		n++
	}
	return n
}

// atomic adds a Code Span or URL to the current token. A Code Span is shown
// in backticks in the visible text.
func (z *tokenizer) atomic(seg segment) {
	// A Code Span or URL that follows another atomic piece with no separator
	// between them is a Word of its own, so it starts a new token.
	if z.cur.active && (z.cur.code || z.cur.url) {
		z.finish()
	}
	z.cur.begin(z.visible.Len(), seg.offset)
	at := z.visible.Len()
	z.cur.headAt = z.cur.text.Len()
	if seg.kind == segmentCode {
		z.visible.WriteString("`" + seg.text + "`")
		z.cur.code = true
	} else {
		z.visible.WriteString(seg.text)
		z.cur.url = true
	}
	z.cur.atoms = append(z.cur.atoms, span{start: at, end: z.visible.Len()})
	z.cur.text.WriteString(seg.text)
	z.cur.tailAt = z.cur.text.Len()
	z.cur.last = 0
}

// word adds one character of ordinary text to the current token.
func (z *tokenizer) word(s string, offset int) {
	z.cur.begin(z.visible.Len(), offset)
	z.cur.text.WriteString(s)
	z.visible.WriteString(s)
	z.cur.last, _ = utf8.DecodeRuneInString(s)
}

// separator ends the current token and writes the separator to the visible
// text, after the token, so a token's span excludes it.
func (z *tokenizer) separator(s string) {
	z.finish()
	z.visible.WriteString(s)
}

// finish appends the current token, if any, and starts a new one.
func (z *tokenizer) finish() {
	if !z.cur.active {
		return
	}
	text := z.cur.text.String()
	var head string
	if z.cur.code || z.cur.url {
		head = text[:z.cur.headAt]
	}
	z.tokens = append(z.tokens, token{
		text:   text,
		head:   head,
		tail:   text[z.cur.tailAt:],
		offset: z.cur.offset,
		start:  z.cur.start,
		end:    z.visible.Len(),
		code:   z.cur.code,
		url:    z.cur.url,
		atoms:  z.cur.atoms,
	})
	z.cur = tokenBuilder{}
}

// tokenBuilder accumulates the token being read.
type tokenBuilder struct {
	text   strings.Builder
	headAt int // length of text before the atomic piece
	tailAt int // length of text after the atomic piece
	offset int
	start  int
	last   rune // last rune of ordinary text, or 0 after an atomic piece
	code   bool
	url    bool
	atoms  []span
	active bool
}

// begin starts the token at the given visible and source offsets, unless it is
// already started.
func (b *tokenBuilder) begin(visibleAt, sourceAt int) {
	if !b.active {
		b.active = true
		b.start = visibleAt
		b.offset = sourceAt
	}
}

// classifyTokens reads each token as a Word, or as punctuation when it has no
// letter or digit.
func classifyTokens(tokens []token) []tokenInfo {
	infos := make([]tokenInfo, len(tokens))
	for i, t := range tokens {
		kind, isWord := classify(t)
		infos[i] = tokenInfo{token: t, isWord: isWord, kind: kind}
	}
	return infos
}

// classify applies the Word kind rules in order: Code Span, URL, abbreviation,
// number, Identifier pattern, and otherwise word.
func classify(t token) (WordKind, bool) {
	switch {
	case t.code:
		return WordKindCode, true
	case t.url:
		return WordKindIdentifier, true
	case !strings.ContainsFunc(t.text, isWordRune):
		return "", false
	case isAbbreviation(t.text):
		return WordKindWord, true
	}
	core := strings.TrimFunc(t.text, notWordRune)
	switch {
	case isNumber(core):
		return WordKindNumber, true
	case isIdentifier(core):
		return WordKindIdentifier, true
	}
	return WordKindWord, true
}

// wordText returns the text of a Word. A Code Span and a URL keep their text, and
// lose only the punctuation glued to them. Other Words are the token without its
// edge punctuation, and an abbreviation keeps its final period, as in "U.S." and
// "e.g.".
func wordText(t token) string {
	switch {
	case t.code, t.url:
		// The atomic piece is kept whole, even when it has punctuation in it. Punctuation
		// glued to either side is not part of the Word, so `foo`/`bar` gives "foo".
		body := t.text[len(t.head) : len(t.text)-len(t.tail)]
		return strings.TrimLeftFunc(t.head, notWordRune) + body + strings.TrimRightFunc(t.tail, notWordRune)
	case isAbbreviation(t.text):
		return strings.TrimLeftFunc(strings.TrimRightFunc(t.text, isTrailingNoise), isOpener)
	}
	return trimWordText(t.text)
}

func trimWordText(text string) string {
	candidate := strings.TrimLeftFunc(text, notWordRune)
	candidate = strings.TrimRightFunc(candidate, func(r rune) bool {
		return notWordRune(r) && !unicode.IsMark(r)
	})
	lastWordEnd := -1
	for i, r := range candidate {
		if isWordRune(r) {
			lastWordEnd = i + utf8.RuneLen(r)
		}
	}
	if lastWordEnd < 0 {
		return ""
	}
	end := lastWordEnd
	for end < len(candidate) {
		r, size := utf8.DecodeRuneInString(candidate[end:])
		if !unicode.IsMark(r) {
			break
		}
		end += size
	}
	return candidate[:end]
}

// isNumber reports whether core is made of digits and number punctuation, with
// at least one digit.
func isNumber(core string) bool {
	digit := false
	for _, r := range core {
		switch {
		case unicode.IsDigit(r):
			digit = true
		case strings.ContainsRune(".,+-−%", r):
		default:
			return false
		}
	}
	return digit
}

// isIdentifier reports whether core matches an Identifier pattern: an
// underscore, a slash, an internal dot with letters or digits on both sides,
// letters mixed with digits, or a hyphen with a segment that holds a digit.
func isIdentifier(core string) bool {
	if strings.ContainsAny(core, "_/") {
		return true
	}
	runes := []rune(core)
	letters, digits := false, false
	for i, r := range runes {
		switch {
		case unicode.IsLetter(r):
			letters = true
		case unicode.IsDigit(r):
			digits = true
		case r == '.' && i > 0 && i < len(runes)-1 && isWordRune(runes[i-1]) && isWordRune(runes[i+1]):
			return true
		}
	}
	if letters && digits {
		return true
	}
	if parts := strings.Split(core, "-"); len(parts) > 1 {
		for _, part := range parts {
			if strings.ContainsFunc(part, unicode.IsDigit) {
				return true
			}
		}
	}
	return false
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// notWordRune reports whether r is neither a letter nor a digit.
func notWordRune(r rune) bool {
	return !isWordRune(r)
}

// isDash reports whether r is an en dash or an em dash, which separate Words.
func isDash(r rune) bool {
	return r == '–' || r == '—'
}
