package features

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"
)

// The limits of decision 18, typed here from the decision document and never
// read from the server. Both are inclusive.
const (
	mcpResultLimit = 65536 // UTF-8 bytes of the JSON `result` value
	mcpTextLimit   = 20480 // UTF-8 bytes of the decoded text block
)

func registerMCPPagingSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^a long Document "([^"]*)" of (\d+) Sections with headings of (\d+) bytes$`, w.aLongDocument)
	sc.Step(`^the host measures the path "([^"]*)" from index (-?\d+)$`, w.hostMeasuresPathFrom)
	sc.Step(`^the host measures inline text whose whole index text would be exactly (\d+) bytes$`, w.hostMeasuresTextOfSize)
	sc.Step(`^the host calls measure_document with an argument whose name is (\d+) bytes long$`, w.hostCallsWithLongArgumentName)
	sc.Step(`^the raw result is within both limits$`, w.rawResultWithinLimits)
	sc.Step(`^the raw result text is exactly (\d+) bytes$`, w.rawTextIs)
	sc.Step(`^the page holds (\d+) whole rows from position (\d+)$`, w.pageHoldsRows)
	sc.Step(`^the page continues at position (\d+)$`, w.pageContinuesAt)
	sc.Step(`^the page is the last page$`, func() error { return w.jsonAbsent("result.structuredContent.next_index_start") })
	sc.Step(`^the tool result text does not contain "([^"]*)"$`, w.toolResultTextLacks)
	sc.Step(`^the host walks every page of "([^"]*)" and the rows equal the output of "([^"]*)"$`, w.hostWalksAndComparesToCLI)
	sc.Step(`^the ranking for "([^"]*)" follows the CLI values$`, w.rankingFollowsCLI)
}

// longDocumentText has a Section per heading width. Sections 10, 77 and 140
// hold sentences of 20, 30 and 40 words, so they have the largest mean
// sentence length. Every other Section holds three words.
func longDocumentText(sections, width, pad int) string {
	var b strings.Builder
	for i := 0; i < sections; i++ {
		prefix := fmt.Sprintf("S%04d", i)
		heading := prefix + strings.Repeat("x", width-len(prefix))
		if i == sections-1 {
			heading += strings.Repeat("y", pad)
		}
		body := "a b c."
		switch i {
		case 10:
			body = strings.Repeat("w ", 19) + "w."
		case 77:
			body = strings.Repeat("w ", 29) + "w."
		case 140:
			body = strings.Repeat("w ", 39) + "w."
		}
		fmt.Fprintf(&b, "# %s\n\n%s\n\n", heading, body)
	}
	return b.String()
}

func (w *world) aLongDocument(name string, sections, width int) error {
	path := filepath.Join(w.work, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(longDocumentText(sections, width, 0)), 0o644)
}

func (w *world) hostMeasuresPathFrom(template string, start int) error {
	return w.callMeasure(map[string]any{"path": filepath.FromSlash(w.expand(template)), "index_start": start})
}

// rawSizes returns the two counts of decision 18 for a response line: the bytes
// of the JSON `result` value and of the decoded text block.
func rawResultSizes(line string) (result, text int) {
	return len(gjson.Get(line, "result").Raw), len(gjson.Get(line, "result.content.0.text").String())
}

// hostMeasuresTextOfSize builds inline text whose complete index would make a
// text copy of exactly size bytes, by measuring a first call and padding the
// last heading by the difference. Each Section adds one byte per pad byte, so
// the calibration reads the raw response and trusts no server count. The call
// that follows is the scenario's response.
func (w *world) hostMeasuresTextOfSize(size int) error {
	const sections, width = 40, 380
	if err := w.callMeasure(map[string]any{"text": longDocumentText(sections, width, 0)}); err != nil {
		return err
	}
	if gjson.Get(w.stdout, "result.structuredContent.next_index_start").Exists() || gjson.Get(w.stdout, "result.isError").Bool() {
		return fmt.Errorf("the calibration Document does not fit one page:\n%.300s", w.stdout)
	}
	_, base := rawResultSizes(w.stdout)
	pad := size - base
	if pad < 0 {
		return fmt.Errorf("the calibration Document already has %d text bytes, over %d", base, size)
	}
	return w.callMeasure(map[string]any{"text": longDocumentText(sections, width, pad)})
}

func (w *world) hostCallsWithLongArgumentName(width int) error {
	arguments := fmt.Sprintf(`{"text":"One two three.",%q:1}`, strings.Repeat("k", width))
	_, err := w.call("tools/call", fmt.Sprintf(`{"name":"measure_document","arguments":%s}`, arguments))
	return err
}

func (w *world) rawResultWithinLimits() error {
	if !gjson.Valid(w.stdout) {
		return fmt.Errorf("the response is not valid JSON: %.200s", w.stdout)
	}
	result, text := rawResultSizes(w.stdout)
	if result > mcpResultLimit || text > mcpTextLimit {
		return fmt.Errorf("the raw result is %d bytes (limit %d) with %d text bytes (limit %d)", result, mcpResultLimit, text, mcpTextLimit)
	}
	return nil
}

func (w *world) rawTextIs(want int) error {
	if _, text := rawResultSizes(w.stdout); text != want {
		return fmt.Errorf("the raw text block is %d bytes, want exactly %d", text, want)
	}
	return nil
}

func (w *world) pageHoldsRows(count, first int) error {
	rows := gjson.Get(w.stdout, "result.structuredContent.sections").Array()
	if len(rows) != count {
		return fmt.Errorf("the page holds %d rows, want %d", len(rows), count)
	}
	for i, row := range rows {
		if row.Get("position").Int() != int64(first+i) || row.Get("heading").Type != gjson.String || !row.Get("sentences").Exists() {
			return fmt.Errorf("row %d = %s, want a whole row at position %d", i, row.Raw, first+i)
		}
	}
	return nil
}

func (w *world) pageContinuesAt(want int) error {
	got := gjson.Get(w.stdout, "result.structuredContent.next_index_start")
	if !got.Exists() || got.Int() != int64(want) {
		return fmt.Errorf("next_index_start = %s, want %d", got.Raw, want)
	}
	return nil
}

func (w *world) toolResultTextLacks(unwanted string) error {
	if text := gjson.Get(w.stdout, "result.content.0.text").String(); strings.Contains(text, unwanted) {
		return fmt.Errorf("the tool result text contains %q: %.200s", unwanted, text)
	}
	return nil
}

// walk reads every page of the Section index of path from position zero by
// following next_index_start. Each raw page must stay within both limits and
// hold whole rows that continue the previous page.
func (w *world) walk(path string) (pages []string, rows []gjson.Result, err error) {
	start := 0
	for {
		if len(pages) > 50 {
			return nil, nil, errors.New("the walk did not end after 50 pages")
		}
		if err := w.callMeasure(map[string]any{"path": path, "index_start": start}); err != nil {
			return nil, nil, err
		}
		if gjson.Get(w.stdout, "result.isError").Bool() {
			return nil, nil, fmt.Errorf("page %d is an error: %.300s", len(pages)+1, w.stdout)
		}
		if err := w.rawResultWithinLimits(); err != nil {
			return nil, nil, fmt.Errorf("page %d: %w", len(pages)+1, err)
		}
		page := gjson.Get(w.stdout, "result.structuredContent.sections").Array()
		if len(page) == 0 {
			return nil, nil, fmt.Errorf("page %d holds no rows", len(pages)+1)
		}
		for i, row := range page {
			if row.Get("position").Int() != int64(start+i) {
				return nil, nil, fmt.Errorf("page %d row %d is position %d, want %d", len(pages)+1, i, row.Get("position").Int(), start+i)
			}
		}
		pages = append(pages, w.stdout)
		rows = append(rows, page...)
		next := gjson.Get(w.stdout, "result.structuredContent.next_index_start")
		if !next.Exists() {
			return pages, rows, nil
		}
		if next.Int() != int64(start+len(page)) {
			return nil, nil, fmt.Errorf("page %d next_index_start = %d, want %d", len(pages), next.Int(), start+len(page))
		}
		start = int(next.Int())
	}
}

// hostWalksAndComparesToCLI checks that the pages together return every row of
// the CLI's Sections exactly once and in order, repeat the Document metrics on
// every page, and need at least three pages. The last page's response stays as
// the scenario's response; the walked pages are kept for the ranking check.
func (w *world) hostWalksAndComparesToCLI(path, command string) error {
	pages, rows, err := w.walk(path)
	if err != nil {
		return err
	}
	if len(pages) < 3 {
		return fmt.Errorf("the walk took %d pages, want at least 3", len(pages))
	}
	w.mcp.pages = pages
	tool := w.stdout
	if err := w.iRun(command); err != nil {
		return err
	}
	cli := w.stdout
	w.stdout = tool
	if w.exitCode != 0 || !gjson.Valid(cli) {
		return fmt.Errorf("%s exited %d:\n%.300s\n%s", command, w.exitCode, cli, w.stderr)
	}
	w.mcp.cli = cli
	sections := gjson.Get(cli, "sections").Array()
	if len(rows) != len(sections) {
		return fmt.Errorf("the pages hold %d rows, the CLI has %d Sections", len(rows), len(sections))
	}
	for i, section := range sections {
		if rows[i].Get("heading").String() != section.Get("title").String() || rows[i].Get("sentences").Int() != section.Get("sentences").Int() {
			return fmt.Errorf("row %d = %s, the CLI Section is %.200s", i, rows[i].Raw, section.Raw)
		}
	}
	var wantDocument, gotDocument any
	if err := json.Unmarshal([]byte(gjson.Get(cli, "document").Raw), &wantDocument); err != nil {
		return err
	}
	for i, page := range pages {
		if got := gjson.Get(page, "result.structuredContent.section_count").Int(); got != int64(len(sections)) {
			return fmt.Errorf("page %d section_count = %d, want %d", i+1, got, len(sections))
		}
		if err := json.Unmarshal([]byte(gjson.Get(page, "result.structuredContent.document").Raw), &gotDocument); err != nil {
			return err
		}
		a, _ := json.Marshal(wantDocument)
		b, _ := json.Marshal(gotDocument)
		if string(a) != string(b) {
			return fmt.Errorf("page %d Document metrics differ from the CLI", i+1)
		}
	}
	return nil
}

// rankingFollowsCLI recomputes the top three Sections for a metric from the CLI
// JSON, the independent source, and compares them with the entries on all the
// pages: the same Sections, values, targets and signed differences, and the rule
// the entries state.
func (w *world) rankingFollowsCLI(metric string) error {
	if w.mcp == nil || w.mcp.cli == "" {
		return errors.New("walk the pages first")
	}
	type candidate struct {
		position     int
		value, key   float64
		target, diff float64
		hasTarget    bool
		rankBy       string
	}
	var all []candidate
	for i, section := range gjson.Get(w.mcp.cli, "sections").Array() {
		value := section.Get(metric)
		if !value.Exists() {
			continue
		}
		c := candidate{position: i, value: value.Float(), key: value.Float(), rankBy: "raw_value"}
		if diff := section.Get("targets." + metric + ".diff"); diff.Exists() {
			c.hasTarget, c.diff, c.target = true, diff.Float(), section.Get("targets."+metric+".target").Float()
			c.key, c.rankBy = math.Abs(c.diff), "target_difference"
		}
		all = append(all, c)
	}
	sort.SliceStable(all, func(a, b int) bool { return all[a].key > all[b].key })
	if len(all) > 3 {
		all = all[:3]
	}
	got := map[int]gjson.Result{}
	for _, page := range w.mcp.pages {
		for _, row := range gjson.Get(page, "result.structuredContent.sections").Array() {
			for _, entry := range row.Get("ranked").Array() {
				if entry.Get("metric").String() == metric {
					got[int(row.Get("position").Int())] = entry
				}
			}
		}
	}
	if len(got) != len(all) {
		return fmt.Errorf("%d Sections are ranked for %s, the CLI values rank %d", len(got), metric, len(all))
	}
	for _, want := range all {
		entry, ok := got[want.position]
		if !ok {
			return fmt.Errorf("Section %d should rank for %s", want.position, metric)
		}
		if entry.Get("value").Float() != want.value || entry.Get("rank_by").String() != want.rankBy {
			return fmt.Errorf("Section %d entry = %s, want value %v ranked by %s", want.position, entry.Raw, want.value, want.rankBy)
		}
		if want.hasTarget && (entry.Get("target").Float() != want.target || entry.Get("diff").Float() != want.diff) {
			return fmt.Errorf("Section %d entry = %s, want target %v and signed difference %v", want.position, entry.Raw, want.target, want.diff)
		}
		if !want.hasTarget && (entry.Get("target").Exists() || entry.Get("diff").Exists()) {
			return fmt.Errorf("Section %d entry = %s, want a raw value only", want.position, entry.Raw)
		}
	}
	rule := gjson.Get(w.mcp.pages[0], "result.structuredContent.ranking_rule").String()
	for _, phrase := range []string{"absolute difference", "signed difference", "raw value"} {
		if !strings.Contains(rule, phrase) {
			return fmt.Errorf("ranking_rule %q does not state %q", rule, phrase)
		}
	}
	return nil
}
