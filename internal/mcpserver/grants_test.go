package mcpserver_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

// setupProbe records every attempt to start the Sidecar. A rejected call must
// leave it at zero: the Sidecar is the first setup a measurement does. The
// control cases prove the probe sees a real measurement.
type setupProbe struct{ starts atomic.Int32 }

func (p *setupProbe) connect(context.Context, sidecar.Config) (syntaxsidecar.Client, error) {
	p.starts.Add(1)
	return nil, os.ErrNotExist
}

// grantHost starts a server whose Folder Grants are folders, launched from dir.
func grantHost(t *testing.T, dir string, folders grants.Folders, vars map[string]string) (*host, *setupProbe) {
	t.Helper()
	set, err := grants.New(dir, folders)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.Close)
	probe := &setupProbe{}
	h := startHost(t, dir, vars, func(cfg *mcpserver.Config) {
		cfg.Grants = set
		cfg.Connect = probe.connect
	})
	h.call("server/discover", `{}`, true)
	return h, probe
}

func callMeasureWith(t *testing.T, h *host, arguments map[string]any) string {
	t.Helper()
	args, err := json.Marshal(map[string]any{"name": "measure_document", "arguments": arguments})
	if err != nil {
		t.Fatal(err)
	}
	return h.call("tools/call", string(args), true)
}

func requireDenied(t *testing.T, response string, wants ...string) {
	t.Helper()
	text := gjson.Get(response, "result.content.0.text").String()
	if !gjson.Get(response, "result.isError").Bool() {
		t.Fatalf("want an error result, got %s", response)
	}
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("error text %q does not contain %q", text, want)
		}
	}
	if gjson.Get(response, "result.structuredContent").Exists() {
		t.Errorf("an error result carries structuredContent: %s", response)
	}
}

func requireMeasured(t *testing.T, response string) {
	t.Helper()
	if gjson.Get(response, "result.isError").Bool() || !gjson.Get(response, "result.structuredContent.document").Exists() {
		t.Fatalf("want a measurement, got %s", response)
	}
}

// Decision 14: explicit grants replace the default, the most specific grant
// wins, and escapes, links and outside paths fail before any setup.
func TestFolderGrantsRejectBeforeSetup(t *testing.T) {
	root := t.TempDir()
	start := filepath.Join(root, "start")
	repo := filepath.Join(root, "repo")
	docs := filepath.Join(repo, "docs")
	team := filepath.Join(root, "Team Docs")
	for _, dir := range []string{start, docs, filepath.Join(repo, "app"), team, filepath.Join(root, "repo-copy")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeDoc(t, start, "start.md", "One two three.\n")
	writeDoc(t, docs, "guide.md", "One two three.\n")
	writeDoc(t, filepath.Join(repo, "app"), "app.md", "One two three.\n")
	writeDoc(t, team, "plan.md", "One two three.\n")
	writeDoc(t, filepath.Join(root, "repo-copy"), "guide.md", "One two three.\n")
	writeDoc(t, root, "outside.md", "secret words here.\n")
	links := runtime.GOOS != "windows"
	if links {
		for name, target := range map[string]string{
			filepath.Join(docs, "escape.md"):   filepath.Join("..", "..", "outside.md"),
			filepath.Join(docs, "absolute.md"): filepath.Join(root, "outside.md"),
			filepath.Join(docs, "inside.md"):   "guide.md",
			filepath.Join(docs, "into-app.md"): filepath.Join("..", "app", "app.md"),
		} {
			if err := os.Symlink(target, name); err != nil {
				t.Fatal(err)
			}
		}
	}
	folders := grants.Folders{Writable: []string{repo}, ReadOnly: []string{docs, team}}

	const recovery = "Pass a path inside a folder the server may read, or pass the Markdown as text."
	for _, tc := range []struct {
		name string
		path string
		deny bool
	}{
		{"path inside the nested read-only grant", filepath.Join(docs, "guide.md"), false},
		{"relative path from the startup directory is outside every grant", filepath.Join("..", "outside.md"), true},
		{"path in the writable grant", filepath.Join(repo, "app", "app.md"), false},
		{"path in a grant with a space", filepath.Join(team, "plan.md"), false},
		{"explicit grants replace the startup directory", filepath.Join(start, "start.md"), true},
		{"relative path to the startup directory", "start.md", true},
		{"path outside every grant", filepath.Join(root, "outside.md"), true},
		{"sibling that shares a prefix", filepath.Join(root, "repo-copy", "guide.md"), true},
		{"dot segments that leave the grant", filepath.Join(docs, "..", "..", "outside.md"), true},
		{"dot segments that stay inside a grant", filepath.Join(docs, "..", "app", "app.md"), false},
		{"link that leaves the grant", filepath.Join(docs, "escape.md"), true},
		{"absolute link out of the grant", filepath.Join(docs, "absolute.md"), true},
		{"relative link that stays inside", filepath.Join(docs, "inside.md"), false},
		{"link into another folder of the same grant tree", filepath.Join(docs, "into-app.md"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if strings.Contains(tc.name, "link") && !links {
				t.Skip("symbolic links need privileges on Windows")
			}
			h, probe := grantHost(t, start, folders, isolated(t))
			response := callMeasureWith(t, h, map[string]any{"path": tc.path})
			if !tc.deny {
				requireMeasured(t, response)
				if probe.starts.Load() == 0 {
					t.Error("the setup probe saw no Sidecar start for an allowed call, so it proves nothing")
				}
				return
			}
			requireDenied(t, response, "path is outside the folder this server may read.", recovery, docs)
			if got := probe.starts.Load(); got != 0 {
				t.Errorf("a rejected call started the Sidecar %d times", got)
			}
			if strings.Contains(response, "secret words") {
				t.Errorf("the outside file was read: %s", response)
			}
			assertJSONRPCOnly(t, h.stdout())
		})
	}
}

func TestDefaultGrantReadsOnlyUnderTheStartupDirectory(t *testing.T) {
	root := t.TempDir()
	start := filepath.Join(root, "start")
	if err := os.MkdirAll(filepath.Join(start, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeDoc(t, filepath.Join(start, "sub"), "in.md", "One two three.\n")
	writeDoc(t, root, "out.md", "One two three.\n")
	h, probe := grantHost(t, start, grants.Folders{}, isolated(t))
	requireMeasured(t, callMeasureWith(t, h, map[string]any{"path": filepath.Join("sub", "in.md")}))
	requireDenied(t, callMeasureWith(t, h, map[string]any{"path": filepath.Join(root, "out.md")}), "outside the folder this server may read")
	if got := probe.starts.Load(); got != 1 {
		t.Errorf("Sidecar starts = %d, want 1 for the one allowed call", got)
	}
}

// An empty folder group adds no paths: the launch behaves like a bare `mcp`.
func TestEmptyGroupsGrantTheStartupDirectory(t *testing.T) {
	folders, _, err := grants.ParseArgs([]string{"--read-only", "--writable"})
	if err != nil {
		t.Fatal(err)
	}
	start := t.TempDir()
	writeDoc(t, start, "doc.md", "One two three.\n")
	h, _ := grantHost(t, start, folders, isolated(t))
	requireMeasured(t, callMeasureWith(t, h, map[string]any{"path": "doc.md"}))
}

func TestInputRulesRejectBeforeSetup(t *testing.T) {
	start := t.TempDir()
	if err := os.MkdirAll(filepath.Join(start, "project"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeDoc(t, start, "doc.md", "One two three.\n")
	outside := t.TempDir()
	for _, tc := range []struct {
		name string
		args map[string]any
		want []string
	}{
		{"neither path nor text", map[string]any{}, []string{"neither path nor text was given.", "Pass exactly one of path or text."}},
		{"both path and text", map[string]any{"path": "doc.md", "text": "One two."}, []string{"both path and text were given.", "Pass exactly one of path or text."}},
		{"directory with path", map[string]any{"path": "doc.md", "directory": "project"}, []string{"directory cannot be used with path.", "Only inline text takes directory."}},
		{"directory alone", map[string]any{"directory": "project"}, []string{"neither path nor text was given."}},
		{"empty directory", map[string]any{"text": "One two.", "directory": ""}, []string{"directory is empty."}},
		{"directory outside every grant", map[string]any{"text": "One two.", "directory": outside}, []string{"directory is outside the folder this server may read.", "Pass a directory inside a folder the server may read, or omit directory."}},
		{"directory escape", map[string]any{"text": "One two.", "directory": ".."}, []string{"directory is outside the folder this server may read."}},
		{"directory that is a file", map[string]any{"text": "One two.", "directory": "doc.md"}, []string{"not a directory: doc.md."}},
		{"directory that is missing", map[string]any{"text": "One two.", "directory": "absent"}, []string{"directory not found: absent."}},
		{"text with a NUL byte", map[string]any{"text": "One\x00two."}, []string{"the text is not UTF-8 text.", "without NUL bytes"}},
		{"text over 1 MiB", map[string]any{"text": strings.Repeat("a", 1<<20+1)}, []string{"the Document is larger than 1 MiB.", "Measure a smaller excerpt of the Document."}},
		{"multibyte text over 1 MiB in bytes", map[string]any{"text": strings.Repeat("é", 1<<19+1)}, []string{"the Document is larger than 1 MiB."}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, probe := grantHost(t, start, grants.Folders{}, isolated(t))
			requireDenied(t, callMeasureWith(t, h, tc.args), tc.want...)
			if got := probe.starts.Load(); got != 0 {
				t.Errorf("a rejected call started the Sidecar %d times", got)
			}
			assertJSONRPCOnly(t, h.stdout())
		})
	}
}

// Both inputs share one limit: 1 MiB (1,048,576 bytes) is accepted, one byte
// more is not, NUL bytes and invalid UTF-8 are not, and none of the refusals
// starts the Sidecar.
func TestDocumentLimitsApplyToPathAndText(t *testing.T) {
	start := t.TempDir()
	line := "One two three. "
	atLimit := strings.Repeat(line, (1<<20)/len(line)) + strings.Repeat(" ", (1<<20)%len(line))
	if len(atLimit) != 1<<20 {
		t.Fatalf("fixture is %d bytes", len(atLimit))
	}
	multibyte := strings.Repeat("é", 1<<19) // 2 bytes each: exactly 1 MiB
	writeDoc(t, start, "limit.md", atLimit)
	writeDoc(t, start, "over.md", atLimit+"x")
	writeDoc(t, start, "multibyte.md", multibyte)
	writeDoc(t, start, "nul.md", "One\x00two.\n")
	writeDoc(t, start, "latin1.md", "caf\xe9 au lait.\n")

	for _, tc := range []struct {
		name string
		args map[string]any
		want string // empty means measured
		// summaryTooLarge marks a Document the limits accept and measure, whose
		// one enormous sentence makes the Document metrics themselves exceed the
		// result limits (decision 18: a summary that cannot fit is a size error).
		summaryTooLarge bool
	}{
		{"path of exactly 1 MiB", map[string]any{"path": "limit.md"}, "", false},
		{"text of exactly 1 MiB", map[string]any{"text": atLimit}, "", false},
		{"multibyte path of exactly 1 MiB", map[string]any{"path": "multibyte.md"}, "", true},
		{"multibyte text of exactly 1 MiB", map[string]any{"text": multibyte}, "", true},
		{"path one byte over", map[string]any{"path": "over.md"}, "larger than 1 MiB", false},
		{"text one byte over", map[string]any{"text": atLimit + "x"}, "larger than 1 MiB", false},
		{"path with a NUL byte", map[string]any{"path": "nul.md"}, "not UTF-8 text", false},
		{"text with a decoded NUL", map[string]any{"text": "One\u0000two."}, "not UTF-8 text", false},
		{"path that is not UTF-8", map[string]any{"path": "latin1.md"}, "not UTF-8 text", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, probe := grantHost(t, start, grants.Folders{}, isolated(t))
			response := callMeasureWith(t, h, tc.args)
			if tc.want == "" {
				if tc.summaryTooLarge {
					requireDenied(t, response, "the Document summary is too large", "smaller excerpt")
				} else {
					requireMeasured(t, response)
				}
				if probe.starts.Load() == 0 {
					t.Error("the setup probe saw no Sidecar start for an accepted call")
				}
				return
			}
			requireDenied(t, response, tc.want)
			if got := probe.starts.Load(); got != 0 {
				t.Errorf("a rejected call started the Sidecar %d times", got)
			}
		})
	}
}

func TestToolInputSchemaOffersPathTextAndDirectory(t *testing.T) {
	h, _ := grantHost(t, t.TempDir(), grants.Folders{}, isolated(t))
	tool := gjson.Get(h.call("tools/list", `{}`, true), `result.tools.#(name=="measure_document")`)
	for _, name := range []string{"path", "text", "directory"} {
		if got := tool.Get("inputSchema.properties." + name + ".type").String(); got != "string" {
			t.Errorf("%s type = %q, want string", name, got)
		}
	}
	if required := tool.Get("inputSchema.required"); required.Exists() && len(required.Array()) > 0 {
		t.Errorf("required = %s, want none: exactly one of path or text is checked by the tool", required.Raw)
	}
	if got := tool.Get("outputSchema.properties.boundary_notices.properties.preferences.type").String(); got != "string" {
		t.Errorf("the output schema has no boundary_notices.preferences string: %s", tool.Get("outputSchema").Raw)
	}
}

func TestWritableAnywhereReadsAndDiscoversWithoutBoundaryNotices(t *testing.T) {
	start := t.TempDir()
	outside := t.TempDir()
	child := filepath.Join(outside, "parent", "child")
	writeTree(t, outside, map[string]string{
		"parent/.git/HEAD": "ref: refs/heads/main\n",
		"parent/.sesame-street-reader/cogload-preferences.toml": "[targets]\nmtld = 44.0\n",
		"parent/child/doc.md":    "# Heading\n\nOne short sentence. Two short sentences.\n",
		"parent/child/over.md":   strings.Repeat("a", (1<<20)+1),
		"parent/child/nul.md":    "One\x00two.\n",
		"parent/child/latin1.md": "caf\xe9.\n",
	})
	h, probe := grantHost(t, start, grants.Folders{WritableAnywhere: true}, isolated(t))

	// Limits are still enforced before setup.
	for name, tc := range map[string]struct {
		path string
		want string
	}{
		"over 1 MiB":    {filepath.Join(child, "over.md"), "larger than 1 MiB"},
		"NUL byte":      {filepath.Join(child, "nul.md"), "not UTF-8 text"},
		"invalid UTF-8": {filepath.Join(child, "latin1.md"), "not UTF-8 text"},
		"directory":     {child, "regular file"},
	} {
		t.Run(name, func(t *testing.T) {
			before := probe.starts.Load()
			requireDenied(t, callMeasureWith(t, h, map[string]any{"path": tc.path}), tc.want)
			if probe.starts.Load() != before {
				t.Errorf("rejected call %s started the Sidecar", name)
			}
		})
	}

	docPath := filepath.Join(child, "doc.md")
	resp := callMeasureWith(t, h, map[string]any{"path": docPath})
	requireMeasured(t, resp)
	if gjson.Get(resp, "result.structuredContent.boundary_notices").Exists() {
		t.Errorf("anywhere mode emitted boundary_notices: %s", resp)
	}
	if got := gjson.Get(resp, "result.structuredContent.document.targets.mtld.target").Float(); got != 44.0 {
		t.Errorf("mtld target = %v, want 44 from ancestor outside startDir", got)
	}

	secResp := callTool(t, h, true, "measure_sections", map[string]any{"path": docPath, "sections": []any{0}})
	if gjson.Get(secResp, "result.isError").Bool() || !gjson.Get(secResp, "result.structuredContent.sections").Exists() {
		t.Fatalf("measure_sections failed: %s", secResp)
	}
	if gjson.Get(secResp, "result.structuredContent.boundary_notices").Exists() {
		t.Errorf("measure_sections emitted boundary_notices: %s", secResp)
	}

	tvResp := callTool(t, h, true, "list_target_values", map[string]any{"path": child})
	if gjson.Get(tvResp, "result.isError").Bool() || gjson.Get(tvResp, "result.structuredContent.boundary_notices").Exists() {
		t.Fatalf("list_target_values unexpected response: %s", tvResp)
	}
	if got := gjson.Get(tvResp, "result.structuredContent.targets.mtld.value").Float(); got != 44.0 {
		t.Errorf("list_target_values mtld = %v, want 44", got)
	}
	vsResp := callTool(t, h, true, "list_vocabulary_sets", map[string]any{"directory": child})
	if gjson.Get(vsResp, "result.isError").Bool() || gjson.Get(vsResp, "result.structuredContent.boundary_notices").Exists() {
		t.Fatalf("list_vocabulary_sets unexpected response: %s", vsResp)
	}
}
