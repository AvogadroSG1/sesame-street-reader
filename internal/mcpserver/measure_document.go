package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/codes"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

// instrumentationName scopes the tracer. It matches the command layer's.
const instrumentationName = "github.com/AvogadroSG1/sesame-street-reader"

// MeasureDocumentInput is the measure_document request. Exactly one of Path and
// Text is set. Only Text takes Directory. IndexStart is the Section position
// where the page of the Section index begins. A pointer tells an omitted field
// from an empty one.
type MeasureDocumentInput struct {
	Path       *string `json:"path,omitempty"`
	Text       *string `json:"text,omitempty"`
	Directory  *string `json:"directory,omitempty"`
	IndexStart *int    `json:"index_start,omitempty"`
}

// BoundaryNotices explains a settings search that a Folder Grant ended early.
// Each string names the stopping folder and says the CLI may search farther.
type BoundaryNotices struct {
	Preferences string `json:"preferences,omitempty"`
	Vocabulary  string `json:"vocabulary,omitempty"`
}

// MeasureDocumentResult is the measure_document result. Document holds the
// values `cogload --json` prints under "document", unchanged.
type MeasureDocumentResult struct {
	// Setup is the install stage and the availability of each model.
	Setup        *SetupBlock  `json:"setup"`
	Document     any          `json:"document"`
	SectionCount int          `json:"section_count"`
	RankingRule  string       `json:"ranking_rule"`
	Sections     []SectionRow `json:"sections"`
	// NextIndexStart is the first position this page did not return. It is
	// absent on the last page.
	NextIndexStart *int     `json:"next_index_start,omitempty"`
	Notices        []string `json:"notices,omitempty"`
	// BoundaryNotices appears only when a Folder Grant ended a settings search.
	BoundaryNotices *BoundaryNotices `json:"boundary_notices,omitempty"`
}

func (s *Server) addMeasureDocument() {
	tool := &mcp.Tool{
		Name:         "measure_document",
		Title:        measureDocumentTitle,
		Description:  MeasureDocumentDescription(s.mode),
		Annotations:  measureAnnotations(s.mode, measureDocumentTitle),
		InputSchema:  measureDocumentInputSchema(),
		OutputSchema: measureDocumentOutputSchema(),
	}
	// The handler builds its own result so that it controls every byte the host
	// receives, which the size limits count. The output type is therefore any.
	mcp.AddTool[MeasureDocumentInput, any](s.mcp, tool, noteSize(s.measureDocument))
}

// measureAnnotations returns the hints decision 10 sets for the effective mode.
func measureAnnotations(mode InstallMode, title string) *mcp.ToolAnnotations {
	destructive, open := false, mode != InstallNever
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    mode == InstallNever,
		DestructiveHint: &destructive,
		IdempotentHint:  mode == InstallNever,
		OpenWorldHint:   &open,
	}
}

func measureDocumentInputSchema() *jsonschema.Schema {
	schema, err := jsonschema.For[MeasureDocumentInput](nil)
	if err != nil {
		panic(fmt.Sprintf("measure_document input schema: %v", err))
	}
	// A pointer field is nullable in the inferred schema. The tool takes a string
	// or nothing, so say so.
	for name, description := range map[string]string{"path": pathDescription, "text": textDescription, "directory": directoryDescription} {
		property := schema.Properties[name]
		property.Types, property.Type = nil, "string"
		property.Description = description
	}
	// A negative or past-the-end position is the tool's own error with a hint to
	// restart at zero, so the schema states no minimum.
	start := schema.Properties["index_start"]
	start.Types, start.Type = nil, "integer"
	start.Description = indexStartDescription
	return schema
}

// documentRequired lists the Document keys `cogload --json` always prints.
var documentRequired = []string{
	"words", "sentences", "prose_words", "syllables", "mean_sentence_length",
	"max_sentence_length", "paragraph_length", "mtld", "nominalization_density",
	"mean_t_unit_length", "clauses_per_t_unit", "requirement_action_density",
	"list_as_prose", "entity_layer_churn", "tables", "diagrams",
	"diagram_free_sections", "prose_comparison", "diagrammable_prose",
}

func measureDocumentOutputSchema() *jsonschema.Schema {
	text := `{
  "type": "object",
  "properties": {
    "setup": ` + setupSchema + `,
    "document": {"type": "object", "properties": {}},
    "section_count": {"type": "integer", "minimum": 0},
    "ranking_rule": {"type": "string"},
    "next_index_start": {"type": "integer", "minimum": 1},
    "sections": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "position": {"type": "integer", "minimum": 0},
          "heading": {"type": "string"},
          "sentences": {"type": "integer", "minimum": 0},
          "ranked": {
            "type": "array",
            "items": {
              "type": "object",
              "properties": {
                "metric": {"type": "string"},
                "value": {"type": "number"},
                "target": {"type": "number"},
                "diff": {"type": "number"},
                "rank_by": {"type": "string", "enum": ["target_difference", "raw_value"]}
              },
              "required": ["metric", "value", "rank_by"],
              "additionalProperties": false
            }
          }
        },
        "required": ["position", "heading", "sentences"],
        "additionalProperties": false
      }
    },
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
  "required": ["setup", "document", "section_count", "ranking_rule", "sections"],
  "additionalProperties": false
}`
	var schema jsonschema.Schema
	if err := json.Unmarshal([]byte(text), &schema); err != nil {
		panic(fmt.Sprintf("measure_document output schema: %v", err))
	}
	schema.Properties["document"].Required = documentRequired
	return &schema
}

// measureDocument measures the file at in.Path. It re-measures on every call and
// keeps nothing. A panic inside becomes a tool error.
func (s *Server) measureDocument(ctx context.Context, req *mcp.CallToolRequest, in MeasureDocumentInput) (result *mcp.CallToolResult, _ any, err error) {
	ctx, span := s.tel.tracer.Start(ctx, "mcp.tool.measure_document")
	defer span.End()
	defer func() {
		if recovered := recover(); recovered != nil {
			s.logPanic("measure_document", recovered)
			result = nil
			err = newToolError("measure_document hit an internal error.", "The server is still running. Call measure_document again; if it keeps failing, report it with the server's stderr log.")
		}
		if err != nil {
			span.SetStatus(codes.Error, "")
		}
	}()

	var payload measure.Payload
	measured, err := s.measureSource(ctx, req, "measure_document", in, func(result measure.Result) error {
		// The page position is checked against the Document before setup can
		// prompt or start a download.
		payload = measure.BuildPayload(result.Report, result.Sets, result.Preferences)
		return checkIndexStart(in.IndexStart, len(payload.Sections))
	})
	if err != nil {
		return nil, nil, err
	}
	if measured.prompt != nil {
		return measured.prompt, nil, nil
	}
	ceiling := measured.ceiling
	out := MeasureDocumentResult{
		Setup:        measured.setup,
		Document:     payload.Document,
		SectionCount: len(payload.Sections),
		RankingRule:  RankingRuleText,
	}
	rows := sectionIndex(payload, measured.Preferences)
	if measured.PreferencesErr != nil {
		out.Notices = append(out.Notices, "ignored metric preferences: "+display(measured.PreferencesErr.Error()))
	}
	out.BoundaryNotices = boundaryNotices(ceiling, measured.Shortened)
	page, err := s.indexPage(s.shapeOf(ctx, req), out, rows, in.IndexStart)
	return page, nil, err
}

// measurement is a measured Document with the setup report that goes with it. A
// non-nil prompt replaces the result: it asks the host for approval to install.
type measurement struct {
	measure.Result
	// ceiling is the folder that governs the settings searches.
	ceiling string
	setup   *SetupBlock
	prompt  *mcp.CallToolResult
}

// measureSource checks the request, reads its Document and measures it, then
// settles what setup does. A request that fails the checks starts no Sidecar and
// no setup. tool names the caller in the recovery hint.
func (s *Server) measureSource(ctx context.Context, req *mcp.CallToolRequest, tool string, in MeasureDocumentInput, check func(measure.Result) error) (measurement, error) {
	if faultHook != nil {
		faultHook(s.cfg.Env)
	}
	input, ceiling, bound, err := s.source(in)
	if err != nil {
		return measurement{}, err
	}
	defer bound.Close()
	return s.measureRead(ctx, req, tool, input, ceiling, bound, check)
}

// measureRead measures a Document that source has already read and checked.
// check, when set, validates the request against the measured Document. It runs
// before setup is settled, so an invalid request never prompts or installs.
func (s *Server) measureRead(ctx context.Context, req *mcp.CallToolRequest, tool string, input measure.Input, ceiling string, bound *grants.Bound, check func(measure.Result) error) (measurement, error) {
	target := s.sidecarTarget()
	if target.root != "" && target.override == "" {
		target.before, _ = sidecarsetup.Status(target.root)
	}
	measured, err := s.cfg.Measure(ctx, measure.Options{
		Env:          s.cfg.Env,
		PackagedRoot: s.cfg.PackagedRoot,
		Warn:         s.cfg.Err,
		Connect:      s.cfg.Connect,
		Reuse:        s.reuse,
		Ceiling:      ceiling,
		Bound:        bound,
	}, input)
	if err != nil {
		if ctx.Err() != nil {
			// The work stopped because the call was cancelled, not because of the
			// Document.
			noteOf(ctx).Cancelled()
		}
		return measurement{}, newToolError(fmt.Sprintf("measurement failed: %s.", display(err.Error())), "Check the Vocabulary Sets and the Document named in the message, then call "+tool+" again.")
	}
	if check != nil {
		if err := check(measured); err != nil {
			return measurement{}, err
		}
	}
	setup, prompt := s.settleSetup(ctx, req, tool, target, measured.Report)
	return measurement{Result: measured, ceiling: ceiling, setup: setup, prompt: prompt}, nil
}

// source checks the request and reads its Document. It runs before any setup:
// a request that fails here starts no Sidecar and touches no file but the
// Document. ceiling is the folder that governs the settings searches, empty when
// inline text names no directory. bound is the granted folder opened from the
// grant that read the Document, so the settings searches use the folder that was
// validated. The caller closes it; that never closes the grant's own handle.
func (s *Server) source(in MeasureDocumentInput) (input measure.Input, ceiling string, bound *grants.Bound, err error) {
	switch {
	case in.Path == nil && in.Text == nil:
		return input, "", nil, newToolError("neither path nor text was given.", "Pass exactly one of path or text.")
	case in.Path != nil && in.Text != nil:
		return input, "", nil, newToolError("both path and text were given.", "Pass exactly one of path or text.")
	case in.Path != nil && in.Directory != nil:
		return input, "", nil, newToolError("directory cannot be used with path.", "Remove directory: a path selects its own folder. Only inline text takes directory.")
	}
	if in.Path != nil {
		resolved, source, err := readDocument(s.cfg.Env, s.cfg.Grants, *in.Path)
		if err != nil {
			return input, "", nil, err
		}
		bound, err := resolved.Open()
		if err != nil {
			return input, "", nil, newToolError(fmt.Sprintf("file cannot be read: %s.", display(*in.Path)), "Check the path and permissions, then call measure_document again.")
		}
		return measure.Input{Path: resolved.Abs, Source: source}, resolved.Dir, bound, nil
	}
	if err := checkText(*in.Text); err != nil {
		return input, "", nil, err
	}
	input = measure.Input{Source: []byte(*in.Text)}
	if in.Directory == nil {
		return input, "", nil, nil
	}
	resolved, err := readDirectory(s.cfg.Env, s.cfg.Grants, *in.Directory)
	if err != nil {
		return input, "", nil, err
	}
	bound, err = resolved.Open()
	if err != nil {
		return input, "", nil, newToolError(fmt.Sprintf("directory cannot be read: %s.", display(*in.Directory)), measureDirWords.unreadable)
	}
	input.Dir = resolved.Abs
	return input, resolved.Dir, bound, nil
}

// boundaryNotices words the searches the grant ended. It states only what the
// stop condition shows: the folder is where the search ended, and the CLI may go
// farther. It never claims a file exists above.
func boundaryNotices(ceiling string, shortened measure.Shortened) *BoundaryNotices {
	if ceiling == "" || (!shortened.Preferences && !shortened.Vocabulary) {
		return nil
	}
	notices := &BoundaryNotices{}
	if shortened.Preferences {
		notices.Preferences = fmt.Sprintf("The Project Config search stopped at %s because this server may not read above that folder. The CLI may search farther and apply more Target Values.", display(ceiling))
	}
	if shortened.Vocabulary {
		notices.Vocabulary = fmt.Sprintf("The Vocabulary Set search stopped at %s because this server may not read above that folder. The CLI may search farther and apply more Vocabulary Sets.", display(ceiling))
	}
	return notices
}
