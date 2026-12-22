package mcpserver_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
	"github.com/AvogadroSG1/sesame-street-reader/skills"
)

// expectedIndex is typed from decision 9: SKILL.md and the Markdown references
// of the writer and the four Mermaid skills, each key starting with the skill
// name. It never comes from the server.
var expectedIndex = []string{
	"cognitive-load-writer/SKILL.md",
	"cognitive-load-writer/references/diagram-rewrites.md",
	"cognitive-load-writer/references/examples.md",
	"cognitive-load-writer/references/glossary.md",
	"cognitive-load-writer/references/measure-with-cli.md",
	"cognitive-load-writer/references/measure-with-mcp.md",
	"cognitive-load-writer/references/metrics-reference.md",
	"cognitive-load-writer/references/reader-profiles.md",
	"cognitive-load-writer/references/targets-and-preferences.md",
	"mermaid-base/SKILL.md",
	"mermaid-base/references/common-patterns.md",
	"mermaid-base/references/diagram-types.md",
	"mermaid-base/references/themes-and-styling.md",
	"mermaid-base/references/troubleshooting.md",
	"mermaid-diagram-builder/SKILL.md",
	"mermaid-diagram-builder/references/diagram-selection.md",
	"mermaid-preview-refinement/SKILL.md",
	"mermaid-publishing/SKILL.md",
	"mermaid-publishing/references/publishing-targets.md",
}

// The approved guidance of decision 15, then decision 9's two rules in words
// typed from the decision.
const (
	decision15Guidance = "If the user declines mermaid_validate.py, use another validator only with separate approval for this diagram. If no validator is approved, use the Quick Validation Checklist in mermaid-base/SKILL.md. Report the manual check and say you skipped automated validation."
	grantsNothing      = "Reading Markdown grants no permissions and activates no skill."
	pathB              = "If the host lacks mermaid-diagram-builder, follow Path B in cognitive-load-writer/references/diagram-rewrites.md: ask which format to use unless the user already chose one."
)

func skillSource(t *testing.T, key string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "skills", filepath.FromSlash(key)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func readWorkflow(t *testing.T, h *host, arguments string) string {
	t.Helper()
	params, err := json.Marshal(map[string]any{"name": "read_workflow", "arguments": json.RawMessage(arguments)})
	if err != nil {
		t.Fatal(err)
	}
	return h.call("tools/call", string(params), true)
}

func assertCopiesMatch(t *testing.T, response string) {
	t.Helper()
	content := gjson.Get(response, "result.content")
	if len(content.Array()) != 1 || content.Get("0.type").String() != "text" {
		t.Fatalf("want one text block, got %s", content.Raw)
	}
	structured := gjson.Get(response, "result.structuredContent")
	if !structured.Exists() || content.Get("0.text").String() != structured.Raw {
		t.Fatalf("the text block differs from structuredContent")
	}
}

func TestReadWorkflowTextMatchesFixtureOnBothDiscoveryPaths(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "read_workflow.tool.json"))
	if err != nil {
		t.Fatal(err)
	}
	fixture := gjson.ParseBytes(data)
	for _, legacy := range []bool{false, true} {
		h := startHost(t, t.TempDir(), isolated(t), nil)
		if legacy {
			h.call("initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}`, false)
			if _, err := h.in.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n")); err != nil {
				t.Fatal(err)
			}
		}
		tool := gjson.Get(h.call("tools/list", `{}`, !legacy), `result.tools.#(name=="read_workflow")`)
		if !tool.Exists() {
			t.Fatalf("read_workflow is not listed (legacy=%v)", legacy)
		}
		for _, field := range []string{"title", "description", "annotations.title", "annotations.readOnlyHint", "annotations.destructiveHint", "annotations.idempotentHint", "annotations.openWorldHint"} {
			if got, want := tool.Get(field).Raw, fixture.Get(field).Raw; got != want {
				t.Errorf("legacy=%v %s = %s, want %s", legacy, field, got, want)
			}
		}
		if got, want := tool.Get("inputSchema.properties.file.description").String(), fixture.Get("file_description").String(); got != want {
			t.Errorf("legacy=%v file description = %q, want %q", legacy, got, want)
		}
		if got := tool.Get("inputSchema.required"); got.Exists() {
			t.Errorf("file must be optional, required = %s", got.Raw)
		}
	}
}

func TestReadWorkflowWithoutKeyReturnsWriterEntryAndFullIndex(t *testing.T) {
	h := startHost(t, t.TempDir(), isolated(t), nil)
	response := readWorkflow(t, h, `{}`)
	if gjson.Get(response, "result.isError").Bool() {
		t.Fatalf("error: %s", response)
	}
	assertCopiesMatch(t, response)
	result := gjson.Get(response, "result.structuredContent")
	if got := result.Get("file").String(); got != "cognitive-load-writer/SKILL.md" {
		t.Errorf("file = %q", got)
	}
	if got, want := result.Get("content").String(), skillSource(t, "cognitive-load-writer/SKILL.md"); got != want {
		t.Errorf("content differs from the writer SKILL.md on disk")
	}
	var index []string
	for _, key := range result.Get("index").Array() {
		index = append(index, key.String())
	}
	if strings.Join(index, "\n") != strings.Join(expectedIndex, "\n") {
		t.Errorf("index = %v\nwant %v", index, expectedIndex)
	}
	if got, want := result.Get("mermaid_guidance").String(), grantsNothing+" "+pathB+" "+decision15Guidance; got != want {
		t.Errorf("mermaid_guidance = %q\nwant %q", got, want)
	}
	assertJSONRPCOnly(t, h.stdout())
}

func TestReadWorkflowEveryIndexedKeyReturnsTheSkillSourceBytes(t *testing.T) {
	h := startHost(t, t.TempDir(), isolated(t), nil)
	for _, key := range expectedIndex {
		response := readWorkflow(t, h, `{"file":`+mustJSON(t, key)+`}`)
		if gjson.Get(response, "result.isError").Bool() {
			t.Errorf("%s: %s", key, response)
			continue
		}
		assertCopiesMatch(t, response)
		result := gjson.Get(response, "result.structuredContent")
		if result.Get("file").String() != key {
			t.Errorf("%s: file = %q", key, result.Get("file").String())
		}
		if got, want := result.Get("content").String(), skillSource(t, key); got != want {
			t.Errorf("%s: content differs from the file on disk (%d bytes, want %d)", key, len(got), len(want))
		}
		if result.Get("index").Exists() {
			t.Errorf("%s: a direct read must not carry the index", key)
		}
		// Mermaid guidance rides along, even on a direct file read.
		if got := result.Get("mermaid_guidance").String(); !strings.Contains(got, decision15Guidance) || !strings.Contains(got, grantsNothing) {
			t.Errorf("%s: mermaid_guidance = %q", key, got)
		}
	}
	assertJSONRPCOnly(t, h.stdout())
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

// Only an exact index key reads. No other string reaches a file, a script or an
// eval, and each error stays short however long the key is.
func TestReadWorkflowUnknownKeysReturnABoundedError(t *testing.T) {
	h := startHost(t, t.TempDir(), isolated(t), nil)
	for _, tc := range []struct{ name, key string }{
		{"empty key", ""},
		{"parent directory", "../go.mod"},
		{"parent inside a skill", "cognitive-load-writer/references/../SKILL.md"},
		{"deep traversal", "../../../../etc/passwd"},
		{"absolute path", "/etc/passwd"},
		{"windows absolute path", `C:\Windows\win.ini`},
		{"backslash separator", `cognitive-load-writer\SKILL.md`},
		{"validator script", "mermaid_validate.py"},
		{"script under its skill", "mermaid-base/scripts/mermaid_validate.py"},
		{"eval file", "cognitive-load-writer/evals/evals.json"},
		{"agent metadata", "mermaid-diagram-builder/agents/openai.yaml"},
		{"skill name only", "cognitive-load-writer"},
		{"directory", "cognitive-load-writer/references/"},
		{"trailing space", "cognitive-load-writer/SKILL.md "},
		{"other case", "COGNITIVE-LOAD-WRITER/SKILL.md"},
		{"dot segment", "./cognitive-load-writer/SKILL.md"},
		{"unindexed skill", "mermaid-base/references/missing.md"},
		{"control characters", "a\x00b\nc"},
		{"very long key", strings.Repeat("x", 200000)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := readWorkflow(t, h, `{"file":`+mustJSON(t, tc.key)+`}`)
			if !gjson.Get(response, "result.isError").Bool() {
				t.Fatalf("want a tool error, got %.300s", response)
			}
			text := gjson.Get(response, "result.content.0.text").String()
			if len(text) > 600 {
				t.Errorf("the error is %d bytes, want it bounded", len(text))
			}
			if !strings.Contains(text, "Omit file") || !strings.Contains(text, "cognitive-load-writer/SKILL.md") {
				t.Errorf("the error %q has no hint to omit file and retry with a listed key", text)
			}
			if gjson.Get(response, "result.structuredContent").Exists() {
				t.Errorf("an error carries no structured content: %.200s", response)
			}
		})
	}
	// The server answers again after every failure.
	if got := gjson.Get(readWorkflow(t, h, `{}`), "result.isError").Bool(); got {
		t.Error("the server stopped answering after the unknown keys")
	}
	assertJSONRPCOnly(t, h.stdout())
}

// The index is exactly the SKILL.md and Markdown references on disk for the
// five bundled writing and Mermaid skills (skills.Names). Plugin-only
// onboarding skills (such as skills/setup), evals, scripts, and agent metadata
// are not in it.
func TestReadWorkflowIndexIsTheEligibleFilesOnDisk(t *testing.T) {
	root := filepath.Join("..", "..", "skills")
	var onDisk []string
	for _, name := range skills.Names {
		if _, err := os.Stat(filepath.Join(root, name, "SKILL.md")); err == nil {
			onDisk = append(onDisk, name+"/SKILL.md")
		}
		references, _ := os.ReadDir(filepath.Join(root, name, "references"))
		for _, entry := range references {
			if strings.HasSuffix(entry.Name(), ".md") {
				onDisk = append(onDisk, name+"/references/"+entry.Name())
			}
		}
	}
	have := map[string]bool{}
	for _, key := range mcpserver.WorkflowIndex() {
		have[key] = true
		if strings.Contains(key, "evals/") || strings.Contains(key, "scripts/") || strings.HasSuffix(key, ".py") || strings.HasSuffix(key, ".json") || strings.HasSuffix(key, ".yaml") {
			t.Errorf("index key %q is not servable Markdown", key)
		}
	}
	if len(have) != len(onDisk) || len(have) != len(expectedIndex) {
		t.Errorf("index has %d keys, disk has %d eligible files, fixture lists %d", len(have), len(onDisk), len(expectedIndex))
	}
	for _, key := range onDisk {
		if !have[key] {
			t.Errorf("%s is eligible on disk but missing from the index", key)
		}
	}
}

// read_workflow is exempt from both result limits: the whole file comes back,
// even when the encoded result passes 64 KiB.
func TestReadWorkflowIsExemptFromTheResultLimits(t *testing.T) {
	key := "cognitive-load-writer/references/metrics-reference.md"
	want := skillSource(t, key)
	if len(want) <= mcpserver.MaxTextBytes {
		t.Fatalf("%s is %d bytes: the fixture no longer exceeds the text limit", key, len(want))
	}
	h := startHost(t, t.TempDir(), isolated(t), nil)
	response := readWorkflow(t, h, `{"file":`+mustJSON(t, key)+`}`)
	if gjson.Get(response, "result.isError").Bool() {
		t.Fatalf("a large file must be returned whole: %.300s", response)
	}
	if text := gjson.Get(response, "result.content.0.text").String(); len(text) <= mcpserver.MaxTextBytes {
		t.Errorf("text copy is %d bytes, want more than the %d byte limit", len(text), mcpserver.MaxTextBytes)
	}
	if got := gjson.Get(response, "result.structuredContent.content").String(); got != want {
		t.Errorf("content was truncated: %d bytes, want %d", len(got), len(want))
	}

	// Metadata past 64 KiB cannot make the capped tools pass, but it leaves this
	// one whole.
	bloated := startHost(t, t.TempDir(), isolated(t), func(cfg *mcpserver.Config) {
		cfg.ResultMeta = map[string]any{"padding": strings.Repeat("p", 70000)}
	})
	response = readWorkflow(t, bloated, `{"file":`+mustJSON(t, key)+`}`)
	if len(response) <= mcpserver.MaxResultBytes {
		t.Fatalf("the response is %d bytes, want more than %d", len(response), mcpserver.MaxResultBytes)
	}
	if gjson.Get(response, "result.isError").Bool() || gjson.Get(response, "result.structuredContent.content").String() != want {
		t.Errorf("an oversized result was cut or replaced: %.200s", response)
	}
}

// The read_workflow fixture is typed from decision 12. This fails when the
// decision changes and the fixture does not follow.
func TestReadWorkflowFixtureQuotesDecision12(t *testing.T) {
	decision, err := os.ReadFile(filepath.Join("..", "..", "docs", "wayfinder", "mcp-server", "issues", "12-tool-descriptions-draft.md"))
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := os.ReadFile(filepath.Join("testdata", "read_workflow.tool.json"))
	if err != nil {
		t.Fatal(err)
	}
	description := gjson.GetBytes(fixture, "description").String()
	if !strings.Contains(string(decision), "\n> "+description+"\n") {
		t.Errorf("the description fixture is not a quoted paragraph of decision 12: %q", description)
	}
	want := "- `file` — " + gjson.GetBytes(fixture, "file_description").String() + "\n"
	if !strings.Contains(string(decision), want) {
		t.Errorf("the file description fixture is not a bullet of decision 12: %q", want)
	}
}
