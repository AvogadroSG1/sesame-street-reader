package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func executePreferences(t *testing.T, args ...string) (string, error) {
	t.Helper()
	command := newPreferencesCommand()
	var out bytes.Buffer
	command.SetOut(&out)
	command.SetErr(&out)
	command.SetArgs(args)
	err := command.Execute()
	return out.String(), err
}

func writePreferencesFixture(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPreferencesListCascadeAndUserOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config := filepath.Join(home, "config")
	t.Setenv("XDG_CONFIG_HOME", config)
	user := filepath.Join(config, "sesame-street-reader", "cogload-preferences.toml")
	writePreferencesFixture(t, user, "[targets]\nmean_sentence_length = 18.25\n[targets.paragraph_length]\nmean = 60\n")
	repo := filepath.Join(home, "repo")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(repo, "cogload-preferences.toml")
	writePreferencesFixture(t, project, "[targets]\nmean_sentence_length = 21.125\n[targets.paragraph_length]\nmax = 90\n")
	doc := filepath.Join(repo, "docs", "sample.md")
	writePreferencesFixture(t, doc, "sample")

	for _, path := range []string{doc, filepath.Dir(doc)} {
		out, err := executePreferences(t, "list", path, "--json")
		if err != nil {
			t.Fatalf("list %s: %v", path, err)
		}
		var payload struct {
			Files   []struct{ Source, Path string } `json:"files"`
			Targets map[string]json.RawMessage      `json:"targets"`
		}
		if err := json.Unmarshal([]byte(out), &payload); err != nil {
			t.Fatal(err)
		}
		if len(payload.Files) != 2 || payload.Files[0].Source != "user" || payload.Files[0].Path != user || payload.Files[1].Source != "project" || payload.Files[1].Path != project {
			t.Fatalf("files = %+v", payload.Files)
		}
		var sentence struct {
			Value        float64
			Source, Path string
		}
		if err := json.Unmarshal(payload.Targets["mean_sentence_length"], &sentence); err != nil {
			t.Fatal(err)
		}
		if sentence.Value != 21.125 || sentence.Source != "project" || sentence.Path != project {
			t.Fatalf("sentence target = %+v", sentence)
		}
		var paragraph map[string]struct {
			Value  float64
			Source string
		}
		if err := json.Unmarshal(payload.Targets["paragraph_length"], &paragraph); err != nil {
			t.Fatal(err)
		}
		if paragraph["mean"].Value != 60 || paragraph["mean"].Source != "user" || paragraph["max"].Value != 90 || paragraph["max"].Source != "project" {
			t.Fatalf("paragraph targets = %+v", paragraph)
		}
	}
	out, err := executePreferences(t, "list", doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"METRIC", "TARGET VALUE", "SOURCE", "PATH", "21.125", "user preferences", "project config", user, project} {
		if !strings.Contains(out, want) {
			t.Errorf("table missing %q: %s", want, out)
		}
	}
	out, err = executePreferences(t, "list", "--user", "--json")
	if err != nil || !strings.Contains(out, "18.25") || strings.Contains(out, project) {
		t.Fatalf("user-only list: %s, %v", out, err)
	}
}

func TestPreferencesListEmptyAndErrors(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	out, err := executePreferences(t, "list", "--user", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Files   []json.RawMessage          `json:"files"`
		Targets map[string]json.RawMessage `json:"targets"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil || payload.Files == nil || payload.Targets == nil || len(payload.Files) != 0 || len(payload.Targets) != 0 {
		t.Fatalf("empty JSON = %s, %v", out, err)
	}
	user := filepath.Join(home, "config", "sesame-street-reader", "cogload-preferences.toml")
	writePreferencesFixture(t, user, "# empty\n")
	out, err = executePreferences(t, "list", "--user")
	if err != nil || !strings.Contains(out, "No targets configured.") || !strings.Contains(out, user) {
		t.Fatalf("empty table: %s, %v", out, err)
	}
	for _, args := range [][]string{{"list", "--user", "."}, {"list", ".", "."}, {"list", "--unknown"}} {
		_, err := executePreferences(t, args...)
		if ExitCode(err) != 2 {
			t.Errorf("%v: error %v, exit %d; want 2", args, err, ExitCode(err))
		}
	}
	_, err = executePreferences(t, "list", filepath.Join(home, "missing"))
	if ExitCode(err) != 1 {
		t.Errorf("missing path: error %v, exit %d; want 1", err, ExitCode(err))
	}
	repo := filepath.Join(home, "repo")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	visible := filepath.Join(repo, "cogload-preferences.toml")
	hidden := filepath.Join(repo, ".sesame-street-reader", "cogload-preferences.toml")
	writePreferencesFixture(t, visible, "")
	writePreferencesFixture(t, hidden, "")
	_, err = executePreferences(t, "list", repo)
	if ExitCode(err) != 1 || !strings.Contains(err.Error(), visible) || !strings.Contains(err.Error(), hidden) {
		t.Errorf("collision: error %v, exit %d", err, ExitCode(err))
	}
	writePreferencesFixture(t, user, "[targets]\nunknown = 1\n")
	_, err = executePreferences(t, "list", "--user")
	if ExitCode(err) != 1 || !strings.Contains(err.Error(), user) {
		t.Errorf("invalid config: error %v, exit %d", err, ExitCode(err))
	}
}

func TestPreferencesListEmptySanitizesPaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	dir := filepath.Join(home, "line\nescape\x1b[31m")
	writePreferencesFixture(t, filepath.Join(dir, "cogload-preferences.toml"), "# empty\n")
	out, err := executePreferences(t, "list", dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "\x1b") || strings.Contains(out, "line\nescape") ||
		!strings.Contains(out, "line?escape?[31m") {
		t.Fatalf("empty list contains unsanitized path: %q", out)
	}
}

func TestPreferencesListExportsSpanOnSuccessAndFailure(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	exporter := installTestExporter(t)
	if err := executeRoot(t, "preferences", "list", home); err != nil {
		t.Fatal(err)
	}
	if err := executeRoot(t, "preferences", "list", filepath.Join(home, "missing")); ExitCode(err) != 1 {
		t.Fatalf("missing path error = %v", err)
	}
	count := 0
	for _, span := range exporter.GetSpans() {
		if span.Name == "preferences.list" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("exported %d preferences.list spans, want 2", count)
	}
}
