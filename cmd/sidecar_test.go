package cmd

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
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
		t.Setenv(sidecarNoDaemonEnv, tt.value)
		if got := useSidecarDaemon(); got != tt.want {
			t.Errorf("useSidecarDaemon() with %q = %t, want %t", tt.value, got, tt.want)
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
		t.Setenv(sidecarIdleTimeoutEnv, tt.value)
		if got := sidecarIdleTimeout(); got != tt.want {
			t.Errorf("sidecarIdleTimeout() with %q = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func TestLazySidecarStopCancelsAndClosesUnclaimedClient(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := &recordingSidecarClient{}
	started := make(chan struct{})
	parser := prestartSidecar(ctx, func(ctx context.Context) (syntaxSidecarClient, error) {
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

// This test sets the environment, so it does not run in parallel with the others.
func TestCogloadJSONReportsASidecarThatFailsToStart(t *testing.T) {
	t.Setenv(sidecarPythonEnv, "/nonexistent/python")
	out, err := executeCogload(t, "--json", writeTemp(t, "doc.md", "It works.\n"))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	want := `"reason": "the Python sidecar failed: start /nonexistent/python:`
	if !strings.Contains(out, want) {
		t.Fatalf("JSON does not report the failed sidecar:\n%s", out)
	}
	if strings.Contains(out, `"t_units"`) {
		t.Fatalf("JSON has T-unit counts although the metric is unavailable:\n%s", out)
	}
}

// Even an empty document probes a configured sidecar so its availability is
// consistent with non-empty documents.
func TestCogloadEmptyDocumentReportsUnavailableSidecarMetrics(t *testing.T) {
	t.Setenv(sidecarPythonEnv, "/nonexistent/python")
	out, err := executeCogload(t, "--json", writeTemp(t, "empty.md", "# Only a heading\n"))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	var payload struct {
		Document map[string]json.RawMessage `json:"document"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("decode cogload JSON: %v", err)
	}
	for _, metric := range []string{
		"mean_t_unit_length",
		"clauses_per_t_unit",
		"requirement_action_density",
		"list_as_prose",
		"entity_layer_churn",
		"diagrammable_prose",
	} {
		t.Run(metric, func(t *testing.T) {
			raw, ok := payload.Document[metric]
			if !ok {
				t.Fatalf("document JSON missing %s:\n%s", metric, out)
			}
			var status struct {
				Status string `json:"status"`
				Reason string `json:"reason"`
			}
			if err := json.Unmarshal(raw, &status); err != nil {
				t.Fatalf("decode %s: %v", metric, err)
			}
			if status.Status != "unavailable" ||
				!strings.HasPrefix(status.Reason, "the Python sidecar failed: start /nonexistent/python:") {
				t.Fatalf("%s = %+v, want unavailable with sidecar startup error", metric, status)
			}
		})
	}
}

func TestResolveSidecarPythonUsesInstalledUserSidecar(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(sidecarPythonEnv, "")
	t.Setenv(sidecarDataDirEnv, dataDir)

	want := filepath.Join(dataDir, "sesame-street-reader", "sidecar", ".venv", "bin", "python")
	if err := os.MkdirAll(filepath.Dir(want), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(want, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if got := resolveSidecarPython(); got != want {
		t.Fatalf("resolveSidecarPython() = %q, want %q", got, want)
	}
}

func TestResolveSidecarPythonPrefersEnvVarOverInstalledSidecar(t *testing.T) {
	dataDir := t.TempDir()
	installed := filepath.Join(dataDir, "sesame-street-reader", "sidecar", ".venv", "bin", "python")
	if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	const override = "/custom/venv/bin/python"
	t.Setenv(sidecarPythonEnv, override)
	t.Setenv(sidecarDataDirEnv, dataDir)

	if got := resolveSidecarPython(); got != override {
		t.Fatalf("resolveSidecarPython() = %q, want %q", got, override)
	}
}

func TestResolveSidecarPythonIgnoresRelativeXDGDataHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv(sidecarPythonEnv, "")
	t.Setenv("HOME", home)
	t.Setenv(sidecarDataDirEnv, "relative/data/dir")

	want := filepath.Join(home, ".local", "share", "sesame-street-reader", "sidecar", ".venv", "bin", "python")
	if err := os.MkdirAll(filepath.Dir(want), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(want, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if got := resolveSidecarPython(); got != want {
		t.Fatalf("resolveSidecarPython() = %q, want %q", got, want)
	}
}

func TestResolveSidecarPythonIgnoresDirectoryAtCandidatePath(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(sidecarPythonEnv, "")
	t.Setenv(sidecarDataDirEnv, dataDir)

	candidate := filepath.Join(dataDir, "sesame-street-reader", "sidecar", ".venv", "bin", "python")
	if err := os.MkdirAll(candidate, 0o755); err != nil {
		t.Fatal(err)
	}

	if got := resolveSidecarPython(); got != "" {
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
