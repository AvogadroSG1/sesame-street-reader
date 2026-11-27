package cogload

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

// loadSet writes one Vocabulary Set and loads it as the only user layer.
func loadSet(t *testing.T, set string) *vocabulary.Vocabulary {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "org.toml"), []byte(set), 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := vocabulary.Load(vocabulary.DirLayer(vocabulary.SourceUser, dir))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	return v
}

// describeWord renders a Word compactly: its text, then "@id", "@code" or
// "@num" for a non-word kind, "~canonical" for a variant and "!" for an
// Immutable Word.
func describeWord(w Word) string {
	s := w.Text
	switch w.Kind {
	case WordKindIdentifier:
		s += "@id"
	case WordKindCode:
		s += "@code"
	case WordKindNumber:
		s += "@num"
	}
	if w.Canonical != "" {
		s += "~" + w.Canonical
	}
	if w.Immutable {
		s += "!"
	}
	return s
}

// describeReport renders every Sentence of every Prose Block, Sentences
// separated by " | " and Words by a space.
func describeReport(r Report) string {
	var sentences []string
	for _, block := range r.Blocks {
		for _, sentence := range block.Sentences {
			var words []string
			for _, w := range sentence.Words {
				words = append(words, describeWord(w))
			}
			sentences = append(sentences, strings.Join(words, " "))
		}
	}
	return strings.Join(sentences, " | ")
}

func analyzeWith(t *testing.T, set, source string) Report {
	t.Helper()
	report, err := New(WithVocabulary(loadSet(t, set))).Analyze(context.Background(), []byte(source))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	return report
}

const failoverSet = `
[canonical]
failover = ["fail over", "fail-over"]
`

func TestVocabularyMatching(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		set    string
		source string
		want   string
	}{
		{
			name:   "multi-token identifier is one Word of kind identifier",
			set:    `identifiers = ["Order Service"]`,
			source: "The Order Service retries.",
			want:   "The Order Service@id retries",
		},
		{
			name:   "identifier trailing punctuation is left out of the Word",
			set:    `identifiers = ["Order Service"]`,
			source: "Call Order Service, then wait.",
			want:   "Call Order Service@id then wait",
		},
		{
			name:   "identifier matches exactly, case included",
			set:    `identifiers = ["Order Service"]`,
			source: "The order service is slow.",
			want:   "The order service is slow",
		},
		{
			name:   "identifier overrides the pattern kind of a single token",
			set:    `identifiers = ["Hub", "prod-west"]`,
			source: "The Hub deploys to prod-west.",
			want:   "The Hub@id deploys to prod-west@id",
		},
		{
			name:   "canonical variants merge across tokens and by hyphen",
			set:    failoverSet,
			source: "We fail over daily. A fail-over is safe. Failover works.",
			want:   "We fail over~failover daily | A fail-over~failover is safe | Failover~failover works",
		},
		{
			name:   "canonical variant plural with s matches ignoring case",
			set:    failoverSet,
			source: "Two Fail Overs and failovers happened.",
			want:   "Two Fail Overs~failover and failovers~failover happened",
		},
		{
			name:   "canonical variant plural with es matches",
			set:    "[canonical]\nmatch = [\"patch\"]\n",
			source: "Two patches landed.",
			want:   "Two patches~match landed",
		},
		{
			name:   "canonical term and its variants are case-insensitive",
			set:    failoverSet,
			source: "FAILOVER and Fail Over.",
			want:   "FAILOVER~failover and Fail Over~failover",
		},
		{
			name:   "longest match wins over a shorter canonical variant",
			set:    "identifiers = [\"fail over now\"]\n" + failoverSet,
			source: "We fail over now.",
			want:   "We fail over now@id",
		},
		{
			name:   "an Identifier wins a tie with a canonical variant",
			set:    "identifiers = [\"Order Service\"]\n[canonical]\nqueue = [\"order service\"]\n",
			source: "Order Service pages.",
			want:   "Order Service@id pages",
		},
		{
			name:   "a match never crosses the end of a Sentence",
			set:    `identifiers = ["Service Now"]`,
			source: "Order Service. Now we wait.",
			want:   "Order Service | Now we wait",
		},
		{
			name:   "a match never crosses the end of a Prose Block",
			set:    `identifiers = ["Order Service"]`,
			source: "Order\n\nService here.",
			want:   "Order | Service here",
		},
		{
			name:   "a match never crosses a token that is not a word",
			set:    failoverSet,
			source: "We fail & over now.",
			want:   "We fail over now",
		},
		{
			name:   "punctuation inside a variant stops the match",
			set:    failoverSet,
			source: "We fail, over time.",
			want:   "We fail over time",
		},
		{
			name:   "a Code Span never takes part in a match",
			set:    "identifiers = [\"Order Service\"]\n" + failoverSet,
			source: "Use `Order Service` and `fail over` now.",
			want:   "Use Order Service@code and fail over@code now",
		},
		{
			name:   "immutable terms keep one Word per token and are marked",
			set:    `immutable = ["idempotency", "net dollar retention"]`,
			source: "Idempotency and net dollar retentions matter.",
			want:   "Idempotency! and net! dollar! retentions! matter",
		},
		{
			name:   "immutable terms are case-insensitive",
			set:    `immutable = ["idempotency"]`,
			source: "IDEMPOTENCY keys.",
			want:   "IDEMPOTENCY! keys",
		},
		{
			name:   "a one-word immutable term matches its plural and keeps its Word",
			set:    `immutable = ["backlog"]`,
			source: "Two backlogs and a backlog.",
			want:   "Two backlogs! and a backlog!",
		},
		{
			name:   "between canonical terms of one length the lower term wins",
			set:    "[canonical]\nbeta = [\"fail overs\"]\nalpha = [\"fail over\"]\n",
			source: "We fail overs now.",
			want:   "We fail overs~alpha now",
		},
		{
			name:   "identifiers with punctuation at their edges match whole",
			set:    `identifiers = ["C++", "C#", ".NET"]`,
			source: "Use C++ and C# and .NET",
			want:   "Use C++@id and C#@id and .NET@id",
		},
		{
			name:   "an identifier ending a Sentence still matches and the Sentence ends",
			set:    `identifiers = ["C++"]`,
			source: "We use C++. Next one.",
			want:   "We use C++@id | Next one",
		},
		{
			name:   "an identifier in brackets keeps its punctuation inside",
			set:    `identifiers = ["C++"]`,
			source: "Use (C++), not C.",
			want:   "Use C++@id not C",
		},
		{
			name:   "an identifier does not take a possessive",
			set:    `identifiers = ["Hub"]`,
			source: "The Hub's queue.",
			want:   "The Hub's queue",
		},
		{
			name:   "a plural s matches an Immutable Term",
			set:    `immutable = ["US"]`,
			source: "Uses and US.",
			want:   "Uses and US!",
		},
		{
			name:   "a plural with es does not match after a short or vowel-ended base",
			set:    "[canonical]\nday = [\"dat\"]\n",
			source: "Dates and dat and dats.",
			want:   "Dates and dat~day and dats~day",
		},
		{
			name:   "a plural with es matches after s, x, z, ch or sh",
			set:    "[canonical]\nmatch = [\"patch\", \"fix\"]\n",
			source: "Two patches and fixes.",
			want:   "Two patches~match and fixes~match",
		},
		{
			name:   "a possessive matches a canonical variant",
			set:    "[canonical]\nbacklog = [\"queue\"]\n",
			source: "The queue's size.",
			want:   "The queue's~backlog size",
		},
		{
			name:   "a typographic possessive matches a canonical variant",
			set:    "[canonical]\nbacklog = [\"queue\"]\n",
			source: "The queue’s size.",
			want:   "The queue’s~backlog size",
		},
		{
			name:   "a possessive matches an Immutable Term",
			set:    `immutable = ["queue"]`,
			source: "The queue's depth.",
			want:   "The queue's! depth",
		},
		{
			name:   "a possessive of a plural does not match its singular",
			set:    `immutable = ["queue"]`,
			source: "Queues's depth.",
			want:   "Queues's depth",
		},
		{
			name:   "a longer immutable term beats a shorter canonical variant",
			set:    "immutable = [\"fail over daily\"]\n" + failoverSet,
			source: "We fail over daily.",
			want:   "We fail! over! daily!",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := describeReport(analyzeWith(t, tt.set, tt.source))
			if got != tt.want {
				t.Fatalf("words = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVocabularyMergedWordText(t *testing.T) {
	t.Parallel()
	report := analyzeWith(t, failoverSet, "We fail over daily.")
	sentence := report.Blocks[0].Sentences[0]
	if sentence.Text != "We fail over daily." {
		t.Errorf("Sentence.Text = %q, want the visible text unchanged", sentence.Text)
	}
	if got := sentence.Words[1]; got.Text != "fail over" || got.Lower != "fail over" || got.Canonical != "failover" {
		t.Errorf("merged Word = %+v, want Text %q, Lower %q and Canonical %q", got, "fail over", "fail over", "failover")
	}
	if report.Words != 3 || report.Sentences != 1 {
		t.Errorf("Words = %d, Sentences = %d, want 3 and 1", report.Words, report.Sentences)
	}
}

func TestWordLowerAndMTLDKeepSharpSDistinctFromSS(t *testing.T) {
	t.Parallel()
	words := proseWords("Straße Strasse")
	if len(words) != 2 {
		t.Fatalf("words = %d, want 2", len(words))
	}
	if words[0].Lower != "straße" || words[1].Lower != "strasse" {
		t.Fatalf("Word.Lower values = %q and %q, want distinct simple lowercase forms", words[0].Lower, words[1].Lower)
	}
	first, firstOK := mtldType(words[0])
	second, secondOK := mtldType(words[1])
	if !firstOK || !secondOK || first != "straße" || second != "strasse" {
		t.Fatalf("mtldType() = %q/%t and %q/%t, want distinct forms", first, firstOK, second, secondOK)
	}
}

func TestImmutableVocabularyKeepsTrailingCombiningMark(t *testing.T) {
	t.Parallel()
	report := analyzeWith(t, `immutable = ["City İ"]`, "City İ. City i\u0307.")
	if got, want := describeReport(report), "City! İ! | City! i\u0307!"; got != want {
		t.Fatalf("words = %q, want %q", got, want)
	}
}

func TestVocabularyInflectionsRequireOriginalSuffix(t *testing.T) {
	t.Parallel()
	immutable := analyzeWith(t, `immutable = ["Gas"]`, "Gaß routes traffic.")
	if got, want := describeReport(immutable), "Gaß routes traffic"; got != want {
		t.Fatalf("immutable words = %q, want %q", got, want)
	}

	canonical := analyzeWith(t, "[canonical]\nfuel = [\"City Gas\"]\n", "City Gaß.")
	if got, want := describeReport(canonical), "City Gaß"; got != want {
		t.Fatalf("canonical words = %q, want %q", got, want)
	}
}

func TestVocabularyCountsFollowFromMatching(t *testing.T) {
	t.Parallel()
	report := analyzeWith(t, `identifiers = ["Order Service"]`, "The Order Service retries. The order service is slow.")
	if report.Words != 8 {
		t.Errorf("Words = %d, want 8", report.Words)
	}
	if got := report.Sections[0].Words; got != 8 {
		t.Errorf("Section Words = %d, want 8", got)
	}
	if got := report.Blocks[0].Words; got != 8 {
		t.Errorf("Block Words = %d, want 8", got)
	}
}

func TestVocabularyAbsentMatchesNothing(t *testing.T) {
	t.Parallel()
	source := []byte("The Order Service fails over.")
	withNil, err := New(WithVocabulary(nil)).Analyze(context.Background(), source)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	plain, err := Analyze(source)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if describeReport(withNil) != describeReport(plain) || describeReport(plain) != "The Order Service fails over" {
		t.Fatalf("nil vocabulary = %q, plain = %q", describeReport(withNil), describeReport(plain))
	}
}

func TestAnalyzeStopsWhenContextIsDone(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New().Analyze(ctx, []byte("Words here.")); err == nil {
		t.Fatal("Analyze() error = nil, want the context error")
	}
}

// TestVocabularyStaysFastWithManySpellings guards against the cost of matching
// growing with the number of spellings. Every spelling starts with "the", the
// most common word, which is the worst case for a first-word index.
func TestVocabularyStaysFastWithManySpellings(t *testing.T) {
	// Every spelling starts with "the", the most common word. The document is the same
	// at both sizes, and only the number of spellings grows, so the time must stay flat.
	const small = 2000
	const large = 4 * small
	analyzers := map[int]*Analyzer{
		small: New(WithVocabulary(manySpellings(t, small))),
		large: New(WithVocabulary(manySpellings(t, large))),
	}
	const sentences = 3000 // ten Words each, plus the term42 Sentences
	doc := manySpellingsDocument(sentences)
	var report Report
	assertGrowthAtMost(t, small, maxFlatGrowth, func(n int) error {
		r, err := analyzers[n].Analyze(context.Background(), doc)
		if n == large {
			report = r
		}
		return err
	})
	if report.Words < 30000 {
		t.Fatalf("Words = %d, want at least 30,000", report.Words)
	}
	immutable := 0
	for _, block := range report.Blocks {
		for _, sentence := range block.Sentences {
			for _, w := range sentence.Words {
				if w.Immutable {
					immutable++
				}
			}
		}
	}
	if immutable == 0 {
		t.Fatal("no Word was marked Immutable, want the term42 spellings to match")
	}
}

// manySpellings returns a Vocabulary of n Immutable Terms, each starting with "the".
func manySpellings(t *testing.T, n int) *vocabulary.Vocabulary {
	t.Helper()
	terms := make([]string, 0, n)
	for i := range n {
		terms = append(terms, fmt.Sprintf("\"the term%d word\"", i))
	}
	return loadSet(t, "immutable = ["+strings.Join(terms, ", ")+"]\n")
}

// manySpellingsDocument returns a Document of n ten-Word Sentences, with the term42
// spellings in every thousandth Sentence.
func manySpellingsDocument(n int) []byte {
	var doc strings.Builder
	for i := range n {
		if i%1000 == 0 {
			doc.WriteString("The term42 word is here. ")
		}
		doc.WriteString("The quick brown fox jumps over the lazy dog today. ")
		if i%10 == 9 {
			doc.WriteString("\n\n")
		}
	}
	return []byte(doc.String())
}
