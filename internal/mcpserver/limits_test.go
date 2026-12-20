package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
)

// The limits come from decision 18 and are typed here, never read from the
// server: 65,536 bytes for the JSON `result` value and 20,480 for the decoded
// text block. Both are measured on the raw line a host receives.
const (
	resultLimit = 65536
	textLimit   = 20480
)

// protocols are the two wire shapes. The 2026-07-28 shape adds resultType and
// the server information to every result after the server's middleware ran.
var protocols = []struct {
	name   string
	modern bool
}{{"2026-07-28", true}, {"legacy", false}}

// protocolHost starts a server and finishes the handshake of the protocol.
func protocolHost(t *testing.T, modern bool, vars map[string]string, tune func(*mcpserver.Config)) *host {
	t.Helper()
	h := startHost(t, t.TempDir(), vars, tune)
	if modern {
		h.call("server/discover", `{}`, true)
		return h
	}
	h.call("initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}`, false)
	if _, err := h.in.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n")); err != nil {
		t.Fatal(err)
	}
	return h
}

// rawSizes returns the two counts of decision 18 from the raw line: the bytes
// of the JSON `result` value, and the UTF-8 bytes of the text block after the
// outer JSON is decoded once.
func rawSizes(line string) (result, text int) {
	return len(gjson.Get(line, "result").Raw), len(gjson.Get(line, "result.content.0.text").String())
}

func requireWithinLimits(t *testing.T, line string) {
	t.Helper()
	if !gjson.Valid(line) {
		t.Fatalf("the response is not valid JSON: %.200s", line)
	}
	if result, text := rawSizes(line); result > resultLimit || text > textLimit {
		t.Fatalf("result is %d bytes (limit %d) with %d text bytes (limit %d)", result, resultLimit, text, textLimit)
	}
}

// sectionsText is a Document with one Section per heading.
func sectionsText(headings []string) string {
	var b strings.Builder
	for _, heading := range headings {
		fmt.Fprintf(&b, "# %s\n\nOne two three.\n\n", heading)
	}
	return b.String()
}

// longHeadings returns count headings of exactly width ASCII bytes, each unique.
func longHeadings(count, width int) []string {
	headings := make([]string, count)
	for i := range headings {
		prefix := fmt.Sprintf("S%04d", i)
		headings[i] = prefix + strings.Repeat("x", width-len(prefix))
	}
	return headings
}

func callIndex(t *testing.T, h *host, modern bool, text string, start *int) string {
	t.Helper()
	arguments := map[string]any{"text": text}
	if start != nil {
		arguments["index_start"] = *start
	}
	args, err := json.Marshal(map[string]any{"name": "measure_document", "arguments": arguments})
	if err != nil {
		t.Fatal(err)
	}
	return h.call("tools/call", string(args), modern)
}

func intp(n int) *int { return &n }

// rowPositions lists the positions of the index rows of a success.
func rowPositions(t *testing.T, line string) []int {
	t.Helper()
	var positions []int
	for _, row := range gjson.Get(line, "result.structuredContent.sections").Array() {
		positions = append(positions, int(row.Get("position").Int()))
	}
	return positions
}

// requireRows checks the page holds exactly the positions first..first+count-1,
// whole rows with a heading and a Sentence count.
func requireRows(t *testing.T, line string, first, count int) {
	t.Helper()
	rows := gjson.Get(line, "result.structuredContent.sections").Array()
	if len(rows) != count {
		t.Fatalf("page holds %d rows, want %d", len(rows), count)
	}
	for i, row := range rows {
		if row.Get("position").Int() != int64(first+i) || !row.Get("heading").Exists() || !row.Get("sentences").Exists() {
			t.Fatalf("row %d = %s, want a whole row at position %d", i, row.Raw, first+i)
		}
	}
}

// tune returns the pad that makes measure(pad) equal target, assuming one more
// pad byte adds one measured byte. The tests assert the measured sizes, so a
// wrong assumption fails them.
func tune(target int, measure func(pad int) int) int {
	return target - measure(0)
}

// A page whose text copy is exactly one byte below, at and one byte above the
// 20,480 byte limit. Below and at the limit every row is returned and
// next_index_start is absent. One byte above, the last row moves to the next
// page, and that page names it.
func TestTextLimitAtJustUnderAndJustOver(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			const sections = 40
			h := protocolHost(t, protocol.modern, isolated(t), nil)
			build := func(pad int) string {
				// Short base headings leave slack, so the unpadded Document fits
				// on one page on every OS. The pad then closes the gap exactly.
				headings := longHeadings(sections, 200)
				headings[sections-1] += strings.Repeat("y", pad)
				return sectionsText(headings)
			}
			pad := tune(textLimit-1, func(pad int) int {
				_, text := rawSizes(callIndex(t, h, protocol.modern, build(pad), nil))
				return text
			})
			for _, tc := range []struct {
				delta     int
				wantText  int
				wantRows  int
				wantNext  bool
				wantTrail int
			}{
				{0, textLimit - 1, sections, false, 0},
				{1, textLimit, sections, false, 0},
				{2, 0, sections - 1, true, 0}, // 20,481 bytes do not fit
			} {
				line := callIndex(t, h, protocol.modern, build(pad+tc.delta), nil)
				requireWithinLimits(t, line)
				if gjson.Get(line, "result.isError").Bool() {
					t.Fatalf("delta %d: %.300s", tc.delta, line)
				}
				_, text := rawSizes(line)
				if tc.wantText != 0 && text != tc.wantText {
					t.Errorf("delta %d: text bytes = %d, want exactly %d", tc.delta, text, tc.wantText)
				}
				requireRows(t, line, 0, tc.wantRows)
				next := gjson.Get(line, "result.structuredContent.next_index_start")
				if next.Exists() != tc.wantNext || (tc.wantNext && next.Int() != int64(sections-1)) {
					t.Errorf("delta %d: next_index_start = %s, want present=%v at %d", tc.delta, next.Raw, tc.wantNext, sections-1)
				}
				if got := gjson.Get(line, "result.structuredContent.section_count").Int(); got != sections {
					t.Errorf("delta %d: section_count = %d, want %d", tc.delta, got, sections)
				}
			}
			// The moved row arrives alone on the next page, and the page ends the index.
			line := callIndex(t, h, protocol.modern, build(pad+2), intp(sections-1))
			requireWithinLimits(t, line)
			requireRows(t, line, sections-1, 1)
			if gjson.Get(line, "result.structuredContent.next_index_start").Exists() {
				t.Errorf("the last page names a next position: %.200s", line)
			}
		})
	}
}

// The encoded result is bounded on its own. Test-only metadata raises the wire
// bytes without touching the text, so the 65,536 byte limit is crossed alone.
func TestResultLimitAtJustUnderAndJustOver(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			const sections = 6
			text := sectionsText(longHeadings(sections, 60))
			build := func(pad int) *host {
				return protocolHost(t, protocol.modern, isolated(t), func(cfg *mcpserver.Config) {
					cfg.ResultMeta = map[string]any{"padding": strings.Repeat("m", pad)}
				})
			}
			pad := tune(resultLimit-1, func(pad int) int {
				result, _ := rawSizes(callIndex(t, build(pad), protocol.modern, text, nil))
				return result
			})
			for _, tc := range []struct {
				delta      int
				wantResult int
				wantRows   int
				wantNext   bool
			}{
				{0, resultLimit - 1, sections, false},
				{1, resultLimit, sections, false},
				{2, 0, sections - 1, true}, // 65,537 bytes do not fit
			} {
				line := callIndex(t, build(pad+tc.delta), protocol.modern, text, nil)
				requireWithinLimits(t, line)
				result, textBytes := rawSizes(line)
				if tc.wantResult != 0 && result != tc.wantResult {
					t.Errorf("delta %d: result bytes = %d, want exactly %d", tc.delta, result, tc.wantResult)
				}
				if textBytes > textLimit/2 {
					t.Errorf("delta %d: the text copy is %d bytes, so the text limit is not what is tested", tc.delta, textBytes)
				}
				requireRows(t, line, 0, tc.wantRows)
				if next := gjson.Get(line, "result.structuredContent.next_index_start"); next.Exists() != tc.wantNext {
					t.Errorf("delta %d: next_index_start = %s, want present=%v", tc.delta, next.Raw, tc.wantNext)
				}
			}
		})
	}
}

// Escapes count at their encoded size: quotes, backslashes, control characters,
// markup characters and multibyte text appear in both copies, and the text copy
// is escaped again by the outer encoder.
func TestEscapesAndMultibyteTextCountAtTheirEncodedSize(t *testing.T) {
	for _, protocol := range protocols {
		for _, tc := range []struct {
			unit    string
			repeats int
		}{{`"`, 150}, {"é", 150}, {"<&>", 17}, {"日本", 50}} {
			unit, repeats := tc.unit, tc.repeats
			t.Run(protocol.name+"/"+unit, func(t *testing.T) {
				const sections = 12
				h := protocolHost(t, protocol.modern, isolated(t), nil)
				build := func(pad int) string {
					headings := longHeadings(sections, 700)
					for i := range headings {
						headings[i] += strings.Repeat(unit, repeats)
					}
					headings[sections-1] += strings.Repeat("y", pad)
					return sectionsText(headings)
				}
				pad := tune(textLimit, func(pad int) int {
					line := callIndex(t, h, protocol.modern, build(pad), nil)
					requireWithinLimits(t, line)
					_, text := rawSizes(line)
					return text
				})
				if pad < 0 {
					t.Fatalf("the base document is already over the limit; shrink it")
				}
				for delta, want := range map[int]int{0: textLimit, 1: 0} {
					line := callIndex(t, h, protocol.modern, build(pad+delta), nil)
					requireWithinLimits(t, line)
					if gjson.Get(line, "result.isError").Bool() {
						t.Fatalf("%.300s", line)
					}
					if _, text := rawSizes(line); want != 0 && text != want {
						t.Errorf("text bytes = %d, want exactly %d", text, want)
					}
					wantRows := sections
					if delta == 1 {
						wantRows = sections - 1
					}
					requireRows(t, line, 0, wantRows)
					// Both copies carry the same headings, however escaped.
					var structured, decoded any
					if err := json.Unmarshal([]byte(gjson.Get(line, "result.structuredContent").Raw), &structured); err != nil {
						t.Fatal(err)
					}
					if err := json.Unmarshal([]byte(gjson.Get(line, "result.content.0.text").String()), &decoded); err != nil {
						t.Fatalf("the text copy is not JSON: %v", err)
					}
					a, _ := json.Marshal(structured)
					b, _ := json.Marshal(decoded)
					if string(a) != string(b) {
						t.Errorf("the two copies differ")
					}
				}
			})
		}
	}
}

// Walking the pages from zero by next_index_start returns every row exactly
// once, in order. Each raw page is within both limits. Rankings and the
// Document metrics repeat on every page unchanged.
func TestPagingWalksEveryRowOnceInOrder(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			const sections = 150
			headings := longHeadings(sections, 300)
			text := sectionsText(headings)
			h := protocolHost(t, protocol.modern, isolated(t), nil)
			start, pages := 0, 0
			var document string
			next := 0
			for next >= 0 && pages < 20 {
				pages++
				line := callIndex(t, h, protocol.modern, text, intp(start))
				requireWithinLimits(t, line)
				if gjson.Get(line, "result.isError").Bool() {
					t.Fatalf("page %d: %.300s", pages, line)
				}
				positions := rowPositions(t, line)
				if len(positions) == 0 {
					t.Fatalf("page %d holds no rows", pages)
				}
				for i, position := range positions {
					if position != next+i {
						t.Fatalf("page %d row %d is position %d, want %d", pages, i, position, next+i)
					}
					if got := gjson.Get(line, fmt.Sprintf("result.structuredContent.sections.%d.heading", i)).String(); got != headings[position] {
						t.Fatalf("heading of %d = %q", position, got)
					}
				}
				if got := gjson.Get(line, "result.structuredContent.section_count").Int(); got != sections {
					t.Fatalf("section_count = %d, want %d", got, sections)
				}
				if got := gjson.Get(line, "result.structuredContent.document").Raw; document == "" {
					document = got
				} else if got != document {
					t.Fatalf("the Document metrics changed on page %d", pages)
				}
				following := gjson.Get(line, "result.structuredContent.next_index_start")
				next += len(positions)
				if next == sections {
					if following.Exists() {
						t.Fatalf("the last page names next_index_start %s", following.Raw)
					}
					next = -1
					continue
				}
				if !following.Exists() || following.Int() != int64(next) {
					t.Fatalf("page %d next_index_start = %s, want %d", pages, following.Raw, next)
				}
				start = int(following.Int())
			}
			if next != -1 || pages < 3 {
				t.Fatalf("walked %d pages and stopped at %d; want a complete walk over at least 3 pages", pages, next)
			}
		})
	}
}

// An omitted index_start is zero.
func TestOmittedIndexStartIsZero(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	text := sectionsText(longHeadings(150, 300))
	omitted := callIndex(t, h, true, text, nil)
	zero := callIndex(t, h, true, text, intp(0))
	if a, b := gjson.Get(omitted, "result").Raw, gjson.Get(zero, "result").Raw; a != b {
		t.Errorf("omitted and zero differ:\n%.300s\n%.300s", a, b)
	}
}

// A position outside the index is a tool error with a hint to restart at zero.
func TestIndexStartOutsideTheIndexIsAnError(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	text := sectionsText(longHeadings(5, 20))
	for _, start := range []int{-1, 5, 6, 1 << 40} {
		line := callIndex(t, h, true, text, intp(start))
		requireDenied(t, line, fmt.Sprintf("index_start %d is outside the Section index", start), "Restart with index_start 0")
		requireWithinLimits(t, line)
	}
	if line := callIndex(t, h, true, text, intp(4)); gjson.Get(line, "result.isError").Bool() {
		t.Errorf("the last position is valid: %.300s", line)
	}
	// A fraction is not a position at all.
	args := `{"name":"measure_document","arguments":{"text":"One two.","index_start":1.5}}`
	if line := h.call("tools/call", args, true); !gjson.Get(line, "result.isError").Bool() {
		t.Errorf("a fractional index_start was accepted: %.300s", line)
	}
}

// When no row fits, the call fails with a bounded hint that names the position.
func TestARowThatCannotFitIsASizeError(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	headings := longHeadings(4, 30)
	headings[2] = longHeadings(3, 25000)[2]
	text := sectionsText(headings)
	line := callIndex(t, h, true, text, intp(2))
	requireDenied(t, line, "row at position 2 is too large", "shorter heading", "smaller excerpt")
	requireWithinLimits(t, line)
	// A page that stops short of the large row still works.
	page := callIndex(t, h, true, text, nil)
	requireWithinLimits(t, page)
	requireRows(t, page, 0, 2)
	if got := gjson.Get(page, "result.structuredContent.next_index_start").Int(); got != 2 {
		t.Errorf("next_index_start = %d, want 2", got)
	}
}

// The page's own structure matches the output schema the server advertises.
func TestPageMatchesTheAdvertisedOutputSchema(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	tool := gjson.Get(h.call("tools/list", `{}`, true), `result.tools.#(name=="measure_document")`)
	var schema jsonschema.Schema
	if err := json.Unmarshal([]byte(tool.Get("outputSchema").Raw), &schema); err != nil {
		t.Fatal(err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := tool.Get("outputSchema.properties.next_index_start.type").String(); got != "integer" {
		t.Errorf("next_index_start type = %q, want integer", got)
	}
	if got := tool.Get("inputSchema.properties.index_start.type").String(); got != "integer" {
		t.Errorf("index_start type = %q, want integer", got)
	}
	for _, start := range []*int{nil, intp(60)} {
		line := callIndex(t, h, true, sectionsText(longHeadings(150, 300)), start)
		var instance any
		if err := json.Unmarshal([]byte(gjson.Get(line, "result.structuredContent").Raw), &instance); err != nil {
			t.Fatal(err)
		}
		if err := resolved.Validate(instance); err != nil {
			t.Errorf("the page does not match the output schema: %v", err)
		}
	}
}

// writePreferences writes User Preferences into the isolated settings folder.
func writePreferences(t *testing.T, vars map[string]string, text string) {
	t.Helper()
	dir := filepath.Join(vars["XDG_CONFIG_HOME"], "sesame-street-reader")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cogload-preferences.toml"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// rankedDoc has 150 Sections of three words, except three with long sentences
// at positions 10, 77 and 140.
func rankedDoc() string {
	var b strings.Builder
	for i := 0; i < 150; i++ {
		body := "a b c."
		switch i {
		case 10:
			body = strings.TrimSpace(strings.Repeat("w ", 19)) + " w."
		case 77:
			body = strings.TrimSpace(strings.Repeat("w ", 29)) + " w."
		case 140:
			body = strings.TrimSpace(strings.Repeat("w ", 39)) + " w."
		}
		fmt.Fprintf(&b, "# S%04d%s\n\n%s\n\n", i, strings.Repeat("x", 250), body)
	}
	return b.String()
}

// rankedEntries gathers the mean_sentence_length entries of every page of a walk.
func rankedEntries(t *testing.T, h *host, text string) (entries map[int]gjson.Result, rule string) {
	t.Helper()
	entries = map[int]gjson.Result{}
	start := 0
	for start >= 0 {
		line := callIndex(t, h, true, text, intp(start))
		requireWithinLimits(t, line)
		for _, row := range gjson.Get(line, "result.structuredContent.sections").Array() {
			for _, entry := range row.Get("ranked").Array() {
				if entry.Get("metric").String() == "mean_sentence_length" {
					entries[int(row.Get("position").Int())] = entry
				}
			}
		}
		rule = gjson.Get(line, "result.structuredContent.ranking_rule").String()
		if next := gjson.Get(line, "result.structuredContent.next_index_start"); next.Exists() {
			start = int(next.Int())
		} else {
			start = -1
		}
	}
	return entries, rule
}

// Ranking follows the target rule across every page, and the result states it.
func TestRankingCoversTheWholeDocumentAcrossPages(t *testing.T) {
	text := rankedDoc()
	cases := []struct {
		name   string
		target string             // empty: no Target Value
		want   map[int][3]float64 // position -> value, target, diff; target 0 means none
	}{
		{"no Target Value ranks by raw value", "", map[int][3]float64{140: {40, 0, 0}, 77: {30, 0, 0}, 10: {20, 0, 0}}},
		{"a Target Value ranks by absolute difference with positive differences", "10", map[int][3]float64{140: {40, 10, 30}, 77: {30, 10, 20}, 10: {20, 10, 10}}},
		{"a Target Value shows negative signed differences", "25", map[int][3]float64{0: {3, 25, -22}, 1: {3, 25, -22}, 2: {3, 25, -22}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vars := isolated(t)
			if tc.target != "" {
				writePreferences(t, vars, "[targets]\nmean_sentence_length = "+tc.target+"\n")
			}
			h := protocolHost(t, true, vars, nil)
			entries, rule := rankedEntries(t, h, text)
			if len(entries) != len(tc.want) {
				t.Fatalf("ranked %d Sections, want %d: %v", len(entries), len(tc.want), entries)
			}
			for position, want := range tc.want {
				entry, ok := entries[position]
				if !ok {
					t.Errorf("Section %d is not ranked", position)
					continue
				}
				if entry.Get("value").Float() != want[0] {
					t.Errorf("Section %d value = %v, want %v", position, entry.Get("value").Float(), want[0])
				}
				if tc.target == "" {
					if entry.Get("rank_by").String() != "raw_value" || entry.Get("diff").Exists() || entry.Get("target").Exists() {
						t.Errorf("Section %d entry = %s, want a raw value only", position, entry.Raw)
					}
					continue
				}
				if entry.Get("rank_by").String() != "target_difference" || entry.Get("target").Float() != want[1] || entry.Get("diff").Float() != want[2] {
					t.Errorf("Section %d entry = %s, want target %v and diff %v", position, entry.Raw, want[1], want[2])
				}
			}
			for _, phrase := range []string{"absolute difference", "signed difference", "raw value", "no pass or fail"} {
				if !strings.Contains(rule, phrase) {
					t.Errorf("ranking_rule %q does not state %q", rule, phrase)
				}
			}
		})
	}
}

// A heading or path an error would echo cannot make the error unbounded. The
// SDK rejects these arguments before the handler runs: zero measurements start.
func TestOversizedPreHandlerErrorsAreBoundedAndStayJSON(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			var measured atomic.Int32
			tune := func(cfg *mcpserver.Config) {
				cfg.Measure = func(context.Context, measure.Options, measure.Input) (measure.Result, error) {
					measured.Add(1)
					return measure.Result{}, errors.New("measurement is not under test")
				}
			}
			h := protocolHost(t, protocol.modern, isolated(t), tune)
			unknown := func(width int) string {
				return fmt.Sprintf(`{"name":"measure_document","arguments":{"path":"doc.md",%q:1}}`, strings.Repeat("k", width))
			}
			small := h.call("tools/call", unknown(10), protocol.modern)
			if !gjson.Get(small, "result.isError").Bool() || !strings.Contains(gjson.Get(small, "result.content.0.text").String(), strings.Repeat("k", 10)) {
				t.Fatalf("a short rejected argument keeps its diagnostic: %.300s", small)
			}
			_, baseText := rawSizes(small)
			// width bytes of name add width bytes of diagnostic.
			atLimit := textLimit - baseText + 10
			for _, tc := range []struct {
				name     string
				width    int
				replaced bool
			}{{"just under", atLimit - 1, false}, {"at the limit", atLimit, false}, {"just over", atLimit + 1, true}, {"far over", 1 << 20, true}} {
				line := h.call("tools/call", unknown(tc.width), protocol.modern)
				requireWithinLimits(t, line)
				if !gjson.Get(line, "result.isError").Bool() {
					t.Fatalf("%s: %.200s", tc.name, line)
				}
				text := gjson.Get(line, "result.content.0.text").String()
				if got := strings.Contains(text, "kkkk"); got == tc.replaced {
					t.Errorf("%s: diagnostic kept = %v, want %v", tc.name, got, !tc.replaced)
				}
				if tc.replaced && strings.Contains(text, "unexpected additional") {
					t.Errorf("%s: the replacement echoes the diagnostic: %.200s", tc.name, text)
				}
				if !tc.replaced {
					if _, got := rawSizes(line); tc.name == "at the limit" && got != textLimit {
						t.Errorf("at the limit: text bytes = %d, want exactly %d", got, textLimit)
					}
				}
			}
			if got := measured.Load(); got != 0 {
				t.Errorf("a request rejected before the handler measured %d times", got)
			}
		})
	}
}

// The encoded size of an error is bounded on its own: test-only metadata makes
// the wire bytes the only thing near a limit. The replacement is rechecked.
func TestOversizedErrorResultByMetadataIsReplaced(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			build := func(pad int) *host {
				return protocolHost(t, protocol.modern, isolated(t), func(cfg *mcpserver.Config) {
					cfg.ResultMeta = map[string]any{"padding": strings.Repeat("m", pad)}
				})
			}
			call := func(h *host) string {
				return h.call("tools/call", `{"name":"measure_document","arguments":{}}`, protocol.modern)
			}
			pad := tune(resultLimit-1, func(pad int) int { result, _ := rawSizes(call(build(pad))); return result })
			for _, tc := range []struct {
				delta    int
				result   int
				replaced bool
			}{{0, resultLimit - 1, false}, {1, resultLimit, false}, {2, 0, true}} {
				line := call(build(pad + tc.delta))
				requireWithinLimits(t, line)
				result, _ := rawSizes(line)
				if tc.result != 0 && result != tc.result {
					t.Errorf("delta %d: result bytes = %d, want exactly %d", tc.delta, result, tc.result)
				}
				text := gjson.Get(line, "result.content.0.text").String()
				if got := strings.Contains(text, "neither path nor text"); got == tc.replaced {
					t.Errorf("delta %d: original diagnostic kept = %v, want %v (%.200s)", tc.delta, got, !tc.replaced, text)
				}
				if !gjson.Get(line, "result.isError").Bool() {
					t.Errorf("delta %d: the result is not an error", tc.delta)
				}
			}
		})
	}
}

// An unknown tool name is echoed by the SDK as a JSON-RPC error. A long name
// cannot make a long error, and the error code survives.
func TestUnknownToolErrorIsBounded(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	short := h.call("tools/call", `{"name":"nope","arguments":{}}`, true)
	if got := gjson.Get(short, "error.message").String(); !strings.Contains(got, `unknown tool "nope"`) {
		t.Errorf("short unknown tool message = %q", got)
	}
	long := h.call("tools/call", fmt.Sprintf(`{"name":%q,"arguments":{}}`, strings.Repeat("n", 1<<20)), true)
	if !gjson.Valid(long) || len(long) > 2048 {
		t.Fatalf("the error is %d bytes", len(long))
	}
	if got, want := gjson.Get(long, "error.code").Int(), gjson.Get(short, "error.code").Int(); got != want {
		t.Errorf("error code = %d, want %d", got, want)
	}
	if strings.Contains(long, "nnnn") {
		t.Errorf("the error echoes the name: %.200s", long)
	}
}

// A heading with quotes, markup characters and multibyte text comes back whole.
func TestRowHeadingsStayWholeUnderEscaping(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	line := callIndex(t, h, true, "# Quotes \"and\" < & > é\n\nOne two.\n", nil)
	if got := gjson.Get(line, "result.structuredContent.sections.0.heading").String(); got != `Quotes "and" < & > é` {
		t.Errorf("heading = %q", got)
	}
}
