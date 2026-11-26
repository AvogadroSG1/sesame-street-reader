package cmd

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
)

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

// A document with no Sentences never starts the sidecar, so a broken interpreter
// does not show.
func TestCogloadDoesNotStartTheSidecarForADocumentWithNoSentences(t *testing.T) {
	t.Setenv(sidecarPythonEnv, "/nonexistent/python")
	out, err := executeCogload(t, "--json", writeTemp(t, "empty.md", "# Only a heading\n"))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if !strings.Contains(out, `"mean_t_unit_length": {`) || !strings.Contains(out, `"status": "ok"`) {
		t.Fatalf("T-unit metric is not ok for an empty document:\n%s", out)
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
}

func (c *recordingSidecarClient) ParseWithSpans(_ context.Context, sentences []string, spans [][]sidecar.Span) ([]sidecar.Result, error) {
	c.sentences = append([]string(nil), sentences...)
	c.spans = make([][]sidecar.Span, len(spans))
	for i := range spans {
		c.spans[i] = append([]sidecar.Span(nil), spans[i]...)
	}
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
	return nil
}

func TestLazySidecarParseWithSpansForwardsImmutableSpans(t *testing.T) {
	client := &recordingSidecarClient{}
	parser := &lazySidecar{client: client}
	sentences := []string{"é CODE and service"}
	spans := [][]cogload.SyntaxSpan{{{Start: 0, End: 1}, {Start: 10, End: 17}}}

	results, err := parser.ParseWithSpans(context.Background(), sentences, spans)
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
