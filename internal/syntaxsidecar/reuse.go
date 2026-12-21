package syntaxsidecar

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
)

// The limits of one server's Sidecar use. Decision 20 fixes both.
const (
	// QueueWait is how long a call waits for its turn before it returns the Go
	// metrics with a busy reason. It starts when the call joins the queue.
	QueueWait = 25 * time.Second
	// PrivateIdle is how long a healthy private child stays loaded once Sidecar
	// work ends. The timer is fixed: it is not the daemon's idle timeout.
	PrivateIdle = 10 * time.Minute
)

// UnavailableError says the Sidecar was deliberately not used for a call. The
// Go metrics still run and the dependent metrics report Reason.
type UnavailableError struct{ Reason string }

func (e *UnavailableError) Error() string { return e.Reason }

// Timer is a pending call of a function. *time.Timer satisfies it.
type Timer interface{ Stop() bool }

// Clock starts timers. Tests replace it so no test waits out 25 seconds or ten
// minutes.
type Clock interface {
	AfterFunc(d time.Duration, f func()) Timer
}

type realClock struct{}

func (realClock) AfterFunc(d time.Duration, f func()) Timer { return time.AfterFunc(d, f) }

// ReuseOptions configures a Reuse. Zero values select the decision's limits and
// the real clock.
type ReuseOptions struct {
	Clock     Clock
	QueueWait time.Duration
	Idle      time.Duration
}

// Target is one call's need of the Sidecar.
type Target struct {
	// Config is resolved afresh for the call: interpreter, model cache and
	// managed revision.
	Config sidecar.Config
	// Refresh, when set, returns Config with the managed revision read afresh. A
	// call that queued runs it when it is admitted, so a repair that finished
	// during the wait is seen before a worker is chosen or connected.
	Refresh func(sidecar.Config) sidecar.Config
	// Live reports whether an installer owns the managed root. Nil means never.
	Live func() bool
	// Connect starts or dials a worker. It runs only when the call holds the turn.
	Connect func(context.Context, sidecar.Config) (Client, error)
}

// privateClient is a client that owns a subprocess. Only these are kept between
// calls. A connection to the shared daemon is never kept.
type privateClient interface{ Private() bool }

// exitReporter is a client that can say its subprocess has exited.
type exitReporter interface{ Exited() bool }

// Reuse grants one measurement at a time exclusive use of the Sidecar for one
// server and keeps one healthy private child between measurements. It never
// keeps a Document, a parse result or an index.
type Reuse struct {
	clock     Clock
	queueWait time.Duration
	idleTTL   time.Duration

	connecting sync.WaitGroup

	ctx    context.Context
	cancel context.CancelFunc

	mu       sync.Mutex
	closed   bool
	active   *lease
	held     bool // a call holds the turn
	queue    []*waiter
	idle     *child
	idleGen  uint64
	idleTime Timer
	// retiring counts idle children whose timer removed them from tracking and
	// whose Close has not returned. retired is signalled when it falls.
	retiring int
	retired  *sync.Cond
}

// child is a private subprocess kept between calls.
type child struct {
	client   Client
	key      string
	revision string
	caps     sidecar.Capabilities
}

// safeDuringSetup reports whether the child needs no reads from files an
// installer may be changing. A private child loads its models once, before its
// ready line, and never again, so any child that became ready qualifies. A child
// that is not ready never reaches the pool.
func (c *child) safeDuringSetup() bool { return c.caps.Spacy.Available }

// degraded reports whether a model it could use is missing.
func (c *child) degraded() bool { return !c.caps.Spacy.Available || !c.caps.Gliner.Available }

type waiter struct {
	granted chan struct{} // closed, under Reuse.mu, when the call gets the turn
	expired chan struct{} // closed when the queue wait ends; nil when never queued
}

// NewReuse returns a Reuse with no worker.
func NewReuse(opts ReuseOptions) *Reuse {
	r := &Reuse{clock: opts.Clock, queueWait: opts.QueueWait, idleTTL: opts.Idle}
	if r.clock == nil {
		r.clock = realClock{}
	}
	if r.queueWait <= 0 {
		r.queueWait = QueueWait
	}
	if r.idleTTL <= 0 {
		r.idleTTL = PrivateIdle
	}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	r.retired = sync.NewCond(&r.mu)
	return r
}

func busyReason(wait time.Duration) string {
	return fmt.Sprintf("the Python sidecar is busy with another measurement: it was not free within %s", wait)
}

const (
	setupReason    = "the Python sidecar is not used while its models are being installed or repaired"
	stoppingReason = "the Python sidecar is shutting down with its server"
)

// Acquire gives the call exclusive use of the Sidecar until the returned
// client's Close. The call queues in arrival order and gives up after the queue
// wait. While an installer owns the root it never queues and never connects.
func (r *Reuse) Acquire(ctx context.Context, t Target) (Client, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if t.Live != nil && t.Live() {
		return r.acquireDuringSetup(t, false)
	}
	w, timer, err := r.join()
	if err != nil {
		return nil, err
	}
	if timer != nil {
		defer timer.Stop()
	}
	if err := r.await(ctx, w); err != nil {
		return nil, err
	}
	// Admitted: the turn is held. Check again before using a client.
	if err := ctx.Err(); err != nil {
		r.releaseTurn()
		return nil, err
	}
	var client Client
	if t.Live != nil && t.Live() {
		client, err = r.acquireDuringSetup(t, true)
	} else {
		client, err = r.admit(ctx, t)
	}
	if err != nil {
		r.releaseTurn()
		return nil, err
	}
	return client, nil
}

// join takes the turn at once when it is free, and queues otherwise. A queued
// call gets its wait limit here, when it joins.
func (r *Reuse) join() (*waiter, Timer, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, nil, &UnavailableError{Reason: stoppingReason}
	}
	w := &waiter{granted: make(chan struct{})}
	if !r.held && len(r.queue) == 0 {
		r.held = true
		close(w.granted)
		return w, nil, nil
	}
	expired := make(chan struct{})
	w.expired = expired
	r.queue = append(r.queue, w)
	return w, r.clock.AfterFunc(r.queueWait, func() { close(expired) }), nil
}

// await waits for the turn, the queue wait, the call's cancellation or the stop.
func (r *Reuse) await(ctx context.Context, w *waiter) error {
	select {
	case <-w.granted:
		return nil
	case <-ctx.Done():
		return r.leave(w, ctx.Err())
	case <-w.expired:
		return r.leave(w, &UnavailableError{Reason: busyReason(r.queueWait)})
	case <-r.ctx.Done():
		return r.leave(w, &UnavailableError{Reason: stoppingReason})
	}
}

// leave removes a waiter that gave up. Only that waiter goes: the active call
// and the others are untouched. A waiter that was granted the turn as it gave up
// passes the turn on.
func (r *Reuse) leave(w *waiter, err error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	select {
	case <-w.granted:
		r.held = false
		r.pumpLocked()
		return err
	default:
	}
	for i, queued := range r.queue {
		if queued == w {
			r.queue = append(r.queue[:i], r.queue[i+1:]...)
			break
		}
	}
	return err
}

// releaseTurn ends the call's exclusive turn on a path that never handed out a
// client.
func (r *Reuse) releaseTurn() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.held = false
	r.pumpLocked()
}

// pumpLocked grants the turn to the oldest waiter. After a stop nobody gets it.
func (r *Reuse) pumpLocked() {
	if r.held || r.closed || len(r.queue) == 0 {
		return
	}
	w := r.queue[0]
	r.queue = r.queue[1:]
	r.held = true
	close(w.granted)
}

// takeIdleLocked removes the idle child and disarms its timer.
func (r *Reuse) takeIdleLocked() *child {
	c := r.idle
	r.idle = nil
	r.idleGen++
	if r.idleTime != nil {
		r.idleTime.Stop()
		r.idleTime = nil
	}
	return c
}

// acquireDuringSetup serves a call while an installer owns the root. It never
// queues and never connects. It reuses only an idle, healthy private child whose
// models are all loaded, so nothing is read from files that are changing. When
// the caller already holds the turn, haveTurn is set.
func (r *Reuse) acquireDuringSetup(t Target, haveTurn bool) (Client, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	unavailable := &UnavailableError{Reason: setupReason}
	if r.closed {
		return nil, &UnavailableError{Reason: stoppingReason}
	}
	if !haveTurn && r.held {
		return nil, unavailable
	}
	c := r.idle
	if c == nil || !c.usable(t.Config) || !c.safeDuringSetup() {
		return nil, unavailable
	}
	r.takeIdleLocked()
	r.held = true
	l := &lease{r: r, client: c.client, ch: c}
	r.active = l
	return l, nil
}

// usable reports whether the child is alive and was started for cfg.
func (c *child) usable(cfg sidecar.Config) bool {
	if exited, ok := c.client.(exitReporter); ok && exited.Exited() {
		return false
	}
	return c.key == cfg.ReuseKey()
}

// admit hands the call a client while it holds the turn: the idle child when it
// is still right, otherwise a new worker started after the old one is reaped.
func (r *Reuse) admit(ctx context.Context, t Target) (Client, error) {
	r.mu.Lock()
	// A child retired by its idle timer is still closing. No replacement starts
	// before it is reaped.
	for r.retiring > 0 && !r.closed {
		r.retired.Wait()
	}
	if t.Refresh != nil {
		// Read afresh, with the turn held: a repair may have finished while the
		// call queued. Config reads only files, so holding the lock is brief.
		t.Config = t.Refresh(t.Config)
	}
	if r.closed {
		r.mu.Unlock()
		return nil, &UnavailableError{Reason: stoppingReason}
	}
	c := r.takeIdleLocked()
	// A degraded child with no managed revision cannot be told apart from one
	// that a repair has since fixed, so it is probed afresh.
	if c != nil && c.usable(t.Config) && (!c.degraded() || c.revision != "") {
		l := &lease{r: r, client: c.client, ch: c}
		r.active = l
		r.mu.Unlock()
		return l, nil
	}
	// Close waits for this start, so a child it spawns is reaped before the
	// server returns. Add runs under the lock that Close sets closed with.
	r.connecting.Add(1)
	defer r.connecting.Done()
	r.mu.Unlock()
	if c != nil {
		// Retire and reap the stale child before another starts.
		_ = c.client.Close()
	}

	connectCtx, release := r.bind(ctx)
	client, err := t.Connect(connectCtx, t.Config)
	release()
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		_ = client.Close()
		return nil, &UnavailableError{Reason: stoppingReason}
	}
	l := &lease{r: r, client: client}
	if p, ok := client.(privateClient); ok && p.Private() {
		l.ch = &child{client: client, key: t.Config.ReuseKey(), revision: t.Config.Revision, caps: client.Capabilities()}
	}
	r.active = l
	return l, nil
}

// bind returns a context that ends when ctx ends or the server stops.
func (r *Reuse) bind(ctx context.Context) (context.Context, func()) {
	bound, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(r.ctx, cancel)
	return bound, func() {
		stop()
		cancel()
	}
}

// expire stops the idle child whose timer was armed as generation gen. A timer
// of an older generation does nothing: the child it was armed for is gone, busy
// or replaced.
func (r *Reuse) expire(gen uint64) {
	r.mu.Lock()
	if r.idle == nil || r.idleGen != gen {
		r.mu.Unlock()
		return
	}
	c := r.takeIdleLocked()
	r.retiring++
	r.mu.Unlock()
	_ = c.client.Close()
	r.mu.Lock()
	r.retiring--
	r.retired.Broadcast()
	r.mu.Unlock()
}

// Close stops the server's use of the Sidecar. It stops admission, cancels the
// queued and active work, disarms the timer and closes what this server owns: a
// private child and any open daemon connection. A shared daemon and a detached
// installer are never touched.
func (r *Reuse) Close() {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	r.closed = true
	r.cancel()
	c := r.takeIdleLocked()
	active := r.active
	r.mu.Unlock()
	if c != nil {
		_ = c.client.Close()
	}
	if active != nil {
		_ = active.Close()
	}
	// A start in flight was cancelled above. Wait until it has killed and reaped
	// the child it spawned, or closed the client it got.
	r.connecting.Wait()
	// So is a child the idle timer retired just before: wait until it is reaped.
	r.mu.Lock()
	for r.retiring > 0 {
		r.retired.Wait()
	}
	r.mu.Unlock()
}

// lease is one call's use of the Sidecar. Closing it ends the call's turn.
type lease struct {
	r      *Reuse
	client Client
	ch     *child // set for a private child, which is kept between calls
	broken atomic.Bool
	once   sync.Once
	err    error
}

// ParseWithSpans sends one batch. A failure of any kind, including the call's
// own cancellation, discards the client when the lease closes: the batch is
// never replayed.
func (l *lease) ParseWithSpans(ctx context.Context, sentences []string, immutableSpans, codeSpans [][]sidecar.Span) ([]sidecar.Result, error) {
	bound, release := l.r.bind(ctx)
	defer release()
	results, err := l.client.ParseWithSpans(bound, sentences, immutableSpans, codeSpans)
	if err != nil {
		l.broken.Store(true)
	}
	return results, err
}

// Capabilities reports what the worker confirmed when it became ready.
func (l *lease) Capabilities() sidecar.Capabilities { return l.client.Capabilities() }

// JobFallbackErr passes on why a Windows Job Object was not set up.
func (l *lease) JobFallbackErr() error {
	if reporter, ok := l.client.(jobFallbackReporter); ok {
		return reporter.JobFallbackErr()
	}
	return nil
}

// Close ends the call. A daemon connection closes. A healthy private child goes
// idle with its timer armed, and a broken or retired one is closed and reaped.
// The turn is released last, on every path.
func (l *lease) Close() error {
	l.once.Do(func() { l.err = l.r.finish(l) })
	return l.err
}

func (r *Reuse) finish(l *lease) error {
	r.mu.Lock()
	keep := l.ch != nil && !l.broken.Load() && !r.closed
	if keep {
		if exited, ok := l.client.(exitReporter); ok && exited.Exited() {
			keep = false
		}
	}
	if keep {
		r.idle = l.ch
		r.idleGen++
		gen := r.idleGen
		r.idleTime = r.clock.AfterFunc(r.idleTTL, func() { r.expire(gen) })
		r.endLocked(l)
		r.mu.Unlock()
		return nil
	}
	r.mu.Unlock()
	err := l.client.Close()
	r.mu.Lock()
	r.endLocked(l)
	r.mu.Unlock()
	return err
}

func (r *Reuse) endLocked(l *lease) {
	if r.active == l {
		r.active = nil
	}
	r.held = false
	r.pumpLocked()
}
