package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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
		Description: "Open a local browser session for the shipped Maple Library Original. The read-only page does not write preferences or project files. It requires a browser that can reach the MCP host's loopback interface. If automatic browser launch fails, open the returned URL manually.",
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
