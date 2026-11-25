package textstat

import (
	_ "embed"
	"strings"

	"github.com/AvogadroSG1/sesame-street-reader/internal/textstat/syllable"
)

//go:embed data/easy_words.txt
var easyWordsText string

// easyWords is textstat's en easy_words.txt: the Dale-Chall-style list of common
// words that are never counted as difficult. Lines are stripped, as textstat does.
var easyWords = parseEasyWords(easyWordsText)

func parseEasyWords(text string) map[string]bool {
	words := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		words[strings.TrimSpace(line)] = true
	}
	return words
}

// Language thresholds from textstat's LANG_CONFIGS["en"].
const (
	syllableThreshold = 3 // Gunning Fog's difficult-word threshold.
	longWordLetters   = 6 // count_long_words default threshold.
	miniWordMaxSize   = 3 // count_miniwords default max_size.
	polysyllableMin   = 3
)

// doc holds the counts that every metric shares, computed once per text.
type doc struct {
	text string

	// words is list_words(text): punctuation removed, case preserved.
	words []string
	// wordSyllables[i] is count_syllables(words[i]).
	wordSyllables []int
	// difficultSyllables[i] is count_syllables(lower(words[i])), which
	// is_difficult_word uses after lower-casing the word.
	difficultSyllables []int
	// easy[i] reports whether lower(words[i]) is in the easy word list.
	easy []bool

	sentences int
	syllables int
	letters   int
	chars     int
}

// newDoc tokenizes text and computes the shared counts.
func newDoc(text string) *doc {
	d := &doc{text: text}
	d.words = listWords(text, defaultTokens)
	d.wordSyllables = make([]int, len(d.words))
	d.difficultSyllables = make([]int, len(d.words))
	d.easy = make([]bool, len(d.words))
	for i, word := range d.words {
		lowered := pyLower(word)
		d.wordSyllables[i] = countSyllables(word)
		d.difficultSyllables[i] = countSyllables(lowered)
		d.easy[i] = easyWords[lowered]
	}
	d.sentences = countSentences(text)
	d.syllables = countSyllables(text)
	d.letters = countLetters(text)
	d.chars = countChars(text)
	return d
}

// wordCount is textstat's lexicon_count and the denominator of most metrics.
func (d *doc) wordCount() int {
	return len(d.words)
}

// difficultCount counts list_difficult_words: non-easy words with at least
// threshold syllables, duplicates included.
func (d *doc) difficultCount(threshold int) int {
	n := 0
	for i := range d.words {
		if d.isDifficult(i, threshold) {
			n++
		}
	}
	return n
}

// uniqueDifficultCount counts distinct words in set_difficult_words. Words are
// compared with their original case, as textstat does.
func (d *doc) uniqueDifficultCount(threshold int) int {
	seen := map[string]struct{}{}
	for i, word := range d.words {
		if d.isDifficult(i, threshold) {
			seen[word] = struct{}{}
		}
	}
	return len(seen)
}

func (d *doc) isDifficult(i, threshold int) bool {
	if d.easy[i] {
		return false
	}
	return d.difficultSyllables[i] >= threshold
}

// polysyllableCount counts words with at least three syllables.
func (d *doc) polysyllableCount() int {
	return countWhere(d.wordSyllables, func(n int) bool { return n >= polysyllableMin })
}

// monosyllableCount counts words with exactly one syllable.
func (d *doc) monosyllableCount() int {
	return countWhere(d.wordSyllables, func(n int) bool { return n == 1 })
}

func countWhere(values []int, match func(int) bool) int {
	n := 0
	for _, v := range values {
		if match(v) {
			n++
		}
	}
	return n
}

// countSentences ports textstat's count_sentences. Sentences are matches of
// \b[^.!?]+[.!?]*, and fragments of at most two words are ignored. The result is
// at least 1 for any non-empty text.
func countSentences(text string) int {
	if text == "" {
		return 0
	}
	fragments := sentenceFragments(text)
	ignored := 0
	for _, fragment := range fragments {
		if len(listWords(fragment, defaultTokens)) <= 2 {
			ignored++
		}
	}
	return max(1, len(fragments)-ignored)
}

// sentenceFragments finds the matches of \b[^.!?]+[.!?]* scanning left to right.
// A match starts at a word boundary, takes the longest run of characters other
// than . ! ?, then any run of . ! ?. That is deterministic, so no backtracking
// is needed.
func sentenceFragments(text string) []string {
	runes := []rune(text)
	var fragments []string
	for i := 0; i < len(runes); {
		if !atWordBoundary(runes, i) || isSentenceEnd(runes[i]) {
			i++
			continue
		}
		j := i
		for j < len(runes) && !isSentenceEnd(runes[j]) {
			j++
		}
		for j < len(runes) && isSentenceEnd(runes[j]) {
			j++
		}
		fragments = append(fragments, string(runes[i:j]))
		i = j
	}
	return fragments
}

func isSentenceEnd(r rune) bool {
	return r == '.' || r == '!' || r == '?'
}

// atWordBoundary matches Python's \b at position i, where the text before and at
// i differ in \w membership and the string edges count as non-word.
func atWordBoundary(runes []rune, i int) bool {
	before := i > 0 && isWordRune(runes[i-1])
	after := i < len(runes) && isWordRune(runes[i])
	return before != after
}

// countChars ports count_chars(ignore_spaces=True): runes that are not whitespace.
func countChars(text string) int {
	n := 0
	for _, r := range text {
		if !isSpace(r) {
			n++
		}
	}
	return n
}

// countLetters ports count_letters: whitespace removed, then every rune that is
// not \w removed. Digits and underscores are counted, as textstat does.
func countLetters(text string) int {
	n := 0
	for _, r := range text {
		if isWordRune(r) {
			n++
		}
	}
	return n
}

// countSyllables ports textstat's count_syllables for English: each lower-cased
// word counts as its CMUdict syllables, or as Pyphen positions plus one on a miss.
func countSyllables(text string) int {
	if text == "" {
		return 0
	}
	total := 0
	for _, word := range listWords(text, lowerTokens) {
		total += wordSyllables(word)
	}
	return total
}

// wordSyllables counts syllables for one lower-cased word.
func wordSyllables(word string) int {
	if count, ok := syllable.CMUDictSyllables(word); ok {
		return count
	}
	return len(syllable.Positions(word)) + 1
}

// joinWords is strings.Join(words, " "), named after the Python call it mirrors.
func joinWords(words []string) string {
	return strings.Join(words, " ")
}
