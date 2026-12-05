//go:build windows

package sidecar

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// startTree starts the fake in tree mode and asks it to start its grandchild.
// The request comes after Start returns, so the sidecar is already in its Job
// Object when the grandchild starts. It returns handles to both processes,
// opened while they run, so that waiting on them cannot hit a reused PID.
func startTree(t *testing.T) (c *Client, child, grandchild windows.Handle) {
	t.Helper()
	cfg := fakeConfig(t, "tree")
	cfg.CloseTimeout = 300 * time.Millisecond
	c, err := Start(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Start(tree) error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	childPID, err := strconv.Atoi(c.Capabilities().Spacy.Model)
	if err != nil {
		t.Fatalf("bad sidecar PID %q: %v", c.Capabilities().Spacy.Model, err)
	}
	child = openProcess(t, childPID)
	results, err := c.Parse(context.Background(), []string{"start the grandchild"})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	grandchild = openProcess(t, results[0].ActionUnits)
	// Whatever happens, the test leaves no process behind.
	t.Cleanup(func() { _ = windows.TerminateProcess(grandchild, 1) })
	return c, child, grandchild
}

func openProcess(t *testing.T, pid int) windows.Handle {
	t.Helper()
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		t.Fatalf("open process %d: %v", pid, err)
	}
	t.Cleanup(func() { _ = windows.CloseHandle(h) })
	return h
}

// exited reports whether the process has terminated within timeout.
func exited(h windows.Handle, timeout time.Duration) bool {
	event, err := windows.WaitForSingleObject(h, uint32(timeout.Milliseconds()))
	return err == nil && event == windows.WAIT_OBJECT_0
}

func TestCloseKillsTheSidecarAndItsGrandchildThroughTheJobObject(t *testing.T) {
	c, child, grandchild := startTree(t)
	if err := c.JobFallbackErr(); err != nil {
		t.Fatalf("JobFallbackErr() = %v, want the Job Object in use", err)
	}
	if exited(grandchild, 0) {
		t.Fatal("the grandchild exited before Close")
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if !exited(child, 10*time.Second) {
		t.Error("the sidecar is still running after Close")
	}
	if !exited(grandchild, 10*time.Second) {
		t.Error("the grandchild is still running after Close")
	}
}

func TestCloseKillsTheDirectChildWhenTheJobObjectFails(t *testing.T) {
	simulated := errors.New("simulated assignment failure")
	original := assignProcessToJob
	assignProcessToJob = func(windows.Handle, windows.Handle) error { return simulated }
	t.Cleanup(func() { assignProcessToJob = original })

	// Without a Job Object nothing reaches the grandchild; startTree stops it.
	c, child, _ := startTree(t)
	if err := c.JobFallbackErr(); !errors.Is(err, simulated) {
		t.Fatalf("JobFallbackErr() = %v, want %v", err, simulated)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if !exited(child, 10*time.Second) {
		t.Error("the sidecar is still running after Close")
	}
}

// After Wait, Windows releases the process handle and Kill reports EINVAL.
func TestKillProcessTreatsAReleasedHandleAsDone(t *testing.T) {
	c := startFake(t, "ok")
	if err := c.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := killProcess(c.cmd); err != nil {
		t.Fatalf("killProcess() after Wait = %v, want nil", err)
	}
}
