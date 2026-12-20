package features

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"
)

func registerMCPSettingsSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^the host lists the Target Values of "([^"]*)"$`, func(path string) error {
		return w.callListing("list_target_values", "path", path)
	})
	sc.Step(`^the host lists the Vocabulary Sets of "([^"]*)"$`, func(dir string) error {
		return w.callListing("list_vocabulary_sets", "directory", dir)
	})
	sc.Step(`^the Target Values equal the CLI "preferences list --json" for "([^"]*)"$`, w.targetValuesEqualCLI)
	sc.Step(`^the Vocabulary Sets equal the CLI "vocabulary list --json" in "([^"]*)"$`, w.vocabularySetsEqualCLI)
	sc.Step(`^the host calls the tool "([^"]*)" with the argument "([^"]*)" set to the path "([^"]*)"$`, w.callListing)
	sc.Step(`^(\d+) Vocabulary Sets with names of (\d+) characters in "([^"]*)"$`, w.manyVocabularySets)
}

// callListing calls a listing tool with one path argument. The path is built
// with the OS separators and encoded as JSON, so Windows backslashes survive.
func (w *world) callListing(tool, property, template string) error {
	encoded, err := json.Marshal(map[string]any{"name": tool, "arguments": map[string]any{property: filepath.FromSlash(w.expand(template))}})
	if err != nil {
		return err
	}
	_, err = w.call("tools/call", string(encoded))
	return err
}

// runCLIKeepingResponse runs the CLI and leaves the tool response in place, so
// the steps can compare the two.
func (w *world) runCLIKeepingResponse(dir string, args ...string) (output string, err error) {
	tool := w.stdout
	defer func() { w.stdout = tool }()
	if err := w.runCLI(dir, args); err != nil {
		return "", err
	}
	if w.exitCode != 0 {
		return "", fmt.Errorf("%s exited %d:\n%s", strings.Join(args, " "), w.exitCode, w.stderr)
	}
	return w.stdout, nil
}

// semantically parses both values and compares them, so the order of keys and
// the escaping of Windows paths never matter.
func sameJSON(label, tool, cli string) error {
	var toolValue, cliValue any
	if err := json.Unmarshal([]byte(tool), &toolValue); err != nil {
		return fmt.Errorf("the tool's %s is not JSON: %w\n%s", label, err, tool)
	}
	if err := json.Unmarshal([]byte(cli), &cliValue); err != nil {
		return fmt.Errorf("the CLI's %s is not JSON: %w\n%s", label, err, cli)
	}
	if !reflect.DeepEqual(toolValue, cliValue) {
		return fmt.Errorf("%s differ\n tool: %s\n  cli: %s", label, tool, cli)
	}
	return nil
}

func (w *world) targetValuesEqualCLI(template string) error {
	path := filepath.FromSlash(w.expand(template))
	cli, err := w.runCLIKeepingResponse(w.work, "preferences", "list", path, "--json")
	if err != nil {
		return err
	}
	result := gjson.Get(w.stdout, "result.structuredContent")
	if !result.Exists() {
		return fmt.Errorf("the tool result has no structured content:\n%s", w.stdout)
	}
	for _, key := range []string{"files", "targets"} {
		if !gjson.Get(cli, key).Exists() || !result.Get(key).Exists() {
			return fmt.Errorf("%q is missing\n tool: %s\n  cli: %s", key, result.Raw, cli)
		}
		if err := sameJSON(key, result.Get(key).Raw, gjson.Get(cli, key).Raw); err != nil {
			return err
		}
	}
	if len(gjson.Get(cli, "files").Array()) == 0 {
		return fmt.Errorf("the scenario lists no Target Value files, so it proves nothing:\n%s", cli)
	}
	return nil
}

func (w *world) vocabularySetsEqualCLI(template string) error {
	dir := filepath.FromSlash(w.expand(template))
	cli, err := w.runCLIKeepingResponse(dir, "vocabulary", "list", "--json")
	if err != nil {
		return err
	}
	sets := gjson.Get(w.stdout, "result.structuredContent.sets")
	if !sets.IsArray() {
		return fmt.Errorf("the tool result has no sets:\n%s", w.stdout)
	}
	if err := sameJSON("sets", sets.Raw, cli); err != nil {
		return err
	}
	for _, source := range []string{"built-in", "user", "repo"} {
		if !strings.Contains(cli, `"source": "`+source+`"`) {
			return fmt.Errorf("the scenario has no %s set, so it proves nothing:\n%s", source, cli)
		}
	}
	return nil
}

// manyVocabularySets writes count Vocabulary Sets with names of width
// characters under dir's project vocabulary folder.
func (w *world) manyVocabularySets(count, width int, template string) error {
	sets := filepath.Join(filepath.FromSlash(w.expand(template)), ".sesame-street-reader", "vocabulary")
	if err := os.MkdirAll(sets, 0o755); err != nil {
		return err
	}
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("set%04d", i)
		name += strings.Repeat("n", width-len(name))
		if err := os.WriteFile(filepath.Join(sets, name+".toml"), []byte(fmt.Sprintf("immutable = [\"term%d\"]\n", i)), 0o644); err != nil {
			return err
		}
	}
	return nil
}
