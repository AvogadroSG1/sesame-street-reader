package vocabulary

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// UserDir returns the user's vocabulary directory, <config dir>/sesame-street-reader/vocabulary.
// The config dir is $XDG_CONFIG_HOME when it is set to an absolute path, and
// os.UserConfigDir otherwise. The XDG Base Directory spec says a relative value
// is invalid and must be ignored. Where os.UserConfigDir itself rejects a
// relative $XDG_CONFIG_HOME (Linux and other Unix systems), the config dir is
// the XDG default, $HOME/.config.
func UserDir() (string, error) {
	return UserDirIn(hostenv.Env{})
}

// UserDirIn is UserDir for the environment env: it reads no process state.
func UserDirIn(env hostenv.Env) (string, error) {
	base := env.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) {
		dir, err := env.UserConfigDir()
		if err != nil {
			if base == "" {
				return "", fmt.Errorf("find the user config directory: %w", err)
			}
			home, homeErr := env.UserHomeDir()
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
	return UserLayerIn(hostenv.Env{})
}

// UserLayerIn is UserLayer for the environment env.
func UserLayerIn(env hostenv.Env) (Layer, error) {
	dir, err := UserDirIn(env)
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
	return RepoLayerIn(hostenv.Env{}, docDir)
}

// RepoLayerIn is RepoLayer for the environment env: a relative docDir resolves
// against the directory of env.
func RepoLayerIn(env hostenv.Env, docDir string) (Layer, error) {
	dir, err := env.Abs(docDir)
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

// RepoLayerBounded is RepoLayerIn inside a granted folder. docDir is absolute
// and lies inside bound. Every probe and read goes through bound, so a link that
// leaves the folder is an error and never a layer. The folder is an inclusive
// ceiling: the search checks it and never its parent. The usual stops come
// first, so shortened is true only when the ceiling alone ended the search.
func RepoLayerBounded(bound *grants.Bound, docDir string) (layer Layer, shortened bool, err error) {
	dir := filepath.Clean(docDir)
	for {
		candidate := filepath.Join(dir, ".sesame-street-reader", "vocabulary")
		info, err := bound.Stat(candidate)
		switch {
		case err == nil && info.IsDir():
			sub, subErr := bound.Sub(candidate)
			if subErr != nil {
				return Layer{}, false, fmt.Errorf("look for %s: %w", candidate, subErr)
			}
			return Layer{Source: SourceRepo, FS: sub, Root: ".", Display: candidate}, false, nil
		case err != nil && !missing(err):
			return Layer{}, false, fmt.Errorf("look for %s: %w", candidate, err)
		}
		gitPath := filepath.Join(dir, ".git")
		switch _, err := bound.Stat(gitPath); {
		case err == nil:
			return Layer{}, false, nil
		case !missing(err):
			return Layer{}, false, fmt.Errorf("look for %s: %w", gitPath, err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Layer{}, false, nil
		}
		if bound.IsCeiling(dir) {
			return Layer{}, true, nil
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
