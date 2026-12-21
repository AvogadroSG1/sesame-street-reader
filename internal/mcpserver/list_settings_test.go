package mcpserver_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
)

// The size-error recovery of decision 18 for a full list of Target Values or
// Vocabulary Sets, typed from the decision.
const listTooLargeHint = "Inspect the settings locally. Reduce the set count or shorten source paths as applicable."

func callTool(t *testing.T, h *host, modern bool, name string, arguments map[string]any) string {
	t.Helper()
	args, err := json.Marshal(map[string]any{"name": name, "arguments": arguments})
	if err != nil {
		t.Fatal(err)
	}
	return h.call("tools/call", string(args), modern)
}

func requireListed(t *testing.T, response string) {
	t.Helper()
	if gjson.Get(response, "result.isError").Bool() || !gjson.Get(response, "result.structuredContent").Exists() {
		t.Fatalf("want a listing, got %s", response)
	}
	requireWithinLimits(t, response)
	// The text copy is the structured result.
	if text := gjson.Get(response, "result.content.0.text").String(); text != gjson.Get(response, "result.structuredContent").Raw {
		t.Errorf("text copy %s differs from structured content %s", text, gjson.Get(response, "result.structuredContent").Raw)
	}
}

// Both discovery paths list both tools with the approved text, schemas and
// read-only annotations from fixtures typed from decision 12.
func TestListToolsMatchFixturesOnBothDiscoveryPaths(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			h := protocolHost(t, protocol.modern, isolated(t), nil)
			tools := h.call("tools/list", `{}`, protocol.modern)
			for _, tc := range []struct{ name, property string }{
				{"list_target_values", "path"},
				{"list_vocabulary_sets", "directory"},
			} {
				data, err := os.ReadFile(filepath.Join("testdata", tc.name+".tool.json"))
				if err != nil {
					t.Fatal(err)
				}
				fixture := gjson.ParseBytes(data)
				tool := gjson.Get(tools, `result.tools.#(name=="`+tc.name+`")`)
				if !tool.Exists() {
					t.Fatalf("%s is not listed: %.300s", tc.name, tools)
				}
				for _, field := range []string{"title", "description", "annotations.title", "annotations.readOnlyHint", "annotations.destructiveHint", "annotations.idempotentHint", "annotations.openWorldHint"} {
					if got, want := tool.Get(field).Raw, fixture.Get(field).Raw; got != want || got == "" {
						t.Errorf("%s %s = %s, want %s", tc.name, field, got, want)
					}
				}
				if !tool.Get("annotations.readOnlyHint").Bool() {
					t.Errorf("%s is not read-only", tc.name)
				}
				got := tool.Get("inputSchema.properties." + tc.property + ".description").String()
				if want := fixture.Get(tc.property + "_description").String(); got == "" || got != want {
					t.Errorf("%s %s description = %q, want %q", tc.name, tc.property, got, want)
				}
				if got := tool.Get("inputSchema.required").Raw; got != `["`+tc.property+`"]` {
					t.Errorf("%s required = %s", tc.name, got)
				}
				if got := len(tool.Get("inputSchema.properties").Map()); got != 1 {
					t.Errorf("%s takes %d properties, want only %s", tc.name, got, tc.property)
				}
				if !tool.Get("outputSchema").Exists() {
					t.Errorf("%s has no output schema", tc.name)
				}
			}
		})
	}
}

// The list-tool fixtures are typed from the decision documents. This fails when
// decision 12 changes and the fixtures do not follow.
func TestListFixturesQuoteTheDecisionDocuments(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "wayfinder", "mcp-server", "issues", "12-tool-descriptions-draft.md"))
	if err != nil {
		t.Fatal(err)
	}
	const limit = "The result limit is 64 KiB, including a text copy of at most 20 KiB."
	if !strings.Contains(string(data), "> "+limit+"\n") {
		t.Fatalf("decision 12 no longer states the result limit sentence")
	}
	for _, tc := range []struct{ name, property string }{
		{"list_target_values", "path"},
		{"list_vocabulary_sets", "directory"},
	} {
		_, section, found := strings.Cut(string(data), "### `"+tc.name+"`\n")
		if !found {
			t.Fatalf("decision 12 has no section for %s", tc.name)
		}
		section, _, _ = strings.Cut(section, "\n### ")
		var quote, bullet string
		for _, line := range strings.Split(section, "\n") {
			if text, ok := strings.CutPrefix(line, "> "); ok {
				quote = text
			}
			if text, ok := strings.CutPrefix(line, "- `"+tc.property+"` — "); ok {
				bullet = text
			}
		}
		fixture, err := os.ReadFile(filepath.Join("testdata", tc.name+".tool.json"))
		if err != nil {
			t.Fatal(err)
		}
		if got := gjson.GetBytes(fixture, "description").String(); quote == "" || got != quote+" "+limit {
			t.Errorf("%s fixture description = %q, decision 12 says %q plus the limit sentence", tc.name, got, quote)
		}
		if got := gjson.GetBytes(fixture, tc.property+"_description").String(); bullet == "" || got != bullet {
			t.Errorf("%s fixture %s description = %q, decision 12 says %q", tc.name, tc.property, got, bullet)
		}
	}
}

// project2 is project() plus a user preference and Vocabulary Sets in the
// project folders, as decision 13 describes.
//
//	home/config/sesame-street-reader/cogload-preferences.toml   user: list_as_prose = 5
//	home/proj/cogload-preferences.toml                          max 28, mean 20
//	home/proj/runbooks/.sesame-street-reader/...                mean 11
//	home/proj/.sesame-street-reader/vocabulary/team.toml        project set
func project2(t *testing.T) (home, proj, runbooks string, vars map[string]string) {
	t.Helper()
	home, runbooks, vars = project(t, map[string]string{
		"config/sesame-street-reader/cogload-preferences.toml": "[targets]\nlist_as_prose = 5.0\n",
		"proj/.sesame-street-reader/vocabulary/team.toml":      "immutable = [\"Order Service\"]\n",
	})
	return home, filepath.Join(home, "proj"), runbooks, vars
}

func TestListTargetValuesReturnsEffectiveValuesAndWinningSources(t *testing.T) {
	home, proj, runbooks, vars := project2(t)
	userFile := filepath.Join(home, "config", "sesame-street-reader", "cogload-preferences.toml")
	projFile := filepath.Join(proj, "cogload-preferences.toml")
	runbookFile := filepath.Join(runbooks, ".sesame-street-reader", "cogload-preferences.toml")
	for _, protocol := range protocols {
		for _, path := range []string{runbooks, filepath.Join(runbooks, "doc.md")} {
			t.Run(protocol.name+"/"+filepath.Base(path), func(t *testing.T) {
				h, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{home}}, vars)
				response := callTool(t, h, protocol.modern, "list_target_values", map[string]any{"path": path})
				requireListed(t, response)
				result := gjson.Get(response, "result.structuredContent")
				// Winning sources: the nearest file wins for a key it sets.
				for key, want := range map[string]struct {
					value  float64
					source string
					path   string
				}{
					"mean_sentence_length": {11, "project", runbookFile},
					"max_sentence_length":  {28, "project", projFile},
					"list_as_prose":        {5, "user", userFile},
				} {
					target := result.Get("targets." + key)
					if target.Get("value").Float() != want.value || target.Get("source").String() != want.source || target.Get("path").String() != want.path {
						t.Errorf("%s = %s, want %v from %s at %s", key, target.Raw, want.value, want.source, want.path)
					}
				}
				var files []string
				for _, file := range result.Get("files").Array() {
					files = append(files, file.Get("source").String()+" "+file.Get("path").String())
				}
				want := []string{"user " + userFile, "project " + projFile, "project " + runbookFile}
				if strings.Join(files, "\n") != strings.Join(want, "\n") {
					t.Errorf("files = %q, want %q", files, want)
				}
				if result.Get("boundary_notices").Exists() {
					t.Errorf("a wide grant reported boundary_notices: %s", result.Get("boundary_notices").Raw)
				}
			})
		}
	}
}

func TestListVocabularySetsReturnsActiveSets(t *testing.T) {
	home, proj, _, vars := project2(t)
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			h, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{home}}, vars)
			// The nearest match is the project's set, found from a folder below it.
			response := callTool(t, h, protocol.modern, "list_vocabulary_sets", map[string]any{"directory": filepath.Join(proj, "runbooks")})
			requireListed(t, response)
			result := gjson.Get(response, "result.structuredContent")
			team := result.Get(`sets.#(name=="team")`)
			if team.Get("source").String() != "repo" || team.Get("immutable").Int() != 1 || team.Get("path").String() != filepath.Join(proj, ".sesame-street-reader", "vocabulary", "team.toml") {
				t.Errorf("team set = %s", team.Raw)
			}
			if !result.Get(`sets.#(source=="built-in")`).Exists() {
				t.Errorf("the built-in sets are missing: %s", result.Get("sets").Raw)
			}
			if result.Get("boundary_notices").Exists() {
				t.Errorf("a set found below the grant's folder reported boundary_notices: %s", result.Get("boundary_notices").Raw)
			}
		})
	}
}

// A grant on the runbooks folder ends both searches there and the results say
// so. A grant above the match reports nothing.
func TestListToolsReportShortenedSearchesOnlyWhenAGrantShortenedThem(t *testing.T) {
	home, _, runbooks, vars := project2(t)
	narrow, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{runbooks}}, vars)
	wide, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{home}}, vars)

	response := callTool(t, narrow, true, "list_target_values", map[string]any{"path": runbooks})
	requireListed(t, response)
	targets := gjson.Get(response, "result.structuredContent")
	if got := targets.Get("targets.mean_sentence_length.value").Float(); got != 11 {
		t.Errorf("mean_sentence_length = %v, want the local 11", got)
	}
	if targets.Get("targets.max_sentence_length").Exists() {
		t.Errorf("the parent folder's target applied through a narrow grant: %s", targets.Get("targets").Raw)
	}
	notice := targets.Get("boundary_notices.preferences").String()
	if !strings.Contains(notice, runbooks) || !strings.Contains(notice, "CLI may search farther") {
		t.Errorf("boundary_notices.preferences = %q, want the stopping folder %s and the CLI caveat", notice, runbooks)
	}
	if targets.Get("boundary_notices.vocabulary").Exists() {
		t.Errorf("list_target_values reported a vocabulary notice: %s", targets.Get("boundary_notices").Raw)
	}

	response = callTool(t, narrow, true, "list_vocabulary_sets", map[string]any{"directory": runbooks})
	requireListed(t, response)
	sets := gjson.Get(response, "result.structuredContent")
	notice = sets.Get("boundary_notices.vocabulary").String()
	if !strings.Contains(notice, runbooks) || !strings.Contains(notice, "CLI may search farther") {
		t.Errorf("boundary_notices.vocabulary = %q, want the stopping folder %s and the CLI caveat", notice, runbooks)
	}
	if sets.Get(`sets.#(name=="team")`).Exists() || sets.Get("boundary_notices.preferences").Exists() {
		t.Errorf("a narrow grant reached the parent's set or reported a preferences notice: %s", sets.Raw)
	}

	// A grant on the home folder holds the whole search: the Project Config search
	// ends at the home folder by its own rules and the set is found below it.
	for _, call := range []struct {
		name string
		args map[string]any
	}{
		{"list_target_values", map[string]any{"path": runbooks}},
		{"list_vocabulary_sets", map[string]any{"directory": runbooks}},
	} {
		response := callTool(t, wide, true, call.name, call.args)
		requireListed(t, response)
		if gjson.Get(response, "result.structuredContent.boundary_notices").Exists() {
			t.Errorf("%s through a wide grant reported boundary_notices: %s", call.name, response)
		}
	}
}

// Inputs outside the grants are errors with the recovery wording of decision 14
// and no data, and the legacy and modern paths agree.
func TestListToolsRejectInputsOutsideTheGrants(t *testing.T) {
	root := t.TempDir()
	start := filepath.Join(root, "start")
	docs := filepath.Join(root, "repo", "docs")
	for _, dir := range []string{start, docs, filepath.Join(root, "repo-copy"), filepath.Join(root, "secret")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeDoc(t, docs, "guide.md", "One two three.\n")
	writeDoc(t, filepath.Join(root, "secret"), "outside.md", "x\n")
	links := runtime.GOOS != "windows"
	if links {
		for name, target := range map[string]string{
			filepath.Join(docs, "escape.md"):   filepath.Join("..", "..", "secret", "outside.md"),
			filepath.Join(docs, "absolute.md"): filepath.Join(root, "secret", "outside.md"),
			filepath.Join(docs, "dir-escape"):  filepath.Join("..", "..", "secret"),
			filepath.Join(docs, "inside.md"):   "guide.md",
		} {
			if err := os.Symlink(target, name); err != nil {
				t.Fatal(err)
			}
		}
	}
	folders := grants.Folders{ReadOnly: []string{docs}}
	sep := string(filepath.Separator)
	for _, tc := range []struct {
		name  string
		input string
		deny  bool
		link  bool
	}{
		{"inside the grant", filepath.Join(docs, "guide.md"), false, false},
		{"the grant itself", docs, false, false},
		{"outside every grant", filepath.Join(root, "secret"), true, false},
		{"sibling that shares a prefix", filepath.Join(root, "repo-copy"), true, false},
		{"explicit grants replace the startup directory", start, true, false},
		{"dot segments that leave the grant", docs + sep + ".." + sep + ".." + sep + "secret", true, false},
		{"dot segments that stay inside the grant", docs + sep + ".." + sep + "docs", false, false},
		{"relative path from the startup directory", filepath.Join("..", "secret"), true, false},
		{"link out of the grant", filepath.Join(docs, "escape.md"), true, true},
		{"absolute link out of the grant", filepath.Join(docs, "absolute.md"), true, true},
		{"link to a directory out of the grant", filepath.Join(docs, "dir-escape"), true, true},
		{"relative link that stays inside", filepath.Join(docs, "inside.md"), false, true},
	} {
		for _, tool := range []struct {
			name, property, recovery string
			filesOK                  bool
		}{
			{"list_target_values", "path", "Pass a path inside a folder the server may read.", true},
			{"list_vocabulary_sets", "directory", "Pass a directory inside a folder the server may read.", false},
		} {
			t.Run(tool.name+"/"+tc.name, func(t *testing.T) {
				if tc.link && !links {
					t.Skip("symbolic links need privileges on Windows")
				}
				h, _ := grantHost(t, start, folders, isolated(t))
				response := callTool(t, h, true, tool.name, map[string]any{tool.property: tc.input})
				isFile := strings.HasSuffix(tc.input, ".md")
				switch {
				case tc.deny:
					requireDenied(t, response, "outside the folder this server may read.", tool.recovery, docs)
					requireWithinLimits(t, response)
				case isFile && !tool.filesOK:
					// A file is not a directory: an error, but not a denial.
					if !gjson.Get(response, "result.isError").Bool() || strings.Contains(response, "outside the folder") {
						t.Errorf("want a not-a-directory error, got %s", response)
					}
				default:
					requireListed(t, response)
				}
			})
		}
	}
}

func TestListToolsRejectBadInputsWithRecoveryHints(t *testing.T) {
	home, _, runbooks, vars := project2(t)
	h, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{home}}, vars)
	for _, tc := range []struct {
		tool  string
		args  map[string]any
		wants []string
	}{
		{"list_target_values", map[string]any{"path": ""}, []string{"path is empty.", "Pass the file or directory"}},
		{"list_target_values", map[string]any{"path": filepath.Join(runbooks, "missing.md")}, []string{"path not found", "call list_target_values again."}},
		{"list_vocabulary_sets", map[string]any{"directory": ""}, []string{"directory is empty.", "Pass the folder where the Document lives"}},
		{"list_vocabulary_sets", map[string]any{"directory": filepath.Join(runbooks, "missing")}, []string{"directory not found", "call list_vocabulary_sets again."}},
		{"list_vocabulary_sets", map[string]any{"directory": filepath.Join(runbooks, "doc.md")}, []string{"not a directory", "not a file"}},
	} {
		response := callTool(t, h, true, tc.tool, tc.args)
		requireDenied(t, response, tc.wants...)
		if strings.Contains(gjson.Get(response, "result.content.0.text").String(), "omit directory") {
			t.Errorf("%s advised omitting a required directory: %s", tc.tool, response)
		}
	}
	// The schema refuses a missing required argument and an extra one before the
	// handler runs. Neither is a listing.
	for _, args := range []map[string]any{{}, {"path": runbooks, "directory": runbooks}} {
		response := callTool(t, h, true, "list_target_values", args)
		if gjson.Get(response, "result.structuredContent").Exists() {
			t.Errorf("arguments %v were accepted: %.200s", args, response)
		}
		if !gjson.Get(response, "error").Exists() && !gjson.Get(response, "result.isError").Bool() {
			t.Errorf("arguments %v were neither a protocol error nor a tool error: %.200s", args, response)
		}
	}
}

// ---- result limits, measured from the raw bytes a host receives ----

// listProject is a folder of Vocabulary Sets: count sets with names of width
// bytes, the last one padded by pad bytes, and a set of nine or ten Identifiers
// that moves the encoded size by one byte.
func writeSets(t *testing.T, dir string, count, width, pad, extra int) {
	t.Helper()
	sets := filepath.Join(dir, ".sesame-street-reader", "vocabulary")
	if err := os.RemoveAll(filepath.Join(dir, ".sesame-street-reader")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(sets, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("set%04d", i)
		name += strings.Repeat("n", width-len(name))
		// The pad spreads over the last sets, at most 100 bytes each, so no
		// file name grows too long whatever the gap is on this OS.
		if share := pad - 100*(count-1-i); share > 0 {
			name += strings.Repeat("p", min(share, 100))
		}
		writeDoc(t, sets, name+".toml", fmt.Sprintf("immutable = [\"term%d\"]\n", i))
	}
	idents := make([]string, 9+extra)
	for i := range idents {
		idents[i] = fmt.Sprintf("%q", fmt.Sprintf("ident%d", i))
	}
	writeDoc(t, sets, "zz-identifiers.toml", "identifiers = ["+strings.Join(idents, ",")+"]\n")
}

// Text limit for list_vocabulary_sets: one byte below, at and one byte above
// 20,480 bytes. The base case with a few sets is far below every limit.
func TestListVocabularySetsTextLimitAtJustUnderAndJustOver(t *testing.T) {
	for _, protocol := range protocols {
		t.Run(protocol.name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "proj")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			h, _ := grantHost(t, root, grants.Folders{ReadOnly: []string{root}}, isolated(t))
			measure := func(count, pad, extra int) (result, text int, line string) {
				writeSets(t, dir, count, 40, pad, extra)
				line = callTool(t, h, protocol.modern, "list_vocabulary_sets", map[string]any{"directory": dir})
				result, text = rawSizes(line)
				return result, text, line
			}
			// Base case: three sets, far below both limits on every OS.
			result, text, line := measure(3, 0, 0)
			requireListed(t, line)
			if result > resultLimit/4 || text > textLimit/4 {
				t.Fatalf("base case is %d result bytes and %d text bytes, not well under the limits", result, text)
			}
			// The most sets that stay below the limit leave a gap of less than one set.
			count := 10
			for ; count < 200; count++ {
				_, next, line := measure(count+1, 0, 0)
				if gjson.Get(line, "result.isError").Bool() || next > textLimit-1 {
					break
				}
			}
			_, base, _ := measure(count, 0, 0)
			// The gap is under one set, whose size depends on the OS path length.
			if gap := textLimit - 1 - base; gap < 0 || gap > 200*(count-1) {
				t.Fatalf("%d sets give %d text bytes: the gap %d to the limit is too wide for a name pad", count, base, gap)
			}
			at := func(total int) (pad, extra int) { return (total - base) / 2, (total - base) % 2 }
			for _, tc := range []struct {
				name     string
				total    int
				wantFits bool
			}{
				{"one byte below the limit", textLimit - 1, true},
				{"at the limit", textLimit, true},
				{"one byte above the limit", textLimit + 1, false},
			} {
				pad, extra := at(tc.total)
				_, text, line := measure(count, pad, extra)
				requireWithinLimits(t, line)
				if tc.wantFits {
					requireListed(t, line)
					if text != tc.total {
						t.Errorf("%s: text bytes = %d, want exactly %d", tc.name, text, tc.total)
					}
					if got := gjson.Get(line, "result.structuredContent.sets.#").Int(); got != int64(count+2) { // plus the built-in and identifiers sets
						t.Errorf("%s: %d sets listed, want %d", tc.name, got, count+2)
					}
					continue
				}
				requireDenied(t, line, "the Vocabulary Sets are too large to return within the result limit.", listTooLargeHint)
			}
		})
	}
}

// Result limit for both tools through test-only metadata that raises the wire
// bytes without touching the text: the 65,536 byte limit is crossed alone.
func TestListToolsResultLimitAtJustUnderAndJustOver(t *testing.T) {
	home, proj, runbooks, vars := project2(t)
	_ = proj
	for _, protocol := range protocols {
		for _, tc := range []struct {
			tool string
			args map[string]any
		}{
			{"list_target_values", map[string]any{"path": runbooks}},
			{"list_vocabulary_sets", map[string]any{"directory": runbooks}},
		} {
			t.Run(protocol.name+"/"+tc.tool, func(t *testing.T) {
				call := func(pad int) string {
					h := startHost(t, home, vars, func(cfg *mcpserver.Config) {
						set, err := grants.New(home, grants.Folders{ReadOnly: []string{home}})
						if err != nil {
							t.Fatal(err)
						}
						t.Cleanup(set.Close)
						cfg.Grants = set
						cfg.ResultMeta = map[string]any{"padding": strings.Repeat("m", pad)}
					})
					if protocol.modern {
						h.call("server/discover", `{}`, true)
					} else {
						h.call("initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}`, false)
						if _, err := h.in.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n")); err != nil {
							t.Fatal(err)
						}
					}
					return callTool(t, h, protocol.modern, tc.tool, tc.args)
				}
				pad := tune(resultLimit-1, func(pad int) int {
					result, text := rawSizes(call(pad))
					if text > textLimit/4 {
						t.Fatalf("the text copy is %d bytes, so the text limit is not what is tested", text)
					}
					return result
				})
				for _, delta := range []int{0, 1, 2} {
					line := call(pad + delta)
					requireWithinLimits(t, line)
					result, _ := rawSizes(line)
					if delta < 2 {
						requireListed(t, line)
						if result != resultLimit-1+delta {
							t.Errorf("delta %d: result bytes = %d, want exactly %d", delta, result, resultLimit-1+delta)
						}
						continue
					}
					// 65,537 bytes do not fit: a short error and no cut JSON.
					requireDenied(t, line, "too large to return within the result limit.", listTooLargeHint)
				}
			})
		}
	}
}

// Target Values whose sources are long paths cannot fit the text limit. The
// list is not cut: the call is the size error. Paths this long need a tree the
// OS may refuse, so the test skips where it cannot build one. The exact byte
// boundary is tested on the result builder.
func TestListTargetValuesThatCannotFitIsASizeError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the path limit of Windows is too short for a list of this size; the builder test covers the boundary")
	}
	vars := isolated(t)
	home := vars["HOME"]
	dir := home
	for i := 0; i < 12; i++ {
		dir = filepath.Join(dir, strings.Repeat(string(rune('a'+i)), 200))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Skipf("the OS refuses a path of %d bytes: %v", len(dir), err)
		}
		var keys strings.Builder
		keys.WriteString("[targets]\n")
		for _, key := range []string{"mean_sentence_length", "flesch_kincaid_grade", "max_sentence_length", "mtld", "nominalization_density", "mean_t_unit_length", "clauses_per_t_unit", "requirement_action_density", "list_as_prose", "prose_comparison", "diagrammable_prose"} {
			fmt.Fprintf(&keys, "%s = %d\n", key, i+1)
		}
		writeDoc(t, dir, "cogload-preferences.toml", keys.String())
	}
	writeDoc(t, dir, "doc.md", "x\n")
	h, _ := grantHost(t, home, grants.Folders{ReadOnly: []string{home}}, vars)
	response := callTool(t, h, true, "list_target_values", map[string]any{"path": dir})
	requireWithinLimits(t, response)
	requireDenied(t, response, "the Target Values are too large to return within the result limit.", listTooLargeHint)
	if strings.Contains(gjson.Get(response, "result.content.0.text").String(), strings.Repeat("a", 200)) {
		t.Errorf("the size error echoes the oversized paths")
	}
}
