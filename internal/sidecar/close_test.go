package sidecar

import (
	"errors"
	"os/exec"
	"testing"
	"time"
)

// countKills replaces killChild for the test. The replacement counts its calls
// and then runs kill.
func countKills(t *testing.T, kill func(*exec.Cmd) error) *int {
	t.Helper()
	calls := 0
	original := killChild
	killChild = func(cmd *exec.Cmd) error {
		calls++
		return kill(cmd)
	}
	t.Cleanup(func() { killChild = original })
	return &calls
}

// fakeJob stands in for a Job Object.
type fakeJob struct {
	closes  int
	onClose func() error
}

func (j *fakeJob) Close() error {
	j.closes++
	return j.onClose()
}

// withFakeJob swaps the client's Job Object, if any, for job. The real Job
// Object is closed at cleanup, not now: closing it here kills the sidecar
// before the test's Close runs.
func withFakeJob(t *testing.T, c *Client, job *fakeJob) {
	if c.job != nil {
		real := c.job
		t.Cleanup(func() { _ = real.Close() })
	}
	c.job = job
}

// Once the sidecar has exited and been waited for, Close must not kill it: on
// Windows its handle is released by then, and Kill fails.
func TestCloseDoesNotKillASidecarThatHasExited(t *testing.T) {
	calls := countKills(t, func(*exec.Cmd) error { return errors.New("the handle was released") })
	c := startFake(t, "ok")
	if err := c.Close(); err != nil {
		t.Fatalf("Close() error = %v, want nil", err)
	}
	if *calls != 0 {
		t.Fatalf("Close killed the exited sidecar %d times, want 0", *calls)
	}
}

func TestCloseKillsASidecarThatIgnoresStdin(t *testing.T) {
	calls := countKills(t, killProcess)
	cfg := fakeConfig(t, "ignore-stdin")
	cfg.CloseTimeout = 300 * time.Millisecond
	c := startWith(t, cfg)
	withoutJob(t, c)
	if err := c.Close(); err != nil {
		t.Fatalf("Close() error = %v, want nil", err)
	}
	if *calls != 1 {
		t.Fatalf("Close killed the sidecar %d times, want 1", *calls)
	}
}

// Closing the Job Object kills the whole tree, so the sidecar is not also
// killed directly.
func TestCloseLetsTheJobObjectKillARunningSidecar(t *testing.T) {
	calls := countKills(t, killProcess)
	cfg := fakeConfig(t, "ignore-stdin")
	cfg.CloseTimeout = 300 * time.Millisecond
	c := startWith(t, cfg)
	job := &fakeJob{onClose: func() error { return killProcess(c.cmd) }}
	withFakeJob(t, c, job)
	if err := c.Close(); err != nil {
		t.Fatalf("Close() error = %v, want nil", err)
	}
	if job.closes != 1 || *calls != 0 {
		t.Fatalf("job closed %d times and sidecar killed %d times, want 1 and 0", job.closes, *calls)
	}
}

func TestCloseKillsTheSidecarWhenTheJobObjectFailsToClose(t *testing.T) {
	calls := countKills(t, killProcess)
	cfg := fakeConfig(t, "ignore-stdin")
	cfg.CloseTimeout = 300 * time.Millisecond
	c := startWith(t, cfg)
	closeErr := errors.New("close failed")
	job := &fakeJob{onClose: func() error { return closeErr }}
	withFakeJob(t, c, job)
	if err := c.Close(); !errors.Is(err, closeErr) {
		t.Fatalf("Close() error = %v, want %v", err, closeErr)
	}
	if job.closes != 1 || *calls != 1 {
		t.Fatalf("job closed %d times and sidecar killed %d times, want 1 and 1", job.closes, *calls)
	}
}

// A sidecar that exits on its own still has its Job Object closed, which stops
// any grandchild it left behind.
func TestCloseClosesTheJobObjectAfterTheSidecarExits(t *testing.T) {
	calls := countKills(t, killProcess)
	c := startFake(t, "ok")
	job := &fakeJob{onClose: func() error { return nil }}
	withFakeJob(t, c, job)
	if err := c.Close(); err != nil {
		t.Fatalf("Close() error = %v, want nil", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("second Close() error = %v, want nil", err)
	}
	if job.closes != 1 || *calls != 0 {
		t.Fatalf("job closed %d times and sidecar killed %d times, want 1 and 0", job.closes, *calls)
	}
}

func TestCloseReportsAJobObjectThatFailsToCloseAfterExit(t *testing.T) {
	c := startFake(t, "ok")
	closeErr := errors.New("close failed")
	withFakeJob(t, c, &fakeJob{onClose: func() error { return closeErr }})
	if err := c.Close(); !errors.Is(err, closeErr) {
		t.Fatalf("Close() error = %v, want %v", err, closeErr)
	}
}

func startWith(t *testing.T, cfg Config) *Client {
	t.Helper()
	c, err := Start(t.Context(), cfg)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// withoutJob runs the client as if its Job Object could not be set up. The
// real Job Object is closed at cleanup, for the same reason as withFakeJob.
func withoutJob(t *testing.T, c *Client) {
	if c.job != nil {
		real := c.job
		t.Cleanup(func() { _ = real.Close() })
	}
	c.job = nil
}
