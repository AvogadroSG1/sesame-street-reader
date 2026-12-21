//go:build unix

package sidecarsetup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
)

// fileLock is an advisory flock on a file. The kernel drops it when the process
// dies, so a crashed installer never leaves a stale lock.
type fileLock struct{ file *os.File }

func openLockFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open the install lock: %w", err)
	}
	return file, nil
}

// tryLock takes the lock at path without waiting. It returns ErrBusy when
// another open file description holds it, in this process or another.
func tryLock(path string) (*fileLock, error) {
	file, err := openLockFile(path)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrBusy
		}
		return nil, fmt.Errorf("lock the install: %w", err)
	}
	return &fileLock{file: file}, nil
}

// trySharedLock takes a shared lock at path without waiting. Any number of
// shared holders coexist; an exclusive holder excludes them. It returns ErrBusy
// when an exclusive holder has the file.
func trySharedLock(path string) (*fileLock, error) {
	file, err := openSharedLockFile(path)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_SH|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrBusy
		}
		return nil, fmt.Errorf("lock the worker start: %w", err)
	}
	return &fileLock{file: file}, nil
}

func (l *fileLock) release() error {
	// Closing the descriptor drops the lock.
	return l.file.Close()
}

// lockHeld reports whether some other holder has the lock at path. A missing
// file means nobody does.
func lockHeld(path string) (bool, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	lock, err := tryLock(path)
	if errors.Is(err, ErrBusy) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, lock.release()
}

// lockWithin waits up to wait for the lock at path.
func lockWithin(ctx context.Context, path string, wait time.Duration) (*fileLock, error) {
	deadline := time.Now().Add(wait)
	for {
		lock, err := tryLock(path)
		if err == nil {
			return lock, nil
		}
		if !errors.Is(err, ErrBusy) {
			return nil, err
		}
		if !time.Now().Before(deadline) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}
