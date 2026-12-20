package mcpserver_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

const settingsDoc = "# Runbook\n\nOne two three four five six. Seven eight nine ten eleven twelve.\n"

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// project is a tree below a home directory, as decision 13's runbooks check
// has it: the parent folder sets max_sentence_length, the runbooks folder sets
// mean_sentence_length.
func project(t *testing.T, extra map[string]string) (home, runbooks string, vars map[string]string) {
	t.Helper()
	vars = isolated(t)
	home = vars["HOME"]
	runbooks = filepath.Join(home, "proj", "runbooks")
	files := map[string]string{
		"proj/cogload-preferences.toml":                                "[targets]\nmax_sentence_length = 28\nmean_sentence_length = 20.0\n",
		"proj/runbooks/.sesame-street-reader/cogload-preferences.toml": "[targets]\nmean_sentence_length = 11.0\n",
		"proj/runbooks/doc.md":                                         settingsDoc,
	}
	for name, text := range extra {
		files[name] = text
	}
	writeTree(t, home, files)
	return home, runbooks, vars
}

// A grant on the runbooks folder shortens the Project Config search. The
// result omits the parent's target and says why. The CLI, run where its own
// search stops at the same folder, reports the same targets (see the BDD
// feature).
func TestShortenedSearchReportsBoundaryNotices(t *testing.T) {
	home, runbooks, vars := project(t, nil)
	h, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{runbooks}}, vars)
	response := callMeasureWith(t, h, map[string]any{"path": filepath.Join(runbooks, "doc.md")})
	requireMeasured(t, response)
	targets := gjson.Get(response, "result.structuredContent.document.targets")
	if got := targets.Get("mean_sentence_length.target").Float(); got != 11 {
		t.Errorf("mean_sentence_length target = %v, want the local 11 (targets: %s)", got, targets.Raw)
	}
	if targets.Get("max_sentence_length").Exists() {
		t.Errorf("the parent folder's max_sentence_length applied: %s", targets.Raw)
	}
	notices := gjson.Get(response, "result.structuredContent.boundary_notices")
	for _, key := range []string{"preferences", "vocabulary"} {
		text := notices.Get(key).String()
		if text == "" || !strings.Contains(text, runbooks) || !strings.Contains(text, "CLI may search farther") {
			t.Errorf("boundary_notices.%s = %q, want the stopping folder %s and the CLI caveat", key, text, runbooks)
		}
	}
	if strings.Contains(notices.Raw, "exists") {
		t.Errorf("a notice claims a parent file exists: %s", notices.Raw)
	}
	// The JSON text copy mirrors the structured result.
	copy := gjson.Get(response, "result.content.0.text").String()
	if gjson.Get(copy, "boundary_notices").Raw != notices.Raw {
		t.Errorf("text copy notices = %s, structured = %s", gjson.Get(copy, "boundary_notices").Raw, notices.Raw)
	}
}

func TestBoundaryNoticesAppearOnlyForSearchesTheGrantShortened(t *testing.T) {
	for _, tc := range []struct {
		name  string
		extra map[string]string
		want  map[string]bool // key -> present
	}{
		{"no Vocabulary Set or Git marker", nil, map[string]bool{"preferences": true, "vocabulary": true}},
		{"a local Vocabulary Set ends only that search", map[string]string{
			"proj/runbooks/.sesame-street-reader/vocabulary/local.toml": "immutable = [\"Kubernetes\"]\n",
		}, map[string]bool{"preferences": true, "vocabulary": false}},
		{"a Git marker at the grant ends both", map[string]string{
			"proj/runbooks/.git/HEAD": "ref: refs/heads/main\n",
		}, map[string]bool{"preferences": false, "vocabulary": false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, runbooks, vars := project(t, tc.extra)
			h, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{runbooks}}, vars)
			response := callMeasureWith(t, h, map[string]any{"path": filepath.Join(runbooks, "doc.md")})
			requireMeasured(t, response)
			notices := gjson.Get(response, "result.structuredContent.boundary_notices")
			anyWanted := false
			for key, present := range tc.want {
				anyWanted = anyWanted || present
				if got := notices.Get(key).Exists(); got != present {
					t.Errorf("boundary_notices.%s present = %v, want %v (notices: %s)", key, got, present, notices.Raw)
				}
			}
			if !anyWanted && notices.Exists() {
				t.Errorf("boundary_notices = %s, want the object omitted", notices.Raw)
			}
		})
	}

	t.Run("the grant is wider than the CLI's own stop", func(t *testing.T) {
		// The home directory ends the search before the grant does.
		home, _, vars := project(t, nil)
		h, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{home}}, vars)
		response := callMeasureWith(t, h, map[string]any{"path": filepath.Join(home, "proj", "runbooks", "doc.md")})
		requireMeasured(t, response)
		// The CLI's Project Config search stops at home too. Its Vocabulary Set
		// search has no such stop, so only that one is shortened.
		notices := gjson.Get(response, "result.structuredContent.boundary_notices")
		if notices.Get("preferences").Exists() || !notices.Get("vocabulary").Exists() {
			t.Errorf("boundary_notices = %s, want only vocabulary", notices.Raw)
		}
		targets := gjson.Get(response, "result.structuredContent.document.targets")
		if got := targets.Get("max_sentence_length.target").Float(); got != 28 {
			t.Errorf("max_sentence_length = %v, want the parent folder's 28 inside the grant: %s", got, targets.Raw)
		}
	})
}

// Inline text names no file. With a directory it gets that folder's project
// settings; without one it gets none. Both match a file measured in place.
func TestInlineTextSettingsFollowTheDirectory(t *testing.T) {
	home, runbooks, vars := project(t, nil)
	h, probe := grantHost(t, home, grants.Folders{ReadOnly: []string{home}}, vars)

	byPath := callMeasureWith(t, h, map[string]any{"path": filepath.Join(runbooks, "doc.md")})
	withDir := callMeasureWith(t, h, map[string]any{"text": settingsDoc, "directory": runbooks})
	requireMeasured(t, byPath)
	requireMeasured(t, withDir)
	if got, want := gjson.Get(withDir, "result.structuredContent").Raw, gjson.Get(byPath, "result.structuredContent").Raw; got != want {
		t.Errorf("text with directory differs from the file in that directory\n text: %s\n file: %s", got, want)
	}
	if !gjson.Get(withDir, "result.structuredContent.document.targets.mean_sentence_length").Exists() {
		t.Error("the directory's project settings were not applied to the text")
	}

	// Relative directories resolve from the startup directory.
	relative := callMeasureWith(t, h, map[string]any{"text": settingsDoc, "directory": filepath.Join("proj", "runbooks")})
	if got, want := gjson.Get(relative, "result.structuredContent").Raw, gjson.Get(byPath, "result.structuredContent").Raw; got != want {
		t.Errorf("a relative directory differs\n got:  %s\n want: %s", got, want)
	}

	noDir := callMeasureWith(t, h, map[string]any{"text": settingsDoc})
	requireMeasured(t, noDir)
	if targets := gjson.Get(noDir, "result.structuredContent.document.targets"); targets.Exists() {
		t.Errorf("text without a directory applied project settings: %s", targets.Raw)
	}
	if notices := gjson.Get(noDir, "result.structuredContent.boundary_notices"); notices.Exists() {
		t.Errorf("text without a directory has no search to shorten, got %s", notices.Raw)
	}
	if probe.starts.Load() == 0 {
		t.Error("the setup probe saw no Sidecar start")
	}
}

func TestInlineTextWithoutDirectoryStillUsesUserPreferences(t *testing.T) {
	home, _, vars := project(t, map[string]string{})
	writeTree(t, vars["XDG_CONFIG_HOME"], map[string]string{
		filepath.Join("sesame-street-reader", "cogload-preferences.toml"): "[targets]\nmean_sentence_length = 9.0\n",
	})
	h, _ := grantHost(t, home, grants.Folders{}, vars)
	response := callMeasureWith(t, h, map[string]any{"text": settingsDoc})
	requireMeasured(t, response)
	if got := gjson.Get(response, "result.structuredContent.document.targets.mean_sentence_length.target").Float(); got != 9 {
		t.Errorf("User Preferences target = %v, want 9: %s", got, response)
	}
}
