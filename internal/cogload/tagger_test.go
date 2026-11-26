package cogload

import (
	"slices"
	"strings"
	"testing"
)

// fakeTagger returns the tokens it was built with, whatever the sentence.
type fakeTagger []TaggedToken

func (f fakeTagger) Tag(string) []TaggedToken {
	return f
}

func tok(text, tag string) TaggedToken {
	return TaggedToken{Text: text, Tag: tag}
}

func TestAlignTagsGivesEachPartTheTagOfItsFirstToken(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		parts  []string
		tokens []TaggedToken
		want   []string
	}{
		{
			name:   "contraction splits into two tokens",
			parts:  []string{"Don't", "go"},
			tokens: []TaggedToken{tok("Do", "VBP"), tok("n't", "RB"), tok("go", "VB")},
			want:   []string{"VBP", "VB"},
		},
		{
			name:   "placeholder and hyphenated Word",
			parts:  []string{"X", "well-known", "deployment"},
			tokens: []TaggedToken{tok("X", "NN"), tok("well-known", "JJ"), tok("deployment", "NN")},
			want:   []string{"NN", "JJ", "NN"},
		},
		{
			name:   "Word of several tokens takes its first token's tag",
			parts:  []string{"fail over", "now"},
			tokens: []TaggedToken{tok("fail", "VB"), tok("over", "RP"), tok("now", "RB")},
			want:   []string{"VB", "RB"},
		},
		{
			name:   "no parts",
			parts:  nil,
			tokens: nil,
			want:   []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := alignTags(tt.parts, tt.tokens)
			if !ok {
				t.Fatalf("alignTags() reported a misalignment")
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("alignTags() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAlignTagsRefusesToGuess(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		parts  []string
		tokens []TaggedToken
	}{
		{"token straddles two parts", []string{"ab", "cd"}, []TaggedToken{tok("a", "X"), tok("bc", "X"), tok("d", "X")}},
		{"tokens missing at the end", []string{"ab", "cd"}, []TaggedToken{tok("ab", "NN")}},
		{"extra token after the parts", []string{"ab"}, []TaggedToken{tok("ab", "NN"), tok(".", ".")}},
		{"token text is not in the sentence", []string{"ab"}, []TaggedToken{tok("zz", "NN")}},
		{"empty token text", []string{"ab"}, []TaggedToken{tok("", "NN"), tok("ab", "NN")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got, ok := alignTags(tt.parts, tt.tokens); ok {
				t.Errorf("alignTags() = %q, true; want a misalignment", got)
			}
		})
	}
}

func TestTagSentenceSetsPOSOfWordsOfKindWordOnly(t *testing.T) {
	t.Parallel()
	words := []Word{
		{Text: "Don't", Lower: "don't", Kind: WordKindWord},
		{Text: "retry()", Lower: "retry()", Kind: WordKindCode},
		{Text: "decision", Lower: "decision", Kind: WordKindWord},
	}
	tagger := fakeTagger{tok("Do", "VBP"), tok("n't", "RB"), tok("X", "NN"), tok("decision", "NN")}
	tagSentence(tagger, words)
	want := []string{"VBP", "", "NN"}
	for i, w := range words {
		if w.POS != want[i] {
			t.Errorf("Word %q POS = %q, want %q", w.Text, w.POS, want[i])
		}
	}
}

func TestTagSentenceLeavesWordsUntaggedWhenAlignmentFails(t *testing.T) {
	t.Parallel()
	words := []Word{
		{Text: "decision", Lower: "decision", Kind: WordKindWord},
		{Text: "deployment", Lower: "deployment", Kind: WordKindWord},
	}
	tagSentence(fakeTagger{tok("decision", "NN")}, words)
	for _, w := range words {
		if w.POS != "" {
			t.Errorf("Word %q POS = %q after a misalignment, want empty", w.Text, w.POS)
		}
	}
}

func TestTaggerTextMakesWhitespacePlainAndPlaceholdsNonWords(t *testing.T) {
	t.Parallel()
	if got := taggerText(Word{Text: "fail\nover now", Kind: WordKindWord}); got != "fail over now" {
		t.Errorf("taggerText() = %q, want %q", got, "fail over now")
	}
	for _, kind := range []WordKind{WordKindCode, WordKindIdentifier, WordKindNumber} {
		if got := taggerText(Word{Text: "us-east-1", Kind: kind}); got != placeholderText {
			t.Errorf("taggerText() for kind %s = %q, want %q", kind, got, placeholderText)
		}
	}
}

// TestProseTaggerAlignsContractionsPlaceholdersAndHyphens runs the real English
// tagger over a Sentence with contractions, a code placeholder and hyphenated Words.
func TestProseTaggerAlignsContractionsPlaceholdersAndHyphens(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte("We don't want a well-known deployment, and `retry()` failed in us-east-1.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	want := map[string]string{
		"don't":      "VBP",
		"well-known": "JJ",
		"deployment": "NN",
		"failed":     "VBN",
		"we":         "PRP",
	}
	var sawCode, sawIdentifier bool
	for _, s := range report.Blocks[0].Sentences {
		for _, w := range s.Words {
			switch w.Kind {
			case WordKindCode:
				sawCode = true
				if w.POS != "" {
					t.Errorf("code Word %q has POS %q, want none", w.Text, w.POS)
				}
			case WordKindIdentifier:
				sawIdentifier = true
				if w.POS != "" {
					t.Errorf("identifier Word %q has POS %q, want none", w.Text, w.POS)
				}
			case WordKindWord:
				if tag, ok := want[w.Lower]; ok && w.POS != tag {
					t.Errorf("Word %q POS = %q, want %q", w.Text, w.POS, tag)
				}
				if w.POS == "" {
					t.Errorf("Word %q was not tagged", w.Text)
				}
			}
		}
	}
	if !sawCode || !sawIdentifier {
		t.Fatalf("the Sentence lacks the code or identifier it was meant to hold")
	}
}

func TestWithTaggerNilLeavesWordsUntagged(t *testing.T) {
	t.Parallel()
	report, err := New(WithTagger(nil)).Analyze(t.Context(), []byte("The team made a decision about the deployment.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	for _, s := range report.Blocks[0].Sentences {
		for _, w := range s.Words {
			if w.POS != "" {
				t.Errorf("Word %q POS = %q with no tagger, want empty", w.Text, w.POS)
			}
		}
	}
	if got := report.NominalizationDensity.Nominalizations; got != 0 {
		t.Errorf("Nominalizations = %d with no tagger, want 0", got)
	}
}

// tagEverything gives every token of a sentence the same tag.
type tagEverything struct {
	tag string
}

func (f tagEverything) Tag(sentence string) []TaggedToken {
	var tokens []TaggedToken
	for _, text := range strings.Fields(sentence) {
		tokens = append(tokens, tok(text, f.tag))
	}
	return tokens
}

func TestWithTaggerUsesTheGivenTagger(t *testing.T) {
	t.Parallel()
	report, err := New(WithTagger(tagEverything{tag: "NN"})).Analyze(t.Context(), []byte("The decision met the deployment.\n"))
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
	if want := []string{"decision", "deployment"}; !slices.Equal(lemmas, want) {
		t.Errorf("Top lemmas = %q, want %q", lemmas, want)
	}
}

// TestUntaggedSentencesAreCounted uses a fake tagger that returns the same tokens
// for every Sentence, so the tokens are the wrong number for the Sentences they
// are given to, and no Sentence aligns.
func TestUntaggedSentencesAreCounted(t *testing.T) {
	t.Parallel()
	const text = "The decision was made. The deployment failed.\n"
	tests := []struct {
		name   string
		tagger Tagger
		want   int
	}{
		{"too few tokens", fakeTagger{tok("The", "DT"), tok("decision", "NN")}, 2},
		{"too many tokens", fakeTagger{tok("The", "DT"), tok("decision", "NN"), tok("was", "VBD"), tok("made", "VBN"), tok(".", "."), tok("extra", "NN")}, 2},
		{"tokens for every Word", tagEverything{tag: "NN"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := New(WithTagger(tt.tagger)).Analyze(t.Context(), []byte(text))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if got := report.NominalizationDensity.UntaggedSentences; got != tt.want {
				t.Errorf("UntaggedSentences = %d, want %d", got, tt.want)
			}
		})
	}
}
