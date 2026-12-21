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
	if err != nil || !strings.Contains(stdout, "--host") {
		t.Fatalf("help: err=%v stdout=%q", err, stdout)
	}
	if servesTelemetry(newMCPRegisterCommand()) {
		t.Errorf("register must use the ordinary command telemetry path")
	}
	if !servesTelemetry(newMCPCommand()) {
		t.Errorf("mcp itself must stay the serving command")
	}
}
