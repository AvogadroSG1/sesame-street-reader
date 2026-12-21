package sidecarsetup_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

func TestRevisionIsEmptyForALegacyRootAndCountsEachPublishedInstall(t *testing.T) {
	root := t.TempDir()
	if got := sidecarsetup.Revision(root); got != "" {
		t.Fatalf("a root with no marker has revision %q, want the empty legacy revision", got)
	}
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := sidecarsetup.Revision(root); got != "" {
		t.Fatalf("a running install has revision %q, want none yet", got)
	}
	if err := run.Complete(nil); err != nil {
		t.Fatal(err)
	}
	if got := sidecarsetup.Revision(root); got != "1" {
		t.Fatalf("after one install the revision is %q, want 1", got)
	}
	failing, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := failing.Complete(errors.New("no network")); err != nil {
		t.Fatalf("recording a failure is not a publish failure: %v", err)
	}
	if got := sidecarsetup.Revision(root); got != "1" {
		t.Fatalf("a failed install moved the revision to %q, want it kept at 1", got)
	}
	if err := sidecarsetup.MarkRecovered(root); err != nil {
		t.Fatal(err)
	}
	if got := sidecarsetup.Revision(root); got != "2" {
		t.Fatalf("a recovery that did not go through Begin has revision %q, want 2", got)
	}
}

func TestACompletedInstallThatCannotPublishItsRevisionIsAFailedSetup(t *testing.T) {
	root := t.TempDir()
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	// A non-empty directory where the state file belongs makes the atomic
	// replace fail on every platform.
	state := filepath.Join(root, sidecarsetup.StateFile)
	if err := os.Remove(state); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(state, "blocker"), 0o755); err != nil {
		t.Fatal(err)
	}
	err = run.Complete(nil)
	if err == nil {
		t.Fatal("Complete(nil) reported success although the revision was not published")
	}
	if got := sidecarsetup.Revision(root); got != "" {
		t.Fatalf("revision = %q, want it unchanged", got)
	}
	if err := os.RemoveAll(state); err != nil {
		t.Fatal(err)
	}
	again, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatalf("the installer must release the root even when it cannot publish: %v", err)
	}
	// Release the lock file so Windows can remove the temporary root.
	again.Finish(nil)
}

func TestAWorkerIsRefusedWhileAnInstallerOwnsTheRoot(t *testing.T) {
	root := t.TempDir()
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	defer run.Finish(nil)
	guard, err := sidecarsetup.EnterWorker(root)
	if !errors.Is(err, sidecarsetup.ErrSetupLive) {
		t.Fatalf("EnterWorker during an install = %v, want ErrSetupLive", err)
	}
	if guard != nil {
		t.Fatal("a refused worker holds no guard")
	}
}

func TestAWorkerStartsOnAnIdleRootAndOnlyReadsIt(t *testing.T) {
	root := t.TempDir()
	guard, err := sidecarsetup.EnterWorker(root)
	if err != nil {
		t.Fatal(err)
	}
	guard.Ready()
	guard.Ready() // idempotent
	missing := filepath.Join(t.TempDir(), "never-installed")
	guard, err = sidecarsetup.EnterWorker(missing)
	if err != nil {
		t.Fatal(err)
	}
	guard.Ready()
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("starting a worker created the root: %v", err)
	}
}

func TestAnInstallerWaitsForAWorkerHandshakeBeforeItMutatesTheRoot(t *testing.T) {
	root := t.TempDir()
	guard, err := sidecarsetup.EnterWorker(root)
	if err != nil {
		t.Fatal(err)
	}
	began := make(chan error, 1)
	var run *sidecarsetup.Run
	go func() {
		var beginErr error
		run, beginErr = sidecarsetup.Begin(root)
		began <- beginErr
	}()
	// The installer claims the root at once, so later workers are refused...
	deadline := time.Now().Add(10 * time.Second)
	for {
		snap, err := sidecarsetup.Status(root)
		if err == nil && snap.Live {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the installer never claimed the root")
		}
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case err := <-began:
		t.Fatalf("Begin returned (%v) while a worker was still in its ready handshake", err)
	default:
	}
	if _, err := sidecarsetup.EnterWorker(root); !errors.Is(err, sidecarsetup.ErrSetupLive) {
		t.Fatalf("a second worker during the claim = %v, want ErrSetupLive", err)
	}
	// ...and it mutates only after the handshaking worker is ready.
	guard.Ready()
	select {
	case err := <-began:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Begin never returned after the worker was ready")
	}
	run.Finish(nil)
}

func TestAnInstallerThatCannotOutwaitAWorkerReleasesTheRootUntouched(t *testing.T) {
	defer sidecarsetup.SetWorkerBarrierWaitForTest(50 * time.Millisecond)()
	root := t.TempDir()
	guard, err := sidecarsetup.EnterWorker(root)
	if err != nil {
		t.Fatal(err)
	}
	defer guard.Ready()
	if _, err := sidecarsetup.Begin(root); !errors.Is(err, sidecarsetup.ErrWorkersStarting) {
		t.Fatalf("Begin = %v, want ErrWorkersStarting", err)
	}
	snap, err := sidecarsetup.Status(root)
	if err != nil || snap.Live {
		t.Fatalf("the refused installer left the root live: %+v, %v", snap, err)
	}
}

func TestMarkRecoveredLeavesTheStateAloneWhileAnInstallerHoldsTheLock(t *testing.T) {
	root := t.TempDir()
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	defer run.Finish(errors.New("stop"))
	// The instant after Begin took the lock and before it recorded Installing:
	// the state still says the previous install failed.
	failed := `{"outcome":"failed","error":"boom","revision":3}`
	if err := os.WriteFile(filepath.Join(root, sidecarsetup.StateFile), []byte(failed), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := sidecarsetup.MarkRecovered(root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, sidecarsetup.StateFile))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != failed {
		t.Fatalf("MarkRecovered rewrote the state under a live installer: %s", data)
	}
}

func TestEnterWorkerKeepsTheInstallerBarrierWhenTheStateIsUnreadable(t *testing.T) {
	root := t.TempDir()
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	defer run.Finish(errors.New("stop"))
	if err := os.WriteFile(filepath.Join(root, sidecarsetup.StateFile), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	guard, err := sidecarsetup.EnterWorker(root)
	if guard != nil {
		guard.Ready()
	}
	if !errors.Is(err, sidecarsetup.ErrSetupLive) {
		t.Fatalf("EnterWorker = %v, want ErrSetupLive while an installer holds the lock", err)
	}
}
