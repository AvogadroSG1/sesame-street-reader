package sidecarsetup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// ErrSetupLive is returned by EnterWorker while an installer owns the root. No
// worker may start there, and no daemon may be dialled.
var ErrSetupLive = errors.New("a sidecar install is running for this root")

// errNoLock is what a platform without file locks reports. A worker then starts
// unguarded, as it did before guards existed.
var errNoLock = errors.New("install locking is not supported on this platform")

// ErrNoLocking is returned by Begin on a platform that has no file locks. It is
// the only coordination failure a caller may run past. Every other failure means
// an installer must not start.
var ErrNoLocking = errNoLock

// ErrWorkersStarting is returned by Begin when a worker's ready handshake did
// not end in time. The installer released the root and changed nothing.
var ErrWorkersStarting = errors.New("a sidecar worker is still starting for this root")

// Revision returns the published install revision of root as text. It is empty
// for a legacy root with no marker, for a root whose first install has not
// finished, and when the state cannot be read. CLI and MCP both put it in the
// daemon key, so they share one daemon per revision.
func Revision(root string) string {
	state, present, err := readState(root)
	if err != nil || !present || state.Revision <= 0 {
		return ""
	}
	return strconv.FormatInt(state.Revision, 10)
}

// Guard is one worker's claim on a root while it becomes ready.
type Guard struct{ lock *fileLock }

// EnterWorker claims root for a worker that is about to start or dial a Sidecar.
// It returns ErrSetupLive when an installer owns the root. Otherwise the guard
// excludes installer mutation until Ready, so a worker never loads models from
// files that an installer is changing. A root that does not exist has no
// installer and is not created.
func EnterWorker(root string) (*Guard, error) {
	if _, err := os.Stat(root); err != nil {
		return &Guard{}, nil
	}
	lock, err := trySharedLock(filepath.Join(root, WorkerLockFile))
	if errors.Is(err, errNoLock) {
		return &Guard{}, nil
	}
	if err != nil {
		// An installer's barrier holds the file exclusively for an instant.
		if errors.Is(err, ErrBusy) {
			return nil, ErrSetupLive
		}
		return nil, err
	}
	// The claim comes first: an installer that wins the race after this point
	// waits for Ready, and one that won before it is seen here.
	snap, err := Status(root)
	live := err == nil && snap.Live
	if err != nil {
		// An unreadable state must not hide an installer: ask the lock itself.
		held, probeErr := probeLock(filepath.Join(root, InstallLockFile))
		live = probeErr == nil && held
	}
	if live {
		_ = lock.release()
		return nil, ErrSetupLive
	}
	return &Guard{lock: lock}, nil
}

// Ready ends the claim. It is safe to call more than once.
func (g *Guard) Ready() {
	if g == nil || g.lock == nil {
		return
	}
	_ = g.lock.release()
	g.lock = nil
}

// waitForWorkers blocks until no worker is in its ready handshake.
func waitForWorkers(root string, wait time.Duration) error {
	if _, err := os.Stat(root); err != nil {
		return nil
	}
	lock, err := lockWithin(context.Background(), filepath.Join(root, WorkerLockFile), wait)
	if errors.Is(err, errNoLock) {
		return nil
	}
	if err != nil {
		if errors.Is(err, ErrBusy) {
			return ErrWorkersStarting
		}
		return fmt.Errorf("wait for workers that are starting: %w", err)
	}
	return lock.release()
}
