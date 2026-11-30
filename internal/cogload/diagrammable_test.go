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
	src := "# Nested\n\nIf the token is expired and the session is active, refresh it; otherwise return 401.\n"
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 2, Start: 0, End: len(src)}},
				ControlFlow: ControlFlow{
					CondClauses:  1,
					MaxCondDepth: 2,
					ElseBranches: 1,
				},
			},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	dp := report.DiagrammableProse
	// 2 primary CF units (cond + else) + 1 nesting bonus = 3 units, raw_score = 3.0.
	if dp.ControlFlowUnits != 3 || !almostEqual(dp.RawScore, 3.0) {
		t.Fatalf("CFUnits=%d RawScore=%v, want 3 and 3.0", dp.ControlFlowUnits, dp.RawScore)
	}
}

func TestDiagrammableProseSingleCuePlusBonusIsGatedOut(t *testing.T) {
	t.Parallel()
	src := "# Single\n\nIf A and B, do X.\n"
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits:      []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(src)}},
				ControlFlow: ControlFlow{CondClauses: 1, MaxCondDepth: 2},
			},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.DiagrammableProse.ControlFlowUnits != 0 || report.DiagrammableProse.RawScore != 0 {
		t.Fatalf("single primary CF + nesting bonus should be gated out: got units=%d raw=%.2f",
			report.DiagrammableProse.ControlFlowUnits, report.DiagrammableProse.RawScore)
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

func TestDiagrammableProseStateTransitionScoringAndCyclicReturn(t *testing.T) {
	t.Parallel()
	s1 := "The job moves from PENDING to RUNNING while ACTIVE."
	s2 := "The worker resets DRAINING and returns to PENDING."
	src := "# Lifecycle\n\n" + s1 + " " + s2 + "\n"

	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		if idx < 0 {
			t.Fatalf("%q not found in %q", sub, sentence)
		}
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}

	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				StateTransitions: StateTransitions{
					FromTo: []StateTransitionFromTo{{
						From: spanOf(s1, "PENDING"),
						To:   spanOf(s1, "RUNNING"),
					}},
					EarsWhile: []StateTransitionState{{
						State: spanOf(s1, "ACTIVE"),
					}},
				},
			},
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				StateTransitions: StateTransitions{
					LifecycleOps: []StateTransitionState{{
						State: spanOf(s2, "DRAINING"),
					}},
					ToState: []StateTransitionTo{{
						To: spanOf(s2, "PENDING"),
					}},
				},
			},
		},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// from_to (1.5) + ears_while (1.0) + lifecycle_ops (1.0) + to_state (1.5) + cyclic return to PENDING (+1.0) = 6.0, 5 units.
	if report.DiagrammableProse.StateTransitionUnits != 5 {
		t.Fatalf("StateTransitionUnits = %d, want 5", report.DiagrammableProse.StateTransitionUnits)
	}
	if !almostEqual(report.DiagrammableProse.RawScore, 6.0) || !almostEqual(report.DiagrammableProse.Score, 6.0) {
		t.Fatalf("scores = (raw:%.6f score:%.6f), want (6.0, 6.0)", report.DiagrammableProse.RawScore, report.DiagrammableProse.Score)
	}
}

func TestDiagrammableProseNonStateCodeSpanRejection(t *testing.T) {
	t.Parallel()
	src := "The job moves to `--json`, enters `https://example.com`, and runs while `status` is set.\n"
	// In syntaxText, each backtick code span is masked as "CODE":
	// "The job moves to CODE, enters CODE, and runs while CODE is set."
	masked := "The job moves to CODE, enters CODE, and runs while CODE is set."
	code1 := strings.Index(masked, "CODE")
	code2 := code1 + 4 + strings.Index(masked[code1+4:], "CODE")
	code3 := code2 + 4 + strings.Index(masked[code2+4:], "CODE")

	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{{
			TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(masked)}},
			StateTransitions: StateTransitions{
				FromTo: []StateTransitionFromTo{{
					From: SyntaxSpan{Start: code1, End: code1 + 4},
					To:   SyntaxSpan{Start: code2, End: code2 + 4},
				}},
				ToState:      []StateTransitionTo{{To: SyntaxSpan{Start: code1, End: code1 + 4}}},
				LifecycleOps: []StateTransitionState{{State: SyntaxSpan{Start: code2, End: code2 + 4}}},
				EarsWhile:    []StateTransitionState{{State: SyntaxSpan{Start: code3, End: code3 + 4}}},
			},
		}},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.DiagrammableProse.StateTransitionUnits != 0 || report.DiagrammableProse.Score != 0 {
		t.Fatalf("non-state code spans should be rejected, got %+v", report.DiagrammableProse)
	}
}

func TestDiagrammableProseCrossAxisCompoundingGate(t *testing.T) {
	t.Parallel()
	if passesCompoundingGate(1, 1, 0) {
		t.Fatalf("passesCompoundingGate(1, 1, 0) = true, want false (total 2 < 3)")
	}
	if !passesCompoundingGate(1, 1, 1) {
		t.Fatalf("passesCompoundingGate(1, 1, 1) = false, want true (3 axes, total 3)")
	}
	if !passesCompoundingGate(1, 2, 0) {
		t.Fatalf("passesCompoundingGate(1, 2, 0) = false, want true (ST=2, total 3)")
	}

	// End-to-end: CF=1, ST=1, EI=0 is gated out (0).
	s := "If the check fails, move to FAILED."
	failedIdx := strings.Index(s, "FAILED")
	gatedOutParser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{{
			TUnits:      []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s)}},
			ControlFlow: ControlFlow{CondClauses: 1, MaxCondDepth: 1},
			StateTransitions: StateTransitions{
				ToState: []StateTransitionTo{{To: SyntaxSpan{Start: failedIdx, End: failedIdx + len("FAILED")}}},
			},
		}},
	}
	gatedReport, err := New(WithSyntaxParser(gatedOutParser)).Analyze(context.Background(), []byte(s+"\n"))
	if err != nil {
		t.Fatalf("Analyze(CF=1,ST=1) error = %v", err)
	}
	if gatedReport.DiagrammableProse.ControlFlowUnits != 0 || gatedReport.DiagrammableProse.StateTransitionUnits != 0 || gatedReport.DiagrammableProse.Score != 0 {
		t.Fatalf("CF=1, ST=1, EI=0 should be gated out, got %+v", gatedReport.DiagrammableProse)
	}

	// End-to-end: CF=1, ST=2, EI=0 activates.
	s2 := "If the check fails, move to FAILED while ACTIVE."
	failedIdx2 := strings.Index(s2, "FAILED")
	activeIdx2 := strings.Index(s2, "ACTIVE")
	activeParser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{{
			TUnits:      []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
			ControlFlow: ControlFlow{CondClauses: 1, MaxCondDepth: 1},
			StateTransitions: StateTransitions{
				ToState:   []StateTransitionTo{{To: SyntaxSpan{Start: failedIdx2, End: failedIdx2 + len("FAILED")}}},
				EarsWhile: []StateTransitionState{{State: SyntaxSpan{Start: activeIdx2, End: activeIdx2 + len("ACTIVE")}}},
			},
		}},
	}
	activeReport, err := New(WithSyntaxParser(activeParser)).Analyze(context.Background(), []byte(s2+"\n"))
	if err != nil {
		t.Fatalf("Analyze(CF=1,ST=2) error = %v", err)
	}
	if activeReport.DiagrammableProse.ControlFlowUnits != 1 || activeReport.DiagrammableProse.StateTransitionUnits != 2 || activeReport.DiagrammableProse.Score <= 0 {
		t.Fatalf("CF=1, ST=2, EI=0 should activate, got %+v", activeReport.DiagrammableProse)
	}
}

func TestDiagrammableProseNoCycleBonusForRepeatedForwardEdge(t *testing.T) {
	t.Parallel()
	s1 := "The controller switches from CLOSED to OPEN on timeout."
	s2 := "The controller also switches from CLOSED to OPEN on manual override."
	src := s1 + " " + s2 + "\n"

	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}

	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				StateTransitions: StateTransitions{
					FromTo: []StateTransitionFromTo{{From: spanOf(s1, "CLOSED"), To: spanOf(s1, "OPEN")}},
				},
			},
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				StateTransitions: StateTransitions{
					FromTo: []StateTransitionFromTo{{From: spanOf(s2, "CLOSED"), To: spanOf(s2, "OPEN")}},
				},
			},
		},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.DiagrammableProse.StateTransitionUnits != 2 || !almostEqual(report.DiagrammableProse.RawScore, 3.0) {
		t.Fatalf("repeated forward edge should not earn cycle bonus: units=%d raw=%.2f, want units=2 raw=3.0",
			report.DiagrammableProse.StateTransitionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseLifecycleReentryCycleBonus(t *testing.T) {
	t.Parallel()
	s1 := "The breaker enters CLOSED."
	s2 := "It enters HALF_OPEN."
	s3 := "It enters CLOSED again."
	src := s1 + " " + s2 + " " + s3 + "\n"

	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}

	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				StateTransitions: StateTransitions{LifecycleOps: []StateTransitionState{{State: spanOf(s1, "CLOSED")}}},
			},
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				StateTransitions: StateTransitions{LifecycleOps: []StateTransitionState{{State: spanOf(s2, "HALF_OPEN")}}},
			},
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s3)}},
				StateTransitions: StateTransitions{LifecycleOps: []StateTransitionState{{State: spanOf(s3, "CLOSED")}}},
			},
		},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.DiagrammableProse.StateTransitionUnits != 4 || !almostEqual(report.DiagrammableProse.RawScore, 4.0) {
		t.Fatalf("lifecycle re-entry should earn cycle bonus: units=%d raw=%.2f, want units=4 raw=4.0",
			report.DiagrammableProse.StateTransitionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseUnicodeDigitsAndCodeFormattedQuantitiesRejected(t *testing.T) {
	t.Parallel()
	if !looksNumericStateToken("１０ms") || !looksNumericStateToken("２００ms") {
		t.Fatalf("fullwidth unicode digits should be detected as numeric")
	}
	if !looksNumericStateToken("`10` milliseconds") {
		t.Fatalf("code-formatted numeric quantity should be detected as numeric")
	}
}

func TestDiagrammableProseLowercaseCodeSpanToStateAccepted(t *testing.T) {
	t.Parallel()
	s1 := "The breaker switches to `idle`."
	s2 := "Later, it switches to `running`."
	src := s1 + " " + s2 + "\n"

	m1 := "The breaker switches to CODE."
	m2 := "Later, it switches to CODE."
	c1 := strings.Index(m1, "CODE")
	c2 := strings.Index(m2, "CODE")

	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(m1)}},
				StateTransitions: StateTransitions{ToState: []StateTransitionTo{{To: SyntaxSpan{Start: c1, End: c1 + 4}, HasStateNoun: true}}},
			},
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(m2)}},
				StateTransitions: StateTransitions{ToState: []StateTransitionTo{{To: SyntaxSpan{Start: c2, End: c2 + 4}, HasStateNoun: true}}},
			},
		},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.DiagrammableProse.StateTransitionUnits != 2 || !almostEqual(report.DiagrammableProse.RawScore, 3.0) {
		t.Fatalf("corroborated lowercase code-span to_state should be accepted: units=%d raw=%.2f, want units=2 raw=3.0",
			report.DiagrammableProse.StateTransitionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseUncorroboratedLowercaseCodeSpanRejected(t *testing.T) {
	t.Parallel()
	s1 := "Switch to `main` and pull."
	s2 := "Then change to `docs` and run."
	src := "# Git\n\n" + s1 + " " + s2 + "\n"
	m1 := "Switch to CODE and pull."
	m2 := "Then change to CODE and run."
	c1 := strings.Index(m1, "CODE")
	c2 := strings.Index(m2, "CODE")
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(m1)}},
				StateTransitions: StateTransitions{ToState: []StateTransitionTo{{To: SyntaxSpan{Start: c1, End: c1 + 4}}}},
			},
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(m2)}},
				StateTransitions: StateTransitions{ToState: []StateTransitionTo{{To: SyntaxSpan{Start: c2, End: c2 + 4}}}},
			},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.DiagrammableProse.StateTransitionUnits != 0 || report.DiagrammableProse.RawScore != 0 {
		t.Fatalf("uncorroborated lowercase code-span targets should score 0: units=%d raw=%.2f",
			report.DiagrammableProse.StateTransitionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseUnicodeNonDecimalNumbersRejected(t *testing.T) {
	t.Parallel()
	if !looksNumericStateToken("²ms") || !looksNumericStateToken("³x") {
		t.Fatalf("non-decimal unicode numerals should be detected as numeric")
	}
}

func TestDiagrammableProseEarsWhileDoesNotTriggerCycleBonus(t *testing.T) {
	t.Parallel()
	s1 := "While OPEN, reject new calls."
	s2 := "The breaker enters OPEN."
	src := s1 + " " + s2 + "\n"

	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}

	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				StateTransitions: StateTransitions{EarsWhile: []StateTransitionState{{State: spanOf(s1, "OPEN")}}},
			},
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				StateTransitions: StateTransitions{LifecycleOps: []StateTransitionState{{State: spanOf(s2, "OPEN")}}},
			},
		},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.DiagrammableProse.StateTransitionUnits != 2 || !almostEqual(report.DiagrammableProse.RawScore, 2.0) {
		t.Fatalf("EARS while guard should not trigger cycle bonus on first entry: units=%d raw=%.2f, want units=2 raw=2.0",
			report.DiagrammableProse.StateTransitionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseLifecycleExitAndReentryCycleBonus(t *testing.T) {
	t.Parallel()
	s1 := "The breaker enters OPEN."
	s2 := "It exits OPEN."
	s3 := "It enters OPEN again."
	src := s1 + " " + s2 + " " + s3 + "\n"

	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}

	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				StateTransitions: StateTransitions{LifecycleOps: []StateTransitionState{{State: spanOf(s1, "OPEN")}}},
			},
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				StateTransitions: StateTransitions{LifecycleOps: []StateTransitionState{{State: spanOf(s2, "OPEN"), Exit: true}}},
			},
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s3)}},
				StateTransitions: StateTransitions{LifecycleOps: []StateTransitionState{{State: spanOf(s3, "OPEN")}}},
			},
		},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.DiagrammableProse.StateTransitionUnits != 4 || !almostEqual(report.DiagrammableProse.RawScore, 4.0) {
		t.Fatalf("lifecycle exit + re-entry should award cycle bonus: units=%d raw=%.2f, want units=4 raw=4.0",
			report.DiagrammableProse.StateTransitionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseToStateReentryAfterExitAndUnicodeMinus(t *testing.T) {
	t.Parallel()
	if !looksNumericStateToken("−½") {
		t.Fatalf("looksNumericStateToken(−½) = false, want true")
	}

	s1 := "The breaker enters OPEN."
	s2 := "It exits OPEN."
	s3 := "It transitions back to OPEN."
	src := s1 + " " + s2 + " " + s3 + "\n"
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				StateTransitions: StateTransitions{LifecycleOps: []StateTransitionState{{State: spanOf(s1, "OPEN")}}},
			},
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				StateTransitions: StateTransitions{LifecycleOps: []StateTransitionState{{State: spanOf(s2, "OPEN"), Exit: true}}},
			},
			{
				TUnits:           []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s3)}},
				StateTransitions: StateTransitions{ToState: []StateTransitionTo{{To: spanOf(s3, "OPEN")}}},
			},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.DiagrammableProse.StateTransitionUnits != 4 || !almostEqual(report.DiagrammableProse.RawScore, 4.5) {
		t.Fatalf("to_state re-entry after exit: units=%d raw=%.2f, want units=4 raw=4.5",
			report.DiagrammableProse.StateTransitionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseEntityInteractionsEdgesRelayAndFanBonus(t *testing.T) {
	t.Parallel()
	s1 := "Web Client sends the payload to API Gateway."
	s2 := "API Gateway forwards the request to Auth Service."
	src := "# Request Handoff\n\n" + s1 + " " + s2 + "\n"
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}
	s1Subj := spanOf(s1, "Web Client")
	s2Subj := spanOf(s2, "API Gateway")
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				Entities: []EntitySpan{
					{Text: "Web Client", Normalized: "web client", Label: "software system", Start: s1Subj.Start, End: s1Subj.End, Score: 0.9},
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: spanOf(s1, "API Gateway").Start, End: spanOf(s1, "API Gateway").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{
					{
						Predicate:      "send",
						SubjectSpan:    &s1Subj,
						ObjectSpans:    []SyntaxSpan{spanOf(s1, "the payload")},
						RecipientSpans: []SyntaxSpan{spanOf(s1, "API Gateway")},
					},
				},
			},
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				Entities: []EntitySpan{
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s2Subj.Start, End: s2Subj.End, Score: 0.9},
					{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: spanOf(s2, "Auth Service").Start, End: spanOf(s2, "Auth Service").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{
					{
						Predicate:      "forward",
						SubjectSpan:    &s2Subj,
						ObjectSpans:    []SyntaxSpan{spanOf(s2, "the request")},
						RecipientSpans: []SyntaxSpan{spanOf(s2, "Auth Service")},
					},
				},
			},
		},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	dp := report.DiagrammableProse
	// Linear chain A->B->C: 2 distinct edges (3.0) + 1 relay (1.5), no fan-in/fan-out bonus = 3 units, raw 4.5.
	if dp.EntityInteractionUnits != 3 || !almostEqual(dp.RawScore, 4.5) || !almostEqual(dp.Score, 4.5) {
		t.Fatalf("EI units=%d raw=%.2f score=%.2f, want units=3 raw=4.5 score=4.5", dp.EntityInteractionUnits, dp.RawScore, dp.Score)
	}
}

func TestDiagrammableProseTopologyFanOutBonusRequiresDegreeTwo(t *testing.T) {
	t.Parallel()
	s1 := "API Gateway calls Auth Service."
	s2 := "API Gateway calls Billing Service."
	src := "# Fan-Out\n\n" + s1 + " " + s2 + "\n"
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}
	s1Subj := spanOf(s1, "API Gateway")
	s2Subj := spanOf(s2, "API Gateway")
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				Entities: []EntitySpan{
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s1Subj.Start, End: s1Subj.End, Score: 0.9},
					{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: spanOf(s1, "Auth Service").Start, End: spanOf(s1, "Auth Service").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{{Predicate: "call", SubjectSpan: &s1Subj, ObjectSpans: []SyntaxSpan{spanOf(s1, "Auth Service")}}},
			},
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				Entities: []EntitySpan{
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s2Subj.Start, End: s2Subj.End, Score: 0.9},
					{Text: "Billing Service", Normalized: "billing service", Label: "service", Start: spanOf(s2, "Billing Service").Start, End: spanOf(s2, "Billing Service").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{{Predicate: "call", SubjectSpan: &s2Subj, ObjectSpans: []SyntaxSpan{spanOf(s2, "Billing Service")}}},
			},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// Out-degree(API Gateway) == 2 across 3 distinct entities -> 2 edges (3.0) + 1 fan bonus (1.5) = 3 units, 4.5.
	if report.DiagrammableProse.EntityInteractionUnits != 3 || !almostEqual(report.DiagrammableProse.RawScore, 4.5) {
		t.Fatalf("fan-out got units=%d raw=%.2f, want units=3 raw=4.5",
			report.DiagrammableProse.EntityInteractionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProsePronounResolutionAndActorSystemAlternation(t *testing.T) {
	t.Parallel()
	s1 := "The User sends credentials to Web App."
	s2 := "Web App notifies the User."
	s3 := "It calls Auth Service."
	src := "# Interactive Sign-In\n\n" + s1 + " " + s2 + " " + s3 + "\n"
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}
	s1Subj := spanOf(s1, "The User")
	s2Subj := spanOf(s2, "Web App")
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				Entities: []EntitySpan{
					{Text: "User", Normalized: "user", Label: "actor", Start: spanOf(s1, "User").Start, End: spanOf(s1, "User").End, Score: 0.9},
					{Text: "Web App", Normalized: "web app", Label: "software system", Start: spanOf(s1, "Web App").Start, End: spanOf(s1, "Web App").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{
					{Predicate: "send", SubjectSpan: &s1Subj, RecipientSpans: []SyntaxSpan{spanOf(s1, "Web App")}},
				},
			},
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				Entities: []EntitySpan{
					{Text: "Web App", Normalized: "web app", Label: "software system", Start: s2Subj.Start, End: s2Subj.End, Score: 0.9},
					{Text: "User", Normalized: "user", Label: "actor", Start: spanOf(s2, "User").Start, End: spanOf(s2, "User").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{
					{Predicate: "notify", SubjectSpan: &s2Subj, ObjectSpans: []SyntaxSpan{spanOf(s2, "the User")}},
				},
			},
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s3)}},
				Entities: []EntitySpan{
					{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: spanOf(s3, "Auth Service").Start, End: spanOf(s3, "Auth Service").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{
					// Pronoun "It" prefers prevSubject (Web App) over prevTarget (User) -> Web App -> Auth Service (out-degree 2 fan-out).
					{Predicate: "call", SubjectPronoun: true, ObjectSpans: []SyntaxSpan{spanOf(s3, "Auth Service")}},
				},
			},
		},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	dp := report.DiagrammableProse
	// 3 distinct edges (4.5) + 1 relay Web App (1.5) + 1 fan-out Web App out-degree=2 (1.5) = 5 units, raw_score = 7.5.
	if dp.EntityInteractionUnits != 5 || !almostEqual(dp.RawScore, 7.5) {
		t.Fatalf("EI units=%d raw=%.2f, want units=5 raw=7.5", dp.EntityInteractionUnits, dp.RawScore)
	}
}

func TestDiagrammableProseSelfEdgeAndIsolatedSingleEdgeGatedOut(t *testing.T) {
	t.Parallel()
	s1 := "API Gateway calls API Gateway."
	s2 := "API Gateway calls Auth Service."
	src := "# Isolated\n\n" + s1 + " " + s2 + "\n"
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}
	s1Subj := SyntaxSpan{Start: 0, End: len("API Gateway")}
	s1Obj := SyntaxSpan{Start: len("API Gateway calls "), End: len("API Gateway calls API Gateway")}
	s2Subj := spanOf(s2, "API Gateway")
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				Entities: []EntitySpan{
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s1Subj.Start, End: s1Subj.End, Score: 0.9},
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s1Obj.Start, End: s1Obj.End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{
					{Predicate: "call", SubjectSpan: &s1Subj, ObjectSpans: []SyntaxSpan{s1Obj}},
				},
			},
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				Entities: []EntitySpan{
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s2Subj.Start, End: s2Subj.End, Score: 0.9},
					{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: spanOf(s2, "Auth Service").Start, End: spanOf(s2, "Auth Service").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{
					{Predicate: "call", SubjectSpan: &s2Subj, ObjectSpans: []SyntaxSpan{spanOf(s2, "Auth Service")}},
				},
			},
		},
	}

	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// Self-edge ignored, leaving only 1 EI unit -> gated out (score 0).
	if report.DiagrammableProse.EntityInteractionUnits != 0 || report.DiagrammableProse.RawScore != 0 {
		t.Fatalf("expected gated out, got units=%d raw=%.2f", report.DiagrammableProse.EntityInteractionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseRelayDoesNotCrossGapSentenceAndTracksAllPrevTargets(t *testing.T) {
	t.Parallel()
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}

	t.Run("gap sentence clears relay", func(t *testing.T) {
		t.Parallel()
		s1 := "API Gateway calls Auth Service."
		s2 := "The sky is blue."
		s3 := "Auth Service calls API Gateway."
		src := "# Gap\n\n" + s1 + " " + s2 + " " + s3 + "\n"
		s1Subj := spanOf(s1, "API Gateway")
		s3Subj := spanOf(s3, "Auth Service")
		parser := &diagrammableFakeParser{
			caps: fullCaps(),
			results: []SyntaxResult{
				{
					TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
					Entities: []EntitySpan{
						{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s1Subj.Start, End: s1Subj.End, Score: 0.9},
						{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: spanOf(s1, "Auth Service").Start, End: spanOf(s1, "Auth Service").End, Score: 0.9},
					},
					EntityInteractions: []EntityInteraction{
						{Predicate: "call", SubjectSpan: &s1Subj, ObjectSpans: []SyntaxSpan{spanOf(s1, "Auth Service")}},
					},
				},
				{
					TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				},
				{
					TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s3)}},
					Entities: []EntitySpan{
						{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: s3Subj.Start, End: s3Subj.End, Score: 0.9},
						{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: spanOf(s3, "API Gateway").Start, End: spanOf(s3, "API Gateway").End, Score: 0.9},
					},
					EntityInteractions: []EntityInteraction{
						{Predicate: "call", SubjectSpan: &s3Subj, ObjectSpans: []SyntaxSpan{spanOf(s3, "API Gateway")}},
					},
				},
			},
		}
		report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
		if err != nil {
			t.Fatalf("Analyze() error = %v", err)
		}
		// Only 2 distinct edges (3.0), 0 relays across the gap sentence, 0 fan bonus (only 2 entities).
		if report.DiagrammableProse.EntityInteractionUnits != 2 || !almostEqual(report.DiagrammableProse.RawScore, 3.0) {
			t.Fatalf("got units=%d raw=%.2f, want units=2 raw=3.0", report.DiagrammableProse.EntityInteractionUnits, report.DiagrammableProse.RawScore)
		}
	})

	t.Run("multi-target previous sentence triggers relay on first target", func(t *testing.T) {
		t.Parallel()
		s1 := "API Gateway calls Auth Service and Billing Service."
		s2 := "Auth Service calls Search Service."
		src := "# MultiTarget\n\n" + s1 + " " + s2 + "\n"
		s1Subj := spanOf(s1, "API Gateway")
		s2Subj := spanOf(s2, "Auth Service")
		parser := &diagrammableFakeParser{
			caps: fullCaps(),
			results: []SyntaxResult{
				{
					TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
					Entities: []EntitySpan{
						{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s1Subj.Start, End: s1Subj.End, Score: 0.9},
						{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: spanOf(s1, "Auth Service").Start, End: spanOf(s1, "Auth Service").End, Score: 0.9},
						{Text: "Billing Service", Normalized: "billing service", Label: "service", Start: spanOf(s1, "Billing Service").Start, End: spanOf(s1, "Billing Service").End, Score: 0.9},
					},
					EntityInteractions: []EntityInteraction{
						{
							Predicate:   "call",
							SubjectSpan: &s1Subj,
							ObjectSpans: []SyntaxSpan{spanOf(s1, "Auth Service"), spanOf(s1, "Billing Service")},
						},
					},
				},
				{
					TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
					Entities: []EntitySpan{
						{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: s2Subj.Start, End: s2Subj.End, Score: 0.9},
						{Text: "Search Service", Normalized: "search service", Label: "service", Start: spanOf(s2, "Search Service").Start, End: spanOf(s2, "Search Service").End, Score: 0.9},
					},
					EntityInteractions: []EntityInteraction{
						{Predicate: "call", SubjectSpan: &s2Subj, ObjectSpans: []SyntaxSpan{spanOf(s2, "Search Service")}},
					},
				},
			},
		}
		report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
		if err != nil {
			t.Fatalf("Analyze() error = %v", err)
		}
		// 3 distinct edges (4.5) + 1 relay on Auth Service (1.5) + 1 fan bonus (1.5) = 5 units, raw 7.5.
		if report.DiagrammableProse.EntityInteractionUnits != 5 || !almostEqual(report.DiagrammableProse.RawScore, 7.5) {
			t.Fatalf("got units=%d raw=%.2f, want units=5 raw=7.5", report.DiagrammableProse.EntityInteractionUnits, report.DiagrammableProse.RawScore)
		}
	})
}

func TestDiagrammableProseCrossBulletPronounListGroupEligibility(t *testing.T) {
	t.Parallel()
	s1 := "API Gateway calls Auth Service."
	s2 := "It calls Billing Service."
	src := "# Steps\n\n- " + s1 + "\n- " + s2 + "\n"
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}
	s1Subj := spanOf(s1, "API Gateway")
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				Entities: []EntitySpan{
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s1Subj.Start, End: s1Subj.End, Score: 0.9},
					{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: spanOf(s1, "Auth Service").Start, End: spanOf(s1, "Auth Service").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{
					{Predicate: "call", SubjectSpan: &s1Subj, ObjectSpans: []SyntaxSpan{spanOf(s1, "Auth Service")}},
				},
			},
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				Entities: []EntitySpan{
					{Text: "Billing Service", Normalized: "billing service", Label: "service", Start: spanOf(s2, "Billing Service").Start, End: spanOf(s2, "Billing Service").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{
					{Predicate: "call", SubjectPronoun: true, ObjectSpans: []SyntaxSpan{spanOf(s2, "Billing Service")}},
				},
			},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// Cross-bullet pronoun resolves It -> prevSubject (API Gateway): 2 edges + 1 fan-out bonus (out-degree 2) = 3 units, raw 4.5.
	if report.DiagrammableProse.EntityInteractionUnits != 3 || !almostEqual(report.DiagrammableProse.RawScore, 4.5) {
		t.Fatalf("got units=%d raw=%.2f, want units=3 raw=4.5", report.DiagrammableProse.EntityInteractionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseRepeatedBulletEdgeDoesNotDoubleCount(t *testing.T) {
	t.Parallel()
	s1 := "API Gateway calls Auth Service for tokens."
	s2 := "API Gateway calls Auth Service on login."
	src := "# Dup Bullets\n\n- " + s1 + "\n- " + s2 + "\n"
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}
	s1Subj := spanOf(s1, "API Gateway")
	s2Subj := spanOf(s2, "API Gateway")
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
				Entities: []EntitySpan{
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s1Subj.Start, End: s1Subj.End, Score: 0.9},
					{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: spanOf(s1, "Auth Service").Start, End: spanOf(s1, "Auth Service").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{{Predicate: "call", SubjectSpan: &s1Subj, ObjectSpans: []SyntaxSpan{spanOf(s1, "Auth Service")}}},
			},
			{
				TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}},
				Entities: []EntitySpan{
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s2Subj.Start, End: s2Subj.End, Score: 0.9},
					{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: spanOf(s2, "Auth Service").Start, End: spanOf(s2, "Auth Service").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{{Predicate: "call", SubjectSpan: &s2Subj, ObjectSpans: []SyntaxSpan{spanOf(s2, "Auth Service")}}},
			},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.DiagrammableProse.EntityInteractionUnits != 0 || report.DiagrammableProse.RawScore != 0 {
		t.Fatalf("repeated edge across sibling bullets should stay at 1 primary unit (gated out): got units=%d raw=%.2f",
			report.DiagrammableProse.EntityInteractionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseEarsWhileTrackedForCyclicReturn(t *testing.T) {
	t.Parallel()
	s1 := "While OPEN, reject new calls."
	s2 := "After probe, move to CLOSED."
	s3 := "On failure, return to OPEN."
	src := "# Breaker\n\n" + s1 + " " + s2 + " " + s3 + "\n"
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}}, StateTransitions: StateTransitions{EarsWhile: []StateTransitionState{{State: spanOf(s1, "OPEN")}}}},
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s2)}}, StateTransitions: StateTransitions{ToState: []StateTransitionTo{{To: spanOf(s2, "CLOSED")}}}},
			{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s3)}}, StateTransitions: StateTransitions{ToState: []StateTransitionTo{{To: spanOf(s3, "OPEN")}}}},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// while OPEN (1.0) + to CLOSED (1.5) + to OPEN (1.5) + cyclic return to OPEN (+1.0) = 4 units, 5.0.
	if report.DiagrammableProse.StateTransitionUnits != 4 || !almostEqual(report.DiagrammableProse.RawScore, 5.0) {
		t.Fatalf("while state cyclic return got units=%d raw=%.2f, want units=4 raw=5.0",
			report.DiagrammableProse.StateTransitionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProsePronounDoesNotResolveIntraSentence(t *testing.T) {
	t.Parallel()
	s1 := "API Gateway calls Auth Service before it calls Billing Service."
	src := "# Intra\n\n" + s1 + "\n"
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}
	s1Subj := spanOf(s1, "API Gateway")
	parser := &diagrammableFakeParser{
		caps: fullCaps(),
		results: []SyntaxResult{
			{
				TUnits: []SyntaxTUnit{{Clauses: 2, Start: 0, End: len(s1)}},
				Entities: []EntitySpan{
					{Text: "API Gateway", Normalized: "api gateway", Label: "service", Start: s1Subj.Start, End: s1Subj.End, Score: 0.9},
					{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: spanOf(s1, "Auth Service").Start, End: spanOf(s1, "Auth Service").End, Score: 0.9},
					{Text: "Billing Service", Normalized: "billing service", Label: "service", Start: spanOf(s1, "Billing Service").Start, End: spanOf(s1, "Billing Service").End, Score: 0.9},
				},
				EntityInteractions: []EntityInteraction{
					{Predicate: "call", SubjectSpan: &s1Subj, ObjectSpans: []SyntaxSpan{spanOf(s1, "Auth Service")}},
					{Predicate: "call", SubjectPronoun: true, ObjectSpans: []SyntaxSpan{spanOf(s1, "Billing Service")}},
				},
			},
		},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// Second clause's pronoun has no preceding sentence -> only 1 edge -> gated out at 0.
	if report.DiagrammableProse.EntityInteractionUnits != 0 || report.DiagrammableProse.RawScore != 0 {
		t.Fatalf("expected gated out, got units=%d raw=%.2f", report.DiagrammableProse.EntityInteractionUnits, report.DiagrammableProse.RawScore)
	}
}

func TestDiagrammableProseCoordinatedSubjectsDoNotCountAsAlternatingTurns(t *testing.T) {
	t.Parallel()
	s1 := "Both the User and the Web App notified Auth Service."
	src := "# Joint\n\n" + s1 + " " + s1 + "\n"
	spanOf := func(sentence, sub string) SyntaxSpan {
		idx := strings.Index(sentence, sub)
		return SyntaxSpan{Start: idx, End: idx + len(sub)}
	}
	userSpan := spanOf(s1, "User")
	webSpan := spanOf(s1, "Web App")
	authSpan := spanOf(s1, "Auth Service")
	makeResult := func() SyntaxResult {
		u, w := userSpan, webSpan
		return SyntaxResult{
			TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: len(s1)}},
			Entities: []EntitySpan{
				{Text: "User", Normalized: "user", Label: "actor", Start: userSpan.Start, End: userSpan.End, Score: 0.9},
				{Text: "Web App", Normalized: "web app", Label: "software system", Start: webSpan.Start, End: webSpan.End, Score: 0.9},
				{Text: "Auth Service", Normalized: "auth service", Label: "service", Start: authSpan.Start, End: authSpan.End, Score: 0.9},
			},
			EntityInteractions: []EntityInteraction{
				{Predicate: "notify", PredicateGroup: 1, SubjectSpan: &u, ObjectSpans: []SyntaxSpan{authSpan}},
				{Predicate: "notify", PredicateGroup: 1, SubjectSpan: &w, ObjectSpans: []SyntaxSpan{authSpan}},
			},
		}
	}
	parser := &diagrammableFakeParser{
		caps:    fullCaps(),
		results: []SyntaxResult{makeResult(), makeResult()},
	}
	report, err := New(WithSyntaxParser(parser)).Analyze(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	// 2 distinct edges (3.0) + 1 fan bonus (1.5) = 3 units, raw 4.5 (zero actor<->system alternations).
	if report.DiagrammableProse.EntityInteractionUnits != 3 || !almostEqual(report.DiagrammableProse.RawScore, 4.5) {
		t.Fatalf("got units=%d raw=%.2f, want units=3 raw=4.5", report.DiagrammableProse.EntityInteractionUnits, report.DiagrammableProse.RawScore)
	}
}
