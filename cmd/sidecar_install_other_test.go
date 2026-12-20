//go:build !windows

package cmd

import (
	"context"
	"io"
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
