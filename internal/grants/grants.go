package grants

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrOutside means a path lies outside every Folder Grant.
var ErrOutside = errors.New("path is outside every folder grant")

// Grant is one shared folder.
type Grant struct {
	// Dir is the absolute folder as the user spelled it, cleaned.
	Dir string
	// Real is Dir with its links resolved. A tool may name either spelling.
	Real string
	// Writable is true for a --writable folder.
	Writable bool

	// also holds further granted spellings of the same folder.
	also []string
}

// Set is the Folder Grants of one server. It is read-only after New.
type Set struct {
	grants []Grant
}

// New validates the folders of one launch. With neither group populated, the
// startup directory is the one grant and it is read-only. Supplying either group
// replaces that default. An invalid entry returns an error that wraps
// ErrInvalid; the caller stops startup and never falls back to a wider folder.
func New(startDir string, folders Folders) (*Set, error) {
	if len(folders.ReadOnly) == 0 && len(folders.Writable) == 0 {
		return build(startDir, nil, nil, true)
	}
	return build(startDir, folders.ReadOnly, folders.Writable, false)
}

func build(startDir string, readOnly, writable []string, implicit bool) (*Set, error) {
	set := &Set{}
	if implicit {
		grant, err := newGrant(startDir, false)
		if err != nil {
			return nil, fmt.Errorf("the startup directory cannot be shared: %w", err)
		}
		set.grants = append(set.grants, grant)
		return set, nil
	}
	for _, list := range []struct {
		entries  []string
		writable bool
	}{{readOnly, false}, {writable, true}} {
		for _, entry := range list.entries {
			grant, err := newGrant(entry, list.writable)
			if err != nil {
				return nil, err
			}
			duplicate := false
			for i, kept := range set.grants {
				same, err := sameFolder(kept.Dir, grant.Dir)
				switch {
				case err != nil || !same:
				case kept.Writable != grant.Writable:
					return nil, fmt.Errorf("%w: %q is in both the read-only and the writable list", ErrInvalid, entry)
				default:
					duplicate = true
					set.grants[i].also = append(set.grants[i].also, grant.Dir, grant.Real)
				}
			}
			if !duplicate {
				set.grants = append(set.grants, grant)
			}
		}
	}
	return set, nil
}

func newGrant(entry string, writable bool) (Grant, error) {
	switch {
	case strings.TrimSpace(entry) == "":
		return Grant{}, fmt.Errorf("%w: a folder path is empty", ErrInvalid)
	case strings.Contains(entry, "${"):
		return Grant{}, fmt.Errorf("%w: %q holds an unresolved placeholder", ErrInvalid, entry)
	case !filepath.IsAbs(entry):
		return Grant{}, fmt.Errorf("%w: %q is not an absolute path", ErrInvalid, entry)
	}
	dir := filepath.Clean(entry)
	info, err := os.Stat(dir)
	if err != nil {
		return Grant{}, fmt.Errorf("%w: %q cannot be used: %v", ErrInvalid, entry, errors.Unwrap(err))
	}
	if !info.IsDir() {
		return Grant{}, fmt.Errorf("%w: %q is not a directory", ErrInvalid, entry)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Grant{}, fmt.Errorf("%w: %q cannot be read: %v", ErrInvalid, entry, errors.Unwrap(err))
	}
	_ = root.Close()
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		real = dir
	}
	return Grant{Dir: dir, Real: filepath.Clean(real), Writable: writable}, nil
}

// sameFolder compares directory identity, so two spellings of one folder match.
func sameFolder(a, b string) (bool, error) {
	infoA, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	infoB, err := os.Stat(b)
	if err != nil {
		return false, err
	}
	return os.SameFile(infoA, infoB), nil
}

// Grants returns the folders in the order they were given.
func (s *Set) Grants() []Grant {
	if s == nil {
		return nil
	}
	return append([]Grant(nil), s.grants...)
}

// Dirs lists the granted folders, for a recovery hint.
func (s *Set) Dirs() []string {
	var dirs []string
	for _, grant := range s.Grants() {
		dirs = append(dirs, grant.Dir)
	}
	return dirs
}

// Resolved is a path found inside a Folder Grant.
type Resolved struct {
	// Abs is the absolute path, spelled under the grant's folder.
	Abs string
	// Dir is the governing grant's folder: the most specific one that holds Abs.
	Dir string
	// Rel is Abs relative to Dir, "." for the folder itself.
	Rel string
	// Writable says whether the governing grant allows writes.
	Writable bool
}

// Resolve finds the grant that governs abs: the most specific folder that holds
// it, compared by path component. It is a lexical check on the cleaned path, so
// ".." segments are gone before it and a sibling that shares a prefix is
// outside. Links are checked when the path is opened, through Open.
func (s *Set) Resolve(abs string) (Resolved, error) {
	abs = filepath.Clean(abs)
	var best Resolved
	bestDepth := -1
	for _, grant := range s.Grants() {
		for _, spelling := range append([]string{grant.Dir, grant.Real}, grant.also...) {
			rel, ok := within(spelling, abs)
			if !ok {
				continue
			}
			if depth := depth(spelling); depth > bestDepth {
				bestDepth = depth
				best = Resolved{Abs: filepath.Join(spelling, rel), Dir: spelling, Rel: filepath.ToSlash(rel), Writable: grant.Writable}
			}
		}
	}
	if bestDepth < 0 {
		return Resolved{}, ErrOutside
	}
	return best, nil
}

// depth counts the path components of a cleaned folder, so a filesystem root
// (and a Windows drive root) has depth 0 and ranks below any folder in it.
func depth(dir string) int {
	rest := strings.TrimPrefix(dir, filepath.VolumeName(dir))
	n := 0
	for _, part := range strings.Split(rest, string(filepath.Separator)) {
		if part != "" {
			n++
		}
	}
	return n
}

// within reports abs relative to base when it lies at or under base.
func within(base, abs string) (string, bool) {
	rel, err := filepath.Rel(base, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return rel, true
}

// Open opens the governing folder as a root that no link can leave.
func (r Resolved) Open() (*Bound, error) { return OpenBound(r.Dir) }
