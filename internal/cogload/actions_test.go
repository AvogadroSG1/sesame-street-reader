package cogload

import (
	"context"
	"math"
	"testing"
)

func analyzeActions(t *testing.T, source string, counts map[string]int) Report {
	t.Helper()
	parser := parserFunc(func(sentences []string) []SyntaxResult {
		results := make([]SyntaxResult, len(sentences))
		for i, sentence := range sentences {
			results[i] = SyntaxResult{
				ActionUnits: counts[sentence],
				TUnits:      []SyntaxTUnit{{Clauses: 1, Start: 0, End: len([]rune(sentence))}},
			}
		}
		return results
	})
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(source))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	return report
}

func TestRequirementActionDensityAggregatesDocumentSectionsAndBlocks(t *testing.T) {
	t.Parallel()
	first := "Validate the input, persist the event, and emit a metric before acknowledgement."
	second := "Restart the worker and clear the cache."
	third := "Check the queue and drain the buffer."
	report := analyzeActions(
		t,
		"# Alpha\n\n"+first+" "+second+"\n\n# Beta\n\n"+third+"\n",
		map[string]int{first: 3, second: 2, third: 2},
	)

	if got, want := report.RequirementActionDensity.Total, 7; got != want {
		t.Errorf("document total = %d, want %d", got, want)
	}
	if got, want := report.RequirementActionDensity.Value, 7.0/3; math.Abs(got-want) > 1e-12 {
		t.Errorf("document mean = %v, want %v", got, want)
	}
	if d := report.RequirementActionDensity.Densest; d == nil || d.ActionUnits != 3 || d.Line != 3 ||
		d.Text != "Validate the input, persist the event, and emit…" {
		t.Errorf("document densest = %+v, want first 3-action sentence at line 3", d)
	}

	alpha := report.Sections[0].RequirementActionDensity
	if alpha.Total != 5 || alpha.Value != 2.5 || alpha.Densest == nil || alpha.Densest.ActionUnits != 3 {
		t.Errorf("Alpha action density = %+v, want total 5, mean 2.5 and densest 3", alpha)
	}
	beta := report.Sections[1].RequirementActionDensity
	if beta.Total != 2 || beta.Value != 2 || beta.Densest == nil || beta.Densest.Line != 7 {
		t.Errorf("Beta action density = %+v, want total 2, mean 2 and densest line 7", beta)
	}

	if block := report.Blocks[0].ActionDensity; !block.Available || block.Total != 5 || block.Max != 3 || block.Mean != 2.5 {
		t.Errorf("first block action density = %+v, want total 5, max 3, mean 2.5", block)
	}
	if block := report.Blocks[1].ActionDensity; !block.Available || block.Total != 2 || block.Max != 2 || block.Mean != 2 {
		t.Errorf("second block action density = %+v, want total 2, max 2, mean 2", block)
	}
	if got := report.Blocks[0].Sentences[0].ActionUnits; got != 3 {
		t.Errorf("first Sentence ActionUnits = %d, want 3", got)
	}
}

func TestDensestActionSentenceFirstWinsTieAndRequiresPositiveCount(t *testing.T) {
	t.Parallel()
	first := "Validate input, persist event, and emit metric."
	second := "Restart workers, clear caches, and notify the team."
	report := analyzeActions(t, first+"\n\n"+second+"\n", map[string]int{first: 3, second: 3})

	densest := report.RequirementActionDensity.Densest
	if densest == nil || densest.ActionUnits != 3 || densest.Line != 1 || densest.Text != first {
		t.Fatalf("Densest = %+v, want first tied Sentence", densest)
	}

	zero := analyzeActions(t, "Descriptions remain stable.\n", map[string]int{})
	if zero.RequirementActionDensity.Densest != nil {
		t.Errorf("zero-action Densest = %+v, want nil", zero.RequirementActionDensity.Densest)
	}
}

func TestRequirementActionDensityUnavailableWithoutSyntaxParser(t *testing.T) {
	t.Parallel()
	report, err := New().Analyze(context.Background(), []byte("Words remain available.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.RequirementActionDensity.Available || report.RequirementActionDensity.Reason == "" {
		t.Errorf("document action density = %+v, want unavailable with a reason", report.RequirementActionDensity)
	}
	if report.Blocks[0].ActionDensity.Available || report.Blocks[0].ActionDensity.Reason == "" {
		t.Errorf("block action density = %+v, want unavailable with a reason", report.Blocks[0].ActionDensity)
	}
	if report.Words != 3 {
		t.Errorf("pure-Go Words = %d, want 3", report.Words)
	}
}

func TestRequirementActionDensityAvailableForEmptyDocument(t *testing.T) {
	t.Parallel()
	report := analyzeActions(t, "# Empty\n", map[string]int{})
	metric := report.RequirementActionDensity
	if !metric.Available || metric.Value != 0 || metric.Total != 0 || metric.Densest != nil {
		t.Errorf("empty document action density = %+v, want available zero and no densest", metric)
	}
}
