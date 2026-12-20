package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	"github.com/AvogadroSG1/sesame-street-reader/internal/settings"
)

// settingsTooLargeHint is decision 18's recovery for a list that cannot fit:
// the full list of Target Values or Vocabulary Sets.
const settingsTooLargeHint = "Inspect the settings locally. Reduce the set count or shorten source paths as applicable."

// ListTargetValuesInput is the list_target_values request: a file or directory.
type ListTargetValuesInput struct {
	Path string `json:"path"`
}

// ListVocabularySetsInput is the list_vocabulary_sets request: the directory
// where the Document lives or will be written.
type ListVocabularySetsInput struct {
	Directory string `json:"directory"`
}

// TargetValuesResult is the effective Target Values. Files and Targets are the
// values `preferences list --json` prints, unchanged. update_target_values
// returns the same result after an edit.
type TargetValuesResult struct {
	Files   []preferences.File `json:"files"`
	Targets map[string]any     `json:"targets"`
	// BoundaryNotices appears only when a Folder Grant ended the Project Config
	// search.
	BoundaryNotices *BoundaryNotices `json:"boundary_notices,omitempty"`
}

// VocabularySetsResult is the active Vocabulary Sets. Sets is the array
// `vocabulary list --json` prints, unchanged.
type VocabularySetsResult struct {
	Sets []settings.VocabularySet `json:"sets"`
	// BoundaryNotices appears only when a Folder Grant ended the Vocabulary Set
	// search.
	BoundaryNotices *BoundaryNotices `json:"boundary_notices,omitempty"`
}

// targetValuesResult builds the Target Values result as the host will see it.
// fits says whether it holds within both limits. Callers pick the recovery for a
// result that does not fit: list_target_values reports a size error, and the
// edit tool refuses the edit before it writes.
func (sh shape) targetValuesResult(payload preferences.PreferencesPayload, notices *BoundaryNotices) (res *mcp.CallToolResult, fits bool, err error) {
	if payload.Files == nil {
		payload.Files = []preferences.File{}
	}
	if payload.Targets == nil {
		payload.Targets = map[string]any{}
	}
	res, err = sh.build(TargetValuesResult{Files: payload.Files, Targets: payload.Targets, BoundaryNotices: notices})
	if err != nil {
		return nil, false, err
	}
	return res, sh.fits(res), nil
}

// vocabularySetsResult is targetValuesResult for the Vocabulary Sets.
func (sh shape) vocabularySetsResult(sets []settings.VocabularySet, notices *BoundaryNotices) (res *mcp.CallToolResult, fits bool, err error) {
	if sets == nil {
		sets = []settings.VocabularySet{}
	}
	res, err = sh.build(VocabularySetsResult{Sets: sets, BoundaryNotices: notices})
	if err != nil {
		return nil, false, err
	}
	return res, sh.fits(res), nil
}

func listAnnotations(title string) *mcp.ToolAnnotations {
	destructive, open := false, false
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    true,
		DestructiveHint: &destructive,
		IdempotentHint:  true,
		OpenWorldHint:   &open,
	}
}

func (s *Server) addListTargetValues() {
	tool := &mcp.Tool{
		Name:         "list_target_values",
		Title:        listTargetValuesTitle,
		Description:  listTargetValuesDescription,
		Annotations:  listAnnotations(listTargetValuesTitle),
		InputSchema:  listInputSchema("path", listPathDescription),
		OutputSchema: targetValuesOutputSchema(),
	}
	mcp.AddTool[ListTargetValuesInput, any](s.mcp, tool, s.listTargetValues)
}

func (s *Server) addListVocabularySets() {
	tool := &mcp.Tool{
		Name:         "list_vocabulary_sets",
		Title:        listVocabularySetsTitle,
		Description:  listVocabularySetsDescription,
		Annotations:  listAnnotations(listVocabularySetsTitle),
		InputSchema:  listInputSchema("directory", listDirectoryDescription),
		OutputSchema: vocabularySetsOutputSchema(),
	}
	mcp.AddTool[ListVocabularySetsInput, any](s.mcp, tool, s.listVocabularySets)
}

func mustSchema(name, text string) *jsonschema.Schema {
	var schema jsonschema.Schema
	if err := json.Unmarshal([]byte(text), &schema); err != nil {
		panic(fmt.Sprintf("%s schema: %v", name, err))
	}
	return &schema
}

func listInputSchema(property, description string) *jsonschema.Schema {
	return mustSchema(property+" input", fmt.Sprintf(`{
  "type": "object",
  "properties": {"%s": {"type": "string", "description": %q}},
  "required": ["%s"],
  "additionalProperties": false
}`, property, description, property))
}

const boundaryNoticesSchema = `{
      "type": "object",
      "properties": {
        "preferences": {"type": "string"},
        "vocabulary": {"type": "string"}
      },
      "additionalProperties": false
    }`

func targetValuesOutputSchema() *jsonschema.Schema {
	return mustSchema("list_target_values output", `{
  "type": "object",
  "properties": {
    "files": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {"source": {"type": "string"}, "path": {"type": "string"}},
        "required": ["source", "path"],
        "additionalProperties": false
      }
    },
    "targets": {"type": "object", "properties": {}},
    "boundary_notices": `+boundaryNoticesSchema+`
  },
  "required": ["files", "targets"],
  "additionalProperties": false
}`)
}

func vocabularySetsOutputSchema() *jsonschema.Schema {
	return mustSchema("list_vocabulary_sets output", `{
  "type": "object",
  "properties": {
    "sets": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "name": {"type": "string"},
          "source": {"type": "string"},
          "mode": {"type": "string"},
          "immutable": {"type": "integer", "minimum": 0},
          "canonical": {"type": "integer", "minimum": 0},
          "identifiers": {"type": "integer", "minimum": 0},
          "entities": {"type": "integer", "minimum": 0},
          "entity_ignore": {"type": "integer", "minimum": 0},
          "path": {"type": "string"}
        },
        "required": ["name", "source", "mode", "immutable", "canonical", "identifiers", "entities", "entity_ignore", "path"],
        "additionalProperties": false
      }
    },
    "boundary_notices": `+boundaryNoticesSchema+`
  },
  "required": ["sets"],
  "additionalProperties": false
}`)
}

// guardListing contains a panic inside a listing handler as a tool error and
// marks the span.
func (s *Server) guardListing(tool string, span interface{ SetStatus(codes.Code, string) }, result **mcp.CallToolResult, err *error) {
	if recovered := recover(); recovered != nil {
		s.logPanic(tool, recovered)
		*result = nil
		*err = newToolError(tool+" hit an internal error.", "The server is still running. Call "+tool+" again; if it keeps failing, report it with the server's stderr log.")
	}
	if *err != nil {
		span.SetStatus(codes.Error, "tool error")
	}
}

// deniedListing is the recovery for a path no Folder Grant allows. The listing
// tools take no inline text, so the advice names a folder only.
func deniedListing(set *grants.Set) *toolError {
	return deniedWith("path", "Pass a path inside a folder the server may read.", set)
}

// listTargetValues lists the effective Target Values for a file or directory
// inside a Folder Grant. It keeps nothing between calls.
func (s *Server) listTargetValues(ctx context.Context, req *mcp.CallToolRequest, in ListTargetValuesInput) (result *mcp.CallToolResult, _ any, err error) {
	_, span := otel.Tracer(instrumentationName).Start(ctx, "mcp.tool.list_target_values")
	defer span.End()
	defer s.guardListing("list_target_values", span, &result, &err)

	if strings.TrimSpace(in.Path) == "" {
		return nil, nil, newToolError("path is empty.", "Pass the file or directory whose Target Values you want to see.")
	}
	resolved, terr := resolveInside(s.cfg.Env, s.cfg.Grants, "path", in.Path, func() *toolError { return deniedListing(s.cfg.Grants) })
	if terr != nil {
		return nil, nil, terr
	}
	bound, err := resolved.Open()
	if err != nil {
		return nil, nil, newToolError(fmt.Sprintf("path cannot be read: %s.", display(in.Path)), "Check the path and permissions, then call list_target_values again.")
	}
	defer bound.Close()
	switch _, err := bound.Stat(resolved.Abs); {
	case errors.Is(err, grants.ErrEscapes):
		return nil, nil, deniedListing(s.cfg.Grants)
	case errors.Is(err, os.ErrNotExist):
		return nil, nil, newToolError(fmt.Sprintf("path not found: %s.", display(in.Path)), "Check the path, then call list_target_values again.")
	case err != nil:
		return nil, nil, newToolError(fmt.Sprintf("path cannot be read: %s.", display(in.Path)), "Check the path and permissions, then call list_target_values again.")
	}
	payload, shortened, err := settings.TargetValuesBounded(s.cfg.Env, bound, resolved.Abs)
	if err != nil {
		if errors.Is(err, grants.ErrEscapes) {
			return nil, nil, deniedListing(s.cfg.Grants)
		}
		return nil, nil, newToolError(fmt.Sprintf("the Target Values cannot be listed: %s.", display(err.Error())), "Fix the preferences file named in the message, then call list_target_values again.")
	}
	notices := boundaryNotices(resolved.Dir, measure.Shortened{Preferences: shortened})
	res, fits, err := s.shapeOf(req).targetValuesResult(payload, notices)
	if err != nil {
		return nil, nil, err
	}
	if !fits {
		return nil, nil, newToolError("the Target Values are too large to return within the result limit.", settingsTooLargeHint)
	}
	return res, nil, nil
}

// listVocabularySets lists the active Vocabulary Sets for a directory inside a
// Folder Grant. It keeps nothing between calls.
func (s *Server) listVocabularySets(ctx context.Context, req *mcp.CallToolRequest, in ListVocabularySetsInput) (result *mcp.CallToolResult, _ any, err error) {
	_, span := otel.Tracer(instrumentationName).Start(ctx, "mcp.tool.list_vocabulary_sets")
	defer span.End()
	defer s.guardListing("list_vocabulary_sets", span, &result, &err)

	resolved, err := readDirectoryWith(s.cfg.Env, s.cfg.Grants, in.Directory, listDirWords)
	if err != nil {
		return nil, nil, err
	}
	bound, err := resolved.Open()
	if err != nil {
		return nil, nil, newToolError(fmt.Sprintf("directory cannot be read: %s.", display(in.Directory)), listDirWords.unreadable)
	}
	defer bound.Close()
	sets, shortened, err := settings.VocabularySetsBounded(s.cfg.Env, bound, resolved.Abs)
	if err != nil {
		if errors.Is(err, grants.ErrEscapes) {
			return nil, nil, deniedWith("directory", listDirWords.denied, s.cfg.Grants)
		}
		return nil, nil, newToolError(fmt.Sprintf("the Vocabulary Sets cannot be listed: %s.", display(err.Error())), "Check the Vocabulary Sets named in the message, then call list_vocabulary_sets again.")
	}
	notices := boundaryNotices(resolved.Dir, measure.Shortened{Vocabulary: shortened})
	res, fits, err := s.shapeOf(req).vocabularySetsResult(sets, notices)
	if err != nil {
		return nil, nil, err
	}
	if !fits {
		return nil, nil, newToolError("the Vocabulary Sets are too large to return within the result limit.", settingsTooLargeHint)
	}
	return res, nil, nil
}
