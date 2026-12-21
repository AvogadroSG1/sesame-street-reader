//go:build unix

package sidecarsetup_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

// A packaged installation that the current account can read but not write must
// stay usable by a reader.
func TestAWorkerUsesAnInstallationItCannotWrite(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	for _, name := range []string{"after an install ran", "never installed here"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if name == "after an install ran" {
				run, err := sidecarsetup.Begin(root)
				if err != nil {
					t.Fatal(err)
				}
				run.Finish(nil)
			}
			if err := os.Chmod(root, 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(root, 0o755) })
			if err := os.WriteFile(filepath.Join(root, "probe"), nil, 0o644); err == nil {
				t.Skip("the directory is writable despite its mode")
			}
			guard, err := sidecarsetup.EnterWorker(root)
			if err != nil {
				t.Fatalf("EnterWorker on a read-only root: %v", err)
			}
			guard.Ready()
		})
	}
}

// Coordination stays intact where the root is writable and the reader can only
// open the lock read-only: an installer's barrier still sees the worker.
func TestAReadOnlyWorkerLockStillHoldsTheInstallerBarrier(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	root := t.TempDir()
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	run.Finish(nil)
	lock := filepath.Join(root, sidecarsetup.WorkerLockFile)
	if err := os.Chmod(lock, 0o444); err != nil {
		t.Fatal(err)
	}
	guard, err := sidecarsetup.EnterWorker(root)
	if err != nil {
		t.Fatal(err)
	}
	defer guard.Ready()
	restore := sidecarsetup.SetWorkerBarrierWaitForTest(50e6)
	defer restore()
	if _, err := sidecarsetup.Begin(root); err == nil {
		t.Fatal("an installer started while a worker held the barrier")
	}
}
