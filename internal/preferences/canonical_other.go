//go:build !darwin && !windows

package preferences

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func canonicalizeDestination(resolvedDir string, missingDirs []string, base string) (resolvedTarget, error) {
	info, err := os.Stat(resolvedDir)
	if err != nil {
		return resolvedTarget{}, err
	}
	if !info.IsDir() {
		return resolvedTarget{}, fmt.Errorf("%s: %w", resolvedDir, syscall.ENOTDIR)
	}

	parts := make([]string, 0, len(missingDirs)+2)
	parts = append(parts, resolvedDir)
	parts = append(parts, missingDirs...)
	parts = append(parts, base)
	resolved := filepath.Clean(filepath.Join(parts...))

	canonKey := resolved
	if caseInsensitiveDir(resolvedDir) {
		canonKey = strings.ToLower(resolved)
	}
	return resolvedTarget{resolved: resolved, canonicalKey: canonKey}, nil
}
