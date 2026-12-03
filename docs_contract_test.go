package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMetricPreferencesDocsAndSkillContract(t *testing.T) {
	t.Parallel()

	t.Run("docs/usage.md title, anchor, and section order", func(t *testing.T) {
		t.Parallel()
		data, err := os.ReadFile("docs/usage.md")
		if err != nil {
			t.Fatalf("read docs/usage.md: %v", err)
		}
		text := string(data)
		if !strings.HasPrefix(text, "# Command, Preferences & Vocabulary Reference\n") {
			t.Fatalf("docs/usage.md does not start with expected H1 title")
		}
		wantOrder := []string{
			"\n## cogload",
			"\n## preferences",
			"\n## vocabulary",
			"\n## Agent Documentation Workflow\n",
			"\n## analyze",
			"\n## Exit Codes\n",
		}
		prev := -1
		for _, heading := range wantOrder {
			idx := strings.Index(text, heading)
			if idx < 0 {
				t.Fatalf("docs/usage.md missing required heading %q", strings.TrimSpace(heading))
			}
			if idx <= prev {
				t.Fatalf("docs/usage.md heading %q appears out of order", strings.TrimSpace(heading))
			}
			prev = idx
		}
	})

	t.Run("AGENTS.md Package Map lists preferences packages", func(t *testing.T) {
		t.Parallel()
		data, err := os.ReadFile("AGENTS.md")
		if err != nil {
			t.Fatalf("read AGENTS.md: %v", err)
		}
		text := string(data)
		start := strings.Index(text, "### Package Map")
		if start < 0 {
			t.Fatalf("AGENTS.md missing Package Map section")
		}
		section := text[start:]
		if end := strings.Index(section[1:], "\n### "); end > 0 {
			section = section[:end+1]
		}
		if !strings.Contains(section, "`internal/preferences/`") {
			t.Fatalf("AGENTS.md Package Map missing `internal/preferences/`")
		}
		if !strings.Contains(section, "`preferences`") {
			t.Fatalf("AGENTS.md Package Map missing `preferences` under `cmd/`")
		}
	})

	t.Run("SKILL.md links references/targets-and-preferences.md", func(t *testing.T) {
		t.Parallel()
		skillBytes, err := os.ReadFile("skills/cognitive-load-writer/SKILL.md")
		if err != nil {
			t.Fatalf("read SKILL.md: %v", err)
		}
		if !strings.Contains(string(skillBytes), "references/targets-and-preferences.md") {
			t.Fatalf("SKILL.md does not link references/targets-and-preferences.md")
		}
		if _, err := os.Stat("skills/cognitive-load-writer/references/targets-and-preferences.md"); err != nil {
			t.Fatalf("references/targets-and-preferences.md missing: %v", err)
		}
	})

	t.Run("evals/evals.json contains 9 valid evals", func(t *testing.T) {
		t.Parallel()
		data, err := os.ReadFile("skills/cognitive-load-writer/evals/evals.json")
		if err != nil {
			t.Fatalf("read evals.json: %v", err)
		}
		var parsed struct {
			Evals []struct {
				ID int `json:"id"`
			} `json:"evals"`
		}
		if err := json.Unmarshal(data, &parsed); err != nil {
			t.Fatalf("parse evals.json: %v", err)
		}
		if len(parsed.Evals) != 9 {
			t.Fatalf("evals.json has %d evals, want 9", len(parsed.Evals))
		}
	})

	t.Run("repo root has no committed cogload-preferences.toml", func(t *testing.T) {
		t.Parallel()
		for _, path := range []string{
			"cogload-preferences.toml",
			filepath.Join(".sesame-street-reader", "cogload-preferences.toml"),
		} {
			if _, err := os.Stat(path); err == nil {
				t.Fatalf("repo root must remain posture-neutral, but %s exists", path)
			} else if !os.IsNotExist(err) {
				t.Fatalf("stat %s: %v", path, err)
			}
		}
	})

	t.Run("skills/cognitive-load-writer matches .agents/skills/cognitive-load-writer", func(t *testing.T) {
		t.Parallel()
		srcRoot := filepath.Join("skills", "cognitive-load-writer")
		dstRoot := filepath.Join(".agents", "skills", "cognitive-load-writer")
		srcFiles := collectSkillFiles(t, srcRoot)
		dstFiles := collectSkillFiles(t, dstRoot)
		if len(srcFiles) != len(dstFiles) {
			t.Fatalf("skill file count mismatch: %s has %d files, %s has %d files", srcRoot, len(srcFiles), dstRoot, len(dstFiles))
		}
		for rel, srcBytes := range srcFiles {
			dstBytes, ok := dstFiles[rel]
			if !ok {
				t.Fatalf("%s missing mirrored file %s", dstRoot, rel)
			}
			if !bytes.Equal(srcBytes, dstBytes) {
				t.Fatalf("%s/%s differs from %s/%s; re-sync deployed skills", dstRoot, rel, srcRoot, rel)
			}
		}
	})
}

func collectSkillFiles(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := make(map[string][]byte)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[rel] = data
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	return files
}
