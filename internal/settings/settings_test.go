package settings_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/settings"
)

var testdata, _ = filepath.Abs("../measure/testdata")

func fixture(t *testing.T) (string, hostenv.Env) {
	t.Helper()
	root := t.TempDir()
	copyTree(t, filepath.Join(testdata, "project"), filepath.Join(root, "project"))
	copyTree(t, filepath.Join(testdata, "config"), filepath.Join(root, "config"))
	env := hostenv.New(filepath.Join(root, "project"), map[string]string{
		"HOME":            filepath.Join(root, "home"),
		"XDG_CONFIG_HOME": filepath.Join(root, "config"),
	})
	// The process points somewhere else with its own settings.
	decoy := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", decoy)
	t.Setenv("HOME", decoy)
	t.Chdir(decoy)
	return root, env
}

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		target := filepath.Join(to, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

var goldenPath = regexp.MustCompile(`\{ROOT\}[^"]*`)

func golden(t *testing.T, name, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdata, name))
	if err != nil {
		t.Fatal(err)
	}
	// The goldens hold slash paths under {ROOT}. Each becomes the OS path, JSON
	// escaped, so the comparison also holds where the separator is a backslash.
	return goldenPath.ReplaceAllStringFunc(string(data), func(m string) string {
		path := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(m, "{ROOT}")))
		quoted, err := json.Marshal(path)
		if err != nil {
			t.Fatalf("quote %q: %v", path, err)
		}
		return strings.Trim(string(quoted), `"`)
	})
}

// The goldens are the output of `preferences list --json` and
// `vocabulary list --json` from the CLI before the builders were extracted.
func TestTargetValuesMatchTheCLIPreferencesListJSON(t *testing.T) {
	root, env := fixture(t)

	payload, err := settings.TargetValues(env, "doc.md", false)
	if err != nil {
		t.Fatalf("TargetValues: %v", err)
	}
	var out bytes.Buffer
	if err := settings.WriteTargetValuesJSON(&out, payload); err != nil {
		t.Fatalf("WriteTargetValuesJSON: %v", err)
	}
	if want := golden(t, "preferences-list.golden.json", root); out.String() != want {
		t.Fatalf("got: %s\nwant: %s", out.String(), want)
	}
}

func TestUserTargetValuesListOnlyTheUserFile(t *testing.T) {
	root, env := fixture(t)
	payload, err := settings.TargetValues(env, "", true)
	if err != nil {
		t.Fatalf("TargetValues: %v", err)
	}
	if len(payload.Files) != 1 || payload.Files[0].Path != filepath.Join(root, "config", "sesame-street-reader", "cogload-preferences.toml") {
		t.Fatalf("files = %+v, want only the user file", payload.Files)
	}
}

func TestVocabularySetsMatchTheCLIVocabularyListJSON(t *testing.T) {
	root, env := fixture(t)

	sets, err := settings.VocabularySets(env, ".")
	if err != nil {
		t.Fatalf("VocabularySets: %v", err)
	}
	var out bytes.Buffer
	if err := settings.WriteVocabularySetsJSON(&out, sets); err != nil {
		t.Fatalf("WriteVocabularySetsJSON: %v", err)
	}
	if want := golden(t, "vocabulary-list.golden.json", root); out.String() != want {
		t.Fatalf("got: %s\nwant: %s", out.String(), want)
	}
}

func TestNoVocabularySetsEncodeAsAnEmptyListNotNull(t *testing.T) {
	var out bytes.Buffer
	if err := settings.WriteVocabularySetsJSON(&out, nil); err != nil {
		t.Fatal(err)
	}
	if out.String() != "[]\n" {
		t.Fatalf("got %q, want [] and a newline", out.String())
	}
}
