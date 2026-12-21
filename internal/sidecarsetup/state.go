package sidecarsetup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Files under a Sidecar root. The state file is JSON. The two lock files hold no
// data: the operating system's file lock is the signal.
const (
	// StateFile is the persistent install state.
	StateFile = "install-state.json"
	// InstallLockFile is held for as long as an installer runs.
	InstallLockFile = "install.lock"
	// StartLockFile is held for the short check-and-launch of an approved setup.
	StartLockFile = "install-start.lock"
	// LogFile receives the output of a detached installer.
	LogFile = "install.log"
	// WorkerLockFile is held shared by a worker for as long as it takes to
	// become ready, and exclusively for an instant by an installer that waits
	// for those handshakes to end.
	WorkerLockFile = "worker-start.lock"
)

// The outcomes an install state records.
const (
	// OutcomeStarting means a detached installer was launched and has not yet
	// taken the lock.
	OutcomeStarting = "starting"
	// OutcomeInstalling means an installer holds the lock and is working.
	OutcomeInstalling = "installing"
	// OutcomeReady means the last install finished.
	OutcomeReady = "ready"
	// OutcomeFailed means the last install failed. It blocks automatic retries.
	OutcomeFailed = "failed"
)

// StartGrace is how long a launched installer may take to claim the lock before
// the install counts as interrupted.
const StartGrace = 60 * time.Second

// maxErrorBytes bounds the recorded failure cause.
const maxErrorBytes = 1000

// workerBarrierWait bounds how long an installer waits for the ready handshakes
// of workers that started before it claimed the root. A handshake is bounded by
// the Sidecar's startup timeout, so this is a little longer.
var workerBarrierWait = 200 * time.Second

// SetWorkerBarrierWaitForTest shortens the wait for starting workers and returns
// a function that restores it.
func SetWorkerBarrierWaitForTest(wait time.Duration) (restore func()) {
	previous := workerBarrierWait
	workerBarrierWait = wait
	return func() { workerBarrierWait = previous }
}

// ErrBusy is returned by Begin when another installer holds the root.
var ErrBusy = errors.New("another sidecar install is running for this root")

var (
	clockMu sync.Mutex
	clock   = time.Now
)

// SetClockForTest replaces the clock and returns a function that restores it. It
// is a seam for tests of the launch grace.
func SetClockForTest(now func() time.Time) (restore func()) {
	clockMu.Lock()
	defer clockMu.Unlock()
	previous := clock
	clock = now
	return func() {
		clockMu.Lock()
		defer clockMu.Unlock()
		clock = previous
	}
}

func now() time.Time {
	clockMu.Lock()
	defer clockMu.Unlock()
	return clock()
}

// State is the persistent record of the install at one Sidecar root.
type State struct {
	// Version is the format of the file.
	Version int `json:"version"`
	// Outcome is starting, installing, ready or failed.
	Outcome string `json:"outcome"`
	// Stage names the step an installer is on, such as "downloading models".
	Stage string `json:"stage,omitempty"`
	// PID is the installer process, once it has claimed the lock.
	PID int `json:"pid,omitempty"`
	// Revision counts the installs that finished and every recovery noticed. A
	// failure keeps the previous revision.
	Revision int64 `json:"revision"`
	// Error is the cause of a failure.
	Error string `json:"error,omitempty"`
	// Started is when the current or last install began.
	Started time.Time `json:"started"`
	// Updated is when the file was last written.
	Updated time.Time `json:"updated"`
}

// Snapshot is the state together with whether an installer is alive.
type Snapshot struct {
	State
	// Present is whether a state file exists.
	Present bool
	// Live is whether an installer holds the lock, or was launched too recently
	// to have claimed it.
	Live bool
	// Interrupted is whether the state says an install was under way but none is
	// alive.
	Interrupted bool
}

// probeMu keeps this process's own probes from meeting each other.
var probeMu sync.Mutex

// probeLock reports whether another holder has the install lock.
func probeLock(path string) (bool, error) {
	probeMu.Lock()
	defer probeMu.Unlock()
	return lockHeld(path)
}

func statePath(root string) string { return filepath.Join(root, StateFile) }

// readState reads the state file. A missing file is not an error.
func readState(root string) (State, bool, error) {
	var data []byte
	err := retrySharing(func() (err error) {
		data, err = os.ReadFile(statePath(root))
		return err
	})
	if errors.Is(err, os.ErrNotExist) {
		return State{}, false, nil
	}
	if err != nil {
		return State{}, false, fmt.Errorf("read the install state: %w", err)
	}
	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, false, fmt.Errorf("read the install state %s: %w", statePath(root), err)
	}
	return state, true, nil
}

// retrySharing runs op again while Windows refuses it because another handle
// has the state file open: a reader blocks the replacing rename there, and the
// rename blocks a reader. Elsewhere, and for a missing file, it runs op once.
func retrySharing(op func() error) error {
	err := op()
	if runtime.GOOS != "windows" {
		return err
	}
	for attempt := 0; err != nil && !errors.Is(err, os.ErrNotExist) && attempt < 100; attempt++ {
		time.Sleep(5 * time.Millisecond)
		err = op()
	}
	return err
}

// writeState replaces the state file atomically.
func writeState(root string, state State) error {
	state.Version = 1
	state.Updated = now().UTC()
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create the sidecar root: %w", err)
	}
	temp, err := os.CreateTemp(root, StateFile+".*.tmp")
	if err != nil {
		return fmt.Errorf("write the install state: %w", err)
	}
	name := temp.Name()
	_, werr := temp.Write(append(data, '\n'))
	cerr := temp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("write the install state: %w", err)
	}
	if err := retrySharing(func() error { return os.Rename(name, statePath(root)) }); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("write the install state: %w", err)
	}
	return nil
}

// Status reads the install state at root and checks whether an installer is
// alive. It never changes anything.
func Status(root string) (Snapshot, error) {
	state, present, err := readState(root)
	if err != nil {
		return Snapshot{}, err
	}
	snap := Snapshot{State: state, Present: present}
	if !present || (state.Outcome != OutcomeStarting && state.Outcome != OutcomeInstalling) {
		return snap, nil
	}
	held, err := probeLock(filepath.Join(root, InstallLockFile))
	if err != nil {
		return Snapshot{}, err
	}
	switch {
	case held:
		snap.Live = true
	case state.Outcome == OutcomeStarting && now().Sub(state.Updated) < StartGrace:
		snap.Live = true
	default:
		snap.Interrupted = true
	}
	return snap, nil
}

// Run is one installer's claim on a root. The installer reports its stage and
// ends the run with Finish.
type Run struct {
	root  string
	lock  *fileLock
	state State
}

// Begin claims root for the calling installer. It returns ErrBusy while another
// installer holds it. It records the install as under way.
func Begin(root string) (*Run, error) { return BeginWithin(root, 0) }

// BeginWithin is Begin that keeps trying for up to wait. A caller that checks
// whether an installer is alive takes the lock for an instant, so an installer
// that has just started can meet that probe. It is the installer's own start
// that should wait out the probe, and it is a real second installer that is
// still there when the wait ends.
func BeginWithin(root string, wait time.Duration) (*Run, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create the sidecar root: %w", err)
	}
	run, err := claim(root, wait)
	if err != nil {
		return nil, err
	}
	// The claim is visible, so no new worker starts. Wait out the ones that were
	// already in their ready handshake before this installer changes anything.
	if err := waitForWorkers(root, workerBarrierWait); err != nil {
		run.Finish(err)
		return nil, err
	}
	return run, nil
}

// claim takes the install lock and publishes the installing state under the
// start lock, so an automatic launch (which decides and writes under that lock)
// and a manual claim never interleave. The start lock is held only for the claim,
// never while waiting for the install lock, so a probe that holds the install
// lock for an instant is waited out without blocking launches.
func claim(root string, wait time.Duration) (*Run, error) {
	deadline := time.Now().Add(wait)
	for {
		startLock, err := lockWithin(context.Background(), filepath.Join(root, StartLockFile), startLockWait)
		if err != nil {
			return nil, err
		}
		lock, err := tryLock(filepath.Join(root, InstallLockFile))
		if err == nil {
			previous, _, _ := readState(root)
			run := &Run{root: root, lock: lock, state: State{
				Outcome:  OutcomeInstalling,
				PID:      os.Getpid(),
				Revision: previous.Revision,
				Started:  now().UTC(),
			}}
			err = writeState(root, run.state)
			_ = startLock.release()
			if err != nil {
				_ = lock.release()
				return nil, err
			}
			return run, nil
		}
		_ = startLock.release()
		if !errors.Is(err, ErrBusy) || !time.Now().Before(deadline) {
			return nil, err
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Stage records the step the installer is on. A failure to write is ignored: the
// state is a report, and the install matters more.
func (r *Run) Stage(stage string) {
	r.state.Stage = stage
	_ = writeState(r.root, r.state)
}

// Finish ends the run. A nil error publishes a new revision. Any other error
// records the failure and keeps the revision. The lock is released last, so a
// reader that sees the lock free sees the final state.
func (r *Run) Finish(err error) { _ = r.Complete(err) }

// Complete is Finish that reports a failure to publish the outcome. A nil err
// that cannot be published as a new revision is a failed setup: the state stays
// as it was, the lock is still released, and the caller must report the error.
func (r *Run) Complete(err error) error {
	r.state.PID = 0
	if err == nil {
		r.state.Outcome, r.state.Stage, r.state.Error = OutcomeReady, "", ""
		r.state.Revision++
	} else {
		r.state.Outcome, r.state.Stage = OutcomeFailed, ""
		r.state.Error = shorten(err.Error())
	}
	writeErr := writeState(r.root, r.state)
	_ = r.lock.release()
	if writeErr != nil && err == nil {
		return fmt.Errorf("publish the install revision: %w", writeErr)
	}
	return nil
}

// shorten bounds a recorded failure to one line of limited length.
func shorten(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) > maxErrorBytes {
		cut := maxErrorBytes
		for cut > 0 && text[cut]&0xC0 == 0x80 {
			cut--
		}
		text = text[:cut] + "..."
	}
	return text
}

// MarkRecovered records that the Sidecar at root works again after a failure or
// an interruption: a repair that did not go through Begin. It publishes a new
// revision and clears the failure. It does nothing while an installer is alive.
func MarkRecovered(root string) error {
	startLock, err := lockWithin(context.Background(), filepath.Join(root, StartLockFile), startLockWait)
	if err != nil {
		return fmt.Errorf("wait for the install start lock: %w", err)
	}
	defer func() { _ = startLock.release() }()
	// The install lock excludes BeginWithin, so no installer can claim the root
	// between the check below and the write. A busy lock is a live installer.
	installLock, err := tryLock(filepath.Join(root, InstallLockFile))
	switch {
	case errors.Is(err, ErrBusy):
		return nil
	case err != nil && !errors.Is(err, errNoLock):
		return fmt.Errorf("take the install lock: %w", err)
	case err == nil:
		defer func() { _ = installLock.release() }()
	}
	state, present, err := readState(root)
	if err != nil {
		return err
	}
	// A launch inside the grace has not claimed the lock yet.
	if present && state.Outcome == OutcomeStarting && now().Sub(state.Updated) < StartGrace {
		return nil
	}
	state.Outcome, state.Stage, state.Error, state.PID = OutcomeReady, "", "", 0
	state.Revision++
	return writeState(root, state)
}

// Spec says what a launched installer runs and where.
type Spec struct {
	// Executable is the absolute path of the running executable.
	Executable string
	// Root is the Sidecar root to install into.
	Root string
	// Env is the environment of the installer. Nil inherits the process's.
	Env []string
}

// Launcher starts an installer without waiting for it. The installer claims the
// root itself with Begin. Tests replace the real launcher.
type Launcher func(ctx context.Context, spec Spec) error

// Start is the outcome of TryStart.
type Start struct {
	// Started is whether this call launched an installer.
	Started bool
	// Snapshot is the install state the decision saw, or the state after a launch.
	Snapshot Snapshot
}

// startLockWait bounds the wait for the start lock, which is only ever held
// while a decision is made.
const startLockWait = 10 * time.Second

// TryStart launches an installer unless one is alive or an earlier install
// failed or was interrupted. The check and the launch happen under one lock for
// the root, so concurrent callers in any process launch at most one installer. A
// launch that fails is recorded as a failed install.
func TryStart(ctx context.Context, root string, spec Spec, launch Launcher) (Start, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return Start{}, fmt.Errorf("create the sidecar root: %w", err)
	}
	startLock, err := lockWithin(ctx, filepath.Join(root, StartLockFile), startLockWait)
	if err != nil {
		return Start{}, fmt.Errorf("wait for the install start lock: %w", err)
	}
	defer func() { _ = startLock.release() }()

	snap, err := Status(root)
	if err != nil {
		return Start{}, err
	}
	if snap.Live || snap.Interrupted || snap.Outcome == OutcomeFailed {
		return Start{Snapshot: snap}, nil
	}
	starting := State{Outcome: OutcomeStarting, Revision: snap.Revision, Started: now().UTC()}
	if err := writeState(root, starting); err != nil {
		return Start{}, err
	}
	if err := launch(ctx, spec); err != nil {
		starting.Outcome, starting.Error = OutcomeFailed, shorten("could not start the installer: "+err.Error())
		_ = writeState(root, starting)
		failed, _ := Status(root)
		return Start{Snapshot: failed}, nil
	}
	started, _ := Status(root)
	return Start{Started: true, Snapshot: started}, nil
}
