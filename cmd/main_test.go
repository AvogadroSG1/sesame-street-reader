package cmd

import (
	"fmt"
	"os"
	"runtime"
	"testing"
)

// TestMain runs the command tests without the Python sidecar, whatever the
// environment says, so that table layouts do not depend on the machine. The
// sidecar's own behaviour is tested in internal/sidecar and by the contracts.
func TestMain(m *testing.M) {
	if os.Getenv(fakeToolEnv) != "" {
		os.Exit(runFakeTool(os.Args[1:]))
	}
	_ = os.Unsetenv(sidecarPythonEnv)
	dataDir, err := os.MkdirTemp("", "ssr-cmd-data")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	configDir, err := os.MkdirTemp("", "ssr-cmd-config")
	if err != nil {
		_ = os.RemoveAll(dataDir)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cacheDir, err := os.MkdirTemp("", "ssr-cmd-cache")
	if err != nil {
		_ = os.RemoveAll(configDir)
		_ = os.RemoveAll(dataDir)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_ = os.Setenv(sidecarDataDirEnv, dataDir)
	_ = os.Setenv("XDG_CONFIG_HOME", configDir)
	_ = os.Setenv("XDG_CACHE_HOME", cacheDir)
	code := m.Run()
	_ = os.RemoveAll(cacheDir)
	_ = os.RemoveAll(configDir)
	_ = os.RemoveAll(dataDir)
	os.Exit(code)
}

// fakeToolEnv makes the test binary act as a provisioning tool instead of
// running tests, so tool tests need no shell and run on every OS.
const fakeToolEnv = "SSR_CMD_FAKE_TOOL"

// runFakeTool prints "out-$SSR_PROBE" to stdout and "err" to stderr, then
// exits with the code in args[0] (0 when absent).
func runFakeTool(args []string) int {
	_, _ = fmt.Fprintln(os.Stdout, "out-"+os.Getenv("SSR_PROBE"))
	_, _ = fmt.Fprintln(os.Stderr, "err")
	if len(args) > 0 && args[0] == "3" {
		return 3
	}
	return 0
}

// setTestHome points the home directory at home on every OS: HOME on Unix and
// USERPROFILE, which os.UserHomeDir reads, on Windows.
func setTestHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

// symlinkOrSkip creates link to target. Only on Windows, where creating a
// symlink needs Developer Mode or an elevated shell, does a failure skip the
// test; elsewhere it fails it.
func symlinkOrSkip(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("this Windows account cannot create symlinks: %v", err)
		}
		t.Fatal(err)
	}
}
