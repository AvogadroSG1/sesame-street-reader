package cogload

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

// tunitTable is a fake syntax parser. It answers each Sentence from a table keyed
// by the Sentence's text as the parser reads it, with each Code Span and URL shown
// as CODE. A Sentence that is not in the table is a fragment.
type tunitTable map[string][]SyntaxTUnit

func (f tunitTable) ParseWithSpans(_ context.Context, sentences []string, _, _ [][]SyntaxSpan) ([]SyntaxResult, error) {
	out := make([]SyntaxResult, len(sentences))
	for i, s := range sentences {
		units, ok := f[s]
		if !ok {
			out[i] = SyntaxResult{Fragment: true}
			continue
		}
		out[i] = SyntaxResult{TUnits: units}
	}
	return out, nil
}

// whole adds a Sentence whose one T-unit spans all of its text.
func (f tunitTable) whole(text string, clauses int) {
	f[text] = []SyntaxTUnit{{Clauses: clauses, Start: 0, End: utf8.RuneCountInString(text)}}
}

// split adds a Sentence with the given T-units.
func (f tunitTable) split(text string, units ...SyntaxTUnit) {
	f[text] = units
}

// tunitSpan returns a T-unit of text that runs from the first occurrence of from to the
// end of the first occurrence of to. Offsets are in characters, as the parser gives them.
func tunitSpan(t *testing.T, text, from, to string, clauses int) SyntaxTUnit {
	t.Helper()
	i := strings.Index(text, from)
	j := strings.Index(text, to)
	if i < 0 || j < i {
		t.Fatalf("%q does not come before %q in %q", from, to, text)
	}
	j += len(to)
	return SyntaxTUnit{Clauses: clauses, Start: utf8.RuneCountInString(text[:i]), End: utf8.RuneCountInString(text[:j])}
}

func TestClausesPerTUnitRatioForDocumentAndSections(t *testing.T) {
	t.Parallel()
	source := "# Alpha\n\n" +
		"We tested the build and shipped it. We tested the build, and the team shipped it. The cache was cold; latency doubled.\n\n" +
		"# Beta\n\n" +
		"- Three retries, then failover\n" +
		"- Run the tests before you merge.\n\n" +
		"We cache results because the database is slow. The service that handles payments failed when the queue filled.\n"
	const (
		two   = "We tested the build, and the team shipped it."
		cold  = "The cache was cold; latency doubled."
		queue = "The service that handles payments failed when the queue filled."
	)
	parser := tunitTable{}
	parser.whole("We tested the build and shipped it.", 1)
	parser.split(two, tunitSpan(t, two, "We", "build,", 1), tunitSpan(t, two, "and", "it.", 1))
	parser.split(cold, tunitSpan(t, cold, "The", "cold;", 1), tunitSpan(t, cold, "latency", "doubled.", 1))
	parser.whole("Run the tests before you merge.", 2)
	parser.whole("We cache results because the database is slow.", 2)
	parser.whole(queue, 3)

	report := analyzeWithParser(t, parser, source)

	doc := report.ClausesPerTUnit
	if !doc.Available || doc.TUnits != 8 || doc.Clauses != 12 || doc.Value != 1.5 {
		t.Fatalf("Document = %+v, want 12 clauses in 8 T-units, value 1.5", doc)
	}
	if doc.Densest == nil || doc.Densest.Clauses != 3 || doc.Densest.Line != 10 ||
		doc.Densest.Text != "The service that handles payments failed when the…" {
		t.Fatalf("Document Densest = %+v, want 3 clauses on line 10", doc.Densest)
	}
	if len(report.Sections) != 2 {
		t.Fatalf("Sections = %d, want 2", len(report.Sections))
	}
	alpha := report.Sections[0].ClausesPerTUnit
	if !alpha.Available || alpha.TUnits != 5 || alpha.Clauses != 5 || alpha.Value != 1 {
		t.Fatalf("Alpha = %+v, want 5 clauses in 5 T-units", alpha)
	}
	beta := report.Sections[1].ClausesPerTUnit
	if !beta.Available || beta.TUnits != 3 || beta.Clauses != 7 || beta.Value != 7.0/3.0 {
		t.Fatalf("Beta = %+v, want 7 clauses in 3 T-units", beta)
	}
	for i, s := range report.Sections {
		if s.ClausesPerTUnit.Densest != nil {
			t.Errorf("Section %d has a Densest T-unit, want none", i)
		}
	}
}

func TestClausesPerTUnitIsZeroWithNoTUnits(t *testing.T) {
	t.Parallel()
	// Every Sentence is a fragment, so there are no T-units at all.
	report := analyzeWithParser(t, tunitTable{}, "Fix the box.\n")
	m := report.ClausesPerTUnit
	if !m.Available || m.Value != 0 || m.TUnits != 0 || m.Clauses != 0 {
		t.Fatalf("ClausesPerTUnit = %+v, want available with value 0", m)
	}
	if m.Densest != nil {
		t.Fatalf("Densest = %+v, want none when there are no T-units", m.Densest)
	}
	if s := report.Sections[0].ClausesPerTUnit; !s.Available || s.Value != 0 {
		t.Fatalf("Section ClausesPerTUnit = %+v, want available with value 0", s)
	}
}

func TestClausesPerTUnitIgnoresFragments(t *testing.T) {
	t.Parallel()
	parser := tunitTable{}
	parser.whole("It works.", 1)
	report := analyzeWithParser(t, parser, "Because the disk was full. It works.\n")
	m := report.ClausesPerTUnit
	if m.TUnits != 1 || m.Clauses != 1 || m.Value != 1 {
		t.Fatalf("ClausesPerTUnit = %+v, want 1 clause in 1 T-unit", m)
	}
	if m.Densest == nil || m.Densest.Text != "It works." {
		t.Fatalf("Densest = %+v, want the fragment left out", m.Densest)
	}
}

func TestDensestTUnitFirstWinsATie(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		parser tunitTable
		line   int
		text   string
	}{
		{
			name:   "an equal later T-unit does not replace the first",
			source: "Alpha runs fast.\n\nBeta runs fast.\n",
			parser: tunitTable{"Alpha runs fast.": {{Clauses: 3, Start: 0, End: 16}}, "Beta runs fast.": {{Clauses: 3, Start: 0, End: 15}}},
			line:   1,
			text:   "Alpha runs fast.",
		},
		{
			name:   "a later T-unit with more Clauses wins",
			source: "Alpha runs fast.\n\nBeta runs fast.\n\nGamma runs fast too.\n",
			parser: tunitTable{
				"Alpha runs fast.":     {{Clauses: 3, Start: 0, End: 16}},
				"Beta runs fast.":      {{Clauses: 3, Start: 0, End: 15}},
				"Gamma runs fast too.": {{Clauses: 4, Start: 0, End: 20}},
			},
			line: 5,
			text: "Gamma runs fast too.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report := analyzeWithParser(t, tt.parser, tt.source)
			d := report.ClausesPerTUnit.Densest
			if d == nil || d.Line != tt.line || d.Text != tt.text {
				t.Fatalf("Densest = %+v, want line %d: %q", d, tt.line, tt.text)
			}
		})
	}
}

func TestDensestTUnitTextCutsAfterEightWords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		key    string // the Sentence as the parser reads it
		want   string
	}{
		{
			name:   "eight Words are shown in full",
			source: "One two three four five six seven eight.\n",
			key:    "One two three four five six seven eight.",
			want:   "One two three four five six seven eight.",
		},
		{
			name:   "nine Words are cut after the eighth",
			source: "One two three four five six seven eight nine.\n",
			key:    "One two three four five six seven eight nine.",
			want:   "One two three four five six seven eight…",
		},
		{
			name:   "a Code Span is one Word and shows as written",
			source: "Run `make test` then wait for the build to finish now.\n",
			key:    "Run CODE then wait for the build to finish now.",
			want:   "Run `make test` then wait for the build to…",
		},
		{
			name:   "a short T-unit with a Code Span shows the code",
			source: "Run `make test`; then stop.\n",
			key:    "Run CODE; then stop.",
			want:   "Run `make test`; then stop.",
		},
		{
			name:   "a hyphenated Word is one Word at the cut",
			source: "One two three four five six seven well-tested eight.\n",
			key:    "One two three four five six seven well-tested eight.",
			want:   "One two three four five six seven well-tested…",
		},
		{
			name:   "an Identifier is one Word at the cut",
			source: "One two three four five six seven us-east-1 nine.\n",
			key:    "One two three four five six seven us-east-1 nine.",
			want:   "One two three four five six seven us-east-1…",
		},
		{
			name:   "a non-ASCII Word is one Word at the cut",
			source: "One two three four five six seven café nine.\n",
			key:    "One two three four five six seven café nine.",
			want:   "One two three four five six seven café…",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			parser := tunitTable{}
			parser.whole(tt.key, 1)
			report := analyzeWithParser(t, parser, tt.source)
			d := report.ClausesPerTUnit.Densest
			if d == nil || d.Text != tt.want {
				t.Fatalf("Densest = %+v, want text %q", d, tt.want)
			}
		})
	}
}

func TestDensestTUnitThatIsTheSecondHalfOfASentence(t *testing.T) {
	t.Parallel()
	const sentence = "The cache was cold; latency doubled."
	parser := tunitTable{}
	parser.split(sentence,
		tunitSpan(t, sentence, "The", "cold;", 1),
		tunitSpan(t, sentence, "latency", "doubled.", 3),
	)
	report := analyzeWithParser(t, parser, "# Heading\n\n"+sentence+"\n")
	d := report.ClausesPerTUnit.Densest
	if d == nil || d.Clauses != 3 || d.Line != 3 || d.Text != "latency doubled." {
		t.Fatalf("Densest = %+v, want 3 clauses on line 3: \"latency doubled.\"", d)
	}
}

func TestClausesPerTUnitUnavailableWithoutParser(t *testing.T) {
	t.Parallel()
	report := analyzeWithParser(t, nil, "It works.\n")
	m := report.ClausesPerTUnit
	if m.Available || m.Reason != defaultSyntaxReason || m.Value != 0 || m.Densest != nil {
		t.Fatalf("ClausesPerTUnit = %+v, want unavailable with the reason and no densest T-unit", m)
	}
	if s := report.Sections[0].ClausesPerTUnit; s.Available || s.Reason != defaultSyntaxReason {
		t.Fatalf("Section ClausesPerTUnit = %+v, want unavailable with the reason", s)
	}
}

func TestClausesPerTUnitUnavailableAfterParserError(t *testing.T) {
	t.Parallel()
	parser := &fakeSyntax{err: errors.New("the Python sidecar failed: boom")}
	report := analyzeWithParser(t, parser, "It works.\n")
	m := report.ClausesPerTUnit
	if m.Available || m.Reason != "the Python sidecar failed: boom" {
		t.Fatalf("ClausesPerTUnit = %+v, want unavailable with the parser error", m)
	}
}

func TestDensestTUnitTextStartsAfterASeparator(t *testing.T) {
	t.Parallel()
	const sentence = "The cache was cold; latency doubled because the service that we ran failed."
	parser := tunitTable{}
	parser.split(sentence,
		tunitSpan(t, sentence, "The", "cold", 1),
		// The span starts at the semicolon, as a parser may place it.
		tunitSpan(t, sentence, ";", "failed.", 3),
	)
	report := analyzeWithParser(t, parser, sentence+"\n")
	d := report.ClausesPerTUnit.Densest
	const want = "latency doubled because the service that we ran…"
	if d == nil || d.Clauses != 3 || d.Text != want {
		t.Fatalf("Densest = %+v, want 3 clauses with text %q", d, want)
	}
}

func TestDensestTUnitTextStartsWithACodeSpanAfterASeparator(t *testing.T) {
	t.Parallel()
	const key = "The cache was cold; CODE then stops now."
	parser := tunitTable{}
	parser.split(key,
		tunitSpan(t, key, "The", "cold", 1),
		tunitSpan(t, key, ";", "now.", 2),
	)
	report := analyzeWithParser(t, parser, "The cache was cold; `make test` then stops now.\n")
	d := report.ClausesPerTUnit.Densest
	const want = "`make test` then stops now."
	if d == nil || d.Clauses != 2 || d.Text != want {
		t.Fatalf("Densest = %+v, want 2 clauses with text %q", d, want)
	}
}

func TestDensestTUnitSkipsAFragmentWithTUnits(t *testing.T) {
	t.Parallel()
	// The first Sentence is marked a fragment, yet the parser gives it T-units.
	parser := parserFunc(func(sentences []string) []SyntaxResult {
		out := make([]SyntaxResult, len(sentences))
		for i, s := range sentences {
			n := utf8.RuneCountInString(s)
			if strings.HasPrefix(s, "Because") {
				out[i] = SyntaxResult{Fragment: true, TUnits: []SyntaxTUnit{{Clauses: 4, Start: 0, End: n}}}
				continue
			}
			out[i] = SyntaxResult{TUnits: []SyntaxTUnit{{Clauses: 2, Start: 0, End: n}}}
		}
		return out
	})
	report := analyzeWithParser(t, parser, "Because the disk was full. It works.\n")
	m := report.ClausesPerTUnit
	if m.TUnits != 1 || m.Clauses != 2 {
		t.Fatalf("ClausesPerTUnit = %+v, want the fragment left out of the tally", m)
	}
	if m.Densest == nil || m.Densest.Clauses != 2 || m.Densest.Line != 1 || m.Densest.Text != "It works." {
		t.Fatalf("Densest = %+v, want \"It works.\" with 2 clauses", m.Densest)
	}
}

func TestDensestTUnitSkipsAnEmptySpan(t *testing.T) {
	t.Parallel()
	// The first span is reversed, so it is clipped to nothing, yet it has 5 Clauses.
	parser := parserFunc(func([]string) []SyntaxResult {
		return []SyntaxResult{{TUnits: []SyntaxTUnit{{Clauses: 5, Start: 7, End: 3}, {Clauses: 2, Start: 0, End: 9}}}}
	})
	report := analyzeWithParser(t, parser, "It works.\n")
	d := report.ClausesPerTUnit.Densest
	if d == nil || d.Clauses != 2 || d.Text != "It works." {
		t.Fatalf("Densest = %+v, want \"It works.\" with 2 clauses", d)
	}
}

func TestDensestTUnitIsOnTheLineWhereItStarts(t *testing.T) {
	t.Parallel()
	// One Sentence spans two lines. The densest T-unit starts on line 2, so its line
	// is 2, not the line 1 where the Sentence starts.
	const text = "We shipped the build; the dashboard shows that traffic fell."
	parser := tunitTable{}
	parser.split(text,
		tunitSpan(t, text, "We", "build;", 1),
		tunitSpan(t, text, "the dashboard", "fell.", 2))
	report := analyzeWithParser(t, parser, "We shipped the build;\nthe dashboard shows that traffic fell.\n")
	if got := report.Blocks[0].Sentences[0].Line; got != 1 {
		t.Fatalf("Sentence Line = %d, want 1", got)
	}
	want := DensestTUnit{Clauses: 2, Line: 2, Text: "the dashboard shows that traffic fell."}
	if got := report.ClausesPerTUnit.Densest; got == nil || *got != want {
		t.Fatalf("Densest = %+v, want %+v", got, want)
	}
}
