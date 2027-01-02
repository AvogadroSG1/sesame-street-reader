package mcpserver

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

// The telemetry names of decision 19. Tool and outcome are the only variable
// labels, and no other attribute may ever be added to a call span or a metric.
const (
	metricCalls    = "ssr.mcp.calls"
	metricActive   = "ssr.mcp.calls.active"
	metricDuration = "mcp.server.operation.duration"
	metricResult   = "ssr.mcp.result.size"
	metricText     = "ssr.mcp.text.size"

	attrMethod  = "mcp.method.name"
	attrTool    = "gen_ai.tool.name"
	attrOutcome = "ssr.mcp.outcome"
	attrError   = "error.type"

	toolsCallMethod = "tools/call"
	unknownTool     = "unknown"

	// drainWait bounds how long Run waits for attempts that are still finishing
	// their accounting after the host went away.
	drainWait = 3 * time.Second
)

// The eight outcomes of decision 19, in the order they are tried.
const (
	outcomeCancelled     = "cancelled"
	outcomeProtocolError = "protocol_error"
	outcomeSizeError     = "size_error"
	outcomeToolError     = "tool_error"
	outcomeInputRequired = "input_required"
	outcomeIndexPage     = "index_page"
	outcomeSections      = "sections_omitted"
	outcomeComplete      = "complete"
)

// toolNames are the registered tools. Any other name is reported as unknown, so
// a caller's text never becomes a label.
var toolNames = map[string]bool{
	"measure_document": true, "measure_sections": true, "list_target_values": true,
	"list_vocabulary_sets": true, "update_target_values": true, "read_workflow": true,
	"start_tuning_session": true, "await_tuning_action": true, "publish_tuning_try": true,
}

// callTelemetry holds the instruments, created once per server.
type callTelemetry struct {
	tracer   trace.Tracer
	calls    metric.Int64Counter
	active   metric.Int64UpDownCounter
	duration metric.Float64Histogram
	result   metric.Int64Histogram
	text     metric.Int64Histogram
}

// newCallTelemetry builds the instruments from the shared tracer and meter. A
// nil tracer or meter falls back to the global provider, which is silent until a
// command installs one. A failure to create an instrument leaves it a no-op: the
// server never fails for telemetry.
func newCallTelemetry(tracer trace.Tracer, meter metric.Meter) *callTelemetry {
	if tracer == nil {
		tracer = otel.Tracer(instrumentationName)
	}
	if meter == nil {
		meter = otel.Meter(instrumentationName)
	}
	t := &callTelemetry{tracer: tracer}
	t.calls, _ = meter.Int64Counter(metricCalls, metric.WithUnit("{call}"), metric.WithDescription("Finished tools/call attempts."))
	t.active, _ = meter.Int64UpDownCounter(metricActive, metric.WithUnit("{call}"), metric.WithDescription("tools/call attempts being handled."))
	t.duration, _ = meter.Float64Histogram(metricDuration, metric.WithUnit("s"),
		metric.WithDescription("Time from dispatch to a prepared response."),
		metric.WithExplicitBucketBoundaries(0.01, 0.02, 0.05, 0.1, 0.2, 0.5, 1, 2, 5, 10, 30, 60, 120, 300))
	sizes := []float64{256, 1024, 4096, 16384, 20480, 32768, 65536, 262144}
	t.result, _ = meter.Int64Histogram(metricResult, metric.WithUnit("By"), metric.WithDescription("Bytes of the prepared JSON result."), metric.WithExplicitBucketBoundaries(sizes...))
	t.text, _ = meter.Int64Histogram(metricText, metric.WithUnit("By"), metric.WithDescription("UTF-8 bytes of the decoded text copy."), metric.WithExplicitBucketBoundaries(sizes...))
	return t
}

// callNote carries what the code that does the work knows about one attempt and
// the response cannot say: a size limit, a cancellation, a page or an omission.
// Typed notes replace any reading of error messages.
type callNote struct {
	mu        sync.Mutex
	cancelled bool
	size      bool
	page      bool
	omitted   bool
}

func (n *callNote) mark(field *bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	*field = true
}

type noteFacts struct{ cancelled, size, page, omitted bool }

func (n *callNote) snapshot() noteFacts {
	n.mu.Lock()
	defer n.mu.Unlock()
	return noteFacts{cancelled: n.cancelled, size: n.size, page: n.page, omitted: n.omitted}
}

// Cancelled records that cancellation stopped the work.
func (n *callNote) Cancelled() { n.mark(&n.cancelled) }

// SizeLimit records that a size limit prevented a valid success.
func (n *callNote) SizeLimit() { n.mark(&n.size) }

// IndexPage records an index page with a continuation or a start above zero.
func (n *callNote) IndexPage() { n.mark(&n.page) }

// Omitted records a detail result that lists omitted Sections.
func (n *callNote) Omitted() { n.mark(&n.omitted) }

type noteKey struct{}

// noteOf returns the attempt's note. Code reached outside a dispatched call gets
// a private one, so it never has to check.
func noteOf(ctx context.Context) *callNote {
	if note, ok := ctx.Value(noteKey{}).(*callNote); ok {
		return note
	}
	return &callNote{}
}

// toolLabel is the registered tool name of a call, or unknown.
func toolLabel(req mcp.Request) string {
	if call, ok := req.(*mcp.CallToolRequest); ok && mcp.HasParams(req) && toolNames[call.Params.Name] {
		return call.Params.Name
	}
	return unknownTool
}

// observeCalls starts one independent server trace for each dispatched
// tools/call, before validation, and finishes it exactly once when the response
// is ready and before it is written. It is the outermost middleware, so it sees
// the final result and the errors of every layer under it.
func (s *Server) observeCalls(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		if method != toolsCallMethod {
			return next(ctx, method, req)
		}
		tool := toolLabel(req)
		base := []attribute.KeyValue{attribute.String(attrMethod, toolsCallMethod), attribute.String(attrTool, tool)}
		// A new root ignores any span or baggage in the incoming context. The
		// request context itself is kept, so cancellation and deadlines still apply.
		ctx, span := s.tel.tracer.Start(ctx, "tools/call "+tool,
			trace.WithNewRoot(), trace.WithSpanKind(trace.SpanKindServer), trace.WithAttributes(base...))
		note := &callNote{}
		ctx = context.WithValue(ctx, noteKey{}, note)
		start := time.Now()
		accounting := context.WithoutCancel(ctx)
		s.tel.active.Add(accounting, 1, metric.WithAttributes(base...))
		s.inflight.Add(1)

		var (
			result  mcp.Result
			err     error
			settled bool
		)
		// One cleanup path for returns, failures, cancellation and panics.
		defer func() {
			defer s.inflight.Done()
			s.finishCall(accounting, span, base, start, s.shapeOf(ctx, req), note, ctx.Err(), result, err, settled)
		}()
		result, err = next(ctx, method, req)
		settled = true
		return result, err
	}
}

// finishCall chooses the outcome and records the span and the measurements.
func (s *Server) finishCall(ctx context.Context, span trace.Span, base []attribute.KeyValue, start time.Time, sh shape, note *callNote, ctxErr error, result mcp.Result, err error, settled bool) {
	res, _ := result.(*mcp.CallToolResult)
	notes := note.snapshot()

	var outcome string
	switch {
	case !settled:
		outcome = outcomeProtocolError
	case err != nil:
		var wire *jsonrpc.Error
		if ctxErr != nil && !errors.As(err, &wire) {
			outcome = outcomeCancelled
		} else {
			outcome = outcomeProtocolError
		}
	case res != nil && res.IsError && notes.cancelled:
		outcome = outcomeCancelled
	case res != nil && res.IsError && notes.size:
		outcome = outcomeSizeError
	case res != nil && res.IsError:
		outcome = outcomeToolError
	case res != nil && (res.InputRequests != nil || res.RequestState != ""):
		outcome = outcomeInputRequired
	case notes.page:
		outcome = outcomeIndexPage
	case notes.omitted:
		outcome = outcomeSections
	default:
		outcome = outcomeComplete
	}

	labelled := append(append([]attribute.KeyValue(nil), base...), attribute.String(attrOutcome, outcome))
	span.SetAttributes(attribute.String(attrOutcome, outcome))
	switch outcome {
	case outcomeProtocolError, outcomeSizeError, outcomeToolError:
		span.SetAttributes(attribute.String(attrError, outcome))
		span.SetStatus(codes.Error, "")
	}
	// The span ends last, after every measurement of the attempt is recorded, so
	// whoever sees the finished span also sees the finished accounting.
	defer span.End()

	s.tel.active.Add(ctx, -1, metric.WithAttributes(base...))
	s.tel.calls.Add(ctx, 1, metric.WithAttributes(labelled...))
	s.tel.duration.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(labelled...))
	if res == nil || err != nil {
		return
	}
	resultBytes, textBytes := sh.sizes(res)
	s.tel.result.Record(ctx, int64(resultBytes), metric.WithAttributes(labelled...))
	if hasText(res) {
		s.tel.text.Record(ctx, int64(textBytes), metric.WithAttributes(labelled...))
	}
}

// hasText reports whether the result carries a text block, even an empty one.
func hasText(res *mcp.CallToolResult) bool {
	for _, content := range res.Content {
		if _, ok := content.(*mcp.TextContent); ok {
			return true
		}
	}
	return false
}
