package preferences

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

const (
	writeLockDomain  = "sesame-street-reader:preferences:write-lock:v1\x00"
	writeLockTimeout = 30 * time.Second
	writeLockPoll    = 10 * time.Millisecond
)

var errLockBusy = errors.New("preferences write lock is busy")

var (
	inProcLocksMu sync.Mutex
	inProcLocks   = map[string]chan struct{}{}
)

func inProcSem(key string) chan struct{} {
	inProcLocksMu.Lock()
	defer inProcLocksMu.Unlock()
	sem, ok := inProcLocks[key]
	if !ok {
		sem = make(chan struct{}, 1)
		inProcLocks[key] = sem
	}
	return sem
}

// resolvedTarget pairs the exact on-disk path to operate on with its canonical
// identity key (used for cross-process lock keys and if_match destination
// binding). On case-insensitive filesystems, canonicalKey normalizes casing so
// case aliases and absent-vs-present paths map to the same key while
// case-sensitive filesystems preserve exact case.
type resolvedTarget struct {
	resolved     string
	canonicalKey string
}

// WriteLock is a cooperating cross-process exclusive lock for one preferences
// destination path.
//
// It serializes cooperating CLI (`preferences`) and MCP Server
// (`update_target_values`) writers against the same canonical destination path,
// both across goroutines within one process and across separate OS processes.
// Lock files live in a shared user-owned cache directory (independent of
// TMPDIR/TMP/TEMP) outside the preferences and project trees so locking never
// creates or modifies target directories.
//
// WriteLock does not provide atomic compare-and-swap against arbitrary
// non-cooperating external text editors.
type WriteLock struct {
	sem      chan struct{}
	key      string
	osLock   *osFileLock
	released bool
}

// AcquireWriteLock acquires the cooperating in-process and cross-process
// exclusive lock for targetPath. Callers must call Release when done.
func AcquireWriteLock(targetPath string) (*WriteLock, error) {
	return AcquireWriteLockContext(context.Background(), targetPath)
}

// AcquireWriteLockContext acquires the cooperating in-process and cross-process
// exclusive lock for targetPath, aborting promptly if ctx is cancelled.
func AcquireWriteLockContext(ctx context.Context, targetPath string) (*WriteLock, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dest, err := resolveTargetDestination(targetPath)
	if err != nil {
		return nil, fmt.Errorf("resolve preferences lock target %s: %w", targetPath, err)
	}
	return acquireWriteLockForCanonicalKey(ctx, dest.canonicalKey)
}

// AcquireUserWriteLockContext resolves the User Preferences path from env and
// acquires the cooperating lock for its current canonical destination, retrying
// if an ancestor symlink shifted while waiting for the lock.
func AcquireUserWriteLockContext(ctx context.Context, env hostenv.Env) (*WriteLock, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	for range 4 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		userFile, err := UserFileIn(env)
		if err != nil {
			return nil, err
		}
		dest, err := resolveTargetDestination(userFile)
		if err != nil {
			return nil, fmt.Errorf("resolve preferences lock target %s: %w", userFile, err)
		}
		lock, err := acquireWriteLockForCanonicalKey(ctx, dest.canonicalKey)
		if err != nil {
			return nil, err
		}
		curFile, err := UserFileIn(env)
		if err != nil {
			_ = lock.Release()
			return nil, err
		}
		curDest, err := resolveTargetDestination(curFile)
		if err != nil {
			_ = lock.Release()
			return nil, fmt.Errorf("resolve preferences lock target %s: %w", curFile, err)
		}
		if curDest.canonicalKey == dest.canonicalKey {
			return lock, nil
		}
		_ = lock.Release()
	}
	return nil, errors.New("preferences destination changed repeatedly while acquiring lock")
}

// afterIfMatchLockPreflight is a test-only hook invoked immediately after
// AcquireUserWriteLockWithIfMatchContext passes initial destination checks and
// right before waiting for the destination lock. Nil in production.
var afterIfMatchLockPreflight func()

// AcquireUserWriteLockWithIfMatchContext verifies that ifMatch binds the
// current canonical User Preferences destination and acquires the cooperating
// cross-process write lock for that destination only. If ifMatch is malformed,
// retargeted, or the destination cannot be resolved—either before or while
// waiting for the lock—it releases any acquired lock and returns
// ErrIfMatchMismatch without retrying on a new destination.
func AcquireUserWriteLockWithIfMatchContext(ctx context.Context, env hostenv.Env, ifMatch string) (*WriteLock, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	_, dest, err := verifyUserIfMatchDestination(env, ifMatch)
	if err != nil {
		return nil, err
	}
	if afterIfMatchLockPreflight != nil {
		afterIfMatchLockPreflight()
	}
	lock, err := acquireWriteLockForCanonicalKey(ctx, dest.canonicalKey)
	if err != nil {
		if ctx.Err() == nil {
			if _, curDest, checkErr := verifyUserIfMatchDestination(env, ifMatch); checkErr != nil || curDest.canonicalKey != dest.canonicalKey {
				return nil, ErrIfMatchMismatch
			}
		}
		return nil, err
	}
	_, curDest, err := verifyUserIfMatchDestination(env, ifMatch)
	if err != nil || curDest.canonicalKey != dest.canonicalKey {
		_ = lock.Release()
		return nil, ErrIfMatchMismatch
	}
	return lock, nil
}

func acquireWriteLockForCanonicalKey(ctx context.Context, canonicalKey string) (*WriteLock, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	key := hashLockKey(canonicalKey)
	dir, err := ensureWriteLockDir()
	if err != nil {
		return nil, err
	}
	sem := inProcSem(key)
	select {
	case sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	lockPath := filepath.Join(dir, key+".lock")
	osLock, err := acquireOSLock(ctx, lockPath, writeLockTimeout)
	if err != nil {
		<-sem
		return nil, err
	}
	return &WriteLock{sem: sem, key: key, osLock: osLock}, nil
}

// Release drops the OS lock and the in-process lock. The lock file itself is
// never unlinked, avoiding inode-split races between concurrent lockers.
func (l *WriteLock) Release() error {
	if l == nil || l.released {
		return nil
	}
	l.released = true
	var err error
	if l.osLock != nil {
		err = l.osLock.release()
		l.osLock = nil
	}
	if l.sem != nil {
		<-l.sem
		l.sem = nil
	}
	return err
}

func (l *WriteLock) matchesCanonicalKey(canonicalKey string) bool {
	if l == nil || l.released || canonicalKey == "" {
		return false
	}
	return hashLockKey(canonicalKey) == l.key
}

// WithUserLock runs fn while holding the cooperating cross-process write lock
// for the User Preferences file resolved from env.
func WithUserLock(env hostenv.Env, fn func(lock *WriteLock) error) error {
	lock, err := AcquireUserWriteLockContext(context.Background(), env)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Release() }()
	return fn(lock)
}

func hashLockKey(canonicalKey string) string {
	sum := sha256.Sum256([]byte(writeLockDomain + canonicalKey))
	return hex.EncodeToString(sum[:])
}

// resolveTargetDestination resolves the longest existing ancestor directory of
// path through symlinks and true on-disk casing (F_GETPATH on macOS,
// GetFinalPathNameByHandle on Windows), then rejoins the remaining cleaned
// segments without following a symlink at the final file component itself.
//
// When the longest existing ancestor lives on a case-insensitive filesystem,
// canonicalKey normalizes casing so case aliases and absent-vs-present paths
// produce the exact same identity key, while case-sensitive volumes keep exact
// case.
func resolveTargetDestination(path string) (resolvedTarget, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return resolvedTarget{}, err
	}
	abs = filepath.Clean(abs)
	dir := filepath.Dir(abs)
	base := filepath.Base(abs)
	if dir == abs {
		return resolvedTarget{resolved: abs, canonicalKey: abs}, nil
	}

	var revTail []string
	cur := dir
	for {
		resolvedDir, evalErr := filepath.EvalSymlinks(cur)
		if evalErr == nil {
			missingDirs := make([]string, len(revTail))
			for i := range len(revTail) {
				missingDirs[i] = revTail[len(revTail)-1-i]
			}
			return canonicalizeDestination(resolvedDir, missingDirs, base)
		}
		if !missing(evalErr) {
			return resolvedTarget{}, evalErr
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return resolvedTarget{resolved: abs, canonicalKey: abs}, nil
		}
		revTail = append(revTail, filepath.Base(cur))
		cur = parent
	}
}

func acquireOSLock(ctx context.Context, path string, timeout time.Duration) (*osFileLock, error) {
	deadline := time.Now().Add(timeout)
	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		lock, err := tryExclusiveLock(path)
		if err == nil {
			return lock, nil
		}
		if !errors.Is(err, errLockBusy) {
			return nil, err
		}
		if onLockBusy != nil {
			onLockBusy(path)
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, fmt.Errorf("acquire preferences write lock: timed out after %s", timeout)
		}
		wait := writeLockPoll
		if remaining < wait {
			wait = remaining
		}
		if timer == nil {
			timer = time.NewTimer(wait)
		} else {
			timer.Reset(wait)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}
