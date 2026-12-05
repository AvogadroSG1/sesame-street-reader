package cmd

import (
	"fmt"
	"os"
	"testing"
)

// TestMain runs the command tests without the Python sidecar, whatever the
// environment says, so that table layouts do not depend on the machine. The
// sidecar's own behaviour is tested in internal/sidecar and by the contracts.
func TestMain(m *testing.M) {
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
