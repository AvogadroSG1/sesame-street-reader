package syntaxsidecar

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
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
		if got := VenvPythonFor(goos, venv); got != want {
			t.Errorf("VenvPythonFor(%q) = %q, want %q", goos, got, want)
		}
	}
}

func TestPackagedSidecarRootForIgnoresItOnWindows(t *testing.T) {
	if got := PackagedRootFor("windows", "/packaged"); got != "" {
		t.Fatalf("windows packaged root = %q, want empty", got)
	}
	if got := PackagedRootFor("darwin", "/packaged"); got != "/packaged" {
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
			if got := UserRootFor(tt.goos, tt.env.get, tt.home); got != tt.want {
				t.Fatalf("root = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestInstalledSidecarPythonFor(t *testing.T) {
	root := t.TempDir()
	windows := filepath.Join(root, "sidecar", ".venv", "Scripts", "python.exe")
	writeFile(t, windows)

	if got := InstalledPythonFor("windows", root); got != windows {
		t.Fatalf("windows interpreter = %q, want %q", got, windows)
	}
	if got := InstalledPythonFor("linux", root); got != "" {
		t.Fatalf("linux probed the Windows layout: %q", got)
	}
	if got := InstalledPythonFor("windows", ""); got != "" {
		t.Fatalf("empty root = %q", got)
	}
	dirRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dirRoot, "sidecar", ".venv", "Scripts", "python.exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := InstalledPythonFor("windows", dirRoot); got != "" {
		t.Fatalf("a directory counted as the interpreter: %q", got)
	}
}

func TestResolveSidecarPythonForWindows(t *testing.T) {
	user, packaged := t.TempDir(), t.TempDir()
	userPython := filepath.Join(user, "sidecar", ".venv", "Scripts", "python.exe")
	writeFile(t, userPython)
	writeFile(t, filepath.Join(packaged, "sidecar", ".venv", "Scripts", "python.exe"))

	env := mapEnv{}
	if got := ResolvePythonFor("windows", env.get, env.set, packaged, user); got != userPython {
		t.Fatalf("python = %q, want the user root's %q", got, userPython)
	}
	if got := env[ModelCacheEnv]; got != filepath.Join(user, "models") {
		t.Fatalf("%s = %q, want the user root's models", ModelCacheEnv, got)
	}

	env = mapEnv{ModelCacheEnv: "/my/models"}
	ResolvePythonFor("windows", env.get, env.set, "", user)
	if got := env[ModelCacheEnv]; got != "/my/models" {
		t.Fatalf("a set %s was replaced with %q", ModelCacheEnv, got)
	}

	env = mapEnv{PythonEnv: `C:\py\python.exe`}
	if got := ResolvePythonFor("windows", env.get, env.set, "", user); got != `C:\py\python.exe` {
		t.Fatalf("the override lost: %q", got)
	}
	if _, ok := env[ModelCacheEnv]; ok {
		t.Fatalf("the override still set %s", ModelCacheEnv)
	}

	env = mapEnv{}
	if got := ResolvePythonFor("windows", env.get, env.set, packaged, t.TempDir()); got != "" {
		t.Fatalf("windows used the packaged root: %q", got)
	}
	if _, ok := env[ModelCacheEnv]; ok {
		t.Fatalf("no sidecar still set %s", ModelCacheEnv)
	}
}

func TestResolveSidecarPythonForUnixKeepsUserModelsAlone(t *testing.T) {
	user, packaged := t.TempDir(), t.TempDir()
	userPython := filepath.Join(user, "sidecar", ".venv", "bin", "python")
	writeFile(t, userPython)

	env := mapEnv{}
	if got := ResolvePythonFor("linux", env.get, env.set, packaged, user); got != userPython {
		t.Fatalf("python = %q, want %q", got, userPython)
	}
	if _, ok := env[ModelCacheEnv]; ok {
		t.Fatalf("the unix user root set %s", ModelCacheEnv)
	}

	packagedPython := filepath.Join(packaged, "sidecar", ".venv", "bin", "python")
	writeFile(t, packagedPython)
	if got := ResolvePythonFor("darwin", env.get, env.set, packaged, user); got != packagedPython {
		t.Fatalf("python = %q, want the packaged %q", got, packagedPython)
	}
	if got := env[ModelCacheEnv]; got != filepath.Join(packaged, "models") {
		t.Fatalf("%s = %q, want the packaged models", ModelCacheEnv, got)
	}
}
