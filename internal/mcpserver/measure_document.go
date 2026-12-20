package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"

	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
)

// instrumentationName scopes the tracer. It matches the command layer's.
const instrumentationName = "github.com/AvogadroSG1/sesame-street-reader"

// MeasureDocumentInput is the measure_document request. This slice reads a file
// by path. Inline text, a settings directory and paging arrive with the work
// items that own them.
type MeasureDocumentInput struct {
	Path string `json:"path"`
}

// MeasureDocumentResult is the measure_document result. Document holds the
// values `cogload --json` prints under "document", unchanged.
type MeasureDocumentResult struct {
	Document     any          `json:"document"`
	SectionCount int          `json:"section_count"`
	RankingRule  string       `json:"ranking_rule"`
	Sections     []SectionRow `json:"sections"`
	Notices      []string     `json:"notices,omitempty"`
}

func (s *Server) addMeasureDocument() {
	tool := &mcp.Tool{
		Name:         "measure_document",
		Title:        measureDocumentTitle,
		Description:  MeasureDocumentDescription(s.mode),
		Annotations:  measureAnnotations(s.mode),
		InputSchema:  measureDocumentInputSchema(),
		OutputSchema: measureDocumentOutputSchema(),
	}
	mcp.AddTool(s.mcp, tool, s.measureDocument)
}

// measureAnnotations returns the hints decision 10 sets for the effective mode.
func measureAnnotations(mode InstallMode) *mcp.ToolAnnotations {
	destructive, open := false, mode != InstallNever
	return &mcp.ToolAnnotations{
		Title:           measureDocumentTitle,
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
	schema.Properties["path"].Description = pathDescription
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
	const text = `{
  "type": "object",
  "properties": {
    "document": {"type": "object", "properties": {}},
    "section_count": {"type": "integer", "minimum": 0},
    "ranking_rule": {"type": "string"},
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
    "notices": {"type": "array", "items": {"type": "string"}}
  },
  "required": ["document", "section_count", "ranking_rule", "sections"],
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
func (s *Server) measureDocument(ctx context.Context, _ *mcp.CallToolRequest, in MeasureDocumentInput) (result *mcp.CallToolResult, out MeasureDocumentResult, err error) {
	ctx, span := otel.Tracer(instrumentationName).Start(ctx, "mcp.tool.measure_document")
	defer span.End()
	defer func() {
		if recovered := recover(); recovered != nil {
			s.logPanic("measure_document", recovered)
			result, out = nil, MeasureDocumentResult{}
			err = newToolError("measure_document hit an internal error.", "The server is still running. Call measure_document again; if it keeps failing, report it with the server's stderr log.")
		}
		if err != nil {
			span.SetStatus(codes.Error, "tool error")
		}
	}()

	if faultHook != nil {
		faultHook(s.cfg.Env)
	}
	abs, source, err := readDocument(s.cfg.Env, s.cfg.StartDir, in.Path)
	if err != nil {
		return nil, out, err
	}
	measured, err := s.cfg.Measure(ctx, measure.Options{
		Env:          s.cfg.Env,
		PackagedRoot: s.cfg.PackagedRoot,
		Warn:         s.cfg.Err,
		Connect:      s.cfg.Connect,
	}, measure.Input{Path: abs, Source: source})
	if err != nil {
		return nil, out, newToolError(fmt.Sprintf("measurement failed: %s.", display(err.Error())), "Check the Vocabulary Sets and the Document named in the message, then call measure_document again.")
	}
	payload := measure.BuildPayload(measured.Report, measured.Sets, measured.Preferences)
	out = MeasureDocumentResult{
		Document:     payload.Document,
		SectionCount: len(payload.Sections),
		RankingRule:  RankingRuleText,
		Sections:     sectionIndex(payload, measured.Preferences),
	}
	if measured.PreferencesErr != nil {
		out.Notices = append(out.Notices, "ignored metric preferences: "+display(measured.PreferencesErr.Error()))
	}
	return nil, out, nil
}
