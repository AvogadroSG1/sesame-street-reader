package cogload

import (
	"slices"
	"strings"
	"testing"
)

// nounWord is a Word of kind word that is tagged as a noun with the given lemma.
func nounWord(lemma string, immutable bool) Word {
	return Word{Text: lemma, Lower: lemma, Kind: WordKindWord, Lemma: lemma, POS: "NN", Immutable: immutable}
}

// plainWord is a Word that is not a nominalization.
func plainWord() Word {
	return Word{Text: "run", Lower: "run", Kind: WordKindWord, Lemma: "run", POS: "VB"}
}

// blockOf returns a Prose Block at line 1 whose Words are the given Words.
func blockOf(words ...Word) Block {
	return Block{Line: 1, Words: len(words), Sentences: []Sentence{{Line: 1, Words: words}}}
}

// blockWithNominalizations returns a Prose Block of the given number of Words,
// the first nominalizations of which are the given lemmas.
func blockWithNominalizations(line, words int, lemmas ...string) Block {
	var ws []Word
	for _, lemma := range lemmas {
		ws = append(ws, nounWord(lemma, false))
	}
	for len(ws) < words {
		ws = append(ws, plainWord())
	}
	block := blockOf(ws...)
	block.Line = line
	return block
}

func TestNominalCandidateNeedsAWordOfKindWordTaggedAsANoun(t *testing.T) {
	t.Parallel()
	lexicon := defaultBaseLexicon()
	tests := []struct {
		name string
		word Word
		want bool
	}{
		{"noun", Word{Kind: WordKindWord, POS: "NN", Lemma: "decision"}, true},
		{"plural noun", Word{Kind: WordKindWord, POS: "NNS", Lemma: "decision"}, true},
		{"proper noun", Word{Kind: WordKindWord, POS: "NNP", Lemma: "decision"}, true},
		{"plural proper noun", Word{Kind: WordKindWord, POS: "NNPS", Lemma: "decision"}, true},
		{"verb with the same lemma", Word{Kind: WordKindWord, POS: "VB", Lemma: "decision"}, false},
		{"adjective", Word{Kind: WordKindWord, POS: "JJ", Lemma: "decision"}, false},
		{"untagged", Word{Kind: WordKindWord, Lemma: "decision"}, false},
		{"code span", Word{Kind: WordKindCode, POS: "NN", Lemma: "decision"}, false},
		{"identifier", Word{Kind: WordKindIdentifier, POS: "NN", Lemma: "decision"}, false},
		{"number", Word{Kind: WordKindNumber, POS: "NN", Lemma: "decision"}, false},
		{"no lemma", Word{Kind: WordKindWord, POS: "NN"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := isNominalCandidate(tt.word, lexicon); got != tt.want {
				t.Errorf("isNominalCandidate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestImmutableTermIsExemptAndStillAWord(t *testing.T) {
	t.Parallel()
	block := blockOf(nounWord("decision", true), plainWord())
	doc := measureNominalizations([]Block{block}, defaultBaseLexicon())
	if doc.Exempted != 1 || doc.Nominalizations != 0 || doc.Value != 0 {
		t.Errorf("exempted %d, nominalizations %d, value %v; want 1, 0, 0", doc.Exempted, doc.Nominalizations, doc.Value)
	}
	if len(doc.Top) != 0 || doc.DensestBlock != nil {
		t.Errorf("top %v, densest block %v; want none", doc.Top, doc.DensestBlock)
	}

	// The Immutable Word still counts in the total Words: 1 nominalization over 20 Words.
	words := []Word{nounWord("decision", true), nounWord("deployment", false)}
	for len(words) < 20 {
		words = append(words, plainWord())
	}
	doc = measureNominalizations([]Block{blockOf(words...)}, defaultBaseLexicon())
	if doc.Nominalizations != 1 || doc.Exempted != 1 || doc.Value != 5 {
		t.Errorf("nominalizations %d, exempted %d, value %v; want 1, 1, 5", doc.Nominalizations, doc.Exempted, doc.Value)
	}
}

func TestBlockThresholdIsTwentyWords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		words      int
		wantStatus NominalizationStatus
	}{
		{19, NominalizationTooShort},
		{20, NominalizationOK},
	}
	for _, tt := range tests {
		blocks := []Block{blockWithNominalizations(1, tt.words, "decision")}
		measureNominalizations(blocks, defaultBaseLexicon())
		got := blocks[0].Nominalization
		if got.Status != tt.wantStatus {
			t.Errorf("%d Words: status %q, want %q", tt.words, got.Status, tt.wantStatus)
		}
		if tt.wantStatus == NominalizationTooShort && got.Value != 0 {
			t.Errorf("%d Words: value %v for a too short block, want 0", tt.words, got.Value)
		}
		if tt.wantStatus == NominalizationOK {
			if want := 100.0 / float64(tt.words); got.Value != want {
				t.Errorf("%d Words: value %v, want %v", tt.words, got.Value, want)
			}
		}
		if got.Nominalizations != 1 || !slices.Equal(got.Lemmas, []string{"decision"}) {
			t.Errorf("%d Words: nominalizations %d, lemmas %q; want 1, [decision]", tt.words, got.Nominalizations, got.Lemmas)
		}
	}
}

func TestTopLemmasOrdersByCountThenAlphabetically(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		counts map[string]int
		want   []LemmaCount
	}{
		{
			name:   "none",
			counts: map[string]int{},
			want:   []LemmaCount{},
		},
		{
			name: "ties are alphabetical and the list stops at five",
			counts: map[string]int{
				"realism": 1, "audit": 3, "decision": 2, "approval": 2,
				"deployment": 1, "acceptance": 1, "failure": 1,
			},
			want: []LemmaCount{
				{"audit", 3}, {"approval", 2}, {"decision", 2}, {"acceptance", 1}, {"deployment", 1},
			},
		},
		{
			name:   "fewer than five",
			counts: map[string]int{"decision": 2, "failure": 1},
			want:   []LemmaCount{{"decision", 2}, {"failure", 1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := topLemmas(tt.counts)
			if len(got) != len(tt.want) || (len(got) > 0 && !slices.Equal(got, tt.want)) {
				t.Errorf("topLemmas() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDensestBlockSelection(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		blocks []Block
		want   *DensestBlock
	}{
		{
			name: "highest density wins, and a too short block is skipped",
			blocks: []Block{
				blockWithNominalizations(1, 20, "decision"),                              // 5
				blockWithNominalizations(5, 20, "decision", "deployment", "requirement"), // 15
				blockWithNominalizations(9, 4, "decision", "deployment"),                 // too short
			},
			want: &DensestBlock{Line: 5, Value: 15, Lemmas: []string{"decision", "deployment", "requirement"}},
		},
		{
			name: "first block wins a tie",
			blocks: []Block{
				blockWithNominalizations(2, 20, "decision", "failure", "decision"), // 15 over distinct lemmas
				blockWithNominalizations(7, 20, "deployment", "realism", "approval"),
			},
			want: &DensestBlock{Line: 2, Value: 15, Lemmas: []string{"decision", "failure"}},
		},
		{
			name: "a block with no nominalization is not the densest",
			blocks: []Block{
				blockWithNominalizations(3, 20),
			},
			want: nil,
		},
		{
			name: "no block is long enough",
			blocks: []Block{
				blockWithNominalizations(1, 19, "decision"),
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			doc := measureNominalizations(tt.blocks, defaultBaseLexicon())
			got := doc.DensestBlock
			if (got == nil) != (tt.want == nil) {
				t.Fatalf("DensestBlock = %+v, want %+v", got, tt.want)
			}
			if got != nil && (got.Line != tt.want.Line || got.Value != tt.want.Value || !slices.Equal(got.Lemmas, tt.want.Lemmas)) {
				t.Errorf("DensestBlock = %+v, want %+v", *got, *tt.want)
			}
		})
	}
}

func TestEmptyDocumentHasNoNominalizations(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte(""))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	got := report.NominalizationDensity
	if got.Value != 0 || got.Nominalizations != 0 || got.Exempted != 0 || len(got.Top) != 0 || got.DensestBlock != nil {
		t.Errorf("NominalizationDensity = %+v, want zero values", got)
	}
}

// TestNominalizationDensityStaysFast analyses a Document of 100,000 Words.
func TestNominalizationDensityStaysFast(t *testing.T) {
	const sentencesPerLine = 100
	const lines = 100
	var report Report
	assertNoQuadraticGrowth(t, lines/4, func(n int) error {
		r, err := Analyze(nominalizationDocument(n))
		if n == lines {
			report = r
		}
		return err
	})
	if want := 10 * sentencesPerLine * lines; report.Words != want {
		t.Fatalf("Words = %d, want %d", report.Words, want)
	}
	if want := 2 * sentencesPerLine * lines; report.NominalizationDensity.Nominalizations != want {
		t.Errorf("Nominalizations = %d, want %d", report.NominalizationDensity.Nominalizations, want)
	}
}

// nominalizationDocument returns a Document of the given number of lines, each a run
// of 100 Sentences that hold two nominalizations each, with a blank line after it.
func nominalizationDocument(lines int) []byte {
	const sentence = "The team made a decision about the deployment last week. "
	var b strings.Builder
	for range lines {
		b.WriteString(strings.Repeat(sentence, 100))
		b.WriteString("\n\n")
	}
	return []byte(b.String())
}

func TestHyphenatedLemmaIsCheckedAfterItsLastHyphen(t *testing.T) {
	t.Parallel()
	lexicon := defaultBaseLexicon()
	tests := []struct {
		lemma string
		want  bool
	}{
		{"cost-reduction", true},
		{"self-assessment", true},
		{"re-evaluation", true},
		{"well-known", false},    // "known" has no rule
		{"state-station", false}, // "station" is an exception
		{"cost-", false},         // nothing after the hyphen
	}
	for _, tt := range tests {
		t.Run(tt.lemma, func(t *testing.T) {
			t.Parallel()
			word := Word{Text: tt.lemma, Lower: tt.lemma, Kind: WordKindWord, Lemma: tt.lemma, POS: "NN"}
			if got := isNominalCandidate(word, lexicon); got != tt.want {
				t.Errorf("isNominalCandidate(%q) = %v, want %v", tt.lemma, got, tt.want)
			}
		})
	}
}

// TestHyphenatedNominalizationsCountUnderTheirFullLemma checks that a hyphenated
// Word is counted once and listed under its whole lowercase lemma.
func TestHyphenatedNominalizationsCountUnderTheirFullLemma(t *testing.T) {
	t.Parallel()
	report, err := New(WithTagger(tagEverything{tag: "NN"})).Analyze(t.Context(),
		[]byte("The cost-reduction and self-assessment needed re-evaluation.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	density := report.NominalizationDensity
	if density.Nominalizations != 3 {
		t.Fatalf("Nominalizations = %d, want 3", density.Nominalizations)
	}
	want := []LemmaCount{{"cost-reduction", 1}, {"re-evaluation", 1}, {"self-assessment", 1}}
	if !slices.Equal(density.Top, want) {
		t.Errorf("Top = %v, want %v", density.Top, want)
	}
}

// TestEngineeringNounsAreExceptions checks that plain nouns the rules misread
// count as nothing, when the tagger calls them nouns.
func TestEngineeringNounsAreExceptions(t *testing.T) {
	t.Parallel()
	report, err := New(WithTagger(tagEverything{tag: "NN"})).Analyze(t.Context(),
		[]byte("The production outage hit the environment.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if got := report.NominalizationDensity.Nominalizations; got != 0 {
		t.Errorf("Nominalizations = %d, want 0", got)
	}
}

// TestAssumptionAndExplanationCountTwo runs the real English tagger.
func TestAssumptionAndExplanationCountTwo(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte("The assumption needs an explanation.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	density := report.NominalizationDensity
	if density.Nominalizations != 2 {
		t.Fatalf("Nominalizations = %d, want 2", density.Nominalizations)
	}
	var lemmas []string
	for _, lemma := range density.Top {
		lemmas = append(lemmas, lemma.Lemma)
	}
	if want := []string{"assumption", "explanation"}; !slices.Equal(lemmas, want) {
		t.Errorf("Top lemmas = %q, want %q", lemmas, want)
	}
}
