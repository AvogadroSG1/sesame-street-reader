package mcpserver_test

import (
	"fmt"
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

func TestUpdateTargetValuesRetargetedUnreadableSnapshotReturnsStructuredMismatch(t *testing.T) {
	root := t.TempDir()
	dirA := filepath.Join(root, "cfgA")
	dirB := filepath.Join(root, "cfgB")
	linkCfg := filepath.Join(root, "cfgLink")
	if err := os.MkdirAll(filepath.Join(dirA, "sesame-street-reader"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dirB, "sesame-street-reader"), 0o755); err != nil {
		t.Fatal(err)
	}
	fileA := filepath.Join(dirA, "sesame-street-reader", "cogload-preferences.toml")
	fileB := filepath.Join(dirB, "sesame-street-reader", "cogload-preferences.toml")
	origA := "[targets]\nnominalization_density = 4.5\n"
	if err := os.WriteFile(fileA, []byte(origA), 0o644); err != nil {
		t.Fatal(err)
	}
	oversized := append([]byte("[targets]\n# "), make([]byte, (1<<20)+128)...)
	for i := 12; i < len(oversized); i++ {
		oversized[i] = 'b'
	}
	if err := os.WriteFile(fileB, oversized, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dirA, linkCfg); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}

	vars := map[string]string{
		"HOME":            root,
		"USERPROFILE":     root,
		"XDG_CONFIG_HOME": linkCfg,
		"XDG_DATA_HOME":   filepath.Join(root, "data"),
		"XDG_CACHE_HOME":  filepath.Join(root, "cache"),
		"AppData":         linkCfg,
		"LocalAppData":    filepath.Join(root, "localappdata"),
	}
	env := hostenv.New(root, vars)
	tokOld, _, exists, err := preferences.UserIfMatch(env)
	if err != nil || !exists {
		t.Fatalf("UserIfMatch(dirA): exists=%v err=%v", exists, err)
	}

	h := protocolHost(t, true, vars, nil)

	// Retarget the logically identical XDG_CONFIG_HOME symlink to dirB (oversized > 1 MiB file).
	if err := os.Remove(linkCfg); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dirB, linkCfg); err != nil {
		t.Fatal(err)
	}

	resp := callUpdate(t, h, true, map[string]any{
		"scope":    "user",
		"set":      map[string]any{"max_sentence_length": 18},
		"if_match": tokOld,
	})
	if gjson.Get(resp, "result.isError").Type != gjson.True {
		t.Fatalf("expected JSON boolean isError=true for retargeted oversized file: %s", resp)
	}
	if got := gjson.Get(resp, "result.structuredContent.code").String(); got != "if_match_mismatch" {
		t.Errorf("structuredContent.code = %q, want if_match_mismatch (resp=%s)", got, resp)
	}
	if gjson.Get(resp, "result.structuredContent.stale_preview").Type != gjson.True {
		t.Errorf("structuredContent.stale_preview = %s, want JSON boolean true", gjson.Get(resp, "result.structuredContent.stale_preview").Raw)
	}
	if text := gjson.Get(resp, "result.content.0.text").String(); !strings.Contains(text, "Nothing was written") {
		t.Errorf("error text missing 'Nothing was written': %q", text)
	}
	if strings.Contains(resp, tokOld) || strings.Contains(h.stderrText(), tokOld) {
		t.Errorf("raw if_match token leaked in response or stderr")
	}

	// Also verify retargeting to a non-directory file (unresolvable ancestor) returns structured mismatch.
	plainFile := filepath.Join(root, "plain-file")
	if err := os.WriteFile(plainFile, []byte("not a dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(linkCfg); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(plainFile, linkCfg); err != nil {
		t.Fatal(err)
	}
	resp2 := callUpdate(t, h, true, map[string]any{
		"scope":    "user",
		"set":      map[string]any{"max_sentence_length": 18},
		"if_match": tokOld,
	})
	if gjson.Get(resp2, "result.isError").Type != gjson.True ||
		gjson.Get(resp2, "result.structuredContent.code").String() != "if_match_mismatch" ||
		gjson.Get(resp2, "result.structuredContent.stale_preview").Type != gjson.True ||
		!strings.Contains(gjson.Get(resp2, "result.content.0.text").String(), "Nothing was written") {
		t.Fatalf("expected structured if_match_mismatch on unresolvable retargeted ancestor: %s", resp2)
	}
	if strings.Contains(resp2, tokOld) || strings.Contains(h.stderrText(), tokOld) {
		t.Errorf("raw if_match token leaked on unresolvable ancestor refusal")
	}

	// Verify neither dirA nor dirB changed.
	if gotA, err := os.ReadFile(fileA); err != nil || string(gotA) != origA {
		t.Errorf("dirA was modified: err=%v got=%q", err, string(gotA))
	}
	if gotB, err := os.ReadFile(fileB); err != nil || len(gotB) != len(oversized) {
		t.Errorf("dirB was modified: err=%v len=%d", err, len(gotB))
	}
}

func TestUpdateTargetValuesExactInt64RoundTrip(t *testing.T) {
	vars := isolated(t)
	home := vars["HOME"]
	env := hostenv.New(home, vars)
	h := protocolHost(t, true, vars, nil)

	tok, userPath, _, err := preferences.UserIfMatch(env)
	if err != nil {
		t.Fatalf("UserIfMatch: %v", err)
	}

	// 1. Guarded (if_match) raw JSON integer 9007199254740993 (2^53 + 1) must survive verbatim.
	guardedParams := fmt.Sprintf(
		`{"name":"update_target_values","arguments":{"scope":"user","set":{"max_sentence_length":9007199254740993,"prose_comparison":0.00125},"if_match":%q}}`,
		tok,
	)
	resp := h.call("tools/call", guardedParams, true)
	if gjson.Get(resp, "result.isError").Bool() {
		t.Fatalf("guarded exact int64 call failed: %s", resp)
	}
	if got := gjson.Get(resp, "result.structuredContent.targets.max_sentence_length.value").Raw; got != "9007199254740993" {
		t.Errorf("structuredContent max_sentence_length.value = %s, want 9007199254740993", got)
	}
	textPayload := gjson.Get(resp, "result.content.0.text").String()
	if got := gjson.Get(textPayload, "targets.max_sentence_length.value").Raw; got != "9007199254740993" {
		t.Errorf("content[0].text max_sentence_length.value = %s, want 9007199254740993", got)
	}
	rawTOML, err := os.ReadFile(userPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	for _, want := range []string{"max_sentence_length = 9007199254740993", "prose_comparison = 0.00125"} {
		if !strings.Contains(string(rawTOML), want) {
			t.Errorf("TOML missing %q:\n%s", want, string(rawTOML))
		}
	}

	// 2. Unguarded call also preserves exact int64 values including MaxInt64.
	unguardedParams := `{"name":"update_target_values","arguments":{"scope":"user","set":{"paragraph_length.max":9223372036854775807}}}`
	resp2 := h.call("tools/call", unguardedParams, true)
	if gjson.Get(resp2, "result.isError").Bool() {
		t.Fatalf("unguarded exact int64 call failed: %s", resp2)
	}
	if got := gjson.Get(resp2, "result.structuredContent.targets.paragraph_length.max.value").Raw; got != "9223372036854775807" {
		t.Errorf("structuredContent paragraph_length.max.value = %s, want 9223372036854775807", got)
	}
	beforeBad, err := os.ReadFile(userPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(beforeBad), "max = 9223372036854775807") {
		t.Errorf("TOML missing max = 9223372036854775807:\n%s", string(beforeBad))
	}

	// 3. Values outside int64 (2^63, huge integer, negative, fraction above 2^53) are rejected without a write.
	for _, badLiteral := range []string{
		"9223372036854775808",
		"99999999999999999999999999999",
		"-1",
		"9007199254740993.5",
	} {
		badParams := fmt.Sprintf(
			`{"name":"update_target_values","arguments":{"scope":"user","set":{"max_sentence_length":%s}}}`,
			badLiteral,
		)
		badResp := h.call("tools/call", badParams, true)
		if !gjson.Get(badResp, "result.isError").Bool() {
			t.Errorf("bad literal %s unexpectedly succeeded: %s", badLiteral, badResp)
		}
		if text := gjson.Get(badResp, "result.content.0.text").String(); !strings.Contains(text, "Nothing was written") {
			t.Errorf("bad literal %s missing 'Nothing was written': %q", badLiteral, text)
		}
		afterBad, err := os.ReadFile(userPath)
		if err != nil {
			t.Fatal(err)
		}
		if string(afterBad) != string(beforeBad) {
			t.Fatalf("TOML mutated after rejected literal %s", badLiteral)
		}
	}
}
