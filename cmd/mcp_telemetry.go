package cmd

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// telemetryServesAnnotation marks a long-lived command that serves a host and
// handles private content, such as mcp. The root hooks treat it differently from
// a one-shot command: telemetry problems never stop it, only the allowlisted
// attributes are exported, and it has one bounded owner for its final flush.
const telemetryServesAnnotation = "ssr.telemetry.serves"

// telemetryShutdownBudget is the one deadline both providers share to flush and
// stop. The command exits when it expires, even if a collector stalls.
var telemetryShutdownBudget = 5 * time.Second

// telemetryServing is set by PersistentPreRunE for the executing command.
var telemetryServing bool

// telemetryWarning allows at most one generic stderr warning per process, shared
// by setup, export and final-flush failures.
var telemetryWarning struct {
	mu     sync.Mutex
	warned bool
	out    io.Writer
}

func servesTelemetry(cmd *cobra.Command) bool {
	return cmd.Annotations[telemetryServesAnnotation] == "true"
}

// beginServingTelemetry resets the warning allowance, points warnings at the
// command's stderr and routes SDK export errors to the same one warning.
func beginServingTelemetry(cmd *cobra.Command) {
	telemetryWarning.mu.Lock()
	telemetryWarning.warned = false
	telemetryWarning.out = cmd.ErrOrStderr()
	telemetryWarning.mu.Unlock()
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(error) { warnTelemetry() }))
}

// warnTelemetry writes the generic warning the first time and does nothing
// after. It never includes the underlying error, which may hold request content.
func warnTelemetry() {
	telemetryWarning.mu.Lock()
	defer telemetryWarning.mu.Unlock()
	if telemetryWarning.warned || telemetryWarning.out == nil {
		return
	}
	telemetryWarning.warned = true
	_, _ = io.WriteString(telemetryWarning.out, "warning: telemetry export is unavailable; the server keeps running without it.\n")
}

// finishServingTelemetry ends the command span, then flushes and stops both
// providers under one deadline in a fresh context. A stalled collector cannot
// keep the process alive past the deadline.
func finishServingTelemetry(budget time.Duration) {
	if telemetryCommandSpan != nil {
		telemetryCommandSpan.End()
		telemetryCommandSpan = nil
	}
	finalFlush := telemetryShutdown
	telemetryShutdown = nil
	if finalFlush == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- finalFlush(ctx) }()
	select {
	case err := <-done:
		if err != nil {
			warnTelemetry()
		}
	case <-ctx.Done():
		warnTelemetry()
	}
}

// allowedSpanAttributes are the only attributes a server span may export.
var allowedSpanAttributes = map[attribute.Key]bool{
	"mcp.method.name":  true,
	"gen_ai.tool.name": true,
	"ssr.mcp.outcome":  true,
	"error.type":       true,
}

// sanitizeSpans wraps an exporter so that every span leaves with only the
// allowlisted attributes, no events, no links and no status description. This
// holds for spans other packages start under a call, whatever they record.
func sanitizeSpans(next sdktrace.SpanExporter) sdktrace.SpanExporter {
	return sanitizingExporter{SpanExporter: next}
}

type sanitizingExporter struct{ sdktrace.SpanExporter }

func (e sanitizingExporter) ExportSpans(ctx context.Context, spans []sdktrace.ReadOnlySpan) error {
	clean := make([]sdktrace.ReadOnlySpan, len(spans))
	for i, span := range spans {
		clean[i] = sanitizedSpan{ReadOnlySpan: span}
	}
	return e.SpanExporter.ExportSpans(ctx, clean)
}

type sanitizedSpan struct{ sdktrace.ReadOnlySpan }

func (s sanitizedSpan) Attributes() []attribute.KeyValue {
	var kept []attribute.KeyValue
	for _, kv := range s.ReadOnlySpan.Attributes() {
		if allowedSpanAttributes[kv.Key] {
			kept = append(kept, kv)
		}
	}
	return kept
}

func (sanitizedSpan) Events() []sdktrace.Event { return nil }
func (sanitizedSpan) Links() []sdktrace.Link   { return nil }
func (sanitizedSpan) DroppedEvents() int       { return 0 }
func (sanitizedSpan) DroppedLinks() int        { return 0 }

func (s sanitizedSpan) Status() sdktrace.Status {
	status := s.ReadOnlySpan.Status()
	status.Description = ""
	return status
}
