package grants

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Errors a Bound returns for a file it will not read.
var (
	// ErrEscapes means a link or ".." led out of the folder, or an absolute link
	// pointed anywhere. Only a relative link that stays inside is followed.
	ErrEscapes = errors.New("path leaves the granted folder")
	// ErrNotRegular means the path is a directory, a device or a pipe.
	ErrNotRegular = errors.New("not a regular file")
	// ErrTooLarge means the file is longer than the limit.
	ErrTooLarge = errors.New("file is too large")
)

// Bound is a granted folder opened so that no operation can leave it. The
// operating system enforces the containment during each call, so a link swapped
// after a check still cannot lead out. Methods take absolute paths and resolve
// them against the folder. A Bound is also the ceiling of an implicit search:
// the settings searches never look above Dir.
type Bound struct {
	dir  string
	root *os.Root
	// shared is true when root belongs to a Set, which closes it.
	shared   bool
	anywhere bool
}

// OpenBound opens dir, an absolute folder, as a Bound.
func OpenBound(dir string) (*Bound, error) {
	dir = filepath.Clean(dir)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Bound{dir: dir, root: root}, nil
}

// Close releases the folder, unless a Set holds it.
func (b *Bound) Close() {
	if b != nil && b.root != nil && !b.shared {
		_ = b.root.Close()
	}
}

// Dir is the folder, the inclusive ceiling of a search. It returns "" for an
// anywhere Bound, which has no ceiling.
func (b *Bound) Dir() string { return b.dir }

// IsAnywhere reports whether the Bound grants access to any absolute path.
func (b *Bound) IsAnywhere() bool { return b != nil && b.anywhere }

// IsCeiling reports whether abs is the folder itself.
func (b *Bound) IsCeiling(abs string) bool {
	if b.anywhere {
		return false
	}
	abs = filepath.Clean(abs)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(abs, b.dir)
	}
	return abs == b.dir
}

func (b *Bound) rel(abs string) (string, error) {
	rel, ok := within(b.dir, filepath.Clean(abs))
	if !ok {
		return "", &fs.PathError{Op: "open", Path: abs, Err: ErrEscapes}
	}
	return rel, nil
}

func (b *Bound) cleanAbs(op, abs string) (string, error) {
	if !filepath.IsAbs(abs) {
		return "", &fs.PathError{Op: op, Path: abs, Err: ErrEscapes}
	}
	return filepath.Clean(abs), nil
}

// wrap names the escape error a root returns, so callers can test for it.
func wrap(err error) error {
	if err != nil && strings.Contains(err.Error(), "path escapes from parent") {
		return fmt.Errorf("%w: %v", ErrEscapes, err)
	}
	return err
}

// Stat follows links that stay inside the folder.
func (b *Bound) Stat(abs string) (fs.FileInfo, error) {
	if b.anywhere {
		path, err := b.cleanAbs("stat", abs)
		if err != nil {
			return nil, err
		}
		return os.Stat(path)
	}
	rel, err := b.rel(abs)
	if err != nil {
		return nil, err
	}
	info, err := b.root.Stat(rel)
	return info, wrap(err)
}

// Lstat does not follow a link at the end of the path.
func (b *Bound) Lstat(abs string) (fs.FileInfo, error) {
	if b.anywhere {
		path, err := b.cleanAbs("lstat", abs)
		if err != nil {
			return nil, err
		}
		return os.Lstat(path)
	}
	rel, err := b.rel(abs)
	if err != nil {
		return nil, err
	}
	info, err := b.root.Lstat(rel)
	return info, wrap(err)
}

// ReadFile reads a regular file of at most limit bytes. A directory, a device
// or a pipe is ErrNotRegular, and a longer file is ErrTooLarge; neither is
// opened for reading when a Stat can tell first, and the read is bounded
// either way.
func (b *Bound) ReadFile(abs string, limit int64) ([]byte, error) {
	data, _, err := b.ReadFileInfo(abs, limit)
	return data, err
}

// ReadFileInfo is ReadFile that also returns the identity of the file it read,
// taken from the same open handle. A file replaced after the read therefore
// never shares the identity of the contents returned here.
func (b *Bound) ReadFileInfo(abs string, limit int64) ([]byte, fs.FileInfo, error) {
	var file *os.File
	if b.anywhere {
		path, err := b.cleanAbs("open", abs)
		if err != nil {
			return nil, nil, err
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, nil, ErrNotRegular
		}
		file, err = os.OpenFile(path, readFlags(), 0)
		if err != nil {
			return nil, nil, err
		}
	} else {
		rel, err := b.rel(abs)
		if err != nil {
			return nil, nil, err
		}
		info, err := b.root.Stat(rel)
		if err != nil {
			return nil, nil, wrap(err)
		}
		if !info.Mode().IsRegular() {
			return nil, nil, ErrNotRegular
		}
		file, err = b.root.OpenFile(rel, readFlags(), 0)
		if err != nil {
			return nil, nil, wrap(err)
		}
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() {
		return nil, nil, ErrNotRegular
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(data)) > limit {
		return nil, nil, ErrTooLarge
	}
	return data, opened, nil
}

// Sub returns the folder abs inside the Bound as a file system. It reads
// through the same containment as the other methods and is valid until Close.
func (b *Bound) Sub(abs string) (fs.FS, error) {
	if b.anywhere {
		path, err := b.cleanAbs("open", abs)
		if err != nil {
			return nil, err
		}
		return os.DirFS(path), nil
	}
	rel, err := b.rel(abs)
	if err != nil {
		return nil, err
	}
	return fs.Sub(b.root.FS(), filepath.ToSlash(rel))
}

// Create creates a new regular file exclusively, so it never replaces an entry.
// The creation is contained like every other call: a link on the way that
// leaves the folder fails with ErrEscapes.
func (b *Bound) Create(abs string, perm fs.FileMode) (*os.File, error) {
	if b.anywhere {
		path, err := b.cleanAbs("create", abs)
		if err != nil {
			return nil, err
		}
		return os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
	}
	rel, err := b.rel(abs)
	if err != nil {
		return nil, err
	}
	file, err := b.root.OpenFile(rel, os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
	return file, wrap(err)
}

// Mkdir creates one folder whose parent exists.
func (b *Bound) Mkdir(abs string, perm fs.FileMode) error {
	if b.anywhere {
		path, err := b.cleanAbs("mkdir", abs)
		if err != nil {
			return err
		}
		return os.Mkdir(path, perm)
	}
	rel, err := b.rel(abs)
	if err != nil {
		return err
	}
	return wrap(b.root.Mkdir(rel, perm))
}

// Rename moves oldAbs onto newAbs, replacing a file there. Both paths stay
// inside the folder.
func (b *Bound) Rename(oldAbs, newAbs string) error {
	if b.anywhere {
		oldPath, err := b.cleanAbs("rename", oldAbs)
		if err != nil {
			return err
		}
		newPath, err := b.cleanAbs("rename", newAbs)
		if err != nil {
			return err
		}
		return os.Rename(oldPath, newPath)
	}
	oldRel, err := b.rel(oldAbs)
	if err != nil {
		return err
	}
	newRel, err := b.rel(newAbs)
	if err != nil {
		return err
	}
	return wrap(b.root.Rename(oldRel, newRel))
}

// Remove deletes a file or an empty folder. It does not follow a link at the
// end of the path.
func (b *Bound) Remove(abs string) error {
	if b.anywhere {
		path, err := b.cleanAbs("remove", abs)
		if err != nil {
			return err
		}
		return os.Remove(path)
	}
	rel, err := b.rel(abs)
	if err != nil {
		return err
	}
	return wrap(b.root.Remove(rel))
}
