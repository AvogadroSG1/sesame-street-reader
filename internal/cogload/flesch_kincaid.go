package cogload

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/AvogadroSG1/sesame-street-reader/internal/textstat/syllable"
)

// Flesch-Kincaid Grade Level formula coefficients.
const (
	fkASLWeight = 0.39
	fkASWWeight = 11.8
	fkOffset    = 15.59
)

// FleschKincaidGrade is the Flesch-Kincaid Grade Level of the Document:
// 0.39 * (Words / Sentences) + 11.8 * (Syllables / ProseWords) - 15.59.
// Average sentence length uses all Words; average syllables per word uses only
// ordinary prose Words (WordKindWord). A Document with no Sentences or no prose
// Words has a grade of 0. The score is unclamped and has no minimum word count.
func (r Report) FleschKincaidGrade() float64 {
	return fleschKincaidGrade(r.Words, r.Sentences, r.Syllables, r.ProseWords)
}

// HasFleschKincaidGrade reports whether the Document has at least one Sentence
// and at least one ordinary prose Word, making its Flesch-Kincaid Grade Level
// measurable.
func (r Report) HasFleschKincaidGrade() bool {
	return r.Sentences > 0 && r.ProseWords > 0
}

// FleschKincaidGrade is the Flesch-Kincaid Grade Level of the Section:
// 0.39 * (Words / Sentences) + 11.8 * (Syllables / ProseWords) - 15.59.
// Average sentence length uses all Words; average syllables per word uses only
// ordinary prose Words (WordKindWord). A Section with no Sentences or no prose
// Words has a grade of 0. The score is unclamped and has no minimum word count.
func (s Section) FleschKincaidGrade() float64 {
	return fleschKincaidGrade(s.Words, s.Sentences, s.Syllables, s.ProseWords)
}

// HasFleschKincaidGrade reports whether the Section has at least one Sentence
// and at least one ordinary prose Word, making its Flesch-Kincaid Grade Level
// measurable.
func (s Section) HasFleschKincaidGrade() bool {
	return s.Sentences > 0 && s.ProseWords > 0
}

// fleschKincaidGrade computes the Flesch-Kincaid Grade Level from raw counts,
// reporting 0 rather than NaN when sentences or proseWords is 0.
func fleschKincaidGrade(words, sentences, syllables, proseWords int) float64 {
	if sentences == 0 || proseWords == 0 {
		return 0
	}
	asl := float64(words) / float64(sentences)
	asw := float64(syllables) / float64(proseWords)
	return float64(fkASLWeight*asl) + float64(fkASWWeight*asw) - fkOffset
}

// countSentenceSyllables returns the total syllables and prose Word count across
// sentences, counting only ordinary prose Words (WordKindWord).
func countSentenceSyllables(sentences []Sentence) (syllables, proseWords int) {
	for _, s := range sentences {
		for _, w := range s.Words {
			if w.Kind != WordKindWord {
				continue
			}
			proseWords++
			syllables += countWordSyllables(w)
		}
	}
	return syllables, proseWords
}

// accentedSyllables overrides English accented homographs whose unaccented
// CMUdict entry has a different syllable count (e.g., "résumé" vs. "resume").
var accentedSyllables = map[string]int{
	"résumé":  3,
	"résumés": 3,
	"exposé":  3,
	"exposés": 3,
}

// countWordSyllables returns the syllable count for one Word. Non-prose Words
// (Code Spans, Identifiers, numbers) return 0. Every ordinary prose Word
// returns at least 1 syllable.
func countWordSyllables(word Word) int {
	if word.Kind != WordKindWord {
		return 0
	}
	raw := word.Text
	if raw == "" {
		raw = word.Lower
	}
	if n, _, ok := lookupDictSyllables(raw); ok {
		return max(1, n)
	}
	if n, ok := spelledSyllables(raw); ok {
		return n
	}
	parts := strings.FieldsFunc(raw, isSyllableSplitRune)
	if len(parts) == 0 {
		return 1
	}
	total := 0
	for _, part := range parts {
		if n, partKey, ok := lookupDictSyllables(part); ok {
			total += n
		} else if n, ok := spelledSyllables(part); ok {
			total += n
		} else {
			total += len(syllable.Positions(partKey)) + 1
		}
	}
	return max(1, total)
}

// lookupDictSyllables lowercases raw, normalizes curly apostrophes to ASCII,
// checks NFC-normalized accented homograph overrides before folding diacritics,
// and looks up the folded key in CMUdict. It also returns the folded key for
// Pyphen fallback on a miss.
func lookupDictSyllables(raw string) (int, string, bool) {
	lower := strings.ToLower(strings.ReplaceAll(raw, "’", "'"))
	if !isASCII(lower) {
		if n, ok := accentedSyllables[norm.NFC.String(lower)]; ok {
			return n, "", true
		}
		lower = stripCombiningMarks(lower)
	}
	n, ok := syllable.CMUDictSyllables(lower)
	return n, lower, ok
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// stripCombiningMarks removes Unicode nonspacing marks (diacritics) via NFD.
func stripCombiningMarks(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range norm.NFD.String(s) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// spelledSyllables returns the letter-by-letter syllable count for a dotted
// abbreviation tokenized as a prose Word (e.g., "e.g.", "i.e.", "U.S.") or an
// all-uppercase ASCII initialism (length >= 2, e.g., "API", "HTTP", "WWW").
func spelledSyllables(s string) (int, bool) {
	if n, ok := dottedAbbreviationSyllables(s); ok {
		return n, true
	}
	return initialismSyllables(s)
}

// dottedAbbreviationSyllables matches 2+ single ASCII letters separated by '.'
// with an optional trailing '.'.
func dottedAbbreviationSyllables(s string) (int, bool) {
	trimmed := strings.TrimSuffix(s, ".")
	if len(trimmed) < 3 || len(trimmed)%2 == 0 {
		return 0, false
	}
	total := 0
	for i := range len(trimmed) {
		if i%2 == 0 {
			if !isASCIIAlpha(trimmed[i]) {
				return 0, false
			}
			total += letterSyllables(trimmed[i])
		} else if trimmed[i] != '.' {
			return 0, false
		}
	}
	return total, true
}

// initialismSyllables matches 2+ all-uppercase ASCII letters ('A'..'Z').
func initialismSyllables(s string) (int, bool) {
	if len(s) < 2 {
		return 0, false
	}
	total := 0
	for i := range len(s) {
		if s[i] < 'A' || s[i] > 'Z' {
			return 0, false
		}
		total += letterSyllables(s[i])
	}
	return total, true
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func letterSyllables(b byte) int {
	if b == 'w' || b == 'W' {
		return 3
	}
	return 1
}

// isSyllableSplitRune reports whether r splits a prose Word into parts for
// fallback syllable counting: whitespace, ASCII hyphens, and Unicode dashes.
func isSyllableSplitRune(r rune) bool {
	return unicode.IsSpace(r) || unicode.Is(unicode.Dash, r)
}
