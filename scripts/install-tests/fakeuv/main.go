// Command fakeuv stands in for the bundled uv\uv.exe in the Install Script
// tests (scripts/install.tests.ps1), so `sidecar install` runs its real code
// path without downloading the Sidecar.
//
// It reads these variables:
//
//	SSR_FAKE_UV_LOG          append each invocation's arguments to this file
//	SSR_FAKE_UV_SLEEP        sleep this many seconds first (keeps the exe locked)
//	SSR_FAKE_UV_CREATE_VENV  when "1", `sync` copies this binary to
//	                         $UV_PROJECT_ENVIRONMENT\Scripts\python.exe (bin/python
//	                         off Windows), so the model prefetch then runs this
//	                         binary as "python"
//	SSR_FAKE_UV_EXIT         exit with this code (default 0)
//
// `--version` prints a uv-style version line.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Getenv, os.Stdout))
}

func run(args []string, getenv func(string) string, stdout io.Writer) int {
	if err := logArgs(getenv("SSR_FAKE_UV_LOG"), args); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "fakeuv:", err)
		return 90
	}
	if seconds, err := strconv.Atoi(getenv("SSR_FAKE_UV_SLEEP")); err == nil && seconds > 0 {
		time.Sleep(time.Duration(seconds) * time.Second)
	}
	if len(args) == 1 && args[0] == "--version" {
		_, _ = fmt.Fprintln(stdout, "uv 0.6.8 (fakeuv)")
		return 0
	}
	if len(args) > 0 && args[0] == "sync" && getenv("SSR_FAKE_UV_CREATE_VENV") == "1" {
		if err := createVenvPython(getenv("UV_PROJECT_ENVIRONMENT")); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, "fakeuv:", err)
			return 91
		}
	}
	code, err := strconv.Atoi(getenv("SSR_FAKE_UV_EXIT"))
	if err != nil {
		return 0
	}
	if code != 0 {
		_, _ = fmt.Fprintf(os.Stderr, "fakeuv: failing with exit code %d as asked\n", code)
	}
	return code
}

// logArgs appends one line holding args to path, when path is set.
func logArgs(path string, args []string) error {
	if path == "" {
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, werr := fmt.Fprintln(f, strings.Join(args, " "))
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	return werr
}

// createVenvPython copies this executable to <venv>\Scripts\python.exe, or to
// <venv>/bin/python off Windows.
func createVenvPython(venv string) error {
	if venv == "" {
		return fmt.Errorf("UV_PROJECT_ENVIRONMENT is not set")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	dir, name := filepath.Join(venv, "bin"), "python"
	if runtime.GOOS == "windows" {
		dir, name = filepath.Join(venv, "Scripts"), "python.exe"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name), data, 0o755)
}
