package cogload

import (
	"context"
	"testing"
)

func TestListAsProseAggregatesParagraphsAndListItems(t *testing.T) {
	first := "List A, B, and C."
	second := "List A, B, C, and D."
	third := "List W, X, Y, and Z."
	fourth := "Lists: X, Y, and Z."
	plain := "This sentence contains no list."
	counts := map[string][]InlineEnumeration{
		first:  {{Items: 3}},
		second: {{Items: 4}},
		third:  {{Items: 4}},
		fourth: {{Items: 3}, {Items: 3}},
	}
	parser := parserFunc(func(sentences []string) []SyntaxResult {
		results := make([]SyntaxResult, len(sentences))
		for i, sentence := range sentences {
			results[i].InlineEnumerations = counts[sentence]
		}
		return results
	})
	source := "# Alpha\n\n" + first + " " + second + " " + third + "\n\n- " + fourth + "\n\n# Beta\n\n" + plain + "\n"
	report := analyzeWithParser(t, parser, source)

	if got := report.ListAsProse; !got.Available || got.Value != 80 ||
		got.EnumeratedSentences != 4 || got.InlineEnumerations != 5 {
		t.Errorf("document ListAsProse = %+v, want 80%%, 4 sentences and 5 enumerations", got)
	}
	if got := report.ListAsProse.Densest; got == nil || got.InlineEnumerations != 2 ||
		got.MaxItems != 3 || got.Line != 5 || got.Text != fourth {
		t.Errorf("densest Sentence = %+v, want the two-enumeration list item on line 5", got)
	}
	alpha := report.Sections[0].ListAsProse
	if !alpha.Available || alpha.Value != 100 || alpha.EnumeratedSentences != 4 || alpha.InlineEnumerations != 5 {
		t.Errorf("Alpha ListAsProse = %+v, want 100%%, 4 sentences and 5 enumerations", alpha)
	}
	beta := report.Sections[1].ListAsProse
	if !beta.Available || beta.Value != 0 || beta.EnumeratedSentences != 0 || beta.InlineEnumerations != 0 || beta.Densest != nil {
		t.Errorf("Beta ListAsProse = %+v, want available zero counts and no densest Sentence", beta)
	}
	if got := report.Blocks[0].ListAsProse; !got.Available || got.EnumeratedSentences != 3 || got.InlineEnumerations != 3 {
		t.Errorf("paragraph ListAsProse = %+v, want 3 sentences and 3 enumerations", got)
	}
	if got := report.Blocks[1].ListAsProse; !got.Available || got.EnumeratedSentences != 1 || got.InlineEnumerations != 2 {
		t.Errorf("list-item ListAsProse = %+v, want 1 sentence and 2 enumerations", got)
	}
	if got := len(report.Blocks[1].Sentences[0].InlineEnumerations); got != 2 {
		t.Errorf("list-item Sentence has %d inline enumerations, want 2", got)
	}
}

func TestListAsProseDensestUsesMaximumItemCountAndKeepsFirstTie(t *testing.T) {
	first := "Track A, B, and C."
	second := "Track W, X, Y, and Z."
	third := "Track R, S, T, and U."
	counts := map[string]int{first: 3, second: 4, third: 4}
	parser := parserFunc(func(sentences []string) []SyntaxResult {
		results := make([]SyntaxResult, len(sentences))
		for i, sentence := range sentences {
			if items := counts[sentence]; items > 0 {
				results[i].InlineEnumerations = []InlineEnumeration{{Items: items}}
			}
		}
		return results
	})
	report := analyzeWithParser(t, parser, first+" "+second+" "+third)

	if got := report.ListAsProse.Densest; got == nil || got.InlineEnumerations != 1 ||
		got.MaxItems != 4 || got.Line != 1 || got.Text != second {
		t.Errorf("densest Sentence = %+v, want first 4-item enumeration", got)
	}
}

func TestListAsProseUnavailableWithoutSyntaxAndDoesNotChangePureGoMetrics(t *testing.T) {
	report, err := New(WithSyntaxUnavailable("spaCy is unavailable")).Analyze(
		context.Background(), []byte("The service stores logs, metrics, and traces.\n"),
	)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.ListAsProse.Available || report.ListAsProse.Reason != "spaCy is unavailable" {
		t.Errorf("ListAsProse = %+v, want unavailable with the Sidecar reason", report.ListAsProse)
	}
	if len(report.Blocks) != 1 || report.Blocks[0].ListAsProse.Available ||
		report.Blocks[0].ListAsProse.Reason != "spaCy is unavailable" {
		t.Errorf("block ListAsProse = %+v, want unavailable with the Sidecar reason", report.Blocks)
	}
	if report.MeanSentenceLength() == 0 || report.ParagraphLength().Blocks != 1 || report.Words == 0 {
		t.Errorf("pure-Go metrics changed when syntax was unavailable: %+v", report)
	}
}

func TestListAsProseIsAvailableWithZeroSentences(t *testing.T) {
	report := analyzeWithParser(t, parserFunc(func([]string) []SyntaxResult { return nil }), "# Empty\n")

	if !report.ListAsProse.Available || report.ListAsProse.Value != 0 ||
		report.ListAsProse.EnumeratedSentences != 0 || report.ListAsProse.InlineEnumerations != 0 ||
		report.ListAsProse.Densest != nil {
		t.Errorf("empty ListAsProse = %+v, want available zero metric", report.ListAsProse)
	}
}
