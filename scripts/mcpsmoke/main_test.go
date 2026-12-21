package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func runTool(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestSmokeExitsZeroWithAPassLineWhenTheChannelWorks(t *testing.T) {
	env := fakeEnv(t, "ok")
	python := installedPython(env)
	_ = os.MkdirAll(dirOf(python), 0o755)
	_ = os.WriteFile(python, []byte("py"), 0o755)
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok && (k == "MCPSMOKE_FAKE" || k == "XDG_DATA_HOME" || k == "LOCALAPPDATA") {
			t.Setenv(k, v)
		}
	}
	code, out, errOut := runTool("smoke", "--channel", "scoop", "--exe", os.Args[0], "--version", "1.2.3", "--require-metrics")
	if code != 0 || !strings.HasPrefix(out, "PASS channel=scoop ") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestSmokeExitsNonZeroNamingTheChannelWhenItFails(t *testing.T) {
	t.Setenv("MCPSMOKE_FAKE", "noworkflow")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	code, out, _ := runTool("smoke", "--channel", "install-script", "--exe", os.Args[0], "--version", "1.2.3")
	if code != 1 || !strings.HasPrefix(out, "FAIL channel=install-script: ") {
		t.Fatalf("code %d, stdout %q, want exit 1 and a FAIL line naming the channel", code, out)
	}
}

func TestSmokeNeverInstallsModels(t *testing.T) {
	// The smoke checks an install channel as shipped. Consent to download is
	// never granted, whatever the caller's environment says.
	t.Setenv("MCPSMOKE_FAKE", "ok")
	t.Setenv("SESAME_MCP_AUTO_INSTALL", "always")
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("LOCALAPPDATA", data)
	code, out, _ := runTool("smoke", "--channel", "homebrew", "--exe", os.Args[0], "--version", "1.2.3", "--require-metrics")
	if code != 1 || !strings.Contains(out, "not 13/13 metrics ok") {
		t.Fatalf("code %d, stdout %q: a channel with no models must fail the metric check, not install them", code, out)
	}
}

func TestUsageErrorsExitTwo(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"nope"},
		{"smoke"},
		{"smoke", "--channel", "x"},
		{"gate", "--platform", "linux"},
		{"verify-tested"},
		{"report"},
	} {
		if code, _, errOut := runTool(args...); code != 2 || errOut == "" {
			t.Errorf("run(%v) = %d, stderr %q, want exit 2 with a message", args, code, errOut)
		}
	}
}

func TestReportSubcommandFailsNamingTheChannel(t *testing.T) {
	code, out, errOut := runTool("report", "homebrew=success", "scoop=failure")
	if code != 1 || !strings.Contains(out, "FAIL scoop") || !strings.Contains(errOut, "scoop") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func dirOf(path string) string {
	i := strings.LastIndexAny(path, `/\`)
	return path[:i]
}
