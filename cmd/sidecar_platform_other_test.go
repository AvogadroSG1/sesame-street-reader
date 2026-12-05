//go:build !windows

package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSidecarInstallCommandAddsNoSmartAppControlHintOffWindows(t *testing.T) {
	stubSidecarTools(t, true, "/fake/uv")
	old := smartAppControlState
	t.Cleanup(func() { smartAppControlState = old })
	smartAppControlState = func() (uint64, error) { return smartAppControlOn, nil }

	_, _, err := executeSidecar(t, "install", "--dir", t.TempDir())
	if err == nil || strings.Contains(err.Error(), "Smart App Control") {
		t.Fatalf("error = %v, want a failure without the hint", err)
	}
}

func TestReadSmartAppControlStateOffWindows(t *testing.T) {
	if _, err := readSmartAppControlState(); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("err = %v, want ErrUnsupported", err)
	}
}

// The Windows counterpart, which falls back to LOCALAPPDATA, is in
// sidecar_platform_windows_test.go.
func TestResolveSidecarPythonIgnoresRelativeXDGDataHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv(sidecarPythonEnv, "")
	setTestHome(t, home)
	t.Setenv(sidecarDataDirEnv, "relative/data/dir")

	want := filepath.Join(home, ".local", "share", "sesame-street-reader", "sidecar", ".venv", "bin", "python")
	if err := os.MkdirAll(filepath.Dir(want), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(want, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if got := resolveSidecarPython(); got != want {
		t.Fatalf("resolveSidecarPython() = %q, want %q", got, want)
	}
}
