package mcpserver_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func TestUpdateTargetValuesIfMatchContract(t *testing.T) {
	vars := isolated(t)
	home := vars["HOME"]
	env := hostenv.New(home, vars)
	rig, tune := newRig()
	h := protocolHost(t, true, vars, tune)

	// 0. Discovery: still exactly 6 tools (no preview_calibration stub) and no _meta.ui visibility yet.
	listed := h.call("tools/list", `{}`, true)
	if got := gjson.Get(listed, "result.tools.#").Int(); got != 6 {
		t.Fatalf("tools listed = %d, want 6", got)
	}
	updateTool := gjson.Get(listed, `result.tools.#(name=="update_target_values")`)
	if updateTool.Get("_meta.ui").Exists() {
		t.Fatalf("update_target_values must not declare _meta.ui yet: %s", updateTool.Raw)
	}
	if !updateTool.Get("inputSchema.properties.if_match").Exists() {
		t.Fatalf("update_target_values schema missing additive if_match property: %s", updateTool.Raw)
	}

	// 1. Capture absent-file sentinel before any write.
	tokAbsent, userPath, exists, err := preferences.UserIfMatch(env)
	if err != nil {
		t.Fatalf("UserIfMatch(absent): %v", err)
	}
	if exists {
		t.Fatalf("expected absent file at %s", userPath)
	}

	// 2. Non-calibration caller omitting if_match succeeds (100% backward-compatible).
	resp := callUpdate(t, h, true, map[string]any{
		"scope": "user",
		"set":   map[string]any{"nominalization_density": 4.5},
	})
	if gjson.Get(resp, "result.isError").Bool() {
		t.Fatalf("unconditional update_target_values failed: %s", resp)
	}

	// 3. Stale absent-file token after creation -> structured refusal, no write, zero token leak.
	staleResp := callUpdate(t, h, true, map[string]any{
		"scope":    "user",
		"set":      map[string]any{"max_sentence_length": 18},
		"if_match": tokAbsent,
	})
	if !gjson.Get(staleResp, "result.isError").Bool() {
		t.Fatalf("expected isError=true for stale absent token: %s", staleResp)
	}
	if got := gjson.Get(staleResp, "result.structuredContent.code").String(); got != "if_match_mismatch" {
		t.Errorf("structuredContent.code = %q, want if_match_mismatch (resp=%s)", got, staleResp)
	}
	if !gjson.Get(staleResp, "result.structuredContent.stale_preview").Bool() {
		t.Errorf("structuredContent.stale_preview = false, want true (resp=%s)", staleResp)
	}
	if text := gjson.Get(staleResp, "result.content.0.text").String(); !strings.Contains(text, "Nothing was written") {
		t.Errorf("error text missing 'Nothing was written': %q", text)
	}
	if strings.Contains(staleResp, tokAbsent) {
		t.Errorf("response leaked raw if_match token: %s", staleResp)
	}
	if strings.Contains(h.stderrText(), tokAbsent) {
		t.Errorf("server stderr leaked raw if_match token: %s", h.stderrText())
	}

	// 4. Retargeted destination token (from another isolated XDG_CONFIG_HOME) fails closed.
	otherVars := isolated(t)
	otherTok, _, _, err := preferences.UserIfMatch(hostenv.New(otherVars["HOME"], otherVars))
	if err != nil {
		t.Fatalf("UserIfMatch(other): %v", err)
	}
	retargetResp := callUpdate(t, h, true, map[string]any{
		"scope":    "user",
		"set":      map[string]any{"max_sentence_length": 18},
		"if_match": otherTok,
	})
	if !gjson.Get(retargetResp, "result.isError").Bool() || gjson.Get(retargetResp, "result.structuredContent.code").String() != "if_match_mismatch" {
		t.Fatalf("retargeted token not refused with if_match_mismatch: %s", retargetResp)
	}

	// 5. Unsupported precondition on project scope fails closed with if_match_mismatch and writes nothing.
	projDir := filepath.Join(home, "proj")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	projResp := callUpdate(t, h, true, map[string]any{
		"scope":     "project",
		"directory": projDir,
		"set":       map[string]any{"mtld": 50},
		"if_match":  tokAbsent,
	})
	if !gjson.Get(projResp, "result.isError").Bool() || gjson.Get(projResp, "result.structuredContent.code").String() != "if_match_mismatch" {
		t.Fatalf("project-scope if_match not refused with if_match_mismatch: %s", projResp)
	}

	// 6. Matching token writes exact small nonzero float (0.00125) and integer midpoint (18) verbatim
	//    while preserving untouched nominalization_density = 4.5.
	tokCurrent, _, existsNow, err := preferences.UserIfMatch(env)
	if err != nil || !existsNow {
		t.Fatalf("UserIfMatch(current): exists=%v err=%v", existsNow, err)
	}
	okResp := callUpdate(t, h, true, map[string]any{
		"scope":    "user",
		"set":      map[string]any{"prose_comparison": 0.00125, "max_sentence_length": 18},
		"if_match": tokCurrent,
	})
	if gjson.Get(okResp, "result.isError").Bool() {
		t.Fatalf("matching if_match failed: %s", okResp)
	}
	raw, err := os.ReadFile(userPath)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", userPath, err)
	}
	text := string(raw)
	for _, want := range []string{"prose_comparison = 0.00125", "max_sentence_length = 18", "nominalization_density = 4.5"} {
		if !strings.Contains(text, want) {
			t.Errorf("TOML on disk missing %q:\n%s", want, text)
		}
	}

	// 7. Telemetry privacy: zero span/metric attributes contain any if_match token.
	tokens := []string{tokAbsent, otherTok, tokCurrent}
	for _, span := range rig.spans.GetSpans() {
		for _, attr := range span.Attributes {
			val := attr.Value.String()
			for _, tok := range tokens {
				if strings.Contains(val, tok) {
					t.Errorf("span %q attribute %q leaked if_match token", span.Name, attr.Key)
				}
			}
		}
	}
}
