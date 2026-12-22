package features

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/skills"
)

// workflowEntryKey is the key a read_workflow call without a file returns.
const workflowEntryKey = "cognitive-load-writer/SKILL.md"

func registerMCPWorkflowSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^the host reads the workflow with no key$`, w.hostReadsWorkflowNoKey)
	sc.Step(`^the host reads the workflow file "([^"]*)"$`, w.hostReadsWorkflowFile)
	sc.Step(`^the workflow result is the apm file "([^"]*)"$`, w.workflowResultIsAPMFile)
	sc.Step(`^the workflow index lists exactly the Markdown files the apm channel ships$`, w.workflowIndexIsAPMMarkdown)
	sc.Step(`^every indexed key reads as the exact bytes of its apm file$`, w.everyIndexedKeyReadsExactly)
	sc.Step(`^the workflow text copy is larger than (\d+) bytes$`, w.workflowTextLargerThan)
}

func (w *world) readWorkflow(arguments map[string]any) error {
	encoded, err := json.Marshal(map[string]any{"name": "read_workflow", "arguments": arguments})
	if err != nil {
		return err
	}
	_, err = w.call("tools/call", string(encoded))
	return err
}

func (w *world) hostReadsWorkflowNoKey() error {
	return w.readWorkflow(map[string]any{})
}

// hostReadsWorkflowFile sends file as written. A key with a placeholder, such
// as a host path, is expanded first.
func (w *world) hostReadsWorkflowFile(key string) error {
	if strings.Contains(key, "{") {
		key = filepath.FromSlash(w.expand(key))
	}
	return w.readWorkflow(map[string]any{"file": key})
}

func apmFile(key string) (string, error) {
	data, err := os.ReadFile(filepath.Join("..", "skills", filepath.FromSlash(key)))
	return string(data), err
}

// workflowResultIsAPMFile compares the served content with the file the apm
// channel ships, byte for byte.
func (w *world) workflowResultIsAPMFile(key string) error {
	want, err := apmFile(key)
	if err != nil {
		return err
	}
	result := gjson.Get(w.stdout, "result.structuredContent")
	if got := result.Get("file").String(); got != key {
		return fmt.Errorf("file = %q, want %q", got, key)
	}
	if got := result.Get("content").String(); got != want {
		return fmt.Errorf("content of %s differs from the apm file (%d bytes, want %d)", key, len(got), len(want))
	}
	return nil
}

// apmMarkdown lists the files the apm channel ships for the five bundled
// writing and Mermaid skills (skills.Names): each skill's SKILL.md and its
// Markdown references. Plugin-only onboarding skills (such as skills/setup)
// are excluded from the MCP workflow index.
func apmMarkdown() ([]string, error) {
	var keys []string
	for _, name := range skills.Names {
		if _, err := os.Stat(filepath.Join("..", "skills", name, "SKILL.md")); err == nil {
			keys = append(keys, name+"/SKILL.md")
		}
		references, _ := os.ReadDir(filepath.Join("..", "skills", name, "references"))
		for _, entry := range references {
			if strings.HasSuffix(entry.Name(), ".md") {
				keys = append(keys, name+"/references/"+entry.Name())
			}
		}
	}
	sort.Strings(keys)
	return keys, nil
}

func (w *world) workflowIndex() ([]string, error) {
	var index []string
	for _, key := range gjson.Get(w.stdout, "result.structuredContent.index").Array() {
		index = append(index, key.String())
	}
	if len(index) == 0 {
		return nil, fmt.Errorf("the result has no index:\n%.300s", w.stdout)
	}
	return index, nil
}

func (w *world) workflowIndexIsAPMMarkdown() error {
	index, err := w.workflowIndex()
	if err != nil {
		return err
	}
	if index[0] != workflowEntryKey {
		return fmt.Errorf("the index starts with %q, want the writer entry", index[0])
	}
	want, err := apmMarkdown()
	if err != nil {
		return err
	}
	got := append([]string(nil), index...)
	sort.Strings(got)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		return fmt.Errorf("index differs from the Markdown the apm channel ships\n got: %v\nwant: %v", got, want)
	}
	for _, key := range index {
		if !strings.HasSuffix(key, ".md") || strings.Contains(key, "evals/") || strings.Contains(key, "scripts/") {
			return fmt.Errorf("the index lists %q, which is not guidance Markdown", key)
		}
	}
	return nil
}

// everyIndexedKeyReadsExactly reads each key of the index the previous call
// returned and compares it with the apm file.
func (w *world) everyIndexedKeyReadsExactly() error {
	index, err := w.workflowIndex()
	if err != nil {
		return err
	}
	for _, key := range index {
		if err := w.readWorkflow(map[string]any{"file": key}); err != nil {
			return err
		}
		if err := w.toolResultIsError(false); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if err := w.toolResultCopiesMatch(); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if err := w.workflowResultIsAPMFile(key); err != nil {
			return err
		}
		if gjson.Get(w.stdout, "result.structuredContent.index").Exists() {
			return fmt.Errorf("%s: a direct read carried the index", key)
		}
	}
	return nil
}

func (w *world) workflowTextLargerThan(limit int) error {
	text := gjson.Get(w.stdout, "result.content.0.text").String()
	if len(text) <= limit {
		return fmt.Errorf("the text copy is %d bytes, want more than %d", len(text), limit)
	}
	var decoded map[string]any
	if err := json.NewDecoder(bytes.NewReader([]byte(text))).Decode(&decoded); err != nil {
		return fmt.Errorf("the text copy is not whole JSON: %w", err)
	}
	return nil
}
