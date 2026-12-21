//go:build unix

package hostreg

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
)

// lockFile is an advisory flock. The kernel drops it when the process dies.
type lockFile struct{ file *os.File }

func tryLock(path string) (*lockFile, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open the lock: %w", errors.Unwrap(err))
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errBusy
		}
		return nil, fmt.Errorf("take the lock: %w", err)
	}
	return &lockFile{file: file}, nil
}

func (l *lockFile) release() { _ = l.file.Close() }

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
