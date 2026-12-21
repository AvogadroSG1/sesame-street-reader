package syntaxsidecar_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

// fakeClock is a controlled clock: nothing fires until the test advances it.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Duration
	timers []*fakeTimer
	made   int
}

type fakeTimer struct {
	clock   *fakeClock
	due     time.Duration
	f       func()
	pending bool
}

func (c *fakeClock) AfterFunc(d time.Duration, f func()) syntaxsidecar.Timer {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{clock: c, due: c.now + d, f: f, pending: true}
	c.timers = append(c.timers, t)
	c.made++
	return t
}

func (t *fakeTimer) Stop() bool {
	t.clock.mu.Lock()
	defer t.clock.mu.Unlock()
	was := t.pending
	t.pending = false
	return was
}

// Fire runs the callback even if the timer was stopped: a callback that had
// already begun when Stop was called.
func (t *fakeTimer) Fire() { t.f() }

// Advance moves time forward and runs every timer that falls due, in order.
func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now += d
	var due []*fakeTimer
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

// Made is how many timers were ever created.
func (c *fakeClock) Made() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.made
}

// Pending is how many timers are armed.
func (c *fakeClock) Pending() int {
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

// Last is the most recently created timer.
func (c *fakeClock) Last() *fakeTimer {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.timers[len(c.timers)-1]
}

// worker is a controlled Sidecar client. It records every batch it is sent.
type worker struct {
	name    string
	caps    sidecar.Capabilities
	mu      sync.Mutex
	batches [][]string
	closed  atomic.Int32
	exited  atomic.Bool
	failAt  error         // returned by the next ParseWithSpans
	hold    chan struct{} // when set, ParseWithSpans waits for it or the context
	started chan struct{} // closed when a held ParseWithSpans begins
	// closeHold, when set, makes Close wait for it. closeStarted is closed once
	// when a Close begins.
	closeHold    chan struct{}
	closeStarted chan struct{}
	closeOnce    sync.Once
}

func fullCaps() sidecar.Capabilities {
	return sidecar.Capabilities{
		Spacy:  sidecar.ModelCapability{Available: true, Model: "spacy"},
		Gliner: sidecar.ModelCapability{Available: true, Model: "gliner"},
	}
}

func degradedCaps() sidecar.Capabilities {
	return sidecar.Capabilities{
		Spacy:  sidecar.ModelCapability{Available: true, Model: "spacy"},
		Gliner: sidecar.ModelCapability{Reason: "GLiNER is not installed"},
	}
}

func (w *worker) ParseWithSpans(ctx context.Context, sentences []string, _, _ [][]sidecar.Span) ([]sidecar.Result, error) {
	w.mu.Lock()
	w.batches = append(w.batches, append([]string(nil), sentences...))
	fail, hold, started := w.failAt, w.hold, w.started
	w.failAt = nil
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
	if fail != nil {
		return nil, fail
	}
	return make([]sidecar.Result, len(sentences)), nil
}

func (w *worker) Capabilities() sidecar.Capabilities { return w.caps }
func (w *worker) Close() error {
	if w.closeStarted != nil {
		w.closeOnce.Do(func() { close(w.closeStarted) })
	}
	if w.closeHold != nil {
		<-w.closeHold
	}
	w.closed.Add(1)
	return nil
}
func (w *worker) Exited() bool { return w.exited.Load() }
func (w *worker) Batches() [][]string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([][]string(nil), w.batches...)
}
func (w *worker) IsClosed() bool { return w.closed.Load() > 0 }

// privateWorker is a Sidecar subprocess owned by one server.
type privateWorker struct{ *worker }

func (privateWorker) Private() bool { return true }

// daemonWorker is a connection to the shared daemon: it is not private.
type daemonWorker struct{ *worker }

// pool hands out workers and records each connection.
type pool struct {
	t       *testing.T
	private bool
	mu      sync.Mutex
	workers []*worker
	configs []sidecar.Config
	// closedAtConnect[i] is how many earlier workers were closed when connection i began.
	closedAtConnect []int
	caps            sidecar.Capabilities
	block           chan struct{} // when set, Connect waits for it or the context
	err             error
}

func newPool(t *testing.T, private bool) *pool {
	return &pool{t: t, private: private, caps: fullCaps()}
}

func (p *pool) Connect(ctx context.Context, cfg sidecar.Config) (syntaxsidecar.Client, error) {
	p.mu.Lock()
	closed := 0
	for _, w := range p.workers {
		if w.IsClosed() {
			closed++
		}
	}
	p.closedAtConnect = append(p.closedAtConnect, closed)
	p.configs = append(p.configs, cfg)
	block, err, caps := p.block, p.err, p.caps
	p.mu.Unlock()
	if block != nil {
		select {
		case <-block:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if err != nil {
		return nil, err
	}
	w := &worker{name: "worker", caps: caps}
	p.mu.Lock()
	p.workers = append(p.workers, w)
	p.mu.Unlock()
	if p.private {
		return privateWorker{w}, nil
	}
	return daemonWorker{w}, nil
}

func (p *pool) Connections() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.configs)
}

func (p *pool) Worker(i int) *worker {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.workers[i]
}

func (p *pool) Config(i int) sidecar.Config {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.configs[i]
}

// transports runs one test body on both transports.
func transports(t *testing.T, body func(t *testing.T, private bool)) {
	for _, tc := range []struct {
		name    string
		private bool
	}{{"unix daemon", false}, {"private stdio", true}} {
		t.Run(tc.name, func(t *testing.T) { body(t, tc.private) })
	}
}

// target builds a call for the given pool.
func target(p *pool, revision string) syntaxsidecar.Target {
	return syntaxsidecar.Target{
		Config:  sidecar.Config{Python: "/venv/bin/python", Revision: revision},
		Connect: p.Connect,
	}
}

func newReuse(clock *fakeClock) *syntaxsidecar.Reuse {
	return syntaxsidecar.NewReuse(syntaxsidecar.ReuseOptions{Clock: clock})
}

// acquired is the outcome of an Acquire running in its own goroutine.
type acquired struct {
	client syntaxsidecar.Client
	err    error
}

// acquireAsync starts Acquire and returns where its outcome will arrive.
func acquireAsync(ctx context.Context, r *syntaxsidecar.Reuse, tgt syntaxsidecar.Target) <-chan acquired {
	out := make(chan acquired, 1)
	go func() {
		client, err := r.Acquire(ctx, tgt)
		out <- acquired{client, err}
	}()
	return out
}

// waitFor polls cond until it holds.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

// outcome receives from ch or fails.
func outcome(t *testing.T, ch <-chan acquired) acquired {
	t.Helper()
	select {
	case got := <-ch:
		return got
	case <-time.After(10 * time.Second):
		t.Fatal("the call never returned")
		return acquired{}
	}
}

// notReturned fails if ch already has an outcome.
func notReturned(t *testing.T, what string, ch <-chan acquired) {
	t.Helper()
	select {
	case got := <-ch:
		t.Fatalf("%s returned early: %v", what, got.err)
	default:
	}
}

func mustAcquire(t *testing.T, r *syntaxsidecar.Reuse, tgt syntaxsidecar.Target) syntaxsidecar.Client {
	t.Helper()
	client, err := r.Acquire(context.Background(), tgt)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	return client
}

func parse(t *testing.T, client syntaxsidecar.Client, sentences ...string) {
	t.Helper()
	if _, err := client.ParseWithSpans(context.Background(), sentences, nil, nil); err != nil {
		t.Fatalf("ParseWithSpans: %v", err)
	}
}

func isUnavailable(err error) (string, bool) {
	var unavailable *syntaxsidecar.UnavailableError
	if errors.As(err, &unavailable) {
		return unavailable.Reason, true
	}
	return "", false
}
