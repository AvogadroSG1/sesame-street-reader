package syntaxsidecar

import (
	"os"
	"path/filepath"
	"runtime"
)

// GOOS is the OS this build targets. It is a constant, so a build uses one venv
// layout and one set of rules and never probes the other.
const GOOS = runtime.GOOS

// Windows is the GOOS value whose Sidecar rules differ from macOS and Linux.
const Windows = "windows"

// Variables that place the Sidecar and its caches.
const (
	// PythonEnv names the variable that gives the Python interpreter of the Sidecar.
	PythonEnv = "SESAME_SIDECAR_PYTHON"
	// ModelCacheEnv names the variable that gives the Sidecar's model cache.
	ModelCacheEnv = "SESAME_MODEL_CACHE"
	// DataDirEnv names the XDG Base Directory variable for user data.
	DataDirEnv = "XDG_DATA_HOME"
	// LocalAppDataEnv places the user Sidecar on Windows.
	LocalAppDataEnv = "LOCALAPPDATA"
	// NoDaemonEnv turns the Sidecar daemon off.
	NoDaemonEnv = "SESAME_SIDECAR_NO_DAEMON"
	// IdleTimeoutEnv sets the daemon's idle lifetime.
	IdleTimeoutEnv = "SESAME_SIDECAR_IDLE_TIMEOUT"
)

// VenvPythonFor returns the interpreter uv creates in venv on goos:
// venv\Scripts\python.exe on Windows and venv/bin/python elsewhere.
func VenvPythonFor(goos, venv string) string {
	if goos == Windows {
		return filepath.Join(venv, "Scripts", "python.exe")
	}
	return filepath.Join(venv, "bin", "python")
}

// PackagedRootFor returns the packaged Sidecar root for goos. Windows
// builds have none: the packaged root stays empty there, and this ignores it.
func PackagedRootFor(goos, root string) string {
	if goos == Windows {
		return ""
	}
	return root
}

// UserRootFor returns <data dir>/sesame-street-reader, or "" when there
// is no data dir. The data dir is $XDG_DATA_HOME when set to an absolute path.
// Otherwise it is %LOCALAPPDATA% on Windows, when absolute, and ~/.local/share
// elsewhere.
func UserRootFor(goos string, getenv func(string) string, homeDir func() (string, error)) string {
	base := getenv(DataDirEnv)
	if !filepath.IsAbs(base) {
		base = defaultDataDirFor(goos, getenv, homeDir)
		if base == "" {
			return ""
		}
	}
	return filepath.Join(base, "sesame-street-reader")
}

func defaultDataDirFor(goos string, getenv func(string) string, homeDir func() (string, error)) string {
	if goos == Windows {
		if base := getenv(LocalAppDataEnv); filepath.IsAbs(base) {
			return base
		}
		return ""
	}
	home, err := homeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share")
}

// InstalledPythonFor returns the venv interpreter under
// <root>/sidecar/.venv for goos if it exists as a non-directory file, or ""
// otherwise.
func InstalledPythonFor(goos, root string) string {
	if root == "" {
		return ""
	}
	candidate := VenvPythonFor(goos, filepath.Join(root, "sidecar", ".venv"))
	if !isFile(candidate) {
		return ""
	}
	return candidate
}

// ResolvePythonFor returns the Sidecar interpreter on goos. It prefers
// SESAME_SIDECAR_PYTHON, then the packaged Sidecar (never on Windows), then the
// user Sidecar. Choosing the packaged Sidecar, or the user Sidecar on Windows,
// also points SESAME_MODEL_CACHE at <root>/models unless it is already set.
func ResolvePythonFor(goos string, getenv func(string) string, setenv func(string, string) error, packagedRoot, userRoot string) string {
	if python := getenv(PythonEnv); python != "" {
		return python
	}
	packaged := PackagedRootFor(goos, packagedRoot)
	if python := InstalledPythonFor(goos, packaged); python != "" {
		defaultModelCache(getenv, setenv, packaged)
		return python
	}
	python := InstalledPythonFor(goos, userRoot)
	if python != "" && goos == Windows {
		defaultModelCache(getenv, setenv, userRoot)
	}
	return python
}

// defaultModelCache sets SESAME_MODEL_CACHE to <root>/models when it is unset.
func defaultModelCache(getenv func(string) string, setenv func(string, string) error, root string) {
	if getenv(ModelCacheEnv) == "" {
		_ = setenv(ModelCacheEnv, filepath.Join(root, "models"))
	}
}

// isFile reports whether path exists and is not a directory.
func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
