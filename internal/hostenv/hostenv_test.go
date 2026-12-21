package hostenv_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

func TestExplicitEnvironmentIgnoresTheProcess(t *testing.T) {
	t.Setenv("HOSTENV_PROBE", "from the process")
	t.Setenv("HOME", t.TempDir())
	cwd := t.TempDir()
	env := hostenv.New(cwd, map[string]string{
		"HOSTENV_PROBE": "from the map", "HOME": "/explicit/home", "USERPROFILE": "/explicit/home", "home": "/explicit/home",
	})

	if got := env.Getenv("HOSTENV_PROBE"); got != "from the map" {
		t.Fatalf("Getenv = %q, want the map value", got)
	}
	if got := env.Getenv("HOSTENV_ABSENT"); got != "" {
		t.Fatalf("Getenv of an absent key = %q, want empty", got)
	}
	home, err := env.UserHomeDir()
	if err != nil || home != "/explicit/home" {
		t.Fatalf("UserHomeDir = %q, %v, want /explicit/home", home, err)
	}
}

func TestExplicitEnvironmentResolvesRelativePathsAgainstItsOwnDirectory(t *testing.T) {
	cwd := t.TempDir()
	env := hostenv.New(cwd, nil)

	got, err := env.Abs(filepath.Join("docs", "a.md"))
	if err != nil {
		t.Fatalf("Abs: %v", err)
	}
	if want := filepath.Join(cwd, "docs", "a.md"); got != want {
		t.Fatalf("Abs = %q, want %q", got, want)
	}
	abs := filepath.Join(cwd, "x")
	if got, _ := env.Abs(abs); got != abs {
		t.Fatalf("Abs of an absolute path = %q, want %q", got, abs)
	}
}

func TestExplicitEnvironmentWithoutADirectoryRejectsRelativePaths(t *testing.T) {
	if _, err := hostenv.New("", nil).Abs("rel"); err == nil {
		t.Fatal("Abs(rel) succeeded with no base directory, want an error")
	}
}

func TestExplicitEnvironmentFindsTheXDGConfigAndCacheDirs(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		t.Skip("XDG rules apply to Unix hosts other than macOS")
	}
	cfg, cache, home := t.TempDir(), t.TempDir(), t.TempDir()
	env := hostenv.New("", map[string]string{"XDG_CONFIG_HOME": cfg, "XDG_CACHE_HOME": cache, "HOME": home})
	if got, err := env.UserConfigDir(); err != nil || got != cfg {
		t.Fatalf("UserConfigDir = %q, %v, want %q", got, err, cfg)
	}
	if got, err := env.UserCacheDir(); err != nil || got != cache {
		t.Fatalf("UserCacheDir = %q, %v, want %q", got, err, cache)
	}
	bare := hostenv.New("", map[string]string{"HOME": home})
	if got, _ := bare.UserConfigDir(); got != filepath.Join(home, ".config") {
		t.Fatalf("default UserConfigDir = %q, want $HOME/.config", got)
	}
	if got, _ := bare.UserCacheDir(); got != filepath.Join(home, ".cache") {
		t.Fatalf("default UserCacheDir = %q, want $HOME/.cache", got)
	}
}

func TestExplicitEnvironmentListsItsVariablesForChildren(t *testing.T) {
	env := hostenv.New("", map[string]string{"B": "2", "A": "1"})
	got := env.Environ()
	if len(got) != 2 || got[0] != "A=1" || got[1] != "B=2" {
		t.Fatalf("Environ = %v, want [A=1 B=2]", got)
	}
	if env.IsProcess() {
		t.Fatal("an explicit environment reports itself as the process environment")
	}
}

func TestWithOverlaysAVariableWithoutTouchingTheOriginal(t *testing.T) {
	base := hostenv.New("", map[string]string{"A": "1"})
	next := base.With("A", "9").With("C", "3")
	if base.Getenv("A") != "1" || base.Getenv("C") != "" {
		t.Fatalf("With changed the original: A=%q C=%q", base.Getenv("A"), base.Getenv("C"))
	}
	if next.Getenv("A") != "9" || next.Getenv("C") != "3" {
		t.Fatalf("With result: A=%q C=%q", next.Getenv("A"), next.Getenv("C"))
	}
}

func TestZeroValueIsTheProcessEnvironment(t *testing.T) {
	t.Setenv("HOSTENV_PROBE", "process")
	var env hostenv.Env
	if !env.IsProcess() || env.Getenv("HOSTENV_PROBE") != "process" {
		t.Fatalf("zero Env: IsProcess=%t Getenv=%q", env.IsProcess(), env.Getenv("HOSTENV_PROBE"))
	}
	if env.Environ() != nil {
		t.Fatal("the process environment must leave a child's environment unset so it inherits")
	}
	if got := env.Path("rel"); got != "rel" {
		t.Fatalf("Path(rel) = %q, want it untouched", got)
	}
}

func TestLookupEnvSeparatesEmptyFromUnset(t *testing.T) {
	t.Setenv("HOSTENV_EMPTY", "")
	explicit := hostenv.New("", map[string]string{"SET_EMPTY": "", "SET_VALUE": "v"})
	process := hostenv.Env{}
	for _, tc := range []struct {
		name    string
		env     hostenv.Env
		key     string
		value   string
		present bool
	}{
		{"explicit empty", explicit, "SET_EMPTY", "", true},
		{"explicit value", explicit, "SET_VALUE", "v", true},
		{"explicit unset", explicit, "NOT_SET", "", false},
		{"process empty", process, "HOSTENV_EMPTY", "", true},
		{"process unset", process, "HOSTENV_NEVER_SET_ANYWHERE", "", false},
	} {
		value, present := tc.env.LookupEnv(tc.key)
		if value != tc.value || present != tc.present {
			t.Errorf("%s: LookupEnv = %q, %v, want %q, %v", tc.name, value, present, tc.value, tc.present)
		}
	}
}
