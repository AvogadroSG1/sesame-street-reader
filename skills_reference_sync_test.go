package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"strings"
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

func TestAPMPackageManifest(t *testing.T) {
	t.Parallel()

	apmBytes, err := os.ReadFile("apm.yml")
	if err != nil {
		t.Fatalf("read apm.yml: %v", err)
	}

	var apmName, apmVersion string
	var section string
	var badRuntimeDeps []string

	scanner := bufio.NewScanner(bytes.NewReader(apmBytes))
	for scanner.Scan() {
		raw := scanner.Text()
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Top-level key (no leading indentation).
		if raw[0] != ' ' && raw[0] != '\t' {
			key, val, ok := strings.Cut(trimmed, ":")
			if !ok {
				continue
			}
			section = strings.TrimSpace(key)
			val = strings.Trim(strings.TrimSpace(val), `"'`)
			switch section {
			case "name":
				apmName = val
			case "version":
				apmVersion = val
			}
			continue
		}

		if section == "dependencies" && strings.HasPrefix(trimmed, "- ") {
			entry := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")), `"'`)
			if strings.HasPrefix(entry, "/") || strings.HasPrefix(entry, "~") || entry == ".." || strings.HasPrefix(entry, "../") {
				badRuntimeDeps = append(badRuntimeDeps, entry)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan apm.yml: %v", err)
	}

	if len(badRuntimeDeps) > 0 {
		t.Fatalf("apm.yml dependencies contains local path(s) %v; move repo-authoring skills to devDependencies so remote installs do not fail", badRuntimeDeps)
	}

	pluginBytes, err := os.ReadFile("plugin.json")
	if err != nil {
		t.Fatalf("read plugin.json: %v", err)
	}
	var plugin struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(pluginBytes, &plugin); err != nil {
		t.Fatalf("parse plugin.json: %v", err)
	}
	if plugin.Name == "" || plugin.Name != apmName {
		t.Fatalf("plugin.json name %q does not match apm.yml name %q", plugin.Name, apmName)
	}
	if plugin.Version == "" || plugin.Version != apmVersion {
		t.Fatalf("plugin.json version %q does not match apm.yml version %q", plugin.Version, apmVersion)
	}
}
