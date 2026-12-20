package sidecarsetup_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

// helperEnv makes the test binary act as a stand-in installer process.
const helperEnv = "SSR_SETUP_TEST_HELPER"

func TestMain(m *testing.M) {
	switch os.Getenv(helperEnv) {
	case "hold":
		// Begin, say so, then wait to be killed: the installer that is
		// interrupted.
		run, err := sidecarsetup.Begin(os.Getenv("SSR_SETUP_TEST_ROOT"))
		if err != nil {
			os.Exit(3)
		}
		run.Stage("downloading models")
		_ = os.WriteFile(os.Getenv("SSR_SETUP_TEST_SIGNAL"), []byte("began"), 0o644)
		time.Sleep(time.Minute)
		os.Exit(4)
	case "install":
		os.Exit(runStandInInstaller())
	case "launch-and-exit":
		// The server: launch the detached installer, then exit at once.
		spec := sidecarsetup.Spec{Executable: os.Args[0], Root: os.Getenv("SSR_SETUP_TEST_ROOT"), Env: append(os.Environ(), helperEnv+"=install")}
		if err := sidecarsetup.LaunchDetached(context.Background(), spec); err != nil {
			os.Exit(5)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// runStandInInstaller begins an install, waits for the release file, then
// finishes. It is the slow installer the detachment test outlives its server
// with.
func runStandInInstaller() int {
	root := os.Getenv("SSR_SETUP_TEST_ROOT")
	run, err := sidecarsetup.BeginWithin(root, 10*time.Second)
	if err != nil {
		return 3
	}
	run.Stage("downloading models")
	release := os.Getenv("SSR_SETUP_TEST_RELEASE")
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(release); err == nil {
			run.Finish(nil)
			return 0
		}
		time.Sleep(20 * time.Millisecond)
	}
	run.Finish(errors.New("never released"))
	return 6
}

func TestBeginHoldsOneLivePerRootAndFinishPublishesARevision(t *testing.T) {
	root := t.TempDir()
	if snap, err := sidecarsetup.Status(root); err != nil || snap.Present || snap.Live {
		t.Fatalf("a fresh root: snapshot %+v, err %v; want absent and not live", snap, err)
	}
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sidecarsetup.Begin(root); !errors.Is(err, sidecarsetup.ErrBusy) {
		t.Fatalf("a second Begin = %v, want ErrBusy", err)
	}
	run.Stage("syncing the environment")
	snap, err := sidecarsetup.Status(root)
	if err != nil || !snap.Live || snap.Outcome != sidecarsetup.OutcomeInstalling || snap.Stage != "syncing the environment" || snap.Interrupted {
		t.Fatalf("while installing: snapshot %+v, err %v", snap, err)
	}
	run.Finish(nil)
	snap, _ = sidecarsetup.Status(root)
	if snap.Live || snap.Outcome != sidecarsetup.OutcomeReady || snap.Revision != 1 || snap.Interrupted {
		t.Fatalf("after success: snapshot %+v", snap)
	}
	run, err = sidecarsetup.Begin(root)
	if err != nil {
		t.Fatalf("Begin after Finish: %v", err)
	}
	run.Finish(errors.New("uv exploded"))
	snap, _ = sidecarsetup.Status(root)
	if snap.Outcome != sidecarsetup.OutcomeFailed || snap.Error != "uv exploded" || snap.Revision != 1 || snap.Live || snap.Interrupted {
		t.Fatalf("after failure: snapshot %+v; a failure must keep the revision and record the cause", snap)
	}
}

func TestAnInstallerKilledBeforeFinishingIsInterrupted(t *testing.T) {
	root := t.TempDir()
	signal := filepath.Join(t.TempDir(), "began")
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), helperEnv+"=hold", "SSR_SETUP_TEST_ROOT="+root, "SSR_SETUP_TEST_SIGNAL="+signal)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the installer to begin", func() bool { _, err := os.Stat(signal); return err == nil })
	if snap, _ := sidecarsetup.Status(root); !snap.Live || snap.Interrupted {
		t.Fatalf("while the installer runs: %+v", snap)
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	snap, err := sidecarsetup.Status(root)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Live || !snap.Interrupted || snap.Outcome != sidecarsetup.OutcomeInstalling {
		t.Fatalf("after the kill: %+v, want interrupted and not live", snap)
	}
	// An interrupted install does not block a manual repair.
	run, err := sidecarsetup.Begin(root)
	if err != nil {
		t.Fatalf("Begin over an interrupted install: %v", err)
	}
	run.Finish(nil)
	if snap, _ := sidecarsetup.Status(root); snap.Interrupted || snap.Outcome != sidecarsetup.OutcomeReady {
		t.Fatalf("after the repair: %+v", snap)
	}
}

func TestTryStartLaunchesOncePerRootUnderConcurrency(t *testing.T) {
	root := t.TempDir()
	var launches atomic.Int32
	release := make(chan struct{})
	launch := func(_ context.Context, spec sidecarsetup.Spec) error {
		launches.Add(1)
		// The controlled installer: begin on its own goroutine and hold.
		go func() {
			run, err := sidecarsetup.BeginWithin(spec.Root, 10*time.Second)
			if err != nil {
				return
			}
			<-release
			run.Finish(nil)
		}()
		return nil
	}
	var wg sync.WaitGroup
	var started atomic.Int32
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := sidecarsetup.TryStart(context.Background(), root, sidecarsetup.Spec{Root: root}, launch)
			if err != nil {
				t.Error(err)
				return
			}
			if got.Started {
				started.Add(1)
			} else if !got.Snapshot.Live {
				t.Errorf("a call that did not start saw %+v, want a live install", got.Snapshot)
			}
		}()
	}
	wg.Wait()
	if launches.Load() != 1 || started.Load() != 1 {
		t.Fatalf("launches = %d, started = %d; want exactly one of each", launches.Load(), started.Load())
	}
	close(release)
	waitFor(t, "the install to finish", func() bool { s, _ := sidecarsetup.Status(root); return s.Outcome == sidecarsetup.OutcomeReady })
}

func TestTryStartRefusesAfterAFailureAndAnInterruption(t *testing.T) {
	root := t.TempDir()
	run, _ := sidecarsetup.Begin(root)
	run.Finish(errors.New("no network"))
	var launches int
	launch := func(context.Context, sidecarsetup.Spec) error { launches++; return nil }
	got, err := sidecarsetup.TryStart(context.Background(), root, sidecarsetup.Spec{Root: root}, launch)
	if err != nil || got.Started || launches != 0 || got.Snapshot.Outcome != sidecarsetup.OutcomeFailed || got.Snapshot.Error != "no network" {
		t.Fatalf("after a failure: %+v err %v launches %d; want no start and the failure", got, err, launches)
	}
}

func TestTryStartRecordsALaunchFailure(t *testing.T) {
	root := t.TempDir()
	launch := func(context.Context, sidecarsetup.Spec) error { return errors.New("cannot start the installer") }
	got, err := sidecarsetup.TryStart(context.Background(), root, sidecarsetup.Spec{Root: root}, launch)
	if err != nil || got.Started || got.Snapshot.Outcome != sidecarsetup.OutcomeFailed || got.Snapshot.Error != "could not start the installer: cannot start the installer" {
		t.Fatalf("launch failure: %+v err %v", got, err)
	}
	// The failure now blocks a retry until a manual repair.
	again, _ := sidecarsetup.TryStart(context.Background(), root, sidecarsetup.Spec{Root: root}, func(context.Context, sidecarsetup.Spec) error { t.Error("retried"); return nil })
	if again.Started {
		t.Fatal("a failed launch must block automatic retries")
	}
}

func TestTryStartTreatsAnUnclaimedLaunchAsLiveOnlyWithinTheGrace(t *testing.T) {
	root := t.TempDir()
	restore := sidecarsetup.SetClockForTest(time.Now)
	defer restore()
	var launches int
	noop := func(context.Context, sidecarsetup.Spec) error { launches++; return nil }
	if got, _ := sidecarsetup.TryStart(context.Background(), root, sidecarsetup.Spec{Root: root}, noop); !got.Started {
		t.Fatal("the first call must start")
	}
	if got, _ := sidecarsetup.TryStart(context.Background(), root, sidecarsetup.Spec{Root: root}, noop); got.Started || !got.Snapshot.Live {
		t.Fatalf("inside the grace: %+v, want live", got)
	}
	later := time.Now().Add(sidecarsetup.StartGrace + time.Second)
	restore = sidecarsetup.SetClockForTest(func() time.Time { return later })
	defer restore()
	got, _ := sidecarsetup.TryStart(context.Background(), root, sidecarsetup.Spec{Root: root}, noop)
	if got.Started || got.Snapshot.Live || !got.Snapshot.Interrupted || launches != 1 {
		t.Fatalf("past the grace: %+v launches %d; want an interrupted install that blocks a retry", got, launches)
	}
}

func TestMarkRecoveredClearsAFailureAndPublishesARevision(t *testing.T) {
	root := t.TempDir()
	run, _ := sidecarsetup.Begin(root)
	run.Finish(errors.New("boom"))
	if err := sidecarsetup.MarkRecovered(root); err != nil {
		t.Fatal(err)
	}
	snap, _ := sidecarsetup.Status(root)
	if snap.Outcome != sidecarsetup.OutcomeReady || snap.Error != "" || snap.Revision != 1 {
		t.Fatalf("after recovery: %+v", snap)
	}
}

// The installer must outlive the process that launched it. The "server" here is
// a child of the test that launches the installer and exits at once.
func TestDetachedInstallerOutlivesTheProcessThatLaunchedIt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("covered by reasoning and the Windows CI smoke run: this test needs a console-less process tree the CI runner cannot observe reliably")
	}
	root := t.TempDir()
	release := filepath.Join(t.TempDir(), "release")
	server := exec.Command(os.Args[0])
	server.Env = append(os.Environ(), helperEnv+"=launch-and-exit", "SSR_SETUP_TEST_ROOT="+root, "SSR_SETUP_TEST_RELEASE="+release)
	if err := server.Run(); err != nil {
		t.Fatalf("the stand-in server: %v", err)
	}
	// The server has exited. The installer must still be alive and holding the lock.
	waitFor(t, "the installer to begin after its server exited", func() bool {
		s, _ := sidecarsetup.Status(root)
		return s.Live && s.Outcome == sidecarsetup.OutcomeInstalling && s.Stage == "downloading models"
	})
	if err := os.WriteFile(release, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the installer to finish on its own", func() bool {
		s, _ := sidecarsetup.Status(root)
		return s.Outcome == sidecarsetup.OutcomeReady && !s.Live
	})
}

func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if done() {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// A probe of the lock is momentary, but an installer that starts at that instant
// must not take it for a second installer.
func TestAnInstallerThatStartsDuringProbesStillClaimsTheRoot(t *testing.T) {
	root := t.TempDir()
	noop := func(context.Context, sidecarsetup.Spec) error { return nil }
	if got, err := sidecarsetup.TryStart(context.Background(), root, sidecarsetup.Spec{Root: root}, noop); err != nil || !got.Started {
		t.Fatalf("TryStart: %+v %v", got, err)
	}
	stop := make(chan struct{})
	var probes sync.WaitGroup
	for i := 0; i < 4; i++ {
		probes.Add(1)
		go func() {
			defer probes.Done()
			for {
				select {
				case <-stop:
					return
				default:
					_, _ = sidecarsetup.Status(root)
				}
			}
		}()
	}
	run, err := sidecarsetup.BeginWithin(root, 5*time.Second)
	close(stop)
	probes.Wait()
	if err != nil {
		t.Fatalf("BeginWithin during probes: %v", err)
	}
	run.Finish(nil)
}
