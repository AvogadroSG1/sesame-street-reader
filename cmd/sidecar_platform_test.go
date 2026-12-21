package cmd

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// mapEnv is a getenv/setenv pair over a map, so tests can run the Windows rules
// on any host without touching the process environment.
type mapEnv map[string]string

func (m mapEnv) get(key string) string { return m[key] }

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestSidecarInstallEnvFor(t *testing.T) {
	root := filepath.FromSlash("/r/sesame-street-reader")
	project := "UV_PROJECT_ENVIRONMENT=" + filepath.Join(root, "sidecar", ".venv")
	python := "UV_PYTHON_INSTALL_DIR=" + filepath.Join(root, "python")
	tests := []struct {
		name     string
		goos     string
		env      mapEnv
		packaged string
		want     []string
	}{
		{"windows defaults", "windows", mapEnv{}, "", []string{
			project, python, "UV_MANAGED_PYTHON=1",
			"UV_CACHE_DIR=" + filepath.Join(root, "uv-cache"),
			"SESAME_MODEL_CACHE=" + filepath.Join(root, "models"),
		}},
		{"windows keeps caller caches", "windows", mapEnv{"UV_CACHE_DIR": "/c", "SESAME_MODEL_CACHE": "/m"}, "", []string{
			project, python, "UV_MANAGED_PYTHON=1",
		}},
		{"unix user root", "linux", mapEnv{}, "", []string{project, python}},
		{"unix other packaged root", "linux", mapEnv{}, "/elsewhere", []string{project, python}},
		{"unix packaged root", "darwin", mapEnv{}, root, []string{
			project, python, "SESAME_MODEL_CACHE=" + filepath.Join(root, "models"),
		}},
		{"unix packaged root with caller models", "darwin", mapEnv{"SESAME_MODEL_CACHE": "/m"}, root, []string{project, python}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sidecarInstallEnvFor(tt.goos, tt.env.get, root, tt.packaged)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("env (-want +got):\n%s", diff)
			}
		})
	}
}

// stubExecutable points osExecutable at exe and lookPath at a PATH uv.
func stubExecutable(t *testing.T, exe string, exeErr error) {
	t.Helper()
	oldExe, oldLook := osExecutable, lookPath
	t.Cleanup(func() { osExecutable, lookPath = oldExe, oldLook })
	osExecutable = func() (string, error) { return exe, exeErr }
	lookPath = func(name string) (string, error) {
		if name != "uv" {
			return "", errors.New("unexpected lookup " + name)
		}
		return "/path/uv", nil
	}
}

// bundledLayout writes <dir>/sesame-street-reader.exe and <dir>/uv/uv.exe and
// returns the executable and the bundled uv with symlinks resolved.
func bundledLayout(t *testing.T) (string, string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "sesame-street-reader.exe")
	uv := filepath.Join(dir, "uv", "uv.exe")
	writeFile(t, exe)
	writeFile(t, uv)
	return exe, uv
}

func TestFindUVForPrefersTheBundledUVOnWindows(t *testing.T) {
	exe, uv := bundledLayout(t)
	stubExecutable(t, exe, nil)
	if got, err := findUVFor("windows"); err != nil || got != uv {
		t.Fatalf("uv = %q, %v, want the bundled %q", got, err, uv)
	}
	if got, err := findUVFor("linux"); err != nil || got != "/path/uv" {
		t.Fatalf("linux uv = %q, %v, want PATH only", got, err)
	}
}

func TestFindUVForResolvesASymlinkedExecutable(t *testing.T) {
	exe, uv := bundledLayout(t)
	shim := filepath.Join(t.TempDir(), "shims", "sesame-street-reader.exe")
	if err := os.MkdirAll(filepath.Dir(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	symlinkOrSkip(t, exe, shim)
	stubExecutable(t, shim, nil)
	if got, err := findUVFor("windows"); err != nil || got != uv {
		t.Fatalf("uv = %q, %v, want the bundled %q beside the link target", got, err, uv)
	}
}

func TestFindUVForFallsBackToPath(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "sesame-street-reader.exe")
	writeFile(t, exe)
	if err := os.MkdirAll(filepath.Join(dir, "uv", "uv.exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		exe    string
		exeErr error
	}{
		{"no bundled uv", filepath.Join(t.TempDir(), "sesame-street-reader.exe"), nil},
		{"bundled uv is a directory", exe, nil},
		{"executable unknown", exe, errors.New("no executable")},
		{"executable missing", filepath.Join(dir, "missing", "sesame-street-reader.exe"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubExecutable(t, tt.exe, tt.exeErr)
			if got, err := findUVFor("windows"); err != nil || got != "/path/uv" {
				t.Fatalf("uv = %q, %v, want PATH's", got, err)
			}
		})
	}

	stubExecutable(t, exe, nil)
	lookPath = func(string) (string, error) { return "", errors.New("not found") }
	if _, err := findUVFor("windows"); err == nil {
		t.Fatal("a missing uv returned no error")
	}
}

func TestWithSmartAppControlHint(t *testing.T) {
	base := errors.New("install the sidecar environment: exit status 1")
	tests := []struct {
		name     string
		goos     string
		state    uint64
		stateErr error
		hint     bool
	}{
		{"off", "windows", 0, nil, false},
		{"on", "windows", 1, nil, true},
		{"evaluation", "windows", 2, nil, false},
		{"unreadable", "windows", 1, errors.New("access denied"), false},
		{"not windows", "linux", 1, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reads := 0
			got := withSmartAppControlHint(tt.goos, base, func() (uint64, error) {
				reads++
				return tt.state, tt.stateErr
			})
			if !errors.Is(got, base) {
				t.Fatalf("the hint lost the cause: %v", got)
			}
			want := base.Error()
			if tt.hint {
				want += "\n" + smartAppControlHint
			}
			if got.Error() != want {
				t.Fatalf("error = %q, want %q", got.Error(), want)
			}
			if tt.goos != "windows" && reads != 0 {
				t.Fatalf("read the Smart App Control state on %s", tt.goos)
			}
		})
	}
	if strings.Contains(smartAppControlHint, "\n") ||
		!strings.HasSuffix(smartAppControlHint, "https://github.com/AvogadroSG1/sesame-street-reader/blob/main/SETUP.md#smart-app-control") {
		t.Fatalf("hint = %q, want one line ending in the SETUP.md link", smartAppControlHint)
	}
}

func TestFindUVForUsesTheUnresolvedDirectoryWhenSymlinksCannotBeResolved(t *testing.T) {
	exe, uv := bundledLayout(t)
	// The executable itself is gone, so EvalSymlinks fails; its directory
	// still holds the bundled uv.
	if err := os.Remove(exe); err != nil {
		t.Fatal(err)
	}
	stubExecutable(t, exe, nil)
	if got, err := findUVFor("windows"); err != nil || got != uv {
		t.Fatalf("uv = %q, %v, want the bundled %q", got, err, uv)
	}
}

func TestSidecarInstallRootForNamesTheMissingVariable(t *testing.T) {
	setSidecarRoot(t, "")
	t.Setenv(sidecarDataDirEnv, "")
	t.Setenv(localAppDataEnv, "")
	setTestHome(t, "")
	tests := map[string]string{
		"linux":   "no home directory is set: pass --dir",
		"darwin":  "no home directory is set: pass --dir",
		"windows": "LOCALAPPDATA is not set to an absolute path: pass --dir",
	}
	for goos, want := range tests {
		if _, err := sidecarInstallRootFor(goos, ""); err == nil || err.Error() != want {
			t.Errorf("%s error = %v, want %q", goos, err, want)
		}
	}

	local := t.TempDir()
	t.Setenv(localAppDataEnv, local)
	if got, err := sidecarInstallRootFor("windows", ""); err != nil || got != filepath.Join(local, "sesame-street-reader") {
		t.Fatalf("windows root = %q, %v", got, err)
	}
}

// runSidecarInstallFor must take uv from findUVFor(goos): on Windows the
// bundled uv.exe wins over PATH, elsewhere PATH is used.
func TestRunSidecarInstallForUsesTheBundledUVOnlyOnWindows(t *testing.T) {
	exe, uv := bundledLayout(t)
	calls := stubSidecarTools(t, false, "")
	old := osExecutable
	t.Cleanup(func() { osExecutable = old })
	osExecutable = func() (string, error) { return exe, nil }
	t.Setenv(uvCacheDirEnv, "")
	t.Setenv(sidecarModelCacheEnv, "")

	root := t.TempDir()
	err := runSidecarInstallFor(context.Background(), "windows", io.Discard, io.Discard, root)
	wantPython := filepath.Join(root, "sidecar", ".venv", "Scripts", "python.exe")
	if err == nil || !strings.Contains(err.Error(), wantPython) {
		t.Fatalf("error = %v, want it to name %q", err, wantPython)
	}
	if len(*calls) != 1 || (*calls)[0].name != uv {
		t.Fatalf("calls = %+v, want one run of the bundled %q", *calls, uv)
	}
	if got := envValue((*calls)[0].env, uvManagedPythonEnv); got != "1" {
		t.Fatalf("%s = %q, want 1", uvManagedPythonEnv, got)
	}

	*calls = nil
	if err := runSidecarInstallFor(context.Background(), "linux", io.Discard, io.Discard, root); err == nil {
		t.Fatal("linux install without an interpreter succeeded")
	}
	if len(*calls) != 1 || (*calls)[0].name != "/fake/uv" {
		t.Fatalf("calls = %+v, want one run of PATH's uv", *calls)
	}
}

// An MCPB Bundle on macOS holds server/sesame-street-reader beside
// server/uv/uv. GUI hosts may have no shell tools on PATH, so setup and manual
// repair take the bundled uv before they search PATH.
func TestFindUVForPrefersTheBundledUVOnMacOS(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "server", "sesame-street-reader")
	uv := filepath.Join(dir, "server", "uv", "uv")
	writeFile(t, exe)
	writeFile(t, uv)
	stubExecutable(t, exe, nil)
	if got, err := findUVFor("darwin"); err != nil || got != uv {
		t.Fatalf("darwin uv = %q, %v, want the bundled %q", got, err, uv)
	}
	// The Windows file name does not satisfy a macOS lookup, and the reverse.
	if got, err := findUVFor("windows"); err != nil || got != "/path/uv" {
		t.Fatalf("windows uv = %q, %v, want PATH's: server/uv/uv.exe is absent", got, err)
	}

	if err := os.Remove(uv); err != nil {
		t.Fatal(err)
	}
	if got, err := findUVFor("darwin"); err != nil || got != "/path/uv" {
		t.Fatalf("darwin uv without a bundled copy = %q, %v, want PATH's", got, err)
	}
}
