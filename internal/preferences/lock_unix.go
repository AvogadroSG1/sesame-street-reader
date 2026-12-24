//go:build unix

package preferences

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

type osFileLock struct{ file *os.File }

// ensureWriteLockDir resolves the single fixed per-UID lock directory under
// /tmp (canonicalized via EvalSymlinks so /tmp and /private/tmp match on
// macOS). It never reads HOME or TMPDIR and never falls back to a second
// directory, eliminating split-brain lock roots across CLI and MCP processes.
func ensureWriteLockDir() (string, error) {
	tmpRoot, err := filepath.EvalSymlinks("/tmp")
	if err != nil {
		return "", fmt.Errorf("resolve /tmp for preferences lock: %w", err)
	}
	uid := os.Getuid()
	dir := filepath.Join(tmpRoot, fmt.Sprintf("sesame-street-reader-pref-locks-%d", uid))
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", fmt.Errorf("create preferences lock directory: %w", err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", fmt.Errorf("inspect preferences lock directory: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("preferences lock directory %s is a symlink", dir)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("preferences lock directory %s is not a directory", dir)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(uid) {
		return "", fmt.Errorf("preferences lock directory %s is not owned by current user", dir)
	}
	if info.Mode().Perm() != 0o700 {
		return "", fmt.Errorf("preferences lock directory %s has insecure permissions %04o", dir, info.Mode().Perm())
	}
	return dir, nil
}

func tryExclusiveLock(path string) (*osFileLock, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open preferences lock: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("inspect preferences lock: %w", err)
	}
	if !info.Mode().IsRegular() {
		_ = file.Close()
		return nil, fmt.Errorf("preferences lock %s is not a regular file", path)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(os.Getuid()) {
		_ = file.Close()
		return nil, fmt.Errorf("preferences lock %s is not owned by current user", path)
	}
	for {
		err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return &osFileLock{file: file}, nil
		}
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		_ = file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, errLockBusy
		}
		return nil, fmt.Errorf("lock preferences: %w", err)
	}
}

func (l *osFileLock) release() error {
	// Closing the descriptor drops the advisory flock without unlinking the file.
	return l.file.Close()
}
