package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
