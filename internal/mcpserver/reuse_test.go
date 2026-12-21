package mcpserver_test

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

// reuseClock is a controlled clock: nothing fires until the test advances it.
type reuseClock struct {
	mu     sync.Mutex
	now    time.Duration
	timers []*reuseTimer
}

type reuseTimer struct {
	clock   *reuseClock
	due     time.Duration
	f       func()
	pending bool
}

func (c *reuseClock) AfterFunc(d time.Duration, f func()) syntaxsidecar.Timer {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &reuseTimer{clock: c, due: c.now + d, f: f, pending: true}
	c.timers = append(c.timers, t)
	return t
}

func (t *reuseTimer) Stop() bool {
	t.clock.mu.Lock()
	defer t.clock.mu.Unlock()
	was := t.pending
	t.pending = false
	return was
}

func (c *reuseClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now += d
	var due []*reuseTimer
	for _, t := range c.timers {
		if t.pending && t.due <= c.now {
			t.pending = false
			due = append(due, t)
		}
	}
	c.mu.Unlock()
	for _, t := range due {
		t.f()
	}
}

func (c *reuseClock) Pending() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, t := range c.timers {
		if t.pending {
			n++
		}
	}
	return n
}

// reuseWorker is a controlled private Sidecar child. It records each batch and
// can hold one until released.
type reuseWorker struct {
	mu      sync.Mutex
	batches [][]string
	hold    chan struct{}
	started chan struct{}
	closed  atomic.Bool
}

func (w *reuseWorker) ParseWithSpans(ctx context.Context, sentences []string, _, _ [][]sidecar.Span) ([]sidecar.Result, error) {
	w.mu.Lock()
	w.batches = append(w.batches, append([]string(nil), sentences...))
	hold, started := w.hold, w.started
	w.hold, w.started = nil, nil
	w.mu.Unlock()
	if started != nil {
		close(started)
	}
	if hold != nil {
		select {
		case <-hold:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	out := make([]sidecar.Result, len(sentences))
	for i, sentence := range sentences {
		out[i] = sidecar.Result{TUnits: []sidecar.TUnit{{Clauses: 1, Start: 0, End: len([]rune(sentence))}}}
	}
	return out, nil
}
func (w *reuseWorker) Capabilities() sidecar.Capabilities { return bothModels }
func (w *reuseWorker) Close() error                       { w.closed.Store(true); return nil }
func (w *reuseWorker) Private() bool                      { return true }
func (w *reuseWorker) Batches() [][]string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([][]string(nil), w.batches...)
}

// reuseWorkers hands out reuseWorkers and counts the connections.
type reuseWorkers struct {
	mu      sync.Mutex
	workers []*reuseWorker
}

func (r *reuseWorkers) connect(context.Context, sidecar.Config) (syntaxsidecar.Client, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	w := &reuseWorker{}
	r.workers = append(r.workers, w)
	return w, nil
}

func (r *reuseWorkers) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.workers)
}

func (r *reuseWorkers) at(i int) *reuseWorker {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.workers[i]
}

// memorySession serves an in-process server to an SDK client.
func memorySession(t *testing.T, vars map[string]string, tune func(*mcpserver.Config)) (*mcpserver.Server, *mcp.ClientSession) {
	t.Helper()
	cfg := mcpserver.Config{
		Version: "test", Env: hostenv.New(t.TempDir(), vars), StartDir: t.TempDir(),
		Executable: filepath.Join(t.TempDir(), "ssr"),
	}
	tune(&cfg)
	server := mcpserver.New(cfg)
	serverEnd, clientEnd := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	serverSession, err := server.MCP().Connect(ctx, serverEnd, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	session, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "1"}, nil).Connect(ctx, clientEnd, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	t.Cleanup(server.Close)
	return server, session
}

// measureText calls a measurement tool on inline text and returns the structured
// result as JSON.
func measureText(ctx context.Context, session *mcp.ClientSession, tool, text string) (string, error) {
	args := map[string]any{"text": text}
	if tool == "measure_sections" {
		args["sections"] = []int{0}
	}
	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return "", err
	}
	if res.IsError {
		return "", fmt.Errorf("tool error: %v", res.Content)
	}
	raw, err := json.Marshal(res.StructuredContent)
	return string(raw), err
}

func TestSuccessiveMeasurementsReuseOneWarmChildAndMeasureEachDocumentAgain(t *testing.T) {
	vars, root := setupVars(t, "never")
	writeInterpreter(root)
	workers := &reuseWorkers{}
	_, session := memorySession(t, vars, func(cfg *mcpserver.Config) {
		cfg.Connect = workers.connect
		cfg.ReuseClock = &reuseClock{}
	})
	first, err := measureText(context.Background(), session, "measure_document", "# One\n\nFirst sentence here. Second sentence follows.\n")
	if err != nil {
		t.Fatal(err)
	}
	second, err := measureText(context.Background(), session, "measure_sections", "# Two\n\nOnly one sentence.\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := gjson.Get(first, "document.sentences").Int(); got != 2 {
		t.Fatalf("first Document has %d sentences, want 2", got)
	}
	if got := gjson.Get(second, "sections.0.section.sentences").Int(); got != 1 {
		t.Fatalf("second Document has %d sentences, want 1: nothing of the first may survive", got)
	}
	if workers.count() != 1 {
		t.Fatalf("connections = %d, want one warm child for two measurements", workers.count())
	}
	batches := workers.at(0).Batches()
	if len(batches) != 2 || len(batches[0]) != 2 || len(batches[1]) != 1 || !strings.Contains(batches[1][0], "Only one sentence") {
		t.Fatalf("the child saw %q, want each Document sent again in full", batches)
	}
	if workers.at(0).closed.Load() {
		t.Fatal("the idle child was closed between calls")
	}
}

func TestAMeasurementThatCannotGetItsTurnReturnsGoMetricsWithABusyReasonAfterTwentyFiveSeconds(t *testing.T) {
	vars, root := setupVars(t, "never")
	writeInterpreter(root)
	workers := &reuseWorkers{}
	clock := &reuseClock{}
	_, session := memorySession(t, vars, func(cfg *mcpserver.Config) {
		cfg.Connect = workers.connect
		cfg.ReuseClock = clock
	})
	// Warm the child, then hold its next batch.
	if _, err := measureText(context.Background(), session, "measure_document", "# T\n\nWarm up the child.\n"); err != nil {
		t.Fatal(err)
	}
	worker := workers.at(0)
	worker.hold, worker.started = make(chan struct{}), make(chan struct{})
	started, hold := worker.started, worker.hold

	type outcome struct {
		result string
		err    error
	}
	active := make(chan outcome, 1)
	go func() {
		out, err := measureText(context.Background(), session, "measure_document", "# T\n\nThe active call is slow.\n")
		active <- outcome{out, err}
	}()
	<-started
	queued := make(chan outcome, 1)
	go func() {
		out, err := measureText(context.Background(), session, "measure_document", "# T\n\nThe queued call waits. It never gets a turn.\n")
		queued <- outcome{out, err}
	}()
	deadline := time.Now().Add(10 * time.Second)
	for clock.Pending() == 0 { // the queued call has joined and armed its wait
		if time.Now().After(deadline) {
			t.Fatal("the second call never queued")
		}
		time.Sleep(time.Millisecond)
	}
	clock.Advance(25 * time.Second)

	var got outcome
	select {
	case got = <-queued:
	case <-time.After(10 * time.Second):
		t.Fatal("the queued call did not return after 25 seconds")
	}
	if got.err != nil {
		t.Fatal(got.err)
	}
	reason := gjson.Get(got.result, "setup.models.spacy.reason").String()
	if !strings.Contains(reason, "busy") {
		t.Fatalf("model reason = %q, want a busy reason", reason)
	}
	if words := gjson.Get(got.result, "document.words").Int(); words != 9 {
		t.Fatalf("the Go metrics are missing or wrong: words = %d, want 9 (the heading and eight words)", words)
	}
	if gjson.Get(got.result, "document.mean_t_unit_length.status").String() != "unavailable" {
		t.Fatalf("a model metric was reported without a worker: %s", gjson.Get(got.result, "document.mean_t_unit_length").Raw)
	}
	if worker.closed.Load() {
		t.Fatal("the busy call's timeout closed the active worker")
	}
	close(hold)
	finished := <-active
	if finished.err != nil {
		t.Fatal(finished.err)
	}
	if gjson.Get(finished.result, "document.mean_t_unit_length.status").String() != "ok" {
		t.Fatal("the active call lost its model metrics")
	}
	if workers.count() != 1 {
		t.Fatalf("connections = %d, want the same child throughout", workers.count())
	}
}

func TestARepairPublishedAtTheSamePathReplacesTheWarmChild(t *testing.T) {
	vars, root := setupVars(t, "never")
	writeInterpreter(root)
	workers := &reuseWorkers{}
	revisions := make(chan string, 4)
	_, session := memorySession(t, vars, func(cfg *mcpserver.Config) {
		cfg.Connect = func(ctx context.Context, c sidecar.Config) (syntaxsidecar.Client, error) {
			revisions <- c.Revision
			return workers.connect(ctx, c)
		}
		cfg.ReuseClock = &reuseClock{}
	})
	measure := func() {
		t.Helper()
		if _, err := measureText(context.Background(), session, "measure_document", "# T\n\nA short one.\n"); err != nil {
			t.Fatal(err)
		}
	}
	measure()
	measure()
	if workers.count() != 1 {
		t.Fatalf("an unchanged Sidecar started %d children, want 1", workers.count())
	}
	run, err := sidecarsetup.Begin(root) // a repair: same interpreter path, new revision
	if err != nil {
		t.Fatal(err)
	}
	if err := run.Complete(nil); err != nil {
		t.Fatal(err)
	}
	measure()
	if workers.count() != 2 || !workers.at(0).closed.Load() {
		t.Fatalf("after a repair: %d children, old closed = %v; want the warm child replaced", workers.count(), workers.at(0).closed.Load())
	}
	if first, _, second := <-revisions, "", <-revisions; first != "" || second != "1" {
		t.Fatalf("revisions seen by the worker start = %q then %q, want none then 1", first, second)
	}
}

func TestNoSidecarIsStartedWhileSetupOwnsTheRootAndTheGoMetricsStayWhole(t *testing.T) {
	vars, root := setupVars(t, "never")
	writeInterpreter(root)
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	defer run.Finish(nil)
	workers := &reuseWorkers{}
	_, session := memorySession(t, vars, func(cfg *mcpserver.Config) { cfg.Connect = workers.connect })
	got, err := measureText(context.Background(), session, "measure_document", "# T\n\nA short one.\n")
	if err != nil {
		t.Fatal(err)
	}
	if workers.count() != 0 {
		t.Fatal("a Sidecar was started during setup at that root")
	}
	if stage := gjson.Get(got, "setup.stage").String(); stage != "installing" {
		t.Fatalf("stage = %q, want installing", stage)
	}
	if gjson.Get(got, "document.words").Int() == 0 {
		t.Fatal("the Go metrics were lost")
	}
}

func TestStoppingTheServerReapsItsChildAndLeavesAnInstallerAlone(t *testing.T) {
	vars, root := setupVars(t, "never")
	writeInterpreter(root)
	workers := &reuseWorkers{}
	server, session := memorySession(t, vars, func(cfg *mcpserver.Config) {
		cfg.Connect = workers.connect
		cfg.ReuseClock = &reuseClock{}
	})
	if _, err := measureText(context.Background(), session, "measure_document", "# T\n\nA short one.\n"); err != nil {
		t.Fatal(err)
	}
	run, err := sidecarsetup.Begin(root) // an installer that belongs to nobody here
	if err != nil {
		t.Fatal(err)
	}
	defer run.Finish(nil)
	server.Close()
	if !workers.at(0).closed.Load() {
		t.Fatal("the owned child was not reaped on exit")
	}
	if snap, err := sidecarsetup.Status(root); err != nil || !snap.Live {
		t.Fatalf("stopping the server disturbed the installer: %+v, %v", snap, err)
	}
	if _, err := measureText(context.Background(), session, "measure_document", "# T\n\nAfter the stop.\n"); err != nil {
		t.Fatalf("a call after the stop must still return Go metrics: %v", err)
	}
}
