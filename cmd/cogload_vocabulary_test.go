package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeVocabularySet writes a Vocabulary Set file, creating its directory.
func writeVocabularySet(t *testing.T, dir, name, content string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// useUserConfig points the user config directory at a fresh temporary directory
// and returns its vocabulary directory. It must not be used by parallel tests.
func useUserConfig(t *testing.T) string {
	t.Helper()
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	return filepath.Join(config, "sesame-street-reader", "vocabulary")
}

func TestCogloadConflictStopsWithBothFiles(t *testing.T) {
	userDir := useUserConfig(t)
	engineering := writeVocabularySet(t, userDir, "engineering.toml", "[canonical]\nqueue = [\"backlog\"]\n")
	org := writeVocabularySet(t, userDir, "org.toml", "immutable = [\"backlog\"]\n")
	doc := writeTemp(t, "doc.md", "The backlog grew.\n")

	out, err := executeCogload(t, "--json", doc)
	if err == nil {
		t.Fatalf("cogload error = nil, want a conflict; stdout:\n%s", out)
	}
	for _, want := range []string{engineering, org, "backlog"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not contain %q", err, want)
		}
	}
	if code := ExitCode(err); code != exitFailure {
		t.Fatalf("ExitCode() = %d, want %d", code, exitFailure)
	}
	// The command prints no report when the vocabulary is in conflict.
	if strings.Contains(out, `"document"`) || strings.Contains(out, "Document:") {
		t.Fatalf("stdout prints a report on a conflict:\n%s", out)
	}
}

func TestCogloadRepoSetOverridesUserSet(t *testing.T) {
	userDir := useUserConfig(t)
	writeVocabularySet(t, userDir, "org.toml", "identifiers = [\"Order Service\"]\n")
	writeVocabularySet(t, userDir, "engineering.toml", "[canonical]\nfailover = [\"fail over\"]\n")
	repoDir := filepath.Join(t.TempDir(), "docs-repo")
	repoSets := filepath.Join(repoDir, ".sesame-street-reader", "vocabulary")
	writeVocabularySet(t, repoSets, "org.toml", "mode = \"override\"\nidentifiers = [\"Billing Hub\"]\n")
	doc := writeVocabularyDoc(t, repoDir, "The Order Service calls Billing Hub. We fail over.\n")

	out, err := executeCogload(t, "--json", doc)
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	var payload struct {
		Document struct {
			Words int `json:"words"`
		} `json:"document"`
		Vocabulary struct {
			Sets []struct {
				Name   string `json:"name"`
				Source string `json:"source"`
				Mode   string `json:"mode"`
			} `json:"sets"`
		} `json:"vocabulary"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, out)
	}
	if payload.Document.Words != 7 {
		t.Fatalf("document words = %d, want 7", payload.Document.Words)
	}
	var names []string
	for _, set := range payload.Vocabulary.Sets {
		names = append(names, set.Name+":"+set.Source+":"+set.Mode)
	}
	if got, want := strings.Join(names, ","), "engineering:built-in:append,engineering:user:append,org:repo:override"; got != want {
		t.Fatalf("vocabulary sets = %s, want %s", got, want)
	}
}

// writeVocabularyDoc writes doc.md into dir and returns its path.
func writeVocabularyDoc(t *testing.T, dir, content string) string {
	t.Helper()
	return writeVocabularySet(t, dir, "doc.md", content)
}

func TestCogloadJSONListsOnlyTheBuiltinSetWithNoUserSets(t *testing.T) {
	useUserConfig(t)
	out, err := executeCogload(t, "--json", writeTemp(t, "doc.md", "Words here.\n"))
	if err != nil {
		t.Fatalf("cogload error = %v", err)
	}
	if !strings.Contains(out, `"vocabulary": {`) || strings.Contains(out, `"sets": []`) {
		t.Fatalf("stdout does not list the built-in vocabulary:\n%s", out)
	}
	if !strings.Contains(out, `"name": "engineering",`) || !strings.Contains(out, `"source": "built-in"`) {
		t.Fatalf("stdout does not list the built-in engineering set:\n%s", out)
	}
}
