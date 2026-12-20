package mcpserver_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
)

const extensionID = "io.modelcontextprotocol/skills"

// nativeFiles is typed from decisions 8, 9 and 15 and the spec: the native
// channel serves SKILL.md, the Markdown references, the helper script that
// decision 15 lets a user decline (mermaid_validate.py) and the agent
// metadata. Evals are never served. It never comes from the server.
var nativeFiles = map[string][]string{
	"cognitive-load-writer": {
		"SKILL.md",
		"references/diagram-rewrites.md", "references/examples.md", "references/glossary.md",
		"references/measure-with-cli.md", "references/measure-with-mcp.md", "references/metrics-reference.md",
		"references/reader-profiles.md", "references/targets-and-preferences.md",
	},
	"mermaid-base": {
		"SKILL.md",
		"references/common-patterns.md", "references/diagram-types.md", "references/themes-and-styling.md", "references/troubleshooting.md",
		"scripts/mermaid_validate.py",
	},
	"mermaid-diagram-builder":    {"SKILL.md", "agents/openai.yaml", "references/diagram-selection.md"},
	"mermaid-preview-refinement": {"SKILL.md", "agents/openai.yaml"},
	"mermaid-publishing":         {"SKILL.md", "agents/openai.yaml", "references/publishing-targets.md"},
}

var servingOrder = []string{"cognitive-load-writer", "mermaid-base", "mermaid-diagram-builder", "mermaid-preview-refinement", "mermaid-publishing"}

// skillsHost starts a server and completes either discovery path. call sends a
// request the way that path's host does.
type skillsHost struct {
	*host
	legacy bool
}

func startSkillsHost(t *testing.T, legacy bool) skillsHost {
	t.Helper()
	h := startHost(t, t.TempDir(), isolated(t), nil)
	if legacy {
		h.call("initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}`, false)
		if _, err := h.in.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	return skillsHost{host: h, legacy: legacy}
}

func (h skillsHost) rpc(method, params string) string {
	h.t.Helper()
	return h.call(method, params, !h.legacy)
}

func (h skillsHost) list(cursor string) string {
	params := `{}`
	if cursor != "" {
		params = fmt.Sprintf(`{"cursor":%q}`, cursor)
	}
	return h.rpc("skills/list", params)
}

func (h skillsHost) get(uri string) string {
	return h.rpc("skills/get", fmt.Sprintf(`{"uri":%q}`, uri))
}

func (h skillsHost) read(uri string) string {
	return h.rpc("resources/read", fmt.Sprintf(`{"uri":%q}`, uri))
}

func bothPaths(t *testing.T, run func(t *testing.T, h skillsHost)) {
	t.Helper()
	for _, legacy := range []bool{false, true} {
		name := "2026-07-28 path"
		if legacy {
			name = "legacy path"
		}
		t.Run(name, func(t *testing.T) { run(t, startSkillsHost(t, legacy)) })
	}
}

// walkList pages skills/list to the end and returns every page.
func walkList(t *testing.T, h skillsHost) []string {
	t.Helper()
	var pages []string
	cursor := ""
	for range 20 {
		page := h.list(cursor)
		if gjson.Get(page, "error").Exists() {
			t.Fatalf("skills/list failed: %s", page)
		}
		pages = append(pages, page)
		cursor = gjson.Get(page, "result.nextCursor").String()
		if cursor == "" {
			return pages
		}
	}
	t.Fatal("skills/list never ended")
	return nil
}

func diskPath(rel string) string {
	return filepath.Join("..", "..", "skills", filepath.FromSlash(rel))
}

func sha(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func TestExtensionAndResourcesAreAdvertisedOnBothDiscoveryPaths(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		h := startHost(t, t.TempDir(), isolated(t), nil)
		var caps gjson.Result
		if legacy {
			caps = gjson.Get(h.call("initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}`, false), "result.capabilities")
		} else {
			caps = gjson.Get(h.call("server/discover", `{}`, true), "result.capabilities")
		}
		if got := caps.Get("extensions").Get(strings.ReplaceAll(extensionID, ".", `\.`)); !got.Exists() || got.Raw != "{}" {
			t.Errorf("legacy=%v: extension settings = %q, want {}", legacy, got.Raw)
		}
		if !caps.Get("resources").Exists() {
			t.Errorf("legacy=%v: base resources capability missing: %s", legacy, caps.Raw)
		}
		if !caps.Get("tools").Exists() {
			t.Errorf("legacy=%v: tools capability lost: %s", legacy, caps.Raw)
		}
	}
}

func TestSkillsListPagesWholeEntriesForEverySkillExactlyOnce(t *testing.T) {
	bothPaths(t, func(t *testing.T, h skillsHost) {
		pages := walkList(t, h)
		if len(pages) < 2 {
			t.Fatalf("want a list that pages, got %d page", len(pages))
		}
		var names []string
		for i, page := range pages {
			if got := gjson.Get(page, "result.resultType").String(); got != "complete" {
				t.Errorf("page %d resultType = %q", i, got)
			}
			if got := gjson.Get(page, "result.ttlMs"); !got.Exists() || got.Int() <= 0 {
				t.Errorf("page %d ttlMs = %s", i, got.Raw)
			}
			if got := gjson.Get(page, "result.cacheScope").String(); got != "public" {
				t.Errorf("page %d cacheScope = %q", i, got)
			}
			if i < len(pages)-1 != gjson.Get(page, "result.nextCursor").Exists() {
				t.Errorf("page %d: nextCursor must appear on every page but the last", i)
			}
			for _, skill := range gjson.Get(page, "result.skills").Array() {
				names = append(names, skill.Get("frontmatter.name").String())
				name := skill.Get("frontmatter.name").String()
				if got, want := skill.Get("uri").String(), "skill://"+name+"/SKILL.md"; got != want {
					t.Errorf("uri = %q, want %q", got, want)
				}
				var files []string
				for _, resource := range skill.Get("resources").Array() {
					files = append(files, strings.TrimPrefix(resource.Get("uri").String(), "skill://"+name+"/"))
				}
				want := append([]string(nil), nativeFiles[name]...)
				sort.Strings(want)
				sort.Strings(files)
				if strings.Join(files, "\n") != strings.Join(want, "\n") {
					t.Errorf("%s serves\n%s\nwant\n%s", name, strings.Join(files, "\n"), strings.Join(want, "\n"))
				}
				if len(skill.Get("resources").Array()) == 0 || skill.Get("resources.0.uri").String() != skill.Get("uri").String() {
					t.Errorf("%s: resources must start with the SKILL.md entry", name)
				}
			}
		}
		if strings.Join(names, ",") != strings.Join(servingOrder, ",") {
			t.Errorf("walk visited %v, want %v exactly once in order", names, servingOrder)
		}
	})
}

func TestInvalidCursorIsInvalidParams(t *testing.T) {
	bothPaths(t, func(t *testing.T, h skillsHost) {
		for _, cursor := range []string{"not-a-cursor", "e30", "!!!", "eyJ2IjoxLCJhZnRlciI6Im5vLXN1Y2gtc2tpbGwifQ"} {
			response := h.list(cursor)
			if got := gjson.Get(response, "error.code").Int(); got != -32602 {
				t.Errorf("cursor %q: code = %d in %s, want -32602", cursor, got, response)
			}
			if got := gjson.Get(response, "error.message").String(); !strings.HasPrefix(got, "Invalid cursor") {
				t.Errorf("cursor %q: message = %q", cursor, got)
			}
		}
	})
}

// frontmatterFields reads the plain `key: value` lines of the YAML block of a
// SKILL.md on disk. It is independent of the YAML parser the server uses.
func frontmatterFields(t *testing.T, source string) map[string]string {
	t.Helper()
	parts := strings.SplitN(strings.ReplaceAll(source, "\r\n", "\n"), "\n---\n", 2)
	if len(parts) != 2 || !strings.HasPrefix(parts[0], "---\n") {
		t.Fatal("no frontmatter")
	}
	fields := map[string]string{}
	for _, line := range strings.Split(strings.TrimPrefix(parts[0], "---\n"), "\n") {
		key, value, ok := strings.Cut(line, ": ")
		if !ok || strings.HasPrefix(line, " ") {
			t.Fatalf("unexpected frontmatter line %q", line)
		}
		fields[key] = strings.Trim(value, `"`)
	}
	return fields
}

func TestManifestMatchesTheSkillFilesOnDisk(t *testing.T) {
	bothPaths(t, func(t *testing.T, h skillsHost) {
		for _, name := range servingOrder {
			uri := "skill://" + name + "/SKILL.md"
			response := h.get(uri)
			skill := gjson.Get(response, "result.skill")
			if !skill.Exists() {
				t.Fatalf("skills/get %s: %s", uri, response)
			}
			if got := gjson.Get(response, "result.resultType").String(); got != "complete" {
				t.Errorf("%s resultType = %q", name, got)
			}
			if gjson.Get(response, "result.ttlMs").Int() <= 0 || gjson.Get(response, "result.cacheScope").String() != "public" {
				t.Errorf("%s cache fields: %s", name, response)
			}
			if gjson.Get(response, "result.nextCursor").Exists() {
				t.Errorf("%s: skills/get carries no cursor", name)
			}
			source, err := os.ReadFile(diskPath(name + "/SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}
			want := frontmatterFields(t, string(source))
			frontmatter := skill.Get("frontmatter").Map()
			if len(frontmatter) != len(want) {
				t.Errorf("%s frontmatter has %d fields, source has %d", name, len(frontmatter), len(want))
			}
			for key, value := range want {
				if got := frontmatter[key].String(); got != value {
					t.Errorf("%s frontmatter %s = %q, want %q", name, key, got, value)
				}
			}
			for _, resource := range skill.Get("resources").Array() {
				rel := strings.TrimPrefix(resource.Get("uri").String(), "skill://"+name+"/")
				path := diskPath(name + "/" + rel)
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				info, err := os.Stat(path)
				if err != nil {
					t.Fatal(err)
				}
				if got := resource.Get("digest").String(); got != sha(data) {
					t.Errorf("%s digest = %s, want %s", rel, got, sha(data))
				}
				if got := resource.Get("size").Int(); got != info.Size() {
					t.Errorf("%s size = %d, want %d", rel, got, info.Size())
				}
			}
		}
	})
}

func TestManifestIsStableAcrossCallsAndServerInstances(t *testing.T) {
	join := func(h skillsHost) string {
		var out []string
		for _, page := range walkList(t, h) {
			out = append(out, gjson.Get(page, "result.skills").Raw)
		}
		return strings.Join(out, "\n")
	}
	first, second := startSkillsHost(t, false), startSkillsHost(t, false)
	a, b, c := join(first), join(first), join(second)
	if a != b || a != c {
		t.Errorf("manifests differ across calls or instances")
	}
	if got := first.get("skill://mermaid-base/SKILL.md"); gjson.Get(got, "result.skill").Raw != gjson.Get(second.get("skill://mermaid-base/SKILL.md"), "result.skill").Raw {
		t.Error("skills/get differs across instances")
	}
}

func TestNativeFileSetIsEverySkillFileOnDiskExceptEvals(t *testing.T) {
	var disk []string
	for _, name := range servingOrder {
		root := diskPath(name)
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			if entry.IsDir() {
				if rel == "evals" || entry.Name() == "__pycache__" {
					return fs.SkipDir
				}
				return nil
			}
			disk = append(disk, name+"/"+rel)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	catalog, err := mcpserver.NativeSkills()
	if err != nil {
		t.Fatal(err)
	}
	var served []string
	for _, file := range catalog.Files() {
		served = append(served, strings.TrimPrefix(file.URI, "skill://"))
	}
	sort.Strings(disk)
	sort.Strings(served)
	if strings.Join(disk, "\n") != strings.Join(served, "\n") {
		t.Errorf("native files differ from the skill files on disk\nserved:\n%s\ndisk:\n%s", strings.Join(served, "\n"), strings.Join(disk, "\n"))
	}
	for _, key := range served {
		if strings.Contains(key, "/evals/") {
			t.Errorf("%s is an eval", key)
		}
	}
}

func TestResourcesReadServesTheSourceBytesAndTheReadWorkflowBytes(t *testing.T) {
	bothPaths(t, func(t *testing.T, h skillsHost) {
		for _, name := range servingOrder {
			for _, rel := range nativeFiles[name] {
				uri := "skill://" + name + "/" + rel
				response := h.read(uri)
				contents := gjson.Get(response, "result.contents.0")
				if !contents.Exists() || contents.Get("uri").String() != uri {
					t.Fatalf("read %s: %s", uri, response)
				}
				source, err := os.ReadFile(diskPath(name + "/" + rel))
				if err != nil {
					t.Fatal(err)
				}
				if got := contents.Get("text").String(); got != string(source) {
					t.Errorf("%s: served text differs from the source (%d bytes, want %d)", uri, len(got), len(source))
				}
				if contents.Get("blob").Exists() {
					t.Errorf("%s: UTF-8 text must not travel as a blob", uri)
				}
			}
		}
		// Every Markdown key read_workflow serves reads the same bytes natively.
		for _, key := range mcpserver.WorkflowIndex() {
			tool := h.rpc("tools/call", fmt.Sprintf(`{"name":"read_workflow","arguments":{"file":%q}}`, key))
			viaTool := gjson.Get(tool, "result.structuredContent.content").String()
			viaResource := gjson.Get(h.read("skill://"+key), "result.contents.0.text").String()
			if viaTool == "" || viaTool != viaResource {
				t.Errorf("%s: read_workflow and resources/read differ (%d vs %d bytes)", key, len(viaTool), len(viaResource))
			}
		}
	})
}

func TestResourceReadMimeTypes(t *testing.T) {
	h := startSkillsHost(t, false)
	for uri, want := range map[string]string{
		"skill://mermaid-base/SKILL.md":                    "text/markdown",
		"skill://mermaid-base/scripts/mermaid_validate.py": "text/x-python",
		"skill://mermaid-publishing/agents/openai.yaml":    "application/yaml",
	} {
		if got := gjson.Get(h.read(uri), "result.contents.0.mimeType").String(); got != want {
			t.Errorf("%s mimeType = %q, want %q", uri, got, want)
		}
	}
}

func TestEvalsAndUnknownUrisAreInvalidParamsOnEveryChannel(t *testing.T) {
	uris := []string{
		"skill://cognitive-load-writer/evals/evals.json",
		"skill://cognitive-load-writer/evals/",
		"skill://cognitive-load-writer/../cognitive-load-writer/evals/evals.json",
		"skill://cognitive-load-writer/references/../evals/evals.json",
		"skill://cognitive-load-writer/%65vals/evals.json",
		"skill://cognitive-load-writer/%2e%2e/cognitive-load-writer/evals/evals.json",
		"skill://cognitive-load-writer/evals%2Fevals.json",
		"skill://cognitive-load-writer/./SKILL.md",
		"skill://cognitive-load-writer//SKILL.md",
		"skill://cognitive-load-writer/SKILL.md?x=1",
		"skill://cognitive-load-writer/SKILL.MD",
		"skill://cognitive-load-writer",
		"skill://no-such-skill/SKILL.md",
		"skill://",
		"file:///etc/passwd",
		"",
	}
	bothPaths(t, func(t *testing.T, h skillsHost) {
		for _, uri := range uris {
			for name, response := range map[string]string{"resources/read": h.read(uri), "skills/get": h.get(uri)} {
				if got := gjson.Get(response, "error.code").Int(); got != -32602 {
					t.Errorf("%s %q: code = %d in %s, want -32602", name, uri, got, response)
				}
			}
		}
		for _, page := range walkList(t, h) {
			if strings.Contains(page, "evals") {
				t.Errorf("skills/list mentions evals: %.200s", page)
			}
		}
		// A SKILL.md URI of an existing skill's reference is not a skill.
		if got := gjson.Get(h.get("skill://mermaid-base/references/troubleshooting.md"), "error.code").Int(); got != -32602 {
			t.Errorf("skills/get of a reference: code = %d, want -32602", got)
		}
		// A skill with no params at all is invalid params, not a crash.
		if got := gjson.Get(h.rpc("skills/get", `{}`), "error.code").Int(); got != -32602 {
			t.Errorf("skills/get without uri: code = %d", got)
		}
	})
}

func TestEveryResultOfTheExtensionIsStdoutJSONRPCOnly(t *testing.T) {
	h := startSkillsHost(t, false)
	walkList(t, h)
	h.get("skill://mermaid-base/SKILL.md")
	h.read("skill://nowhere/SKILL.md")
	assertJSONRPCOnly(t, h.stdout())
}

var skillURIPattern = regexp.MustCompile(`^skill://[a-z0-9-]+/[A-Za-z0-9._/-]+$`)

func TestEveryManifestUriIsInCanonicalForm(t *testing.T) {
	catalog, err := mcpserver.NativeSkills()
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range catalog.Files() {
		if !skillURIPattern.MatchString(file.URI) || strings.Contains(file.URI, "..") {
			t.Errorf("URI %q is not canonical", file.URI)
		}
	}
}
