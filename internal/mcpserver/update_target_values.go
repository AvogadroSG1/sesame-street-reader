package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/codes"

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
	// IfMatch is a pointer so an explicit "" is distinguished from an omitted
	// precondition and fails closed with if_match_mismatch.
	IfMatch *string `json:"if_match,omitempty"`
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
    "unset": {"type": "array", "items": {"type": "string"}, "default": [], "description": %q},
    "if_match": {"type": "string", "description": %q}
  },
  "required": ["scope"],
  "additionalProperties": false
}`, updateScopeDescription, updateDirectoryDescription, updateSetDescription, updateUnsetDescription, updateIfMatchDescription))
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

// ifMatchMismatchResult is the structured refusal returned when an if_match
// precondition is stale, retargeted, empty, or sent with scope project. It
// never echoes or logs any raw token value.
func ifMatchMismatchResult() *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{
			Text: "User Preferences precondition did not match the current file. Nothing was written. Refresh the preview and approve again.",
		}},
		StructuredContent: map[string]any{
			"code":          "if_match_mismatch",
			"stale_preview": true,
		},
	}
}

// guardUpdateIfMatch intercepts non-string if_match values, malformed if_match
// strings, and project-scope if_match preconditions on update_target_values
// before the SDK's JSON Schema validator or any filesystem/lock work runs,
// returning the structured if_match_mismatch refusal without echoing raw values.
func (s *Server) guardUpdateIfMatch(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		if method == "tools/call" {
			if call, ok := req.(*mcp.CallToolRequest); ok && mcp.HasParams(req) && call.Params.Name == "update_target_values" && len(call.Params.Arguments) > 0 {
				var args map[string]json.RawMessage
				if err := json.Unmarshal(call.Params.Arguments, &args); err == nil {
					if raw, present := args["if_match"]; present {
						trimmed := bytes.TrimSpace(raw)
						if len(trimmed) == 0 || trimmed[0] != '"' {
							return ifMatchMismatchResult(), nil
						}
						var tok string
						if err := json.Unmarshal(trimmed, &tok); err != nil || !preferences.IsValidIfMatchToken(tok) {
							return ifMatchMismatchResult(), nil
						}
						if rawScope, hasScope := args["scope"]; hasScope {
							var scope string
							if err := json.Unmarshal(rawScope, &scope); err == nil && scope == scopeProject {
								return ifMatchMismatchResult(), nil
							}
						}
					}
					if canonicalizeUpdateSet(args) {
						if encoded, err := json.Marshal(args); err == nil {
							call.Params.Arguments = encoded
						}
					}
				}
			}
		}
		return next(ctx, method, req)
	}
}

// canonicalizeUpdateSet rewrites non-plain exact-integer JSON number literals
// for integer target keys (such as long compensating scientific notation) to
// canonical decimal int64 literals before go-sdk's schema validator converts
// numbers through float64. Non-integer, unknown, and invalid entries are left
// untouched so updateTargetValues keeps its recovery hints intact.
func canonicalizeUpdateSet(args map[string]json.RawMessage) bool {
	rawSet, present := args["set"]
	if !present {
		return false
	}
	var setMap map[string]json.RawMessage
	if err := json.Unmarshal(rawSet, &setMap); err != nil || len(setMap) == 0 {
		return false
	}
	rewritten := false
	for key, rawVal := range setMap {
		metric, ok := preferences.Lookup(key)
		if !ok || !metric.Integer {
			continue
		}
		trimmed := bytes.TrimSpace(rawVal)
		if !bytes.ContainsAny(trimmed, ".eE") {
			continue
		}
		if n, ok := preferences.CanonicalJSONInt64(string(trimmed)); ok {
			setMap[key] = json.RawMessage(strconv.FormatInt(n, 10))
			rewritten = true
		}
	}
	if !rewritten {
		return false
	}
	encoded, err := json.Marshal(setMap)
	if err != nil {
		return false
	}
	args["set"] = encoded
	return true
}

// decodeUpdateSet extracts the raw "set" object from req.Params.Arguments using
// json.Decoder.UseNumber so integer values above 2^53 preserve exact int64
// precision rather than rounding through float64. Falls back to fallback when
// raw JSON arguments are unavailable.
func decodeUpdateSet(req *mcp.CallToolRequest, fallback map[string]any) (map[string]any, error) {
	if req == nil || !mcp.HasParams(req) || len(req.Params.Arguments) == 0 {
		return fallback, nil
	}
	var rawArgs map[string]json.RawMessage
	if err := json.Unmarshal(req.Params.Arguments, &rawArgs); err != nil {
		return nil, err
	}
	rawSet, present := rawArgs["set"]
	if !present {
		return nil, nil
	}
	trimmed := bytes.TrimSpace(rawSet)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var set map[string]any
	if err := dec.Decode(&set); err != nil {
		return nil, err
	}
	return set, nil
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
	if in.Scope == scopeProject && in.IfMatch != nil {
		span.SetStatus(codes.Error, "")
		return ifMatchMismatchResult(), nil, nil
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
	setValues, err := decodeUpdateSet(req, in.Set)
	if err != nil {
		return nil, nil, invalidEdit(display(err.Error()) + ".")
	}
	if len(setValues) == 0 && len(in.Unset) == 0 {
		return nil, nil, newToolError("the change is empty.", "Nothing was written. Pass at least one key in set or unset, and call update_target_values again.")
	}
	edit, err := preferences.NewEdit(setValues, in.Unset)
	if err != nil {
		var usage *preferences.UsageError
		if errors.As(err, &usage) {
			return nil, nil, invalidEdit(display(usage.Message) + ".")
		}
		return nil, nil, err
	}
	if err := ctx.Err(); err != nil {
		noteOf(ctx).Cancelled()
		return nil, nil, newToolError("the request was cancelled before writing.", "Nothing was written. Call update_target_values again if you still want to apply the change.")
	}

	// One edit at a time in this process, plus the cooperating cross-process
	// write lock for user scope so CLI and MCP writers serialize cleanly.
	s.editMu.Lock()
	defer s.editMu.Unlock()

	var (
		pending  *preferences.Pending
		bound    *grants.Bound
		userLock *preferences.WriteLock
		ceiling  string
	)
	if in.Scope == scopeUser {
		if in.IfMatch != nil {
			userLock, err = preferences.AcquireUserWriteLockWithIfMatchContext(ctx, s.cfg.Env, *in.IfMatch)
			if errors.Is(err, preferences.ErrIfMatchMismatch) {
				span.SetStatus(codes.Error, "")
				return ifMatchMismatchResult(), nil, nil
			}
		} else {
			userLock, err = preferences.AcquireUserWriteLockContext(ctx, s.cfg.Env)
		}
		if err != nil {
			if ctx.Err() != nil {
				noteOf(ctx).Cancelled()
				return nil, nil, newToolError("the request was cancelled while waiting for the preferences lock.", "Nothing was written. Call update_target_values again if you still want to apply the change.")
			}
			return nil, nil, newToolError(fmt.Sprintf("the preferences lock could not be acquired: %s.", display(err.Error())), "Nothing was written. Retry update_target_values once other preference writes finish.")
		}
		defer func() { _ = userLock.Release() }()
		if in.IfMatch != nil {
			pending, err = preferences.PlanUserWithIfMatch(s.cfg.Env, edit, *in.IfMatch)
			if errors.Is(err, preferences.ErrIfMatchMismatch) {
				span.SetStatus(codes.Error, "")
				return ifMatchMismatchResult(), nil, nil
			}
			if err != nil {
				return nil, nil, planFailure(err, s.cfg.Grants)
			}
		} else {
			if pending, err = preferences.PlanUser(s.cfg.Env, edit); err != nil {
				return nil, nil, planFailure(err, s.cfg.Grants)
			}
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
	if err := ctx.Err(); err != nil {
		noteOf(ctx).Cancelled()
		return nil, nil, newToolError("the request was cancelled before writing.", "Nothing was written. Call update_target_values again if you still want to apply the change.")
	}
	var commitErr error
	if userLock != nil {
		commitErr = pending.CommitLockedContext(ctx, userLock)
	} else {
		commitErr = pending.CommitContext(ctx)
	}
	if commitErr != nil && (ctx.Err() != nil || errors.Is(commitErr, context.Canceled) || errors.Is(commitErr, context.DeadlineExceeded)) {
		noteOf(ctx).Cancelled()
		return nil, nil, newToolError("the request was cancelled before writing.", "Nothing was written. Call update_target_values again if you still want to apply the change.")
	}
	if errors.Is(commitErr, preferences.ErrIfMatchMismatch) {
		span.SetStatus(codes.Error, "")
		return ifMatchMismatchResult(), nil, nil
	}
	if commitErr != nil {
		return nil, nil, newToolError(fmt.Sprintf("the preferences could not be written: %s.", display(commitErr.Error())), "Nothing was changed. Check the folder and its permissions, then call update_target_values again.")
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
