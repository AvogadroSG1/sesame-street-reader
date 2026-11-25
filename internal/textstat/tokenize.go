package textstat

import (
	"strings"
	"unicode"
)

// Python's re module and str methods are Unicode-aware: \w, \s, \b, split() and
// lower() all follow Unicode rules. RE2 (Go regexp) differs (ASCII \w and \b),
// and it has no lookahead, so the textstat regexes are ported by hand here.

// tokenOpts mirrors the flags of textstat's list_words.
type tokenOpts struct {
	// punctuation removes punctuation (rm_punctuation). Hyphens are removed too.
	punctuation bool
	// apostrophes also removes apostrophes (rm_apostrophe). Only meaningful
	// when punctuation is set.
	apostrophes bool
	// lowercase lower-cases words after punctuation removal.
	lowercase bool
}

var (
	// defaultTokens is list_words(text): punctuation removed, apostrophes kept
	// when they belong to a contraction, case preserved.
	defaultTokens = tokenOpts{punctuation: true}
	// rawTokens is list_words(text, rm_punctuation=False): whitespace split only.
	rawTokens = tokenOpts{}
	// lowerTokens is list_words(text, lowercase=True).
	lowerTokens = tokenOpts{punctuation: true, lowercase: true}
	// strictTokens is list_words(text, rm_apostrophe=True).
	strictTokens = tokenOpts{punctuation: true, apostrophes: true}
)

// isSpace matches Python's \s and str.split(): Unicode whitespace, including the
// file/group/record/unit separators U+001C-U+001F that Go's unicode.IsSpace omits.
func isSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

// isWordRune matches Python's \w: Unicode letters, numbers, and underscore.
func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}

// removePunctuation ports textstat's remove_punctuation. When rmApostrophe is
// false, apostrophes that begin a common English contraction ending ('t, 's, 'd,
// 've, 'll, 're) are kept. Everything that is neither \w nor \s is removed.
func removePunctuation(text string, rmApostrophe bool) string {
	runes := []rune(text)
	var b strings.Builder
	b.Grow(len(text))
	for i, r := range runes {
		if r == '\'' {
			if rmApostrophe || !isContractionApostrophe(runes[i+1:]) {
				continue
			}
			b.WriteRune(r)
			continue
		}
		if isWordRune(r) || isSpace(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// isContractionApostrophe reports whether the text following an apostrophe starts
// with one of the contraction endings (RE_CONTRACTION_ENDINGS), case-sensitively.
// Such apostrophes are kept when rm_apostrophe is false.
func isContractionApostrophe(after []rune) bool {
	if len(after) == 0 {
		return false
	}
	switch after[0] {
	case 't', 's', 'd':
		return true
	}
	if len(after) < 2 {
		return false
	}
	switch string(after[:2]) {
	case "ve", "ll", "re":
		return true
	}
	return false
}

// listWords ports textstat's list_words. It applies the optional punctuation
// removal, then lower-casing, then splits on Unicode whitespace.
func listWords(text string, opts tokenOpts) []string {
	if opts.punctuation {
		text = removePunctuation(text, opts.apostrophes)
	}
	if opts.lowercase {
		text = pyLower(text)
	}
	return strings.FieldsFunc(text, isSpace)
}

// pyLower matches Python's str.lower() for the cases that matter here. Go's
// strings.ToLower uses simple case mappings only, so the two Unicode special cases
// Python applies are added: U+0130 expands to "i" plus a combining dot, and a
// capital sigma at the end of a word becomes the final form.
func pyLower(s string) string {
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	for i, r := range runes {
		switch r {
		case 'İ':
			b.WriteString("i\u0307")
		case 'Σ':
			if isFinalSigma(runes, i) {
				b.WriteRune('ς')
			} else {
				b.WriteRune('σ')
			}
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// isFinalSigma approximates the Final_Sigma condition: a letter precedes the
// capital sigma and no letter follows it.
func isFinalSigma(runes []rune, i int) bool {
	preceded := i > 0 && unicode.IsLetter(runes[i-1])
	followed := i+1 < len(runes) && unicode.IsLetter(runes[i+1])
	return preceded && !followed
}
