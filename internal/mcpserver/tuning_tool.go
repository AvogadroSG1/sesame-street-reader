package mcpserver

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver/tuning"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
)

type startTuningSessionInput struct{}

type startTuningSessionResult struct {
	URL            string `json:"url"`
	LauncherStatus string `json:"launcher_status"`
}

func (s *Server) addStartTuningSession() {
	destructive, open := false, false
	tool := &mcp.Tool{
		Name:        "start_tuning_session",
		Title:       "Start Target Value Tuning",
		Description: "Open a local browser session for the shipped Maple Library Original. The read-only page does not write preferences or project files. It requires a browser that can reach the MCP host's loopback interface. If automatic browser launch fails, open the returned URL manually. After opening the page, call await_tuning_action; after rewriting, return the complete Markdown with publish_tuning_try.",
		Annotations: &mcp.ToolAnnotations{
			Title:           "Start Target Value Tuning",
			ReadOnlyHint:    true,
			DestructiveHint: &destructive,
			OpenWorldHint:   &open,
		},
		InputSchema: mustSchema("start_tuning_session input", `{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`),
		OutputSchema: mustSchema("start_tuning_session output", `{
  "type": "object",
  "properties": {
    "url": {"type": "string"},
    "launcher_status": {"type": "string", "enum": ["started", "failed"]}
  },
  "required": ["url", "launcher_status"],
  "additionalProperties": false
}`),
	}
	mcp.AddTool[startTuningSessionInput, any](s.mcp, tool, noteSize(s.startTuningSession))
}

func (s *Server) startTuningSession(ctx context.Context, req *mcp.CallToolRequest, _ startTuningSessionInput) (*mcp.CallToolResult, any, error) {
	address, launcherStatus, err := s.tuning.Start(ctx)
	if err != nil {
		if canceled := ctx.Err(); canceled != nil && err == canceled {
			noteOf(ctx).Cancelled()
			return nil, nil, canceled
		}
		return nil, nil, newToolError("the tuning session could not be started.", "The server is still running. Call start_tuning_session again. If it keeps failing, restart the server.")
	}
	result, err := s.shapeOf(ctx, req).build(startTuningSessionResult{URL: address, LauncherStatus: launcherStatus})
	if err != nil {
		return nil, nil, newToolError("the tuning session result could not be prepared.", "The server is still running. Call start_tuning_session again.")
	}
	return result, nil, nil
}

type awaitTuningActionInput struct {
	TimeoutMS *int `json:"timeout_ms,omitempty"`
}

type publishTuningTryInput struct {
	ActionID string `json:"action_id"`
	Pass     int    `json:"pass"`
	Markdown string `json:"markdown"`
}

type publishTuningTryResult struct {
	ActionID string             `json:"action_id"`
	Pass     int                `json:"pass"`
	Goals    map[string]float64 `json:"goals"`
	Scores   any                `json:"scores"`
	Setup    any                `json:"setup"`
}

func (s *Server) addAwaitTuningAction() {
	const title = "Wait for a Tuning Rewrite"
	destructive, open := false, false
	tool := &mcp.Tool{
		Name:        "await_tuning_action",
		Title:       title,
		Description: "Wait up to 45 seconds for a rewrite request from the active local tuning page. If the wait times out, the page keeps a copyable chat nudge and a later call can recover its queued request. Start every rewrite from the returned action.original, never from a previous try. Preserve all facts, requirements, and Immutable Terms.",
		Annotations: &mcp.ToolAnnotations{
			Title:           title,
			ReadOnlyHint:    true,
			DestructiveHint: &destructive,
			OpenWorldHint:   &open,
		},
		InputSchema: mustSchema("await_tuning_action input", `{
  "type": "object",
  "properties": {
    "timeout_ms": {"type": "integer", "minimum": 1, "maximum": 45000, "default": 45000}
  },
  "additionalProperties": false
}`),
		OutputSchema: mustSchema("await_tuning_action output", `{
  "type": "object",
  "properties": {
    "status": {"type": "string", "enum": ["timeout", "action", "closed"]},
    "action": {
      "type": "object",
      "properties": {
        "id": {"type": "string"},
        "kind": {"type": "string", "enum": ["rewrite"]},
        "original": {"type": "string"},
        "goals": {"type": "object", "additionalProperties": {"type": "number"}}
      },
      "required": ["id", "kind", "original", "goals"],
      "additionalProperties": false
    }
  },
  "required": ["status"],
  "additionalProperties": false
}`),
	}
	mcp.AddTool[awaitTuningActionInput, any](s.mcp, tool, noteSize(s.awaitTuningAction))
}

func (s *Server) awaitTuningAction(ctx context.Context, req *mcp.CallToolRequest, in awaitTuningActionInput) (*mcp.CallToolResult, any, error) {
	timeout := 45000
	if in.TimeoutMS != nil {
		timeout = *in.TimeoutMS
	}
	if timeout < 1 || timeout > 45000 {
		return nil, nil, newToolError("the wait duration is outside its allowed range.", "Use timeout_ms from 1 through 45000.")
	}
	result, err := s.tuning.AwaitAction(ctx, time.Duration(timeout)*time.Millisecond)
	if err != nil {
		if ctx.Err() != nil {
			noteOf(ctx).Cancelled()
			return nil, nil, ctx.Err()
		}
		if errors.Is(err, tuning.ErrAwaitActive) {
			return nil, nil, newToolError("another tuning action wait is already active.", "Let that wait finish, then call await_tuning_action again.")
		}
		return nil, nil, newToolError("the tuning action could not be retrieved.", "Start a tuning session, then call await_tuning_action again.")
	}
	sh := s.shapeOf(ctx, req)
	response, err := sh.build(result)
	if err != nil {
		return nil, nil, newToolError("the tuning action result could not be prepared.", "Call await_tuning_action again.")
	}
	if !sh.fits(response) {
		return nil, nil, newSizeError("the tuning action is too large to return.", "Start a new tuning session and call await_tuning_action again.")
	}
	return response, nil, nil
}

func (s *Server) addPublishTuningTry() {
	const title = "Measure and Publish a Tuning Rewrite"
	tool := &mcp.Tool{
		Name:        "publish_tuning_try",
		Title:       title,
		Description: "Return the complete rewritten Markdown for the current action ID and sequential pass (1–3). Always rewrite from the untouched action.original, not a previous try. Preserve every fact, requirement, and Immutable Term, and apply only action.goals. The server measures the inline rewrite through its normal local measurement and consent path, then sends the full selected text and scores to the browser. This tool never saves preferences.",
		Annotations: measureAnnotations(s.mode, title),
		InputSchema: mustSchema("publish_tuning_try input", `{
  "type": "object",
  "properties": {
    "action_id": {"type": "string", "minLength": 1, "maxLength": 64},
    "pass": {"type": "integer", "minimum": 1, "maximum": 3},
    "markdown": {"type": "string", "maxLength": 1048576}
  },
  "required": ["action_id", "pass", "markdown"],
  "additionalProperties": false
}`),
		OutputSchema: mustSchema("publish_tuning_try output", `{
  "type": "object",
  "properties": {
    "action_id": {"type": "string"},
    "pass": {"type": "integer"},
    "goals": {"type": "object", "additionalProperties": {"type": "number"}},
    "scores": {"type": "object", "additionalProperties": true},
    "setup": `+setupSchema+`
  },
  "required": ["action_id", "pass", "goals", "scores", "setup"],
  "additionalProperties": false
}`),
	}
	mcp.AddTool[publishTuningTryInput, any](s.mcp, tool, noteSize(s.publishTuningTry))
}

func (s *Server) publishTuningTry(ctx context.Context, req *mcp.CallToolRequest, in publishTuningTryInput) (*mcp.CallToolResult, any, error) {
	if len(in.Markdown) > maxDocumentBytes {
		return nil, nil, newSizeError("the rewritten Document is too large to measure.", "Publish a rewrite of at most 1 MiB.")
	}
	if strings.TrimSpace(in.Markdown) == "" {
		return nil, nil, newToolError("the rewritten Document is empty.", "Publish the complete rewritten Markdown from the untouched Original.")
	}
	if err := checkText(in.Markdown); err != nil {
		return nil, nil, err
	}

	var prompt *mcp.CallToolResult
	var response *mcp.CallToolResult
	_, pending, err := s.tuning.PublishTryWithPreflight(
		ctx,
		in.ActionID,
		in.Pass,
		in.Markdown,
		func(workCtx context.Context, markdown string) (tuning.TryMeasurement, error) {
			rendered, err := tuning.RenderMarkdown(markdown)
			if err != nil {
				return tuning.TryMeasurement{}, newToolError("the rewritten Document could not be rendered safely.", "Publish valid Markdown within the Document limit and try again.")
			}
			measured, err := s.measureRead(workCtx, req, "publish_tuning_try", measure.Input{Source: []byte(markdown)}, "", nil, nil)
			if err != nil {
				return tuning.TryMeasurement{}, err
			}
			if measured.prompt != nil {
				prompt = measured.prompt
				return tuning.TryMeasurement{Pending: true}, nil
			}
			payload := measure.BuildPayload(measured.Report, measured.Sets, measured.Preferences)
			return tuning.TryMeasurement{Scores: payload.Document, Setup: measured.setup, HTML: rendered}, nil
		},
		func(result tuning.TryResult) error {
			output := publishTuningTryResult{
				ActionID: result.ActionID,
				Pass:     result.Pass,
				Goals:    result.Goals,
				Scores:   result.Scores,
				Setup:    result.Setup,
			}
			sh := s.shapeOf(ctx, req)
			built, err := sh.build(output)
			if err != nil {
				return newToolError("the measured rewrite result could not be prepared.", "Publish a shorter rewrite and try again.")
			}
			if !sh.fits(built) {
				return newSizeError("the measured rewrite result is too large to return.", "Publish a shorter rewrite and try again.")
			}
			response = built
			return nil
		},
	)
	if err != nil {
		if ctx.Err() != nil {
			noteOf(ctx).Cancelled()
			return nil, nil, ctx.Err()
		}
		switch {
		case errors.Is(err, tuning.ErrNoActiveSession), errors.Is(err, tuning.ErrActionChanged):
			return nil, nil, newToolError("the tuning action is no longer active.", "Request a fresh rewrite from the current tuning page.")
		case errors.Is(err, tuning.ErrEventTooLarge):
			return nil, nil, newSizeError("the measured rewrite is too large to deliver to the browser.", "Publish a shorter rewrite and try again.")
		case errors.Is(err, tuning.ErrRewritePending), errors.Is(err, tuning.ErrPublishActive):
			return nil, nil, newToolError("another rewrite request or measurement is already active.", "Wait for it to finish before publishing another try.")
		case errors.Is(err, tuning.ErrPassOrder):
			return nil, nil, newToolError("the rewrite pass is out of order.", "Publish passes sequentially, beginning with pass 1.")
		case errors.Is(err, tuning.ErrPassLimit):
			return nil, nil, newToolError("the action cannot accept this rewrite pass.", "Request a fresh rewrite after three published attempts.")
		default:
			return nil, nil, err
		}
	}
	if pending {
		if prompt == nil {
			return nil, nil, newToolError("measurement is waiting for host approval.", "Complete the approval prompt in your MCP host, then retry this publish_tuning_try call.")
		}
		return prompt, nil, nil
	}
	return response, nil, nil
}
