package cogload_test

import (
	"context"
	"math"
	"testing"
	"testing/fstest"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestProseComparisonMarkersLongestMatchAndExclusions(t *testing.T) {
	t.Parallel()
	src := "Option A uses OAuth, whereas Option B uses mTLS instead of tokens. " +
		"In contrast to legacy proxies, on the other hand, modern gateways use `whereas` and meanwhile stay fast. " +
		"Compare Alpha vs. Beta.\n"
	report, err := cogload.Analyze([]byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// Expected markers:
	// 1. "whereas"
	// 2. "instead of" (longest match, not "instead")
	// 3. "in contrast to" (longest match, not "in contrast")
	// 4. "on the other hand"
	// 5. "vs."
	// Excluded: `whereas` (Code Span), "meanwhile" (not whole-word "while").
	if got := report.ProseComparison.ComparisonMarkers; got != 5 {
		t.Fatalf("ComparisonMarkers = %d, want 5", got)
	}
}

func TestProseComparisonNormalTopicalProseHasZeroRepeatedSlots(t *testing.T) {
	t.Parallel()
	src := "The cache stores responses for five minutes. " +
		"When the cache expires, the worker refreshes it. " +
		"The cache also supports manual invalidation.\n"
	report, err := cogload.Analyze([]byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if got := report.ProseComparison.RepeatedAttributeSlots; got != 0 {
		t.Fatalf("RepeatedAttributeSlots = %d, want 0 for ordinary topical prose", got)
	}
}

func TestProseComparisonRepeatedAttributeSlotsInParagraph(t *testing.T) {
	t.Parallel()
	src := "Auth: OAuth. Latency is 200ms. Auth: mTLS. Latency is 50ms. Auth: JWT.\n"
	report, err := cogload.Analyze([]byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// "auth" appears in 3 sentences -> 2 repeats.
	// "latency" appears in 2 sentences -> 1 repeat.
	// Total repeated attribute slots = 3.
	if got := report.ProseComparison.RepeatedAttributeSlots; got != 3 {
		t.Fatalf("RepeatedAttributeSlots = %d, want 3", got)
	}
}

func TestProseComparisonRepeatedAttributeSlotsAcrossSiblingListItems(t *testing.T) {
	t.Parallel()
	src := "- Option A: auth: OAuth, timeout=5s, SLA: 99.9%\n" +
		"- Option B: auth: mTLS, timeout=30s, SLA: 99.99%\n" +
		"- Option C: auth: JWT, timeout=10s, SLA: 99.95%\n"
	report, err := cogload.Analyze([]byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// Each of "auth", "timeout", "sla" appears across 3 sibling list items -> 2 repeats each = 6.
	// (Note: "option" is not followed by ":" because "A:" has "A" before ":", not "option".)
	if got := report.ProseComparison.RepeatedAttributeSlots; got != 6 {
		t.Fatalf("RepeatedAttributeSlots = %d, want 6", got)
	}
	// Block counts must sum to Section and Document totals.
	sum := 0
	for _, b := range report.Blocks {
		sum += b.ProseComparison.RepeatedAttributeSlots
	}
	if sum != report.ProseComparison.RepeatedAttributeSlots {
		t.Fatalf("sum(block slots) = %d, want %d", sum, report.ProseComparison.RepeatedAttributeSlots)
	}
}

func TestProseComparisonSpecTokensAndVocabularyExclusions(t *testing.T) {
	vocab, err := vocabulary.Load(vocabulary.Layer{
		Source: vocabulary.SourceUser,
		Root:   ".",
		FS: fstest.MapFS{
			"test.toml": &fstest.MapFile{Data: []byte(`
immutable = ["instead of", "latency"]
identifiers = ["us-east-1"]

[entities]
"Slack" = ["slack"]
`)},
		},
	})
	if err != nil {
		t.Fatalf("vocabulary.Load() error = %v", err)
	}

	// Spec tokens present:
	// 1. `401` (Code Span)
	// 2. --timeout (CLI flag)
	// 3. max_retries=3 (key=value)
	// 4. read:org (colon-scoped permission)
	// 5. 99.9% (percentage)
	// 6. <= 50 (comparator + number)
	// 7. 200ms (numeric + unit)
	// Excluded:
	// - "2" (bare prose number)
	// - "HTTP" (bare ALL_CAPS acronym)
	// - "us-east-1" (Vocabulary Identifier)
	// - "instead of" (Immutable Term -> excluded from Comparison Markers)
	// - "Slack" (declared Entity -> excluded from Repeated Attribute Slots)
	// - "latency" (Immutable Term -> excluded from Repeated Attribute Slots)
	src := "Use `401` with --timeout and max_retries=3 for read:org at 99.9% and <= 50 in 200ms across 2 regions over HTTP in us-east-1 instead of polling. " +
		"Slack: fast. Slack: loud. Latency: 10ms. Latency: 20ms.\n"
	// Note: 10ms and 20ms are also numeric+unit Spec Tokens (+2 -> total 9).
	report, err := cogload.New(cogload.WithVocabulary(vocab)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if got := report.ProseComparison.ComparisonMarkers; got != 0 {
		t.Fatalf("ComparisonMarkers = %d, want 0 (immutable 'instead of' excluded)", got)
	}
	if got := report.ProseComparison.RepeatedAttributeSlots; got != 0 {
		t.Fatalf("RepeatedAttributeSlots = %d, want 0 (entity 'Slack' and immutable 'latency' excluded)", got)
	}
	if got := report.ProseComparison.SpecTokens; got != 9 {
		t.Fatalf("SpecTokens = %d, want 9", got)
	}
}

func TestProseComparisonSectionTableAttenuationAndWorstOffenderRanking(t *testing.T) {
	t.Parallel()
	src := "# With Table\n\n" +
		"Option A uses OAuth whereas Option B uses mTLS.\n\n" +
		"| Option | Auth |\n" +
		"| --- | --- |\n" +
		"| A | OAuth |\n" +
		"| B | mTLS |\n\n" +
		"# Without Table Short\n\n" +
		"Alpha whereas Beta.\n\n" +
		"# Without Table Heavy\n\n" +
		"Option A uses OAuth whereas Option B uses mTLS, while Option C uses JWT instead of tokens, and Option D runs unlike Option E.\n"

	report, err := cogload.Analyze([]byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.Tables != 1 {
		t.Fatalf("report.Tables = %d, want 1", report.Tables)
	}
	if len(report.Sections) != 3 {
		t.Fatalf("len(Sections) = %d, want 3", len(report.Sections))
	}

	// Section 0 has 1 table and 1 marker ("whereas") -> RawScore 1.5, Score 0.75.
	s0 := report.Sections[0]
	if s0.Tables != 1 {
		t.Fatalf("s0.Tables = %d, want 1", s0.Tables)
	}
	if !almostEqual(s0.ProseComparison.RawScore, 1.5, 1e-9) || !almostEqual(s0.ProseComparison.Score, 0.75, 1e-9) {
		t.Fatalf("s0 RawScore=%.2f Score=%.2f, want 1.50 / 0.75", s0.ProseComparison.RawScore, s0.ProseComparison.Score)
	}

	// Section 1 has 0 tables, 3 words, 1 marker -> Score 1.5, Density 50.0 (high density, low raw score).
	s1 := report.Sections[1]
	if !almostEqual(s1.ProseComparison.Score, 1.5, 1e-9) || !almostEqual(s1.ProseComparison.Value, 50.0, 1e-9) {
		t.Fatalf("s1 Score=%.2f Value=%.2f, want 1.50 / 50.00", s1.ProseComparison.Score, s1.ProseComparison.Value)
	}

	// Section 2 has 0 tables, 4 markers ("whereas", "while", "instead of", "unlike") -> Score 6.0.
	// Even though Section 1 has higher per-100-word density (50.0 vs ~25.0),
	// Section 2 MUST win DensestSection and DensestBlock because worst-offender ranks by raw Score!
	s2 := report.Sections[2]
	if !almostEqual(s2.ProseComparison.Score, 6.0, 1e-9) {
		t.Fatalf("s2 Score=%.2f, want 6.00", s2.ProseComparison.Score)
	}
	if report.ProseComparison.DensestSection == nil || report.ProseComparison.DensestSection.Title != "Without Table Heavy" {
		t.Fatalf("DensestSection = %+v, want 'Without Table Heavy'", report.ProseComparison.DensestSection)
	}
	if report.ProseComparison.DensestBlock == nil || !almostEqual(report.ProseComparison.DensestBlock.Score, 6.0, 1e-9) {
		t.Fatalf("DensestBlock = %+v, want Score 6.0", report.ProseComparison.DensestBlock)
	}
	if report.ProseComparison.TableFreeSections != 2 {
		t.Fatalf("TableFreeSections = %d, want 2", report.ProseComparison.TableFreeSections)
	}
}

func TestProseComparisonEmptyDocument(t *testing.T) {
	t.Parallel()
	report, err := cogload.Analyze([]byte(""))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	pc := report.ProseComparison
	if pc.Value != 0 || pc.Score != 0 || pc.DensestBlock != nil || pc.DensestSection != nil {
		t.Fatalf("empty document ProseComparison = %+v, want all zeros and nil densest", pc)
	}
}
