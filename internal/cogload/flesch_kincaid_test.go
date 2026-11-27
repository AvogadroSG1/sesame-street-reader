package cogload

import (
	"math"
	"testing"
)

func TestFleschKincaidGradeOfCounts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		words      int
		sentences  int
		syllables  int
		proseWords int
		want       float64
	}{
		{name: "no sentences", words: 0, sentences: 0, syllables: 0, proseWords: 0, want: 0},
		{name: "no prose words", words: 3, sentences: 1, syllables: 0, proseWords: 0, want: 0},
		{name: "tiny monosyllabic negative", words: 1, sentences: 1, syllables: 1, proseWords: 1, want: -3.4},
		{name: "mixed code and prose", words: 11, sentences: 1, syllables: 12, proseWords: 8, want: 6.4},
		{name: "standard prose", words: 11, sentences: 2, syllables: 23, proseWords: 11, want: 0.39*5.5 + 11.8*(23.0/11.0) - 15.59},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := fleschKincaidGrade(tt.words, tt.sentences, tt.syllables, tt.proseWords)
			if math.IsNaN(got) || math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("fleschKincaidGrade(%d, %d, %d, %d) = %v, want %v",
					tt.words, tt.sentences, tt.syllables, tt.proseWords, got, tt.want)
			}
		})
	}
}

func TestCountWordSyllables(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		word Word
		want int
	}{
		{name: "simple cmudict word", word: Word{Text: "documentation", Lower: "documentation", Kind: WordKindWord}, want: 5},
		{name: "ascii contraction", word: Word{Text: "don't", Lower: "don't", Kind: WordKindWord}, want: 1},
		{name: "curly apostrophe contraction", word: Word{Text: "don’t", Lower: "don’t", Kind: WordKindWord}, want: 1},
		{name: "hyphenated compound", word: Word{Text: "rate-limiting", Lower: "rate-limiting", Kind: WordKindWord}, want: 4},
		{name: "unicode non-breaking hyphen compound", word: Word{Text: "rate\u2011limiting", Lower: "rate\u2011limiting", Kind: WordKindWord}, want: 4},
		{name: "whole-word cmudict takes precedence over part splitting", word: Word{Text: "barbed-wire", Lower: "barbed-wire", Kind: WordKindWord}, want: 2},
		{name: "multi-syllable pyphen fallback on dictionary miss", word: Word{Text: "supercalifragilisticexpialidocious", Lower: "supercalifragilisticexpialidocious", Kind: WordKindWord}, want: 11},
		{name: "multi-word canonical preferred term", word: Word{Text: "fail over", Lower: "fail over", Kind: WordKindWord, Canonical: "failover"}, want: 3},
		{name: "zero-syllable cmudict entry enforced to 1", word: Word{Text: "shh", Lower: "shh", Kind: WordKindWord}, want: 1},
		{name: "compound of zero-syllable cmudict entries enforced to 1", word: Word{Text: "shh-mmmm", Lower: "shh-mmmm", Kind: WordKindWord}, want: 1},
		{name: "fallback empty parts enforced to 1", word: Word{Text: "---", Lower: "---", Kind: WordKindWord}, want: 1},
		{name: "code span returns 0", word: Word{Text: "rate_limit", Lower: "rate_limit", Kind: WordKindCode}, want: 0},
		{name: "identifier returns 0", word: Word{Text: "us-east-1", Lower: "us-east-1", Kind: WordKindIdentifier}, want: 0},
		{name: "number returns 0", word: Word{Text: "100", Lower: "100", Kind: WordKindNumber}, want: 0},
		{name: "initialism API", word: Word{Text: "API", Lower: "api", Kind: WordKindWord}, want: 3},
		{name: "initialism URL", word: Word{Text: "URL", Lower: "url", Kind: WordKindWord}, want: 3},
		{name: "initialism SDK", word: Word{Text: "SDK", Lower: "sdk", Kind: WordKindWord}, want: 3},
		{name: "initialism CLI", word: Word{Text: "CLI", Lower: "cli", Kind: WordKindWord}, want: 3},
		{name: "initialism HTTP", word: Word{Text: "HTTP", Lower: "http", Kind: WordKindWord}, want: 4},
		{name: "initialism WWW counts W as 3", word: Word{Text: "WWW", Lower: "www", Kind: WordKindWord}, want: 9},
		{name: "hyphenated compound with initialism", word: Word{Text: "API-first", Lower: "api-first", Kind: WordKindWord}, want: 4},
		{name: "dotted abbreviation e.g.", word: Word{Text: "e.g.", Lower: "e.g.", Kind: WordKindWord}, want: 2},
		{name: "dotted abbreviation i.e.", word: Word{Text: "i.e.", Lower: "i.e.", Kind: WordKindWord}, want: 2},
		{name: "dotted abbreviation U.S.", word: Word{Text: "U.S.", Lower: "u.s.", Kind: WordKindWord}, want: 2},
		{name: "dotted abbreviation a.m.", word: Word{Text: "a.m.", Lower: "a.m.", Kind: WordKindWord}, want: 2},
		{name: "accented word naïve", word: Word{Text: "naïve", Lower: "naïve", Kind: WordKindWord}, want: 2},
		{name: "accented word café", word: Word{Text: "café", Lower: "café", Kind: WordKindWord}, want: 2},
		{name: "accented homograph résumé (NFC)", word: Word{Text: "résumé", Lower: "résumé", Kind: WordKindWord}, want: 3},
		{name: "accented homograph résumé (NFD)", word: Word{Text: "re\u0301sume\u0301", Lower: "re\u0301sume\u0301", Kind: WordKindWord}, want: 3},
		{name: "accented homograph exposé", word: Word{Text: "exposé", Lower: "exposé", Kind: WordKindWord}, want: 3},
		{name: "accented homograph exposés", word: Word{Text: "exposés", Lower: "exposés", Kind: WordKindWord}, want: 3},
		{name: "all-caps cmudict word RAM", word: Word{Text: "RAM", Lower: "ram", Kind: WordKindWord}, want: 1},
		{name: "all-caps cmudict word OK", word: Word{Text: "OK", Lower: "ok", Kind: WordKindWord}, want: 2},
		{name: "all-caps cmudict word NOT", word: Word{Text: "NOT", Lower: "not", Kind: WordKindWord}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := countWordSyllables(tt.word); got != tt.want {
				t.Errorf("countWordSyllables(%+v) = %d, want %d", tt.word, got, tt.want)
			}
		})
	}
}

func TestFleschKincaidGradeOfDocument(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		source         string
		wantWords      int
		wantSentences  int
		wantProseWords int
		wantSyllables  int
		wantGrade      float64
	}{
		{
			name:           "empty document",
			source:         "",
			wantWords:      0,
			wantSentences:  0,
			wantProseWords: 0,
			wantSyllables:  0,
			wantGrade:      0,
		},
		{
			name:           "code identifiers and numbers only",
			source:         "`foo` 123 us-east-1.\n",
			wantWords:      3,
			wantSentences:  1,
			wantProseWords: 0,
			wantSyllables:  0,
			wantGrade:      0,
		},
		{
			name:           "tiny monosyllabic unclamped negative",
			source:         "Go.\n",
			wantWords:      1,
			wantSentences:  1,
			wantProseWords: 1,
			wantSyllables:  1,
			wantGrade:      -3.4,
		},
		{
			name: "standard prose ignores front matter headings fenced code and tables",
			source: "---\ntitle: Ignored Front Matter\n---\n\n" +
				"# Ignored Heading With Polysyllabic Documentation\n\n" +
				"Complex documentation requires careful organization. The cat sat on a mat.\n\n" +
				"```go\nfunc documentationOrganization() {}\n```\n\n" +
				"| Column | Value |\n| --- | --- |\n| Ignored | Table |\n",
			wantWords:      11,
			wantSentences:  2,
			wantProseWords: 11,
			wantSyllables:  23,
			wantGrade:      0.39*5.5 + 11.8*(23.0/11.0) - 15.59,
		},
		{
			name:           "code spans identifiers and numbers affect ASL only",
			source:         "The system uses `rate_limit` in us-east-1 for 100 requests per second.\n",
			wantWords:      11,
			wantSentences:  1,
			wantProseWords: 8,
			wantSyllables:  12,
			wantGrade:      6.4,
		},
		{
			name:           "zero-syllable cmudict word enforces minimum of 1 syllable",
			source:         "Shh.\n",
			wantWords:      1,
			wantSentences:  1,
			wantProseWords: 1,
			wantSyllables:  1,
			wantGrade:      -3.4,
		},
		{
			name:           "whole-word cmudict precedence over part splitting",
			source:         "Barbed-wire.\n",
			wantWords:      1,
			wantSentences:  1,
			wantProseWords: 1,
			wantSyllables:  2,
			wantGrade:      0.39*1 + 11.8*2 - 15.59,
		},
		{
			name:           "multi-syllable pyphen fallback on dictionary miss",
			source:         "Supercalifragilisticexpialidocious.\n",
			wantWords:      1,
			wantSentences:  1,
			wantProseWords: 1,
			wantSyllables:  11,
			wantGrade:      0.39*1 + 11.8*11 - 15.59,
		},
		{
			name:           "dotted abbreviations as prose words and U.S.A. as identifier",
			source:         "See e.g. i.e. U.S. and U.S.A.\n",
			wantWords:      6,
			wantSentences:  1,
			wantProseWords: 5,
			wantSyllables:  8,
			wantGrade:      0.39*6 + 11.8*(8.0/5.0) - 15.59,
		},
		{
			name:           "accented homograph résumé NFC",
			source:         "Please send your résumé.\n",
			wantWords:      4,
			wantSentences:  1,
			wantProseWords: 4,
			wantSyllables:  6,
			wantGrade:      0.39*4 + 11.8*(6.0/4.0) - 15.59,
		},
		{
			name:           "accented homograph résumé NFD",
			source:         "Please send your re\u0301sume\u0301.\n",
			wantWords:      4,
			wantSentences:  1,
			wantProseWords: 4,
			wantSyllables:  6,
			wantGrade:      0.39*4 + 11.8*(6.0/4.0) - 15.59,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if report.Words != tt.wantWords {
				t.Errorf("Words = %d, want %d", report.Words, tt.wantWords)
			}
			if report.Sentences != tt.wantSentences {
				t.Errorf("Sentences = %d, want %d", report.Sentences, tt.wantSentences)
			}
			if report.ProseWords != tt.wantProseWords {
				t.Errorf("ProseWords = %d, want %d", report.ProseWords, tt.wantProseWords)
			}
			if report.Syllables != tt.wantSyllables {
				t.Errorf("Syllables = %d, want %d", report.Syllables, tt.wantSyllables)
			}
			got := report.FleschKincaidGrade()
			if math.IsNaN(got) || math.Abs(got-tt.wantGrade) > 1e-9 {
				t.Errorf("FleschKincaidGrade() = %v, want %v", got, tt.wantGrade)
			}
			wantHas := tt.wantSentences > 0 && tt.wantProseWords > 0
			if gotHas := report.HasFleschKincaidGrade(); gotHas != wantHas {
				t.Errorf("HasFleschKincaidGrade() = %v, want %v", gotHas, wantHas)
			}
		})
	}
}

func TestFleschKincaidGradeWithCompoundsContractionsAndCanonicalTerms(t *testing.T) {
	t.Parallel()
	vocab := loadSet(t, "[canonical]\nfailover = [\"fail over\"]\n")
	report, err := New(WithVocabulary(vocab)).Analyze(
		t.Context(),
		[]byte("We don’t use rate-limiting during fail over.\n"),
	)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.Words != 6 || report.Sentences != 1 || report.ProseWords != 6 || report.Syllables != 12 {
		t.Fatalf("counts = (words=%d, sentences=%d, proseWords=%d, syllables=%d), want (6, 1, 6, 12)",
			report.Words, report.Sentences, report.ProseWords, report.Syllables)
	}
	want := 10.35
	if got := report.FleschKincaidGrade(); math.Abs(got-want) > 1e-9 {
		t.Errorf("FleschKincaidGrade() = %v, want %v", got, want)
	}
}

func TestFleschKincaidGradeOfSections(t *testing.T) {
	t.Parallel()
	source := "Go.\n\n" +
		"# Complex\n\n" +
		"Complex documentation requires careful organization.\n\n" +
		"# Code Only\n\n" +
		"`foo` 123 us-east-1.\n\n" +
		"# Empty\n"

	report, err := Analyze([]byte(source))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.Words != 9 || report.Sentences != 3 || report.ProseWords != 6 || report.Syllables != 18 {
		t.Fatalf("document counts = (words=%d, sentences=%d, proseWords=%d, syllables=%d), want (9, 3, 6, 18)",
			report.Words, report.Sentences, report.ProseWords, report.Syllables)
	}
	wantDocGrade := 0.39*(9.0/3.0) + 11.8*(18.0/6.0) - 15.59
	if got := report.FleschKincaidGrade(); math.Abs(got-wantDocGrade) > 1e-9 {
		t.Errorf("report.FleschKincaidGrade() = %v, want %v", got, wantDocGrade)
	}

	wantSections := []struct {
		title      string
		words      int
		sentences  int
		proseWords int
		syllables  int
		grade      float64
	}{
		{title: "", words: 1, sentences: 1, proseWords: 1, syllables: 1, grade: -3.4},
		{title: "Complex", words: 5, sentences: 1, proseWords: 5, syllables: 17, grade: 0.39*5 + 11.8*(17.0/5.0) - 15.59},
		{title: "Code Only", words: 3, sentences: 1, proseWords: 0, syllables: 0, grade: 0},
		{title: "Empty", words: 0, sentences: 0, proseWords: 0, syllables: 0, grade: 0},
	}
	if len(report.Sections) != len(wantSections) {
		t.Fatalf("got %d sections, want %d", len(report.Sections), len(wantSections))
	}
	for i, want := range wantSections {
		got := report.Sections[i]
		if got.Title != want.title || got.Words != want.words || got.Sentences != want.sentences ||
			got.ProseWords != want.proseWords || got.Syllables != want.syllables {
			t.Errorf("section[%d] = (title=%q, words=%d, sentences=%d, proseWords=%d, syllables=%d), want (%q, %d, %d, %d, %d)",
				i, got.Title, got.Words, got.Sentences, got.ProseWords, got.Syllables,
				want.title, want.words, want.sentences, want.proseWords, want.syllables)
		}
		grade := got.FleschKincaidGrade()
		if math.IsNaN(grade) || math.Abs(grade-want.grade) > 1e-9 {
			t.Errorf("section[%d] (%q) FleschKincaidGrade() = %v, want %v", i, got.Title, grade, want.grade)
		}
		wantHas := want.sentences > 0 && want.proseWords > 0
		if gotHas := got.HasFleschKincaidGrade(); gotHas != wantHas {
			t.Errorf("section[%d] (%q) HasFleschKincaidGrade() = %v, want %v", i, got.Title, gotHas, wantHas)
		}
	}
}

func TestFleschKincaidGradeAccumulatesAcrossBlocksInSection(t *testing.T) {
	t.Parallel()
	source := "# Mixed Blocks\n\n" +
		"Go.\n\n" +
		"Complex documentation requires careful organization.\n\n" +
		"- Go.\n" +
		"- `make_request` 123 us-east-1.\n"

	report, err := Analyze([]byte(source))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if len(report.Sections) != 1 {
		t.Fatalf("got %d sections, want 1", len(report.Sections))
	}
	if len(report.Blocks) != 4 {
		t.Fatalf("got %d blocks, want 4", len(report.Blocks))
	}
	sec := report.Sections[0]
	if sec.Words != 10 || sec.Sentences != 4 || sec.ProseWords != 7 || sec.Syllables != 19 {
		t.Fatalf("section counts = (words=%d, sentences=%d, proseWords=%d, syllables=%d), want (10, 4, 7, 19)",
			sec.Words, sec.Sentences, sec.ProseWords, sec.Syllables)
	}
	want := 0.39*(10.0/4.0) + 11.8*(19.0/7.0) - 15.59
	if got := sec.FleschKincaidGrade(); math.IsNaN(got) || math.Abs(got-want) > 1e-9 {
		t.Errorf("section.FleschKincaidGrade() = %v, want %v", got, want)
	}
	if report.Words != sec.Words || report.Sentences != sec.Sentences ||
		report.ProseWords != sec.ProseWords || report.Syllables != sec.Syllables {
		t.Errorf("document counts = (%d, %d, %d, %d) != section counts (%d, %d, %d, %d)",
			report.Words, report.Sentences, report.ProseWords, report.Syllables,
			sec.Words, sec.Sentences, sec.ProseWords, sec.Syllables)
	}
}
