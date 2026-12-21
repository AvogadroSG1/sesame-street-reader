package grants

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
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
	// root is the folder opened once at startup. Every Bound of this grant
	// shares it, so a replaced folder or a retargeted link cannot change what is
	// granted. It is nil for a Grant built by hand.
	root *os.Root
	// id is the identity of the folder root holds.
	id fs.FileInfo
	// fold is true when the folder's volume ignores case, proven by identity.
	fold bool
}

// Set is the Folder Grants of one server. It is read-only after New. It holds
// each granted folder open; Close releases them.
type Set struct {
	grants   []Grant
	anywhere bool
}

// Anywhere reports whether the Set grants read and write access to any folder.
func (s *Set) Anywhere() bool { return s != nil && s.anywhere }

// Close releases the folders the Set holds open. It is safe on a nil Set and
// safe to call twice. A Bound opened from the Set must not be used afterwards.
func (s *Set) Close() {
	if s == nil {
		return
	}
	for i := range s.grants {
		if s.grants[i].root != nil {
			_ = s.grants[i].root.Close()
			s.grants[i].root = nil
		}
	}
}

// New validates the folders of one launch. With neither group populated, the
// startup directory is the one grant and it is read-only. Supplying either group
// replaces that default. An invalid entry returns an error that wraps
// ErrInvalid; the caller stops startup and never falls back to a wider folder.
func New(startDir string, folders Folders) (*Set, error) {
	if folders.WritableAnywhere {
		if len(folders.ReadOnly) > 0 || len(folders.Writable) > 0 {
			return nil, fmt.Errorf("%w: %s cannot be combined with %s or %s", ErrInvalid, WritableAnywhereFlag, ReadOnlyFlag, WritableFlag)
		}
		return &Set{anywhere: true}, nil
	}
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
				set.Close()
				return nil, err
			}
			duplicate := false
			for i, kept := range set.grants {
				switch {
				case !os.SameFile(kept.id, grant.id):
				case kept.Writable != grant.Writable:
					set.Close()
					_ = grant.root.Close()
					return nil, fmt.Errorf("%w: %q is in both the read-only and the writable list", ErrInvalid, entry)
				default:
					duplicate = true
					set.grants[i].also = append(set.grants[i].also, grant.Dir, grant.Real)
				}
			}
			if duplicate {
				_ = grant.root.Close()
			} else {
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
	dir, err := CleanFolder(entry)
	if err != nil {
		return Grant{}, err
	}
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
	// The grant is the folder this handle holds. Check it is the folder that was
	// just validated, so a swap between the two steps cannot slip through.
	id, err := root.Stat(".")
	if err != nil || !id.IsDir() || !os.SameFile(id, info) {
		_ = root.Close()
		return Grant{}, fmt.Errorf("%w: %q changed while it was being opened", ErrInvalid, entry)
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		real = dir
	} else if realInfo, statErr := os.Stat(real); statErr != nil || !os.SameFile(realInfo, id) {
		real = dir
	}
	return Grant{Dir: dir, Real: filepath.Clean(real), Writable: writable, root: root, id: id, fold: foldsCase(dir)}, nil
}

// CleanFolder cleans an absolute folder path after checking that cleaning does
// not change the directory it names. A link followed by ".." names the link
// target's parent, while a lexical clean drops the link and names the link's
// own parent; that path is rejected with ErrInvalid. A relative path, a path
// with a placeholder and a path that does not exist come back unchanged for
// the grant check to reject with its own wording.
func CleanFolder(entry string) (string, error) {
	if !filepath.IsAbs(entry) || strings.Contains(entry, "${") {
		return entry, nil
	}
	cleaned := filepath.Clean(entry)
	if cleaned == entry {
		return cleaned, nil
	}
	raw, err := os.Stat(entry)
	if err != nil {
		return cleaned, nil
	}
	lexical, err := os.Stat(cleaned)
	if err != nil {
		return cleaned, nil
	}
	if !os.SameFile(raw, lexical) {
		return "", fmt.Errorf("%w: %q names a different folder once its \"..\" is resolved through a link; pass the folder's own path", ErrInvalid, entry)
	}
	return cleaned, nil
}

// foldsCase reports whether dir's volume ignores case. It proves this by
// identity: the folder name with its case swapped must be the same folder.
func foldsCase(dir string) bool {
	base := filepath.Base(dir)
	swapped := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsUpper(r):
			return unicode.ToLower(r)
		case unicode.IsLower(r):
			return unicode.ToUpper(r)
		}
		return r
	}, base)
	if swapped == base {
		return false
	}
	a, err := os.Stat(dir)
	if err != nil {
		return false
	}
	b, err := os.Stat(filepath.Join(filepath.Dir(dir), swapped))
	return err == nil && os.SameFile(a, b)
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

	// root is the governing grant's retained folder handle.
	root     *os.Root
	anywhere bool
}

// Resolve finds the grant that governs abs: the most specific folder that holds
// it, compared by path component. It is a lexical check on the cleaned path, so
// ".." segments are gone before it and a sibling that shares a prefix is
// outside. Links are checked when the path is opened, through Open.
//
// Every accepted spelling of a granted folder counts as the same folder: a path
// named through a link alias is also tried under the folder's real path, and
// the reverse, so a nested grant applies whichever spelling reached it.
func (s *Set) Resolve(abs string) (Resolved, error) {
	if s != nil && s.anywhere {
		if !filepath.IsAbs(abs) {
			return Resolved{}, ErrOutside
		}
		return Resolved{Abs: filepath.Clean(abs), Writable: true, anywhere: true}, nil
	}
	abs = filepath.Clean(abs)
	grants := s.Grants()
	candidates := []string{abs}
	seen := map[string]bool{abs: true}
	// Re-spell the path under every spelling of each grant that holds it, until
	// no new spelling appears. The set of spellings is finite.
	for i := 0; i < len(candidates) && i < 256; i++ {
		for _, grant := range grants {
			for _, spelling := range grant.spellings() {
				rel, ok := withinFold(spelling, candidates[i], grant.fold)
				if !ok {
					continue
				}
				for _, other := range grant.spellings() {
					if next := filepath.Join(other, rel); !seen[next] {
						seen[next] = true
						candidates = append(candidates, next)
					}
				}
			}
		}
	}
	var best Resolved
	bestDepth := -1
	for _, candidate := range candidates {
		for _, grant := range grants {
			// The most specific grant has the deepest real folder.
			rank := depth(grant.Real)
			if rank <= bestDepth {
				continue
			}
			for _, spelling := range grant.spellings() {
				rel, ok := withinFold(spelling, candidate, grant.fold)
				if !ok {
					continue
				}
				bestDepth = rank
				best = Resolved{Abs: filepath.Join(spelling, rel), Dir: spelling, Rel: filepath.ToSlash(rel), Writable: grant.Writable, root: grant.root}
				break
			}
		}
	}
	if bestDepth < 0 {
		return Resolved{}, ErrOutside
	}
	return best, nil
}

func (g Grant) spellings() []string {
	return append([]string{g.Dir, g.Real}, g.also...)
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

// withinFold is within, comparing the components of base case-insensitively
// when fold is true. The returned path keeps abs's own spelling.
func withinFold(base, abs string, fold bool) (string, bool) {
	// filepath.Rel compares case-insensitively on Windows, so an exact
	// comparison needs the component walk too.
	return relUnder(base, abs, fold)
}

// Open returns the governing folder as a Bound that no link can leave. It
// shares the folder handle the Set opened at startup, so it is the folder that
// was validated, whatever the path names now. A Resolved made without a Set
// opens Dir by name. The caller closes the Bound; that never closes the Set's
// handle.
func (r Resolved) Open() (*Bound, error) {
	if r.anywhere {
		return &Bound{anywhere: true}, nil
	}
	if r.root == nil {
		return OpenBound(r.Dir)
	}
	return &Bound{dir: filepath.Clean(r.Dir), root: r.root, shared: true}, nil
}

// relUnder reports abs relative to base when it lies at or under base, compared
// by path component; fold ignores case.
func relUnder(base, abs string, fold bool) (string, bool) {
	equal := func(x, y string) bool { return x == y }
	if fold {
		equal = strings.EqualFold
	}
	sep := string(filepath.Separator)
	b := strings.Split(strings.TrimPrefix(base, filepath.VolumeName(base)), sep)
	a := strings.Split(strings.TrimPrefix(abs, filepath.VolumeName(abs)), sep)
	if !equal(filepath.VolumeName(base), filepath.VolumeName(abs)) {
		return "", false
	}
	trim := func(parts []string) []string {
		var out []string
		for _, part := range parts {
			if part != "" {
				out = append(out, part)
			}
		}
		return out
	}
	b, a = trim(b), trim(a)
	if len(a) < len(b) {
		return "", false
	}
	for i := range b {
		if !equal(a[i], b[i]) {
			return "", false
		}
	}
	if len(a) == len(b) {
		return ".", true
	}
	return filepath.Join(a[len(b):]...), true
}
