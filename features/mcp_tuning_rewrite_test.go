//go:build unix

package features

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tidwall/gjson"
)

func TestTuningRewriteRoundTrip(t *testing.T) {
	root := t.TempDir()
	w := &world{
		work:   t.TempDir(),
		config: t.TempDir(),
		env: []string{
			"PATH=" + root,
			"SESAME_MCP_AUTO_INSTALL=never",
			"SESAME_SIDECAR_PYTHON=" + filepath.Join(root, "unavailable-python"),
			"SESAME_SIDECAR_NO_DAEMON=1",
		},
	}
	if err := w.startMCP(binary); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.stopMCP)
	if err := w.hostDiscovers(); err != nil {
		t.Fatal(err)
	}
	call := func(name string, args map[string]any, wantError bool) gjson.Result {
		t.Helper()
		params, err := json.Marshal(map[string]any{"name": name, "arguments": args})
		if err != nil {
			t.Fatal(err)
		}
		line, err := w.call("tools/call", string(params))
		if err != nil {
			t.Fatal(err)
		}
		if err := gjson.Get(line, "error"); err.Exists() {
			t.Fatalf("%s returned a JSON-RPC error: %s", name, err.Get("message").String())
		}
		if got := gjson.Get(line, "result.isError").Bool(); got != wantError {
			t.Fatalf("%s: isError = %t, want %t", name, got, wantError)
		}
		return gjson.Get(line, "result.structuredContent")
	}
	started := call("start_tuning_session", map[string]any{}, false)
	page, err := url.Parse(started.Get("url").String())
	if err != nil || page.Hostname() != "127.0.0.1" || page.Query().Get("token") == "" {
		t.Fatal("tuning session did not return an authenticated loopback URL")
	}
	sess, err := w.session()
	if err != nil {
		t.Fatal(err)
	}
	park := func(id int) {
		t.Helper()
		params := withModernMeta(`{"name":"await_tuning_action","arguments":{"timeout_ms":2500}}`, sess.caps)
		if err := sess.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":%s}`, id, params)); err != nil {
			t.Fatal(err)
		}
	}

	// A short actual expiry verifies the wait path without sleeping for its 45s default.
	expired := call("await_tuning_action", map[string]any{"timeout_ms": 15}, false)
	if expired.Get("status").String() != "timeout" {
		t.Fatal("an idle wait did not report timeout")
	}
	client := &http.Client{Timeout: 6 * time.Second}
	request := func(method, route, body string, want int) *http.Response {
		t.Helper()
		address := *page
		address.Path = route
		req, err := http.NewRequestWithContext(t.Context(), method, address.String(), strings.NewReader(body))
		if err != nil {
			t.Fatal("could not construct tuning HTTP request")
		}
		if method == http.MethodPost {
			req.Header.Set("Origin", page.Scheme+"://"+page.Host)
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s failed (%T)", method, route, err)
		}
		t.Cleanup(func() { _ = resp.Body.Close() })
		if resp.StatusCode != want {
			t.Fatalf("%s %s: HTTP %d, want %d", method, route, resp.StatusCode, want)
		}
		return resp
	}
	stream := request(http.MethodGet, "/events", "", http.StatusOK)
	scan := bufio.NewScanner(stream.Body)
	scan.Buffer(make([]byte, 4096), 256<<10)
	var streamEventID string
	nextState := func(status string) gjson.Result {
		t.Helper()
		for scan.Scan() {
			text := scan.Text()
			if id, ok := strings.CutPrefix(text, "id: "); ok {
				streamEventID = id
			}
			line, ok := strings.CutPrefix(text, "data: ")
			if ok && gjson.Get(line, "status").String() == status {
				return gjson.Parse(line)
			}
		}
		t.Fatalf("no %q state arrived over SSE", status)
		return gjson.Result{}
	}
	trigger := func() gjson.Result {
		t.Helper()
		resp := request(http.MethodPost, "/rewrite", `{"goals":{"mean_sentence_length":15}}`, http.StatusAccepted)
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal("could not read rewrite acknowledgement")
		}
		_ = resp.Body.Close()
		return gjson.ParseBytes(data)
	}
	actionOf := func(reply gjson.Result) gjson.Result {
		t.Helper()
		action := reply.Get("action")
		if reply.Get("status").String() != "action" || action.Get("id").String() == "" || action.Get("kind").String() != "rewrite" || action.Get("goals.mean_sentence_length").Float() != 15 {
			t.Fatal("the agent did not receive a rewrite action with the reader's goal")
		}
		return action
	}
	request(http.MethodPost, "/rewrite", `{"goals":{"mean_sentence_length":null}}`, http.StatusBadRequest)
	if result := call("await_tuning_action", map[string]any{"timeout_ms": 15}, false); result.Get("status").String() != "timeout" {
		t.Fatal("an invalid goal changed the rewrite queue")
	}
	park(101)
	nextState("listening")
	trigger()
	line, err := sess.await(101)
	if err != nil {
		t.Fatal(err)
	}
	action := actionOf(gjson.Get(line, "result.structuredContent"))
	original := action.Get("original").String()
	id := action.Get("id").String()
	if !strings.HasPrefix(original, "# Booking a study room at Maple Library\n") || !strings.Contains(original, "Cedar") || !strings.Contains(original, "projector") {
		t.Fatal("the agent did not receive the unchanged Maple Library Markdown")
	}
	unacknowledged := actionOf(call("await_tuning_action", map[string]any{"timeout_ms": 2500}, false))
	if unacknowledged.Get("id").String() != id || unacknowledged.Get("original").String() != original {
		t.Fatal("an unanswered rewrite could not be recovered before the first publish")
	}
	rejectOversize := func(actionID string) {
		t.Helper()
		// The score preview keeps only the first few words. A few very long
		// terms hit the MCP result cap without reaching the Document limit.
		longSentence := "# A long entry\n\n" + strings.TrimSpace(strings.Repeat(strings.Repeat("library", 600)+" ", 6)) + "."
		params := fmt.Sprintf(`{"name":"publish_tuning_try","arguments":{"action_id":%q,"pass":1,"markdown":%q}}`, actionID, longSentence)
		line, err := w.call("tools/call", params)
		if err != nil {
			t.Fatal(err)
		}
		reported := gjson.Get(line, "result.content.0.text").String() + gjson.Get(line, "error.message").String()
		if !strings.Contains(reported, "too large") {
			t.Fatal("the oversized score result did not return a size error")
		}
		nextState("measuring")
		nextState("publish_rejected")
	}
	rejectOversize(id)

	openings := []string{
		"When your group needs a study room, start the three-part booking process at the Maple Library desk.",
		"Start at the Maple Library desk for a group study room. Booking has three parts.",
		"Need a study room for your group? Start at the Maple Library desk. Booking has three parts.",
	}
	const originalOpening = "Start at the Maple Library desk when your group needs a study room. The booking process has three parts."
	var previousScore float64
	for i, opening := range openings {
		pass := i + 1
		heading := fmt.Sprintf("Maple Library room bookings: pass %d", pass)
		markdown := strings.Replace(original, "Booking a study room at Maple Library", heading, 1)
		markdown = strings.Replace(markdown, originalOpening, opening, 1)
		expected := call("measure_document", map[string]any{"text": markdown}, false).Get("document.mean_sentence_length")
		if expected.Type != gjson.Number || i > 0 && expected.Float() == previousScore {
			t.Fatalf("pass %d did not give the test a distinct independently measured score", pass)
		}
		previousScore = expected.Float()
		published := call("publish_tuning_try", map[string]any{"action_id": id, "pass": pass, "markdown": markdown}, false)
		if pending := nextState("measuring"); int(pending.Get("pass").Int()) != pass {
			t.Fatalf("SSE progress did not identify pass %d", pass)
		}
		measured := nextState("measured")
		score := measured.Get("scores.mean_sentence_length")
		if int(measured.Get("pass").Int()) != pass || measured.Get("goals.mean_sentence_length").Float() != 15 || score.Type != gjson.Number || score.Float() != expected.Float() {
			t.Fatalf("pass %d: got score %v, want the submitted prose's score %v, separate from the goal", pass, score, expected)
		}
		if measured.Get("scores.entity_layer_churn.status").String() != "unavailable" || published.Get("scores.mean_sentence_length").Float() != score.Float() {
			t.Fatalf("pass %d: tool and page disagree or model absence was not reported", pass)
		}
		if measured.Get("markdown").String() != markdown {
			t.Fatalf("pass %d: SSE did not carry the entire selected rewrite", pass)
		}
	}
	call("publish_tuning_try", map[string]any{"action_id": id, "pass": 4, "markdown": original}, true)

	// With no parked agent, the next rewrite is queued and recoverable from chat.
	accepted := trigger()
	queued := nextState("queued")
	if nudge := queued.Get("chat_nudge").String(); strings.TrimSpace(nudge) == "" || strings.Contains(nudge, page.Query().Get("token")) {
		t.Fatal("an unparked request did not offer a safe copyable chat nudge")
	}
	if revision := accepted.Get("event_id"); revision.Uint() == 0 || revision.Raw != streamEventID {
		t.Fatal("rewrite acknowledgement did not identify the queued SSE revision")
	}
	recovered := actionOf(call("await_tuning_action", map[string]any{"timeout_ms": 2500}, false))
	if recovered.Get("id").String() == id || recovered.Get("original").String() != original {
		t.Fatal("retry did not create a fresh action starting from the untouched Original")
	}
	if accepted.Get("action_id").String() != recovered.Get("id").String() {
		t.Fatal("queued acknowledgement identified a different action from the one the agent received")
	}
	recoveredID := recovered.Get("id").String()
	rejectOversize(recoveredID)
	trigger()
	fresh := actionOf(call("await_tuning_action", map[string]any{"timeout_ms": 2500}, false))
	if fresh.Get("id").String() == recoveredID || fresh.Get("original").String() != original {
		t.Fatal("a rejected first pass prevented the reader from starting a fresh rewrite")
	}
	if err := w.serverStopsCleanly(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.stderr, "Maple Library room bookings: pass") || strings.Contains(w.stderr, page.Query().Get("token")) {
		t.Fatal("diagnostics included private tuning content")
	}
	for _, dir := range []string{w.work, w.config} {
		files, err := os.ReadDir(dir)
		if err != nil || len(files) != 0 {
			t.Fatal("tuning created a working or preferences file")
		}
	}
}
