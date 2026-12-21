package syntaxsidecar

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
)

func TestUseSidecarDaemon(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  bool
	}{
		{"", true},
		{"0", true},
		{"1", false},
		{"true", false},
		{"TRUE", false},
		{"yes", false},
		{"YES", false},
		{" false ", true},
		{" YeS ", false},
	} {
		t.Setenv(NoDaemonEnv, tt.value)
		if got := useDaemon(hostenv.Env{}); got != tt.want {
			t.Errorf("useDaemon(hostenv.Env{}) with %q = %t, want %t", tt.value, got, tt.want)
		}
	}
}

func TestSidecarIdleTimeout(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  time.Duration
	}{
		{"", 0},
		{"30", 30 * time.Second},
		{"5m", 5 * time.Minute},
		{" 2s ", 2 * time.Second},
		{"0", 0},
		{"-1", 0},
		{"-2s", 0},
		{"invalid", 0},
		{"18446744074", 0},
	} {
		t.Setenv(IdleTimeoutEnv, tt.value)
		if got := idleTimeout(hostenv.Env{}); got != tt.want {
			t.Errorf("idleTimeout(hostenv.Env{}) with %q = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func TestLazySidecarStopCancelsAndClosesUnclaimedClient(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := &recordingSidecarClient{}
	started := make(chan struct{})
	parser := prestartSidecar(ctx, nil, func(ctx context.Context) (Client, error) {
		close(started)
		<-ctx.Done()
		// Simulate a successful connection racing cancellation.
		return client, nil
	})
	<-started
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		parser.stop()
		parser.stop()
	}()
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("stop did not cancel and join sidecar startup")
	}
	if client.closes != 1 {
		t.Errorf("client closed %d times, want 1", client.closes)
	}
}

func TestResolveSidecarPythonUsesInstalledUserSidecar(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(PythonEnv, "")
	t.Setenv(ModelCacheEnv, "") // restored after Windows sets it
	t.Setenv(DataDirEnv, dataDir)

	want := VenvPythonFor(GOOS, filepath.Join(dataDir, "sesame-street-reader", "sidecar", ".venv"))
	if err := os.MkdirAll(filepath.Dir(want), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(want, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if got, _ := ResolvePython(hostenv.Env{}, ""); got != want {
		t.Fatalf("resolveSidecarPython() = %q, want %q", got, want)
	}
}

func TestResolveSidecarPythonPrefersEnvVarOverInstalledSidecar(t *testing.T) {
	dataDir := t.TempDir()
	installed := VenvPythonFor(GOOS, filepath.Join(dataDir, "sesame-street-reader", "sidecar", ".venv"))
	if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	const override = "/custom/venv/bin/python"
	t.Setenv(PythonEnv, override)
	t.Setenv(DataDirEnv, dataDir)

	if got, _ := ResolvePython(hostenv.Env{}, ""); got != override {
		t.Fatalf("resolveSidecarPython() = %q, want %q", got, override)
	}
}

func TestResolveSidecarPythonIgnoresDirectoryAtCandidatePath(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(PythonEnv, "")
	t.Setenv(ModelCacheEnv, "")
	t.Setenv(DataDirEnv, dataDir)

	candidate := VenvPythonFor(GOOS, filepath.Join(dataDir, "sesame-street-reader", "sidecar", ".venv"))
	if err := os.MkdirAll(candidate, 0o755); err != nil {
		t.Fatal(err)
	}

	if got, _ := ResolvePython(hostenv.Env{}, ""); got != "" {
		t.Fatalf("resolveSidecarPython() = %q, want empty string", got)
	}
}

type recordingSidecarClient struct {
	sentences []string
	spans     [][]sidecar.Span
	codeSpans [][]sidecar.Span
	closes    int
}

func (c *recordingSidecarClient) ParseWithSpans(_ context.Context, sentences []string, spans, codeSpans [][]sidecar.Span) ([]sidecar.Result, error) {
	c.sentences = append([]string(nil), sentences...)
	copySpans := func(source [][]sidecar.Span) [][]sidecar.Span {
		out := make([][]sidecar.Span, len(source))
		for i := range source {
			out[i] = append([]sidecar.Span(nil), source[i]...)
		}
		return out
	}
	c.spans = copySpans(spans)
	c.codeSpans = copySpans(codeSpans)
	return []sidecar.Result{{
		ActionUnits:        2,
		TUnits:             []sidecar.TUnit{{Clauses: 1, Start: 0, End: 4}},
		InlineEnumerations: []sidecar.InlineEnumeration{{Start: 2, End: 5, Items: 3}},
		Entities:           []sidecar.EntitySpan{{Text: "Slack", Normalized: "slack", Start: 10, End: 15, Score: 0.9}},
		GlinerError:        "inference failed",
		NsubjSpan:          &sidecar.Span{Start: 0, End: 2},
	}}, nil
}

func (c *recordingSidecarClient) Capabilities() sidecar.Capabilities {
	return sidecar.Capabilities{
		Spacy: sidecar.ModelCapability{Available: true, Model: "spacy-fake"},
		Gliner: sidecar.ModelCapability{
			Available: true,
			Model:     "gliner-fake",
			Revision:  "gliner-rev",
		},
	}
}

func (c *recordingSidecarClient) Close() error {
	c.closes++
	return nil
}

func TestLazySidecarParseWithSpansForwardsImmutableAndCodeSpans(t *testing.T) {
	client := &recordingSidecarClient{}
	parser := &lazySidecar{client: client}
	sentences := []string{"é CODE and service"}
	spans := [][]cogload.SyntaxSpan{{{Start: 0, End: 1}, {Start: 10, End: 17}}}
	codeSpans := [][]cogload.SyntaxSpan{{{Start: 2, End: 6}}}

	results, err := parser.ParseWithSpans(context.Background(), sentences, spans, codeSpans)
	if err != nil {
		t.Fatalf("ParseWithSpans() error = %v", err)
	}
	if !reflect.DeepEqual(client.sentences, sentences) {
		t.Fatalf("sentences sent to sidecar = %q, want %q", client.sentences, sentences)
	}
	wantSpans := [][]sidecar.Span{{{Start: 0, End: 1}, {Start: 10, End: 17}}}
	if !reflect.DeepEqual(client.spans, wantSpans) {
		t.Fatalf("immutable spans sent to sidecar = %+v, want %+v", client.spans, wantSpans)
	}
	wantCodeSpans := [][]sidecar.Span{{{Start: 2, End: 6}}}
	if !reflect.DeepEqual(client.codeSpans, wantCodeSpans) {
		t.Fatalf("code spans sent to sidecar = %+v, want %+v", client.codeSpans, wantCodeSpans)
	}
	if len(results) != 1 || results[0].ActionUnits != 2 || results[0].GlinerError != "inference failed" ||
		len(results[0].TUnits) != 1 ||
		results[0].TUnits[0] != (cogload.SyntaxTUnit{Clauses: 1, Start: 0, End: 4}) ||
		len(results[0].InlineEnumerations) != 1 ||
		results[0].InlineEnumerations[0] != (cogload.InlineEnumeration{Start: 2, End: 5, Items: 3}) ||
		!reflect.DeepEqual(results[0].Entities, []cogload.EntitySpan{{
			Text: "Slack", Normalized: "slack", Start: 10, End: 15, Score: 0.9,
		}}) || results[0].NsubjSpan == nil ||
		*results[0].NsubjSpan != (cogload.SyntaxSpan{Start: 0, End: 2}) {
		t.Fatalf("results = %+v, want forwarded entity, error, and root-subject spans", results)
	}
}

func TestLazySidecarEmptyBatchDoesNotSendRequest(t *testing.T) {
	client := &recordingSidecarClient{}
	parser := &lazySidecar{client: client}
	results, err := parser.ParseWithSpans(context.Background(), nil, nil, nil)
	if err != nil {
		t.Fatalf("ParseWithSpans() error = %v", err)
	}
	if results != nil || client.sentences != nil {
		t.Fatalf("empty batch results=%v, sent sentences=%v; want no request", results, client.sentences)
	}
}

func TestLazySidecarSyntaxCapabilitiesAreIndependent(t *testing.T) {
	parser := &lazySidecar{client: &recordingSidecarClient{}}
	got := parser.SyntaxCapabilities()
	if !got.Spacy.Available || got.Spacy.Model != "spacy-fake" {
		t.Fatalf("Spacy capability = %+v", got.Spacy)
	}
	if !got.Gliner.Available || got.Gliner.Model != "gliner-fake" || got.Gliner.Revision != "gliner-rev" {
		t.Fatalf("Gliner capability = %+v", got.Gliner)
	}
}

// jobFallbackClient is a started sidecar that reports a Job Object failure.
type jobFallbackClient struct {
	recordingSidecarClient
	jobErr error
}

func (c *jobFallbackClient) JobFallbackErr() error {
	return c.jobErr
}

// startSyntaxWith runs Start against client with an in-memory span exporter,
// stops it, and returns the cogload.syntax.start span.
func startSyntaxWith(t *testing.T, client Client) sdktrace.ReadOnlySpan {
	t.Helper()
	ctx := context.Background()
	exporter := tracetest.NewInMemoryExporter()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	_, stop := Start(ctx, Options{
		Env: hostenv.New("", map[string]string{PythonEnv: "fake-python"}),
		Connect: func(context.Context, sidecar.Config) (Client, error) {
			return client, nil
		},
	})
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
	client, err := defaultConnect(context.Background(), sidecar.Config{Python: "/nonexistent/python", UseDaemon: false})
	if err == nil || !strings.Contains(err.Error(), "/nonexistent/python") {
		t.Fatalf("defaultConnect() error = %v, want the missing interpreter reported", err)
	}
	if client != nil {
		t.Fatalf("defaultConnect() client = %#v, want a nil interface", client)
	}
}

func TestSidecarConfigReadsDaemonEnvWhenHonored(t *testing.T) {
	t.Setenv(NoDaemonEnv, "")
	t.Setenv(IdleTimeoutEnv, "30")
	got := ConfigFor(hostenv.Env{}, "py", true)
	want := sidecar.Config{Python: "py", UseDaemon: true, IdleTimeout: 30 * time.Second}
	if got != want {
		t.Fatalf("ConfigFor(true) = %+v, want %+v", got, want)
	}
}

func TestSidecarConfigIgnoresDaemonEnvWhenNotHonored(t *testing.T) {
	for _, env := range []struct{ noDaemon, idle string }{
		{"0", "not-a-duration"},
		{"", "30"},
		{"1", "5m"},
	} {
		t.Setenv(NoDaemonEnv, env.noDaemon)
		t.Setenv(IdleTimeoutEnv, env.idle)
		got := ConfigFor(hostenv.Env{}, "py", false)
		if want := (sidecar.Config{Python: "py"}); got != want {
			t.Errorf("ConfigFor(false) with %+v = %+v, want stdio with defaults %+v", env, got, want)
		}
	}
}

func TestDaemonEnvIsHonoredEverywhereButWindows(t *testing.T) {
	if want := runtime.GOOS != "windows"; HonorDaemonEnv != want {
		t.Fatalf("HonorDaemonEnv = %t on %s, want %t", HonorDaemonEnv, runtime.GOOS, want)
	}
}
