package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

func fakeRepairCommand() string {
	return sidecarsetup.RepairCommand(runtime.GOOS, os.Args[0], fakeRoot())
}

// The test binary doubles as a stand-in sesame-street-reader. TestMain turns it
// into the stand-in when MCPSMOKE_FAKE is set, so the tests drive the same
// public seam as the workflows: an executable launched with `mcp`.
//
// MCPSMOKE_FAKE holds a comma-separated list of faults:
//
//	badversion   --version names the wrong release
//	missingworkflow   tools/list omits read_workflow
//	missingtuning     tools/list omits start_tuning_session
//	missingwait       tools/list omits await_tuning_action
//	missingpublish    tools/list omits publish_tuning_try
//	noworkflow   read_workflow fails
//	noise        a non-JSON-RPC line reaches stdout
//	measurefail  measure_document returns a tool error
//	gap          GLiNER-backed metrics stay unavailable even after setup
//	nohint       a missing install reports no repair command
//	stubborn     the install state never changes (deleted files still look ready)
//	repairfails  `sidecar install` succeeds but installs nothing
func TestMain(m *testing.M) {
	if faults := os.Getenv("MCPSMOKE_FAKE"); faults != "" {
		os.Exit(fakeMain(os.Args[1:], strings.Split(faults, ",")))
	}
	os.Exit(m.Run())
}

func has(faults []string, name string) bool {
	for _, f := range faults {
		if f == name {
			return true
		}
	}
	return false
}

// fakeRoot is where the stand-in keeps its "Sidecar".
func fakeRoot() string {
	// An absolute XDG_DATA_HOME wins on every OS; Windows falls back to
	// LOCALAPPDATA, as the real server does.
	base := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(base) && runtime.GOOS == "windows" {
		base = os.Getenv("LOCALAPPDATA")
	}
	return filepath.Join(base, "sesame-street-reader")
}

func fakePython() string { return filepath.Join(fakeRoot(), "sidecar", ".venv", "python") }

func fakeMain(args []string, faults []string) int {
	if len(args) == 0 {
		return 2
	}
	switch args[0] {
	case "--version":
		version := "1.2.3"
		if v := os.Getenv("MCPSMOKE_FAKE_VERSION"); v != "" {
			version = v
		}
		if has(faults, "badversion") {
			version = "0.0.0"
		}
		fmt.Println("sesame-street-reader version " + version)
		return 0
	case "sidecar":
		if !has(faults, "repairfails") {
			_ = os.MkdirAll(filepath.Dir(fakePython()), 0o755)
			_ = os.WriteFile(fakePython(), []byte("py"), 0o755)
		}
		fmt.Println("Installed sidecar: " + fakeRoot())
		return 0
	case "mcp":
		return fakeServe(faults)
	}
	return 2
}

func fakeServe(faults []string) int {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 1<<20)
	out := func(v any) {
		data, _ := json.Marshal(v)
		fmt.Println(string(data))
	}
	if has(faults, "noise") {
		fmt.Println("hello from a stray print")
	}
	for in.Scan() {
		var req struct {
			ID     any             `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if json.Unmarshal(in.Bytes(), &req) != nil || req.Method == "" || req.ID == nil {
			continue
		}
		reply := func(result any) { out(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result}) }
		switch req.Method {
		case "initialize":
			reply(map[string]any{"protocolVersion": protocolVersion, "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]any{"name": "fake", "version": "1"}})
		case "tools/list":
			names := []string{"measure_document", "measure_sections", "list_target_values", "update_target_values", "list_vocabulary_sets"}
			if !has(faults, "missingworkflow") {
				names = append(names, "read_workflow")
			}
			if !has(faults, "missingtuning") {
				names = append(names, "start_tuning_session")
			}
			if !has(faults, "missingwait") {
				names = append(names, "await_tuning_action")
			}
			if !has(faults, "missingpublish") {
				names = append(names, "publish_tuning_try")
			}
			tools := []any{}
			for _, n := range names {
				tools = append(tools, map[string]any{"name": n})
			}
			reply(map[string]any{"tools": tools})
		case "tools/call":
			var call struct {
				Name      string `json:"name"`
				Arguments struct {
					Text string `json:"text"`
				} `json:"arguments"`
			}
			_ = json.Unmarshal(req.Params, &call)
			reply(fakeTool(call.Name, call.Arguments.Text, faults))
		default:
			out(map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32601, "message": "no"}})
		}
	}
	return 0
}

func fakeTool(name, text string, faults []string) map[string]any {
	toolError := func(text string) map[string]any {
		return map[string]any{"isError": true, "content": []any{map[string]any{"type": "text", "text": text}}}
	}
	switch name {
	case "read_workflow":
		if has(faults, "noworkflow") {
			return toolError("the guidance could not be read.")
		}
		return map[string]any{"content": []any{}, "structuredContent": map[string]any{
			"file": "cognitive-load-writer/SKILL.md", "content": "# Writer", "index": []string{"cognitive-load-writer/SKILL.md"}, "mermaid_guidance": "x"}}
	case "measure_document":
		if has(faults, "measurefail") {
			return toolError("file not found.")
		}
		return measureResult(text, faults)
	}
	return toolError("unknown tool")
}

// fakeMTLDMinimum mirrors the real minimum of eligible Words for an MTLD. The
// real server reports too_short below it, so the stand-in does too.
const fakeMTLDMinimum = 100

// fakeEligibleWords approximates the eligible Words of a text: the tokens that
// hold a letter and are not Markdown markers.
func fakeEligibleWords(text string) int {
	n := 0
	for _, field := range strings.Fields(text) {
		if strings.ContainsFunc(field, unicode.IsLetter) {
			n++
		}
	}
	return n
}

func measureResult(text string, faults []string) map[string]any {
	_, err := os.Stat(fakePython())
	installed := err == nil || has(faults, "stubborn")
	stage, repair := "ready", ""
	if !installed {
		stage = "not_installed"
		if !has(faults, "nohint") {
			repair = fakeRepairCommand()
		}
		if os.Getenv("SESAME_MCP_AUTO_INSTALL") == "always" {
			marker := filepath.Join(fakeRoot(), "installing")
			if _, err := os.Stat(marker); err != nil {
				_ = os.MkdirAll(fakeRoot(), 0o755)
				_ = os.WriteFile(marker, nil, 0o644)
				stage, repair = "installing", ""
			} else {
				_ = os.MkdirAll(filepath.Dir(fakePython()), 0o755)
				_ = os.WriteFile(fakePython(), []byte("py"), 0o755)
				installed, stage, repair = true, "ready", ""
			}
		}
	}
	models := map[string]any{"spacy": map[string]any{"available": installed}, "gliner": map[string]any{"available": installed && !has(faults, "gap")}}
	setup := map[string]any{"stage": stage, "models": models}
	if repair != "" {
		setup["repair_command"] = repair
	}
	doc := map[string]any{}
	for _, key := range metricKeys {
		doc[key] = 1.5
	}
	if fakeEligibleWords(text) < fakeMTLDMinimum {
		doc["mtld"] = map[string]any{"status": "too_short", "eligible_words": fakeEligibleWords(text)}
	}
	if !installed {
		doc["mtld"] = map[string]any{"status": "unavailable", "reason": "spaCy files are missing"}
	}
	if has(faults, "gap") {
		doc["entity_layer_churn"] = map[string]any{"status": "unavailable", "reason": "GLiNER is not available"}
	}
	return map[string]any{"content": []any{}, "structuredContent": map[string]any{"setup": setup, "document": doc, "section_count": 1}}
}

func TestFakeMetricKeysAreThirteen(t *testing.T) {
	if len(metricKeys) != 13 {
		t.Fatalf("metricKeys has %d entries, want 13", len(metricKeys))
	}
}

func TestFakeReportsAShortSampleAsTooShortForMTLD(t *testing.T) {
	short := measureResult("# Smoke check\n\nThe cat sat on the mat.\n", []string{"stubborn"})
	doc := short["structuredContent"].(map[string]any)["document"].(map[string]any)
	data, _ := json.Marshal(doc)
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(data, &raw)
	ok, problems := countMetrics(raw)
	if ok != 12 || len(problems) != 1 || !strings.Contains(problems[0], `mtld: status "too_short"`) {
		t.Fatalf("ok = %d, problems = %v, want 12 ok and mtld too_short", ok, problems)
	}
}
