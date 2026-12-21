package preferences_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

// An explicit Env decides every directory; the process environment and working
// directory, set to decoys with their own targets, must not.
func TestPreferencesInUseTheExplicitEnvironmentOnly(t *testing.T) {
	_, decoyConfig := isolatedHome(t)
	writeFile(t, userPath(decoyConfig), "[targets]\nmtld = 1.0\n")
	t.Chdir(t.TempDir())

	root := t.TempDir()
	config := filepath.Join(root, "config")
	project := filepath.Join(root, "project")
	writeFile(t, userPath(config), "[targets]\nmtld = 40.0\n")
	writeFile(t, projectPath(project), "[targets]\nmax_sentence_length = 12\n")
	writeFile(t, filepath.Join(project, "doc.md"), "Hi.\n")
	env := hostenv.New(project, map[string]string{"XDG_CONFIG_HOME": config, "HOME": root})

	loaded, err := preferences.LoadForPathIn(env, "doc.md")
	if err != nil {
		t.Fatalf("LoadForPathIn: %v", err)
	}
	requireTarget(t, loaded, "mtld", 40.0, "user", userPath(config))
	requireTarget(t, loaded, "max_sentence_length", int64(12), "project", projectPath(project))

	user, err := preferences.LoadUserIn(env)
	if err != nil {
		t.Fatalf("LoadUserIn: %v", err)
	}
	requireTarget(t, user, "mtld", 40.0, "user", userPath(config))
}

func TestWriteScopeEnvChoosesTheUserFileAndRelativeDirectory(t *testing.T) {
	isolatedHome(t)
	t.Chdir(t.TempDir())

	root := t.TempDir()
	config := filepath.Join(root, "config")
	project := filepath.Join(root, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	env := hostenv.New(project, map[string]string{"XDG_CONFIG_HOME": config, "HOME": root})

	path, _, err := preferences.Init(preferences.WriteScope{Env: env, User: true})
	if err != nil {
		t.Fatalf("Init user: %v", err)
	}
	if want := userPath(config); path != want {
		t.Fatalf("user file = %q, want %q", path, want)
	}
	path, err = preferences.Set(preferences.WriteScope{Env: env, Dir: ".", DirSet: true}, []string{"mtld=50"})
	if err != nil {
		t.Fatalf("Set project: %v", err)
	}
	if want := projectPath(project); path != want {
		t.Fatalf("project file = %q, want %q", path, want)
	}
}
