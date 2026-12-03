package preferences

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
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
	userFile, err := UserFile()
	if err != nil {
		return "", false, err
	}
	if !s.DirSet {
		return userFile, false, nil
	}
	dir, err := filepath.Abs(s.Dir)
	if err != nil {
		return "", false, fmt.Errorf("resolve directory %s: %w", s.Dir, err)
	}
	userDir, err := filepath.Abs(filepath.Dir(userFile))
	if err != nil {
		return "", false, err
	}
	if dir == userDir {
		return "", false, usage("directory %s is the user preferences directory; use --user instead", dir)
	}
	// The destination may not exist yet. Compare existing parent identities
	// too, for alternate spellings such as macOS /var and /private/var.
	if strings.EqualFold(filepath.Base(dir), filepath.Base(userDir)) {
		dirParent, dirErr := os.Stat(filepath.Dir(dir))
		userParent, userErr := os.Stat(filepath.Dir(userDir))
		sameName := filepath.Base(dir) == filepath.Base(userDir) || caseInsensitiveDir(filepath.Dir(userDir))
		if sameName && dirErr == nil && userErr == nil && os.SameFile(dirParent, userParent) {
			return "", false, usage("directory %s is the user preferences directory; use --user instead", dir)
		}
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", false, fmt.Errorf("inspect directory %s: %w", dir, err)
	}
	if !info.IsDir() {
		return "", false, fmt.Errorf("%s is not a directory", dir)
	}
	home, _ := os.UserHomeDir()
	if home != "" {
		home, _ = filepath.Abs(home)
	}
	resolved, _ := filepath.EvalSymlinks(home)
	homeInfo, _ := os.Stat(home)
	if isHomeDir(dir, home, resolved, homeInfo) {
		git, err := isGitRoot(dir)
		if err != nil {
			return "", false, err
		}
		if !git {
			return "", false, usage("directory %s is HOME; use --user instead", dir)
		}
	}
	userInfo, _ := os.Stat(userDir)
	if userInfo != nil && os.SameFile(info, userInfo) {
		return "", false, usage("directory %s is the user preferences directory; use --user instead", dir)
	}
	hidden := filepath.Join(dir, ".sesame-street-reader", filename)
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
	dir, err := filepath.Abs(s.Dir)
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

// Init creates a starter template exclusively and reports whether it was created.
func Init(scope WriteScope) (path string, created bool, err error) {
	path, _, err = scope.target()
	if err != nil {
		return path, false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, false, fmt.Errorf("create directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return path, false, nil
	}
	if err != nil {
		return path, false, fmt.Errorf("create preferences %s: %w", path, err)
	}
	if _, err := io.WriteString(file, starterTemplate); err != nil {
		return path, false, errors.Join(fmt.Errorf("write preferences %s: %w", path, err), file.Close(), os.Remove(path))
	}
	info, err := file.Stat()
	if err != nil {
		return path, false, errors.Join(fmt.Errorf("inspect created preferences %s: %w", path, err), file.Close(), os.Remove(path))
	}
	if err := file.Close(); err != nil {
		return path, false, fmt.Errorf("close preferences %s: %w", path, err)
	}
	if err := scope.checkPlacement(path, info); err != nil {
		return path, false, err
	}
	return path, true, nil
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
	path, _, err := scope.target()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, fmt.Errorf("create preferences directory: %w", err)
	}
	values, resolved, info, err := readTarget(path)
	if err != nil {
		return path, err
	}
	if info == nil {
		values = make(map[string]any)
	}
	for key, value := range assignments {
		values[key] = value
	}
	created, err := writeCanonical(resolved, values, info)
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
	path, _, err := scope.target()
	if err != nil {
		return "", false, err
	}
	values, resolved, info, err := readTarget(path)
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
	_, err = writeCanonical(resolved, values, info)
	return path, true, err
}

func readTarget(path string) (map[string]any, string, os.FileInfo, error) {
	_, err := os.Lstat(path)
	if err != nil {
		if missing(err) {
			parent, resolveErr := filepath.EvalSymlinks(filepath.Dir(path))
			if resolveErr != nil {
				if missing(resolveErr) {
					return nil, path, nil, nil
				}
				return nil, path, nil, fmt.Errorf("resolve preferences directory %s: %w", filepath.Dir(path), resolveErr)
			}
			return nil, filepath.Join(parent, filepath.Base(path)), nil, nil
		}
		return nil, path, nil, fmt.Errorf("inspect preferences %s: %w", path, err)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, path, nil, fmt.Errorf("resolve preferences %s: %w", path, err)
	}
	// Nonblocking open prevents a FIFO swapped into the path from hanging us.
	flags := os.O_RDONLY
	switch runtime.GOOS {
	case "linux", "android":
		flags |= 0x800
	case "darwin", "freebsd", "openbsd", "netbsd", "dragonfly":
		flags |= 0x4
	}
	file, err := os.OpenFile(resolved, flags, 0)
	if err != nil {
		return nil, resolved, nil, fmt.Errorf("open preferences %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return nil, resolved, nil, fmt.Errorf("inspect preferences %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, resolved, nil, fmt.Errorf("preferences %s is not a regular file", path)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, resolved, nil, fmt.Errorf("read preferences %s: %w", path, err)
	}
	values, err := parseOpenedTarget(path, data)
	return values, resolved, info, err
}

// Mirrors ParseFile's validation on bytes read from the checked descriptor.
func parseOpenedTarget(path string, data []byte) (map[string]any, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("preferences %s: invalid UTF-8", path)
	}
	var doc map[string]any
	meta, err := toml.Decode(string(data), &doc)
	if err != nil {
		return nil, fmt.Errorf("parse preferences %s: %w", path, err)
	}
	if err := validateMetadata(meta); err != nil {
		return nil, fmt.Errorf("preferences %s: %w", path, err)
	}
	if err := validateTableDeclarations(string(data)); err != nil {
		return nil, fmt.Errorf("preferences %s: %w", path, err)
	}
	values := make(map[string]any)
	for _, key := range sortedKeys(doc) {
		if key != "targets" {
			return nil, fmt.Errorf("preferences %s: unknown key %q", path, key)
		}
		table, ok := doc[key].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("preferences %s: targets must be a table", path)
		}
		if err := parseTargets(table, "", values); err != nil {
			return nil, fmt.Errorf("preferences %s: %w", path, err)
		}
	}
	return values, nil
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
				out.WriteString(strconv.FormatInt(v, 10))
			case float64:
				text := strconv.FormatFloat(v, 'f', -1, 64)
				if !strings.Contains(text, ".") {
					text += ".0"
				}
				out.WriteString(text)
			}
			out.WriteByte('\n')
		}
	}
	if out.Len() == 0 {
		return "[targets]\n"
	}
	return out.String()
}

func writeCanonical(path string, values map[string]any, existing os.FileInfo) (os.FileInfo, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create preferences directory: %w", err)
	}
	var file *os.File
	var err error
	mode := os.FileMode(0o644)
	if existing != nil {
		mode = 0o600
	}
	for range 10 {
		var suffix [16]byte
		if _, err = rand.Read(suffix[:]); err != nil {
			return nil, fmt.Errorf("generate temporary preferences name: %w", err)
		}
		tmp := filepath.Join(filepath.Dir(path), ".cogload-preferences-"+hex.EncodeToString(suffix[:])+".tmp")
		file, err = os.OpenFile(tmp, os.O_RDWR|os.O_CREATE|os.O_EXCL, mode)
		if !errors.Is(err, os.ErrExist) {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("create temporary preferences: %w", err)
	}
	tmp := file.Name()
	defer func() { _ = os.Remove(tmp) }()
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
	current, statErr := os.Lstat(path)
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
	if err := os.Rename(tmp, path); err != nil {
		return nil, fmt.Errorf("replace preferences %s: %w", path, err)
	}
	if existing == nil {
		return info, nil
	}
	return nil, nil
}
