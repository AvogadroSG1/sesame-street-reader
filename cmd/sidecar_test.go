package cmd

import (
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
