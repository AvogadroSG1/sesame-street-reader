//go:build darwin

package preferences

import (
	"bytes"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
	"golang.org/x/text/unicode/norm"
)

// pcCaseSensitive is Darwin's _PC_CASE_SENSITIVE constant from <sys/unistd.h>.
const pcCaseSensitive = 11

// canonicalizeDestination queries Darwin for the true on-disk casing and
// case-sensitivity of resolvedDir using a non-blocking directory-only open so
// a FIFO or non-directory ancestor fails immediately with ENOTDIR instead of
// hanging.
func canonicalizeDestination(resolvedDir string, missingDirs []string, base string) (resolvedTarget, error) {
	fd, err := syscall.Open(resolvedDir, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return resolvedTarget{}, err
	}
	defer func() { _ = syscall.Close(fd) }()

	var buf [4096]byte
	for {
		_, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETPATH, uintptr(unsafe.Pointer(&buf[0])))
		if errno == syscall.EINTR {
			continue
		}
		if errno != 0 {
			return resolvedTarget{}, errno
		}
		break
	}
	realDir := string(buf[:])
	if idx := bytes.IndexByte(buf[:], 0); idx >= 0 {
		realDir = string(buf[:idx])
	}

	parts := make([]string, 0, len(missingDirs)+2)
	parts = append(parts, realDir)
	parts = append(parts, missingDirs...)
	parts = append(parts, base)
	resolved := filepath.Clean(filepath.Join(parts...))

	var caseSensitive bool
	if val, confErr := unix.Fpathconf(fd, pcCaseSensitive); confErr == nil {
		caseSensitive = val != 0
	} else {
		caseSensitive = !caseInsensitiveDir(realDir)
	}

	canonKey := norm.NFC.String(resolved)
	if !caseSensitive {
		canonKey = strings.ToLower(canonKey)
	}
	return resolvedTarget{resolved: resolved, canonicalKey: canonKey}, nil
}
