package mcpserver_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver/tuning"
)

func TestTuningIdle(t *testing.T) {
	clock := &reuseClock{}
	h := startHost(t, t.TempDir(), isolated(t), func(cfg *mcpserver.Config) {
		cfg.TuningAfterFunc = func(d time.Duration, f func()) func() bool {
			return clock.AfterFunc(d, f).Stop
		}
		cfg.OpenTuningBrowser = func(string) error { return nil }
	})
	h.call("server/discover", `{}`, true)
	response := h.call("tools/call", `{"name":"start_tuning_session","arguments":{}}`, true)
	page, err := url.Parse(gjson.Get(response, "result.structuredContent.url").String())
	if err != nil || page.Hostname() != "127.0.0.1" {
		t.Fatal("could not start tuning session")
	}
	client := &http.Client{
		Timeout:   2 * time.Second,
		Transport: &http.Transport{DisableKeepAlives: true},
	}
	get := func(u *url.URL, want int) {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, u.String(), nil)
		if err != nil {
			t.Fatal("could not construct tuning request")
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("the listener stopped before the idle deadline (%T)", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != want {
			t.Errorf("got status %d, want %d", resp.StatusCode, want)
		}
	}
	clock.Advance(15 * time.Minute)
	get(page, http.StatusOK)

	// This is just before the refreshed deadline, not the original deadline.
	clock.Advance(30*time.Minute - time.Second)
	denied := *page
	denied.RawQuery = ""
	get(&denied, http.StatusForbidden)

	// The denied request must not extend the lifetime.
	clock.Advance(time.Second)
	conn, err := net.DialTimeout("tcp", page.Host, time.Second)
	if err == nil {
		_ = conn.Close()
		t.Error("the listener still accepted connections after 30 minutes idle")
	}
}

// observedCancel lets the test cancel only after Start sees the second context.
type observedCancel struct {
	context.Context
	seen func()
}

func (c observedCancel) Done() <-chan struct{} {
	c.seen()
	return c.Context.Done()
}

func TestTuningOverlappingStartRespectsCancellation(t *testing.T) {
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	release := sync.OnceFunc(func() { close(releaseFirst) })
	var launches atomic.Int32
	manager := tuning.New(tuning.Config{OpenBrowser: func(string) error {
		if launches.Add(1) == 1 {
			close(firstEntered)
			<-releaseFirst
		}
		return nil
	}})
	t.Cleanup(manager.Close)
	t.Cleanup(release)
	start := func(ctx context.Context) error {
		_, _, err := manager.Start(ctx)
		return err
	}
	first := make(chan error, 1)
	go func() { first <- start(t.Context()) }()
	select {
	case <-firstEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("the first request never reached the launcher")
	}

	// Keep the first opener blocked until the second start returns. Canceling
	// the waiting request must not launch or replace the first browser session.
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	seen := make(chan struct{})
	second := make(chan error, 1)
	go func() {
		second <- start(observedCancel{Context: ctx, seen: sync.OnceFunc(func() { close(seen) })})
	}()
	select {
	case <-seen:
	case <-time.After(2 * time.Second):
		t.Fatal("the overlapping start did not observe its context")
	}
	cancel()
	select {
	case err := <-second:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("the overlapping start did not return cancellation: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the canceled start did not complete")
	}
	release()
	select {
	case err := <-first:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the first request did not complete after the launcher returned")
	}

	// Another start still works. The canceled call must not open a browser.
	if err := start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := launches.Load(); got != 2 {
		t.Errorf("launched %d browser tabs, want one for each uncanceled start", got)
	}
}

func TestTuningInvalidArgumentsStayWithinResultLimits(t *testing.T) {
	h := protocolHost(t, true, isolated(t), nil)
	arguments := `{"` + strings.Repeat("heading ", 3100) + `":null}`
	response := call(t, h, true, "start_tuning_session", arguments)
	if !gjson.Get(response, "result.isError").Bool() {
		t.Fatal("an unknown tuning argument was not reported as a tool error")
	}
	requireWithinLimits(t, response)
}

func TestTuningCancelledCallExportsCancelledOutcome(t *testing.T) {
	rig, wire := newRig()
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	release := sync.OnceFunc(func() { close(releaseFirst) })
	var launches atomic.Int32
	h := protocolHost(t, true, isolated(t), chain(wire, func(cfg *mcpserver.Config) {
		cfg.OpenTuningBrowser = func(string) error {
			if launches.Add(1) == 1 {
				close(firstEntered)
				<-releaseFirst
			}
			return nil
		}
	}))
	t.Cleanup(release)
	send := func(id int) {
		t.Helper()
		line := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"_meta":%s,"name":"start_tuning_session","arguments":{}}}`, id, modernMeta)
		if _, err := h.in.Write([]byte(line + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	send(101)
	select {
	case <-firstEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("the first request did not reach the launcher")
	}
	send(102)
	waitFor(t, "two tuning calls to reach the server", func() bool {
		return sumOf(t, rig.collect(t), metricActive, map[string]string{keyTool: "start_tuning_session"}) == 2
	})
	if _, err := h.in.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":102}}` + "\n")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the cancelled tuning attempt to finish", func() bool { return len(rig.callSpans()) == 1 })
	span := rig.callSpans()[0]
	if got := attrMap(span.Attributes)[keyOutcome]; got != "cancelled" || span.Status.Code != 0 {
		t.Errorf("canceled tuning call: outcome %q, span status %v; want cancelled and an unset status", got, span.Status)
	}
	if got := launches.Load(); got != 1 {
		t.Errorf("browser launches = %d, want one for the uncanceled call", got)
	}
}
