package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/codes"

	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
)

// Selector names one Section: a zero-based position or a heading.
type Selector struct {
	Position *int
	Heading  string
}

// UnmarshalJSON accepts a JSON integer or a JSON string and nothing else.
func (s *Selector) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '"' {
		s.Position = nil
		return json.Unmarshal(data, &s.Heading)
	}
	var position int
	if err := json.Unmarshal(data, &position); err != nil {
		return errors.New("a selector is a zero-based position or a heading string")
	}
	s.Position, s.Heading = &position, ""
	return nil
}

// MarshalJSON writes the selector as it was sent.
func (s Selector) MarshalJSON() ([]byte, error) {
	if s.Position != nil {
		return json.Marshal(*s.Position)
	}
	return json.Marshal(s.Heading)
}

// MeasureSectionsInput is the measure_sections request. The source fields follow
// measure_document. Sections are the ordered selectors.
type MeasureSectionsInput struct {
	Path        *string    `json:"path,omitempty"`
	Text        *string    `json:"text,omitempty"`
	Directory   *string    `json:"directory,omitempty"`
	Sections    []Selector `json:"sections"`
	IncludeText *bool      `json:"include_text,omitempty"`
}

// SectionDetail is one whole Section: the values `cogload --json` prints for
// it under "sections" and for its Prose Blocks under "blocks".
type SectionDetail struct {
	Position int               `json:"position"`
	Section  json.RawMessage   `json:"section"`
	Blocks   []json.RawMessage `json:"blocks"`
}

// MeasureSectionsResult is the measure_sections result.
type MeasureSectionsResult struct {
	// Setup is the install stage and the availability of each model.
	Setup *SetupBlock `json:"setup"`
	// SectionCount is the number of Sections in the Document.
	SectionCount int             `json:"section_count"`
	Sections     []SectionDetail `json:"sections"`
	// Summary and OmittedPositions appear only on a partial result.
	Summary          string           `json:"summary,omitempty"`
	OmittedPositions []int            `json:"omitted_positions,omitempty"`
	Notices          []string         `json:"notices,omitempty"`
	BoundaryNotices  *BoundaryNotices `json:"boundary_notices,omitempty"`
}

func (s *Server) addMeasureSections() {
	tool := &mcp.Tool{
		Name:         "measure_sections",
		Title:        measureSectionsTitle,
		Description:  MeasureSectionsDescription(s.mode),
		Annotations:  measureAnnotations(s.mode, measureSectionsTitle),
		InputSchema:  measureSectionsInputSchema(),
		OutputSchema: measureSectionsOutputSchema(),
	}
	mcp.AddTool[MeasureSectionsInput, any](s.mcp, tool, noteSize(s.measureSections))
}

func measureSectionsInputSchema() *jsonschema.Schema {
	text := fmt.Sprintf(`{
  "type": "object",
  "properties": {
    "path": {"type": "string", "description": %q},
    "text": {"type": "string", "description": %q},
    "directory": {"type": "string", "description": %q},
    "sections": {
      "type": "array",
      "description": %q,
      "items": {"anyOf": [{"type": "integer"}, {"type": "string"}]}
    },
    "include_text": {"type": "boolean", "description": %q}
  },
  "required": ["sections"],
  "additionalProperties": false
}`, pathDescription, textDescription, directoryDescription, sectionsDescription, includeTextDescription)
	var schema jsonschema.Schema
	if err := json.Unmarshal([]byte(text), &schema); err != nil {
		panic(fmt.Sprintf("measure_sections input schema: %v", err))
	}
	return &schema
}

func measureSectionsOutputSchema() *jsonschema.Schema {
	text := `{
  "type": "object",
  "properties": {
    "setup": ` + setupSchema + `,
    "section_count": {"type": "integer", "minimum": 0},
    "sections": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "position": {"type": "integer", "minimum": 0},
          "section": {"type": "object", "properties": {}},
          "blocks": {"type": "array", "items": {"type": "object", "properties": {}}}
        },
        "required": ["position", "section", "blocks"],
        "additionalProperties": false
      }
    },
    "summary": {"type": "string"},
    "omitted_positions": {"type": "array", "items": {"type": "integer", "minimum": 0}},
    "notices": {"type": "array", "items": {"type": "string"}},
    "boundary_notices": {
      "type": "object",
      "properties": {
        "preferences": {"type": "string"},
        "vocabulary": {"type": "string"}
      },
      "additionalProperties": false
    }
  },
  "required": ["setup", "section_count", "sections"],
  "additionalProperties": false
}`
	var schema jsonschema.Schema
	if err := json.Unmarshal([]byte(text), &schema); err != nil {
		panic(fmt.Sprintf("measure_sections output schema: %v", err))
	}
	return &schema
}

// measureSections re-measures the Document and returns the selected Sections. It
// keeps nothing between calls. A panic inside becomes a tool error.
func (s *Server) measureSections(ctx context.Context, req *mcp.CallToolRequest, in MeasureSectionsInput) (result *mcp.CallToolResult, _ any, err error) {
	ctx, span := s.tel.tracer.Start(ctx, "mcp.tool.measure_sections")
	defer span.End()
	defer func() {
		if recovered := recover(); recovered != nil {
			s.logPanic("measure_sections", recovered)
			result = nil
			err = newToolError("measure_sections hit an internal error.", "The server is still running. Call measure_sections again; if it keeps failing, report it with the server's stderr log.")
		}
		if err != nil {
			span.SetStatus(codes.Error, "")
		}
	}()

	source := MeasureDocumentInput{Path: in.Path, Text: in.Text, Directory: in.Directory}
	// The source checks run first and before any setup, as for measure_document.
	input, ceiling, bound, err := s.source(source)
	if err != nil {
		return nil, nil, err
	}
	defer bound.Close()
	if len(in.Sections) == 0 {
		return nil, nil, newToolError("sections is empty.", "Pass at least one position or heading in sections. measure_document lists the positions.")
	}
	if faultHook != nil {
		faultHook(s.cfg.Env)
	}
	sh := s.shapeOf(ctx, req)
	var (
		payload   measure.Payload
		positions []int
	)
	measured, err := s.measureRead(ctx, req, "measure_sections", input, ceiling, bound, func(result measure.Result) error {
		// Unknown positions and headings fail before setup can prompt or install.
		payload = measure.BuildPayload(result.Report, result.Sets, result.Preferences)
		var err error
		positions, err = resolveSelectors(sh, payload, in.Sections)
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	if measured.prompt != nil {
		return measured.prompt, nil, nil
	}
	ceiling = measured.ceiling
	includeText := in.IncludeText != nil && *in.IncludeText
	details, err := sectionDetails(payload, positions, includeText)
	if err != nil {
		return nil, nil, err
	}
	out := MeasureSectionsResult{Setup: measured.setup, SectionCount: len(payload.Sections)}
	if measured.PreferencesErr != nil {
		out.Notices = append(out.Notices, "ignored metric preferences: "+display(measured.PreferencesErr.Error()))
	}
	out.BoundaryNotices = boundaryNotices(ceiling, measured.Shortened)
	page, err := packSections(sh, out, positions, details, includeText)
	return page, nil, err
}

// resolveSelectors turns each selector into a Section position, in request
// order and with repeats. Any failure is a bounded tool error.
func resolveSelectors(sh shape, payload measure.Payload, selectors []Selector) ([]int, error) {
	positions := make([]int, len(selectors))
	// The headings are indexed once, when the first heading selector needs them.
	var byHeading map[string][]int
	for i, selector := range selectors {
		if selector.Position != nil {
			position := *selector.Position
			if position < 0 || position >= len(payload.Sections) {
				return nil, newToolError(
					fmt.Sprintf("position %d is outside the Document, which has %d Sections.", position, len(payload.Sections)),
					"Use a position from the Section index of measure_document.")
			}
			positions[i] = position
			continue
		}
		if byHeading == nil {
			byHeading = make(map[string][]int, len(payload.Sections))
			for position, section := range payload.Sections {
				byHeading[section.Title] = append(byHeading[section.Title], position)
			}
		}
		matches := byHeading[selector.Heading]
		switch len(matches) {
		case 0:
			return nil, newToolError(
				fmt.Sprintf("no Section has the heading %s.", quoteHeading(selector.Heading)),
				"Use a heading exactly as the Section index of measure_document shows it, or a numeric position.")
		case 1:
			positions[i] = matches[0]
		default:
			return nil, ambiguousHeading(sh, selector.Heading, matches)
		}
	}
	return positions, nil
}

// quoteHeading echoes a caller's heading in an error, shortened.
func quoteHeading(heading string) string {
	const limit = 80
	heading = display(heading)
	if len(heading) > limit {
		cut := limit
		for cut > 0 && heading[cut]&0xC0 == 0x80 {
			cut--
		}
		heading = heading[:cut] + "..."
	}
	return strconv.Quote(heading)
}

// ambiguousHeading lists every matching position when the error fits both
// limits. Otherwise it counts the matches and points to the index.
func ambiguousHeading(sh shape, heading string, matches []int) *toolError {
	listed := make([]string, len(matches))
	for i, position := range matches {
		listed[i] = strconv.Itoa(position)
	}
	problem := fmt.Sprintf("the heading %s matches %d Sections, at positions %s.", quoteHeading(heading), len(matches), strings.Join(listed, ", "))
	hint := "Use one of those positions instead of the heading."
	probe := errorResult(newToolError(problem, hint).Error())
	sh.finalize(probe, true)
	if sh.fits(probe) {
		return newToolError(problem, hint)
	}
	return newToolError(
		fmt.Sprintf("the heading %s matches %d Sections, too many to list.", quoteHeading(heading), len(matches)),
		"Use a numeric position from the paged Section index of measure_document.")
}

// sectionDetails builds each distinct selected Section once, as the JSON a host
// sees.
func sectionDetails(payload measure.Payload, positions []int, includeText bool) (map[int]SectionDetail, error) {
	details := map[int]SectionDetail{}
	// The blocks are grouped once, by Section.
	blocksOf := map[int][]int{}
	for i, block := range payload.Blocks {
		blocksOf[block.Section] = append(blocksOf[block.Section], i)
	}
	for _, position := range positions {
		if _, done := details[position]; done {
			continue
		}
		section, err := encodeSection(payload.Sections[position], includeText)
		if err != nil {
			return nil, err
		}
		detail := SectionDetail{Position: position, Section: section, Blocks: []json.RawMessage{}}
		for _, index := range blocksOf[position] {
			encoded, err := encodeSection(payload.Blocks[index], includeText)
			if err != nil {
				return nil, err
			}
			detail.Blocks = append(detail.Blocks, encoded)
		}
		details[position] = detail
	}
	return details, nil
}

// encodeSection marshals one Section or Prose Block. Without include_text it
// removes every "text" key: those hold Sentence text, on the Sentences and on
// each densest Sentence or block a metric names.
func encodeSection(value any, includeText bool) (json.RawMessage, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshaling a Section: %w", err)
	}
	if includeText {
		return encoded, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	var tree any
	if err := decoder.Decode(&tree); err != nil {
		return nil, fmt.Errorf("reading a Section: %w", err)
	}
	return json.Marshal(dropText(tree))
}

func dropText(node any) any {
	switch value := node.(type) {
	case map[string]any:
		delete(value, "text")
		for key, child := range value {
			value[key] = dropText(child)
		}
	case []any:
		for i, child := range value {
			value[i] = dropText(child)
		}
	}
	return node
}

// packSections returns the longest prefix of the selected Sections that fits
// both limits together with the whole omission report. A Section is never cut
// and a large Section is never skipped to return a later one.
func packSections(sh shape, out MeasureSectionsResult, positions []int, details map[int]SectionDetail, includeText bool) (*mcp.CallToolResult, error) {
	total := len(positions)
	candidate := func(count int) (*mcp.CallToolResult, bool, error) {
		page := out
		page.Sections = make([]SectionDetail, count)
		for i := 0; i < count; i++ {
			page.Sections[i] = details[positions[i]]
		}
		if count < total {
			page.Summary = fmt.Sprintf("showing %d of %d Sections", count, total)
			page.OmittedPositions = append([]int(nil), positions[count:]...)
		}
		res, err := sh.build(page)
		if err != nil {
			return nil, false, err
		}
		return res, sh.fits(res), nil
	}
	// A longer prefix holds more Section data and a shorter omission list, and a
	// Section is far longer than the list entries it removes, so the fitting
	// counts are a prefix of 0..total.
	// Each Section is written twice, as structured content and as text, and the
	// text copy alone is capped. So a prefix whose Section data exceeds the text
	// limit cannot fit, and no candidate that long is ever built.
	limit, used := 0, 0
	for limit < total {
		used += sectionBytes(details[positions[limit]])
		if used > MaxTextBytes {
			break
		}
		limit++
	}
	count := sort.Search(limit, func(i int) bool {
		_, ok, err := candidate(i + 1)
		return err != nil || !ok
	})
	if count == 0 {
		return nil, sectionsTooLarge(sh, out, positions, details, includeText)
	}
	res, ok, err := candidate(count)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, newSizeError("the Sections are too large to return within the result limit.", "Request fewer selectors at a time.")
	}
	if count < total {
		sh.note.Omitted()
	}
	return res, nil
}

// sectionBytes is the encoded size of one Section's data, a lower bound of what
// it adds to the text copy of a result.
func sectionBytes(detail SectionDetail) int {
	size := len(detail.Section)
	for _, block := range detail.Blocks {
		size += len(block)
	}
	return size
}

// sectionsTooLarge words the error for a request in which not even the first
// Section fits: either that Section is too large, or the omission report
// around it is.
func sectionsTooLarge(sh shape, out MeasureSectionsResult, positions []int, details map[int]SectionDetail, includeText bool) error {
	first := positions[0]
	alone := out
	alone.Sections = []SectionDetail{details[first]}
	if res, err := sh.build(alone); err == nil && sh.fits(res) && len(positions) > 1 {
		return newSizeError(
			fmt.Sprintf("the omission report for %d requested Sections is too large to return with a Section.", len(positions)),
			"Request fewer selectors at a time.")
	}
	hint := "Measure a smaller excerpt of the Document. An excerpt is a new Document, so its positions and scores may differ."
	if includeText {
		hint = "Retry with include_text: false. If it still cannot fit, measure a smaller excerpt of the Document. An excerpt is a new Document, so its positions and scores may differ."
	}
	return newSizeError(fmt.Sprintf("the Section at position %d is too large to return within the result limit.", first), hint)
}
