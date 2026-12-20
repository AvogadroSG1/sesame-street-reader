package cmd

import (
	"encoding/json"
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
