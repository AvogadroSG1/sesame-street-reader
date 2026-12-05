package preferences_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

const filename = "cogload-preferences.toml"

func isolatedHome(t *testing.T) (string, string) {
	t.Helper()
	home := t.TempDir()
	config := filepath.Join(home, "config")
	setHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", config)
	return home, config
}

func userPath(config string) string {
	return filepath.Join(config, "sesame-street-reader", filename)
}

func projectPath(dir string) string {
	return filepath.Join(dir, ".sesame-street-reader", filename)
}

func requireTarget(t *testing.T, p preferences.PreferencesPayload, key string, value any, source, path string) {
	t.Helper()
	target, ok := p.Get(key)
	if !ok {
		t.Fatalf("missing target %q", key)
	}
	if !reflect.DeepEqual(target.Value, value) || target.Source != source || target.Path != path {
		t.Errorf("target %q = %#v, want value %#v source %q path %q", key, target, value, source, path)
	}
}

func TestLoadForPathCascadeAndJSON(t *testing.T) {
	home, config := isolatedHome(t)
	repo := filepath.Join(home, "work", "repo")
	docs := filepath.Join(repo, "docs")
	guides := filepath.Join(docs, "guides")
	user := writeFile(t, userPath(config), `[targets]
mean_sentence_length = 20.0
flesch_kincaid_grade = -1.5
mtld = 80.0
paragraph_length.mean = 65.0
entity_layer_churn.mean_distinct_entities = 3.0
`)
	writeFile(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/main\n")
	root := writeFile(t, projectPath(repo), `[targets]
mean_sentence_length = 18.0
max_sentence_length = 28
nominalization_density = 5.0
mean_t_unit_length = 18.0
clauses_per_t_unit = 1.6
requirement_action_density = 1.5
list_as_prose = 10.0
prose_comparison = 1.0
diagrammable_prose = 0.5
[targets.paragraph_length]
max = 100
`)
	empty := writeFile(t, projectPath(docs), "# valid empty layer\n")
	leaf := writeFile(t, filepath.Join(guides, filename), `[targets]
paragraph_length.max = 90
[targets.entity_layer_churn]
transition_rate = 0.35
`)
	doc := writeFile(t, filepath.Join(guides, "doc.md"), "Guide.\n")

	for _, path := range []string{doc, guides} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			got, err := preferences.LoadForPath(path)
			if err != nil {
				t.Fatal(err)
			}
			wantFiles := []preferences.File{{Source: "user", Path: user}, {Source: "project", Path: root}, {Source: "project", Path: empty}, {Source: "project", Path: leaf}}
			if !reflect.DeepEqual(got.Files, wantFiles) {
				t.Fatalf("files = %#v, want %#v", got.Files, wantFiles)
			}
			for _, target := range []struct {
				key          string
				value        any
				source, path string
			}{
				{"mean_sentence_length", float64(18), "project", root}, {"flesch_kincaid_grade", -1.5, "user", user},
				{"max_sentence_length", int64(28), "project", root}, {"paragraph_length.mean", float64(65), "user", user},
				{"paragraph_length.max", int64(90), "project", leaf}, {"mtld", float64(80), "user", user},
				{"nominalization_density", float64(5), "project", root}, {"mean_t_unit_length", float64(18), "project", root},
				{"clauses_per_t_unit", 1.6, "project", root}, {"requirement_action_density", 1.5, "project", root},
				{"list_as_prose", float64(10), "project", root}, {"entity_layer_churn.mean_distinct_entities", float64(3), "user", user},
				{"entity_layer_churn.transition_rate", 0.35, "project", leaf}, {"prose_comparison", float64(1), "project", root},
				{"diagrammable_prose", 0.5, "project", root},
			} {
				requireTarget(t, got, target.key, target.value, target.source, target.path)
			}
			if _, ok := got.Get("paragraph_length"); ok {
				t.Error("composite parent must not resolve as a leaf")
			}
			if _, ok := got.Get("not_a_metric"); ok {
				t.Error("unknown key must not resolve")
			}
			data, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			var payload map[string]any
			if err := json.Unmarshal(data, &payload); err != nil {
				t.Fatal(err)
			}
			files, ok := payload["files"].([]any)
			if !ok || len(files) != 4 {
				t.Fatalf("JSON files = %#v", payload["files"])
			}
			targets, ok := payload["targets"].(map[string]any)
			if !ok || len(targets) != 13 {
				t.Fatalf("JSON targets = %#v", payload["targets"])
			}
			paragraph, ok := targets["paragraph_length"].(map[string]any)
			if !ok {
				t.Fatalf("JSON paragraph_length = %#v", targets["paragraph_length"])
			}
			wantMax := map[string]any{"value": float64(90), "source": "project", "path": leaf}
			if !reflect.DeepEqual(paragraph["max"], wantMax) {
				t.Errorf("JSON paragraph max = %#v, want %#v", paragraph["max"], wantMax)
			}
		})
	}

	onlyUser, err := preferences.LoadUser()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(onlyUser.Files, []preferences.File{{Source: "user", Path: user}}) {
		t.Fatalf("LoadUser files = %#v", onlyUser.Files)
	}
	requireTarget(t, onlyUser, "mean_sentence_length", float64(20), "user", user)
	if _, ok := onlyUser.Get("paragraph_length.max"); ok {
		t.Error("LoadUser included a project target")
	}
}

func TestEmptyPayloadIsNonNullJSON(t *testing.T) {
	home, _ := isolatedHome(t)
	doc := writeFile(t, filepath.Join(home, "work", "doc.md"), "text")
	for _, load := range []struct {
		name string
		fn   func() (preferences.PreferencesPayload, error)
	}{
		{"path", func() (preferences.PreferencesPayload, error) { return preferences.LoadForPath(doc) }},
		{"user", preferences.LoadUser},
	} {
		t.Run(load.name, func(t *testing.T) {
			got, err := load.fn()
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != `{"files":[],"targets":{}}` {
				t.Fatalf("empty JSON = %s", data)
			}
		})
	}
}

func TestWalkCeilings(t *testing.T) {
	for _, gitMarker := range []string{"directory", "worktree"} {
		t.Run(gitMarker, func(t *testing.T) {
			home, _ := isolatedHome(t)
			outer := filepath.Join(home, "outer")
			root := filepath.Join(outer, "repo")
			writeFile(t, filepath.Join(outer, filename), "targets.mean_sentence_length = 99\n")
			if gitMarker == "directory" {
				writeFile(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main\n")
			} else {
				writeFile(t, filepath.Join(root, ".git"), "gitdir: /tmp/worktree\n")
			}
			rootConfig := writeFile(t, filepath.Join(root, filename), "targets.max_sentence_length = 30\n")
			doc := writeFile(t, filepath.Join(root, "sub", "doc.md"), "text")
			got, err := preferences.LoadForPath(doc)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Files, []preferences.File{{Source: "project", Path: rootConfig}}) {
				t.Fatalf("files = %#v", got.Files)
			}
			requireTarget(t, got, "max_sentence_length", int64(30), "project", rootConfig)
			if _, ok := got.Get("mean_sentence_length"); ok {
				t.Error("loaded config above git ceiling")
			}
		})
	}
	t.Run("home excluded", func(t *testing.T) {
		home, _ := isolatedHome(t)
		writeFile(t, filepath.Join(home, filename), "targets.mean_sentence_length = 42\n")
		writeFile(t, projectPath(home), "targets.max_sentence_length = 50\n")
		doc := writeFile(t, filepath.Join(home, "work", "sub", "doc.md"), "text")
		got, err := preferences.LoadForPath(doc)
		if err != nil || len(got.Files) != 0 || len(got.Targets) != 0 {
			t.Fatalf("home configs loaded or collided: %#v, %v", got, err)
		}
	})
	t.Run("outside home", func(t *testing.T) {
		for _, outerKind := range []string{"valid", "malformed", "colliding", "nonregular"} {
			t.Run(outerKind, func(t *testing.T) {
				home, config := isolatedHome(t)
				user := writeFile(t, userPath(config), "targets.mtld = 80\n")
				outside := t.TempDir()
				if strings.HasPrefix(outside+string(filepath.Separator), home+string(filepath.Separator)) {
					t.Fatal("test directory unexpectedly under HOME")
				}
				switch outerKind {
				case "valid":
					writeFile(t, filepath.Join(outside, filename), "targets.max_sentence_length = 31\n")
				case "malformed":
					writeFile(t, filepath.Join(outside, filename), "[targets\n")
				case "colliding":
					writeFile(t, filepath.Join(outside, filename), "targets.mtld = 1\n")
					writeFile(t, projectPath(outside), "targets.mtld = 2\n")
				case "nonregular":
					if err := os.Mkdir(filepath.Join(outside, filename), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				sub := filepath.Join(outside, "sub")
				local := writeFile(t, filepath.Join(sub, filename), "targets.clauses_per_t_unit = 1.6\n")
				doc := writeFile(t, filepath.Join(sub, "doc.md"), "text")
				got, err := preferences.LoadForPath(doc)
				if err != nil {
					t.Fatal(err)
				}
				wantFiles := []preferences.File{
					{Source: "user", Path: user},
					{Source: "project", Path: local},
				}
				if !reflect.DeepEqual(got.Files, wantFiles) {
					t.Fatalf("files = %#v, want %#v", got.Files, wantFiles)
				}
				requireTarget(t, got, "mtld", float64(80), "user", user)
				requireTarget(t, got, "clauses_per_t_unit", 1.6, "project", local)
				if _, ok := got.Get("max_sentence_length"); ok {
					t.Error("loaded outer config outside HOME without a boundary")
				}
			})
		}
	})
}

func TestUserFileIsNotLoadedTwice(t *testing.T) {
	_, config := isolatedHome(t)
	user := writeFile(t, userPath(config), "targets.mean_sentence_length = 22.0\n")
	doc := writeFile(t, filepath.Join(filepath.Dir(user), "sub", "doc.md"), "text")
	got, err := preferences.LoadForPath(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Files, []preferences.File{{Source: "user", Path: user}}) {
		t.Fatalf("files = %#v", got.Files)
	}
	requireTarget(t, got, "mean_sentence_length", float64(22), "user", user)
}

func TestHomeAndUserFileIdentityAcrossAliases(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	alias := filepath.Join(base, "home-alias")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(home, alias); err != nil {
		t.Fatal(err)
	}
	setHome(t, alias)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(alias, "config"))
	writeFile(t, filepath.Join(home, filename), "targets.mean_sentence_length = 42\n")
	writeFile(t, projectPath(home), "targets.max_sentence_length = 50\n")
	doc := writeFile(t, filepath.Join(home, "work", "doc.md"), "text")
	doc, err := filepath.EvalSymlinks(doc)
	if err != nil {
		t.Fatal(err)
	}
	got, err := preferences.LoadForPath(doc)
	if err != nil || len(got.Files) != 0 {
		t.Fatalf("aliased home should be excluded: %#v, %v", got, err)
	}
	user := writeFile(t, userPath(filepath.Join(home, "config")), "targets.mtld = 8\n")
	doc = writeFile(t, filepath.Join(filepath.Dir(user), "sub", "doc.md"), "text")
	doc, err = filepath.EvalSymlinks(doc)
	if err != nil {
		t.Fatal(err)
	}
	got, err = preferences.LoadForPath(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := userPath(filepath.Join(alias, "config"))
	if !reflect.DeepEqual(got.Files, []preferences.File{{Source: "user", Path: want}}) {
		t.Fatalf("aliased user file loaded more than once: %#v", got.Files)
	}
	requireTarget(t, got, "mtld", float64(8), "user", want)
}

func TestOutsideHomePrefixFallsBackToLocalOnly(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	setHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	writeFile(t, filepath.Join(base, filename), "targets.mtld = 8\n")
	localDir := filepath.Join(base, "home2")
	local := writeFile(t, filepath.Join(localDir, filename), "targets.max_sentence_length = 25\n")
	doc := writeFile(t, filepath.Join(localDir, "doc.md"), "text")
	got, err := preferences.LoadForPath(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Files, []preferences.File{{Source: "project", Path: local}}) {
		t.Fatalf("files = %#v, want only local %s", got.Files, local)
	}
	requireTarget(t, got, "max_sentence_length", int64(25), "project", local)
	if _, ok := got.Get("mtld"); ok {
		t.Error("loaded outer config outside HOME")
	}
}

func TestProjectSymlinkToUserFileOverridesParent(t *testing.T) {
	home, config := isolatedHome(t)
	user := writeFile(t, userPath(config), "targets.mtld = 80\n")
	repo := filepath.Join(home, "repo")
	writeFile(t, filepath.Join(repo, ".git"), "gitdir: /tmp/git\n")
	writeFile(t, filepath.Join(repo, filename), "targets.mtld = 100\n")
	docs := filepath.Join(repo, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(docs, filename)
	if err := os.Symlink(user, link); err != nil {
		t.Fatal(err)
	}
	got, err := preferences.LoadForPath(docs)
	if err != nil {
		t.Fatal(err)
	}
	requireTarget(t, got, "mtld", float64(80), "project", link)
	if len(got.Files) != 3 || got.Files[2].Path != link {
		t.Fatalf("project symlink missing from cascade: %#v", got.Files)
	}
}

func TestHomeCeilingUsesLexicalLocation(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	setHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	doc := writeFile(t, filepath.Join(home, "doc.md"), "text")
	site := filepath.Join(base, "site")
	writeFile(t, filepath.Join(site, ".git", "HEAD"), "ref: refs/heads/main\n")
	config := writeFile(t, filepath.Join(site, filename), "targets.mtld = 100\n")
	link := filepath.Join(site, "content")
	if err := os.Symlink(home, link); err != nil {
		t.Fatal(err)
	}
	got, err := preferences.LoadForPath(filepath.Join(link, filepath.Base(doc)))
	if err != nil {
		t.Fatal(err)
	}
	requireTarget(t, got, "mtld", float64(100), "project", config)
}

func TestHomeCeilingDoesNotResolveDocumentAncestors(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	home := filepath.Join(real, "home")
	setHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	writeFile(t, filepath.Join(home, "doc.md"), "text")
	site := filepath.Join(base, "site")
	writeFile(t, filepath.Join(site, ".git", "HEAD"), "ref: refs/heads/main\n")
	config := writeFile(t, filepath.Join(site, filename), "targets.mtld = 100\n")
	if err := os.Symlink(real, filepath.Join(site, "alias")); err != nil {
		t.Fatal(err)
	}
	doc := filepath.Join(site, "alias", "home", "doc.md")
	got, err := preferences.LoadForPath(doc)
	if err != nil {
		t.Fatal(err)
	}
	requireTarget(t, got, "mtld", float64(100), "project", config)
}

func TestUserFileDirectoryIdentityAcrossCaseAliases(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, "Config")
	setHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", config)
	user := writeFile(t, userPath(config), "targets.mtld = 80\n")
	alias := filepath.Join(home, "config")
	if _, err := os.Stat(alias); os.IsNotExist(err) {
		if err := os.Symlink(config, alias); err != nil {
			t.Fatal(err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	got, err := preferences.LoadForPath(filepath.Join(alias, "sesame-street-reader"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Files, []preferences.File{{Source: "user", Path: user}}) {
		t.Fatalf("user file loaded twice: %#v", got.Files)
	}
	requireTarget(t, got, "mtld", float64(80), "user", user)
}

func TestGitAboveHomeDoesNotBypassHomeCeiling(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	setHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	writeFile(t, filepath.Join(base, ".git"), "gitdir: /tmp/git\n")
	writeFile(t, filepath.Join(home, filename), "targets.mtld = 100\n")
	doc := writeFile(t, filepath.Join(home, "work", "doc.md"), "text")
	got, err := preferences.LoadForPath(doc)
	if err != nil || len(got.Files) != 0 {
		t.Fatalf("git above HOME bypassed ceiling: %#v, %v", got.Files, err)
	}
}

func TestProjectFileSelectionAndCollision(t *testing.T) {
	_, _ = isolatedHome(t)
	dir := t.TempDir()
	if got, err := preferences.ProjectFile(dir); err != nil || got != "" {
		t.Fatalf("missing ProjectFile = %q, %v", got, err)
	}
	hidden := writeFile(t, projectPath(dir), "# empty\n")
	if got, err := preferences.ProjectFile(dir); err != nil || got != hidden {
		t.Fatalf("hidden ProjectFile = %q, %v", got, err)
	}
	if err := os.Remove(hidden); err != nil {
		t.Fatal(err)
	}
	visible := writeFile(t, filepath.Join(dir, filename), "# empty\n")
	if got, err := preferences.ProjectFile(dir); err != nil || got != visible {
		t.Fatalf("visible ProjectFile = %q, %v", got, err)
	}
	writeFile(t, hidden, "# empty\n")
	if _, err := preferences.ProjectFile(dir); err == nil || !strings.Contains(err.Error(), hidden) || !strings.Contains(err.Error(), visible) {
		t.Fatalf("collision error = %v; want both paths", err)
	}
	doc := writeFile(t, filepath.Join(dir, "doc.md"), "text")
	if _, err := preferences.LoadForPath(doc); err == nil || !strings.Contains(err.Error(), hidden) || !strings.Contains(err.Error(), visible) {
		t.Fatalf("discovery collision error = %v; want both paths", err)
	}
}

func TestInvalidDiscoveredFilesReportPath(t *testing.T) {
	for _, layer := range []string{"user", "outer", "inner"} {
		t.Run(layer, func(t *testing.T) {
			home, config := isolatedHome(t)
			root := filepath.Join(home, "work")
			inner := filepath.Join(root, "nested")
			doc := writeFile(t, filepath.Join(inner, "doc.md"), "text")
			paths := map[string]string{"user": userPath(config), "outer": projectPath(root), "inner": filepath.Join(inner, filename)}
			path := writeFile(t, paths[layer], "targets.max_sentence_length = 2.0\n")
			if _, err := preferences.LoadForPath(doc); err == nil || !strings.Contains(err.Error(), path) {
				t.Fatalf("invalid %s error = %v, want path %s", layer, err, path)
			}
			if layer == "user" {
				if _, err := preferences.LoadUser(); err == nil || !strings.Contains(err.Error(), path) {
					t.Fatalf("invalid user error = %v, want path %s", err, path)
				}
			}
		})
	}
}

func TestSymlinksUseLexicalDocumentPathAndFollowConfigFiles(t *testing.T) {
	home, _ := isolatedHome(t)
	real := filepath.Join(home, "real")
	alias := filepath.Join(home, "alias")
	writeFile(t, filepath.Join(real, ".git"), "gitdir: /tmp/git\n")
	doc := writeFile(t, filepath.Join(real, "doc.md"), "text")
	writeFile(t, filepath.Join(real, filename), "targets.mean_sentence_length = 10.0\n")
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}
	lexicalDoc := filepath.Join(alias, filepath.Base(doc))
	got, err := preferences.LoadForPath(lexicalDoc)
	if err != nil {
		t.Fatal(err)
	}
	lexicalConfig := filepath.Join(alias, filename)
	requireTarget(t, got, "mean_sentence_length", float64(10), "project", lexicalConfig)

	dir := filepath.Join(home, "other")
	actual := writeFile(t, filepath.Join(home, "target.toml"), "targets.max_sentence_length = 40\n")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, filename)
	if err := os.Symlink(actual, link); err != nil {
		t.Fatal(err)
	}
	otherDoc := writeFile(t, filepath.Join(dir, "doc.md"), "text")
	got, err = preferences.LoadForPath(otherDoc)
	if err != nil {
		t.Fatal(err)
	}
	requireTarget(t, got, "max_sentence_length", int64(40), "project", link)
}

func TestConfigDirAndUserFileXDG(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	absolute := filepath.Join(home, "custom")
	t.Setenv("XDG_CONFIG_HOME", absolute)
	got, err := preferences.ConfigDir()
	if err != nil || got != absolute {
		t.Fatalf("absolute XDG ConfigDir = %q, %v", got, err)
	}
	if got, err := preferences.UserFile(); err != nil || got != userPath(absolute) {
		t.Fatalf("UserFile = %q, %v", got, err)
	}
	for _, xdg := range []string{"", "relative/config"} {
		t.Run("xdg="+xdg, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", xdg)
			want, err := os.UserConfigDir()
			if err != nil && xdg != "" {
				want = filepath.Join(home, ".config")
			} else if err != nil {
				t.Fatal(err)
			}
			got, err := preferences.ConfigDir()
			if err != nil || got != want {
				t.Fatalf("ConfigDir = %q, %v, want %q", got, err, want)
			}
		})
	}
}

func TestHomeCeilingHonorsAlternateCasingOnCaseInsensitiveFS(t *testing.T) {
	root := t.TempDir()
	homeUpper := filepath.Join(root, "Home")
	homeLower := filepath.Join(root, "home")
	if err := os.MkdirAll(filepath.Join(homeUpper, "work"), 0o755); err != nil {
		t.Fatal(err)
	}
	infoUpper, err := os.Stat(homeUpper)
	if err != nil {
		t.Fatal(err)
	}
	infoLower, err := os.Stat(homeLower)
	if err != nil || !os.SameFile(infoUpper, infoLower) {
		t.Skip("filesystem is case-sensitive")
	}
	setHome(t, homeUpper)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "xdg"))
	writeFile(t, filepath.Join(homeUpper, filename), "targets.mtld = 80\n")
	doc := writeFile(t, filepath.Join(homeLower, "work", "doc.md"), "text")

	got, err := preferences.LoadForPath(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != 0 || len(got.Targets) != 0 {
		t.Fatalf("expected HOME config to be skipped via case-insensitive ceiling, got %#v", got)
	}
}

// setHome points the home directory at home on every OS: HOME on Unix and
// USERPROFILE, which os.UserHomeDir reads, on Windows.
func setHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}
