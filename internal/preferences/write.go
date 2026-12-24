package preferences

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// UsageError identifies invalid authoring arguments rather than filesystem errors.
type UsageError struct{ Message string }

func (e *UsageError) Error() string { return e.Message }

func usage(format string, args ...any) error { return &UsageError{fmt.Sprintf(format, args...)} }

// WriteScope selects the user file or a project directory. DirSet distinguishes
// an explicitly empty --dir from the default user scope.
type WriteScope struct {
	User, DirSet, Visible bool
	Dir                   string
	// Env supplies the user directories and the base for a relative Dir. The
	// zero value is the process environment.
	Env hostenv.Env
}

const starterTemplate = `# User preferences apply first; project configs override them from outer to inner folders.
# There are no built-in targets. Add only the targets you want to track.
# preferences set and unset rewrite canonical TOML and do not preserve comments.
[targets]
# mean_sentence_length = <float> # >= 0
# flesch_kincaid_grade = <float> # any finite float
# max_sentence_length = <int> # >= 0
# mtld = <float> # >= 0
# nominalization_density = <float> # 0..100
# mean_t_unit_length = <float> # >= 0
# clauses_per_t_unit = <float> # >= 0
# requirement_action_density = <float> # >= 0
# list_as_prose = <float> # 0..100
# prose_comparison = <float> # >= 0
# diagrammable_prose = <float> # >= 0

# [targets.paragraph_length]
# mean = <float> # >= 0
# max = <int> # >= 0

# [targets.entity_layer_churn]
# mean_distinct_entities = <float> # >= 0
# transition_rate = <float> # 0..1
`

// target selects a path using directory entry existence, including symlinks and
// non-regular entries, so collisions and init never overwrite such entries.
func (s WriteScope) target() (string, bool, error) {
	if s.User && s.DirSet {
		return "", false, usage("--user cannot be combined with --dir")
	}
	if s.Visible && !s.DirSet {
		return "", false, usage("--visible requires --dir")
	}
	if s.DirSet && s.Dir == "" {
		return "", false, usage("--dir must not be empty")
	}
	userFile, err := UserFileIn(s.Env)
	if err != nil {
		return "", false, err
	}
	if !s.DirSet {
		if err := checkManagedDir(filepath.Dir(userFile)); err != nil {
			return "", false, err
		}
		return userFile, false, nil
	}
	dir, err := s.Env.Abs(s.Dir)
	if err != nil {
		return "", false, fmt.Errorf("resolve directory %s: %w", s.Dir, err)
	}
	userDir, err := s.Env.Abs(filepath.Dir(userFile))
	if err != nil {
		return "", false, err
	}
	if err := rejectUserDirectory(dir, userDir); err != nil {
		return "", false, err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", false, fmt.Errorf("inspect directory %s: %w", dir, err)
	}
	if !info.IsDir() {
		return "", false, fmt.Errorf("%s is not a directory", dir)
	}
	if err := rejectHomeOrUserDirectory(s.Env, nil, dir, info, userDir); err != nil {
		return "", false, err
	}
	hiddenDir := filepath.Join(dir, ".sesame-street-reader")
	if err := checkManagedDir(hiddenDir); err != nil {
		return "", false, err
	}
	hidden := filepath.Join(hiddenDir, filename)
	visible := filepath.Join(dir, filename)
	hasHidden, err := entryExists(hidden)
	if err != nil {
		return "", false, err
	}
	hasVisible, err := entryExists(visible)
	if err != nil {
		return "", false, err
	}
	if hasHidden && hasVisible {
		return "", false, fmt.Errorf("conflicting project preferences: %s and %s", hidden, visible)
	}
	if hasHidden {
		if s.Visible {
			return "", false, fmt.Errorf("hidden project preferences already exist: %s", hidden)
		}
		return hidden, true, nil
	}
	if hasVisible {
		return visible, true, nil
	}
	if s.Visible {
		return visible, false, nil
	}
	return hidden, false, nil
}

// rejectUserDirectory refuses a project directory that is the user preferences
// directory, by name or by the identity of its existing parent.
func rejectUserDirectory(dir, userDir string) error {
	if dir == userDir {
		return usage("directory %s is the user preferences directory; use --user instead", dir)
	}
	// The destination may not exist yet. Compare existing parent identities
	// too, for alternate spellings such as macOS /var and /private/var.
	if strings.EqualFold(filepath.Base(dir), filepath.Base(userDir)) {
		dirParent, dirErr := os.Stat(filepath.Dir(dir))
		userParent, userErr := os.Stat(filepath.Dir(userDir))
		sameName := filepath.Base(dir) == filepath.Base(userDir) || caseInsensitiveDir(filepath.Dir(userDir))
		if sameName && dirErr == nil && userErr == nil && os.SameFile(dirParent, userParent) {
			return usage("directory %s is the user preferences directory; use --user instead", dir)
		}
	}
	return nil
}

// rejectHomeOrUserDirectory refuses HOME (unless it is a Git root) and the user
// preferences directory itself as a project directory.
func rejectHomeOrUserDirectory(env hostenv.Env, bound *grants.Bound, dir string, info os.FileInfo, userDir string) error {
	home, _ := env.UserHomeDir()
	if home != "" {
		home, _ = env.Abs(home)
	}
	resolved, _ := filepath.EvalSymlinks(home)
	homeInfo, _ := os.Stat(home)
	if isHomeDir(dir, home, resolved, homeInfo) || (homeInfo != nil && os.SameFile(info, homeInfo)) {
		git, err := isGitRoot(bound, dir)
		if err != nil {
			return err
		}
		if !git {
			return usage("directory %s is HOME; use --user instead", dir)
		}
	}
	userInfo, _ := os.Stat(userDir)
	if userInfo != nil && os.SameFile(info, userInfo) {
		return usage("directory %s is the user preferences directory; use --user instead", dir)
	}
	return nil
}

// Check an existing ancestor under an alternate spelling without creating probes.
func caseInsensitiveDir(dir string) bool {
	for dir != filepath.Dir(dir) {
		base := filepath.Base(dir)
		alt := strings.ToUpper(base)
		if alt == base {
			alt = strings.ToLower(base)
		}
		if alt != base {
			a, errA := os.Stat(dir)
			b, errB := os.Stat(filepath.Join(filepath.Dir(dir), alt))
			return errA == nil && errB == nil && os.SameFile(a, b)
		}
		dir = filepath.Dir(dir)
	}
	return false
}

// checkPlacement removes only the file we just created if its rival appeared.
func (s WriteScope) checkPlacement(path string, created os.FileInfo) error {
	if !s.DirSet {
		return nil
	}
	dir, err := s.Env.Abs(s.Dir)
	if err != nil {
		return err
	}
	hidden := filepath.Join(dir, ".sesame-street-reader", filename)
	visible := filepath.Join(dir, filename)
	opposite := hidden
	if path == hidden {
		opposite = visible
	}
	exists, err := entryExists(opposite)
	if err == nil && !exists {
		return nil
	}
	current, statErr := os.Lstat(path)
	var removeErr error
	if statErr == nil && os.SameFile(current, created) {
		removeErr = os.Remove(path)
	}
	if err != nil {
		return errors.Join(err, removeErr)
	}
	return errors.Join(fmt.Errorf("conflicting project preferences: %s and %s", hidden, visible), removeErr)
}

func entryExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}
	if missing(err) {
		return false, nil
	}
	return false, fmt.Errorf("inspect preferences %s: %w", path, err)
}

func checkManagedDir(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("inspect preferences directory %s: %w", dir, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("preferences directory %s must be a real directory", dir)
	}
	return nil
}

func mkdirPreferencesParent(path string, user bool) error {
	mode := os.FileMode(0o755)
	if user {
		mode = 0o700
	}
	if err := os.MkdirAll(filepath.Dir(path), mode); err != nil {
		return fmt.Errorf("create preferences directory: %w", err)
	}
	return nil
}

// lockScopeTarget resolves scope's target and canonical destination, acquires
// the cooperating cross-process write lock for that canonical key, and
// re-verifies inside the lock that neither the target nor canonical destination
// shifted while waiting. Callers then perform all I/O directly against
// dest.resolved without re-resolving ancestor symlinks.
func lockScopeTarget(scope WriteScope) (string, resolvedTarget, *WriteLock, error) {
	for range 4 {
		path, _, err := scope.target()
		if err != nil {
			return "", resolvedTarget{}, nil, err
		}
		dest, err := resolveTargetDestination(path)
		if err != nil {
			return path, resolvedTarget{}, nil, fmt.Errorf("resolve preferences path %s: %w", path, err)
		}
		lock, err := acquireWriteLockForCanonicalKey(context.Background(), dest.canonicalKey)
		if err != nil {
			return path, resolvedTarget{}, nil, err
		}
		curPath, _, err := scope.target()
		if err != nil {
			_ = lock.Release()
			return path, resolvedTarget{}, nil, err
		}
		curDest, err := resolveTargetDestination(curPath)
		if err != nil {
			_ = lock.Release()
			return curPath, resolvedTarget{}, nil, fmt.Errorf("resolve preferences path %s: %w", curPath, err)
		}
		if curDest.canonicalKey == dest.canonicalKey {
			return curPath, curDest, lock, nil
		}
		_ = lock.Release()
	}
	return "", resolvedTarget{}, nil, errors.New("preferences destination changed repeatedly while acquiring lock")
}

// Init creates a starter template exclusively and reports whether it was created.
func Init(scope WriteScope) (path string, created bool, err error) {
	path, dest, lock, err := lockScopeTarget(scope)
	if err != nil {
		return path, false, err
	}
	defer func() { _ = lock.Release() }()
	if err := mkdirPreferencesParent(dest.resolved, !scope.DirSet); err != nil {
		return path, false, err
	}
	file, err := os.OpenFile(dest.resolved, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil && (errors.Is(err, os.ErrExist) || isDirectory(dest.resolved)) {
		return path, false, nil
	}
	if err != nil {
		return path, false, fmt.Errorf("create preferences %s: %w", path, err)
	}
	if _, err := io.WriteString(file, starterTemplate); err != nil {
		return path, false, errors.Join(fmt.Errorf("write preferences %s: %w", path, err), file.Close(), os.Remove(dest.resolved))
	}
	info, err := file.Stat()
	if err != nil {
		return path, false, errors.Join(fmt.Errorf("inspect created preferences %s: %w", path, err), file.Close(), os.Remove(dest.resolved))
	}
	if err := file.Close(); err != nil {
		return path, false, fmt.Errorf("close preferences %s: %w", path, err)
	}
	if err := scope.checkPlacement(path, info); err != nil {
		return path, false, err
	}
	return path, true, nil
}

// isDirectory reports whether path already exists as a directory. Windows
// reports O_EXCL on an existing directory as a plain open error, not os.ErrExist.
func isDirectory(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

func parseAssignments(args []string) (map[string]any, error) {
	if len(args) == 0 {
		return nil, usage("preferences set requires at least one key=value")
	}
	values := make(map[string]any, len(args))
	for _, arg := range args {
		key, value, ok := strings.Cut(arg, "=")
		if !ok || key == "" || value == "" {
			return nil, usage("invalid assignment %q; expected key=value", arg)
		}
		metric, ok := Lookup(key)
		if !ok {
			return nil, usage("unknown target %q", key)
		}
		if _, ok := values[key]; ok {
			return nil, usage("duplicate target %q", key)
		}
		if !decimalNumber(value, metric.Integer) {
			return nil, usage("invalid numeric value for %s: %q", key, value)
		}
		if metric.Integer {
			n, err := strconv.ParseInt(value, 10, 64)
			if err != nil || n < 0 || float64(n) < metric.Min || float64(n) > metric.Max {
				return nil, usage("invalid integer for %s: %q", key, value)
			}
			values[key] = n
		} else {
			n, err := strconv.ParseFloat(value, 64)
			if err != nil || math.IsInf(n, 0) || math.IsNaN(n) || n < metric.Min || n > metric.Max {
				return nil, usage("invalid value for %s: %q", key, value)
			}
			if n == 0 {
				n = 0
			}
			values[key] = n
		}
	}
	return values, nil
}

func decimalNumber(value string, integer bool) bool {
	i := 0
	if i < len(value) && (value[i] == '+' || value[i] == '-') {
		i++
	}
	digits := func() int {
		start := i
		for i < len(value) && value[i] >= '0' && value[i] <= '9' {
			i++
		}
		return i - start
	}
	n := digits()
	if !integer && i < len(value) && value[i] == '.' {
		i++
		n += digits()
	}
	if n == 0 {
		return false
	}
	if !integer && i < len(value) && (value[i] == 'e' || value[i] == 'E') {
		i++
		if i < len(value) && (value[i] == '+' || value[i] == '-') {
			i++
		}
		if digits() == 0 {
			return false
		}
	}
	return i == len(value)
}

// Set validates all assignments before reading or modifying a file.
func Set(scope WriteScope, args []string) (string, error) {
	assignments, err := parseAssignments(args)
	if err != nil {
		return "", err
	}
	path, dest, lock, err := lockScopeTarget(scope)
	if err != nil {
		return path, err
	}
	defer func() { _ = lock.Release() }()
	values, info, err := readTargetResolved(path, dest.resolved)
	if err != nil {
		return path, err
	}
	if err := mkdirPreferencesParent(dest.resolved, !scope.DirSet); err != nil {
		return path, err
	}
	if info == nil {
		values = make(map[string]any)
	}
	for key, value := range assignments {
		values[key] = value
	}
	created, err := writeCanonical(dest.resolved, values, info)
	if err == nil && created != nil {
		err = scope.checkPlacement(path, created)
	}
	return path, err
}

// Unset removes selected leaves or all leaves; unchanged files are never rewritten.
func Unset(scope WriteScope, keys []string, all bool) (string, bool, error) {
	if all && len(keys) != 0 {
		return "", false, usage("--all cannot be combined with keys")
	}
	if !all && len(keys) == 0 {
		return "", false, usage("preferences unset requires keys or --all")
	}
	seen := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		if _, ok := Lookup(key); !ok && !IsComposite(key) {
			return "", false, usage("unknown target %q", key)
		}
		if _, ok := seen[key]; ok {
			return "", false, usage("duplicate target %q", key)
		}
		seen[key] = struct{}{}
	}
	path, dest, lock, err := lockScopeTarget(scope)
	if err != nil {
		return path, false, err
	}
	defer func() { _ = lock.Release() }()
	values, info, err := readTargetResolved(path, dest.resolved)
	if err != nil || info == nil {
		return path, false, err
	}
	changed := false
	for key := range values {
		remove := all
		for _, requested := range keys {
			if key == requested || (IsComposite(requested) && strings.HasPrefix(key, requested+".")) {
				remove = true
				break
			}
		}
		if remove {
			delete(values, key)
			changed = true
		}
	}
	if !changed {
		return path, false, nil
	}
	_, err = writeCanonical(dest.resolved, values, info)
	return path, true, err
}

func readTarget(path string) (map[string]any, string, os.FileInfo, error) {
	dest, err := resolveTargetDestination(path)
	if err != nil {
		return nil, path, nil, err
	}
	values, info, err := readTargetResolved(path, dest.resolved)
	return values, dest.resolved, info, err
}

func readTargetResolved(path, resolved string) (map[string]any, os.FileInfo, error) {
	lstatInfo, err := os.Lstat(resolved)
	if err != nil {
		if missing(err) {
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("inspect preferences %s: %w", path, err)
	}
	if lstatInfo.Mode()&os.ModeSymlink != 0 {
		return nil, nil, fmt.Errorf("preferences %s is a symlink; refusing to write", path)
	}
	if !lstatInfo.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("preferences %s is not a regular file", path)
	}
	// Eagerly capture file identity before opening; on Windows os.Lstat defers
	// fetching the file ID until os.SameFile is called.
	_ = os.SameFile(lstatInfo, lstatInfo)
	data, info, err := readPreferencesFile(resolved, true)
	if err != nil {
		if resolved != path && !strings.Contains(err.Error(), path) {
			return nil, nil, fmt.Errorf("preferences %s: %w", path, err)
		}
		return nil, nil, err
	}
	if !os.SameFile(lstatInfo, info) {
		return nil, nil, fmt.Errorf("preferences %s changed during update", path)
	}
	values, err := parseBytes(path, data)
	return values, info, err
}

func canonical(values map[string]any) string {
	var out strings.Builder
	for _, group := range []string{"", "paragraph_length", "entity_layer_churn"} {
		started := false
		for _, metric := range Metrics {
			parent, leaf, nested := strings.Cut(metric.Key, ".")
			if !nested {
				leaf = parent
				parent = ""
			}
			if parent != group {
				continue
			}
			value, ok := values[metric.Key]
			if !ok {
				continue
			}
			if !started {
				if out.Len() != 0 {
					out.WriteByte('\n')
				}
				out.WriteString("[targets")
				if group != "" {
					out.WriteByte('.')
					out.WriteString(group)
				}
				out.WriteString("]\n")
				started = true
			}
			out.WriteString(leaf)
			out.WriteString(" = ")
			switch v := value.(type) {
			case int64:
				out.WriteString(FormatIntTarget(v))
			case float64:
				out.WriteString(FormatFloatTarget(v))
			}
			out.WriteByte('\n')
		}
	}
	if out.Len() == 0 {
		return "[targets]\n"
	}
	return out.String()
}

// fileOps is the file system the atomic writer works through. The CLI uses the
// plain disk. The MCP server uses a granted folder, so the temporary file and
// the replacement cannot leave it.
type fileOps interface {
	// create makes a new file exclusively.
	create(path string, perm os.FileMode) (*os.File, error)
	lstat(path string) (os.FileInfo, error)
	rename(oldPath, newPath string) error
	remove(path string) error
}

type diskOps struct{}

func (diskOps) create(path string, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
}
func (diskOps) lstat(path string) (os.FileInfo, error) { return os.Lstat(path) }
func (diskOps) rename(oldPath, newPath string) error   { return os.Rename(oldPath, newPath) }
func (diskOps) remove(path string) error               { return os.Remove(path) }

// commitFault is a seam for tests of the failure paths. When set, it runs before
// the named step of the replacement and a non-nil error fails that step as a
// real failure would. It is nil in production.
var commitFault func(step string) error

func fault(step string) error {
	if commitFault == nil {
		return nil
	}
	return commitFault(step)
}

func writeCanonical(path string, values map[string]any, existing os.FileInfo) (os.FileInfo, error) {
	return writeCanonicalWith(diskOps{}, path, values, existing)
}

func writeCanonicalWith(ops fileOps, path string, values map[string]any, existing os.FileInfo) (os.FileInfo, error) {
	var file *os.File
	var err error
	var tmp string
	mode := os.FileMode(0o644)
	if existing != nil {
		mode = 0o600
	}
	for range 10 {
		var suffix [16]byte
		if _, err = rand.Read(suffix[:]); err != nil {
			return nil, fmt.Errorf("generate temporary preferences name: %w", err)
		}
		tmp = filepath.Join(filepath.Dir(path), ".cogload-preferences-"+hex.EncodeToString(suffix[:])+".tmp")
		file, err = ops.create(tmp, mode)
		if !errors.Is(err, os.ErrExist) {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("create temporary preferences: %w", err)
	}
	defer func() { _ = ops.remove(tmp) }()
	if err := fault("write"); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("write preferences: %w", err)
	}
	if _, err := io.WriteString(file, canonical(values)); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("write preferences: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("sync preferences: %w", err)
	}
	if existing != nil {
		if err := file.Chmod(existing.Mode().Perm()); err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("chmod preferences: %w", err)
		}
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("inspect temporary preferences: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("close preferences: %w", err)
	}
	current, statErr := ops.lstat(path)
	if existing == nil {
		if statErr == nil {
			return nil, fmt.Errorf("preferences %s appeared during update", path)
		}
		if !errors.Is(statErr, os.ErrNotExist) {
			return nil, fmt.Errorf("inspect preferences %s: %w", path, statErr)
		}
	} else if statErr != nil || !current.Mode().IsRegular() || !os.SameFile(current, existing) {
		return nil, fmt.Errorf("preferences %s changed during update", path)
	}
	if err := fault("rename"); err != nil {
		return nil, fmt.Errorf("replace preferences %s: %w", path, err)
	}
	if err := ops.rename(tmp, path); err != nil {
		return nil, fmt.Errorf("replace preferences %s: %w", path, err)
	}
	if existing == nil {
		return info, nil
	}
	return nil, nil
}
