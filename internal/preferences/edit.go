package preferences

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// ErrLinked means the destination of a write passes through a symbolic link,
// junction or other reparse point, at any component or at the file itself. A
// write never follows one, even a link that stays inside its folder.
var ErrLinked = errors.New("the preferences destination passes through a link")

// Edit is a validated change to one preferences file. Build it with NewEdit.
type Edit struct {
	set   map[string]any
	unset []string
}

// NewEdit validates the whole change before anything is read or written.
// set maps canonical leaf keys to JSON numbers, and unset lists leaf or
// composite keys. A key may not appear in both, and the change must hold at
// least one edit. Every failure is a *UsageError.
func NewEdit(set map[string]any, unset []string) (Edit, error) {
	if len(set) == 0 && len(unset) == 0 {
		return Edit{}, usage("the change is empty; set or unset at least one key")
	}
	edit := Edit{set: make(map[string]any, len(set))}
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		metric, ok := Lookup(key)
		if !ok {
			return Edit{}, usage("unknown target %q", key)
		}
		value, err := editValue(metric, set[key])
		if err != nil {
			return Edit{}, err
		}
		edit.set[key] = value
	}
	seen := make(map[string]struct{}, len(unset))
	for _, key := range unset {
		if _, ok := Lookup(key); !ok && !IsComposite(key) {
			return Edit{}, usage("unknown target %q", key)
		}
		if _, ok := seen[key]; ok {
			return Edit{}, usage("duplicate target %q in unset", key)
		}
		seen[key] = struct{}{}
		for _, setKey := range keys {
			if setKey == key || (IsComposite(key) && strings.HasPrefix(setKey, key+".")) {
				return Edit{}, usage("target %q is in both set and unset", setKey)
			}
		}
	}
	edit.unset = append([]string(nil), unset...)
	return edit, nil
}

// editValue converts a JSON or Go number to the leaf's type and checks its range.
func editValue(metric Metric, raw any) (any, error) {
	switch v := raw.(type) {
	case int64:
		if metric.Integer {
			if (metric.Min == 0 && v < 0) || float64(v) < metric.Min || float64(v) > metric.Max {
				return nil, usage("%s is outside its valid range", metric.Key)
			}
			return v, nil
		}
		number := float64(v)
		if number < metric.Min || number > metric.Max {
			return nil, usage("%s is outside its valid range", metric.Key)
		}
		if number == 0 {
			number = 0
		}
		return number, nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, usage("%s must be a finite number", metric.Key)
		}
		if v < metric.Min || v > metric.Max {
			return nil, usage("%s is outside its valid range", metric.Key)
		}
		if metric.Integer {
			if v != math.Trunc(v) || v >= 1<<63 || v < -1<<63 {
				return nil, usage("%s must be a whole number", metric.Key)
			}
			return int64(v), nil
		}
		if v == 0 {
			v = 0 // never a signed zero
		}
		return v, nil
	case json.Number:
		return editJSONNumber(metric, string(v))
	default:
		return nil, usage("%s must be a finite number", metric.Key)
	}
}

// parsedJSONNumber holds the syntactic components of an RFC 8259 JSON number.
type parsedJSONNumber struct {
	neg      bool
	intPart  string
	fracPart string
	expPart  string
}

// parseJSONNumber validates standard JSON number syntax
// (^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$) and splits its parts.
func parseJSONNumber(s string) (parsedJSONNumber, bool) {
	if s == "" {
		return parsedJSONNumber{}, false
	}
	var out parsedJSONNumber
	i := 0
	if s[i] == '-' {
		out.neg = true
		i++
		if i == len(s) {
			return parsedJSONNumber{}, false
		}
	}
	intStart := i
	switch {
	case s[i] == '0':
		i++
	case s[i] >= '1' && s[i] <= '9':
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	default:
		return parsedJSONNumber{}, false
	}
	out.intPart = s[intStart:i]
	if i < len(s) && s[i] == '.' {
		i++
		fracStart := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == fracStart {
			return parsedJSONNumber{}, false
		}
		out.fracPart = s[fracStart:i]
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		expStart := i
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		expDigitStart := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == expDigitStart {
			return parsedJSONNumber{}, false
		}
		out.expPart = s[expStart:i]
	}
	if i != len(s) {
		return parsedJSONNumber{}, false
	}
	return out, true
}

// editJSONNumber converts a raw JSON number literal to metric's exact target
// type without losing int64 precision through float64 or risking big-exponent
// allocations.
func editJSONNumber(metric Metric, s string) (any, error) {
	parsed, ok := parseJSONNumber(s)
	if !ok {
		return nil, usage("%s must be a finite number", metric.Key)
	}
	if metric.Integer {
		return parseJSONInt64(metric, s, parsed)
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, usage("%s must be a finite number", metric.Key)
	}
	if v < metric.Min || v > metric.Max {
		return nil, usage("%s is outside its valid range", metric.Key)
	}
	if v == 0 {
		v = 0 // never a signed zero
	}
	return v, nil
}

type exactIntKind uint8

const (
	exactIntOK exactIntKind = iota
	exactIntNotWhole
	exactIntOverflow
)

// CanonicalJSONInt64 parses raw as an RFC 8259 JSON number and returns its
// exact int64 value when it represents a whole integer within
// [math.MinInt64, math.MaxInt64]. Leading and trailing zeros in the mantissa
// are stripped before combining with the exponent so compensating exponents
// (such as 9007199254740993 followed by 100,000 zeros and e-100000) resolve in
// O(len(raw)) time and O(1) memory while rejecting uncompensated huge exponents.
func CanonicalJSONInt64(raw string) (int64, bool) {
	parsed, ok := parseJSONNumber(raw)
	if !ok {
		return 0, false
	}
	val, kind := parseExactJSONInt64(raw, parsed)
	if kind != exactIntOK {
		return 0, false
	}
	return val, true
}

func parseExactJSONInt64(s string, p parsedJSONNumber) (int64, exactIntKind) {
	if p.fracPart == "" && p.expPart == "" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0, exactIntOverflow
		}
		return n, exactIntOK
	}

	intLen := len(p.intPart)
	totalDigits := intLen + len(p.fracPart)
	digitAt := func(idx int) byte {
		if idx < intLen {
			return p.intPart[idx]
		}
		return p.fracPart[idx-intLen]
	}
	firstNZ := -1
	lastNZ := -1
	for i := range totalDigits {
		if digitAt(i) != '0' {
			if firstNZ < 0 {
				firstNZ = i
			}
			lastNZ = i
		}
	}
	if firstNZ < 0 {
		return 0, exactIntOK
	}

	// Stripping leading and trailing zeros leaves significant digits
	// digits[firstNZ..lastNZ] with place-value shift baseShift = intLen - 1 - lastNZ.
	baseShift := int64(intLen - 1 - lastNZ)
	var exp int64
	if p.expPart != "" {
		var err error
		exp, err = strconv.ParseInt(p.expPart, 10, 64)
		if err != nil {
			if p.expPart[0] == '-' {
				return 0, exactIntNotWhole
			}
			return 0, exactIntOverflow
		}
	}

	// Guard against baseShift+exp overflow and oversized magnitudes before
	// reconstructing the exact decimal integer.
	if exp > int64(totalDigits)+20 {
		return 0, exactIntOverflow
	}
	if exp < -int64(totalDigits)-1 {
		return 0, exactIntNotWhole
	}

	totalShift := baseShift + exp
	if totalShift < 0 {
		return 0, exactIntNotWhole
	}

	sigLen := int64(lastNZ - firstNZ + 1)
	if sigLen+totalShift > 19 {
		return 0, exactIntOverflow
	}

	var buf [20]byte
	n := 0
	if p.neg {
		buf[n] = '-'
		n++
	}
	for i := firstNZ; i <= lastNZ; i++ {
		buf[n] = digitAt(i)
		n++
	}
	for range totalShift {
		buf[n] = '0'
		n++
	}
	val, err := strconv.ParseInt(string(buf[:n]), 10, 64)
	if err != nil {
		return 0, exactIntOverflow
	}
	return val, exactIntOK
}

func parseJSONInt64(metric Metric, s string, p parsedJSONNumber) (int64, error) {
	val, kind := parseExactJSONInt64(s, p)
	switch kind {
	case exactIntOK:
		if (metric.Min == 0 && val < 0) || float64(val) < metric.Min || float64(val) > metric.Max {
			return 0, usage("%s is outside its valid range", metric.Key)
		}
		return val, nil
	case exactIntOverflow:
		return 0, usage("%s is outside its valid range", metric.Key)
	default:
		if p.neg && metric.Min == 0 {
			return 0, usage("%s is outside its valid range", metric.Key)
		}
		if !p.neg && metric.Min > 0 {
			if v, err := strconv.ParseFloat(s, 64); err != nil || v < metric.Min {
				return 0, usage("%s is outside its valid range", metric.Key)
			}
		}
		if v, err := strconv.ParseFloat(s, 64); err == nil && (v < metric.Min || v > metric.Max) {
			return 0, usage("%s is outside its valid range", metric.Key)
		}
		return 0, usage("%s must be a whole number", metric.Key)
	}
}

// apply returns the leaves after the edit and whether the file must be written.
// Like `preferences set`, any set rewrites the file. Like `preferences unset`,
// removing nothing leaves it alone.
func (e Edit) apply(current map[string]any) (values map[string]any, write bool) {
	values = make(map[string]any, len(current)+len(e.set))
	for key, value := range current {
		values[key] = value
	}
	write = len(e.set) > 0
	for key, value := range e.set {
		values[key] = value
	}
	for key := range current {
		for _, requested := range e.unset {
			if key == requested || (IsComposite(requested) && strings.HasPrefix(key, requested+".")) {
				delete(values, key)
				write = true
				break
			}
		}
	}
	return values, write
}

// boundOps runs the atomic writer inside a granted folder.
type boundOps struct{ bound *grants.Bound }

func (o boundOps) create(path string, perm os.FileMode) (*os.File, error) {
	return o.bound.Create(path, perm)
}
func (o boundOps) lstat(path string) (os.FileInfo, error) { return o.bound.Lstat(path) }
func (o boundOps) rename(oldPath, newPath string) error   { return o.bound.Rename(oldPath, newPath) }
func (o boundOps) remove(path string) error               { return o.bound.Remove(path) }

// Pending is an edit that has been validated and planned but not written. It
// computes the values the host will see, so the caller can check them before
// Commit touches the disk.
type Pending struct {
	bound        *grants.Bound // nil for User Preferences
	dir          string        // the project folder; empty for User Preferences
	dirInfo      os.FileInfo   // identity of dir captured in PlanProject for anywhere mode
	path         string        // where the file lives, or will live, as the CLI lists it
	target       string        // the resolved canonical destination file Commit replaces
	canonicalKey string        // canonical identity key for locking and destination binding
	values       map[string]any
	existing     os.FileInfo // nil when the file does not exist yet
	write        bool
	mkdir        string      // a folder Commit creates first; empty when none
	env          hostenv.Env // environment captured for if_match re-verification on commit
	ifMatch      string
	hasIfMatch   bool
}

// Path is the file the edit writes.
func (p *Pending) Path() string { return p.path }

// Writes says whether the edit changes the disk. An unset of keys that are not
// there writes nothing and creates nothing.
func (p *Pending) Writes() bool { return p.write }

func (p *Pending) overlay() *overlay {
	if !p.write {
		return nil
	}
	if p.dir == "" {
		return &overlay{file: File{Source: "user", Path: p.path}, values: p.values}
	}
	return &overlay{file: File{Source: "project", Path: p.path}, dir: p.dir, values: p.values}
}

// Effective returns what `preferences list --json` would print for the same
// location after the edit: the user file alone for User Preferences, or the
// cascade for the project folder. shortened says the folder alone ended the
// Project Config search. Nothing is written.
func (p *Pending) Effective(env hostenv.Env) (payload PreferencesPayload, shortened bool, err error) {
	if p.dir == "" {
		payload, err = loadUser(env, p.overlay())
		return payload, false, err
	}
	return loadForPath(env, p.bound, p.dir, p.overlay())
}

// PlanUser plans an edit of the User Preferences file. Nothing is written.
func PlanUser(env hostenv.Env, edit Edit) (*Pending, error) {
	scope := WriteScope{User: true, Env: env}
	path, _, err := scope.target()
	if err != nil {
		return nil, err
	}
	dest, err := resolveTargetDestination(path)
	if err != nil {
		return nil, fmt.Errorf("resolve preferences path %s: %w", path, err)
	}
	current, info, err := readTargetResolved(path, dest.resolved)
	if err != nil {
		return nil, err
	}
	return buildUserPending(env, path, dest, edit, current, info), nil
}

func buildUserPending(env hostenv.Env, path string, dest resolvedTarget, edit Edit, current map[string]any, info os.FileInfo) *Pending {
	if info == nil {
		current = map[string]any{}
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
	}
	if write && info == nil {
		if _, err := os.Lstat(filepath.Dir(dest.resolved)); err != nil && missing(err) {
			pending.mkdir = filepath.Dir(dest.resolved)
		}
	}
	return pending
}

// PlanProject plans an edit of the Project Config in dir, an absolute existing
// directory inside bound. Every step goes through bound. A link anywhere in the
// destination, including the file, is ErrLinked, and a path that leaves the
// folder is grants.ErrEscapes. Nothing is written.
func PlanProject(env hostenv.Env, bound *grants.Bound, dir string, edit Edit) (*Pending, error) {
	dir = filepath.Clean(dir)
	if err := checkPlainDirectory(bound, dir); err != nil {
		return nil, err
	}
	opBound := bound
	var dirInfo os.FileInfo
	if bound.IsAnywhere() {
		var err error
		opBound, dirInfo, err = openAnywhereDir(bound, dir, nil)
		if err != nil {
			return nil, err
		}
		defer opBound.Close()
	}
	userFile, err := UserFileIn(env)
	if err != nil {
		return nil, err
	}
	userDir, err := env.Abs(filepath.Dir(userFile))
	if err != nil {
		return nil, err
	}
	if err := rejectUserDirectory(dir, userDir); err != nil {
		return nil, err
	}
	info, err := opBound.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("inspect directory %s: %w", dir, err)
	}
	if err := rejectHomeOrUserDirectory(env, opBound, dir, info, userDir); err != nil {
		return nil, err
	}
	hiddenDir := filepath.Join(dir, ".sesame-street-reader")
	hidden := filepath.Join(hiddenDir, filename)
	visible := filepath.Join(dir, filename)
	hiddenDirExists, err := plainEntry(opBound, hiddenDir, true)
	if err != nil {
		return nil, err
	}
	hasHidden := false
	if hiddenDirExists {
		if hasHidden, err = plainEntry(opBound, hidden, false); err != nil {
			return nil, err
		}
	}
	hasVisible, err := plainEntry(opBound, visible, false)
	if err != nil {
		return nil, err
	}
	if hasHidden && hasVisible {
		return nil, fmt.Errorf("conflicting project preferences: %s and %s", hidden, visible)
	}
	path, exists := hidden, hasHidden
	if hasVisible {
		path, exists = visible, true
	}
	pending := &Pending{bound: bound, dir: dir, dirInfo: dirInfo, path: path, target: path}
	current := map[string]any{}
	if exists {
		// The identity comes from the handle that read these bytes, so a file
		// replaced afterwards can never pair old values with a new identity.
		data, info, err := opBound.ReadFileInfo(path, maxPreferenceBytes)
		switch {
		case errors.Is(err, grants.ErrTooLarge):
			return nil, fmt.Errorf("preferences %s exceeds %d bytes", path, maxPreferenceBytes)
		case err != nil:
			return nil, fmt.Errorf("read preferences %s: %w", path, err)
		}
		if current, err = parseBytes(path, data); err != nil {
			return nil, err
		}
		pending.existing = info
		// Capture the identity now; Windows defers the file ID to the first compare.
		_ = os.SameFile(pending.existing, pending.existing)
		afterProjectRead()
	}
	pending.values, pending.write = edit.apply(current)
	if !exists && len(edit.set) == 0 {
		pending.write = false
	}
	if pending.write && !hiddenDirExists && path == hidden {
		pending.mkdir = hiddenDir
	}
	return pending, nil
}

// afterProjectRead is a seam for tests of a file replaced between the read and
// the commit. It does nothing in production.
var afterProjectRead = func() {}

// checkPlainDirectory requires dir to be an existing directory reached through
// no link at any component below the folder's root. In anywhere mode there is
// no grant root to walk down from and OS paths (such as macOS /var ->
// /private/var) intentionally allow ancestor symlinks above dir, so it checks
// that dir itself is a real directory and not a link; PlanProject and Commit
// then confine writes to dir with an os.Root verified by os.SameFile.
func checkPlainDirectory(bound *grants.Bound, dir string) error {
	if bound.IsAnywhere() {
		info, err := bound.Lstat(dir)
		if err != nil {
			return err
		}
		if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return fmt.Errorf("%w: %s", ErrLinked, dir)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", dir)
		}
		return nil
	}
	rel, err := filepath.Rel(bound.Dir(), dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return &fs.PathError{Op: "open", Path: dir, Err: grants.ErrEscapes}
	}
	current := bound.Dir()
	if rel == "." {
		rel = ""
	}
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == "" {
			continue
		}
		current = filepath.Join(current, part)
		info, err := bound.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return fmt.Errorf("%w: %s", ErrLinked, current)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", current)
		}
	}
	return nil
}

// openAnywhereDir checks that dir is a real directory (not a symlink) matching
// expected when non-nil, opens it as an os.Root-backed Bound, and confirms the
// opened root matches the Lstat identity.
func openAnywhereDir(bound *grants.Bound, dir string, expected os.FileInfo) (*grants.Bound, os.FileInfo, error) {
	lstatInfo, err := bound.Lstat(dir)
	if err != nil {
		return nil, nil, err
	}
	if lstatInfo.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return nil, nil, fmt.Errorf("%w: %s", ErrLinked, dir)
	}
	if !lstatInfo.IsDir() {
		return nil, nil, fmt.Errorf("%s is not a directory", dir)
	}
	// Capture the identity now; Windows defers the file ID to the first compare.
	_ = os.SameFile(lstatInfo, lstatInfo)
	if expected != nil && !os.SameFile(lstatInfo, expected) {
		return nil, nil, fmt.Errorf("preferences directory %s changed before commit", dir)
	}
	dirBound, err := grants.OpenBound(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("open directory %s: %w", dir, err)
	}
	rootInfo, err := dirBound.Stat(dir)
	if err != nil || !rootInfo.IsDir() || !os.SameFile(rootInfo, lstatInfo) {
		dirBound.Close()
		return nil, nil, fmt.Errorf("preferences directory %s changed while opening", dir)
	}
	return dirBound, lstatInfo, nil
}

// plainEntry reports whether path exists as a real directory (wantDir) or a
// regular file. A link at the path is ErrLinked and any other kind is an error.
func plainEntry(bound *grants.Bound, path string, wantDir bool) (bool, error) {
	info, err := bound.Lstat(path)
	if err != nil {
		if missing(err) {
			return false, nil
		}
		return false, fmt.Errorf("inspect preferences %s: %w", path, err)
	}
	if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return false, fmt.Errorf("%w: %s", ErrLinked, path)
	}
	switch {
	case wantDir && !info.IsDir():
		return false, fmt.Errorf("preferences directory %s must be a real directory", path)
	case !wantDir && !info.Mode().IsRegular():
		return false, fmt.Errorf("preferences %s is not a regular file", path)
	}
	return true, nil
}

// Commit writes the planned file atomically: a temporary file in the same
// folder is written, synced and renamed over the destination. On failure the
// original is untouched, the temporary file is gone, and a folder this call
// created is removed again. An edit that writes nothing does nothing unless an
// if_match precondition fails.
//
// Commit acquires the cooperating cross-process write lock for the destination
// and, when the edit carries an if_match precondition, re-verifies it inside
// the lock before creating any directory or writing any byte.
func (p *Pending) Commit() error {
	return p.CommitContext(context.Background())
}

// CommitContext is Commit with context cancellation propagated to the
// cooperating cross-process lock wait and checked again immediately before any
// directory creation or file write.
func (p *Pending) CommitContext(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	return p.commit(ctx, nil)
}

// CommitLocked commits p while the caller already holds lock for p's
// resolved destination (for example via AcquireWriteLock or
// AcquireUserWriteLockContext).
//
// When p carries an if_match precondition and the destination or snapshot has
// changed (including an ancestor symlink being retargeted after planning),
// CommitLocked returns ErrIfMatchMismatch before opening the new path or
// checking lock-key equality, and still refuses to write unless lock matches
// the resolved destination.
func (p *Pending) CommitLocked(lock *WriteLock) error {
	return p.CommitLockedContext(context.Background(), lock)
}

func (p *Pending) CommitLockedContext(ctx context.Context, lock *WriteLock) error {
	if lock == nil || lock.released {
		return fmt.Errorf("preferences write lock is not held for %s", p.path)
	}
	return p.commit(ctx, lock)
}

func (p *Pending) commit(ctx context.Context, held *WriteLock) (err error) {
	if !p.write && !p.hasIfMatch {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	targetKey := p.canonicalKey
	if targetKey == "" {
		dest, destErr := resolveTargetDestination(p.path)
		if destErr != nil {
			return fmt.Errorf("resolve preferences path %s: %w", p.path, destErr)
		}
		targetKey = dest.canonicalKey
	}
	if held == nil {
		acquired, lockErr := acquireWriteLockForCanonicalKey(ctx, targetKey)
		if lockErr != nil {
			return lockErr
		}
		defer func() { _ = acquired.Release() }()
		held = acquired
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.hasIfMatch {
		// Compare the resolved destination to the planned destination before
		// opening or reading the new path, so retargeting an ancestor symlink
		// to a symlinked, oversized, or non-directory path still yields
		// ErrIfMatchMismatch.
		userPath, pathErr := UserFileIn(p.env)
		if pathErr != nil {
			return ErrIfMatchMismatch
		}
		curDest, destErr := resolveTargetDestination(userPath)
		if destErr != nil {
			return ErrIfMatchMismatch
		}
		if curDest.canonicalKey != targetKey || curDest.resolved != p.target || !ifMatchDestEqual(p.ifMatch, curDest.canonicalKey) {
			return ErrIfMatchMismatch
		}
		if err := checkManagedDir(filepath.Dir(userPath)); err != nil {
			return ErrIfMatchMismatch
		}
		if !held.matchesCanonicalKey(curDest.canonicalKey) {
			return fmt.Errorf("preferences write lock does not match destination %s", p.path)
		}
		currentTok, _, _, tokErr := readSnapshotAtDestination(userPath, curDest)
		if tokErr != nil {
			return ErrIfMatchMismatch
		}
		if !ifMatchEqual(p.ifMatch, currentTok) {
			return ErrIfMatchMismatch
		}
	} else {
		if p.bound == nil {
			curDest, destErr := resolveTargetDestination(p.path)
			if destErr != nil {
				return fmt.Errorf("resolve preferences path %s: %w", p.path, destErr)
			}
			if curDest.canonicalKey != targetKey || curDest.resolved != p.target {
				return fmt.Errorf("preferences %s changed during update", p.path)
			}
		}
		if !held.matchesCanonicalKey(targetKey) {
			return fmt.Errorf("preferences write lock does not match destination %s", p.path)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !p.write {
		return nil
	}
	var ops fileOps = diskOps{}
	commitBound := p.bound
	if p.bound != nil {
		if p.bound.IsAnywhere() {
			confined, _, openErr := openAnywhereDir(p.bound, p.dir, p.dirInfo)
			if openErr != nil {
				return openErr
			}
			defer confined.Close()
			commitBound = confined
		}
		ops = boundOps{commitBound}
	}
	if p.mkdir != "" {
		made, mkErr := p.makeFolder(ops, commitBound)
		defer func() {
			if err != nil {
				rollBack(ops, made)
			}
		}()
		if mkErr != nil {
			return mkErr
		}
	}
	created, err := writeCanonicalWith(ops, p.target, p.values, p.existing)
	if err != nil {
		return err
	}
	if created != nil && p.bound != nil {
		return p.checkPlacement(ops, created)
	}
	return nil
}

// madeFolder is a folder this edit created, with the identity it had then.
type madeFolder struct {
	path string
	info os.FileInfo
}

// makeFolder creates the folders the edit needs, one at a time, outermost first.
// It returns only the folders this call created. A folder that another process
// made first is used but never recorded, so a rollback cannot remove it.
func (p *Pending) makeFolder(ops fileOps, bound *grants.Bound) (made []madeFolder, err error) {
	chain := []string{p.mkdir}
	if bound == nil {
		chain = nil
		for dir := p.mkdir; ; dir = filepath.Dir(dir) {
			_, statErr := os.Lstat(dir)
			if statErr == nil || dir == filepath.Dir(dir) {
				break
			}
			if !missing(statErr) {
				return nil, fmt.Errorf("create preferences directory: %w", statErr)
			}
			chain = append([]string{dir}, chain...)
		}
	}
	var aliasChain []string
	if bound == nil && commitFault != nil && p.path != "" {
		aliasDir := filepath.Dir(p.path)
		aliasChain = make([]string, len(chain))
		for i := len(chain) - 1; i >= 0; i-- {
			aliasChain[i] = aliasDir
			aliasDir = filepath.Dir(aliasDir)
		}
	}
	for idx, dir := range chain {
		if err := fault("mkdir:" + dir); err != nil {
			return made, fmt.Errorf("create preferences directory: %w", err)
		}
		if len(aliasChain) == len(chain) && aliasChain[idx] != dir {
			if err := fault("mkdir:" + aliasChain[idx]); err != nil {
				return made, fmt.Errorf("create preferences directory: %w", err)
			}
		}
		var mkErr error
		if bound != nil {
			mkErr = bound.Mkdir(dir, 0o755)
		} else {
			mkErr = os.Mkdir(dir, 0o700)
		}
		if errors.Is(mkErr, os.ErrExist) {
			info, statErr := ops.lstat(dir)
			if statErr != nil || !info.IsDir() {
				return made, fmt.Errorf("create preferences directory: %s is not a directory", dir)
			}
			continue
		}
		if mkErr != nil {
			return made, fmt.Errorf("create preferences directory: %w", mkErr)
		}
		info, statErr := ops.lstat(dir)
		if statErr != nil {
			return made, fmt.Errorf("create preferences directory: %w", statErr)
		}
		made = append(made, madeFolder{path: dir, info: info})
	}
	return made, nil
}

// rollBack removes the folders this edit made, deepest first. A folder is
// removed only while it is still the one that was created.
func rollBack(ops fileOps, made []madeFolder) {
	for i := len(made) - 1; i >= 0; i-- {
		info, err := ops.lstat(made[i].path)
		if err == nil && info.IsDir() && os.SameFile(info, made[i].info) {
			_ = ops.remove(made[i].path)
		}
	}
}

// checkPlacement removes only the file just created if its rival appeared in the
// other place while it was written.
func (p *Pending) checkPlacement(ops fileOps, created os.FileInfo) error {
	hidden := filepath.Join(p.dir, ".sesame-street-reader", filename)
	visible := filepath.Join(p.dir, filename)
	opposite := hidden
	if p.path == hidden {
		opposite = visible
	}
	_, rivalErr := ops.lstat(opposite)
	if rivalErr != nil && missing(rivalErr) {
		return nil
	}
	current, statErr := ops.lstat(p.path)
	var removeErr error
	if statErr == nil && os.SameFile(current, created) {
		removeErr = ops.remove(p.path)
	}
	if rivalErr != nil {
		return errors.Join(rivalErr, removeErr)
	}
	return errors.Join(fmt.Errorf("conflicting project preferences: %s and %s", hidden, visible), removeErr)
}
