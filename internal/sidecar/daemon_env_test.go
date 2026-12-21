//go:build unix && !aix && !solaris

package sidecar

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

func TestDaemonSocketPathsReadTheConfiguredEnvironment(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir()) // decoy
	runtimeDir := daemonTestDir(t)
	env := hostenv.New("", map[string]string{"XDG_RUNTIME_DIR": runtimeDir})

	sock, _, err := daemonSocketPaths(Config{Python: "/no/such/python", Env: &env})
	if err != nil {
		t.Fatalf("daemonSocketPaths: %v", err)
	}
	if !strings.HasPrefix(sock, filepath.Join(runtimeDir, "sesame-street-reader")+string(filepath.Separator)) {
		t.Fatalf("socket = %q, want it under the configured XDG_RUNTIME_DIR %q", sock, runtimeDir)
	}
}

func TestDaemonSocketNameDependsOnTheConfiguredModelCache(t *testing.T) {
	runtimeDir := daemonTestDir(t)
	a := hostenv.New("", map[string]string{"XDG_RUNTIME_DIR": runtimeDir, "SESAME_MODEL_CACHE": "/models/a"})
	b := hostenv.New("", map[string]string{"XDG_RUNTIME_DIR": runtimeDir, "SESAME_MODEL_CACHE": "/models/b"})
	sockA, _, err := daemonSocketPaths(Config{Python: "/no/such/python", Env: &a})
	if err != nil {
		t.Fatal(err)
	}
	sockB, _, err := daemonSocketPaths(Config{Python: "/no/such/python", Env: &b})
	if err != nil {
		t.Fatal(err)
	}
	if sockA == sockB {
		t.Fatalf("different model caches share the socket %q", sockA)
	}
}

func TestDaemonSocketNameDependsOnTheManagedRevision(t *testing.T) {
	env := hostenv.New("", map[string]string{"XDG_RUNTIME_DIR": daemonTestDir(t)})
	name := func(revision string) string {
		t.Helper()
		sock, _, err := daemonSocketPaths(Config{Python: "/no/such/python", Env: &env, Revision: revision})
		if err != nil {
			t.Fatal(err)
		}
		return sock
	}
	first, again := name("3"), name("3")
	if first != again {
		t.Fatal("the same revision must share one daemon socket")
	}
	if name("3") == name("4") {
		t.Fatal("a repair publishes a new revision, which must select a new daemon")
	}
	if name("") == name("1") {
		t.Fatal("a managed revision must not share the daemon of a legacy installation")
	}
	legacy, _, err := daemonSocketPaths(Config{Python: "/no/such/python", Env: &env})
	if err != nil {
		t.Fatal(err)
	}
	if name("") != legacy {
		t.Fatal("an empty revision must keep the legacy installation's daemon socket")
	}
}
