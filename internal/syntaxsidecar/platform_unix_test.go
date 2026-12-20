//go:build !windows

package syntaxsidecar

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

func TestResolvePythonUsesPackagedSidecarAndItsModels(t *testing.T) {
	root, data := t.TempDir(), t.TempDir()
	vars := map[string]string{DataDirEnv: data}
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

	got, child := ResolvePython(hostenv.New("", vars), root)
	if got != user {
		t.Fatalf("without a packaged sidecar: %q, want %q", got, user)
	}
	if child != nil {
		t.Fatalf("the user sidecar changed the environment: %s = %q", ModelCacheEnv, child.Getenv(ModelCacheEnv))
	}

	if err := os.WriteFile(packaged, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	got, child = ResolvePython(hostenv.New("", vars), root)
	if got != packaged {
		t.Fatalf("with a packaged sidecar: %q, want %q", got, packaged)
	}
	if child == nil || child.Getenv(ModelCacheEnv) != filepath.Join(root, "models") {
		t.Fatalf("child environment %s = %v, want the packaged models", ModelCacheEnv, child)
	}

	custom := map[string]string{DataDirEnv: data, ModelCacheEnv: "/custom/cache"}
	if _, child := ResolvePython(hostenv.New("", custom), root); child != nil {
		t.Fatalf("a set %s was replaced with %q", ModelCacheEnv, child.Getenv(ModelCacheEnv))
	}

	custom = map[string]string{DataDirEnv: data, PythonEnv: "/override/python"}
	if got, _ := ResolvePython(hostenv.New("", custom), root); got != "/override/python" {
		t.Fatalf("the env override lost to the packaged sidecar: %q", got)
	}
}

func TestResolvePythonNeverChangesTheProcessEnvironment(t *testing.T) {
	root := t.TempDir()
	t.Setenv(PythonEnv, "")
	t.Setenv(ModelCacheEnv, "")
	t.Setenv(DataDirEnv, t.TempDir())
	packaged := filepath.Join(root, "sidecar", ".venv", "bin", "python")
	if err := os.MkdirAll(filepath.Dir(packaged), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(packaged, nil, 0o755); err != nil {
		t.Fatal(err)
	}

	got, child := ResolvePython(hostenv.Env{}, root)
	if got != packaged || child == nil {
		t.Fatalf("ResolvePython = %q, %v, want the packaged sidecar and a child environment", got, child)
	}
	if v := os.Getenv(ModelCacheEnv); v != "" {
		t.Fatalf("the process %s was set to %q", ModelCacheEnv, v)
	}
}

func TestResolvePythonIgnoresRelativeXDGDataHome(t *testing.T) {
	home := t.TempDir()
	env := hostenv.New("", map[string]string{"HOME": home, DataDirEnv: "relative/data/dir"})
	want := filepath.Join(home, ".local", "share", "sesame-street-reader", "sidecar", ".venv", "bin", "python")
	if err := os.MkdirAll(filepath.Dir(want), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(want, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if got, _ := ResolvePython(env, ""); got != want {
		t.Fatalf("ResolvePython() = %q, want %q", got, want)
	}
}
