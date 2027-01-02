package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeEnv is a launch environment that turns the test binary into the stand-in.
func fakeEnv(t *testing.T, faults string, extra ...string) []string {
	t.Helper()
	data := t.TempDir()
	env := append(os.Environ(), "MCPSMOKE_FAKE="+faults, "XDG_DATA_HOME="+data, "LOCALAPPDATA="+data, "SESAME_MCP_AUTO_INSTALL=never")
	return append(env, extra...)
}

func fakeProbe(t *testing.T, faults string, require bool) Outcome {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	// Set up the "installed" state the channel would have.
	env := fakeEnv(t, faults)
	python := installedPython(env)
	_ = os.MkdirAll(filepath.Dir(python), 0o755)
	_ = os.WriteFile(python, []byte("py"), 0o755)
	return Probe(ctx, ProbeOptions{Channel: "homebrew", Exe: os.Args[0], Env: env, WantVersion: "1.2.3", RequireMetrics: require})
}

// installedPython is where the stand-in looks for its interpreter. The last
// value of a variable wins, as it does for the child process.
func installedPython(env []string) string {
	base := envValue(env, "XDG_DATA_HOME")
	if runtime.GOOS == "windows" {
		base = envValue(env, "LOCALAPPDATA")
	}
	return filepath.Join(base, "sesame-street-reader", "sidecar", ".venv", "python")
}

// A developer or CI runner may export XDG_DATA_HOME or LOCALAPPDATA. No test
// helper may then resolve or write anything under it.
func TestTestHelpersStayInsideTheirTempRootWhenTheAmbientDataDirIsSet(t *testing.T) {
	ambient := t.TempDir()
	t.Setenv("XDG_DATA_HOME", ambient)
	t.Setenv("LOCALAPPDATA", ambient)

	env := fakeEnv(t, "ok")
	python := installedPython(env)
	if python == "" || strings.HasPrefix(python, ambient) {
		t.Fatalf("installedPython = %q, want a path under the temporary root, not the ambient %q", python, ambient)
	}
	got := fakeProbe(t, "ok", true)
	if !got.OK() {
		t.Fatalf("probe failed: %v", got.Problems)
	}
	entries, err := os.ReadDir(ambient)
	if err != nil || len(entries) != 0 {
		t.Errorf("the ambient data directory holds %v (%v), want it untouched", entries, err)
	}
}

func TestProbeReportsDiscoveryWorkflowAndMeasurementPerChannel(t *testing.T) {
	got := fakeProbe(t, "ok", true)
	if !got.OK() {
		t.Fatalf("probe failed: %v", got.Problems)
	}
	if len(got.Tools) != 9 {
		t.Errorf("tools = %v, want nine", got.Tools)
	}
	if got.WorkflowFile != "cognitive-load-writer/SKILL.md" {
		t.Errorf("workflow file = %q", got.WorkflowFile)
	}
	if !got.Measured || got.MetricsOK != 13 {
		t.Errorf("measured = %v, metrics ok = %d, want true and 13", got.Measured, got.MetricsOK)
	}
	want := "PASS channel=homebrew version=1.2.3 tools=9 workflow=cognitive-load-writer/SKILL.md measurement=ok metrics=13/13"
	if line := got.String(); line != want {
		t.Errorf("result line\n got: %s\nwant: %s", line, want)
	}
}

func TestProbeNamesWhatFailedAndTheChannel(t *testing.T) {
	cases := []struct {
		name    string
		faults  string
		require bool
		want    []string
	}{
		{"wrong version", "badversion", false, []string{"--version printed", "0.0.0"}},
		{"the writing workflow is missing from discovery", "missingworkflow", false, []string{"tools/list lacks read_workflow"}},
		{"tuning is missing from discovery", "missingtuning", false, []string{"tools/list lacks start_tuning_session"}},
		{"waiting for a rewrite is missing from discovery", "missingwait", false, []string{"tools/list lacks await_tuning_action"}},
		{"publishing a rewrite is missing from discovery", "missingpublish", false, []string{"tools/list lacks publish_tuning_try"}},
		{"the workflow read fails", "noworkflow", false, []string{"read_workflow returned a tool error"}},
		{"stdout carries stray output", "noise", false, []string{"stdout held a line that is not JSON-RPC", "hello from a stray print"}},
		{"the measurement fails", "measurefail", false, []string{"measure_document returned a tool error", "file not found"}},
		{"a metric is unavailable", "gap", true, []string{"entity_layer_churn: status \"unavailable\"", "gliner unavailable"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := fakeProbe(t, tc.faults, tc.require)
			if got.OK() {
				t.Fatalf("probe passed, want a failure; line %q", got.String())
			}
			line := got.String()
			if !strings.HasPrefix(line, "FAIL channel=homebrew: ") {
				t.Errorf("result line %q does not start with FAIL and the channel", line)
			}
			for _, want := range tc.want {
				if !strings.Contains(line, want) {
					t.Errorf("result line %q lacks %q", line, want)
				}
			}
		})
	}
}

func TestProbeWithoutRequireMetricsAcceptsAGap(t *testing.T) {
	got := fakeProbe(t, "gap", false)
	if !got.OK() {
		t.Fatalf("probe failed: %v", got.Problems)
	}
	if got.MetricsOK != 12 {
		t.Errorf("metrics ok = %d, want 12", got.MetricsOK)
	}
}

func TestProbeReportsAMissingExecutable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	got := Probe(ctx, ProbeOptions{Channel: "scoop", Exe: filepath.Join(t.TempDir(), "absent"), WantVersion: "1.2.3"})
	if got.OK() || !strings.HasPrefix(got.String(), "FAIL channel=scoop: ") {
		t.Fatalf("result line %q, want a scoop failure", got.String())
	}
}

// The real command, built from this tree, in controlled mode: no models and no
// consent to install. Discovery, the workflow read and the measurement still
// pass, and a demand for thirteen metrics fails naming the gap.
func TestProbeAgainstTheRealBinaryWithoutModels(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the real binary")
	}
	exe := filepath.Join(t.TempDir(), "sesame-street-reader"+exeSuffix())
	build := exec.Command("go", "build", "-ldflags", "-X github.com/AvogadroSG1/sesame-street-reader/cmd.version=9.9.9", "-o", exe, "../..")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	home := t.TempDir()
	env := []string{
		"HOME=" + home, "USERPROFILE=" + home, "XDG_DATA_HOME=" + filepath.Join(home, "data"), "LOCALAPPDATA=" + filepath.Join(home, "data"),
		"APPDATA=" + filepath.Join(home, "config"), "XDG_CONFIG_HOME=" + filepath.Join(home, "config"),
		"SESAME_MCP_AUTO_INSTALL=never", "SESAME_SIDECAR_PYTHON=" + filepath.Join(home, "no-such-python"),
		"SESAME_SIDECAR_NO_DAEMON=1", "PATH=" + os.Getenv("PATH"), "SystemRoot=" + os.Getenv("SystemRoot"), "TEMP=" + os.TempDir(), "TMP=" + os.TempDir(),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	got := Probe(ctx, ProbeOptions{Channel: "source", Exe: exe, Env: env, WantVersion: "9.9.9"})
	if !got.OK() {
		t.Fatalf("probe failed: %v", got.Problems)
	}
	if !got.Measured || got.WorkflowFile != "cognitive-load-writer/SKILL.md" {
		t.Errorf("outcome = %+v", got)
	}
	// The seven Go-computed metrics are ok with no model, MTLD included.
	goMetrics := []string{"mean_sentence_length", "flesch_kincaid_grade", "max_sentence_length", "paragraph_length", "mtld", "nominalization_density", "prose_comparison"}
	for _, gap := range got.gaps {
		for _, key := range goMetrics {
			if strings.HasPrefix(gap, key+":") {
				t.Errorf("the real binary reports a Go-computed metric as not ok: %s", gap)
			}
		}
	}
	if got.MetricsOK < len(goMetrics) {
		t.Errorf("metrics ok = %d, want at least the %d Go-computed ones", got.MetricsOK, len(goMetrics))
	}
	strict := Probe(ctx, ProbeOptions{Channel: "source", Exe: exe, Env: env, WantVersion: "9.9.9", RequireMetrics: true})
	if strict.OK() || !strings.Contains(strict.String(), "unavailable") {
		t.Errorf("strict probe line %q, want a failure that names an unavailable metric", strict.String())
	}
}

func exeSuffix() string {
	if os.PathSeparator == '\\' {
		return ".exe"
	}
	return ""
}
