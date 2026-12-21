package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

// editTooLargeHint is decision 18's recovery for a result that cannot fit after
// a proposed Target Value edit. Nothing was written.
const editTooLargeHint = "Nothing changed. Shorten source paths or reduce the resulting settings before retrying."

// The two scopes of update_target_values.
const (
	scopeUser    = "user"
	scopeProject = "project"
)

// UpdateTargetValuesInput is the update_target_values request. Set maps metric
// keys to JSON numbers and Unset lists keys to remove.
type UpdateTargetValuesInput struct {
	Scope string `json:"scope"`
	// Directory is a pointer so an explicit "" differs from an omitted field.
	Directory *string        `json:"directory,omitempty"`
	Set       map[string]any `json:"set,omitempty"`
	Unset     []string       `json:"unset,omitempty"`
}

func updateAnnotations() *mcp.ToolAnnotations {
	// An edit replaces and removes values, so it is destructive in the spec's
	// sense. Repeating the same edit changes nothing more. It touches only local
	// files.
	destructive, open := true, false
	return &mcp.ToolAnnotations{
		Title:           updateTargetValuesTitle,
		ReadOnlyHint:    false,
		DestructiveHint: &destructive,
		IdempotentHint:  true,
		OpenWorldHint:   &open,
	}
}

// updateInputSchema leaves the values of set untyped on purpose. A value that
// is not a number then reaches the handler, which answers with the recovery
// hint, instead of the SDK's schema message that carries none.
func updateInputSchema() *jsonschema.Schema {
	return mustSchema("update_target_values input", fmt.Sprintf(`{
  "type": "object",
  "properties": {
    "scope": {"type": "string", "enum": ["user", "project"], "description": %q},
    "directory": {"type": "string", "description": %q},
    "set": {"type": "object", "default": {}, "description": %q},
    "unset": {"type": "array", "items": {"type": "string"}, "default": [], "description": %q}
  },
  "required": ["scope"],
  "additionalProperties": false
}`, updateScopeDescription, updateDirectoryDescription, updateSetDescription, updateUnsetDescription))
}

func (s *Server) addUpdateTargetValues() {
	tool := &mcp.Tool{
		Name:         "update_target_values",
		Title:        updateTargetValuesTitle,
		Description:  updateTargetValuesDescription,
		Annotations:  updateAnnotations(),
		InputSchema:  updateInputSchema(),
		OutputSchema: targetValuesOutputSchema(),
	}
	mcp.AddTool[UpdateTargetValuesInput, any](s.mcp, tool, noteSize(s.updateTargetValues))
}

// validKeys is the recovery text for a key or value the schema refuses.
func validKeys() string {
	keys := make([]string, 0, len(preferences.Metrics))
	for _, metric := range preferences.Metrics {
		keys = append(keys, metric.Key)
	}
	sort.Strings(keys)
	return "Valid keys: " + strings.Join(keys, ", ") + "."
}

// invalidEdit is the failure for a change that breaks a rule of the request.
func invalidEdit(problem string) *toolError {
	return newToolError(problem, "Nothing was written. Send numeric values within each key's range, keep set and unset disjoint, and call update_target_values again. "+validKeys())
}

// deniedProjectEdit is the recovery for a directory no writable Folder Grant
// covers. The edit is never redirected to another scope.
func deniedProjectEdit(set *grants.Set) *toolError {
	var writable []string
	for _, grant := range set.Grants() {
		if grant.Writable {
			writable = append(writable, grant.Dir)
		}
	}
	hint := "Nothing was written. To edit a Project Config here, launch the server with --writable for a folder that holds this directory, then call update_target_values again."
	if len(writable) > 0 {
		hint += " Writable folders: " + display(strings.Join(writable, ", ")) + "."
	} else {
		hint += " No folder is writable in this launch."
	}
	return newToolError("directory is outside every folder this server may write.", hint)
}

// updateTargetValues sets and removes Target Values in one preferences file. It
// validates the whole change and the size of the full result before it writes,
// then replaces the file atomically. It keeps nothing between calls.
func (s *Server) updateTargetValues(ctx context.Context, req *mcp.CallToolRequest, in UpdateTargetValuesInput) (result *mcp.CallToolResult, _ any, err error) {
	_, span := s.tel.tracer.Start(ctx, "mcp.tool.update_target_values")
	defer span.End()
	defer s.guardListing("update_target_values", span, &result, &err)

	if in.Scope != scopeUser && in.Scope != scopeProject {
		return nil, nil, newToolError("scope is missing or unknown.", "Nothing was written. Pass scope user for User Preferences, or project with a directory for one Project Config.")
	}
	if in.Scope == scopeUser && in.Directory != nil {
		return nil, nil, newToolError("directory is not allowed with scope user.", "Nothing was written. Omit directory to edit User Preferences, or pass scope project to edit a Project Config.")
	}
	directory := ""
	if in.Directory != nil {
		directory = *in.Directory
	}
	if in.Scope == scopeProject && strings.TrimSpace(directory) == "" {
		return nil, nil, newToolError("directory is required with scope project.", "Nothing was written. Pass the existing directory that holds the Project Config, or pass scope user.")
	}
	if len(in.Set) == 0 && len(in.Unset) == 0 {
		return nil, nil, newToolError("the change is empty.", "Nothing was written. Pass at least one key in set or unset, and call update_target_values again.")
	}
	edit, err := preferences.NewEdit(in.Set, in.Unset)
	if err != nil {
		var usage *preferences.UsageError
		if errors.As(err, &usage) {
			return nil, nil, invalidEdit(display(usage.Message) + ".")
		}
		return nil, nil, err
	}

	// One edit at a time, so two calls never race over the same file.
	s.editMu.Lock()
	defer s.editMu.Unlock()

	var (
		pending *preferences.Pending
		bound   *grants.Bound
		ceiling string
	)
	if in.Scope == scopeUser {
		if pending, err = preferences.PlanUser(s.cfg.Env, edit); err != nil {
			return nil, nil, planFailure(err, s.cfg.Grants)
		}
	} else {
		resolved, terr := resolveInside(s.cfg.Env, s.cfg.Grants, "directory", directory, func() *toolError { return deniedProjectEdit(s.cfg.Grants) })
		if terr != nil {
			return nil, nil, terr
		}
		if !resolved.Writable {
			return nil, nil, deniedProjectEdit(s.cfg.Grants)
		}
		if bound, err = resolved.Open(); err != nil {
			return nil, nil, newToolError(fmt.Sprintf("directory cannot be read: %s.", display(directory)), "Nothing was written. Check the folder and permissions, then call update_target_values again.")
		}
		defer bound.Close()
		ceiling = resolved.Dir
		if pending, err = preferences.PlanProject(s.cfg.Env, bound, resolved.Abs, edit); err != nil {
			return nil, nil, planFailure(err, s.cfg.Grants)
		}
		// The most specific grant governs the final destination too: the
		// preferences folder and the file, not just the project directory.
		if pending.Writes() && !s.destinationWritable(resolved.Abs, pending) {
			return nil, nil, deniedProjectEdit(s.cfg.Grants)
		}
	}

	payload, shortened, err := pending.Effective(s.cfg.Env)
	if err != nil {
		return nil, nil, newToolError(fmt.Sprintf("the Target Values after the change cannot be computed: %s.", display(err.Error())), "Nothing was written. Fix the preferences file named in the message, then call update_target_values again.")
	}
	var notices *BoundaryNotices
	if in.Scope == scopeProject {
		notices = boundaryNotices(ceiling, measure.Shortened{Preferences: shortened})
	}
	res, fits, err := s.shapeOf(ctx, req).targetValuesResult(payload, notices)
	if err != nil {
		return nil, nil, err
	}
	if !fits {
		return nil, nil, newSizeError("the Target Values after the change are too large to return within the result limit.", editTooLargeHint)
	}
	if err := pending.Commit(); err != nil {
		return nil, nil, newToolError(fmt.Sprintf("the preferences could not be written: %s.", display(err.Error())), "Nothing was changed. Check the folder and its permissions, then call update_target_values again.")
	}
	return res, nil, nil
}

// destinationWritable is true when every folder and file the edit writes lies
// under a writable Folder Grant, the most specific one that holds it.
func (s *Server) destinationWritable(dir string, pending *preferences.Pending) bool {
	file := pending.Path()
	for _, path := range []string{filepath.Dir(file), file, dir} {
		resolved, err := s.cfg.Grants.Resolve(path)
		if err != nil || !resolved.Writable {
			return false
		}
	}
	return true
}

// planFailure turns a refused plan into the tool's error. Nothing was written.
func planFailure(err error, set *grants.Set) *toolError {
	var usage *preferences.UsageError
	switch {
	case errors.Is(err, grants.ErrEscapes):
		return deniedProjectEdit(set)
	case errors.Is(err, preferences.ErrLinked):
		return newToolError("the preferences destination passes through a link.", "Nothing was written. The server never writes through a link, even one inside the folder. Replace the link with a real folder or file, then call update_target_values again.")
	case errors.Is(err, os.ErrNotExist):
		return newToolError("directory not found.", "Nothing was written. Pass an existing directory, then call update_target_values again. The server creates the preferences file and its folder, never the directory.")
	case errors.As(err, &usage):
		return newToolError(display(strings.TrimSuffix(usage.Message, "; use --user instead"))+".", "Nothing was written. Pass a project directory other than HOME and the user preferences folder, or pass scope user for User Preferences.")
	}
	return newToolError(fmt.Sprintf("the preferences cannot be updated: %s.", display(err.Error())), "Nothing was written. Fix the problem named in the message, then call update_target_values again.")
}
