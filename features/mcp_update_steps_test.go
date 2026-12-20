package features

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"
)

// deepFolders and deepWidth size the long folder of the result-size scenario:
// eight nested folders of 200 characters make a path of about 1,700 bytes, so
// fifteen Target Values that name it overflow the 20 KiB text limit.
const (
	deepFolders = 8
	deepWidth   = 200
)

func registerMCPUpdateSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^the host updates the Target Values with the arguments:$`, w.hostUpdatesTargetValues)
	sc.Step(`^the file "([^"]*)" has the same bytes as the file "([^"]*)"$`, w.filesHaveTheSameBytes)
	sc.Step(`^the user config file "([^"]*)" has the same bytes as the same file of the second profile$`, w.userFileEqualsSecondProfile)
	sc.Step(`^the second profile's user config file "([^"]*)" containing:$`, w.aSecondProfileFile)
	sc.Step(`^I run "([^"]*)" as the second profile$`, w.iRunAsSecondProfile)
	sc.Step(`^the Target Values equal the CLI "preferences list --user --json"$`, w.userTargetValuesEqualCLI)
	sc.Step(`^a snapshot of the whole tree is taken$`, w.takeTreeSnapshot)
	sc.Step(`^the whole tree is unchanged since the snapshot$`, w.treeIsUnchanged)
	sc.Step(`^the long project folder exists$`, w.theLongFolderExists)
}

// deepFolder is the long folder below the startup directory.
func (w *world) deepFolder() string {
	parts := []string{w.work, "deep"}
	for i := 0; i < deepFolders; i++ {
		parts = append(parts, strings.Repeat(string(rune('a'+i)), deepWidth))
	}
	return filepath.Join(parts...)
}

// theLongFolderExists skips the scenario on an OS that cannot hold the path.
func (w *world) theLongFolderExists() error {
	if err := os.MkdirAll(w.deepFolder(), 0o755); err != nil {
		return godog.ErrSkip
	}
	return nil
}

// hostUpdatesTargetValues calls update_target_values. The directory is built
// with the OS separators, so Windows paths survive; the rest is sent as written.
func (w *world) hostUpdatesTargetValues(arguments *godog.DocString) error {
	var args map[string]any
	if err := json.Unmarshal([]byte(arguments.Content), &args); err != nil {
		return fmt.Errorf("the arguments are not JSON: %w", err)
	}
	if dir, ok := args["directory"].(string); ok {
		args["directory"] = filepath.FromSlash(w.expand(dir))
	}
	encoded, err := json.Marshal(map[string]any{"name": "update_target_values", "arguments": args})
	if err != nil {
		return err
	}
	_, err = w.call("tools/call", string(encoded))
	return err
}

func (w *world) filesHaveTheSameBytes(a, b string) error {
	left, err := os.ReadFile(filepath.Join(w.work, filepath.FromSlash(a)))
	if err != nil {
		return err
	}
	right, err := os.ReadFile(filepath.Join(w.work, filepath.FromSlash(b)))
	if err != nil {
		return err
	}
	if string(left) != string(right) || len(left) == 0 {
		return fmt.Errorf("%s and %s differ\n%s:\n%s\n%s:\n%s", a, b, a, left, b, right)
	}
	return nil
}

// secondProfile is a second user configuration folder, for the CLI to edit with
// the same arguments the tool edited the first one with.
func (w *world) secondProfile() string { return filepath.Join(filepath.Dir(w.work), "config2") }

func (w *world) secondProfileFile(name string) string {
	return filepath.Join(w.secondProfile(), "sesame-street-reader", name)
}

func (w *world) aSecondProfileFile(name string, body *godog.DocString) error {
	return write(w.secondProfileFile(name), body.Content)
}

// iRunAsSecondProfile runs the CLI with the second profile as its user
// configuration folder and leaves the scenario's own environment as it was.
func (w *world) iRunAsSecondProfile(command string) error {
	saved := append([]string(nil), w.env...)
	defer func() { w.env = saved }()
	if err := w.setEnv("XDG_CONFIG_HOME", w.secondProfile()); err != nil {
		return err
	}
	if err := w.iRun(command); err != nil {
		return err
	}
	return w.exitCodeIs(0)
}

func (w *world) userFileEqualsSecondProfile(name string) error {
	left, err := os.ReadFile(w.userConfigPath(name))
	if err != nil {
		return err
	}
	right, err := os.ReadFile(w.secondProfileFile(name))
	if err != nil {
		return err
	}
	if string(left) != string(right) || len(left) == 0 {
		return fmt.Errorf("the tool wrote\n%s\nthe CLI wrote\n%s", left, right)
	}
	return nil
}

// userTargetValuesEqualCLI compares the tool result with `preferences list
// --user --json`: the effective user values and no Project Config.
func (w *world) userTargetValuesEqualCLI() error {
	cli, err := w.runCLIKeepingResponse(w.work, "preferences", "list", "--user", "--json")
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
		return fmt.Errorf("the scenario lists no user file, so it proves nothing:\n%s", cli)
	}
	return nil
}

// snapshotOf records every entry below dir: its mode, and for a file its
// content and modification time. A folder's own time moves with the temporary
// files that come and go in it.
func snapshotOf(dir string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		entry := info.Mode().String()
		if info.Mode().IsRegular() {
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			entry += "|" + info.ModTime().Format(time.RFC3339Nano) + "|" + string(data)
		}
		out[filepath.ToSlash(rel)] = entry
		return nil
	})
	return out, err
}

func (w *world) takeTreeSnapshot() error {
	tree, err := snapshotOf(filepath.Dir(w.work))
	w.tree = tree
	return err
}

func (w *world) treeIsUnchanged() error {
	if w.tree == nil {
		return fmt.Errorf("no snapshot was taken")
	}
	after, err := snapshotOf(filepath.Dir(w.work))
	if err != nil {
		return err
	}
	if reflect.DeepEqual(w.tree, after) {
		return nil
	}
	var changes []string
	for name, entry := range after {
		if before, ok := w.tree[name]; !ok {
			changes = append(changes, "added "+name)
		} else if before != entry {
			changes = append(changes, "changed "+name)
		}
	}
	for name := range w.tree {
		if _, ok := after[name]; !ok {
			changes = append(changes, "removed "+name)
		}
	}
	return fmt.Errorf("the tree changed: %s", strings.Join(changes, ", "))
}
