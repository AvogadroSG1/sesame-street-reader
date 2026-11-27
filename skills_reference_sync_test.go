package main

import (
	"bytes"
	"os"
	"testing"
)

func TestCognitiveLoadSkillReferencesSync(t *testing.T) {
	t.Parallel()

	t.Run("metrics-reference table matches docs/cognitive-load-metrics-reference.md", func(t *testing.T) {
		t.Parallel()

		canonicalPath := "docs/cognitive-load-metrics-reference.md"
		skillMirrorPath := "skills/cognitive-load-writer/references/metrics-reference.md"

		canonical, err := os.ReadFile(canonicalPath)
		if err != nil {
			t.Fatalf("read canonical metrics reference %s: %v", canonicalPath, err)
		}
		mirror, err := os.ReadFile(skillMirrorPath)
		if err != nil {
			t.Fatalf("read skill metrics reference %s: %v", skillMirrorPath, err)
		}

		marker := []byte("\n| **Metric** |")
		canonIdx := bytes.Index(canonical, marker)
		mirrorIdx := bytes.Index(mirror, marker)
		if canonIdx < 0 || mirrorIdx < 0 {
			t.Fatalf("metrics table header not found in %s or %s", canonicalPath, skillMirrorPath)
		}
		if !bytes.Equal(canonical[canonIdx:], mirror[mirrorIdx:]) {
			t.Fatalf("%s metrics table differs from %s; update the skill mirror to keep them in sync",
				skillMirrorPath, canonicalPath)
		}
	})

	t.Run("glossary.md matches CONTEXT.md", func(t *testing.T) {
		t.Parallel()

		canonicalPath := "CONTEXT.md"
		skillMirrorPath := "skills/cognitive-load-writer/references/glossary.md"

		canonical, err := os.ReadFile(canonicalPath)
		if err != nil {
			t.Fatalf("read canonical glossary %s: %v", canonicalPath, err)
		}
		mirror, err := os.ReadFile(skillMirrorPath)
		if err != nil {
			t.Fatalf("read skill glossary %s: %v", skillMirrorPath, err)
		}
		if !bytes.Equal(canonical, mirror) {
			t.Fatalf("%s differs from %s; copy %s to %s to keep them in sync",
				skillMirrorPath, canonicalPath, canonicalPath, skillMirrorPath)
		}
	})
}
