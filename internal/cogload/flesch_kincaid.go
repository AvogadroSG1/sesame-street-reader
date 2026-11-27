package cogload

import (
	"strings"
	"unicode"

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

// FleschKincaidGrade is the Flesch-Kincaid Grade Level of the Section:
// 0.39 * (Words / Sentences) + 11.8 * (Syllables / ProseWords) - 15.59.
// Average sentence length uses all Words; average syllables per word uses only
// ordinary prose Words (WordKindWord). A Section with no Sentences or no prose
// Words has a grade of 0. The score is unclamped and has no minimum word count.
func (s Section) FleschKincaidGrade() float64 {
	return fleschKincaidGrade(s.Words, s.Sentences, s.Syllables, s.ProseWords)
}

// fleschKincaidGrade computes the Flesch-Kincaid Grade Level from raw counts,
// reporting 0 rather than NaN when sentences or proseWords is 0.
func fleschKincaidGrade(words, sentences, syllables, proseWords int) float64 {
	if sentences == 0 || proseWords == 0 {
		return 0
	}
	asl := float64(words) / float64(sentences)
	asw := float64(syllables) / float64(proseWords)
	return fkASLWeight*asl + fkASWWeight*asw - fkOffset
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

// countWordSyllables returns the syllable count for one Word. Non-prose Words
// (Code Spans, Identifiers, numbers) return 0. Every ordinary prose Word
// returns at least 1 syllable.
func countWordSyllables(word Word) int {
	if word.Kind != WordKindWord {
		return 0
	}
	lower := strings.ReplaceAll(word.Lower, "’", "'")
	if n, ok := syllable.CMUDictSyllables(lower); ok {
		return max(1, n)
	}
	parts := strings.FieldsFunc(lower, isSyllableSplitRune)
	if len(parts) == 0 {
		return 1
	}
	total := 0
	for _, part := range parts {
		if n, ok := syllable.CMUDictSyllables(part); ok {
			total += n
		} else {
			total += len(syllable.Positions(part)) + 1
		}
	}
	return max(1, total)
}

// isSyllableSplitRune reports whether r splits a prose Word into parts for
// fallback syllable counting: whitespace, ASCII hyphens, and Unicode dashes.
func isSyllableSplitRune(r rune) bool {
	return unicode.IsSpace(r) || unicode.Is(unicode.Dash, r)
}
