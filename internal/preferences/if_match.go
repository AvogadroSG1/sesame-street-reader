package preferences

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

const (
	ifMatchVersion = "v1:"
	ifMatchDomain  = "sesame-street-reader:user-preferences:if-match:v1\x00"
)

// ErrIfMatchMismatch reports that the User Preferences destination or snapshot
// no longer matches the supplied if_match precondition token. Its message never
// includes any raw token value.
var ErrIfMatchMismatch = errors.New("User Preferences changed since preview")

// UserIfMatch computes an opaque, versioned destination+snapshot freshness
// token for the User Preferences file resolved from env.
//
// The token binds both the canonical destination path (resolving existing
// ancestor symlinks and on-disk casing without following symlinks at the file
// itself) and the exact raw file state, including a distinct absent-file
// sentinel when the file does not exist yet.
func UserIfMatch(env hostenv.Env) (token string, path string, exists bool, err error) {
	path, _, token, _, info, err := readUserSnapshot(env)
	if err != nil {
		return "", path, false, err
	}
	return token, path, info != nil, nil
}

// PlanUserWithIfMatch plans a User Preferences edit guarded by ifMatch.
//
// It validates ifMatch syntax immediately before touching disk, then checks
// ifMatch against the current destination+snapshot token and returns
// ErrIfMatchMismatch without writing or creating any directory if the token
// is empty, malformed, retargeted, or stale. Pending.Commit and
// Pending.CommitLocked re-verify ifMatch inside the cooperating cross-process
// write lock immediately before writing.
func PlanUserWithIfMatch(env hostenv.Env, edit Edit, ifMatch string) (*Pending, error) {
	if !IsValidIfMatchToken(ifMatch) {
		return nil, ErrIfMatchMismatch
	}
	path, dest, token, data, info, err := readUserSnapshot(env)
	if err != nil {
		return nil, err
	}
	if !ifMatchEqual(ifMatch, token) {
		return nil, ErrIfMatchMismatch
	}
	current := map[string]any{}
	if info != nil {
		current, err = parseBytes(path, data)
		if err != nil {
			return nil, err
		}
	}
	values, write := edit.apply(current)
	if info == nil && len(edit.set) == 0 {
		write = false
	}
	pending := &Pending{
		path:         path,
		target:       dest.resolved,
		canonicalKey: dest.canonicalKey,
		values:       values,
		existing:     info,
		write:        write,
		env:          env,
		ifMatch:      ifMatch,
		hasIfMatch:   true,
	}
	if write && info == nil {
		if _, err := os.Lstat(filepath.Dir(dest.resolved)); err != nil && missing(err) {
			pending.mkdir = filepath.Dir(dest.resolved)
		}
	}
	return pending, nil
}

func readUserSnapshot(env hostenv.Env) (path string, dest resolvedTarget, token string, data []byte, info os.FileInfo, err error) {
	scope := WriteScope{User: true, Env: env}
	path, _, err = scope.target()
	if err != nil {
		return "", resolvedTarget{}, "", nil, nil, err
	}
	dest, err = resolveTargetDestination(path)
	if err != nil {
		return path, resolvedTarget{}, "", nil, nil, fmt.Errorf("resolve preferences path %s: %w", path, err)
	}
	token, data, info, err = readSnapshotAtDestination(path, dest)
	return path, dest, token, data, info, err
}

func readSnapshotAtDestination(path string, dest resolvedTarget) (token string, data []byte, info os.FileInfo, err error) {
	lstatInfo, err := os.Lstat(dest.resolved)
	if err != nil {
		if missing(err) {
			return computeIfMatchToken(dest.canonicalKey, false, nil), nil, nil, nil
		}
		return "", nil, nil, fmt.Errorf("inspect preferences %s: %w", path, err)
	}
	if lstatInfo.Mode()&os.ModeSymlink != 0 {
		return "", nil, nil, fmt.Errorf("preferences %s is a symlink; refusing to write", path)
	}
	if !lstatInfo.Mode().IsRegular() {
		return "", nil, nil, fmt.Errorf("preferences %s is not a regular file", path)
	}
	// Eagerly capture file identity before opening; on Windows os.Lstat defers
	// fetching the file ID until os.SameFile is called.
	_ = os.SameFile(lstatInfo, lstatInfo)
	data, info, err = readPreferencesFile(dest.resolved, true)
	if err != nil {
		if dest.resolved != path && !strings.Contains(err.Error(), path) {
			return "", nil, nil, fmt.Errorf("preferences %s: %w", path, err)
		}
		return "", nil, nil, err
	}
	if !os.SameFile(lstatInfo, info) {
		return "", nil, nil, fmt.Errorf("preferences %s changed during update", path)
	}
	return computeIfMatchToken(dest.canonicalKey, true, data), data, info, nil
}

// IsValidIfMatchToken reports whether token matches the opaque v1 SHA-256
// if_match syntax ("v1:" followed by 64 lowercase hexadecimal characters).
func IsValidIfMatchToken(token string) bool {
	hexPart, ok := strings.CutPrefix(token, ifMatchVersion)
	if !ok || len(hexPart) != sha256.Size*2 {
		return false
	}
	for i := range len(hexPart) {
		c := hexPart[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func computeIfMatchToken(canonicalKey string, exists bool, data []byte) string {
	h := sha256.New()
	_, _ = h.Write([]byte(ifMatchDomain))
	_, _ = h.Write([]byte(canonicalKey))
	_, _ = h.Write([]byte{0})
	if !exists {
		_, _ = h.Write([]byte("absent\x00"))
	} else {
		_, _ = h.Write([]byte("present\x00"))
		_, _ = h.Write(data)
	}
	return ifMatchVersion + hex.EncodeToString(h.Sum(nil))
}

func ifMatchEqual(got, want string) bool {
	if !IsValidIfMatchToken(got) || !IsValidIfMatchToken(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
