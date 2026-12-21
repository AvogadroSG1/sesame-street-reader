package cmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

const secretMarker = "SECRET-TELEMETRY-MARKER-91c4"

// servingCommand is a stand-in for the mcp command: it carries the annotation
// that makes the root hooks treat it as a long-lived server.
func servingCommand(run func(cmd *cobra.Command) error) *cobra.Command {
	return &cobra.Command{
		Use:         "telemetry-serving",
		Annotations: map[string]string{telemetryServesAnnotation: "true"},
		RunE:        func(cmd *cobra.Command, _ []string) error { return run(cmd) },
	}
}

// runServing executes the serving command under the real root hooks and returns
// what it wrote to stderr.
func runServing(t *testing.T, run func(cmd *cobra.Command) error) (stderr string, err error) {
	t.Helper()
	serving := servingCommand(run)
	root := RootCommand()
	root.AddCommand(serving)
	var errOut bytes.Buffer
	root.SetErr(&errOut)
	root.SetOut(&bytes.Buffer{})
	root.SetArgs([]string{"telemetry-serving"})
	t.Cleanup(func() {
		root.RemoveCommand(serving)
		root.SetArgs(nil)
		root.SetErr(nil)
		root.SetOut(nil)
	})
	err = root.Execute()
	return errOut.String(), err
}

func countWarnings(stderr string) int {
	return strings.Count(stderr, "telemetry")
}

func TestServingCommandContinuesWithoutTelemetryWhenSetupFails(t *testing.T) {
	previous := telemetrySetup
	telemetrySetup = func(context.Context, telemetryOptions) (func(context.Context) error, error) {
		return nil, errors.New(secretMarker)
	}
	t.Cleanup(func() { telemetrySetup = previous })

	ran := false
	stderr, err := runServing(t, func(*cobra.Command) error { ran = true; return nil })
	if err != nil || !ran {
		t.Fatalf("serving command ran = %v with error %v, want it to run and succeed", ran, err)
	}
	if got := strings.Count(strings.TrimSpace(stderr), "\n") + 1; got != 1 || !strings.HasPrefix(stderr, "warning: telemetry") {
		t.Errorf("stderr = %q, want exactly one generic telemetry warning", stderr)
	}
	if strings.Contains(stderr, secretMarker) {
		t.Errorf("the warning leaks the raw error: %q", stderr)
	}
}

func TestOrdinaryCommandStillFailsWhenTelemetrySetupFails(t *testing.T) {
	previous := telemetrySetup
	telemetrySetup = func(context.Context, telemetryOptions) (func(context.Context) error, error) {
		return nil, errors.New(secretMarker)
	}
	t.Cleanup(func() { telemetrySetup = previous })
	if err := executeRoot(t, "analyze", "missing.txt"); err == nil || !strings.Contains(err.Error(), secretMarker) {
		t.Fatalf("Execute() error = %v, want the setup error returned as before", err)
	}
}

// stallingExporter counts shutdowns, records their deadline and can block.
type stallingExporter struct {
	*tracetest.InMemoryExporter
	calls    atomic.Int32
	deadline atomic.Value
	stall    chan struct{}
	err      error
}

func (e *stallingExporter) Shutdown(ctx context.Context) error {
	e.calls.Add(1)
	if d, ok := ctx.Deadline(); ok {
		e.deadline.Store(d)
	}
	if e.stall != nil {
		<-e.stall
	}
	return e.err
}

type recordingReader struct {
	*sdkmetric.ManualReader
	deadline atomic.Value
	calls    atomic.Int32
}

func (r *recordingReader) Shutdown(ctx context.Context) error {
	r.calls.Add(1)
	if d, ok := ctx.Deadline(); ok {
		r.deadline.Store(d)
	}
	return r.ManualReader.Shutdown(ctx)
}

func TestServingShutdownSharesOneBudgetAndFlushesOnce(t *testing.T) {
	exporter := &stallingExporter{InMemoryExporter: tracetest.NewInMemoryExporter(), err: errors.New(secretMarker)}
	reader := &recordingReader{ManualReader: sdkmetric.NewManualReader()}
	telemetrySetupOptions = telemetryOptions{SpanExporter: exporter, MetricReader: reader}
	t.Cleanup(func() { telemetrySetupOptions = telemetryOptions{} })

	stderr, err := runServing(t, func(cmd *cobra.Command) error {
		// An export failure reported by the SDK, twice.
		otel.Handle(errors.New(secretMarker))
		otel.Handle(errors.New(secretMarker))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if exporter.calls.Load() != 1 || reader.calls.Load() != 1 {
		t.Errorf("shutdowns: exporter %d, reader %d, want one flush each and no second flush", exporter.calls.Load(), reader.calls.Load())
	}
	traceDeadline, _ := exporter.deadline.Load().(time.Time)
	metricDeadline, _ := reader.deadline.Load().(time.Time)
	if traceDeadline.IsZero() || !traceDeadline.Equal(metricDeadline) {
		t.Errorf("deadlines differ: trace %v, metrics %v, want one shared deadline", traceDeadline, metricDeadline)
	}
	if countWarnings(stderr) != 1 || strings.Contains(stderr, secretMarker) {
		t.Errorf("stderr = %q, want one generic telemetry warning across export and shutdown failures", stderr)
	}
}

func TestServingShutdownEndsWhenTheCollectorStalls(t *testing.T) {
	stall := make(chan struct{})
	t.Cleanup(func() { close(stall) })
	exporter := &stallingExporter{InMemoryExporter: tracetest.NewInMemoryExporter(), stall: stall}
	telemetrySetupOptions = telemetryOptions{SpanExporter: exporter, MetricReader: sdkmetric.NewManualReader()}
	previous := telemetryShutdownBudget
	telemetryShutdownBudget = 200 * time.Millisecond
	t.Cleanup(func() { telemetrySetupOptions = telemetryOptions{}; telemetryShutdownBudget = previous })

	start := time.Now()
	stderr, err := runServing(t, func(*cobra.Command) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("the command took %v with a stalled collector, want it to end at the budget", elapsed)
	}
	if countWarnings(stderr) != 1 {
		t.Errorf("stderr = %q, want one generic warning", stderr)
	}
	if telemetryShutdown != nil {
		t.Error("the default finalizer would flush a second time")
	}
}

func TestDefaultBudgetIsFiveSeconds(t *testing.T) {
	if telemetryShutdownBudget != 5*time.Second {
		t.Fatalf("telemetryShutdownBudget = %v, want 5s", telemetryShutdownBudget)
	}
}

func TestSanitizingExporterKeepsOnlyTheAllowlist(t *testing.T) {
	inner := &stallingExporter{InMemoryExporter: tracetest.NewInMemoryExporter()}
	exporter := sanitizeSpans(retainingExporter{InMemoryExporter: inner.InMemoryExporter})
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	_, span := provider.Tracer("t").Start(context.Background(), "tools/call measure_document",
		trace.WithAttributes(
			attribute.String("mcp.method.name", "tools/call"),
			attribute.String("gen_ai.tool.name", "measure_document"),
			attribute.String("ssr.mcp.outcome", "tool_error"),
			attribute.String("error.type", "tool_error"),
			attribute.String("path", secretMarker),
			attribute.Int("cogload.syntax.sentences", 9),
		),
		trace.WithLinks(trace.Link{SpanContext: trace.NewSpanContext(trace.SpanContextConfig{})}))
	span.RecordError(errors.New(secretMarker))
	span.AddEvent(secretMarker)
	span.SetStatus(codes.Error, secretMarker)
	span.End()

	spans := inner.GetSpans()
	if len(spans) != 1 {
		t.Fatalf("exported %d spans, want 1", len(spans))
	}
	got := spans[0]
	keys := map[string]bool{}
	for _, kv := range got.Attributes {
		keys[string(kv.Key)] = true
	}
	if len(keys) != 4 || !keys["mcp.method.name"] || !keys["gen_ai.tool.name"] || !keys["ssr.mcp.outcome"] || !keys["error.type"] {
		t.Errorf("attributes = %v, want exactly the four allowlisted keys", got.Attributes)
	}
	if len(got.Events) != 0 || len(got.Links) != 0 || got.Status.Description != "" || got.Status.Code != codes.Error {
		t.Errorf("events %d links %d status %+v, want none, none and an Error status with no description", len(got.Events), len(got.Links), got.Status)
	}
	if strings.Contains(got.Name, secretMarker) {
		t.Errorf("span name leaks: %q", got.Name)
	}
}
