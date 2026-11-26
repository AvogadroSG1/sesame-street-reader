package cmd

import (
	"os"
	"testing"
)

// TestMain runs the command tests without the Python sidecar, whatever the
// environment says, so that table layouts do not depend on the machine. The
// sidecar's own behaviour is tested in internal/sidecar and by the contracts.
func TestMain(m *testing.M) {
	_ = os.Unsetenv(sidecarPythonEnv)
	dataDir, err := os.MkdirTemp("", "ssr-cmd-data")
	if err == nil {
		_ = os.Setenv(sidecarDataDirEnv, dataDir)
	}
	code := m.Run()
	if dataDir != "" {
		_ = os.RemoveAll(dataDir)
	}
	os.Exit(code)
}
