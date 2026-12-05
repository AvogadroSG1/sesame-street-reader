//go:build windows

package cmd

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsVenvLayout(t *testing.T) {
	root := t.TempDir()
	python := filepath.Join(root, "sidecar", ".venv", "Scripts", "python.exe")
	writeFile(t, python)
	if got := installedSidecarPythonFor(sidecarGOOS, root); got != python {
		t.Fatalf("installedSidecarPythonFor = %q, want %q", got, python)
	}
}

func TestWindowsResolvesTheLocalAppDataSidecar(t *testing.T) {
	local := t.TempDir()
	setSidecarRoot(t, t.TempDir())
	t.Setenv(sidecarPythonEnv, "")
	t.Setenv(sidecarDataDirEnv, "")
	t.Setenv(localAppDataEnv, local)
	t.Setenv(sidecarModelCacheEnv, "")
	root := filepath.Join(local, "sesame-street-reader")
	python := filepath.Join(root, "sidecar", ".venv", "Scripts", "python.exe")
	writeFile(t, python)

	if got := resolveSidecarPython(); got != python {
		t.Fatalf("resolveSidecarPython = %q, want %q", got, python)
	}
	if got := os.Getenv(sidecarModelCacheEnv); got != filepath.Join(root, "models") {
		t.Fatalf("%s = %q", sidecarModelCacheEnv, got)
	}
	if got, err := sidecarInstallRoot(""); err != nil || got != root {
		t.Fatalf("install root = %q, %v, want %q", got, err, root)
	}

	// A relative XDG_DATA_HOME is ignored, as on Unix, and LOCALAPPDATA is used.
	t.Setenv(sidecarDataDirEnv, `relative\data`)
	if got := resolveSidecarPython(); got != python {
		t.Fatalf("with a relative XDG_DATA_HOME: %q, want %q", got, python)
	}
}

func TestWindowsInstallEnvAndMissingInterpreter(t *testing.T) {
	root := t.TempDir()
	t.Setenv(uvCacheDirEnv, "")
	t.Setenv(sidecarModelCacheEnv, "")
	calls := stubSidecarTools(t, false, "")

	err := runSidecarInstall(context.Background(), io.Discard, io.Discard, root)
	want := filepath.Join(root, "sidecar", ".venv", "Scripts", "python.exe")
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want it to name %q", err, want)
	}
	env := (*calls)[0].env
	for key, want := range map[string]string{
		uvManagedPythonEnv:   "1",
		uvCacheDirEnv:        filepath.Join(root, "uv-cache"),
		sidecarModelCacheEnv: filepath.Join(root, "models"),
	} {
		if got := envValue(env, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestWindowsInstallFailureAddsTheSmartAppControlHint(t *testing.T) {
	stubSidecarTools(t, true, "/fake/uv")
	old := smartAppControlState
	t.Cleanup(func() { smartAppControlState = old })
	smartAppControlState = func() (uint64, error) { return smartAppControlOn, nil }

	_, _, err := executeSidecar(t, "install", "--dir", t.TempDir())
	if err == nil || !strings.HasSuffix(err.Error(), "\n"+smartAppControlHint) {
		t.Fatalf("error = %v, want it to end with the hint", err)
	}
}

func TestReadSmartAppControlStateOnWindows(t *testing.T) {
	state, err := readSmartAppControlState()
	if err != nil && errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("the Windows reader reported ErrUnsupported: %v", err)
	}
	t.Logf("Smart App Control state = %d, err = %v", state, err)
}

func TestWindowsInstallRunsTheBundledUV(t *testing.T) {
	exe, uv := bundledLayout(t)
	calls := stubSidecarTools(t, false, "")
	old := osExecutable
	t.Cleanup(func() { osExecutable = old })
	osExecutable = func() (string, error) { return exe, nil }

	if err := runSidecarInstall(context.Background(), io.Discard, io.Discard, t.TempDir()); err == nil {
		t.Fatal("no interpreter was created, so install should fail")
	}
	if len(*calls) == 0 || (*calls)[0].name != uv {
		t.Fatalf("calls = %+v, want the bundled %q first", *calls, uv)
	}
}
