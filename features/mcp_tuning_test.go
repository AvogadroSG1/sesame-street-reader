//go:build unix

package features

import (
	"bufio"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tidwall/gjson"
)

func TestTuningSession(t *testing.T) {
	root := t.TempDir()
	w := &world{work: filepath.Join(root, "work"), config: filepath.Join(root, "config")}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	openerOutput := filepath.Join(root, "browser-url")
	const openerScript = `#!/bin/sh
printf 'unexpected launcher stdout\n'
printf 'unexpected launcher stderr\n' >&2
printf '%s' "$1" > "$SSR_OPENER_OUTPUT.tmp"
exec /bin/mv "$SSR_OPENER_OUTPUT.tmp" "$SSR_OPENER_OUTPUT"
`
	for _, dir := range []string{w.work, w.config} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, opener), []byte(openerScript), 0o700); err != nil {
		t.Fatal(err)
	}
	w.env = []string{"PATH=" + root, "SSR_OPENER_OUTPUT=" + openerOutput}
	if err := w.startMCP(binary); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.stopMCP)
	if err := w.hostDiscovers(); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{
		Timeout:   3 * time.Second,
		Transport: &http.Transport{DisableKeepAlives: true},
	}
	var tokens []string
	start := func() *url.URL {
		t.Helper()
		response, err := w.call("tools/call", `{"name":"start_tuning_session","arguments":{}}`)
		if err != nil {
			t.Fatal(err)
		}
		if gjson.Get(response, "result.isError").Bool() || gjson.Get(response, "error").Exists() {
			t.Fatalf("start_tuning_session was not accepted: %s", gjson.Get(response, "error.message").String()+gjson.Get(response, "result.content.0.text").String())
		}
		raw := gjson.Get(response, "result.structuredContent.url").String()
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.Port() == "0" {
			t.Fatal("start did not return an allocated loopback URL")
		}
		token := u.Query().Get("token")
		if token == "" {
			t.Fatal("the URL did not carry a session token")
		}
		for _, previous := range tokens {
			if token == previous {
				t.Fatal("start reused a token from a previous session")
			}
		}
		tokens = append(tokens, token)
		beforeDeadline(t, "default browser received the same URL", func() bool {
			got, err := os.ReadFile(openerOutput)
			return err == nil && string(got) == raw
		})
		return u
	}
	request := func(method string, u *url.URL, host, origin string) *http.Response {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, u.String(), nil)
		if err != nil {
			t.Fatal("could not construct HTTP request")
		}
		if host != "" {
			req.Host = host
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s failed (%T)", method, u.Path, err)
		}
		t.Cleanup(func() { _ = resp.Body.Close() })
		return resp
	}
	closed := func(u *url.URL) {
		t.Helper()
		beforeDeadline(t, "listener stopped serving", func() bool {
			resp, err := client.Get(u.String())
			if err == nil {
				_ = resp.Body.Close()
			}
			return err != nil
		})
	}

	first := start()
	page := request(http.MethodGet, first, "", "")
	text, err := io.ReadAll(page.Body)
	if err != nil || page.StatusCode != http.StatusOK || !strings.Contains(string(text), "Booking a study room at Maple Library") || !strings.Contains(string(text), "Cedar") || !strings.Contains(string(text), "projector") {
		t.Fatal("authorized page did not show the Maple Library Original with the Cedar projector fact")
	}
	for _, tc := range []struct {
		name, host, origin, query string
	}{
		{name: "missing token"},
		{name: "invalid token", query: "token=not-a-session-token"},
		{name: "wrong host", host: "different.example", query: first.RawQuery},
		{name: "wrong origin", origin: "https://different.example", query: first.RawQuery},
	} {
		denied := *first
		denied.RawQuery = tc.query
		resp := request(http.MethodGet, &denied, tc.host, tc.origin)
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s: got status %d, want 403", tc.name, resp.StatusCode)
		}
	}

	events := *first
	events.Path = "/events"
	checkReplacement := func(stream *http.Response, wantReady bool) {
		t.Helper()
		if stream.StatusCode != http.StatusOK || !strings.HasPrefix(stream.Header.Get("Content-Type"), "text/event-stream") {
			t.Fatalf("the old page could not subscribe to session events: HTTP %d", stream.StatusCode)
		}
		frames := bufio.NewScanner(stream.Body)
		var ready, replaced bool
		for frames.Scan() {
			if frames.Text() == "event: ready" {
				ready = true
			}
			if strings.HasPrefix(frames.Text(), "data:") && strings.Contains(frames.Text(), "Session replaced") {
				replaced = true
			}
		}
		if !replaced || frames.Err() != nil {
			t.Fatal("replacement did not notify the old tab before closing its event stream")
		}
		if ready != wantReady {
			t.Errorf("replacement stream readiness = %v, want %v; retired pages must not activate controls", ready, wantReady)
		}
	}
	stream := request(http.MethodGet, &events, "", "")
	second := start()
	// Another tab may have the old page but still be connecting to its event stream.
	lateStream := request(http.MethodGet, &events, "", "")
	checkReplacement(stream, true)
	checkReplacement(lateStream, false)
	closed(first)

	closeURL := *second
	closeURL.Path = "/close"
	if resp := request(http.MethodPost, &closeURL, "", second.Scheme+"://"+second.Host); resp.StatusCode != http.StatusOK {
		t.Fatalf("explicit close: got status %d, want 200", resp.StatusCode)
	}
	closed(second)
	third := start()
	if err := w.serverStopsCleanly(); err != nil {
		t.Fatal(err)
	}
	closed(third)
	if err := w.stdoutIsOnlyJSONRPC(); err != nil {
		t.Fatal("browser launch disrupted the JSON-RPC stream")
	}
	diagnostics := w.stderr
	for _, secret := range append(tokens, "Booking a study room at Maple Library", "unexpected launcher stderr") {
		if strings.Contains(diagnostics, secret) {
			t.Error("diagnostics included launch output or private session data")
		}
	}
	for _, dir := range []string{w.config, w.work} {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 0 {
			t.Error("a read-only tuning session created configuration or project files")
		}
	}
}

func beforeDeadline(t *testing.T, description string, observe func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if observe() {
			return
		}
		if !time.Now().Before(deadline) {
			t.Fatalf("timed out waiting until %s", description)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
