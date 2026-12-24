//go:build !unix && !windows

package preferences

import (
	"fmt"
	"os"
	"path/filepath"
)

type osFileLock struct{}

func ensureWriteLockDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		base = "/tmp"
	}
	dir := filepath.Join(base, "sesame-street-reader", "pref-locks")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create preferences lock directory: %w", err)
	}
	return dir, nil
}

func tryExclusiveLock(string) (*osFileLock, error) {
	return &osFileLock{}, nil
}

func (*osFileLock) release() error {
	return nil
}
