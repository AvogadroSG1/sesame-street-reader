package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

// executeVocabulary runs the vocabulary command with args and returns what it
// wrote to stdout and to stderr, separately.
func executeVocabulary(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	command := newVocabularyCommand()
	var stdout, stderr bytes.Buffer
	command.SetOut(&stdout)
	command.SetErr(&stderr)
	command.SetArgs(args)
	err := command.Execute()
	return stdout.String(), stderr.String(), err
}

func TestVocabularyInitWritesBothTemplates(t *testing.T) {
	dir := useUserConfig(t)
	stdout, stderr, err := executeVocabulary(t, "init")
	if err != nil {
		t.Fatalf("vocabulary init error = %v", err)
	}
	if code := ExitCode(err); code != exitSuccess {
		t.Fatalf("ExitCode() = %d, want %d", code, exitSuccess)
	}
	for _, name := range []string{"engineering.toml", "org.toml"} {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s was not written: %v", name, err)
		}
		if !strings.Contains(stdout, path) {
			t.Fatalf("stdout does not list %s:\n%s", path, stdout)
		}
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want none", stderr)
	}
}

func TestVocabularyInitKeepsAnExistingFileByteForByte(t *testing.T) {
	dir := useUserConfig(t)
	existing := filepath.Join(dir, "engineering.toml")
	original := "# keepme\nidentifiers = [\"Order Service\"]\n"
	writeVocabularySet(t, dir, "engineering.toml", original)

	stdout, stderr, err := executeVocabulary(t, "init")
	if err != nil {
		t.Fatalf("vocabulary init error = %v, want exit 0", err)
	}
	data, err := os.ReadFile(existing)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != original {
		t.Fatalf("engineering.toml was changed:\n%s", data)
	}
	if !strings.Contains(stderr, existing) || !strings.Contains(stderr, "kept") {
		t.Fatalf("stderr does not say the file was kept:\n%s", stderr)
	}
	if strings.Contains(stdout, "engineering.toml") {
		t.Fatalf("stdout lists the kept file as written:\n%s", stdout)
	}
	if _, err := os.Stat(filepath.Join(dir, "org.toml")); err != nil {
		t.Fatalf("org.toml was not written beside the kept file: %v", err)
	}
}

func TestVocabularyTemplatesLoadAsEmptySets(t *testing.T) {
	dir := useUserConfig(t)
	if _, _, err := executeVocabulary(t, "init"); err != nil {
		t.Fatalf("vocabulary init error = %v", err)
	}
	v, err := vocabulary.Load(vocabulary.DirLayer(vocabulary.SourceUser, dir))
	if err != nil {
		t.Fatalf("templates do not load: %v", err)
	}
	var names []string
	for _, set := range v.Sets() {
		names = append(names, set.Name)
		if len(set.Immutable)+len(set.Canonical)+len(set.Identifiers)+len(set.Entities)+len(set.EntityIgnore) != 0 {
			t.Fatalf("template %s is not empty: %+v", set.Name, set)
		}
	}
	if got, want := strings.Join(names, ","), "engineering,org"; got != want {
		t.Fatalf("template sets = %s, want %s", got, want)
	}
	if n := len(v.Immutables()) + len(v.Canonicals()) + len(v.Identifiers()) + len(v.Entities()) + len(v.EntityIgnores()); n != 0 {
		t.Fatalf("templates hold %d spellings, want none", n)
	}
}

func TestVocabularyInitRejectsArguments(t *testing.T) {
	useUserConfig(t)
	_, _, err := executeVocabulary(t, "init", "extra")
	if err == nil {
		t.Fatal("vocabulary init extra error = nil, want a usage error")
	}
	if code := ExitCode(err); code != exitUsage {
		t.Fatalf("ExitCode() = %d, want %d", code, exitUsage)
	}
}

// useRepo makes a docs repo with a repo Vocabulary Set and changes into it.
func useRepo(t *testing.T) {
	t.Helper()
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeVocabularySet(t, filepath.Join(repo, ".sesame-street-reader", "vocabulary"), "team.toml", `immutable = ["ledger"]
entity_ignore = ["the report"]
[entities]
"Data Platform" = ["platform"]
`)
	t.Chdir(repo)
}

func TestVocabularyListShowsEverySetWithItsSource(t *testing.T) {
	userDir := useUserConfig(t)
	writeVocabularySet(t, userDir, "org.toml", "identifiers = [\"Order Service\"]\n")
	useRepo(t)

	stdout, _, err := executeVocabulary(t, "list")
	if err != nil {
		t.Fatalf("vocabulary list error = %v", err)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if got, want := strings.Fields(lines[0]), []string{"NAME", "SOURCE", "MODE", "IMMUTABLE", "CANONICAL", "IDENTIFIERS", "ENTITIES", "ENTITY_IGNORE", "PATH"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("header = %q, want %q", got, want)
	}
	// Each row is name, source, mode, immutable, canonical, identifiers, entities, ignored, path.
	want := [][]string{
		{"engineering", "built-in", "append", "24", "0", "7", "0", "0", "built-in/engineering.toml"},
		{"org", "user", "append", "0", "0", "1", "0", "0", filepath.Join(userDir, "org.toml")},
		{"team", "repo", "append", "1", "0", "0", "1", "1", filepath.Join(".sesame-street-reader", "vocabulary", "team.toml")},
	}
	if len(lines)-1 != len(want) {
		t.Fatalf("table has %d rows, want %d:\n%s", len(lines)-1, len(want), stdout)
	}
	for i, row := range want {
		got := strings.Fields(lines[i+1])
		if len(got) != len(row) {
			t.Fatalf("row %d = %q, want %q", i, got, row)
		}
		if !reflect.DeepEqual(got[:8], row[:8]) {
			t.Fatalf("row %d prefix = %q, want %q", i, got[:8], row[:8])
		}
		if !strings.HasSuffix(got[8], row[8]) {
			t.Fatalf("row %d path = %q, want it to end with %q", i, got[8], row[8])
		}
	}
}

func TestVocabularyListJSONMatchesTheTable(t *testing.T) {
	useUserConfig(t)
	useRepo(t)

	stdout, _, err := executeVocabulary(t, "list", "--json")
	if err != nil {
		t.Fatalf("vocabulary list --json error = %v", err)
	}
	var payload []struct {
		Name         string `json:"name"`
		Source       string `json:"source"`
		Mode         string `json:"mode"`
		Immutable    int    `json:"immutable"`
		Canonical    int    `json:"canonical"`
		Identifiers  int    `json:"identifiers"`
		Entities     int    `json:"entities"`
		EntityIgnore int    `json:"entity_ignore"`
		Path         string `json:"path"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if len(payload) != 2 {
		t.Fatalf("got %d sets, want 2:\n%s", len(payload), stdout)
	}
	first := payload[0]
	if first.Name != "engineering" || first.Source != "built-in" || first.Mode != "append" ||
		first.Immutable != 24 || first.Canonical != 0 || first.Identifiers != 7 ||
		first.Entities != 0 || first.EntityIgnore != 0 || first.Path != "built-in/engineering.toml" {
		t.Fatalf("first set = %+v", first)
	}
	if payload[1].Source != "repo" || payload[1].Immutable != 1 ||
		payload[1].Entities != 1 || payload[1].EntityIgnore != 1 {
		t.Fatalf("second set = %+v, want the repo set with one immutable, Entity and ignore", payload[1])
	}
}

func TestVocabularyListWithoutUserSetsShowsOnlyTheStarterSet(t *testing.T) {
	useUserConfig(t)
	t.Chdir(t.TempDir())
	stdout, _, err := executeVocabulary(t, "list", "--json")
	if err != nil {
		t.Fatalf("vocabulary list --json error = %v", err)
	}
	if !strings.Contains(stdout, `"source": "built-in"`) || strings.Count(stdout, `"name"`) != 1 {
		t.Fatalf("stdout does not list only the built-in set:\n%s", stdout)
	}
}

func TestVocabularyListReportsAConflictLikeCogload(t *testing.T) {
	userDir := useUserConfig(t)
	engineering := writeVocabularySet(t, userDir, "engineering.toml", "[canonical]\nqueue = [\"backlog\"]\n")
	org := writeVocabularySet(t, userDir, "org.toml", "immutable = [\"backlog\"]\n")
	t.Chdir(t.TempDir())

	stdout, _, err := executeVocabulary(t, "list")
	if err == nil {
		t.Fatalf("vocabulary list error = nil, want a conflict; stdout:\n%s", stdout)
	}
	for _, want := range []string{engineering, org} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not name %s", err, want)
		}
	}
	if code := ExitCode(err); code != exitFailure {
		t.Fatalf("ExitCode() = %d, want %d", code, exitFailure)
	}
	if strings.Contains(stdout, "NAME") {
		t.Fatalf("stdout prints a table on a conflict:\n%s", stdout)
	}
}

func TestVocabularyListRejectsArguments(t *testing.T) {
	useUserConfig(t)
	_, _, err := executeVocabulary(t, "list", "org")
	if code := ExitCode(err); code != exitUsage {
		t.Fatalf("ExitCode() = %d, want %d", code, exitUsage)
	}
}

func TestVocabularyInitFailsWhenTheConfigDirCannotBeCreated(t *testing.T) {
	// The config dir is a file, so the vocabulary directory under it cannot exist.
	config := filepath.Join(t.TempDir(), "config-is-a-file")
	if err := os.WriteFile(config, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", config)
	_, _, err := executeVocabulary(t, "init")
	if err == nil {
		t.Fatal("vocabulary init error = nil, want a failure")
	}
	if code := ExitCode(err); code != exitFailure {
		t.Fatalf("ExitCode() = %d, want %d", code, exitFailure)
	}
}

func TestVocabularyInitKeepsASymlinkAtTheTargetPath(t *testing.T) {
	dir := useUserConfig(t)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	target := writeVocabularySet(t, t.TempDir(), "elsewhere.toml", "identifiers = [\"Order Service\"]\n")
	link := filepath.Join(dir, "engineering.toml")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	_, stderr, err := executeVocabulary(t, "init")
	if err != nil {
		t.Fatalf("vocabulary init error = %v, want exit 0", err)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("engineering.toml is no longer a symbolic link")
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "identifiers = [\"Order Service\"]\n" {
		t.Fatalf("the symbolic link's target was changed:\n%s", data)
	}
	if !strings.Contains(stderr, link) || !strings.Contains(stderr, "a file or directory already exists at this path") {
		t.Fatalf("stderr does not say the path is kept:\n%s", stderr)
	}
}

func TestVocabularyInitSaysWhenADirectoryBlocksATemplate(t *testing.T) {
	dir := useUserConfig(t)
	blocker := filepath.Join(dir, "org.toml")
	if err := os.MkdirAll(blocker, 0o755); err != nil {
		t.Fatal(err)
	}

	_, stderr, err := executeVocabulary(t, "init")
	if err != nil {
		t.Fatalf("vocabulary init error = %v, want exit 0", err)
	}
	if !strings.Contains(stderr, blocker) || !strings.Contains(stderr, "a file or directory already exists at this path") {
		t.Fatalf("stderr does not explain the blocked path:\n%s", stderr)
	}
	if info, err := os.Stat(blocker); err != nil || !info.IsDir() {
		t.Fatalf("the directory was changed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "engineering.toml")); err != nil {
		t.Fatalf("engineering.toml was not written beside the blocked path: %v", err)
	}
}

func TestVocabularyInitSaysWhenARegularFileIsKept(t *testing.T) {
	dir := useUserConfig(t)
	writeVocabularySet(t, dir, "org.toml", "identifiers = [\"Billing Hub\"]\n")

	_, stderr, err := executeVocabulary(t, "init")
	if err != nil {
		t.Fatalf("vocabulary init error = %v", err)
	}
	if !strings.Contains(stderr, "the file exists and was not overwritten") {
		t.Fatalf("stderr does not say the file was kept:\n%s", stderr)
	}
}
