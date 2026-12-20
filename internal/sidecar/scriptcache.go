package sidecar

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// The sidecar program runs from a file in the per-user cache, not from
// `python -c`, because the program is longer than the Windows command line
// allows. The file name carries a hash of the program, so binaries of different
// versions never overwrite each other's copy. Old copies are never pruned:
// another binary may still be running one. Uninstall removes the directory.
const (
	scriptCacheAppDir = "sesame-street-reader"
	scriptCacheSubdir = "sidecar-script"
)

// ScriptCacheDir returns <cache>/sesame-street-reader/sidecar-script. <cache>
// is $XDG_CACHE_HOME when it is set to an absolute path, and os.UserCacheDir()
// otherwise (%LOCALAPPDATA% on Windows). It never falls back to a shared
// temporary directory. The directory is not created.
func ScriptCacheDir() (string, error) {
	return ScriptCacheDirIn(hostenv.Env{})
}

// ScriptCacheDirIn is ScriptCacheDir for the environment env.
func ScriptCacheDirIn(env hostenv.Env) (string, error) {
	base := env.Getenv("XDG_CACHE_HOME")
	if !filepath.IsAbs(base) {
		var err error
		base, err = userCacheDir(env, base)
		if err != nil {
			return "", fmt.Errorf("find the user cache directory for the sidecar script: %w", err)
		}
	}
	return filepath.Join(base, scriptCacheAppDir, scriptCacheSubdir), nil
}

// userCacheDir returns os.UserCacheDir(), ignoring a relative XDG_CACHE_HOME
// (xdg). On the platforms where os.UserCacheDir reads XDG_CACHE_HOME it rejects
// a relative value, so there the XDG default, ~/.cache, is used instead.
func userCacheDir(env hostenv.Env, xdg string) (string, error) {
	switch runtime.GOOS {
	case "windows", "darwin", "ios", "plan9":
		return env.UserCacheDir()
	}
	if xdg == "" {
		return env.UserCacheDir()
	}
	home, err := env.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cache"), nil
}

// scriptFileName returns tunits-<first 12 hex digits of sha256(body)>.py.
func scriptFileName(body []byte) string {
	sum := sha256.Sum256(body)
	return "tunits-" + hex.EncodeToString(sum[:])[:12] + ".py"
}

// cachedScript makes sure the cache holds the embedded sidecar program, byte
// for byte, and returns its path. It runs before every launch.
func cachedScript(cfg Config) (string, error) {
	dir, err := ScriptCacheDirIn(cfg.env())
	if err != nil {
		return "", err
	}
	return ensureScriptFile(dir, []byte(script))
}

// scriptArgs returns the interpreter arguments that run the sidecar program:
// the cached script's path. When the cache cannot be used, macOS and Linux fall
// back to `-c <program>`, so a missing or read-only cache directory never costs
// the Sidecar metrics. Windows returns the error, because the program is longer
// than its command line allows.
func scriptArgs(cfg Config) ([]string, error) {
	path, err := cachedScript(cfg)
	return launchArgs(path, err, runtime.GOOS)
}

func launchArgs(path string, cacheErr error, goos string) ([]string, error) {
	if cacheErr == nil {
		return []string{path}, nil
	}
	if goos == "windows" {
		return nil, cacheErr
	}
	return []string{"-c", script}, nil
}

// ensureScriptFile writes body to dir/tunits-<hash>.py unless that file already
// holds exactly body. A missing or different file is replaced atomically: body
// goes to a temporary file in dir, which is then renamed over the target, so a
// concurrent launch never runs a partial file.
func ensureScriptFile(dir string, body []byte) (string, error) {
	path := filepath.Join(dir, scriptFileName(body))
	if sameContent(path, body) {
		return path, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create the sidecar script cache %s: %w", dir, err)
	}
	if err := writeAtomically(dir, path, body); err != nil {
		// Another launch may have written the same bytes in the meantime. On
		// Windows a rename over a file that a running sidecar has open fails.
		if sameContent(path, body) {
			return path, nil
		}
		return "", fmt.Errorf("write the sidecar script cache %s: %w", path, err)
	}
	return path, nil
}

// sameContent reports whether path is a regular file, not a symlink, that
// holds exactly body. Anything else is a mismatch, which the atomic rename
// replaces. The file read is checked to be the one that was Lstat'ed.
func sameContent(path string, body []byte) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(body)) {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return false
	}
	got, err := io.ReadAll(f)
	return err == nil && bytes.Equal(got, body)
}

func writeAtomically(dir, path string, body []byte) (err error) {
	tmp, err := os.CreateTemp(dir, ".tunits-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.Write(body); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// os.Rename replaces an existing file on every supported OS; on Windows it
	// uses MoveFileEx with MOVEFILE_REPLACE_EXISTING.
	return os.Rename(tmp.Name(), path)
}
