package vocabulary

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// UserDir returns the user's vocabulary directory, <config dir>/sesame-street-reader/vocabulary.
// The config dir is $XDG_CONFIG_HOME when it is set to an absolute path, and
// os.UserConfigDir otherwise. The XDG Base Directory spec says a relative value
// is invalid and must be ignored. Where os.UserConfigDir itself rejects a
// relative $XDG_CONFIG_HOME (Linux and other Unix systems), the config dir is
// the XDG default, $HOME/.config.
func UserDir() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) {
		dir, err := os.UserConfigDir()
		if err != nil {
			if base == "" {
				return "", fmt.Errorf("find the user config directory: %w", err)
			}
			home, homeErr := os.UserHomeDir()
			if homeErr != nil {
				return "", fmt.Errorf("find the user config directory: %w", homeErr)
			}
			dir = filepath.Join(home, ".config")
		}
		base = dir
	}
	return filepath.Join(base, "sesame-street-reader", "vocabulary"), nil
}

// UserLayer returns the user's layer, the directory UserDir names.
func UserLayer() (Layer, error) {
	dir, err := UserDir()
	if err != nil {
		return Layer{}, err
	}
	return DirLayer(SourceUser, dir), nil
}

// RepoLayer returns the layer of the nearest directory at or above docDir that
// holds .sesame-street-reader/vocabulary. The search stops after the repo root,
// which is the first directory holding .git, and it runs to the file system root
// when there is none. It returns the zero Layer when nothing is found. A path
// component that is a file, rather than a directory, holds nothing.
func RepoLayer(docDir string) (Layer, error) {
	dir, err := filepath.Abs(docDir)
	if err != nil {
		return Layer{}, fmt.Errorf("resolve %s: %w", docDir, err)
	}
	for {
		candidate := filepath.Join(dir, ".sesame-street-reader", "vocabulary")
		info, err := os.Stat(candidate)
		switch {
		case err == nil && info.IsDir():
			return DirLayer(SourceRepo, candidate), nil
		case err != nil && !missing(err):
			return Layer{}, fmt.Errorf("look for %s: %w", candidate, err)
		}
		if isRepoRoot(dir) {
			return Layer{}, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Layer{}, nil
		}
		dir = parent
	}
}

// missing reports whether a stat error means that a path holds nothing, rather
// than that it cannot be read: the path does not exist, or a parent is a file.
func missing(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

// isRepoRoot reports whether dir holds a .git entry, which marks the repo root.
func isRepoRoot(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}
