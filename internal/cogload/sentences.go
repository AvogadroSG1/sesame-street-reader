package cogload

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Sentence splitting supports only Latin-script terminators: ".", "!", "?" and
// the ellipsis, with the closing quotes and brackets that may follow them. Other
// scripts' full stops and question marks are not recognised.

// neverFinalAbbreviations end with a period that never ends a Sentence. Keys are
// lowercase and include the period.
var neverFinalAbbreviations = keySet(
	"e.g.", "i.e.", "vs.", "cf.", "mr.", "mrs.", "ms.", "dr.", "prof.", "st.",
	"fig.", "eq.", "approx.",
)

// sometimesFinalAbbreviations end a Sentence only when the next Word starts with
// an uppercase letter, or when the Prose Block ends. "No." is here rather than
// with the never-final ones so that "No. It works!" splits, while "No. 5" does
// not.
var sometimesFinalAbbreviations = keySet(
	"etc.", "a.m.", "p.m.", "inc.", "ltd.", "co.", "u.s.", "no.",
)

// sentenceEnders are the characters that can end a Sentence.
const sentenceEnders = ".!?…"

func keySet(keys ...string) map[string]bool {
	set := make(map[string]bool, len(keys))
	for _, key := range keys {
		set[key] = true
	}
	return set
}

// isAbbreviation reports whether a token is a listed abbreviation, such as
// "e.g." or "e.g.,".
func isAbbreviation(text string) bool {
	key := abbreviationKey(text)
	return neverFinalAbbreviations[key] || sometimesFinalAbbreviations[key]
}

// abbreviationKey strips the punctuation around a token and lowercases it, so
// "(E.g.)," becomes "e.g.".
func abbreviationKey(text string) string {
	text = strings.TrimRightFunc(text, isTrailingNoise)
	text = strings.TrimLeftFunc(text, isOpener)
	return strings.ToLower(text)
}

func isOpener(r rune) bool {
	return strings.ContainsRune("([{\"'“‘«", r)
}

// isCloser reports whether r closes a quote or bracket that may follow a
// sentence ender.
func isCloser(r rune) bool {
	return strings.ContainsRune(")]}\"'”’»", r)
}

func isTrailingNoise(r rune) bool {
	return isCloser(r) || strings.ContainsRune(",;:", r)
}

// terminalRun splits the tail of a token into its body and the run of sentence
// enders that follows the body. Closing quotes and brackets after the run are
// dropped, so `"stop."` has the run ".". The run is empty when the token does
// not end in an ender.
func terminalRun(tail string) (body, run string) {
	closed := strings.TrimRightFunc(tail, isCloser)
	body = strings.TrimRight(closed, sentenceEnders)
	return body, closed[len(body):]
}

// endsSentence reports whether the token at index i ends a Sentence. The end of
// a Prose Block is handled by the caller.
func endsSentence(infos []tokenInfo, i int) bool {
	body, run := terminalRun(infos[i].tail)
	if run == "" {
		return false
	}
	if run == "." {
		key := strings.ToLower(strings.TrimLeftFunc(body, isOpener)) + run
		if neverFinalAbbreviations[key] {
			return false
		}
		if sometimesFinalAbbreviations[key] {
			return nextWordStartsUpper(infos, i)
		}
	}
	return true
}

// nextWordStartsUpper reports whether the next Word after index i starts with an
// uppercase letter. When no Word follows, the Prose Block ends, which also ends
// the Sentence.
func nextWordStartsUpper(infos []tokenInfo, i int) bool {
	for j := i + 1; j < len(infos); j++ {
		if infos[j].isWord {
			return unicode.IsUpper(firstLetter(infos[j].text))
		}
	}
	return true
}

// firstLetter returns the first letter of text, or 0 when it has none.
func firstLetter(text string) rune {
	for _, r := range text {
		if unicode.IsLetter(r) {
			return r
		}
	}
	return 0
}

// newWord builds the Word for a token that is a Word.
func newWord(info tokenInfo) Word {
	text := wordText(info.token)
	return Word{Text: text, Lower: strings.ToLower(strings.ReplaceAll(text, "’", "'")), Kind: info.kind}
}

// splitSentences groups the units of one Prose Block into Sentences. A Sentence
// ends at a sentence ender, and the block's end always ends one. A run with no
// Words is not a Sentence and is dropped. A Sentence's Text is the visible text
// from its first token to its last, with whitespace collapsed. A unit that spans
// several tokens has no sentence ender before its last token, so a Sentence
// never ends inside one.
func splitSentences(infos []tokenInfo, units []unit, visible string, lineOf func(int) int) []Sentence {
	var sentences []Sentence
	var words []Word
	// ends holds the visible offset just after the open Sentence's first Words,
	// as far as its opening text needs them.
	var ends []int
	// wordEnds holds the visible offset just after each of the open Sentence's Words.
	var wordEnds []int
	var immutableTerms []span
	immutableTermStart := 0
	first := -1
	next := 0
	for i, info := range infos {
		if first < 0 {
			first = i
		}
		if next < len(units) && units[next].first == i {
			word := units[next]
			words = append(words, word.word)
			ends = appendOpeningEnd(ends, word.end)
			wordEnds = append(wordEnds, word.end)
			if word.immutableTermStart {
				if word.hasImmutableTermRange {
					immutableTermStart = word.immutableTermRange.start
				} else {
					immutableTermStart, _ = formSpan(infos[word.first], word.word.Text)
				}
			}
			if word.immutableTermEnd {
				if word.hasImmutableTermRange {
					immutableTerms = append(immutableTerms, word.immutableTermRange)
				} else {
					_, termEnd := formSpan(infos[word.first], word.word.Text)
					immutableTerms = append(immutableTerms, span{start: immutableTermStart, end: termEnd})
				}
			}
			next++
		}
		if i == len(infos)-1 || endsSentence(infos, i) {
			if len(words) > 0 {
				start := infos[first].start
				for k := range wordEnds {
					wordEnds[k] -= start
				}
				parsed, origins := syntaxText(visible, start, info.end, infos[first:i+1])
				immutableSpans := syntaxSpansForVisible(immutableTerms, origins, start)
				codeSpans := syntaxSpansForMasked(origins, utf8.RuneCountInString(parsed))
				sentences = append(sentences, Sentence{
					Line:           lineOf(infos[first].offset),
					Text:           collapse(visible[start:info.end]),
					Words:          words,
					opening:        openingWords(visible, start, info.end, ends, openingWordCount),
					syntaxText:     parsed,
					visible:        visible[start:info.end],
					wordEnds:       wordEnds,
					syntaxAt:       origins,
					immutableSpans: immutableSpans,
					codeSpans:      codeSpans,
					tokenLines:     tokenLines(infos[first:i+1], start, lineOf),
				})
			}
			words = nil
			ends = nil
			wordEnds = nil
			immutableTerms = nil
			immutableTermStart = 0
			first = -1
		}
	}
	return sentences
}

// tokenLines maps each token of a Sentence to its source line. start is the
// Sentence's visible start, so the ends it gives are relative to the Sentence.
func tokenLines(tokens []tokenInfo, start int, lineOf func(int) int) []tokenLine {
	lines := make([]tokenLine, len(tokens))
	for i, t := range tokens {
		lines[i] = tokenLine{end: t.end - start, line: lineOf(t.offset)}
	}
	return lines
}

// wordEnd returns the visible offset just after the Word that info reads as. Only
// the prose after a Code Span or URL is trimmed, so an atomic piece is never cut.
// For other Words, trailing punctuation is left out, such as the comma in "them,".
// Symbols that are part of a name are kept: "%" and "+" and "#" always, and "/"
// in an Identifier. An abbreviation keeps its period.
func wordEnd(info tokenInfo) int {
	keepPeriod := !info.code && !info.url && isAbbreviation(info.text)
	keepSlash := info.url || info.kind == WordKindIdentifier
	trim := func(r rune) bool {
		switch r {
		case '%', '+', '#':
			return false
		case '.':
			return !keepPeriod && notWordRune(r)
		case '/':
			return !keepSlash
		}
		return notWordRune(r)
	}
	// tail is the prose after the last atomic piece, or the whole token when it
	// has none. Its end is the end of the Word.
	trailing := info.tail
	kept := len(strings.TrimRightFunc(trailing, trim))
	if kept > 0 {
		lastRune, _ := utf8.DecodeLastRuneInString(trailing[:kept])
		if isWordRune(lastRune) {
			for kept < len(trailing) {
				r, size := utf8.DecodeRuneInString(trailing[kept:])
				if !unicode.IsMark(r) {
					break
				}
				kept += size
			}
		}
	}
	return info.end - (len(trailing) - kept)
}

// collapse joins the fields of s with single spaces, as Sentence.Text does.
func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
