//go:build windows

package preferences

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

type osFileLock struct{ file *os.File }

// ensureWriteLockDir resolves the user's OS LocalAppData folder via the
// Windows Known Folder API (independent of TMP/TEMP/LocalAppData environment
// overrides) and verifies the lock directory is not a reparse point.
func ensureWriteLockDir() (string, error) {
	base, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", fmt.Errorf("resolve LocalAppData for preferences lock: %w", err)
	}
	dir := filepath.Join(base, "sesame-street-reader", "pref-locks")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create preferences lock directory: %w", err)
	}
	ptr, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return "", fmt.Errorf("encode preferences lock directory path: %w", err)
	}
	attrs, err := windows.GetFileAttributes(ptr)
	if err != nil {
		return "", fmt.Errorf("inspect preferences lock directory: %w", err)
	}
	if attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return "", fmt.Errorf("preferences lock directory %s is a reparse point", dir)
	}
	if attrs&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
		return "", fmt.Errorf("preferences lock directory %s is not a directory", dir)
	}
	return dir, nil
}

func tryExclusiveLock(path string) (*osFileLock, error) {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, fmt.Errorf("encode preferences lock path: %w", err)
	}
	handle, err := windows.CreateFile(
		ptr,
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_ALWAYS,
		windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("open preferences lock: %w", err)
	}
	var fi windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &fi); err != nil {
		_ = windows.CloseHandle(handle)
		return nil, fmt.Errorf("inspect preferences lock: %w", err)
	}
	if fi.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || fi.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0 {
		_ = windows.CloseHandle(handle)
		return nil, fmt.Errorf("preferences lock %s is not a regular file", path)
	}
	file := os.NewFile(uintptr(handle), path)
	var overlapped windows.Overlapped
	err = windows.LockFileEx(
		windows.Handle(file.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0, 1, 0,
		&overlapped,
	)
	if err != nil {
		_ = file.Close()
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) || errors.Is(err, windows.ERROR_IO_PENDING) {
			return nil, errLockBusy
		}
		return nil, fmt.Errorf("lock preferences: %w", err)
	}
	return &osFileLock{file: file}, nil
}

func (l *osFileLock) release() error {
	var overlapped windows.Overlapped
	_ = windows.UnlockFileEx(windows.Handle(l.file.Fd()), 0, 1, 0, &overlapped)
	return l.file.Close()
}
