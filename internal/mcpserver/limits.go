package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The result size limits of decision 18. Both are inclusive and both apply to
// every capped tool.
const (
	// MaxResultBytes is the 64 KiB limit on the UTF-8 JSON `result` value.
	MaxResultBytes = 65536
	// MaxTextBytes is the 20 KiB limit on the decoded text block.
	MaxTextBytes = 20480

	// maxErrorMessageBytes bounds the message of a JSON-RPC error the SDK raises
	// before a handler runs, such as an unknown tool name it would echo.
	maxErrorMessageBytes = 1024
)

// cappedTools are the tools that obey the limits. read_workflow is exempt and
// never appears here. Each later tool adds its name when it registers.
var cappedTools = map[string]bool{"measure_document": true, "measure_sections": true, "list_target_values": true, "list_vocabulary_sets": true, "update_target_values": true, "start_tuning_session": true, "await_tuning_action": true, "publish_tuning_try": true}

// resultTypeExtra is what the SDK appends to every result of the 2026-07-28
// protocol after the middleware has run: `"resultType":"complete"` and a comma.
const resultTypeExtra = `,"resultType":"complete"`

// resultTypeInputRequiredExtra is the same for a result that asks the host for
// input, which a consent prompt does.
const resultTypeInputRequiredExtra = `,"resultType":"input_required"`

// Replacement hints. They are fixed text: they echo no argument and no oversized
// detail, so they fit whatever overflowed.
const (
	errorTooLargeHint  = "The error message was too large to return and was omitted. Check the arguments against the tool's input schema, shorten any long value, and call the tool again."
	resultTooLargeHint = "The result is too large to return. Measure a smaller excerpt of the Document and call the tool again."
	rpcTooLargeHint    = "The request was rejected and its message was too long to return. Call tools/list for the tool names and check the request."
	lastResortHint     = "The result is too large to return."
)

// shape is what the host will receive around one tool result: the protocol the
// call speaks and the fields the server adds. It sizes and builds results as
// the host sees them, SDK fields and both copies included.
type shape struct {
	modern bool
	impl   *mcp.Implementation
	extra  mcp.Meta
	// note receives the typed facts telemetry needs about this attempt.
	note *callNote
}

// shapeOf reads the protocol a call speaks. A request carrying the 2026-07-28
// per-request `_meta` makes the SDK add `resultType` and the server information
// to the result after the middleware. Version strings are dates, so they order
// as text.
func (s *Server) shapeOf(ctx context.Context, req mcp.Request) shape {
	sh := shape{impl: s.impl, extra: s.cfg.ResultMeta, note: noteOf(ctx)}
	if call, ok := req.(*mcp.CallToolRequest); ok && mcp.HasParams(req) {
		if version, _ := call.Params.GetMeta()[mcp.MetaKeyProtocolVersion].(string); version >= "2026-07-28" {
			sh.modern = true
		}
	}
	return sh
}

// finalize adds the `_meta` fields the host will see. It sets only absent keys,
// so the SDK's own annotation afterwards changes nothing.
func (sh shape) finalize(res *mcp.CallToolResult, withExtra bool) {
	set := func(key string, value any) {
		if res.Meta == nil {
			res.Meta = mcp.Meta{}
		}
		if _, present := res.Meta[key]; !present {
			res.Meta[key] = value
		}
	}
	if withExtra {
		for key, value := range sh.extra {
			set(key, value)
		}
	}
	if sh.modern {
		set(mcp.MetaKeyServerInfo, sh.impl)
	}
}

// sizes returns the two counts decision 18 defines: the UTF-8 bytes of the
// encoded result, and of the decoded text of its text blocks. The encoded count
// includes what the SDK adds after the middleware.
func (sh shape) sizes(res *mcp.CallToolResult) (result, text int) {
	encoded, err := json.Marshal(res)
	if err != nil {
		return MaxResultBytes + 1, MaxTextBytes + 1
	}
	result = len(encoded)
	if sh.modern {
		result += len(resultTypeExtra)
		if res.InputRequests != nil || res.RequestState != "" {
			// The SDK labels a result that asks for input differently.
			result += len(resultTypeInputRequiredExtra) - len(resultTypeExtra)
		}
	}
	for _, content := range res.Content {
		if block, ok := content.(*mcp.TextContent); ok {
			text += len(block.Text)
		}
	}
	return result, text
}

// fits reports whether both inclusive limits hold.
func (sh shape) fits(res *mcp.CallToolResult) bool {
	result, text := sh.sizes(res)
	return result <= MaxResultBytes && text <= MaxTextBytes
}

// build returns a success result for payload: compact JSON as the structured
// content and as the one text block, plus the fields the host will see. Handlers
// of capped tools build every success this way and check it with fits.
func (sh shape) build(payload any) (*mcp.CallToolResult, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshaling output: %w", err)
	}
	res := &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: string(encoded)}},
		StructuredContent: json.RawMessage(encoded),
	}
	sh.finalize(res, true)
	return res, nil
}

// errorResult is an isError result with one text block.
func errorResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

// replacement returns hint as an error result that fits both limits with the
// fields the host will see. The test-only metadata stays only when it still
// leaves room.
func (sh shape) replacement(hint string) *mcp.CallToolResult {
	for _, withExtra := range []bool{true, false} {
		res := errorResult(hint)
		sh.finalize(res, withExtra)
		if sh.fits(res) {
			return res
		}
	}
	res := errorResult(lastResortHint)
	if sh.modern {
		res.Meta = mcp.Meta{mcp.MetaKeyServerInfo: sh.impl}
	}
	return res
}

// boundResults checks every result of a capped tool against both limits after
// the handler, and the errors the SDK raises before it. An oversized error is
// replaced by a fixed hint that echoes nothing. A success that cannot fit is
// replaced by a size error. JSON is never cut. A handler packs its own success
// to fit, so the success branch is a net under it.
func (s *Server) boundResults(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		result, err := next(ctx, method, req)
		if method != "tools/call" {
			return result, err
		}
		if err != nil {
			return result, boundRPCError(err)
		}
		res, ok := result.(*mcp.CallToolResult)
		call, isCall := req.(*mcp.CallToolRequest)
		if !ok || res == nil || !isCall || !mcp.HasParams(req) || !cappedTools[call.Params.Name] {
			return result, err
		}
		sh := s.shapeOf(ctx, req)
		sh.finalize(res, true)
		if sh.fits(res) {
			return res, nil
		}
		if res.IsError {
			return sh.replacement(errorTooLargeHint), nil
		}
		// A size limit stopped an otherwise valid success.
		sh.note.SizeLimit()
		return sh.replacement(resultTooLargeHint), nil
	}
}

// boundRPCError keeps a JSON-RPC error from a tool call short. The SDK echoes
// the tool name of an unknown tool, so a long name would make a long error. The
// code, which names the failure category, is kept.
func boundRPCError(err error) error {
	var wire *jsonrpc.Error
	if !errors.As(err, &wire) {
		return err
	}
	if len(wire.Message) <= maxErrorMessageBytes && len(wire.Data) <= maxErrorMessageBytes {
		return err
	}
	return &jsonrpc.Error{Code: wire.Code, Message: rpcTooLargeHint}
}
