package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMetricPreferencesDocsAndSkillContract(t *testing.T) {
	t.Parallel()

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
