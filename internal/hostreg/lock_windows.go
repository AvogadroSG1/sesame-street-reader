//go:build windows

package hostreg

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

// lockFile is a LockFileEx lock on the first byte. Windows drops it when the
// handle closes or the process dies.
type lockFile struct{ file *os.File }

func tryLock(path string) (*lockFile, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open the lock: %w", errors.Unwrap(err))
	}
	var overlapped windows.Overlapped
	err = windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &overlapped)
	if err != nil {
		_ = file.Close()
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) || errors.Is(err, windows.ERROR_IO_PENDING) {
			return nil, errBusy
		}
		return nil, fmt.Errorf("take the lock: %w", err)
	}
	return &lockFile{file: file}, nil
}

func (l *lockFile) release() {
	var overlapped windows.Overlapped
	_ = windows.UnlockFileEx(windows.Handle(l.file.Fd()), 0, 1, 0, &overlapped)
	_ = l.file.Close()
}

func lockWithin(ctx context.Context, path string, wait time.Duration) (*lockFile, error) {
	deadline := time.Now().Add(wait)
	for {
		lock, err := tryLock(path)
		if err == nil || !errors.Is(err, errBusy) || !time.Now().Before(deadline) {
			return lock, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}
