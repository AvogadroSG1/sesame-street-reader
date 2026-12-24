//go:build unix

package preferences

import (
	"errors"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestResolveTargetDestinationRejectsFIFOIntermediateAncestor(t *testing.T) {
	root := t.TempDir()
	fifo := filepath.Join(root, "ancestor.fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatalf("Mkfifo: %v", err)
	}
	target := filepath.Join(fifo, "sesame-street-reader", filename)

	done := make(chan error, 1)
	go func() {
		_, err := resolveTargetDestination(target)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("resolveTargetDestination succeeded on FIFO intermediate ancestor, want error")
		}
		if !errors.Is(err, syscall.ENOTDIR) {
			t.Errorf("resolveTargetDestination(FIFO) err = %v, want ENOTDIR", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("resolveTargetDestination hung on FIFO intermediate ancestor")
	}

	lockDone := make(chan error, 1)
	go func() {
		lock, err := AcquireWriteLock(target)
		if lock != nil {
			_ = lock.Release()
		}
		lockDone <- err
	}()
	select {
	case err := <-lockDone:
		if err == nil {
			t.Fatal("AcquireWriteLock succeeded on FIFO intermediate ancestor, want error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AcquireWriteLock hung on FIFO intermediate ancestor")
	}
}
