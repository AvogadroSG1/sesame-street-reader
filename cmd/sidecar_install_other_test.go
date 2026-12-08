//go:build !windows

package cmd

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Packaged roots exist only off Windows: Windows builds never set sidecarRoot,
// and sidecar_platform_windows_test.go checks that Windows ignores it.

func TestSidecarInstallPackagedRootKeepsModelsBesideIt(t *testing.T) {
	root := t.TempDir()
	setSidecarRoot(t, root)
	t.Setenv(sidecarModelCacheEnv, "")
	calls := stubSidecarTools(t, true, "")

	if err := runSidecarInstall(context.Background(), io.Discard, io.Discard, ""); err != nil {
		t.Fatalf("runSidecarInstall: %v", err)
	}
	for _, call := range *calls {
		if got := envValue(call.env, sidecarModelCacheEnv); got != filepath.Join(root, "models") {
			t.Fatalf("%s for %s = %q", sidecarModelCacheEnv, call.name, got)
		}
	}

	t.Setenv(sidecarModelCacheEnv, "/custom/cache")
	*calls = nil
	if err := runSidecarInstall(context.Background(), io.Discard, io.Discard, ""); err != nil {
		t.Fatalf("runSidecarInstall: %v", err)
	}
	if got := envValue((*calls)[0].env, sidecarModelCacheEnv); got != "/custom/cache" {
		t.Fatalf("a set %s was replaced with %q", sidecarModelCacheEnv, got)
	}
}

func TestSidecarInstallRootPrefersThePackagedRoot(t *testing.T) {
	t.Setenv(sidecarDataDirEnv, t.TempDir())
	setSidecarRoot(t, "/packaged/root")
	if got, err := sidecarInstallRoot(""); err != nil || got != "/packaged/root" {
		t.Fatalf("packaged root = %q, %v", got, err)
	}
}

func TestResolveSidecarPythonUsesPackagedSidecarAndItsModels(t *testing.T) {
	root, data := t.TempDir(), t.TempDir()
	setSidecarRoot(t, root)
	t.Setenv(sidecarPythonEnv, "")
	t.Setenv(sidecarDataDirEnv, data)
	t.Setenv(sidecarModelCacheEnv, "")
	user := filepath.Join(data, "sesame-street-reader", "sidecar", ".venv", "bin", "python")
	packaged := filepath.Join(root, "sidecar", ".venv", "bin", "python")
	for _, python := range []string{user, packaged} {
		if err := os.MkdirAll(filepath.Dir(python), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(user, nil, 0o755); err != nil {
		t.Fatal(err)
	}

	if got := resolveSidecarPython(); got != user {
		t.Fatalf("without a packaged sidecar: %q, want %q", got, user)
	}
	if got := os.Getenv(sidecarModelCacheEnv); got != "" {
		t.Fatalf("the user sidecar set %s = %q", sidecarModelCacheEnv, got)
	}

	if err := os.WriteFile(packaged, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := resolveSidecarPython(); got != packaged {
		t.Fatalf("with a packaged sidecar: %q, want %q", got, packaged)
	}
	if got := os.Getenv(sidecarModelCacheEnv); got != filepath.Join(root, "models") {
		t.Fatalf("%s = %q", sidecarModelCacheEnv, got)
	}

	t.Setenv(sidecarModelCacheEnv, "/custom/cache")
	resolveSidecarPython()
	if got := os.Getenv(sidecarModelCacheEnv); got != "/custom/cache" {
		t.Fatalf("a set %s was replaced with %q", sidecarModelCacheEnv, got)
	}

	t.Setenv(sidecarPythonEnv, "/override/python")
	if got := resolveSidecarPython(); got != "/override/python" {
		t.Fatalf("the env override lost to the packaged sidecar: %q", got)
	}
}
