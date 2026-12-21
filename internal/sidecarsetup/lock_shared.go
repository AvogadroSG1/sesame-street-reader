//go:build unix || windows

package sidecarsetup

import (
	"errors"
	"os"
	"syscall"
)

// openSharedLockFile opens the worker lock for a reader. A reader must be able to
// use an installation whose root it cannot write, so when creating or writing
// the file is refused it opens an existing file read-only: a shared lock needs
// no write access. When the file does not exist there, no installer has ever
// run with this lock, and the barrier is skipped as on a platform without locks.
func openSharedLockFile(path string) (*os.File, error) {
	file, err := openLockFile(path)
	if err == nil {
		return file, nil
	}
	if !errors.Is(err, os.ErrPermission) && !errors.Is(err, syscall.EROFS) {
		return nil, err
	}
	readOnly, openErr := os.Open(path)
	switch {
	case openErr == nil:
		return readOnly, nil
	case errors.Is(openErr, os.ErrNotExist):
		return nil, errNoLock
	}
	return nil, err
}
