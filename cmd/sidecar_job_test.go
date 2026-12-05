package cmd

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel/codes"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
)

// jobFallbackClient is a started sidecar that reports a Job Object failure.
type jobFallbackClient struct {
	recordingSidecarClient
	jobErr error
}

func (c *jobFallbackClient) JobFallbackErr() error {
	return c.jobErr
}

// startSyntaxWith runs startSyntax against client with an in-memory span
// exporter, stops it, and returns the cogload.syntax.start span.
func startSyntaxWith(t *testing.T, client syntaxSidecarClient) sdktrace.ReadOnlySpan {
	t.Helper()
	ctx := context.Background()
	exporter := tracetest.NewInMemoryExporter()
	shutdown, err := setupTelemetry(ctx, telemetryOptions{
		SpanExporter: exporter,
		MetricReader: sdkmetric.NewManualReader(),
	})
	if err != nil {
		t.Fatalf("setupTelemetry() error = %v", err)
	}
	t.Cleanup(func() { _ = shutdown(ctx) })

	original := connectSidecar
	connectSidecar = func(context.Context, sidecar.Config) (syntaxSidecarClient, error) {
		return client, nil
	}
	t.Cleanup(func() { connectSidecar = original })
	t.Setenv(sidecarPythonEnv, "fake-python")

	_, stop := startSyntax(ctx)
	stop()

	for _, span := range exporter.GetSpans().Snapshots() {
		if span.Name() == "cogload.syntax.start" {
			return span
		}
	}
	t.Fatalf("no cogload.syntax.start span exported: %v", exporter.GetSpans())
	return nil
}

func TestStartSyntaxRecordsJobFallbackWithoutFailingTheSpan(t *testing.T) {
	jobErr := errors.New("assign the sidecar to its Job Object: access denied")
	client := &jobFallbackClient{jobErr: jobErr}
	span := startSyntaxWith(t, client)

	if span.Status().Code != codes.Unset {
		t.Fatalf("span status = %+v, want it left unset", span.Status())
	}
	events := span.Events()
	if len(events) != 1 {
		t.Fatalf("span has %d events, want the job fallback recorded once: %+v", len(events), events)
	}
	if events[0].Name != "exception" {
		t.Fatalf("event name = %q, want an exception event", events[0].Name)
	}
	attrs := map[string]string{}
	for _, kv := range events[0].Attributes {
		attrs[string(kv.Key)] = kv.Value.String()
	}
	if attrs["exception.message"] != jobErr.Error() {
		t.Fatalf("exception.message = %q, want %q", attrs["exception.message"], jobErr.Error())
	}
	if attrs["cogload.syntax.job_fallback"] != "true" {
		t.Fatalf("event attributes = %v, want cogload.syntax.job_fallback=true", attrs)
	}
	if client.closes != 1 {
		t.Fatalf("client closed %d times, want 1", client.closes)
	}
}

func TestStartSyntaxRecordsNothingWhenTheJobObjectWorks(t *testing.T) {
	span := startSyntaxWith(t, &jobFallbackClient{})
	if span.Status().Code != codes.Unset {
		t.Fatalf("span status = %+v, want it left unset", span.Status())
	}
	if events := span.Events(); len(events) != 0 {
		t.Fatalf("span events = %+v, want none", events)
	}
}

func TestStartSyntaxIgnoresClientsWithoutJobFallbackReport(t *testing.T) {
	span := startSyntaxWith(t, &recordingSidecarClient{})
	if span.Status().Code != codes.Unset || len(span.Events()) != 0 {
		t.Fatalf("span status = %+v, events = %+v; want neither", span.Status(), span.Events())
	}
}

func TestConnectSidecarReportsAStartFailureWithoutAClient(t *testing.T) {
	client, err := connectSidecar(context.Background(), sidecar.Config{Python: "/nonexistent/python", UseDaemon: false})
	if err == nil || !strings.Contains(err.Error(), "/nonexistent/python") {
		t.Fatalf("connectSidecar() error = %v, want the missing interpreter reported", err)
	}
	if client != nil {
		t.Fatalf("connectSidecar() client = %#v, want a nil interface", client)
	}
}

func TestSidecarConfigReadsDaemonEnvWhenHonored(t *testing.T) {
	t.Setenv(sidecarNoDaemonEnv, "")
	t.Setenv(sidecarIdleTimeoutEnv, "30")
	got := sidecarConfig("py", true)
	want := sidecar.Config{Python: "py", UseDaemon: true, IdleTimeout: 30 * time.Second}
	if got != want {
		t.Fatalf("sidecarConfig(true) = %+v, want %+v", got, want)
	}
}

func TestSidecarConfigIgnoresDaemonEnvWhenNotHonored(t *testing.T) {
	for _, env := range []struct{ noDaemon, idle string }{
		{"0", "not-a-duration"},
		{"", "30"},
		{"1", "5m"},
	} {
		t.Setenv(sidecarNoDaemonEnv, env.noDaemon)
		t.Setenv(sidecarIdleTimeoutEnv, env.idle)
		got := sidecarConfig("py", false)
		if want := (sidecar.Config{Python: "py"}); got != want {
			t.Errorf("sidecarConfig(false) with %+v = %+v, want stdio with defaults %+v", env, got, want)
		}
	}
}

func TestDaemonEnvIsHonoredEverywhereButWindows(t *testing.T) {
	if want := runtime.GOOS != "windows"; honorSidecarDaemonEnv != want {
		t.Fatalf("honorSidecarDaemonEnv = %t on %s, want %t", honorSidecarDaemonEnv, runtime.GOOS, want)
	}
}
