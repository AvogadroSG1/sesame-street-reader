package cogload

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// fakeSyntax answers every Sentence with one T-unit spanning its text, or with a
// fragment when the text has no letter 'x' in it. It records each batch it gets.
type fakeSyntax struct {
	batches           [][]string
	spanBatches       [][][]SyntaxSpan
	codeSpanBatches   [][][]SyntaxSpan
	emptyBatchArgsNil bool
	err               error
	short             bool
}

func (f *fakeSyntax) parse(sentences []string) ([]SyntaxResult, error) {
	f.batches = append(f.batches, append([]string(nil), sentences...))
	if f.err != nil {
		return nil, f.err
	}
	if f.short {
		return []SyntaxResult{}, nil
	}
	out := make([]SyntaxResult, len(sentences))
	for i, s := range sentences {
		if strings.Contains(s, "x") {
			out[i] = SyntaxResult{Fragment: true}
			continue
		}
		n := len([]rune(s))
		out[i] = SyntaxResult{TUnits: []SyntaxTUnit{{Clauses: 2, Start: 0, End: n}}}
	}
	return out, nil
}

func (f *fakeSyntax) ParseWithSpans(_ context.Context, sentences []string, immutableSpans, codeSpans [][]SyntaxSpan) ([]SyntaxResult, error) {
	if len(sentences) == 0 && sentences == nil && immutableSpans == nil && codeSpans == nil {
		f.emptyBatchArgsNil = true
	}
	batch := make([][]SyntaxSpan, len(immutableSpans))
	for i, spans := range immutableSpans {
		batch[i] = append([]SyntaxSpan(nil), spans...)
	}
	f.spanBatches = append(f.spanBatches, batch)
	codeBatch := make([][]SyntaxSpan, len(codeSpans))
	for i, spans := range codeSpans {
		codeBatch[i] = append([]SyntaxSpan(nil), spans...)
	}
	f.codeSpanBatches = append(f.codeSpanBatches, codeBatch)
	return f.parse(sentences)
}

type capableFakeSyntax struct {
	*fakeSyntax
	capabilities SyntaxCapabilities
}

func (f *capableFakeSyntax) SyntaxCapabilities() SyntaxCapabilities {
	return f.capabilities
}

type glinerFailureSyntax struct {
	capableFakeSyntax
}

func (f *glinerFailureSyntax) ParseWithSpans(
	ctx context.Context,
	sentences []string,
	spans, codeSpans [][]SyntaxSpan,
) ([]SyntaxResult, error) {
	results, err := f.capableFakeSyntax.ParseWithSpans(ctx, sentences, spans, codeSpans)
	for i := range results {
		results[i].GlinerError = "inference failed"
	}
	return results, err
}

func TestReportExposesIndependentSyntaxCapabilities(t *testing.T) {
	want := SyntaxCapabilities{
		Spacy:  SyntaxModelCapability{Available: true, Model: "spacy", Revision: "spacy-rev"},
		Gliner: SyntaxModelCapability{Available: false, Model: "gliner", Revision: "gliner-rev", Reason: "not cached"},
	}
	parser := &capableFakeSyntax{fakeSyntax: &fakeSyntax{}, capabilities: want}
	report := analyzeWithParser(t, parser, "Redis stores data.")
	if report.SyntaxCapabilities != want {
		t.Fatalf("SyntaxCapabilities = %+v, want %+v", report.SyntaxCapabilities, want)
	}
}

func analyzeWithParser(t *testing.T, parser SyntaxParser, source string) Report {
	t.Helper()
	opts := []Option{}
	if parser != nil {
		opts = append(opts, WithSyntaxParser(parser))
	}
	report, err := New(opts...).Analyze(context.Background(), []byte(source))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	return report
}

func TestSyntaxParserGetsEverySentenceInOneBatch(t *testing.T) {
	parser := &fakeSyntax{}
	analyzeWithParser(t, parser, "# One\n\nIt works. Redis.\n\n# Two\n\n- Check the logs.\n")
	if len(parser.batches) != 1 {
		t.Fatalf("parser got %d batches, want 1", len(parser.batches))
	}
	want := []string{"It works.", "Redis.", "Check the logs."}
	if strings.Join(parser.batches[0], "|") != strings.Join(want, "|") {
		t.Fatalf("batch = %q, want %q", parser.batches[0], want)
	}
}

func TestSyntaxTextReplacesCodeSpansAndURLs(t *testing.T) {
	cases := []struct {
		name, source, want string
	}{
		{"code span", "The service calls `POST /v1/events` when the queue fills.", "The service calls CODE when the queue fills."},
		{"bare URL keeps its punctuation", "See https://example.com/a, then go.", "See CODE, then go."},
		{"code span with punctuation", "Run `make test`; then stop.", "Run CODE; then stop."},
		{"other punctuation is kept", "Wait; then, go: now!", "Wait; then, go: now!"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			parser := &fakeSyntax{}
			analyzeWithParser(t, parser, tt.source+"\n")
			if len(parser.batches) != 1 || len(parser.batches[0]) != 1 {
				t.Fatalf("batches = %q", parser.batches)
			}
			if got := parser.batches[0][0]; got != tt.want {
				t.Fatalf("parser text = %q, want %q", got, tt.want)
			}
		})
	}
}
func TestSyntaxParserGetsCodeSpanRanges(t *testing.T) {
	parser := &fakeSyntax{}
	analyzeWithParser(t, parser, "The `api`Gateway service forwards traffic to Slack.\n")
	want := []SyntaxSpan{{Start: 4, End: 8}}
	if got := parser.codeSpanBatches[0][0]; !reflect.DeepEqual(got, want) {
		t.Fatalf("code spans = %+v, want %+v", got, want)
	}
}

func TestImmutableSpansUseSyntaxTextRuneOffsets(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantText  string
		wantSpans []SyntaxSpan
	}{
		{
			name:      "unicode before a multi-word immutable term",
			source:    "café net dollar retention works.\n",
			wantText:  "café net dollar retention works.",
			wantSpans: []SyntaxSpan{{Start: 5, End: 25}},
		},
		{
			name:      "terms on both sides of a code span",
			source:    "We use net dollar retention near `details` and fail over daily.\n",
			wantText:  "We use net dollar retention near CODE and fail over daily.",
			wantSpans: []SyntaxSpan{{Start: 7, End: 27}, {Start: 42, End: 57}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := &fakeSyntax{}
			analyzer := New(
				WithVocabulary(loadSet(t, `immutable = ["net dollar retention", "fail over daily"]`)),
				WithSyntaxParser(parser),
			)
			if _, err := analyzer.Analyze(context.Background(), []byte(tt.source)); err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}

			if len(parser.batches) != 1 || len(parser.batches[0]) != 1 {
				t.Fatalf("parser text batches = %q, want one Sentence", parser.batches)
			}
			if got := parser.batches[0][0]; got != tt.wantText {
				t.Fatalf("parser text = %q, want %q", got, tt.wantText)
			}
			if len(parser.spanBatches) != 1 || len(parser.spanBatches[0]) != 1 {
				t.Fatalf("immutable span batches = %+v, want one Sentence", parser.spanBatches)
			}
			if got := parser.spanBatches[0][0]; !reflect.DeepEqual(got, tt.wantSpans) {
				t.Fatalf("immutable spans = %+v, want %+v", got, tt.wantSpans)
			}
		})
	}
}

func TestIdentifierImmutableTermSendsItsSpanToParser(t *testing.T) {
	parser := &fakeSyntax{}
	analyzer := New(
		WithVocabulary(loadSet(t, `identifiers = ["Order Service"]`+"\n"+`immutable = ["Order Service"]`)),
		WithSyntaxParser(parser),
	)
	if _, err := analyzer.Analyze(context.Background(), []byte("Order Service.\n")); err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}

	if len(parser.spanBatches) != 1 || len(parser.spanBatches[0]) != 1 {
		t.Fatalf("immutable span batches = %+v, want one Sentence", parser.spanBatches)
	}
	want := []SyntaxSpan{{Start: 0, End: len("Order Service")}}
	if got := parser.spanBatches[0][0]; !reflect.DeepEqual(got, want) {
		t.Fatalf("immutable spans = %+v, want %+v", got, want)
	}
}
func TestIdentifierImmutableTermSendsImmutableTermBounds(t *testing.T) {
	parser := &fakeSyntax{}
	analyzer := New(
		WithVocabulary(loadSet(t, `identifiers = [".NET"]`+"\n"+`immutable = ["NET"]`)),
		WithSyntaxParser(parser),
	)
	if _, err := analyzer.Analyze(context.Background(), []byte("Use .NET.\n")); err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}

	if len(parser.spanBatches) != 1 || len(parser.spanBatches[0]) != 1 {
		t.Fatalf("immutable span batches = %+v, want one Sentence", parser.spanBatches)
	}
	want := []SyntaxSpan{{Start: 5, End: 8}}
	if got := parser.spanBatches[0][0]; !reflect.DeepEqual(got, want) {
		t.Fatalf("immutable spans = %+v, want %+v", got, want)
	}
}

func TestMeanTUnitLengthUsesWordsOfNonFragmentSentences(t *testing.T) {
	// fakeSyntax makes a Sentence with an "x" a fragment. Alpha has 4 + 2 Words in
	// two T-units; Beta's only Sentence is a fragment whose 4 Words are left out.
	source := "# Alpha\n\nWe tested the build. Ship it.\n\n# Beta\n\nFix the box x.\n"
	report := analyzeWithParser(t, &fakeSyntax{}, source)

	if got, want := report.MeanTUnitLength.Value, 3.0; got != want {
		t.Fatalf("Document Value = %v, want %v (Words over T-units)", got, want)
	}
	if report.MeanTUnitLength.TUnits != 2 || report.MeanTUnitLength.FragmentsExcluded != 1 {
		t.Fatalf("Document counts = %+v", report.MeanTUnitLength)
	}
	if report.MeanTUnitLength.Clauses != 4 {
		t.Fatalf("Clauses = %d, want 4", report.MeanTUnitLength.Clauses)
	}
	if got, want := report.Sections[0].MeanTUnitLength.Value, 3.0; got != want {
		t.Fatalf("Section 0 Value = %v, want %v", got, want)
	}
	if got := report.Sections[1].MeanTUnitLength; !got.Available || got.Value != 0 || got.TUnits != 0 || got.FragmentsExcluded != 1 {
		t.Fatalf("Section 1 = %+v, want zero T-units and one fragment", got)
	}
}

func TestMeanTUnitLengthIsZeroWithNoTUnits(t *testing.T) {
	report := analyzeWithParser(t, &fakeSyntax{}, "Fix the box x.\n")
	m := report.MeanTUnitLength
	if !m.Available || m.Value != 0 || m.TUnits != 0 {
		t.Fatalf("MeanTUnitLength = %+v, want available with value 0", m)
	}
}

func TestEmptyDocumentProbesParserAndHasZeroCounts(t *testing.T) {
	parser := &capableFakeSyntax{
		fakeSyntax: &fakeSyntax{},
		capabilities: SyntaxCapabilities{
			Spacy:  SyntaxModelCapability{Available: true, Model: "spacy"},
			Gliner: SyntaxModelCapability{Available: true, Model: "gliner"},
		},
	}
	report := analyzeWithParser(t, parser, "")
	if !parser.emptyBatchArgsNil {
		t.Fatal("empty document parser call should receive nil slices")
	}
	if len(parser.batches) != 1 || len(parser.batches[0]) != 0 {
		t.Fatalf("parser batches = %#v, want one empty batch", parser.batches)
	}
	if got := parser.codeSpanBatches; len(got) != 1 || len(got[0]) != 0 {
		t.Fatalf("code span batches = %#v, want one empty batch", got)
	}
	if !report.MeanTUnitLength.Available || report.MeanTUnitLength.Value != 0 ||
		!report.ClausesPerTUnit.Available || report.ClausesPerTUnit.Value != 0 ||
		!report.RequirementActionDensity.Available || report.RequirementActionDensity.Value != 0 ||
		!report.ListAsProse.Available || report.ListAsProse.Value != 0 ||
		!report.EntityLayerChurn.Available || report.EntityLayerChurn.MeanDistinctEntities != 0 {
		t.Fatalf("empty document metrics = tunit %+v clauses %+v actions %+v lists %+v entities %+v",
			report.MeanTUnitLength, report.ClausesPerTUnit, report.RequirementActionDensity,
			report.ListAsProse, report.EntityLayerChurn)
	}
}

func TestEmptyDocumentWithUnavailableGLiNEROnlyDisablesEntityChurn(t *testing.T) {
	parser := &capableFakeSyntax{
		fakeSyntax: &fakeSyntax{},
		capabilities: SyntaxCapabilities{
			Spacy:  SyntaxModelCapability{Available: true, Model: "spacy"},
			Gliner: SyntaxModelCapability{Available: false, Model: "gliner", Reason: "not cached"},
		},
	}
	report := analyzeWithParser(t, parser, "")
	if !report.MeanTUnitLength.Available || !report.ClausesPerTUnit.Available ||
		!report.RequirementActionDensity.Available || !report.ListAsProse.Available {
		t.Fatalf("spaCy metrics should remain available: tunit %+v clauses %+v actions %+v lists %+v",
			report.MeanTUnitLength, report.ClausesPerTUnit, report.RequirementActionDensity, report.ListAsProse)
	}
	if report.EntityLayerChurn.Available || report.EntityLayerChurn.Reason != "GLiNER: not cached" {
		t.Fatalf("EntityLayerChurn = %+v, want unavailable due to GLiNER", report.EntityLayerChurn)
	}
}

func TestTUnitTextUsesCharacterOffsets(t *testing.T) {
	// The parser reports character offsets. "café" has a multi-byte letter.
	parser := parserFunc(func(sentences []string) []SyntaxResult {
		return []SyntaxResult{{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 0, End: 4}, {Clauses: 1, Start: 5, End: 99}}}}
	})
	report := analyzeWithParser(t, parser, "café runs fast.\n")
	units := report.Blocks[0].Sentences[0].TUnits
	if len(units) != 2 || units[0].Text != "café" || units[1].Text != "runs fast." {
		t.Fatalf("T-units = %+v, want the characters 0-4 and 5 to the end", units)
	}
}

type parserFunc func(sentences []string) []SyntaxResult

func (f parserFunc) ParseWithSpans(_ context.Context, sentences []string, _, _ [][]SyntaxSpan) ([]SyntaxResult, error) {
	return f(sentences), nil
}

func TestParserErrorMakesSyntaxUnavailableAndKeepsTheRest(t *testing.T) {
	parser := &fakeSyntax{err: errors.New("the Python sidecar failed: boom")}
	report := analyzeWithParser(t, parser, "It works. Redis.\n")
	m := report.MeanTUnitLength
	if m.Available || m.Reason != "the Python sidecar failed: boom" {
		t.Fatalf("MeanTUnitLength = %+v, want unavailable with the reason", m)
	}
	if report.Sections[0].MeanTUnitLength.Available {
		t.Fatalf("Section should be unavailable too")
	}
	if report.Words != 3 || report.Sentences != 2 {
		t.Fatalf("other metrics changed: words %d, sentences %d", report.Words, report.Sentences)
	}
}

func TestNoParserIsUnavailableWithDefaultReason(t *testing.T) {
	report, err := Analyze([]byte("It works.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if m := report.MeanTUnitLength; m.Available || m.Reason != defaultSyntaxReason {
		t.Fatalf("MeanTUnitLength = %+v, want unavailable with the default reason", m)
	}
}

func TestWithSyntaxUnavailableGivesTheReason(t *testing.T) {
	report, err := New(WithSyntaxUnavailable("no sidecar here")).Analyze(context.Background(), []byte("It works.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if m := report.MeanTUnitLength; m.Available || m.Reason != "no sidecar here" {
		t.Fatalf("MeanTUnitLength = %+v", m)
	}
}

func TestWrongResultCountIsAnUnavailableParse(t *testing.T) {
	report := analyzeWithParser(t, &fakeSyntax{short: true}, "It works.\n")
	if m := report.MeanTUnitLength; m.Available || !strings.Contains(m.Reason, "0 results for 1 sentences") {
		t.Fatalf("MeanTUnitLength = %+v, want a result count reason", m)
	}
}

func TestOutOfRangeSpansAreClipped(t *testing.T) {
	parser := parserFunc(func([]string) []SyntaxResult {
		return []SyntaxResult{{TUnits: []SyntaxTUnit{{Clauses: 1, Start: 7, End: 3}, {Clauses: 1, Start: -4, End: 500}}}}
	})
	report := analyzeWithParser(t, parser, "It works.\n")
	units := report.Blocks[0].Sentences[0].TUnits
	if len(units) != 2 || units[0].Text != "" || units[1].Text != "It works." {
		t.Fatalf("T-units = %+v, want clipped spans", units)
	}
}

func TestCancelledContextDuringParseIsAnError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := parserFunc(func([]string) []SyntaxResult {
		cancel()
		return nil
	})
	_, err := New(WithSyntaxParser(stopped)).Analyze(ctx, []byte("It works.\n"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Analyze() error = %v, want context.Canceled", err)
	}
}

func TestSetSyntaxKeepsEntitiesAndNsubjSpanOnSentence(t *testing.T) {
	entity := EntitySpan{
		Text:       "systems",
		Normalized: "systems",
		Start:      12,
		End:        19,
		Score:      0.9,
	}
	subject := SyntaxSpan{Start: 0, End: 5}
	sentence := Sentence{}
	sentence.setSyntax(SyntaxResult{
		Entities: []EntitySpan{entity},
		NsubjSpan: &SyntaxSpan{
			Start: subject.Start,
			End:   subject.End,
		},
	}, "Teams build systems.")
	if !reflect.DeepEqual(sentence.syntaxEntities, []EntitySpan{entity}) {
		t.Fatalf("Sentence syntaxEntities = %+v, want one raw entity span", sentence.syntaxEntities)
	}
	if sentence.NsubjSpan == nil || *sentence.NsubjSpan != subject {
		t.Fatalf("Sentence.NsubjSpan = %+v, want %+v", sentence.NsubjSpan, subject)
	}
}

func TestGlinerInferenceErrorOnlyDisablesGlinerCapability(t *testing.T) {
	parser := &glinerFailureSyntax{capableFakeSyntax: capableFakeSyntax{
		fakeSyntax: &fakeSyntax{},
		capabilities: SyntaxCapabilities{
			Spacy:  SyntaxModelCapability{Available: true, Model: "spacy"},
			Gliner: SyntaxModelCapability{Available: true, Model: "gliner"},
		},
	}}
	report := analyzeWithParser(t, parser, "We build systems.\n")
	if !report.SyntaxCapabilities.Spacy.Available {
		t.Fatalf("spaCy capability = %+v, want available", report.SyntaxCapabilities.Spacy)
	}
	if report.SyntaxCapabilities.Gliner.Available ||
		report.SyntaxCapabilities.Gliner.Reason != "inference failed" {
		t.Fatalf(
			"GLiNER capability = %+v, want unavailable after inference error",
			report.SyntaxCapabilities.Gliner,
		)
	}
	if !report.MeanTUnitLength.Available || !report.ClausesPerTUnit.Available ||
		!report.RequirementActionDensity.Available || !report.ListAsProse.Available {
		t.Fatalf("spaCy metrics were disabled after GLiNER failure: T-unit=%+v clauses=%+v actions=%+v list=%+v",
			report.MeanTUnitLength, report.ClausesPerTUnit, report.RequirementActionDensity, report.ListAsProse)
	}
}
