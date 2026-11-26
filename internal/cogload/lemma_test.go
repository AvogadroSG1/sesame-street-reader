package cogload

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

// fakeLemmatizer maps lowercase words to lemmas. A word it does not hold has no
// lemma, so the empty string comes back.
type fakeLemmatizer map[string]string

func (f fakeLemmatizer) Lemma(word string) string {
	return f[word]
}

// wordsOf analyses source and returns its Words in order.
func wordsOf(t *testing.T, a *Analyzer, source string) []Word {
	t.Helper()
	report, err := a.Analyze(t.Context(), []byte(source))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	var words []Word
	for _, block := range report.Blocks {
		for _, sentence := range block.Sentences {
			words = append(words, sentence.Words...)
		}
	}
	return words
}

func TestLemmasAreSetForEveryWordOfKindWord(t *testing.T) {
	t.Parallel()
	a := New(WithLemmatizer(fakeLemmatizer{"dogs": "dog", "chased": "chase", "cats": "cat"}))
	words := wordsOf(t, a, "Dogs chased cats. `retry()` us-east-1 42 bowl.\n")
	want := []struct {
		text, kind, lemma string
	}{
		{"Dogs", "word", "dog"},
		{"chased", "word", "chase"},
		{"cats", "word", "cat"},
		{"retry()", "code", ""},
		{"us-east-1", "identifier", ""},
		{"42", "number", ""},
		{"bowl", "word", "bowl"}, // unknown to the lemmatizer, so it keeps its lowercase text
	}
	if len(words) != len(want) {
		t.Fatalf("got %d Words, want %d: %+v", len(words), len(want), words)
	}
	for i, w := range want {
		got := words[i]
		if string(got.Kind) != w.kind || got.Lemma != w.lemma {
			t.Errorf("Word %q: kind %s, lemma %q; want kind %s, lemma %q", got.Text, got.Kind, got.Lemma, w.kind, w.lemma)
		}
	}
}

func TestPossessiveIsRemovedBeforeLookup(t *testing.T) {
	t.Parallel()
	// The lemmatizer knows "dog" as "hound" and nothing of "dog's", so the lemma
	// of "dog's" is "hound" only when the possessive is removed first.
	a := New(WithLemmatizer(fakeLemmatizer{"dog": "hound"}))
	words := wordsOf(t, a, "The dog's bowl.\n")
	if got := words[1]; got.Text != "dog's" || got.Lemma != "hound" {
		t.Fatalf("Word %+v, want lemma hound", got)
	}
}

func TestNilLemmatizerKeepsLowercaseText(t *testing.T) {
	t.Parallel()
	words := wordsOf(t, New(WithLemmatizer(nil)), "Lakes Farms.\n")
	if words[0].Lemma != "lakes" || words[1].Lemma != "farms" {
		t.Fatalf("lemmas = %q, %q; want lakes, farms", words[0].Lemma, words[1].Lemma)
	}
}

func TestDefaultLemmatizerIsEnglish(t *testing.T) {
	t.Parallel()
	words := wordsOf(t, New(), "Lakes and farms were abducting.\n")
	want := []string{"lake", "and", "farm", "be", "abduct"}
	for i, lemma := range want {
		if words[i].Lemma != lemma {
			t.Errorf("Lemma of %q = %q, want %q", words[i].Text, words[i].Lemma, lemma)
		}
	}
}

func TestCanonicalTermWinsOverTheLemma(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "engineering.toml"), []byte("[canonical]\nfailover = [\"fail over\"]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := vocabulary.Load(vocabulary.DirLayer(vocabulary.SourceUser, dir))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	// The lemmatizer would give "fail over" a lemma of its own, which must not
	// be the type, since the Word stands for the Canonical Preferred Term.
	a := New(WithVocabulary(v), WithLemmatizer(fakeLemmatizer{"fail over": "fail-over-lemma"}))
	words := wordsOf(t, a, "We fail over.\n")
	merged := words[1]
	if merged.Canonical != "failover" || merged.Kind != WordKindWord {
		t.Fatalf("Word %+v, want a variant of failover", merged)
	}
	if got, ok := mtldType(merged); !ok || got != "failover" {
		t.Fatalf("mtldType() = %q, %v; want failover", got, ok)
	}
}

// TestFunctionWordsKeepTheirOwnLemma checks the words that golem would merge with
// another word, and that a word the dictionary merely lists is still lemmatized.
func TestFunctionWordsKeepTheirOwnLemma(t *testing.T) {
	t.Parallel()
	words := wordsOf(t, New(), "as more most less least these those lakes.\n")
	want := []string{"as", "more", "most", "less", "least", "these", "those", "lake"}
	if len(words) != len(want) {
		t.Fatalf("got %d Words, want %d", len(words), len(want))
	}
	for i, lemma := range want {
		if words[i].Lemma != lemma {
			t.Errorf("Lemma of %q = %q, want %q", words[i].Text, words[i].Lemma, lemma)
		}
	}
}
