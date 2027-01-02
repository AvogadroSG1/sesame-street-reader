package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
)

func writeDoc(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// isolated returns variables that keep the settings and the Sidecar out of the
// real user profile and make the Sidecar unavailable.
func isolated(t *testing.T) map[string]string {
	t.Helper()
	home := t.TempDir()
	return map[string]string{
		"HOME": home, "USERPROFILE": home, "XDG_CONFIG_HOME": filepath.Join(home, "config"),
		"AppData": filepath.Join(home, "appdata"), "LocalAppData": filepath.Join(home, "localappdata"),
		"SESAME_SIDECAR_PYTHON": filepath.Join(home, "no", "python"),
	}
}

func TestInstructionsAndToolTextOnBothDiscoveryPaths(t *testing.T) {
	for _, tc := range []struct {
		name   string
		legacy bool
	}{{"2026-07-28 discover", false}, {"legacy initialize", true}} {
		t.Run(tc.name, func(t *testing.T) {
			h := startHost(t, t.TempDir(), isolated(t), nil)
			var response string
			if tc.legacy {
				response = h.call("initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}`, false)
				if _, err := h.in.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n")); err != nil {
					t.Fatal(err)
				}
			} else {
				response = h.call("server/discover", `{}`, true)
			}
			want, err := os.ReadFile(filepath.Join("testdata", "instructions.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if got := gjson.Get(response, "result.instructions").String(); got != string(want) {
				t.Errorf("instructions = %q, want fixture %q", got, want)
			}
			tools := h.call("tools/list", `{}`, !tc.legacy)
			for _, tool := range []string{"start_tuning_session", "await_tuning_action", "publish_tuning_try"} {
				if !gjson.Get(tools, `result.tools.#(name=="`+tool+`")`).Exists() {
					t.Errorf("discovery did not advertise %s", tool)
				}
			}
			// Both discovery paths list measure_sections with the fixture text.
			fixture, err := os.ReadFile(filepath.Join("testdata", "measure_sections.tool.ask.json"))
			if err != nil {
				t.Fatal(err)
			}
			listed := gjson.Get(tools, `result.tools.#(name=="measure_sections")`)
			for _, field := range []string{"title", "description", "annotations.title", "annotations.readOnlyHint", "annotations.destructiveHint", "annotations.idempotentHint", "annotations.openWorldHint"} {
				if got, want := listed.Get(field).Raw, gjson.GetBytes(fixture, field).Raw; got != want {
					t.Errorf("measure_sections %s = %s, want %s", field, got, want)
				}
			}
			assertJSONRPCOnly(t, h.stdout())
		})
	}
}

// The approved description and hints for each install mode come from fixtures
// typed from decisions 10 and 12, not from the server.
func TestMeasureDocumentTextMatchesFixtureForEachMode(t *testing.T) {
	for _, mode := range []mcpserver.InstallMode{mcpserver.InstallAsk, mcpserver.InstallAlways, mcpserver.InstallNever} {
		t.Run(string(mode), func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", "measure_document.tool."+string(mode)+".json"))
			if err != nil {
				t.Fatal(err)
			}
			fixture := gjson.ParseBytes(data)
			if got := mcpserver.MeasureDocumentDescription(mode); got != fixture.Get("description").String() {
				t.Errorf("description = %q\nfixture     %q", got, fixture.Get("description").String())
			}
			vars := isolated(t)
			vars[mcpserver.InstallModeEnv] = string(mode)
			h := startHost(t, t.TempDir(), vars, nil)
			tools := h.call("tools/list", `{}`, true)
			tool := gjson.Get(tools, `result.tools.#(name=="measure_document")`)
			for _, field := range []string{"title", "description", "annotations.title", "annotations.readOnlyHint", "annotations.destructiveHint", "annotations.idempotentHint", "annotations.openWorldHint"} {
				if got, want := tool.Get(field).Raw, fixture.Get(field).Raw; got != want {
					t.Errorf("%s = %s, want %s", field, got, want)
				}
			}
			for _, name := range []string{"path", "text", "directory", "index_start"} {
				got := tool.Get("inputSchema.properties." + name + ".description").String()
				if want := fixture.Get(name + "_description").String(); got != want {
					t.Errorf("%s description = %q, want %q", name, got, want)
				}
			}
		})
	}
}

// The fixtures are typed from the decision documents. This fails when a
// decision changes and the fixtures do not follow.
func TestFixturesQuoteTheDecisionDocuments(t *testing.T) {
	issues := filepath.Join("..", "..", "docs", "wayfinder", "mcp-server", "issues")
	quotes := map[string]bool{}
	for _, name := range []string{"12-tool-descriptions-draft.md", "15-native-mermaid-validation.md"} {
		data, err := os.ReadFile(filepath.Join(issues, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			if text, ok := strings.CutPrefix(line, "> "); ok {
				quotes[text] = true
			}
		}
	}
	// The parameter descriptions are bullets of decision 12: "- `name` — text".
	bullets := map[string]string{}
	decision, err := os.ReadFile(filepath.Join(issues, "12-tool-descriptions-draft.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(decision), "\n") {
		if rest, ok := strings.CutPrefix(line, "- `"); ok {
			// The first bullet of a name is the shared measure-tool parameter.
			if name, text, found := strings.Cut(rest, "` — "); found && bullets[name] == "" {
				bullets[name] = text
			}
		}
	}
	for _, mode := range []string{"ask", "always", "never"} {
		data, err := os.ReadFile(filepath.Join("testdata", "measure_document.tool."+mode+".json"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"path", "text", "directory", "index_start"} {
			if got := gjson.GetBytes(data, name+"_description").String(); got == "" || got != bullets[name] {
				t.Errorf("%s fixture %s_description = %q, decision 12 says %q", mode, name, got, bullets[name])
			}
		}
	}
	for _, mode := range []string{"ask", "always", "never"} {
		data, err := os.ReadFile(filepath.Join("testdata", "measure_sections.tool."+mode+".json"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"path", "text", "directory", "sections", "include_text"} {
			if got := gjson.GetBytes(data, name+"_description").String(); got == "" || got != bullets[name] {
				t.Errorf("%s measure_sections fixture %s_description = %q, decision 12 says %q", mode, name, got, bullets[name])
			}
		}
		description := gjson.GetBytes(data, "description").String()
		var quoted int
		for quote := range quotes {
			if strings.Contains(description, quote) {
				quoted++
			}
		}
		if quoted < 3 {
			t.Errorf("%s measure_sections description fixture quotes only %d decision paragraphs, want at least 3", mode, quoted)
		}
	}
	instructions, err := os.ReadFile(filepath.Join("testdata", "instructions.txt"))
	if err != nil {
		t.Fatal(err)
	}
	opening, guidance, found := strings.Cut(string(instructions), " If the user declines mermaid_validate.py")
	if !found || !quotes[opening] || !quotes["If the user declines mermaid_validate.py"+guidance] {
		t.Errorf("instructions fixture is not the decision 12 opening plus the decision 15 guidance")
	}
	for _, mode := range []string{"ask", "always", "never"} {
		data, err := os.ReadFile(filepath.Join("testdata", "measure_document.tool."+mode+".json"))
		if err != nil {
			t.Fatal(err)
		}
		description := gjson.GetBytes(data, "description").String()
		var quoted int
		for quote := range quotes {
			if strings.Contains(description, quote) {
				quoted++
			}
		}
		// The opening, the shared ending and the result limit are three quotes.
		if quoted < 3 {
			t.Errorf("%s description fixture quotes only %d decision paragraphs, want at least 3", mode, quoted)
		}
	}
}

// measure_sections text and hints per install mode come from fixtures typed
// from decisions 10 and 12.
func TestMeasureSectionsTextMatchesFixtureForEachMode(t *testing.T) {
	for _, mode := range []mcpserver.InstallMode{mcpserver.InstallAsk, mcpserver.InstallAlways, mcpserver.InstallNever} {
		t.Run(string(mode), func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", "measure_sections.tool."+string(mode)+".json"))
			if err != nil {
				t.Fatal(err)
			}
			fixture := gjson.ParseBytes(data)
			if got := mcpserver.MeasureSectionsDescription(mode); got != fixture.Get("description").String() {
				t.Errorf("description = %q\nfixture     %q", got, fixture.Get("description").String())
			}
			vars := isolated(t)
			vars[mcpserver.InstallModeEnv] = string(mode)
			h := startHost(t, t.TempDir(), vars, nil)
			tools := h.call("tools/list", `{}`, true)
			tool := gjson.Get(tools, `result.tools.#(name=="measure_sections")`)
			for _, field := range []string{"title", "description", "annotations.title", "annotations.readOnlyHint", "annotations.destructiveHint", "annotations.idempotentHint", "annotations.openWorldHint"} {
				if got, want := tool.Get(field).Raw, fixture.Get(field).Raw; got != want {
					t.Errorf("%s = %s, want %s", field, got, want)
				}
			}
			for _, name := range []string{"path", "text", "directory", "sections", "include_text"} {
				got := tool.Get("inputSchema.properties." + name + ".description").String()
				if want := fixture.Get(name + "_description").String(); got != want {
					t.Errorf("%s description = %q, want %q", name, got, want)
				}
			}
			if got := tool.Get("inputSchema.required").Raw; got != `["sections"]` {
				t.Errorf("required = %s, want [\"sections\"]", got)
			}
		})
	}
}

func TestStdoutHoldsOnlyJSONRPC(t *testing.T) {
	boom := errors.New("vocabulary conflict")
	for _, tc := range []struct {
		name    string
		path    string
		measure func(context.Context, measure.Options, measure.Input) (measure.Result, error)
		isError bool
		inText  string
	}{
		{name: "success", path: "doc.md"},
		{name: "missing file", path: "absent.md", isError: true, inText: "file not found"},
		{name: "measurement failure", path: "doc.md", isError: true, inText: "measurement failed: vocabulary conflict",
			measure: func(context.Context, measure.Options, measure.Input) (measure.Result, error) {
				return measure.Result{}, boom
			}},
		{name: "handler panic", path: "doc.md", isError: true, inText: "measure_document hit an internal error",
			measure: func(context.Context, measure.Options, measure.Input) (measure.Result, error) {
				panic("injected panic")
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeDoc(t, dir, "doc.md", "# Intro\n\nOne two three.\n")
			h := startHost(t, dir, isolated(t), func(cfg *mcpserver.Config) {
				if tc.measure != nil {
					cfg.Measure = tc.measure
				}
			})
			h.call("server/discover", `{}`, true)
			args, _ := json.Marshal(map[string]any{"name": "measure_document", "arguments": map[string]string{"path": tc.path}})
			response := h.call("tools/call", string(args), true)
			if got := gjson.Get(response, "result.isError").Bool(); got != tc.isError {
				t.Fatalf("isError = %v, want %v: %s", got, tc.isError, response)
			}
			if tc.inText != "" && !strings.Contains(gjson.Get(response, "result.content.0.text").String(), tc.inText) {
				t.Errorf("text %q does not contain %q", gjson.Get(response, "result.content.0.text").String(), tc.inText)
			}
			// The server answers again after the failure.
			if again := h.call("tools/list", `{}`, true); !gjson.Get(again, "result.tools.0.name").Exists() {
				t.Errorf("the server stopped answering after %s: %s", tc.name, again)
			}
			assertJSONRPCOnly(t, h.stdout())
			if tc.name == "handler panic" && !strings.Contains(h.stderrText(), "panic contained in measure_document") {
				t.Errorf("stderr %q does not report the contained panic", h.stderrText())
			}
		})
	}
}

func TestInvalidInstallModeWarnsOnStderrOnly(t *testing.T) {
	vars := isolated(t)
	vars[mcpserver.InstallModeEnv] = ""
	h := startHost(t, t.TempDir(), vars, nil)
	h.call("server/discover", `{}`, true)
	raw := h.stdout()
	assertJSONRPCOnly(t, raw)
	if strings.Contains(raw, mcpserver.InstallModeEnv) {
		t.Errorf("the warning reached stdout: %q", raw)
	}
	if !strings.Contains(h.stderrText(), mcpserver.InstallModeEnv) {
		t.Errorf("stderr %q has no warning", h.stderrText())
	}
}
