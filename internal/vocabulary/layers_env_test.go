package vocabulary

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// An explicit Env decides the layers; the process environment and working
// directory, set to decoys here, must not.
func TestLayersInUseTheExplicitEnvironmentOnly(t *testing.T) {
	decoy := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", decoy)
	t.Setenv("HOME", decoy)
	t.Chdir(decoy)

	root := t.TempDir()
	config := filepath.Join(root, "config")
	project := filepath.Join(root, "project")
	vocabDir := filepath.Join(project, ".sesame-street-reader", "vocabulary")
	if err := os.MkdirAll(vocabDir, 0o755); err != nil {
		t.Fatal(err)
	}
	env := hostenv.New(project, map[string]string{"XDG_CONFIG_HOME": config, "HOME": root})

	dir, err := UserDirIn(env)
	if err != nil {
		t.Fatalf("UserDirIn: %v", err)
	}
	if want := filepath.Join(config, "sesame-street-reader", "vocabulary"); dir != want {
		t.Fatalf("UserDirIn = %q, want %q", dir, want)
	}

	// "." is relative: it must resolve against the Env's directory.
	layer, err := RepoLayerIn(env, ".")
	if err != nil {
		t.Fatalf("RepoLayerIn: %v", err)
	}
	if layer.Display != vocabDir {
		t.Fatalf("RepoLayerIn(.) dir = %q, want %q", layer.Display, vocabDir)
	}
}
