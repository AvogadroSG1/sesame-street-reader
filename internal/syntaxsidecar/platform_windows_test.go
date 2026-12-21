//go:build windows

package syntaxsidecar

import (
	"path/filepath"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

func TestWindowsVenvLayout(t *testing.T) {
	root := t.TempDir()
	python := filepath.Join(root, "sidecar", ".venv", "Scripts", "python.exe")
	writeFile(t, python)
	if got := InstalledPythonFor(GOOS, root); got != python {
		t.Fatalf("InstalledPythonFor = %q, want %q", got, python)
	}
}

func TestWindowsResolvesTheLocalAppDataSidecar(t *testing.T) {
	local := t.TempDir()
	root := filepath.Join(local, "sesame-street-reader")
	python := filepath.Join(root, "sidecar", ".venv", "Scripts", "python.exe")
	writeFile(t, python)
	env := hostenv.New("", map[string]string{LocalAppDataEnv: local})

	got, child := ResolvePython(env, t.TempDir())
	if got != python {
		t.Fatalf("ResolvePython = %q, want %q", got, python)
	}
	if child == nil || child.Getenv(ModelCacheEnv) != filepath.Join(root, "models") {
		t.Fatalf("child environment %s = %v, want the user root's models", ModelCacheEnv, child)
	}

	// A relative XDG_DATA_HOME is ignored, as on Unix, and LOCALAPPDATA is used.
	relative := hostenv.New("", map[string]string{LocalAppDataEnv: local, DataDirEnv: `relative\data`})
	if got, _ := ResolvePython(relative, ""); got != python {
		t.Fatalf("with a relative XDG_DATA_HOME: %q, want %q", got, python)
	}
}
