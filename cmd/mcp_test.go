package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func executeMCP(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	command := newMCPCommand()
	// The root command silences both; a bare command does not inherit that.
	command.SilenceUsage, command.SilenceErrors = true, true
	var out, errOut bytes.Buffer
	command.SetOut(&out)
	command.SetErr(&errOut)
	if args == nil {
		args = []string{}
	}
	command.SetArgs(args)
	err = command.Execute()
	return out.String(), errOut.String(), err
}

// Bad arguments are usage errors (exit 2) found before the server exists: the
// process streams are untouched and nothing is written to stdout.
func TestMCPRejectsBadArgumentsBeforeSetup(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.md")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"unknown flag", []string{"--bogus"}, `unknown flag "--bogus"`},
		{"unknown flag after a marker", []string{"--read-only", dir, "--bogus"}, `unknown flag "--bogus"`},
		{"flag=value", []string{"--read-only=" + dir}, "--flag=value"},
		{"stray argument", []string{"unexpected"}, `unexpected argument "unexpected"`},
		{"registration flag", []string{"--host", "pi"}, `unknown flag "--host"`},
		{"empty string", []string{"--writable", ""}, "empty"},
		{"relative folder", []string{"--read-only", "docs"}, "not an absolute path"},
		{"placeholder", []string{"--read-only", "${user_config.read_only}"}, "placeholder"},
		{"missing folder", []string{"--read-only", filepath.Join(dir, "absent")}, "cannot be used"},
		{"a file", []string{"--writable", file}, "not a directory"},
		{"folder in both lists", []string{"--read-only", dir, "--writable", dir}, "both"},
		{"writable-anywhere with read-only", []string{"--writable-anywhere", "--read-only", dir}, "--writable-anywhere cannot be combined with --read-only or --writable"},
		{"writable-anywhere with writable", []string{"--writable", dir, "--writable-anywhere"}, "--writable-anywhere cannot be combined with --read-only or --writable"},
		{"writable-anywhere with empty read-only", []string{"--writable-anywhere", "--read-only"}, "--writable-anywhere cannot be combined with --read-only or --writable"},
		{"writable-anywhere with empty writable", []string{"--writable", "--writable-anywhere"}, "--writable-anywhere cannot be combined with --read-only or --writable"},
		{"repeated writable-anywhere", []string{"--writable-anywhere", "--writable-anywhere"}, "--writable-anywhere may appear only once"},
		{"writable-anywhere with trailing path", []string{"--writable-anywhere", dir}, "unexpected argument"},
		{"writable-anywhere=true", []string{"--writable-anywhere=true"}, "--flag=value"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdout := os.Stdout
			out, _, err := executeMCP(t, tc.args...)
			if ExitCode(err) != exitUsage || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v (exit %d), want a usage error containing %q", err, ExitCode(err), tc.want)
			}
			if out != "" {
				t.Errorf("stdout = %q, want nothing", out)
			}
			if os.Stdout != stdout {
				t.Error("the process stdout was redirected: the server was set up")
			}
		})
	}
}

func TestMCPHelpPrintsUsageAndExitsZero(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		out, _, err := executeMCP(t, "--read-only", "/x", flag, "--bogus")
		if err != nil {
			t.Fatalf("%s: %v", flag, err)
		}
		for _, want := range []string{"--read-only", "--writable", "--writable-anywhere", "SESAME_MCP_WRITABLE_ANYWHERE", "Folder Grants"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s output does not mention %q:\n%s", flag, want, out)
			}
		}
	}
}

func TestMCPRejectsBadWritableAnywhereEnvBeforeSetup(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name string
		env  string
		args []string
		want string
	}{
		{"bogus env value", "bogus", nil, "SESAME_MCP_WRITABLE_ANYWHERE"},
		{"empty env value", "", nil, "SESAME_MCP_WRITABLE_ANYWHERE"},
		{"unexpanded placeholder", "${user_config.writable_anywhere}", nil, "SESAME_MCP_WRITABLE_ANYWHERE"},
		{"true with read-only folder", "true", []string{"--read-only", dir}, "SESAME_MCP_WRITABLE_ANYWHERE=true cannot be combined"},
		{"true with writable folder", "true", []string{"--writable", dir}, "SESAME_MCP_WRITABLE_ANYWHERE=true cannot be combined"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SESAME_MCP_WRITABLE_ANYWHERE", tc.env)
			stdout := os.Stdout
			out, _, err := executeMCP(t, tc.args...)
			if ExitCode(err) != exitUsage || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v (exit %d), want usage error containing %q", err, ExitCode(err), tc.want)
			}
			if out != "" {
				t.Errorf("stdout = %q, want nothing", out)
			}
			if os.Stdout != stdout {
				t.Error("the process stdout was redirected: the server was set up")
			}
		})
	}
}
