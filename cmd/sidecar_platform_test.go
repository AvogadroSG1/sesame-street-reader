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

func (m mapEnv) set(key, value string) error {
	m[key] = value
	return nil
}

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestVenvPythonFor(t *testing.T) {
	venv := filepath.Join("root", ".venv")
	tests := map[string]string{
		"windows": filepath.Join(venv, "Scripts", "python.exe"),
		"linux":   filepath.Join(venv, "bin", "python"),
		"darwin":  filepath.Join(venv, "bin", "python"),
	}
	for goos, want := range tests {
		if got := venvPythonFor(goos, venv); got != want {
			t.Errorf("venvPythonFor(%q) = %q, want %q", goos, got, want)
		}
	}
}

func TestPackagedSidecarRootForIgnoresItOnWindows(t *testing.T) {
	if got := packagedSidecarRootFor("windows", "/packaged"); got != "" {
		t.Fatalf("windows packaged root = %q, want empty", got)
	}
	if got := packagedSidecarRootFor("darwin", "/packaged"); got != "/packaged" {
		t.Fatalf("darwin packaged root = %q, want /packaged", got)
	}
}

func TestUserSidecarRootFor(t *testing.T) {
	abs := t.TempDir()
	data, local, home := filepath.Join(abs, "data"), filepath.Join(abs, "local"), filepath.Join(abs, "home")
	withHome := func() (string, error) { return home, nil }
	noHome := func() (string, error) { return "", errors.New("no home") }
	under := func(base string) string { return filepath.Join(base, "sesame-street-reader") }
	tests := []struct {
		name string
		goos string
		env  mapEnv
		home func() (string, error)
		want string
	}{
		{"unix absolute XDG", "linux", mapEnv{"XDG_DATA_HOME": data, "LOCALAPPDATA": local}, withHome, under(data)},
		{"unix relative XDG", "linux", mapEnv{"XDG_DATA_HOME": "rel"}, withHome, under(filepath.Join(home, ".local", "share"))},
		{"unix ignores LOCALAPPDATA", "darwin", mapEnv{"LOCALAPPDATA": local}, withHome, under(filepath.Join(home, ".local", "share"))},
		{"unix without a home", "linux", mapEnv{}, noHome, ""},
		{"windows absolute XDG wins", "windows", mapEnv{"XDG_DATA_HOME": data, "LOCALAPPDATA": local}, noHome, under(data)},
		{"windows LOCALAPPDATA", "windows", mapEnv{"LOCALAPPDATA": local}, noHome, under(local)},
		{"windows relative XDG ignored", "windows", mapEnv{"XDG_DATA_HOME": "rel", "LOCALAPPDATA": local}, noHome, under(local)},
		{"windows ignores the home dir", "windows", mapEnv{}, withHome, ""},
		{"windows relative LOCALAPPDATA", "windows", mapEnv{"LOCALAPPDATA": "rel"}, withHome, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := userSidecarRootFor(tt.goos, tt.env.get, tt.home); got != tt.want {
				t.Fatalf("root = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestInstalledSidecarPythonFor(t *testing.T) {
	root := t.TempDir()
	windows := filepath.Join(root, "sidecar", ".venv", "Scripts", "python.exe")
	writeFile(t, windows)

	if got := installedSidecarPythonFor("windows", root); got != windows {
		t.Fatalf("windows interpreter = %q, want %q", got, windows)
	}
	if got := installedSidecarPythonFor("linux", root); got != "" {
		t.Fatalf("linux probed the Windows layout: %q", got)
	}
	if got := installedSidecarPythonFor("windows", ""); got != "" {
		t.Fatalf("empty root = %q", got)
	}
	dirRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dirRoot, "sidecar", ".venv", "Scripts", "python.exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := installedSidecarPythonFor("windows", dirRoot); got != "" {
		t.Fatalf("a directory counted as the interpreter: %q", got)
	}
}

func TestResolveSidecarPythonForWindows(t *testing.T) {
	user, packaged := t.TempDir(), t.TempDir()
	userPython := filepath.Join(user, "sidecar", ".venv", "Scripts", "python.exe")
	writeFile(t, userPython)
	writeFile(t, filepath.Join(packaged, "sidecar", ".venv", "Scripts", "python.exe"))

	env := mapEnv{}
	if got := resolveSidecarPythonFor("windows", env.get, env.set, packaged, user); got != userPython {
		t.Fatalf("python = %q, want the user root's %q", got, userPython)
	}
	if got := env[sidecarModelCacheEnv]; got != filepath.Join(user, "models") {
		t.Fatalf("%s = %q, want the user root's models", sidecarModelCacheEnv, got)
	}

	env = mapEnv{sidecarModelCacheEnv: "/my/models"}
	resolveSidecarPythonFor("windows", env.get, env.set, "", user)
	if got := env[sidecarModelCacheEnv]; got != "/my/models" {
		t.Fatalf("a set %s was replaced with %q", sidecarModelCacheEnv, got)
	}

	env = mapEnv{sidecarPythonEnv: `C:\py\python.exe`}
	if got := resolveSidecarPythonFor("windows", env.get, env.set, "", user); got != `C:\py\python.exe` {
		t.Fatalf("the override lost: %q", got)
	}
	if _, ok := env[sidecarModelCacheEnv]; ok {
		t.Fatalf("the override still set %s", sidecarModelCacheEnv)
	}

	env = mapEnv{}
	if got := resolveSidecarPythonFor("windows", env.get, env.set, packaged, t.TempDir()); got != "" {
		t.Fatalf("windows used the packaged root: %q", got)
	}
	if _, ok := env[sidecarModelCacheEnv]; ok {
		t.Fatalf("no sidecar still set %s", sidecarModelCacheEnv)
	}
}

func TestResolveSidecarPythonForUnixKeepsUserModelsAlone(t *testing.T) {
	user, packaged := t.TempDir(), t.TempDir()
	userPython := filepath.Join(user, "sidecar", ".venv", "bin", "python")
	writeFile(t, userPython)

	env := mapEnv{}
	if got := resolveSidecarPythonFor("linux", env.get, env.set, packaged, user); got != userPython {
		t.Fatalf("python = %q, want %q", got, userPython)
	}
	if _, ok := env[sidecarModelCacheEnv]; ok {
		t.Fatalf("the unix user root set %s", sidecarModelCacheEnv)
	}

	packagedPython := filepath.Join(packaged, "sidecar", ".venv", "bin", "python")
	writeFile(t, packagedPython)
	if got := resolveSidecarPythonFor("darwin", env.get, env.set, packaged, user); got != packagedPython {
		t.Fatalf("python = %q, want the packaged %q", got, packagedPython)
	}
	if got := env[sidecarModelCacheEnv]; got != filepath.Join(packaged, "models") {
		t.Fatalf("%s = %q, want the packaged models", sidecarModelCacheEnv, got)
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
