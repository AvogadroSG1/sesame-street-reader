package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
)

func callSections(t *testing.T, h *host, modern bool, arguments map[string]any) string {
	t.Helper()
	args, err := json.Marshal(map[string]any{"name": "measure_sections", "arguments": arguments})
	if err != nil {
		t.Fatal(err)
	}
	return h.call("tools/call", string(args), modern)
}

// sentenceMarker is Sentence text no heading or metric reason contains.
const sentenceMarker = "Zebras quietly graze"

// markedDocument has one Section per heading, each with a marked Sentence.
func markedDocument(headings []string) string {
	var b strings.Builder
	for _, heading := range headings {
		fmt.Fprintf(&b, "# %s\n\n%s here today.\n\n", heading, sentenceMarker)
	}
	return b.String()
}

func shownPositions(line string) []int64 {
	var got []int64
	for _, s := range gjson.Get(line, "result.structuredContent.sections").Array() {
		got = append(got, s.Get("position").Int())
	}
	return got
}

func equalInts(a []int64, b ...int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestMeasureSectionsPreservesRepeatedSelectorsAndOrder(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			h := protocolHost(t, protocol.modern, isolated(t), nil)
			text := markedDocument([]string{"Zero", "One", "Two", "Three", "Four", "Five"})
			// Positions and headings mix. "Four" is position 4.
			line := callSections(t, h, protocol.modern, map[string]any{"text": text, "sections": []any{4, "One", "Four"}})
			requireWithinLimits(t, line)
			if gjson.Get(line, "result.isError").Bool() {
				t.Fatalf("%.300s", line)
			}
			if got := shownPositions(line); !equalInts(got, 4, 1, 4) {
				t.Errorf("positions = %v, want [4 1 4]", got)
			}
			first := gjson.Get(line, "result.structuredContent.sections.0")
			if first.Get("section.title").String() != "Four" || first.Get("section.line").Int() != 17 {
				t.Errorf("first Section = %s, want Four at line 17", gjson.Get(first.Raw, "section.title").Raw+" "+gjson.Get(first.Raw, "section.line").Raw)
			}
			if first.Get("blocks.0.line").Int() != 19 || first.Get("blocks.0.kind").String() == "" {
				t.Errorf("first Prose Block line %s kind %s, want line 19", first.Get("blocks.0.line").Raw, first.Get("blocks.0.kind").Raw)
			}
			for _, absent := range []string{"summary", "omitted_positions"} {
				if gjson.Get(line, "result.structuredContent."+absent).Exists() {
					t.Errorf("a complete result carries %s", absent)
				}
			}
			if got := gjson.Get(line, "result.structuredContent.section_count").Int(); got != 6 {
				t.Errorf("section_count = %d, want 6", got)
			}
		})
	}
}

func TestMeasureSectionsIncludeTextDefaultsOffAndAddsSentenceText(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	text := markedDocument([]string{"Zero", "One"})
	for _, tc := range []struct {
		name string
		args map[string]any
		want bool
	}{
		{"default", map[string]any{"text": text, "sections": []any{0, 1}}, false},
		{"false", map[string]any{"text": text, "sections": []any{0, 1}, "include_text": false}, false},
		{"true", map[string]any{"text": text, "sections": []any{0, 1}, "include_text": true}, true},
	} {
		line := callSections(t, h, true, tc.args)
		if gjson.Get(line, "result.isError").Bool() {
			t.Fatalf("%s: %.300s", tc.name, line)
		}
		if got := strings.Contains(line, sentenceMarker); got != tc.want {
			t.Errorf("%s: the raw result holds the Sentence text = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestMeasureSectionsAmbiguousAndUnknownSelectorsAreBoundedToolErrors(t *testing.T) {
	text := markedDocument([]string{"Alpha", "Beta", "Alpha", "Gamma", "Alpha"})
	huge := strings.Repeat("q", 100000)
	for _, protocol := range protocols {
		for _, tc := range []struct {
			name     string
			sections []any
			want     []string
		}{
			{"ambiguous", []any{"Alpha"}, []string{`"Alpha" matches 3 Sections, at positions 0, 2, 4`, "Use one of those positions"}},
			{"ambiguous after a valid selector", []any{1, "Alpha"}, []string{"positions 0, 2, 4"}},
			{"unknown heading", []any{"Delta"}, []string{`no Section has the heading "Delta"`, "numeric position"}},
			{"unknown position", []any{9}, []string{"position 9 is outside the Document, which has 5 Sections"}},
			{"negative position", []any{-1}, []string{"position -1 is outside"}},
			{"huge unknown heading", []any{huge}, []string{"no Section has the heading", "..."}},
			{"empty list", []any{}, []string{"sections is empty"}},
		} {
			t.Run(protocol.name+"/"+tc.name, func(t *testing.T) {
				h := protocolHost(t, protocol.modern, isolated(t), nil)
				line := callSections(t, h, protocol.modern, map[string]any{"text": text, "sections": tc.sections})
				requireWithinLimits(t, line)
				if !gjson.Get(line, "result.isError").Bool() {
					t.Fatalf("not an error: %.300s", line)
				}
				message := gjson.Get(line, "result.content.0.text").String()
				for _, want := range tc.want {
					if !strings.Contains(message, want) {
						t.Errorf("error %.300q lacks %q", message, want)
					}
				}
				if len(message) > 1000 {
					t.Errorf("error is %d bytes, want a short message", len(message))
				}
			})
		}
	}
}

// A heading that matches too many Sections to list points to the index.
func TestMeasureSectionsAmbiguousHeadingTooManyMatchesPointsToTheIndex(t *testing.T) {
	const matches = 5000
	headings := make([]string, matches)
	for i := range headings {
		headings[i] = "Dup"
	}
	var b strings.Builder
	for _, heading := range headings {
		fmt.Fprintf(&b, "# %s\n\nx.\n\n", heading)
	}
	h := protocolHost(t, true, isolated(t), nil)
	line := callSections(t, h, true, map[string]any{"text": b.String(), "sections": []any{"Dup"}})
	requireWithinLimits(t, line)
	message := gjson.Get(line, "result.content.0.text").String()
	if !gjson.Get(line, "result.isError").Bool() || !strings.Contains(message, "matches 5000 Sections, too many to list") || !strings.Contains(message, "measure_document") {
		t.Errorf("want a bounded error pointing to the index, got %.300s", line)
	}
	if strings.Contains(message, "positions 0, 1") {
		t.Errorf("the error lists positions that cannot fit")
	}
}

// Source rules are measure_document's, and they fail before any measurement.
func TestMeasureSectionsRejectsBadSourcesBeforeMeasuring(t *testing.T) {
	for name, arguments := range map[string]map[string]any{
		"neither":          {"sections": []any{0}},
		"both":             {"path": "a.md", "text": "x", "sections": []any{0}},
		"directory + path": {"path": "a.md", "directory": ".", "sections": []any{0}},
	} {
		t.Run(name, func(t *testing.T) {
			measured := false
			h := protocolHost(t, true, isolated(t), func(cfg *mcpserver.Config) {
				cfg.Measure = func(context.Context, measure.Options, measure.Input) (measure.Result, error) {
					measured = true
					return measure.Result{}, nil
				}
			})
			line := callSections(t, h, true, arguments)
			if !gjson.Get(line, "result.isError").Bool() || measured {
				t.Errorf("isError=%v measured=%v: %.300s", gjson.Get(line, "result.isError").Bool(), measured, line)
			}
		})
	}
}

// padded returns a Document of count Sections with headings of about 40
// bytes, where the last heading carries pad more bytes.
func paddedSections(count, pad int) string {
	headings := longHeadings(count, 40)
	headings[count-1] += strings.Repeat("y", pad)
	return sectionsText(headings)
}

func requestAll(count int) []any {
	sections := make([]any, count)
	for i := range sections {
		sections[i] = i
	}
	return sections
}

// The prefix is maximal: the text copy is one byte below, at and one byte above
// the 20,480 byte limit. The base Document is at least 2,000 bytes under it on
// every OS, and the pad closes the gap.
func TestMeasureSectionsPrefixAtTheTextLimit(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			const sections = 3
			h := protocolHost(t, protocol.modern, isolated(t), nil)
			call := func(pad int) string {
				return callSections(t, h, protocol.modern, map[string]any{"text": paddedSections(sections, pad), "sections": requestAll(sections)})
			}
			_, base := rawSizes(call(0))
			if base > textLimit-2000 {
				t.Fatalf("the base result is %d text bytes; it must sit well under the limit", base)
			}
			pad := textLimit - base
			for _, tc := range []struct {
				delta, wantText, wantShown int
			}{{-1, textLimit - 1, sections}, {0, textLimit, sections}, {1, 0, sections - 1}} {
				line := call(pad + tc.delta)
				requireWithinLimits(t, line)
				if gjson.Get(line, "result.isError").Bool() {
					t.Fatalf("delta %d: %.300s", tc.delta, line)
				}
				if _, text := rawSizes(line); tc.wantText != 0 && text != tc.wantText {
					t.Errorf("delta %d: text bytes = %d, want exactly %d", tc.delta, text, tc.wantText)
				}
				if got := len(shownPositions(line)); got != tc.wantShown {
					t.Errorf("delta %d: %d Sections shown, want %d", tc.delta, got, tc.wantShown)
				}
				omitted := gjson.Get(line, "result.structuredContent.omitted_positions")
				summary := gjson.Get(line, "result.structuredContent.summary").String()
				if tc.wantShown == sections {
					if omitted.Exists() || summary != "" {
						t.Errorf("delta %d: a complete result reports omissions: %.200s", tc.delta, line)
					}
					continue
				}
				if omitted.Raw != "[2]" || summary != "showing 2 of 3 Sections" {
					t.Errorf("delta %d: omitted = %s summary = %q, want [2] and %q", tc.delta, omitted.Raw, summary, "showing 2 of 3 Sections")
				}
			}
		})
	}
}

// The 65,536 byte limit alone: test-only metadata raises the wire bytes without
// touching the text.
func TestMeasureSectionsPrefixAtTheResultLimit(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			const sections = 3
			text := paddedSections(sections, 0)
			call := func(pad int) string {
				h := protocolHost(t, protocol.modern, isolated(t), func(cfg *mcpserver.Config) {
					cfg.ResultMeta = map[string]any{"padding": strings.Repeat("m", pad)}
				})
				return callSections(t, h, protocol.modern, map[string]any{"text": text, "sections": requestAll(sections)})
			}
			base, _ := rawSizes(call(0))
			if base > resultLimit-20000 {
				t.Fatalf("the base result is %d bytes; it must sit well under the limit", base)
			}
			pad := resultLimit - base
			for _, tc := range []struct {
				delta, wantResult, wantShown int
			}{{-1, resultLimit - 1, sections}, {0, resultLimit, sections}, {1, 0, sections - 1}} {
				line := call(pad + tc.delta)
				requireWithinLimits(t, line)
				if gjson.Get(line, "result.isError").Bool() {
					t.Fatalf("delta %d: %.300s", tc.delta, line)
				}
				if result, _ := rawSizes(line); tc.wantResult != 0 && result != tc.wantResult {
					t.Errorf("delta %d: result bytes = %d, want exactly %d", tc.delta, result, tc.wantResult)
				}
				if got := len(shownPositions(line)); got != tc.wantShown {
					t.Errorf("delta %d: %d Sections shown, want %d", tc.delta, got, tc.wantShown)
				}
			}
		})
	}
}

// A large Section is never skipped to return a later one, and the omission list
// keeps request order and counts requested occurrences.
func TestMeasureSectionsNeverSkipsALargeSection(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	// Section 1 is far too large for the text limit, even alone.
	headings := longHeadings(4, 40)
	headings[1] += strings.Repeat("y", 21000)
	text := sectionsText(headings)
	line := callSections(t, h, true, map[string]any{"text": text, "sections": []any{0, 1, 2, 3}})
	requireWithinLimits(t, line)
	if got := shownPositions(line); !equalInts(got, 0) {
		t.Errorf("shown = %v, want only [0] (never skip Section 1 to show 2 or 3)", got)
	}
	if got := gjson.Get(line, "result.structuredContent.omitted_positions").Raw; got != "[1,2,3]" {
		t.Errorf("omitted_positions = %s, want [1,2,3]", got)
	}
	// First Section too large: an error that names its position.
	for _, include := range []bool{false, true} {
		line = callSections(t, h, true, map[string]any{"text": text, "sections": []any{1, 0}, "include_text": include})
		requireWithinLimits(t, line)
		message := gjson.Get(line, "result.content.0.text").String()
		if !gjson.Get(line, "result.isError").Bool() || !strings.Contains(message, "position 1 is too large") || !strings.Contains(message, "smaller excerpt") {
			t.Errorf("include_text=%v: want a size error naming position 1, got %.300s", include, line)
		}
		if got := strings.Contains(message, "include_text: false"); got != include {
			t.Errorf("include_text=%v: the hint suggests include_text: false = %v", include, got)
		}
	}
}

// The omission report that prevents a nonempty result asks for fewer selectors.
func TestMeasureSectionsOmissionReportTooLargeAsksForFewerSelectors(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	selectors := make([]any, 12000)
	for i := range selectors {
		selectors[i] = 0
	}
	line := callSections(t, h, true, map[string]any{"text": markedDocument([]string{"Zero"}), "sections": selectors})
	requireWithinLimits(t, line)
	message := gjson.Get(line, "result.content.0.text").String()
	if !gjson.Get(line, "result.isError").Bool() || !strings.Contains(message, "omission report") || !strings.Contains(message, "Request fewer selectors at a time.") {
		t.Errorf("want an omission report error, got %.300s", line)
	}
}

// The omitted positions of a partial result are exactly what a retry needs.
func TestMeasureSectionsRetryWithOmittedPositionsContinues(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	headings := longHeadings(40, 40)
	for i := range headings {
		headings[i] += strings.Repeat("y", 900)
	}
	text := sectionsText(headings)
	requested := []any{39, 3, 3, 20, 0, 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	var seen []int64
	for rounds := 0; len(requested) > 0; rounds++ {
		if rounds > 10 {
			t.Fatal("the retries did not finish")
		}
		line := callSections(t, h, true, map[string]any{"text": text, "sections": requested})
		requireWithinLimits(t, line)
		if gjson.Get(line, "result.isError").Bool() {
			t.Fatalf("%.300s", line)
		}
		shown := shownPositions(line)
		seen = append(seen, shown...)
		omitted := gjson.Get(line, "result.structuredContent.omitted_positions").Array()
		if len(shown)+len(omitted) != len(requested) {
			t.Fatalf("shown %d + omitted %d != requested %d", len(shown), len(omitted), len(requested))
		}
		if len(omitted) > 0 {
			want := fmt.Sprintf("showing %d of %d Sections", len(shown), len(requested))
			if got := gjson.Get(line, "result.structuredContent.summary").String(); got != want {
				t.Fatalf("summary = %q, want %q", got, want)
			}
		}
		requested = requested[:0]
		for _, o := range omitted {
			requested = append(requested, int(o.Int()))
		}
	}
	want := []int64{39, 3, 3, 20, 0, 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	if !equalInts(seen, want...) {
		t.Errorf("the rounds returned %v, want %v in order", seen, want)
	}
}

// measure_sections reads the Document once. A change after the source checks
// cannot reach the measurement.
func TestMeasureSectionsReadsTheDocumentOnce(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "doc.md")
	const original = "# Title\n\nThe original text is here.\n"
	if err := os.WriteFile(doc, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	defer mcpserver.SetFaultHookForTest(func(hostenv.Env) {
		_ = os.WriteFile(doc, []byte("# Title\n\nCHANGED after the source checks.\n"), 0o644)
	})()
	var got string
	h := startHost(t, dir, isolated(t), func(cfg *mcpserver.Config) {
		cfg.Measure = func(_ context.Context, _ measure.Options, in measure.Input) (measure.Result, error) {
			got = string(in.Source)
			return measure.Result{}, errors.New("measurement is not under test")
		}
	})
	h.callMeta("server/discover", `{}`, modernMeta)
	callSections(t, h, true, map[string]any{"path": doc, "sections": []any{0}})
	if got != original {
		t.Fatalf("the measurement saw %q, want the Document as the source checks read it", got)
	}
}
