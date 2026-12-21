package cmd

import (
	"strings"
	"testing"
)

// Bad registration arguments are usage errors (exit 2) found before any host
// runs, and register is an ordinary command: only the server owns stdout.
func TestMCPRegisterRejectsBadArgumentsAsUsageErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"no host", []string{"register"}, "--host is required"},
		{"unknown host", []string{"register", "--host", "vim"}, `unknown host "vim"`},
		{"missing value", []string{"register", "--host"}, "--host needs a value"},
		{"repeated host", []string{"register", "--host", "pi", "--host", "codex"}, "may appear only once"},
		{"flag=value", []string{"register", "--host=pi"}, "--flag=value"},
		{"unknown flag", []string{"register", "--host", "pi", "--bogus"}, `unknown flag "--bogus"`},
		{"empty group", []string{"register", "--host", "pi", "--read-only"}, "--read-only has no folder"},
		{"bad mode", []string{"register", "--host", "pi", "--auto-install", "maybe"}, "ask, always or never"},
		{"writable-anywhere with read-only", []string{"register", "--host", "pi", "--writable-anywhere", "--read-only", "/tmp"}, "--writable-anywhere cannot be combined with --read-only or --writable"},
		{"writable-anywhere with empty writable", []string{"register", "--host", "pi", "--writable-anywhere", "--writable"}, "--writable-anywhere cannot be combined with --read-only or --writable"},
		{"repeated writable-anywhere", []string{"register", "--host", "pi", "--writable-anywhere", "--writable-anywhere"}, "--writable-anywhere may appear only once"},
		{"writable-anywhere equals form", []string{"register", "--host", "pi", "--writable-anywhere=true"}, "--flag=value"},
		{"writable-anywhere trailing path", []string{"register", "--host", "pi", "--writable-anywhere", "/tmp"}, "unexpected argument"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdout, _, err := executeMCP(t, tc.args...)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want one containing %q", err, tc.want)
			}
			if ExitCode(err) != exitUsage {
				t.Errorf("exit code = %d, want %d", ExitCode(err), exitUsage)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
		})
	}
}

func TestMCPRegisterHelpExitsZeroAndRegisterIsNotTheServingCommand(t *testing.T) {
	stdout, _, err := executeMCP(t, "register", "--help")
	for _, want := range []string{"--host", "--writable-anywhere", "SESAME_MCP_WRITABLE_ANYWHERE"} {
		if err != nil || !strings.Contains(stdout, want) {
			t.Fatalf("help missing %q: err=%v stdout=%q", want, err, stdout)
		}
	}
	if servesTelemetry(newMCPRegisterCommand()) {
		t.Errorf("register must use the ordinary command telemetry path")
	}
	if !servesTelemetry(newMCPCommand()) {
		t.Errorf("mcp itself must stay the serving command")
	}
}
