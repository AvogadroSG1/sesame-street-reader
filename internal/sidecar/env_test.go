package sidecar

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

func TestScriptCacheDirInUsesTheExplicitEnvironment(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir()) // decoy
	cache := t.TempDir()
	env := hostenv.New("", map[string]string{"XDG_CACHE_HOME": cache, "HOME": t.TempDir()})

	got, err := ScriptCacheDirIn(env)
	if err != nil {
		t.Fatalf("ScriptCacheDirIn: %v", err)
	}
	if want := filepath.Join(cache, "sesame-street-reader", "sidecar-script"); got != want {
		t.Fatalf("ScriptCacheDirIn = %q, want %q", got, want)
	}
}

// The script path the interpreter runs comes from Config.Env, not from the
// process.
func TestScriptArgsUseTheConfiguredEnvironment(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir()) // decoy
	cache := t.TempDir()
	env := hostenv.New("", map[string]string{"XDG_CACHE_HOME": cache, "HOME": t.TempDir()})

	args, err := scriptArgs(Config{Env: &env})
	if err != nil {
		t.Fatalf("scriptArgs: %v", err)
	}
	if len(args) != 1 || filepath.Dir(args[0]) != filepath.Join(cache, "sesame-street-reader", "sidecar-script") {
		t.Fatalf("scriptArgs = %v, want one path under the configured cache", args)
	}
	if _, err := os.Stat(args[0]); err != nil {
		t.Fatalf("cached script not written: %v", err)
	}
}

func TestChildEnvironmentIsTheConfiguredEnvironment(t *testing.T) {
	if got := childEnv(Config{}); got != nil {
		t.Fatalf("childEnv(zero) = %v, want nil so the child inherits", got)
	}
	env := hostenv.New("", map[string]string{"A": "1"})
	if got := childEnv(Config{Env: &env}); len(got) != 1 || got[0] != "A=1" {
		t.Fatalf("childEnv = %v, want [A=1]", got)
	}
}
