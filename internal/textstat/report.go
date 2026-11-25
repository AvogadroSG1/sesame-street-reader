// Package textstat computes English readability metrics that match the Python
// textstat library (v0.7.13, en_US defaults) without running Python.
package textstat

// Report holds every metric for one text. Metric names match textstat's Python
// function names, so golden files and CLI output line up with the reference.
type Report struct {
	FleschReadingEase         float64 `json:"flesch_reading_ease"`
	FleschKincaidGrade        float64 `json:"flesch_kincaid_grade"`
	GunningFog                float64 `json:"gunning_fog"`
	SmogIndex                 float64 `json:"smog_index"`
	ColemanLiauIndex          float64 `json:"coleman_liau_index"`
	AutomatedReadabilityIndex float64 `json:"automated_readability_index"`
	DaleChallReadabilityScore float64 `json:"dale_chall_readability_score"`
	SpacheReadability         float64 `json:"spache_readability"`
	LinsearWriteFormula       float64 `json:"linsear_write_formula"`
	TextStandard              float64 `json:"text_standard"`
	TextStandardLabel         string  `json:"text_standard_label"`
	DifficultWords            int     `json:"difficult_words"`
	ReadingTime               float64 `json:"reading_time"`
	SyllableCount             int     `json:"syllable_count"`
	LexiconCount              int     `json:"lexicon_count"`
	SentenceCount             int     `json:"sentence_count"`
	CharCount                 int     `json:"char_count"`
	LetterCount               int     `json:"letter_count"`
	PolysyllabCount           int     `json:"polysyllabcount"`
	MonosyllabCount           int     `json:"monosyllabcount"`
}

// Analyze computes every metric for text. Counts are derived once and shared.
func Analyze(text string) Report {
	d := newDoc(text)
	grade := textStandardValue(d)
	return Report{
		FleschReadingEase:         fleschReadingEase(d),
		FleschKincaidGrade:        fleschKincaidGrade(d),
		GunningFog:                gunningFog(d),
		SmogIndex:                 smogIndex(d),
		ColemanLiauIndex:          colemanLiauIndex(d),
		AutomatedReadabilityIndex: automatedReadabilityIndex(d),
		DaleChallReadabilityScore: daleChallReadabilityScore(d),
		SpacheReadability:         spacheReadability(d),
		LinsearWriteFormula:       linsearWriteFormula(d),
		TextStandard:              grade,
		TextStandardLabel:         textStandardLabel(d),
		DifficultWords:            d.uniqueDifficultCount(2),
		ReadingTime:               readingTime(d),
		SyllableCount:             d.syllables,
		LexiconCount:              d.wordCount(),
		SentenceCount:             d.sentences,
		CharCount:                 d.chars,
		LetterCount:               d.letters,
		PolysyllabCount:           d.polysyllableCount(),
		MonosyllabCount:           d.monosyllableCount(),
	}
}

// MetricNames lists every metric in report order.
var MetricNames = []string{
	"flesch_reading_ease",
	"flesch_kincaid_grade",
	"gunning_fog",
	"smog_index",
	"coleman_liau_index",
	"automated_readability_index",
	"dale_chall_readability_score",
	"spache_readability",
	"linsear_write_formula",
	"text_standard",
	"text_standard_label",
	"difficult_words",
	"reading_time",
	"syllable_count",
	"lexicon_count",
	"sentence_count",
	"char_count",
	"letter_count",
	"polysyllabcount",
	"monosyllabcount",
}

// Value returns the named metric as float64, int, or string. ok is false for an
// unknown name.
func (r Report) Value(name string) (value any, ok bool) {
	switch name {
	case "flesch_reading_ease":
		return r.FleschReadingEase, true
	case "flesch_kincaid_grade":
		return r.FleschKincaidGrade, true
	case "gunning_fog":
		return r.GunningFog, true
	case "smog_index":
		return r.SmogIndex, true
	case "coleman_liau_index":
		return r.ColemanLiauIndex, true
	case "automated_readability_index":
		return r.AutomatedReadabilityIndex, true
	case "dale_chall_readability_score":
		return r.DaleChallReadabilityScore, true
	case "spache_readability":
		return r.SpacheReadability, true
	case "linsear_write_formula":
		return r.LinsearWriteFormula, true
	case "text_standard":
		return r.TextStandard, true
	case "text_standard_label":
		return r.TextStandardLabel, true
	case "difficult_words":
		return r.DifficultWords, true
	case "reading_time":
		return r.ReadingTime, true
	case "syllable_count":
		return r.SyllableCount, true
	case "lexicon_count":
		return r.LexiconCount, true
	case "sentence_count":
		return r.SentenceCount, true
	case "char_count":
		return r.CharCount, true
	case "letter_count":
		return r.LetterCount, true
	case "polysyllabcount":
		return r.PolysyllabCount, true
	case "monosyllabcount":
		return r.MonosyllabCount, true
	}
	return nil, false
}
