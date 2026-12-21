package syntaxsidecar_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

func TestEachMeasurementOnTheDaemonOpensAndClosesItsOwnConnection(t *testing.T) {
	p := newPool(t, false)
	r := newReuse(&fakeClock{})
	defer r.Close()
	for i := 1; i <= 2; i++ {
		client := mustAcquire(t, r, target(p, ""))
		parse(t, client, "One sentence.")
		if err := client.Close(); err != nil {
			t.Fatal(err)
		}
		if got := p.Connections(); got != i {
			t.Fatalf("after measurement %d there were %d connections, want one per measurement", i, got)
		}
		if !p.Worker(i - 1).IsClosed() {
			t.Fatalf("measurement %d left its daemon connection open", i)
		}
	}
}

func TestAPrivateWorkerIsReusedAndNeverCachesADocument(t *testing.T) {
	p := newPool(t, true)
	r := newReuse(&fakeClock{})
	defer r.Close()
	for i := 0; i < 3; i++ {
		client := mustAcquire(t, r, target(p, ""))
		parse(t, client, "The same sentence.")
		_ = client.Close()
	}
	if p.Connections() != 1 {
		t.Fatalf("connections = %d, want one worker for the three measurements", p.Connections())
	}
	if p.Worker(0).IsClosed() {
		t.Fatal("an idle healthy worker must stay loaded")
	}
	batches := p.Worker(0).Batches()
	if len(batches) != 3 {
		t.Fatalf("the worker saw %d batches, want the Document sent again on every call (3)", len(batches))
	}
}

func TestAPrivateWorkerStopsAfterTenIdleMinutesAndAReuseRearmsTheTimer(t *testing.T) {
	clock := &fakeClock{}
	p := newPool(t, true)
	r := newReuse(clock)
	defer r.Close()

	_ = mustAcquire(t, r, target(p, "")).Close()
	clock.Advance(10*time.Minute - time.Second)
	if p.Worker(0).IsClosed() {
		t.Fatal("the worker stopped before ten idle minutes")
	}
	// Reuse just before the deadline: the timer must be disarmed, not merely late.
	client := mustAcquire(t, r, target(p, ""))
	staleTimer := clock.Last()
	clock.Advance(time.Hour)
	if p.Worker(0).IsClosed() {
		t.Fatal("the idle timer closed a busy worker")
	}
	_ = client.Close()
	staleTimer.Fire() // a callback that had already begun when it was disarmed
	if p.Worker(0).IsClosed() {
		t.Fatal("a stale timer closed the worker that was reused after it")
	}
	clock.Advance(10*time.Minute - time.Second)
	if p.Worker(0).IsClosed() {
		t.Fatal("the worker stopped before ten idle minutes after its last use")
	}
	clock.Advance(time.Second)
	if !p.Worker(0).IsClosed() {
		t.Fatal("the worker did not stop after ten idle minutes")
	}
	_ = mustAcquire(t, r, target(p, "")).Close()
	if p.Connections() != 2 {
		t.Fatalf("connections = %d, want a new worker after the idle stop", p.Connections())
	}
}

func TestAStaleTimerNeverClosesAReplacementWorker(t *testing.T) {
	clock := &fakeClock{}
	p := newPool(t, true)
	r := newReuse(clock)
	defer r.Close()
	_ = mustAcquire(t, r, target(p, "1")).Close()
	first := clock.Last()
	_ = mustAcquire(t, r, target(p, "2")).Close() // retires worker 0, starts worker 1
	first.Fire()
	if p.Worker(1).IsClosed() {
		t.Fatal("the first worker's timer closed its replacement")
	}
}

func TestCallsWaitForOneExclusiveTurnInArrivalOrder(t *testing.T) {
	transports(t, func(t *testing.T, private bool) {
		clock := &fakeClock{}
		p := newPool(t, private)
		r := newReuse(clock)
		defer r.Close()
		first := mustAcquire(t, r, target(p, ""))
		second := acquireAsync(context.Background(), r, target(p, ""))
		waitFor(t, "the second call to queue", func() bool { return clock.Made() == 1 })
		third := acquireAsync(context.Background(), r, target(p, ""))
		waitFor(t, "the third call to queue", func() bool { return clock.Made() == 2 })

		if p.Connections() != 1 {
			t.Fatalf("a queued call reached the Sidecar: %d connections", p.Connections())
		}
		_ = first.Close()
		got := outcome(t, second)
		if got.err != nil {
			t.Fatal(got.err)
		}
		notReturned(t, "the third call", third)
		_ = got.client.Close()
		last := outcome(t, third)
		if last.err != nil {
			t.Fatal(last.err)
		}
		_ = last.client.Close()
	})
}

func TestACallThatWaitsTwentyFiveSecondsReturnsABusyReasonAndLeavesTheActiveCallAlone(t *testing.T) {
	transports(t, func(t *testing.T, private bool) {
		clock := &fakeClock{}
		p := newPool(t, private)
		r := newReuse(clock)
		defer r.Close()
		active := mustAcquire(t, r, target(p, ""))

		early := acquireAsync(context.Background(), r, target(p, ""))
		waitFor(t, "the first waiter", func() bool { return clock.Made() == 1 })
		clock.Advance(10 * time.Second)
		late := acquireAsync(context.Background(), r, target(p, ""))
		waitFor(t, "the second waiter", func() bool { return clock.Made() == 2 })

		clock.Advance(14 * time.Second) // 24s for the early waiter
		notReturned(t, "the early waiter before 25s", early)
		clock.Advance(time.Second) // 25s for the early waiter, 15s for the late one
		got := outcome(t, early)
		reason, ok := isUnavailable(got.err)
		if !ok || !strings.Contains(reason, "busy") || !strings.Contains(reason, "25s") {
			t.Fatalf("the waiter got %v, want an unavailable error whose reason says the Sidecar is busy for 25s", got.err)
		}
		notReturned(t, "the late waiter", late)
		if p.Worker(0).IsClosed() {
			t.Fatal("a waiter that gave up closed the active call's client")
		}
		parse(t, active, "The active call still works.")
		clock.Advance(10 * time.Second) // 25s for the late waiter
		if _, ok := isUnavailable(outcome(t, late).err); !ok {
			t.Fatal("the late waiter did not time out 25s after it joined")
		}
		_ = active.Close()
		_ = mustAcquire(t, r, target(p, "")).Close() // the queue is intact
	})
}

func TestCancellingOneQueuedCallLeavesTheOtherWaitersAndTheActiveCallIntact(t *testing.T) {
	transports(t, func(t *testing.T, private bool) {
		clock := &fakeClock{}
		p := newPool(t, private)
		r := newReuse(clock)
		defer r.Close()
		active := mustAcquire(t, r, target(p, ""))
		ctx, cancel := context.WithCancel(context.Background())
		cancelled := acquireAsync(ctx, r, target(p, ""))
		waitFor(t, "the first waiter", func() bool { return clock.Made() == 1 })
		survivor := acquireAsync(context.Background(), r, target(p, ""))
		waitFor(t, "the second waiter", func() bool { return clock.Made() == 2 })

		cancel()
		if got := outcome(t, cancelled); !errors.Is(got.err, context.Canceled) {
			t.Fatalf("the cancelled waiter got %v, want context.Canceled", got.err)
		}
		if p.Worker(0).IsClosed() {
			t.Fatal("cancelling a waiter closed the active client")
		}
		notReturned(t, "the surviving waiter", survivor)
		parse(t, active, "Still running.")
		_ = active.Close()
		got := outcome(t, survivor)
		if got.err != nil {
			t.Fatalf("the surviving waiter got %v", got.err)
		}
		_ = got.client.Close()
	})
}

func TestCancellingTheActiveCallDiscardsItsClientAndNeverReplaysTheBatch(t *testing.T) {
	transports(t, func(t *testing.T, private bool) {
		p := newPool(t, private)
		r := newReuse(&fakeClock{})
		defer r.Close()
		ctx, cancel := context.WithCancel(context.Background())
		client, err := r.Acquire(ctx, target(p, ""))
		if err != nil {
			t.Fatal(err)
		}
		p.Worker(0).hold = make(chan struct{})
		p.Worker(0).started = make(chan struct{})
		done := make(chan error, 1)
		go func() {
			_, err := client.ParseWithSpans(ctx, []string{"A long batch."}, nil, nil)
			done <- err
		}()
		<-p.Worker(0).started
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("the cancelled batch returned %v", err)
		}
		_ = client.Close()
		if !p.Worker(0).IsClosed() {
			t.Fatal("the cancelled call's client was kept")
		}
		next := mustAcquire(t, r, target(p, ""))
		parse(t, next, "A fresh call.")
		_ = next.Close()
		if p.Connections() != 2 {
			t.Fatalf("connections = %d, want a reconnect after the cancel", p.Connections())
		}
		if got := p.Worker(0).Batches(); len(got) != 1 {
			t.Fatalf("the failed batch was replayed: the old worker saw %d batches", len(got))
		}
		if got := p.Worker(1).Batches(); len(got) != 1 || got[0][0] != "A fresh call." {
			t.Fatalf("the new worker saw %v, want only the new call's batch", got)
		}
	})
}

func TestAFailedBatchDiscardsTheClientAndTheNextCallReconnects(t *testing.T) {
	transports(t, func(t *testing.T, private bool) {
		p := newPool(t, private)
		r := newReuse(&fakeClock{})
		defer r.Close()
		client := mustAcquire(t, r, target(p, ""))
		p.Worker(0).failAt = errors.New("the sidecar sent a bad reply")
		if _, err := client.ParseWithSpans(context.Background(), []string{"Broken."}, nil, nil); err == nil {
			t.Fatal("the failure was swallowed")
		}
		_ = client.Close()
		if !p.Worker(0).IsClosed() {
			t.Fatal("a broken client was kept for reuse")
		}
		_ = mustAcquire(t, r, target(p, "")).Close()
		if p.Connections() != 2 {
			t.Fatalf("connections = %d, want a reconnect", p.Connections())
		}
	})
}

func TestARepairReplacesAWarmWorkerEvenWhenItsPathStaysTheSame(t *testing.T) {
	p := newPool(t, true)
	r := newReuse(&fakeClock{})
	defer r.Close()
	_ = mustAcquire(t, r, target(p, "1")).Close()
	_ = mustAcquire(t, r, target(p, "1")).Close()
	if p.Connections() != 1 {
		t.Fatalf("an unchanged revision started %d workers, want 1", p.Connections())
	}
	_ = mustAcquire(t, r, target(p, "2")).Close() // same Python path, new revision
	if p.Connections() != 2 {
		t.Fatal("a repair did not replace the warm worker")
	}
	if !p.Worker(0).IsClosed() {
		t.Fatal("the stale worker was not retired")
	}
	if p.closedAtConnect[1] != 1 {
		t.Fatal("the stale worker was not closed and reaped before the next one started")
	}
	if got := p.Config(1).Revision; got != "2" {
		t.Fatalf("the new worker was started for revision %q, want 2", got)
	}
}

func TestEveryDaemonMeasurementCarriesTheCurrentRevision(t *testing.T) {
	p := newPool(t, false)
	r := newReuse(&fakeClock{})
	defer r.Close()
	_ = mustAcquire(t, r, target(p, "1")).Close()
	_ = mustAcquire(t, r, target(p, "2")).Close()
	if p.Config(0).Revision != "1" || p.Config(1).Revision != "2" {
		t.Fatalf("revisions = %q, %q; want 1 then 2", p.Config(0).Revision, p.Config(1).Revision)
	}
}

func TestAChangedInterpreterOrModelCacheRetiresTheWarmWorker(t *testing.T) {
	p := newPool(t, true)
	r := newReuse(&fakeClock{})
	defer r.Close()
	_ = mustAcquire(t, r, target(p, "")).Close()
	moved := target(p, "")
	moved.Config.Python = "/other/venv/bin/python"
	_ = mustAcquire(t, r, moved).Close()
	if p.Connections() != 2 || !p.Worker(0).IsClosed() {
		t.Fatalf("a new interpreter reused the old worker (connections %d)", p.Connections())
	}
}

func TestAWorkerThatExitedWhileIdleIsDiscarded(t *testing.T) {
	p := newPool(t, true)
	r := newReuse(&fakeClock{})
	defer r.Close()
	_ = mustAcquire(t, r, target(p, "")).Close()
	p.Worker(0).exited.Store(true)
	_ = mustAcquire(t, r, target(p, "")).Close()
	if p.Connections() != 2 {
		t.Fatal("an exited worker was handed out")
	}
	if !p.Worker(0).IsClosed() {
		t.Fatal("the dead worker was not reaped")
	}
}

func TestADegradedWorkerWithoutAManagedRevisionIsProbedAfreshButOneWithARevisionIsKept(t *testing.T) {
	for _, tc := range []struct {
		revision string
		want     int
	}{{"", 2}, {"3", 1}} {
		p := newPool(t, true)
		p.caps = degradedCaps()
		r := newReuse(&fakeClock{})
		_ = mustAcquire(t, r, target(p, tc.revision)).Close()
		_ = mustAcquire(t, r, target(p, tc.revision)).Close()
		if p.Connections() != tc.want {
			t.Errorf("revision %q: %d connections, want %d", tc.revision, p.Connections(), tc.want)
		}
		r.Close()
	}
}

func TestACancelledOrFailedStartupHoldsNoTurn(t *testing.T) {
	transports(t, func(t *testing.T, private bool) {
		p := newPool(t, private)
		p.err = errors.New("the sidecar did not start")
		r := newReuse(&fakeClock{})
		defer r.Close()
		if _, err := r.Acquire(context.Background(), target(p, "")); err == nil {
			t.Fatal("a failed start was reported as success")
		}
		p.err = nil
		_ = mustAcquire(t, r, target(p, "")).Close() // the turn was released

		p.block = make(chan struct{})
		ctx, cancel := context.WithCancel(context.Background())
		// A new revision forces a new worker on both transports, so the call
		// blocks in its own Connect: the third connection.
		pending := acquireAsync(ctx, r, target(p, "next"))
		waitFor(t, "the start to begin", func() bool { return p.Connections() == 3 })
		cancel()
		if got := outcome(t, pending); !errors.Is(got.err, context.Canceled) {
			t.Fatalf("a cancelled start returned %v", got.err)
		}
		p.block = nil
		_ = mustAcquire(t, r, target(p, "")).Close()
	})
}

func TestDuringSetupNoDaemonIsDialledAndNoWorkerStarts(t *testing.T) {
	p := newPool(t, false)
	r := newReuse(&fakeClock{})
	defer r.Close()
	tgt := target(p, "")
	tgt.Live = func() bool { return true }
	_, err := r.Acquire(context.Background(), tgt)
	reason, ok := isUnavailable(err)
	if !ok || reason == "" {
		t.Fatalf("Acquire during setup = %v, want an unavailable reason", err)
	}
	if p.Connections() != 0 {
		t.Fatal("a connection was attempted while setup owns the root")
	}
}

func TestDuringSetupOnlyAnIdleHealthyPrivateWorkerStartedForTheSameSidecarIsReused(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tune   func(p *pool)
		mutate func(w *worker, tgt *syntaxsidecar.Target)
		reuse  bool
	}{
		{"all models loaded", func(*pool) {}, func(*worker, *syntaxsidecar.Target) {}, true},
		{"GLiNER missing, spaCy loaded", func(p *pool) { p.caps = degradedCaps() }, func(*worker, *syntaxsidecar.Target) {}, true},
		{"the worker exited", func(*pool) {}, func(w *worker, _ *syntaxsidecar.Target) { w.exited.Store(true) }, false},
		{"another interpreter", func(*pool) {}, func(_ *worker, tgt *syntaxsidecar.Target) { tgt.Config.Python = "/other/python" }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newPool(t, true)
			tc.tune(p)
			r := newReuse(&fakeClock{})
			defer r.Close()
			setup := false
			tgt := target(p, "7")
			tgt.Live = func() bool { return setup }
			_ = mustAcquire(t, r, tgt).Close()
			setup = true
			tc.mutate(p.Worker(0), &tgt)
			client, err := r.Acquire(context.Background(), tgt)
			if tc.reuse {
				if err != nil {
					t.Fatalf("a healthy idle worker was refused during setup: %v", err)
				}
				parse(t, client, "Works from memory.")
				_ = client.Close()
			} else if _, ok := isUnavailable(err); !ok {
				t.Fatalf("an unsafe worker was used during setup: %v", err)
			}
			if p.Connections() != 1 {
				t.Fatalf("connections = %d, want setup to start none", p.Connections())
			}
		})
	}
}

func TestDuringSetupABusyWorkerIsNeitherQueuedForNorDisturbed(t *testing.T) {
	clock := &fakeClock{}
	p := newPool(t, true)
	r := newReuse(clock)
	defer r.Close()
	setup := false
	tgt := target(p, "")
	tgt.Live = func() bool { return setup }
	active := mustAcquire(t, r, tgt)
	setup = true
	if _, err := r.Acquire(context.Background(), tgt); err == nil {
		t.Fatal("a second call used the busy worker during setup")
	}
	if clock.Made() != 0 {
		t.Fatal("a call joined the queue during setup")
	}
	parse(t, active, "Unaffected.")
	_ = active.Close()
}

func TestTheRootIsCheckedAgainWhenAQueuedCallIsAdmitted(t *testing.T) {
	clock := &fakeClock{}
	p := newPool(t, false)
	r := newReuse(clock)
	defer r.Close()
	setup := false
	tgt := target(p, "")
	tgt.Live = func() bool { return setup }
	active := mustAcquire(t, r, tgt)
	queued := acquireAsync(context.Background(), r, tgt)
	waitFor(t, "the call to queue", func() bool { return clock.Made() == 1 })
	setup = true // an installer claimed the root while the call waited
	_ = active.Close()
	got := outcome(t, queued)
	if _, ok := isUnavailable(got.err); !ok {
		t.Fatalf("an admitted call ignored a setup that began while it waited: %v", got.err)
	}
	if p.Connections() != 1 {
		t.Fatal("a daemon was dialled after setup began")
	}
	setup = false
	_ = mustAcquire(t, r, tgt).Close() // the turn was released
}

func TestStoppingTheServerCancelsWaitersReapsOwnedChildrenAndRefusesNewCalls(t *testing.T) {
	clock := &fakeClock{}
	p := newPool(t, true)
	r := newReuse(clock)
	_ = mustAcquire(t, r, target(p, "")).Close() // idle child with a timer
	active := mustAcquire(t, r, target(p, ""))
	queued := acquireAsync(context.Background(), r, target(p, ""))
	waitFor(t, "the call to queue", func() bool { return clock.Made() == 2 })
	p.Worker(0).hold = make(chan struct{})
	p.Worker(0).started = make(chan struct{})
	inflight := make(chan error, 1)
	go func() {
		_, err := active.ParseWithSpans(context.Background(), []string{"Running."}, nil, nil)
		inflight <- err
	}()
	<-p.Worker(0).started

	r.Close()
	if got := outcome(t, queued); got.err == nil {
		t.Fatal("a queued call survived the stop")
	}
	if err := <-inflight; err == nil {
		t.Fatal("the active batch was not cancelled")
	}
	if !p.Worker(0).IsClosed() {
		t.Fatal("the owned child was not reaped on stop")
	}
	if clock.Pending() != 0 {
		t.Fatalf("%d timers are still armed after the stop", clock.Pending())
	}
	if _, err := r.Acquire(context.Background(), target(p, "")); err == nil {
		t.Fatal("a call was admitted after the stop")
	}
	_ = active.Close() // a late Close is harmless
}

func TestStoppingTheServerLeavesTheSharedDaemonRunning(t *testing.T) {
	p := newPool(t, false)
	r := newReuse(&fakeClock{})
	client := mustAcquire(t, r, target(p, ""))
	r.Close()
	// Only the connection is closed. The fake daemon has no stop of its own, and
	// the server never reaches one: a connection's Close is all it owns.
	_ = client.Close()
	if got := p.Worker(0).closed.Load(); got != 1 {
		t.Fatalf("the connection was closed %d times, want once", got)
	}
}

func TestACallHoldsTheTurnThroughItsWholeDocumentNotJustTheStart(t *testing.T) {
	clock := &fakeClock{}
	p := newPool(t, true)
	r := newReuse(clock)
	defer r.Close()
	client := mustAcquire(t, r, target(p, ""))
	parse(t, client, "Batch one.")
	waiter := acquireAsync(context.Background(), r, target(p, ""))
	waitFor(t, "the call to queue", func() bool { return clock.Made() == 1 })
	parse(t, client, "Batch two.") // a second batch of the same Document
	notReturned(t, "the waiter", waiter)
	_ = client.Close()
	got := outcome(t, waiter)
	if got.err != nil {
		t.Fatal(got.err)
	}
	_ = got.client.Close()
	if got := p.Worker(0).Batches(); len(got) != 2 {
		t.Fatalf("the worker saw %d batches, want both of the first Document", len(got))
	}
}

func TestStoppingTheServerWaitsForAStartingWorkerToBeReaped(t *testing.T) {
	var reaped atomic.Bool
	cancelled, started := make(chan struct{}), make(chan struct{})
	finish := make(chan struct{})
	tgt := syntaxsidecar.Target{
		Config: sidecar.Config{Python: "/venv/bin/python"},
		// A start that notices the stop, then takes time to kill and reap the
		// child it spawned.
		Connect: func(ctx context.Context, _ sidecar.Config) (syntaxsidecar.Client, error) {
			close(started)
			<-ctx.Done()
			close(cancelled)
			<-finish
			reaped.Store(true)
			return nil, ctx.Err()
		},
	}
	r := newReuse(&fakeClock{})
	pending := make(chan error, 1)
	go func() {
		_, err := r.Acquire(context.Background(), tgt)
		pending <- err
	}()
	// Wait until the start is in flight: the stop must find it there.
	<-started
	reapedAtReturn := make(chan bool, 1)
	go func() {
		r.Close()
		reapedAtReturn <- reaped.Load()
	}()
	<-cancelled
	time.Sleep(20 * time.Millisecond)
	close(finish)
	if !<-reapedAtReturn {
		t.Fatal("Close returned before the starting worker was reaped")
	}
	if err := <-pending; err == nil {
		t.Fatal("the cancelled start was reported as success")
	}
}

// retireIdleChild leaves a private child retiring: its idle timer fired and its
// Close is blocked until the returned release is called.
func retireIdleChild(t *testing.T) (r *syntaxsidecar.Reuse, p *pool, release func()) {
	t.Helper()
	p = newPool(t, true)
	clock := &fakeClock{}
	r = newReuse(clock)
	_ = mustAcquire(t, r, target(p, "")).Close()
	w := p.Worker(0)
	w.closeHold, w.closeStarted = make(chan struct{}), make(chan struct{})
	go clock.Advance(syntaxsidecar.PrivateIdle)
	select {
	case <-w.closeStarted:
	case <-time.After(10 * time.Second):
		t.Fatal("the idle timer never retired the child")
	}
	var once sync.Once
	release = func() { once.Do(func() { close(w.closeHold) }) }
	t.Cleanup(release)
	return r, p, release
}

func TestCloseWaitsForAnIdleRetirementInFlight(t *testing.T) {
	r, _, release := retireIdleChild(t)
	closed := make(chan struct{})
	go func() {
		r.Close()
		close(closed)
	}()
	select {
	case <-closed:
		t.Fatal("Close returned while the retired child was still closing")
	case <-time.After(100 * time.Millisecond):
	}
	release()
	select {
	case <-closed:
	case <-time.After(10 * time.Second):
		t.Fatal("Close never returned after the child closed")
	}
}

func TestAReplacementWaitsForAnIdleRetirementInFlight(t *testing.T) {
	r, p, release := retireIdleChild(t)
	defer r.Close()
	pending := acquireAsync(context.Background(), r, target(p, ""))
	select {
	case <-pending:
		t.Fatal("a replacement started while the old child was still closing")
	case <-time.After(100 * time.Millisecond):
	}
	if p.Connections() != 1 {
		t.Fatalf("connections = %d, want 1 while the old child closes", p.Connections())
	}
	release()
	got := outcome(t, pending)
	if got.err != nil {
		t.Fatal(got.err)
	}
	_ = got.client.Close()
	if p.Connections() != 2 {
		t.Fatalf("connections = %d, want the replacement after the old child closed", p.Connections())
	}
}
