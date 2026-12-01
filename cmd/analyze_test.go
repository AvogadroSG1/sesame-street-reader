package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// executeAnalyze executes a fresh analyze command so flag state never leaks between
// cases. It returns stdout and the Execute error.
func executeAnalyze(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	command := newAnalyzeCommand()
	var stdout bytes.Buffer
	command.SetOut(&stdout)
	command.SetErr(&stdout)
	command.SetIn(strings.NewReader(stdin))
	command.SetArgs(args)
	err := command.Execute()
	return stdout.String(), err
}

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestAnalyzeTableFromStdinListsEveryMetric(t *testing.T) {
	t.Parallel()
	out, err := executeAnalyze(t, "The cat sat on the mat.")
	if err != nil {
		t.Fatalf("analyze error = %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if lines[0] != "METRIC                        VALUE" {
		t.Fatalf("header = %q", lines[0])
	}
	if got, want := len(lines)-1, 20; got != want {
		t.Fatalf("table rows = %d, want %d", got, want)
	}
	if !strings.Contains(out, "flesch_reading_ease") || !strings.Contains(out, "text_standard_label") {
		t.Fatalf("table missing expected metrics:\n%s", out)
	}
}

func TestAnalyzeTableUsesRequestedPrecision(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		precision string
		want      string
	}{
		{name: "default two decimals", precision: "", want: "116.15"},
		{name: "four decimals", precision: "4", want: "116.1450"},
		{name: "zero decimals", precision: "0", want: "116"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			args := []string{"-m", "flesch_reading_ease"}
			if tt.precision != "" {
				args = append(args, "--precision", tt.precision)
			}
			out, err := executeAnalyze(t, "The cat sat on the mat.", args...)
			if err != nil {
				t.Fatalf("analyze error = %v", err)
			}
			lines := strings.Split(strings.TrimSpace(out), "\n")
			row := strings.Fields(lines[len(lines)-1])
			if len(lines) != 2 || len(row) != 2 || row[0] != "flesch_reading_ease" || row[1] != tt.want {
				t.Errorf("output %q, want a header and the row flesch_reading_ease %s", out, tt.want)
			}
		})
	}
}

func TestAnalyzeJSONIsArrayWithSelectedMetrics(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "sample.txt", "The cat sat on the mat. It was a warm day.")
	out, err := executeAnalyze(t, "", "--json", "-m", "flesch_reading_ease,text_standard_label", path)
	if err != nil {
		t.Fatalf("analyze error = %v", err)
	}
	var results []struct {
		Source  string         `json:"source"`
		Metrics map[string]any `json:"metrics"`
	}
	if err := json.Unmarshal([]byte(out), &results); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if len(results) != 1 || results[0].Source != path {
		t.Fatalf("results = %+v, want one entry for %s", results, path)
	}
	if len(results[0].Metrics) != 2 {
		t.Fatalf("metrics = %v, want only the two selected", results[0].Metrics)
	}
	if _, ok := results[0].Metrics["text_standard_label"].(string); !ok {
		t.Fatalf("text_standard_label = %v, want a string", results[0].Metrics["text_standard_label"])
	}
}

func TestAnalyzeMultipleInputsPrintHeaders(t *testing.T) {
	t.Parallel()
	first := writeTemp(t, "first.txt", "The cat sat on the mat.")
	second := writeTemp(t, "second.txt", "Dogs run.")
	out, err := executeAnalyze(t, "", "-m", "sentence_count", first, second)
	if err != nil {
		t.Fatalf("analyze error = %v", err)
	}
	for _, header := range []string{"==> " + first + " <==", "==> " + second + " <=="} {
		if !strings.Contains(out, header) {
			t.Errorf("output missing header %q:\n%s", header, out)
		}
	}
}

func TestAnalyzeDashReadsStandardInput(t *testing.T) {
	t.Parallel()
	out, err := executeAnalyze(t, "One sentence here.", "--json", "-m", "sentence_count", "-")
	if err != nil {
		t.Fatalf("analyze error = %v", err)
	}
	var results []struct {
		Source string `json:"source"`
	}
	if err := json.Unmarshal([]byte(out), &results); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if len(results) != 1 || results[0].Source != "<stdin>" {
		t.Fatalf("results = %+v, want one entry named <stdin>", results)
	}
}

func TestAnalyzeUsageErrorsExitWithUsageCode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
	}{
		{name: "unknown metric", args: []string{"-m", "not_a_metric"}},
		{name: "negative precision", args: []string{"--precision", "-1"}},
		{name: "unknown flag", args: []string{"--no-such-flag"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := executeAnalyze(t, "text", tt.args...)
			if err == nil {
				t.Fatal("analyze error = nil, want usage error")
			}
			if got := ExitCode(err); got != exitUsage {
				t.Fatalf("ExitCode() = %d, want %d (err: %v)", got, exitUsage, err)
			}
		})
	}
}

func TestAnalyzeRuntimeErrorsExitWithFailureCode(t *testing.T) {
	t.Parallel()
	invalid := writeTemp(t, "bad.txt", "\xff\xfe not utf-8")
	tests := []struct {
		name string
		args []string
	}{
		{name: "missing file", args: []string{filepath.Join(t.TempDir(), "absent.txt")}},
		{name: "invalid utf-8", args: []string{invalid}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := executeAnalyze(t, "", tt.args...)
			if err == nil {
				t.Fatal("analyze error = nil, want runtime error")
			}
			if got := ExitCode(err); got != exitFailure {
				t.Fatalf("ExitCode() = %d, want %d (err: %v)", got, exitFailure, err)
			}
		})
	}
}

func TestExitCodeMapsErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "success", err: nil, want: exitSuccess},
		{name: "plain error", err: errors.New("boom"), want: exitFailure},
		{name: "usage error", err: newUsageError("bad flag"), want: exitUsage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ExitCode(tt.err); got != tt.want {
				t.Errorf("ExitCode(%v) = %d, want %d", tt.err, got, tt.want)
			}
		})
	}
}
