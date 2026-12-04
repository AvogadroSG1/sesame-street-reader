package main

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// runNextVersion runs scripts/next-version.sh and returns its stdout and exit
// code.
func runNextVersion(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var stdout bytes.Buffer
	command := exec.Command("sh", append([]string{"scripts/next-version.sh"}, args...)...)
	command.Stdout = &stdout
	err := command.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return stdout.String(), exit.ExitCode()
	}
	if err != nil {
		t.Fatalf("run next-version.sh: %v", err)
	}
	return stdout.String(), 0
}

func TestNextVersion(t *testing.T) {
	tests := []struct {
		current, bump, want string
	}{
		{"v0.0.0", "patch", "v0.0.1"},
		{"v0.0.0", "minor", "v0.1.0"},
		{"v0.1.4", "patch", "v0.1.5"},
		{"v0.1.4", "minor", "v0.2.0"},
		{"v0.1.4", "major", "v1.0.0"},
		{"v1.9.9", "patch", "v1.9.10"},
		{"v10.20.30", "minor", "v10.21.0"},
	}
	for _, tt := range tests {
		got, code := runNextVersion(t, tt.current, tt.bump)
		if code != 0 || strings.TrimSpace(got) != tt.want {
			t.Errorf("%s %s = %q (exit %d), want %q", tt.current, tt.bump, got, code, tt.want)
		}
	}
}

func TestNextVersionRejectsBadArguments(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"v0.1.0"},
		{"v0.1.0", "patch", "extra"},
		{"0.1.0", "patch"},
		{"v0.1", "patch"},
		{"v0.1.0-rc1", "patch"},
		{"v01.2.3", "patch"},
		{"v0.1.0", "huge"},
	} {
		got, code := runNextVersion(t, args...)
		if code != 2 || got != "" {
			t.Errorf("%v: stdout %q, exit %d, want no output and exit 2", args, got, code)
		}
	}
}
