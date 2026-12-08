package textstat

import (
	"fmt"
	"math"
)

// Formulas port textstat/backend/metrics for the en_US configuration. Each
// function mirrors the Python operation order so results agree to float
// precision. A zero denominator returns 0, as textstat's ZeroDivisionError
// handlers do.

// ratio returns num/den, or 0 when den is zero (textstat's ZeroDivisionError path).
func ratio(num, den float64) float64 {
	if den == 0 {
		return 0
	}
	return num / den
}

func (d *doc) wordsPerSentence() float64 {
	return ratio(float64(d.wordCount()), float64(d.sentences))
}

func (d *doc) sentencesPerWord() float64 {
	return ratio(float64(d.sentences), float64(d.wordCount()))
}

func (d *doc) syllablesPerWord() float64 {
	return ratio(float64(d.syllables), float64(d.wordCount()))
}

func (d *doc) lettersPerWord() float64 {
	return ratio(float64(d.letters), float64(d.wordCount()))
}

// charsPerWord divides characters (spaces ignored) by whitespace-split tokens,
// keeping punctuation-only tokens as words.
func (d *doc) charsPerWord() float64 {
	raw := len(listWords(d.text, rawTokens))
	return ratio(float64(d.chars), float64(raw))
}

func fleschReadingEase(d *doc) float64 {
	sentenceLength := d.wordsPerSentence()
	syllables := d.syllablesPerWord()
	if sentenceLength == 0 || syllables == 0 {
		return 0
	}
	return 206.835 - float64(1.015*sentenceLength) - float64(84.6*syllables)
}

func fleschKincaidGrade(d *doc) float64 {
	sentenceLength := d.wordsPerSentence()
	syllables := d.syllablesPerWord()
	if sentenceLength == 0 || syllables == 0 {
		return 0
	}
	return float64(0.39*sentenceLength) + float64(11.8*syllables) - 15.59
}

func gunningFog(d *doc) float64 {
	difficult := d.difficultCount(syllableThreshold)
	perDifficult := ratio(100*float64(difficult), float64(d.wordCount()))
	if d.wordCount() == 0 {
		return 0
	}
	return float64(0.4 * (d.wordsPerSentence() + perDifficult))
}

func smogIndex(d *doc) float64 {
	if d.sentences == 0 {
		return 0
	}
	poly := float64(d.polysyllableCount())
	return float64(1.043*math.Pow(30*(poly/float64(d.sentences)), 0.5)) + 3.1291
}

func colemanLiauIndex(d *doc) float64 {
	letters := d.lettersPerWord() * 100
	sentences := d.sentencesPerWord() * 100
	if letters == 0 || sentences == 0 {
		return 0
	}
	return float64(0.058*letters) - float64(0.296*sentences) - 15.8
}

func automatedReadabilityIndex(d *doc) float64 {
	a := d.charsPerWord()
	b := d.wordsPerSentence()
	if a == 0 || b == 0 {
		return 0
	}
	return float64(4.71*a) + float64(0.5*b) - 21.43
}

func daleChallReadabilityScore(d *doc) float64 {
	words := d.wordCount()
	if words == 0 {
		return 0
	}
	hard := d.difficultCount(0)
	perDifficult := 100 * float64(hard) / float64(words)
	score := float64(0.1579*perDifficult) + float64(0.0496*d.wordsPerSentence())
	if perDifficult > 5 {
		score += 3.6365
	}
	return score
}

func spacheReadability(d *doc) float64 {
	words := d.wordCount()
	asl := d.wordsPerSentence()
	if words == 0 {
		return 0
	}
	perDifficult := 100 * float64(d.difficultCount(2)) / float64(words)
	return float64(0.141*asl) + float64(0.086*perDifficult) + 0.839
}

// linsearWriteFormula ports the strict_lower=False, strict_upper=True call that
// textstat's text_standard and public API use. When the text has more than 100
// raw tokens, only the first 100 non-empty words (after punctuation removal,
// keeping contraction apostrophes) are scored, and sentences are counted on
// the raw tokens consumed.
func linsearWriteFormula(d *doc) float64 {
	raw := listWords(d.text, rawTokens)
	var wordList []string
	consumed := len(raw)
	if len(raw) > 100 {
		consumed = 0
		for consumed < len(raw) && len(wordList) < 100 {
			word := removePunctuation(raw[consumed], false)
			consumed++
			if word != "" {
				wordList = append(wordList, word)
			}
		}
	} else {
		wordList = listWords(d.text, defaultTokens)
	}

	easy, difficult := 0, 0
	for _, word := range wordList {
		n := countSyllables(word)
		switch {
		case n >= 3:
			difficult++
		case n > 0:
			easy++
		}
	}

	sentences := countSentences(joinWords(raw[:consumed]))
	if sentences == 0 {
		return 0
	}
	number := float64(easy*1+difficult*3) / float64(sentences)
	if number <= 20 {
		number -= 2
	}
	return number / 2
}

// textStandardGrade returns the consensus grade level (the mode of 27 grade
// estimates), as textstat's text_standard does. Ties go to the value seen first.
func textStandardGrade(d *doc) int {
	var grades []int
	appendRounded := func(score float64) {
		grades = append(grades,
			int(math.Floor(score)),
			int(math.Ceil(score)),
			int(math.RoundToEven(score)),
		)
	}

	appendRounded(fleschKincaidGrade(d))

	grades = appendReadingEaseGrades(grades, fleschReadingEase(d))

	appendRounded(smogIndex(d))
	appendRounded(colemanLiauIndex(d))
	appendRounded(automatedReadabilityIndex(d))
	appendRounded(daleChallReadabilityScore(d))
	appendRounded(linsearWriteFormula(d))
	appendRounded(gunningFog(d))

	return mode(grades)
}

// appendReadingEaseGrades appends the grades textstat's text_standard adds for a
// Flesch Reading Ease score: one grade per ten-point band from 90 down to 30,
// 8 and 9 for the 60s, and 13 for everything else, including 100 and above.
func appendReadingEaseGrades(grades []int, score float64) []int {
	switch {
	case score < 100 && score >= 90:
		return append(grades, 5)
	case score < 90 && score >= 80:
		return append(grades, 6)
	case score < 80 && score >= 70:
		return append(grades, 7)
	case score < 70 && score >= 60:
		return append(grades, 8, 9)
	case score < 60 && score >= 50:
		return append(grades, 10)
	case score < 50 && score >= 40:
		return append(grades, 11)
	case score < 40 && score >= 30:
		return append(grades, 12)
	default:
		return append(grades, 13)
	}
}

// mode returns the most frequent value. On a tie it returns whichever value
// appeared first, matching Counter.most_common(1).
func mode(values []int) int {
	counts := map[int]int{}
	var order []int
	for _, v := range values {
		if counts[v] == 0 {
			order = append(order, v)
		}
		counts[v]++
	}
	best := order[0]
	for _, v := range order[1:] {
		if counts[v] > counts[best] {
			best = v
		}
	}
	return best
}

// textStandardValue clamps the consensus grade to 1..18, as textstat does for
// its public text_standard output.
func textStandardValue(d *doc) float64 {
	return float64(max(1, min(textStandardGrade(d), 18)))
}

// textStandardLabel renders the "Nth and Mth grade" string from the clamped grade.
func textStandardLabel(d *doc) string {
	lower := int(textStandardValue(d)) - 1
	upper := lower + 1
	return fmt.Sprintf("%d%s and %d%s grade", lower, gradeSuffix(lower), upper, gradeSuffix(upper))
}

// gradeSuffix ports textstat's get_grade_suffix (1st, 2nd, 3rd, 11th-13th, ...).
func gradeSuffix(grade int) string {
	switch {
	case grade%100 >= 11 && grade%100 <= 13:
		return "th"
	case grade%10 == 1:
		return "st"
	case grade%10 == 2:
		return "nd"
	case grade%10 == 3:
		return "rd"
	default:
		return "th"
	}
}

func readingTime(d *doc) float64 {
	const msPerChar = 14.69
	return msPerChar * float64(d.chars) / 1000
}
