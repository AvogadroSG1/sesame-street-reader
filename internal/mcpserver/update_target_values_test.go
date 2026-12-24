package mcpserver_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
)

// The size-error recovery of decision 18 for the full result after a proposed
// Target Value edit, typed from the decision.
const editTooLargeHint = "Nothing changed. Shorten source paths or reduce the resulting settings before retrying."

var (
	updateDecision12Parameters = []string{"scope", "directory", "set", "unset"}
	updateParameters           = []string{"scope", "directory", "set", "unset", "if_match"}
)

// Both discovery paths list update_target_values with the approved text, schema
// and annotations from a fixture typed from decision 12. It is not read-only.
func TestUpdateTargetValuesIsListedWithTheFixtureOnBothDiscoveryPaths(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "update_target_values.tool.json"))
	if err != nil {
		t.Fatal(err)
	}
	fixture := gjson.ParseBytes(data)
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			h := protocolHost(t, protocol.modern, isolated(t), nil)
			tool := gjson.Get(h.call("tools/list", `{}`, protocol.modern), `result.tools.#(name=="update_target_values")`)
			if !tool.Exists() {
				t.Fatal("update_target_values is not listed")
			}
			for _, field := range []string{"title", "description", "annotations.title", "annotations.readOnlyHint", "annotations.destructiveHint", "annotations.idempotentHint", "annotations.openWorldHint"} {
				if got, want := tool.Get(field).Raw, fixture.Get(field).Raw; got != want || got == "" {
					t.Errorf("%s = %s, want %s", field, got, want)
				}
			}
			if tool.Get("annotations.readOnlyHint").Bool() {
				t.Error("a write tool is marked read-only")
			}
			for _, name := range updateParameters {
				got := tool.Get("inputSchema.properties." + name + ".description").String()
				if want := fixture.Get(name + "_description").String(); got == "" || got != want {
					t.Errorf("%s description = %q, want %q", name, got, want)
				}
			}
			if got := len(tool.Get("inputSchema.properties").Map()); got != len(updateParameters) {
				t.Errorf("takes %d properties, want %d", got, len(updateParameters))
			}
			if got := tool.Get("inputSchema.required").Raw; got != `["scope"]` {
				t.Errorf("required = %s, want only scope", got)
			}
			if !tool.Get("outputSchema").Exists() {
				t.Error("no output schema")
			}
		})
	}
}

// The fixture is typed from decision 12. This fails when the decision changes
// and the fixture does not follow.
func TestUpdateFixtureQuotesDecision12(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "wayfinder", "mcp-server", "issues", "12-tool-descriptions-draft.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(data), "### `update_target_values`\n")
	if !found {
		t.Fatal("decision 12 has no section for update_target_values")
	}
	section, _, _ = strings.Cut(section, "\n### ")
	var quote string
	bullets := map[string]string{}
	for _, line := range strings.Split(section, "\n") {
		if text, ok := strings.CutPrefix(line, "> "); ok {
			quote = text
		}
		for _, name := range updateDecision12Parameters {
			if text, ok := strings.CutPrefix(line, "- `"+name+"` — "); ok {
				bullets[name] = text
			}
		}
	}
	fixture, err := os.ReadFile(filepath.Join("testdata", "update_target_values.tool.json"))
	if err != nil {
		t.Fatal(err)
	}
	const limit = "The result limit is 64 KiB, including a text copy of at most 20 KiB."
	if got := gjson.GetBytes(fixture, "description").String(); quote == "" || got != quote+" "+limit {
		t.Errorf("fixture description = %q, decision 12 says %q plus the limit sentence", got, quote)
	}
	for _, name := range updateDecision12Parameters {
		if got := gjson.GetBytes(fixture, name+"_description").String(); bullets[name] == "" || got != bullets[name] {
			t.Errorf("fixture %s description = %q, decision 12 says %q", name, got, bullets[name])
		}
	}
	if got := gjson.GetBytes(fixture, "if_match_description").String(); got == "" {
		t.Error("fixture if_match_description is empty")
	}
}

func callUpdate(t *testing.T, h *host, modern bool, arguments map[string]any) string {
	t.Helper()
	return callTool(t, h, modern, "update_target_values", arguments)
}

// editTree is a home with User Preferences and one project folder, as decision
// 13's checks have it.
func editTree(t *testing.T) (home, proj string, vars map[string]string) {
	t.Helper()
	vars = isolated(t)
	home = vars["HOME"]
	proj = filepath.Join(home, "proj")
	writeTree(t, home, map[string]string{
		"config/sesame-street-reader/cogload-preferences.toml": "[targets]\nlist_as_prose = 5.0\nmtld = 30.0\n",
		"proj/.sesame-street-reader/cogload-preferences.toml":  "[targets]\nmax_sentence_length = 28\nmean_sentence_length = 20.0\n",
		"proj/doc.md": settingsDoc,
	})
	return home, proj, vars
}

// snapshotTree records every entry below dir with its content and mode, and a
// file's modification time. A folder's own time moves with its temporary files.
func snapshotTree(t *testing.T, dir string) map[string]string {
	t.Helper()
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
		out[rel] = entry
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func requireUnchanged(t *testing.T, before map[string]string, dir string) {
	t.Helper()
	if after := snapshotTree(t, dir); !reflect.DeepEqual(before, after) {
		t.Errorf("the tree changed\nbefore: %v\n after: %v", before, after)
	}
}

func requireEditError(t *testing.T, response string, wants ...string) {
	t.Helper()
	text := gjson.Get(response, "result.content.0.text").String()
	if !gjson.Get(response, "result.isError").Bool() {
		t.Fatalf("want an error result, got %.300s", response)
	}
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("error %q does not contain %q", text, want)
		}
	}
	if gjson.Get(response, "result.structuredContent").Exists() {
		t.Errorf("an error carried structured content: %.200s", response)
	}
	requireWithinLimits(t, response)
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// A project edit changes the one file, returns the effective values and sources
// after it, and what the result says is what list_target_values says next.
func TestUpdateProjectScopeSetsAndUnsetsAndMatchesTheListing(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			home, proj, vars := editTree(t)
			h, _ := grantHost(t, home, grants.Folders{Writable: []string{proj}}, vars)
			userFile := filepath.Join(home, "config", "sesame-street-reader", "cogload-preferences.toml")
			projFile := filepath.Join(proj, ".sesame-street-reader", "cogload-preferences.toml")

			response := callUpdate(t, h, protocol.modern, map[string]any{
				"scope": "project", "directory": proj,
				"set":   map[string]any{"mean_sentence_length": 15, "paragraph_length.max": 40},
				"unset": []string{"max_sentence_length"},
			})
			requireListed(t, response)
			result := gjson.Get(response, "result.structuredContent")
			for key, want := range map[string]struct {
				value  float64
				source string
				path   string
			}{
				"mean_sentence_length": {15, "project", projFile},
				"paragraph_length.max": {40, "project", projFile},
				"list_as_prose":        {5, "user", userFile},
				"mtld":                 {30, "user", userFile},
			} {
				target := result.Get(strings.ReplaceAll(`targets.`+key, ".", `.`))
				if target.Get("value").Float() != want.value || target.Get("source").String() != want.source || target.Get("path").String() != want.path {
					t.Errorf("%s = %s, want %v from %s at %s", key, target.Raw, want.value, want.source, want.path)
				}
			}
			if result.Get("targets.max_sentence_length").Exists() {
				t.Errorf("an unset key is still effective: %s", result.Get("targets").Raw)
			}
			if got := readFile(t, projFile); got != "[targets]\nmean_sentence_length = 15.0\n\n[targets.paragraph_length]\nmax = 40\n" {
				t.Errorf("project file = %q", got)
			}
			// The grant is the project folder, so its search ends there.
			if !strings.Contains(result.Get("boundary_notices.preferences").String(), proj) {
				t.Errorf("boundary_notices = %s, want the project folder named", result.Get("boundary_notices").Raw)
			}
			listed := gjson.Get(callTool(t, h, protocol.modern, "list_target_values", map[string]any{"path": proj}), "result.structuredContent")
			if result.Raw != listed.Raw {
				t.Errorf("update result and the listing differ\nupdate: %s\n  list: %s", result.Raw, listed.Raw)
			}
		})
	}
}

// A user edit works when every project grant is read-only, leaves Project
// Configs out of its result, and creates the user file when it is missing.
func TestUpdateUserScopeWorksWithReadOnlyProjects(t *testing.T) {
	home, proj, vars := editTree(t)
	h, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{proj}}, vars)
	userFile := filepath.Join(home, "config", "sesame-street-reader", "cogload-preferences.toml")
	projBefore := snapshotTree(t, proj)

	response := callUpdate(t, h, true, map[string]any{"scope": "user", "set": map[string]any{"list_as_prose": 9.5}, "unset": []string{"mtld"}})
	requireListed(t, response)
	result := gjson.Get(response, "result.structuredContent")
	if result.Get("targets.list_as_prose.value").Float() != 9.5 || result.Get("targets.list_as_prose.path").String() != userFile {
		t.Errorf("targets = %s", result.Get("targets").Raw)
	}
	if result.Get("targets.mtld").Exists() || result.Get("targets.max_sentence_length").Exists() {
		t.Errorf("the user result holds an unset key or a Project Config value: %s", result.Get("targets").Raw)
	}
	if got := len(result.Get("files").Array()); got != 1 {
		t.Errorf("files = %s, want only the user file", result.Get("files").Raw)
	}
	if result.Get("boundary_notices").Exists() {
		t.Errorf("a user result carries boundary_notices: %s", result.Get("boundary_notices").Raw)
	}
	if got := readFile(t, userFile); got != "[targets]\nlist_as_prose = 9.5\n" {
		t.Errorf("user file = %q", got)
	}
	requireUnchanged(t, projBefore, proj)

	// With no user file yet, the edit creates it and its folder.
	fresh := isolated(t)
	freshHome := fresh["HOME"]
	freshProj := filepath.Join(freshHome, "proj")
	writeTree(t, freshHome, map[string]string{"proj/doc.md": settingsDoc})
	h, _ = grantHost(t, freshHome, grants.Folders{ReadOnly: []string{freshProj}}, fresh)
	response = callUpdate(t, h, true, map[string]any{"scope": "user", "set": map[string]any{"mtld": 41}})
	requireListed(t, response)
	if got := readFile(t, filepath.Join(freshHome, "config", "sesame-street-reader", "cogload-preferences.toml")); got != "[targets]\nmtld = 41.0\n" {
		t.Errorf("created user file = %q", got)
	}
}

// A read-only, outside or missing project directory is refused with no write
// and no redirect to User Preferences. Bytes, modification times and the tree
// stay as they were, and no file is created.
func TestUpdateRefusesDeniedProjectDirectoriesWithoutWriting(t *testing.T) {
	for _, tc := range []struct {
		name    string
		grant   func(home, proj string) grants.Folders
		dir     func(home, proj string) string
		wants   []string
		missing bool
	}{
		{"read-only grant", func(_, proj string) grants.Folders { return grants.Folders{ReadOnly: []string{proj}} },
			func(_, proj string) string { return proj }, []string{"outside every folder this server may write", "--writable", "No folder is writable"}, false},
		{"nested read-only folder", func(home, proj string) grants.Folders {
			return grants.Folders{Writable: []string{proj}, ReadOnly: []string{filepath.Join(proj, "docs")}}
		}, func(_, proj string) string { return filepath.Join(proj, "docs") }, []string{"outside every folder this server may write", "Writable folders:"}, false},
		{"outside every grant", func(_, proj string) grants.Folders { return grants.Folders{Writable: []string{proj}} },
			func(home, _ string) string { return filepath.Join(home, "elsewhere") }, []string{"outside every folder this server may write"}, false},
		{"parent traversal", func(_, proj string) grants.Folders { return grants.Folders{Writable: []string{proj}} },
			func(_, proj string) string { return filepath.Join(proj, "..", "elsewhere") }, []string{"outside every folder this server may write"}, false},
		{"missing directory", func(_, proj string) grants.Folders { return grants.Folders{Writable: []string{proj}} },
			func(_, proj string) string { return filepath.Join(proj, "missing") }, []string{"directory not found", "never the directory"}, true},
		{"a file as the directory", func(_, proj string) grants.Folders { return grants.Folders{Writable: []string{proj}} },
			func(_, proj string) string { return filepath.Join(proj, "doc.md") }, []string{"not a directory"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, proj, vars := editTree(t)
			writeTree(t, home, map[string]string{"elsewhere/keep.txt": "x", "proj/docs/keep.txt": "x"})
			h, _ := grantHost(t, home, tc.grant(home, proj), vars)
			before := snapshotTree(t, home)
			response := callUpdate(t, h, true, map[string]any{"scope": "project", "directory": tc.dir(home, proj), "set": map[string]any{"mtld": 50}})
			requireEditError(t, response, tc.wants...)
			requireUnchanged(t, before, home)
		})
	}
}

// Every rule of the request is an error with a recovery hint, and the tree is
// untouched, with no file created where none existed.
func TestUpdateRejectsInvalidRequestsWithAHintAndNoWrite(t *testing.T) {
	for _, tc := range []struct {
		name  string
		args  func(proj string) map[string]any
		wants []string
	}{
		{"overlapping set and unset", func(proj string) map[string]any {
			return map[string]any{"scope": "project", "directory": proj, "set": map[string]any{"mtld": 50}, "unset": []string{"mtld"}}
		}, []string{"in both set and unset", "keep set and unset disjoint"}},
		{"composite unset overlaps a child", func(proj string) map[string]any {
			return map[string]any{"scope": "project", "directory": proj, "set": map[string]any{"paragraph_length.max": 9}, "unset": []string{"paragraph_length"}}
		}, []string{"in both set and unset"}},
		{"empty change", func(proj string) map[string]any {
			return map[string]any{"scope": "project", "directory": proj}
		}, []string{"the change is empty", "at least one key"}},
		{"empty collections", func(proj string) map[string]any {
			return map[string]any{"scope": "user", "set": map[string]any{}, "unset": []string{}}
		}, []string{"the change is empty"}},
		{"unknown set key", func(proj string) map[string]any {
			return map[string]any{"scope": "user", "set": map[string]any{"bogus": 1}}
		}, []string{`unknown target "bogus"`, "Valid keys:", "mean_sentence_length"}},
		{"unknown unset key", func(proj string) map[string]any {
			return map[string]any{"scope": "user", "unset": []string{"bogus"}}
		}, []string{`unknown target "bogus"`, "Valid keys:"}},
		{"negative value", func(proj string) map[string]any {
			return map[string]any{"scope": "user", "set": map[string]any{"mtld": -1}}
		}, []string{"mtld is outside its valid range", "Nothing was written."}},
		{"percent out of range", func(proj string) map[string]any {
			return map[string]any{"scope": "user", "set": map[string]any{"nominalization_density": 101}}
		}, []string{"nominalization_density is outside its valid range"}},
		{"fraction for an integer key", func(proj string) map[string]any {
			return map[string]any{"scope": "user", "set": map[string]any{"max_sentence_length": 12.5}}
		}, []string{"max_sentence_length must be a whole number"}},
		{"a valid key and an invalid one", func(proj string) map[string]any {
			return map[string]any{"scope": "user", "set": map[string]any{"mtld": 50, "list_as_prose": 200}}
		}, []string{"list_as_prose is outside its valid range"}},
		{"user with a directory", func(proj string) map[string]any {
			return map[string]any{"scope": "user", "directory": proj, "set": map[string]any{"mtld": 50}}
		}, []string{"directory is not allowed with scope user", "Omit directory"}},
		{"project without a directory", func(proj string) map[string]any {
			return map[string]any{"scope": "project", "set": map[string]any{"mtld": 50}}
		}, []string{"directory is required with scope project"}},
		{"project with a blank directory", func(proj string) map[string]any {
			return map[string]any{"scope": "project", "directory": "  ", "set": map[string]any{"mtld": 50}}
		}, []string{"directory is required with scope project"}},
		{"unknown scope", func(proj string) map[string]any {
			return map[string]any{"scope": "team", "set": map[string]any{"mtld": 50}}
		}, []string{"team", "user"}},
		{"a string value", func(proj string) map[string]any {
			return map[string]any{"scope": "user", "set": map[string]any{"mtld": "50"}}
		}, []string{"number"}},
		{"a missing scope", func(proj string) map[string]any {
			return map[string]any{"set": map[string]any{"mtld": 50}}
		}, []string{"scope"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, proj, vars := editTree(t)
			h, _ := grantHost(t, home, grants.Folders{Writable: []string{proj}}, vars)
			before := snapshotTree(t, home)
			requireEditError(t, callUpdate(t, h, true, tc.args(proj)), tc.wants...)
			requireUnchanged(t, before, home)
		})
	}

	// Where no file exists, an invalid request creates none.
	vars := isolated(t)
	home := vars["HOME"]
	writeTree(t, home, map[string]string{"proj/doc.md": settingsDoc})
	proj := filepath.Join(home, "proj")
	h, _ := grantHost(t, home, grants.Folders{Writable: []string{proj}}, vars)
	before := snapshotTree(t, home)
	for _, args := range []map[string]any{
		{"scope": "project", "directory": proj, "set": map[string]any{"mtld": 50, "bogus": 1}},
		{"scope": "user", "set": map[string]any{"mtld": 50, "list_as_prose": 101}},
		{"scope": "user", "unset": []string{"mtld"}, "set": map[string]any{"mtld": 1}},
	} {
		requireEditError(t, callUpdate(t, h, true, args))
		requireUnchanged(t, before, home)
	}
}

// A denied project edit never falls back to User Preferences: the user file is
// as it was, and no tool or error path writes it.
func TestUpdateNeverRedirectsADeniedEditToAnotherScope(t *testing.T) {
	home, proj, vars := editTree(t)
	h, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{proj}}, vars)
	userFile := filepath.Join(home, "config", "sesame-street-reader", "cogload-preferences.toml")
	userBefore := snapshotTree(t, filepath.Dir(userFile))
	requireEditError(t, callUpdate(t, h, true, map[string]any{"scope": "project", "directory": proj, "set": map[string]any{"mtld": 50}}), "launch the server with --writable")
	requireUnchanged(t, userBefore, filepath.Dir(userFile))
}

// A result that cannot fit fails before any write. The size is tuned with the
// test-only result metadata, so the boundary is exact on every OS: one byte
// below and at the 64 KiB limit write the edit, and one byte above refuses it
// with decision 18's hint and leaves the file as it was.
func TestUpdateChecksTheFullResultSizeBeforeWriting(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			home, proj, vars := editTree(t)
			projFile := filepath.Join(proj, ".sesame-street-reader", "cogload-preferences.toml")
			grant, err := grants.New(home, grants.Folders{Writable: []string{proj}})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(grant.Close)
			call := func(value float64, pad int) string {
				h := protocolHost(t, protocol.modern, vars, func(cfg *mcpserver.Config) {
					cfg.Grants = grant
					if pad > 0 {
						cfg.ResultMeta = map[string]any{"padding": strings.Repeat("m", pad)}
					}
				})
				return callUpdate(t, h, protocol.modern, map[string]any{"scope": "project", "directory": proj, "set": map[string]any{"mtld": value}})
			}
			// The padding member costs its name too, so measure with one byte of it.
			first := call(10, 1)
			requireListed(t, first)
			base, _ := rawSizes(first)
			base--
			if base >= resultLimit {
				t.Fatalf("the base result is %d bytes already", base)
			}
			before := snapshotTree(t, home)
			over := call(20, resultLimit+1-base)
			requireEditError(t, over, "too large to return within the result limit", editTooLargeHint)
			requireUnchanged(t, before, home)
			if got := readFile(t, projFile); !strings.Contains(got, "mtld = 10.0") {
				t.Errorf("project file = %q, want the original", got)
			}
			for _, tc := range []struct {
				value float64
				delta int
			}{{30, -1}, {40, 0}} {
				response := call(tc.value, resultLimit+tc.delta-base)
				requireListed(t, response)
				if got, _ := rawSizes(response); got != resultLimit+tc.delta {
					t.Errorf("result is %d bytes, want %d", got, resultLimit+tc.delta)
				}
				if got := readFile(t, projFile); !strings.Contains(got, fmt.Sprintf("mtld = %d.0", int(tc.value))) {
					t.Errorf("project file = %q after a fitting edit", got)
				}
			}
		})
	}
}

// A link in the destination is refused and the target of the link, outside the
// grant, is untouched.
func TestUpdateRefusesLinkedWritePaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("link creation needs a privilege on Windows")
	}
	for _, tc := range []struct {
		name  string
		build func(t *testing.T, home, proj string)
	}{
		{"preferences file links out", func(t *testing.T, home, proj string) {
			writeTree(t, home, map[string]string{"secret/real.toml": "[targets]\nmtld = 40.0\n"})
			if err := os.MkdirAll(filepath.Join(proj, ".sesame-street-reader"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(home, "secret", "real.toml"), filepath.Join(proj, ".sesame-street-reader", "cogload-preferences.toml")); err != nil {
				t.Fatal(err)
			}
		}},
		{"preferences directory links out", func(t *testing.T, home, proj string) {
			writeTree(t, home, map[string]string{"secret/keep.txt": "x"})
			if err := os.Symlink(filepath.Join(home, "secret"), filepath.Join(proj, ".sesame-street-reader")); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vars := isolated(t)
			home := vars["HOME"]
			proj := filepath.Join(home, "proj")
			writeTree(t, home, map[string]string{"proj/doc.md": settingsDoc})
			tc.build(t, home, proj)
			h, _ := grantHost(t, home, grants.Folders{Writable: []string{proj}}, vars)
			before := snapshotTree(t, home)
			requireEditError(t, callUpdate(t, h, true, map[string]any{"scope": "project", "directory": proj, "set": map[string]any{"mtld": 50}}),
				"passes through a link", "never writes through a link")
			requireUnchanged(t, before, home)
		})
	}
}

// HOME and the user preferences folder are never Project Configs. The refusal
// does not redirect the edit to User Preferences either.
func TestUpdateRefusesHomeAndTheUserPreferencesFolderAsProjectDirectories(t *testing.T) {
	home, _, vars := editTree(t)
	userDir := filepath.Join(home, "config", "sesame-street-reader")
	h, _ := grantHost(t, home, grants.Folders{Writable: []string{home}}, vars)
	before := snapshotTree(t, home)
	for name, dir := range map[string]string{"HOME": home, "user preferences folder": userDir} {
		response := callUpdate(t, h, true, map[string]any{"scope": "project", "directory": dir, "set": map[string]any{"mtld": 50}})
		requireEditError(t, response, "Nothing was written.", "scope user")
		if strings.Contains(gjson.Get(response, "result.content.0.text").String(), "--user") {
			t.Errorf("%s: the refusal names a CLI flag: %s", name, response)
		}
		requireUnchanged(t, before, home)
	}
}

func TestUpdateProjectScopeWritableAnywhere(t *testing.T) {
	vars := isolated(t)
	home := vars["HOME"]
	start := filepath.Join(home, "start")
	if err := os.MkdirAll(start, 0o755); err != nil {
		t.Fatal(err)
	}
	outsideRoot := t.TempDir()
	proj := filepath.Join(outsideRoot, "anywhere-proj")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}

	h, _ := grantHost(t, start, grants.Folders{WritableAnywhere: true}, vars)

	// Write Project Config in an arbitrary directory outside startDir.
	resp := callUpdate(t, h, true, map[string]any{
		"scope":     "project",
		"directory": proj,
		"set":       map[string]any{"mtld": 55},
	})
	if gjson.Get(resp, "result.isError").Bool() {
		t.Fatalf("update_target_values failed: %s", resp)
	}
	if got := gjson.Get(resp, "result.structuredContent.targets.mtld.value").Float(); got != 55 {
		t.Errorf("targets.mtld = %v, want 55", got)
	}
	written := filepath.Join(proj, ".sesame-street-reader", "cogload-preferences.toml")
	if !strings.Contains(readFile(t, written), "mtld = 55") {
		t.Errorf("written file missing mtld = 55: %s", readFile(t, written))
	}

	// Missing dir, file as dir, HOME, and user config dir are still rejected.
	notDir := filepath.Join(outsideRoot, "plain.txt")
	if err := os.WriteFile(notDir, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	requireEditError(t, callUpdate(t, h, true, map[string]any{"scope": "project", "directory": filepath.Join(outsideRoot, "missing"), "set": map[string]any{"mtld": 50}}),
		"directory not found")
	requireEditError(t, callUpdate(t, h, true, map[string]any{"scope": "project", "directory": notDir, "set": map[string]any{"mtld": 50}}),
		"not a directory")
	userDir := filepath.Join(home, "config", "sesame-street-reader")
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{home, userDir} {
		requireEditError(t, callUpdate(t, h, true, map[string]any{"scope": "project", "directory": dir, "set": map[string]any{"mtld": 50}}),
			"Nothing was written.", "scope user")
	}

	if runtime.GOOS == "windows" {
		return
	}
	// Symlinked directory, .sesame-street-reader, and config file are still rejected.
	alias := filepath.Join(outsideRoot, "alias-proj")
	if err := os.Symlink(proj, alias); err != nil {
		t.Fatal(err)
	}
	requireEditError(t, callUpdate(t, h, true, map[string]any{"scope": "project", "directory": alias, "set": map[string]any{"mtld": 60}}),
		"passes through a link")

	// A symlinked parent aliasing HOME must still be refused.
	homeParentAlias := filepath.Join(outsideRoot, "link-to-home-parent")
	if err := os.Symlink(filepath.Dir(home), homeParentAlias); err != nil {
		t.Fatal(err)
	}
	requireEditError(t, callUpdate(t, h, true, map[string]any{
		"scope":     "project",
		"directory": filepath.Join(homeParentAlias, filepath.Base(home)),
		"set":       map[string]any{"mtld": 60},
	}), "Nothing was written.", "scope user")
	if _, err := os.Stat(filepath.Join(home, ".sesame-street-reader")); !os.IsNotExist(err) {
		t.Errorf("HOME was modified through symlinked parent: %v", err)
	}

	linkedHidden := filepath.Join(outsideRoot, "linked-hidden")
	secret := filepath.Join(outsideRoot, "secret")
	if err := os.MkdirAll(linkedHidden, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(secret, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(linkedHidden, ".sesame-street-reader")); err != nil {
		t.Fatal(err)
	}
	requireEditError(t, callUpdate(t, h, true, map[string]any{"scope": "project", "directory": linkedHidden, "set": map[string]any{"mtld": 60}}),
		"passes through a link")

	linkedFile := filepath.Join(outsideRoot, "linked-file")
	if err := os.MkdirAll(filepath.Join(linkedFile, ".sesame-street-reader"), 0o755); err != nil {
		t.Fatal(err)
	}
	secretToml := filepath.Join(secret, "real.toml")
	if err := os.WriteFile(secretToml, []byte("[targets]\nmtld = 40.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secretToml, filepath.Join(linkedFile, ".sesame-street-reader", "cogload-preferences.toml")); err != nil {
		t.Fatal(err)
	}
	requireEditError(t, callUpdate(t, h, true, map[string]any{"scope": "project", "directory": linkedFile, "set": map[string]any{"mtld": 60}}),
		"passes through a link")
}

// Malformed non-string if_match values are intercepted before SDK schema
// validation so raw values are never echoed in error text or stderr.
func TestUpdateTargetValuesRedactsNonStringIfMatchWithoutEchoing(t *testing.T) {
	secret := "secret-token-leak-test"
	cases := []struct {
		name    string
		ifMatch any
	}{
		{"array", []any{secret}},
		{"object", map[string]any{"token": secret}},
		{"null", nil},
		{"number", 12345},
		{"bool", true},
	}
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			home, _, vars := editTree(t)
			before := snapshotTree(t, home)
			h := protocolHost(t, protocol.modern, vars, nil)
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					resp := callUpdate(t, h, protocol.modern, map[string]any{
						"scope":    "user",
						"set":      map[string]any{"max_sentence_length": 18},
						"if_match": tc.ifMatch,
					})
					if !gjson.Get(resp, "result.isError").Bool() {
						t.Fatalf("expected isError=true: %s", resp)
					}
					if got := gjson.Get(resp, "result.structuredContent.code").String(); got != "if_match_mismatch" {
						t.Errorf("code = %q, want if_match_mismatch (resp=%s)", got, resp)
					}
					if stale := gjson.Get(resp, "result.structuredContent.stale_preview"); stale.Type != gjson.True {
						t.Errorf("stale_preview = %s (%v), want JSON boolean true", stale.Raw, stale.Type)
					}
					if text := gjson.Get(resp, "result.content.0.text").String(); !strings.Contains(text, "Nothing was written") {
						t.Errorf("error text missing 'Nothing was written': %q", text)
					}
					if strings.Contains(resp, secret) {
						t.Errorf("response leaked non-string if_match value: %s", resp)
					}
					if strings.Contains(h.stderrText(), secret) {
						t.Errorf("stderr leaked non-string if_match value: %s", h.stderrText())
					}
				})
			}
			requireUnchanged(t, before, home)
		})
	}
}

// Project-scope calls supplying if_match and malformed string if_match values
// fail closed with structured if_match_mismatch before SDK schema, directory,
// or edit validation runs.
func TestUpdateTargetValuesProjectScopeWithIfMatchRefusedBeforeValidation(t *testing.T) {
	home, _, vars := editTree(t)
	before := snapshotTree(t, home)
	h := protocolHost(t, true, vars, nil)

	validSyntax := "v1:" + strings.Repeat("a", 64) + "." + strings.Repeat("b", 64)
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{
			name: "project missing directory and edit",
			args: map[string]any{
				"scope":    "project",
				"if_match": validSyntax,
			},
		},
		{
			name: "project invalid directory and set types",
			args: map[string]any{
				"scope":     "project",
				"directory": 123,
				"set":       "not-an-object",
				"if_match":  validSyntax,
			},
		},
		{
			name: "malformed string if_match with invalid set type",
			args: map[string]any{
				"scope":    "user",
				"set":      "not-an-object",
				"if_match": "not-a-valid-secret-token",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := callUpdate(t, h, true, tc.args)
			if !gjson.Get(resp, "result.isError").Bool() {
				t.Fatalf("expected isError=true: %s", resp)
			}
			if got := gjson.Get(resp, "result.structuredContent.code").String(); got != "if_match_mismatch" {
				t.Errorf("code = %q, want if_match_mismatch (resp=%s)", got, resp)
			}
			if stale := gjson.Get(resp, "result.structuredContent.stale_preview"); stale.Type != gjson.True {
				t.Errorf("stale_preview = %s (%v), want JSON boolean true", stale.Raw, stale.Type)
			}
			if text := gjson.Get(resp, "result.content.0.text").String(); !strings.Contains(text, "Nothing was written") {
				t.Errorf("error text missing 'Nothing was written': %q", text)
			}
			if strings.Contains(resp, "not-a-valid-secret-token") {
				t.Errorf("response leaked malformed string if_match token: %s", resp)
			}
		})
	}
	requireUnchanged(t, before, home)
}

func TestUpdateTargetValuesProjectScopeExactInt64AndNonNumericSetValues(t *testing.T) {
	home, proj, vars := editTree(t)
	h, _ := grantHost(t, home, grants.Folders{Writable: []string{proj}}, vars)
	projFile := filepath.Join(proj, ".sesame-street-reader", "cogload-preferences.toml")

	params := fmt.Sprintf(
		`{"name":"update_target_values","arguments":{"scope":"project","directory":%q,"set":{"max_sentence_length":9007199254740993,"paragraph_length.max":9223372036854775807}}}`,
		proj,
	)
	resp := h.call("tools/call", params, true)
	if gjson.Get(resp, "result.isError").Bool() {
		t.Fatalf("project exact int64 call failed: %s", resp)
	}
	if got := gjson.Get(resp, "result.structuredContent.targets.max_sentence_length.value").Raw; got != "9007199254740993" {
		t.Errorf("structuredContent max_sentence_length.value = %s, want 9007199254740993", got)
	}
	if got := gjson.Get(resp, "result.structuredContent.targets.paragraph_length.max.value").Raw; got != "9223372036854775807" {
		t.Errorf("structuredContent paragraph_length.max.value = %s, want 9223372036854775807", got)
	}
	textPayload := gjson.Get(resp, "result.content.0.text").String()
	if got := gjson.Get(textPayload, "targets.max_sentence_length.value").Raw; got != "9007199254740993" {
		t.Errorf("content[0].text max_sentence_length.value = %s, want 9007199254740993", got)
	}
	if got := gjson.Get(textPayload, "targets.paragraph_length.max.value").Raw; got != "9223372036854775807" {
		t.Errorf("content[0].text paragraph_length.max.value = %s, want 9223372036854775807", got)
	}
	tomlText := readFile(t, projFile)
	for _, want := range []string{"max_sentence_length = 9007199254740993", "max = 9223372036854775807"} {
		if !strings.Contains(tomlText, want) {
			t.Errorf("project TOML missing %q:\n%s", want, tomlText)
		}
	}

	before := snapshotTree(t, home)
	for _, rawVal := range []string{`"50"`, `true`, `[1]`, `{"a":1}`, `null`} {
		badParams := fmt.Sprintf(
			`{"name":"update_target_values","arguments":{"scope":"project","directory":%q,"set":{"mtld":%s}}}`,
			proj,
			rawVal,
		)
		badResp := h.call("tools/call", badParams, true)
		requireEditError(t, badResp, "must be a finite number", "Nothing was written", "Valid keys:")
	}
	requireUnchanged(t, before, home)
}

func TestUpdateTargetValuesCompensatingExponentExactInt64(t *testing.T) {
	vars := isolated(t)
	home := vars["HOME"]
	userFile := filepath.Join(home, "config", "sesame-street-reader", "cogload-preferences.toml")
	h := protocolHost(t, true, vars, nil)

	longNegExp := "9007199254740993" + strings.Repeat("0", 100000) + "e-100000"
	longPosExp := "0." + strings.Repeat("0", 100000) + "9223372036854775807e100019"
	params := fmt.Sprintf(
		`{"name":"update_target_values","arguments":{"scope":"user","set":{"max_sentence_length":%s,"paragraph_length.max":%s}}}`,
		longNegExp,
		longPosExp,
	)
	resp := h.call("tools/call", params, true)
	if gjson.Get(resp, "result.isError").Bool() {
		t.Fatalf("compensating-exponent exact int64 call failed: %s", resp)
	}
	if got := gjson.Get(resp, "result.structuredContent.targets.max_sentence_length.value").Raw; got != "9007199254740993" {
		t.Errorf("structuredContent max_sentence_length.value = %s, want 9007199254740993", got)
	}
	if got := gjson.Get(resp, "result.structuredContent.targets.paragraph_length.max.value").Raw; got != "9223372036854775807" {
		t.Errorf("structuredContent paragraph_length.max.value = %s, want 9223372036854775807", got)
	}
	textPayload := gjson.Get(resp, "result.content.0.text").String()
	if got := gjson.Get(textPayload, "targets.max_sentence_length.value").Raw; got != "9007199254740993" {
		t.Errorf("content[0].text max_sentence_length.value = %s, want 9007199254740993", got)
	}
	if got := gjson.Get(textPayload, "targets.paragraph_length.max.value").Raw; got != "9223372036854775807" {
		t.Errorf("content[0].text paragraph_length.max.value = %s, want 9223372036854775807", got)
	}
	tomlText := readFile(t, userFile)
	for _, want := range []string{"max_sentence_length = 9007199254740993", "max = 9223372036854775807"} {
		if !strings.Contains(tomlText, want) {
			t.Errorf("TOML missing %q:\n%s", want, tomlText)
		}
	}
}
