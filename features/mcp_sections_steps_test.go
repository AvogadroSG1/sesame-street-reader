package features

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"
)

func registerMCPSectionSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^the Sections returned equal the Sections of the output of "([^"]*)" at positions (\[[0-9, ]*\])$`, func(command, positions string) error {
		return w.sectionsEqualCLI(command, positions, false)
	})
	sc.Step(`^the Sections returned equal the Sections of the output of "([^"]*)" at positions (\[[0-9, ]*\]) with Sentence text$`, func(command, positions string) error {
		return w.sectionsEqualCLI(command, positions, true)
	})
	sc.Step(`^the raw result holds no Sentence text of the output of "([^"]*)"$`, w.rawResultHoldsNoSentenceText)
	sc.Step(`^the host measures the Sections (\[[^\]]*\]) of the long Document "([^"]*)"$`, w.hostMeasuresSectionsOfLong)
	sc.Step(`^the result is a partial result of the requested Sections$`, w.resultIsPartial)
	sc.Step(`^the result is a complete result of the requested Sections$`, w.resultIsComplete)
	sc.Step(`^the omitted positions continue the request after the shown Sections$`, w.omittedPositionsContinue)
	sc.Step(`^a Document "([^"]*)" of (\d+) Sections all headed "([^"]*)"$`, w.aDocumentOfRepeatedHeadings)
}

// requestedPositions parses a JSON list of positions.
func requestedPositions(list string) ([]int, error) {
	var positions []int
	if err := json.Unmarshal([]byte(list), &positions); err != nil {
		return nil, fmt.Errorf("positions %q: %w", list, err)
	}
	return positions, nil
}

// withoutText removes every "text" key, which is where Sentence text lives.
func withoutText(node any) any {
	switch value := node.(type) {
	case map[string]any:
		delete(value, "text")
		for key, child := range value {
			value[key] = withoutText(child)
		}
	case []any:
		for i, child := range value {
			value[i] = withoutText(child)
		}
	}
	return node
}

func decodeJSON(raw string) (any, error) {
	var value any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return nil, fmt.Errorf("not JSON (%v): %.200s", err, raw)
	}
	return value, nil
}

// sectionsEqualCLI runs the CLI on the same input and settings and compares the
// Sections the tool returned with the CLI's "sections" and "blocks" at the
// positions the host requested, value for value. The CLI JSON is the
// independent source.
func (w *world) sectionsEqualCLI(command, positionList string, withText bool) error {
	positions, err := requestedPositions(positionList)
	if err != nil {
		return err
	}
	tool := w.stdout
	if err := w.iRun(command); err != nil {
		return err
	}
	cli := w.stdout
	w.stdout = tool
	if w.exitCode != 0 || !gjson.Valid(cli) {
		return fmt.Errorf("%s exited %d:\n%.300s\n%s", command, w.exitCode, cli, w.stderr)
	}
	returned := gjson.Get(tool, "result.structuredContent.sections").Array()
	if len(returned) != len(positions) {
		return fmt.Errorf("the tool returned %d Sections, want %d: %.300s", len(returned), len(positions), tool)
	}
	cliSections := gjson.Get(cli, "sections").Array()
	if got := gjson.Get(tool, "result.structuredContent.section_count").Int(); got != int64(len(cliSections)) {
		return fmt.Errorf("section_count = %d, the CLI has %d Sections", got, len(cliSections))
	}
	normalize := func(raw string) (any, error) {
		value, err := decodeJSON(raw)
		if err != nil || withText {
			return value, err
		}
		return withoutText(value), nil
	}
	for i, position := range positions {
		got := returned[i]
		if got.Get("position").Int() != int64(position) {
			return fmt.Errorf("Section %d has position %d, want %d", i, got.Get("position").Int(), position)
		}
		want, err := normalize(cliSections[position].Raw)
		if err != nil {
			return err
		}
		have, err := normalize(got.Get("section").Raw)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(want, have) {
			return fmt.Errorf("Section at position %d differs\n tool: %s\n  cli: %s", position, got.Get("section").Raw, cliSections[position].Raw)
		}
		var wantBlocks []any
		for _, block := range gjson.Get(cli, "blocks").Array() {
			if block.Get("section").Int() != int64(position) {
				continue
			}
			value, err := normalize(block.Raw)
			if err != nil {
				return err
			}
			wantBlocks = append(wantBlocks, value)
		}
		var haveBlocks []any
		for _, block := range got.Get("blocks").Array() {
			value, err := normalize(block.Raw)
			if err != nil {
				return err
			}
			haveBlocks = append(haveBlocks, value)
		}
		if len(wantBlocks) == 0 {
			return fmt.Errorf("the CLI has no Prose Blocks in Section %d; the scenario proves nothing", position)
		}
		if !reflect.DeepEqual(wantBlocks, haveBlocks) {
			return fmt.Errorf("Prose Blocks of position %d differ\n tool: %s\n  cli: %v", position, got.Get("blocks").Raw, wantBlocks)
		}
	}
	if withText {
		if !strings.Contains(tool, `"text"`) {
			return errors.New("include_text was set but the result holds no Sentence text")
		}
	}
	return nil
}

// rawResultHoldsNoSentenceText checks the raw response line against every
// Sentence text the CLI reports.
func (w *world) rawResultHoldsNoSentenceText(command string) error {
	tool := w.stdout
	if err := w.iRun(command); err != nil {
		return err
	}
	cli := w.stdout
	w.stdout = tool
	var checked int
	for _, block := range gjson.Get(cli, "blocks").Array() {
		for _, sentence := range block.Get("sentences").Array() {
			text := sentence.Get("text").String()
			if text == "" {
				continue
			}
			checked++
			if strings.Contains(tool, text) {
				return fmt.Errorf("the raw result holds the Sentence text %q", text)
			}
		}
	}
	if checked == 0 {
		return errors.New("the CLI reported no Sentence text; the scenario proves nothing")
	}
	return nil
}

func (w *world) hostMeasuresSectionsOfLong(list, name string) error {
	positions, err := requestedPositions(list)
	if err != nil {
		return err
	}
	w.mcpRequested = positions
	return w.callTool("measure_sections", map[string]any{"path": name, "sections": positions})
}

func (w *world) callTool(name string, arguments map[string]any) error {
	encoded, err := json.Marshal(arguments)
	if err != nil {
		return err
	}
	_, err = w.call("tools/call", fmt.Sprintf(`{"name":%q,"arguments":%s}`, name, encoded))
	return err
}

var summaryPattern = regexp.MustCompile(`^showing (\d+) of (\d+) Sections$`)

func (w *world) shownAndOmitted() (shown []int64, omitted []int64, err error) {
	if gjson.Get(w.stdout, "result.isError").Bool() {
		return nil, nil, fmt.Errorf("the result is an error: %.300s", w.stdout)
	}
	for _, s := range gjson.Get(w.stdout, "result.structuredContent.sections").Array() {
		shown = append(shown, s.Get("position").Int())
	}
	for _, o := range gjson.Get(w.stdout, "result.structuredContent.omitted_positions").Array() {
		omitted = append(omitted, o.Int())
	}
	return shown, omitted, nil
}

func (w *world) resultIsPartial() error {
	if err := w.rawResultWithinLimits(); err != nil {
		return err
	}
	shown, omitted, err := w.shownAndOmitted()
	if err != nil {
		return err
	}
	summary := gjson.Get(w.stdout, "result.structuredContent.summary").String()
	match := summaryPattern.FindStringSubmatch(summary)
	if match == nil {
		return fmt.Errorf("summary = %q, want %q", summary, "showing N of M Sections")
	}
	want := fmt.Sprintf("showing %d of %d Sections", len(shown), len(w.mcpRequested))
	if summary != want || len(shown) == 0 || len(omitted) == 0 || len(shown)+len(omitted) != len(w.mcpRequested) {
		return fmt.Errorf("shown %d, omitted %d, requested %d, summary %q, want %q", len(shown), len(omitted), len(w.mcpRequested), summary, want)
	}
	return nil
}

func (w *world) resultIsComplete() error {
	if err := w.rawResultWithinLimits(); err != nil {
		return err
	}
	shown, omitted, err := w.shownAndOmitted()
	if err != nil {
		return err
	}
	if len(shown) != len(w.mcpRequested) || len(omitted) != 0 || gjson.Get(w.stdout, "result.structuredContent.summary").Exists() {
		return fmt.Errorf("shown %d of %d requested, omitted %d: %.200s", len(shown), len(w.mcpRequested), len(omitted), w.stdout)
	}
	return nil
}

// omittedPositionsContinue checks the shown Sections are the requested prefix,
// in order and with repeats, and the omitted positions are the rest.
func (w *world) omittedPositionsContinue() error {
	shown, omitted, err := w.shownAndOmitted()
	if err != nil {
		return err
	}
	for i, position := range shown {
		if position != int64(w.mcpRequested[i]) {
			return fmt.Errorf("shown[%d] = %d, requested %d", i, position, w.mcpRequested[i])
		}
	}
	for i, position := range omitted {
		if want := w.mcpRequested[len(shown)+i]; position != int64(want) {
			return fmt.Errorf("omitted[%d] = %d, want %d", i, position, want)
		}
	}
	return nil
}

func (w *world) aDocumentOfRepeatedHeadings(name string, count int, heading string) error {
	var b strings.Builder
	for i := 0; i < count; i++ {
		fmt.Fprintf(&b, "# %s\n\nx.\n\n", heading)
	}
	return write(filepath.Join(w.work, name), b.String())
}
