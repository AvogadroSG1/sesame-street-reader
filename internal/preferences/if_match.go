package preferences

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

const (
	ifMatchVersion    = "v1:"
	ifMatchDestDomain = "sesame-street-reader:user-preferences:if-match:dest:v1\x00"
	ifMatchSnapDomain = "sesame-street-reader:user-preferences:if-match:snap:v1\x00"
	ifMatchHexLen     = sha256.Size * 2
)

var (
	// Test hooks; nil in production.
	afterIfMatchSyntaxCheck func()
	onReadSnapshotAttempt   func()
)

// ErrIfMatchMismatch reports that the User Preferences destination or snapshot
// no longer matches the supplied if_match precondition token. Its message never
// includes any raw token value.
var ErrIfMatchMismatch = errors.New("user preferences changed since preview")

// UserIfMatch computes an opaque, versioned destination+snapshot freshness
// token for the User Preferences file resolved from env.
//
// The token binds both the canonical destination path (resolving existing
// ancestor symlinks and on-disk casing without following symlinks at the file
// itself) and the exact raw file state, including a distinct absent-file
// sentinel when the file does not exist yet.
func UserIfMatch(env hostenv.Env) (token string, path string, exists bool, err error) {
	scope := WriteScope{User: true, Env: env}
	path, _, err = scope.target()
	if err != nil {
		return "", "", false, err
	}
	dest, err := resolveTargetDestination(path)
	if err != nil {
		return "", path, false, fmt.Errorf("resolve preferences path %s: %w", path, err)
	}
	token, _, info, err := readSnapshotAtDestination(path, dest)
	if err != nil {
		return "", path, false, err
	}
	return token, path, info != nil, nil
}

// VerifyUserIfMatchDestination verifies that ifMatch is syntactically valid and
// binds the current canonical User Preferences destination without opening or
// reading the preferences file or acquiring any write lock. It returns
// ErrIfMatchMismatch if ifMatch is malformed or retargeted, or if the
// destination cannot currently be resolved to a valid managed directory.
func VerifyUserIfMatchDestination(env hostenv.Env, ifMatch string) error {
	_, _, err := verifyUserIfMatchDestination(env, ifMatch)
	return err
}

func verifyUserIfMatchDestination(env hostenv.Env, ifMatch string) (string, resolvedTarget, error) {
	if !IsValidIfMatchToken(ifMatch) {
		return "", resolvedTarget{}, ErrIfMatchMismatch
	}
	if afterIfMatchSyntaxCheck != nil {
		afterIfMatchSyntaxCheck()
	}
	path, err := UserFileIn(env)
	if err != nil {
		return "", resolvedTarget{}, ErrIfMatchMismatch
	}
	dest, err := resolveTargetDestination(path)
	if err != nil {
		return "", resolvedTarget{}, ErrIfMatchMismatch
	}
	if !ifMatchDestEqual(ifMatch, dest.canonicalKey) {
		return "", resolvedTarget{}, ErrIfMatchMismatch
	}
	if err := checkManagedDir(filepath.Dir(path)); err != nil {
		return "", resolvedTarget{}, ErrIfMatchMismatch
	}
	return path, dest, nil
}

// PlanUserWithIfMatch plans a User Preferences edit guarded by ifMatch.
//
// It validates ifMatch syntax immediately before touching disk, then checks the
// destination digest before opening or reading the file, and finally verifies
// the full destination+snapshot token. Any malformed, retargeted, unresolvable,
// unobservable, or stale precondition returns ErrIfMatchMismatch without
// writing or creating any directory. Pending.Commit and Pending.CommitLocked
// re-verify ifMatch inside the cooperating cross-process write lock immediately
// before writing.
func PlanUserWithIfMatch(env hostenv.Env, edit Edit, ifMatch string) (*Pending, error) {
	path, dest, err := verifyUserIfMatchDestination(env, ifMatch)
	if err != nil {
		return nil, err
	}
	token, data, info, err := readSnapshotAtDestination(path, dest)
	if err != nil {
		return nil, ErrIfMatchMismatch
	}
	if !ifMatchEqual(ifMatch, token) {
		return nil, ErrIfMatchMismatch
	}
	var current map[string]any
	if info != nil {
		current, err = parseBytes(path, data)
		if err != nil {
			return nil, err
		}
	}
	pending := buildUserPending(env, path, dest, edit, current, info)
	pending.ifMatch = ifMatch
	pending.hasIfMatch = true
	return pending, nil
}

func readSnapshotAtDestination(path string, dest resolvedTarget) (token string, data []byte, info os.FileInfo, err error) {
	if onReadSnapshotAttempt != nil {
		onReadSnapshotAttempt()
	}
	lstatInfo, err := os.Lstat(dest.resolved)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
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

// IsValidIfMatchToken reports whether token matches the opaque v1
// destination+snapshot if_match syntax:
// "v1:" + 64 lowercase hexadecimal characters + "." + 64 lowercase hexadecimal characters.
func IsValidIfMatchToken(token string) bool {
	_, _, ok := parseIfMatchToken(token)
	return ok
}

func parseIfMatchToken(token string) (destHex, snapHex string, ok bool) {
	rest, hasPrefix := strings.CutPrefix(token, ifMatchVersion)
	if !hasPrefix || len(rest) != ifMatchHexLen+1+ifMatchHexLen || rest[ifMatchHexLen] != '.' {
		return "", "", false
	}
	destHex = rest[:ifMatchHexLen]
	snapHex = rest[ifMatchHexLen+1:]
	if !isLowerHex(destHex) || !isLowerHex(snapHex) {
		return "", "", false
	}
	return destHex, snapHex, true
}

func isLowerHex(s string) bool {
	for i := range len(s) {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func computeDestDigest(canonicalKey string) string {
	h := sha256.New()
	_, _ = h.Write([]byte(ifMatchDestDomain))
	_, _ = h.Write([]byte(canonicalKey))
	return hex.EncodeToString(h.Sum(nil))
}

func computeSnapDigest(canonicalKey string, exists bool, data []byte) string {
	h := sha256.New()
	_, _ = h.Write([]byte(ifMatchSnapDomain))
	_, _ = h.Write([]byte(canonicalKey))
	_, _ = h.Write([]byte{0})
	if !exists {
		_, _ = h.Write([]byte("absent\x00"))
	} else {
		_, _ = h.Write([]byte("present\x00"))
		_, _ = h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func computeIfMatchToken(canonicalKey string, exists bool, data []byte) string {
	return ifMatchVersion + computeDestDigest(canonicalKey) + "." + computeSnapDigest(canonicalKey, exists, data)
}

func ifMatchDestEqual(token, canonicalKey string) bool {
	gotDest, _, ok := parseIfMatchToken(token)
	if !ok {
		return false
	}
	wantDest := computeDestDigest(canonicalKey)
	return subtle.ConstantTimeCompare([]byte(gotDest), []byte(wantDest)) == 1
}

func ifMatchEqual(got, want string) bool {
	if !IsValidIfMatchToken(got) || !IsValidIfMatchToken(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
