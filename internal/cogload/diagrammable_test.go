package cogload

import (
	"context"
	"math"
	"strings"
	"testing"
)

type diagrammableFakeParser struct {
	caps    SyntaxCapabilities
	results []SyntaxResult
	err     error
}

func (p *diagrammableFakeParser) ParseWithSpans(_ context.Context, sentences []string, _, _ [][]SyntaxSpan) ([]SyntaxResult, error) {
	if p.err != nil {
		return nil, p.err
	}
	if len(p.results) > 0 {
		return p.results, nil
	}
	out := make([]SyntaxResult, len(sentences))
	for i := range out {
		out[i] = SyntaxResult{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(sentences[i])}}}
	}
	return out, nil
}

func (p *diagrammableFakeParser) SyntaxCapabilities() SyntaxCapabilities {
	return p.caps
}

func fullCaps() SyntaxCapabilities {
	return SyntaxCapabilities{
		Spacy:  SyntaxModelCapability{Available: true, Model: "en_core_web_trf"},
		Gliner: SyntaxModelCapability{Available: true, Model: "urchade/gliner_medium-v2.1"},
	}
}

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestDiagrammableProseHandDerivedControlFlowScoring(t *testing.T) {
	t.Parallel()
	src := "# Retry & Failover Flow\n\nIf the request fails, retry up to three times; otherwise, redirect to login. When orders arrive, dispatch jobs in parallel.\n"
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 2, Start: 0, End: 74}},
				ControlFlow: ControlFlow{
					CondClauses:  1,
					MaxCondDepth: 1,
					ElseBranches: 1,
					RetryLoops:   1,
				},
			},
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: 46}},
				ControlFlow: ControlFlow{
					CondClauses:  1,
					MaxCondDepth: 1,
					ParallelOps:  1,
				},
			},
		},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	dp := report.DiagrammableProse
	if !dp.Available {
		t.Fatalf("DiagrammableProse unavailable: %q", dp.Reason)
	}
	if dp.ControlFlowUnits != 5 || dp.StateTransitionUnits != 0 || dp.EntityInteractionUnits != 0 {
		t.Fatalf("units = (CF:%d ST:%d EI:%d), want (5, 0, 0)", dp.ControlFlowUnits, dp.StateTransitionUnits, dp.EntityInteractionUnits)
	}
	if !almostEqual(dp.RawScore, 6.0) || !almostEqual(dp.Score, 6.0) || !almostEqual(dp.Value, 30.0) {
		t.Fatalf("scores = (raw:%v score:%v value:%v), want (6, 6, 30)", dp.RawScore, dp.Score, dp.Value)
	}
	if dp.Diagrams != 0 || dp.DiagramFreeSections != 1 {
		t.Fatalf("diagrams=%d diagram_free_sections=%d, want 0 and 1", dp.Diagrams, dp.DiagramFreeSections)
	}
	if dp.DensestSection == nil || dp.DensestSection.Title != "Retry & Failover Flow" || dp.DensestSection.Line != 1 {
		t.Fatalf("DensestSection = %+v", dp.DensestSection)
	}
	if dp.DensestBlock == nil || dp.DensestBlock.Line != 3 || !almostEqual(dp.DensestBlock.Score, 6.0) {
		t.Fatalf("DensestBlock = %+v", dp.DensestBlock)
	}
}

func TestDiagrammableProseNestingDepthWeight(t *testing.T) {
	t.Parallel()
	src := "If the token is expired and the session is active, refresh it.\n"
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 2, Start: 0, End: len(src)}},
				ControlFlow: ControlFlow{
					CondClauses:  1,
					MaxCondDepth: 2,
				},
			},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	dp := report.DiagrammableProse
	if dp.ControlFlowUnits != 2 || !almostEqual(dp.RawScore, 2.0) {
		t.Fatalf("CFUnits=%d RawScore=%v, want 2 and 2.0", dp.ControlFlowUnits, dp.RawScore)
	}
}

func TestDiagrammableProseCompoundingGate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		cf, st, ei int
		want       bool
	}{
		{0, 0, 0, false},
		{1, 0, 0, false},
		{2, 0, 0, true},
		{0, 2, 0, true},
		{0, 0, 2, true},
		{1, 1, 0, false},
		{1, 0, 1, false},
		{1, 1, 1, true},
	}
	for _, tt := range tests {
		if got := passesCompoundingGate(tt.cf, tt.st, tt.ei); got != tt.want {
			t.Errorf("passesCompoundingGate(%d, %d, %d) = %v, want %v", tt.cf, tt.st, tt.ei, got, tt.want)
		}
	}

	// Isolated single shallow conditional in a paragraph is gated to 0.
	src := "If you pass `--json`, output is JSON.\n"
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits:      []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}},
				ControlFlow: ControlFlow{CondClauses: 1, MaxCondDepth: 1},
			},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	dp := report.DiagrammableProse
	if !dp.Available || dp.ControlFlowUnits != 0 || dp.RawScore != 0 || dp.Score != 0 || dp.Value != 0 {
		t.Fatalf("isolated cue scored non-zero: %+v", dp)
	}
	if dp.DensestBlock != nil || dp.DensestSection != nil {
		t.Fatalf("expected nil worst offenders when score is 0, got block=%+v section=%+v", dp.DensestBlock, dp.DensestSection)
	}
}

func TestDiagrammableProseListGroupAggregation(t *testing.T) {
	t.Parallel()
	src := "## Outcomes\n\n- If status is 200, notify requester.\n- If status is 403, alert trust layer.\n- Otherwise, publish a failure event.\n"
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}}, ControlFlow: ControlFlow{CondClauses: 1, MaxCondDepth: 1}},
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}}, ControlFlow: ControlFlow{CondClauses: 1, MaxCondDepth: 1}},
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}}, ControlFlow: ControlFlow{ElseBranches: 1}},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if len(report.Blocks) != 3 {
		t.Fatalf("got %d blocks, want 3", len(report.Blocks))
	}
	// Each sibling alone has 1 unit (< 2), but the listGroup has 3 units (>= 2),
	// so each contributing sibling retains its unit and block sums equal section/document totals.
	sumUnits := 0
	sumScore := 0.0
	for i, b := range report.Blocks {
		if b.DiagrammableProse.ControlFlowUnits != 1 || !almostEqual(b.DiagrammableProse.Score, 1.0) {
			t.Fatalf("block[%d] = %+v, want CF=1 Score=1.0", i, b.DiagrammableProse)
		}
		sumUnits += b.DiagrammableProse.ControlFlowUnits
		sumScore += b.DiagrammableProse.Score
	}
	if sumUnits != report.Sections[0].DiagrammableProse.ControlFlowUnits || sumUnits != report.DiagrammableProse.ControlFlowUnits {
		t.Fatalf("unit sums mismatch: blocks=%d section=%d doc=%d", sumUnits, report.Sections[0].DiagrammableProse.ControlFlowUnits, report.DiagrammableProse.ControlFlowUnits)
	}
	if !almostEqual(sumScore, report.Sections[0].DiagrammableProse.Score) || !almostEqual(sumScore, report.DiagrammableProse.Score) {
		t.Fatalf("score sums mismatch: blocks=%v section=%v doc=%v", sumScore, report.Sections[0].DiagrammableProse.Score, report.DiagrammableProse.Score)
	}
}

func TestDiagrammableProseFlatSectionAttenuationAndRankingTieBreak(t *testing.T) {
	t.Parallel()
	src := "# Diagrammed\n\nIf the request fails, retry; otherwise, abort.\n\n```mermaid\nflowchart LR\n  A --> B\n```\n\n# Plain One\n\nIf the request fails, retry; otherwise, abort.\n\n# Plain Two\n\nIf the request fails, retry; otherwise, abort.\n"
	cf := ControlFlow{CondClauses: 1, MaxCondDepth: 1, RetryLoops: 1, ElseBranches: 1}
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}}, ControlFlow: cf},
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}}, ControlFlow: cf},
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}}, ControlFlow: cf},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// Section 0 has 1 diagram -> 0.5x attenuation (1.75); Sections 1 & 2 have 0 diagrams -> 3.5 each.
	if !almostEqual(report.Sections[0].DiagrammableProse.Score, 1.75) {
		t.Fatalf("section 0 score = %v, want 1.75", report.Sections[0].DiagrammableProse.Score)
	}
	if !almostEqual(report.Sections[1].DiagrammableProse.Score, 3.5) || !almostEqual(report.Sections[2].DiagrammableProse.Score, 3.5) {
		t.Fatalf("sections 1/2 scores = %v / %v, want 3.5 / 3.5", report.Sections[1].DiagrammableProse.Score, report.Sections[2].DiagrammableProse.Score)
	}
	// First wins tie on attenuated Score: Plain One beats Diagrammed (1.75) and ties Plain Two (3.5).
	if report.DiagrammableProse.DensestSection == nil || report.DiagrammableProse.DensestSection.Title != "Plain One" {
		t.Fatalf("DensestSection = %+v, want Plain One", report.DiagrammableProse.DensestSection)
	}
	if report.DiagrammableProse.DensestBlock == nil || report.DiagrammableProse.DensestBlock.Line != report.Blocks[1].Line {
		t.Fatalf("DensestBlock = %+v, want block 1 at line %d", report.DiagrammableProse.DensestBlock, report.Blocks[1].Line)
	}
}

func TestDiagrammableProseAvailabilityDegradation(t *testing.T) {
	t.Parallel()
	src := "# Flow\n\nIf the request fails, retry; otherwise, abort.\n"

	t.Run("no syntax parser", func(t *testing.T) {
		t.Parallel()
		report, err := New(WithSyntaxUnavailable("sidecar missing")).Analyze(context.Background(), []byte(src))
		if err != nil {
			t.Fatalf("Analyze() error = %v", err)
		}
		if report.DiagrammableProse.Available || report.DiagrammableProse.Reason != "sidecar missing" {
			t.Fatalf("doc = %+v, want unavailable with reason", report.DiagrammableProse)
		}
		if report.Sections[0].DiagrammableProse.Available || report.Blocks[0].DiagrammableProse.Available {
			t.Fatalf("section/block should be unavailable")
		}
	})

	t.Run("spacy ok but gliner unavailable", func(t *testing.T) {
		t.Parallel()
		parser := &diagrammableFakeParser{
			caps: SyntaxCapabilities{
				Spacy:  SyntaxModelCapability{Available: true, Model: "en_core_web_trf"},
				Gliner: SyntaxModelCapability{Available: false, Reason: "weights missing"},
			},
			results: []SyntaxResult{{
				TUnits:      []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}},
				ControlFlow: ControlFlow{CondClauses: 1, RetryLoops: 1, ElseBranches: 1},
			}},
		}
		report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
		if err != nil {
			t.Fatalf("Analyze() error = %v", err)
		}
		if !report.MeanTUnitLength.Available {
			t.Fatalf("spaCy metric should remain available")
		}
		if report.DiagrammableProse.Available || !strings.Contains(report.DiagrammableProse.Reason, "weights missing") {
			t.Fatalf("doc = %+v, want unavailable mentioning weights missing", report.DiagrammableProse)
		}
		if report.Sections[0].DiagrammableProse.Available || report.Blocks[0].DiagrammableProse.Available {
			t.Fatalf("section/block should be unavailable when gliner is unavailable")
		}
	})

	t.Run("gliner inference error on sentence", func(t *testing.T) {
		t.Parallel()
		parser := &diagrammableFakeParser{
			caps: fullCaps(),
			results: []SyntaxResult{{
				TUnits:      []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}},
				ControlFlow: ControlFlow{CondClauses: 1, RetryLoops: 1, ElseBranches: 1},
				GlinerError: "GLiNER batch time budget exceeded",
			}},
		}
		report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
		if err != nil {
			t.Fatalf("Analyze() error = %v", err)
		}
		if report.DiagrammableProse.Available || !strings.Contains(report.DiagrammableProse.Reason, "GLiNER batch time budget exceeded") {
			t.Fatalf("doc = %+v, want unavailable with gliner error", report.DiagrammableProse)
		}
	})

	t.Run("empty unavailable reason still marks unavailable", func(t *testing.T) {
		t.Parallel()
		report, err := New(WithSyntaxUnavailable("")).Analyze(context.Background(), []byte(src))
		if err != nil {
			t.Fatalf("Analyze() error = %v", err)
		}
		if report.DiagrammableProse.Available {
			t.Fatalf("doc should be unavailable even with empty reason: %+v", report.DiagrammableProse)
		}
		if report.DiagrammableProse.Reason == "" {
			t.Fatalf("expected non-empty default unavailable reason, got %+v", report.DiagrammableProse)
		}
		if report.Sections[0].DiagrammableProse.Available || report.Blocks[0].DiagrammableProse.Available {
			t.Fatalf("section/block should be unavailable when syntax reason is empty")
		}
	})
}

func TestDiagrammableProseSingleListItemMultiParagraphDoesNotCrossActivate(t *testing.T) {
	t.Parallel()
	src := "- If the request fails, abort.\n\n  When orders arrive, dispatch jobs.\n"
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}}, ControlFlow: ControlFlow{CondClauses: 1, MaxCondDepth: 1}},
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: 10}}, ControlFlow: ControlFlow{CondClauses: 1, MaxCondDepth: 1}},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if len(report.Blocks) != 2 {
		t.Fatalf("got %d blocks, want 2 paragraphs in one list item", len(report.Blocks))
	}
	if report.DiagrammableProse.ControlFlowUnits != 0 || report.DiagrammableProse.Score != 0 {
		t.Fatalf("two paragraphs in one listItem should not cross-activate via listGroup: %+v", report.DiagrammableProse)
	}
}
