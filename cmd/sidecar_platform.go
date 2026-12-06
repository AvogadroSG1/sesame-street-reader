package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// sidecarGOOS is the OS this build targets. It is a constant, so a build uses
// one venv layout and one set of rules and never probes the other.
const sidecarGOOS = runtime.GOOS

// goosWindows is the GOOS value whose Sidecar rules differ from macOS and Linux.
const goosWindows = "windows"

// Variables that place the Sidecar and its caches on Windows.
const (
	localAppDataEnv    = "LOCALAPPDATA"
	uvManagedPythonEnv = "UV_MANAGED_PYTHON"
	uvCacheDirEnv      = "UV_CACHE_DIR"
)

// smartAppControlHint is the line `sidecar install` adds to its error on
// Windows when Smart App Control is on.
const smartAppControlHint = "hint: Windows Smart App Control is on and can block the Sidecar's unsigned files: see https://github.com/AvogadroSG1/sesame-street-reader/blob/main/SETUP.md#smart-app-control"

// smartAppControlOn is the VerifiedAndReputablePolicyState value for "On".
const smartAppControlOn = 1

// osExecutable and smartAppControlState are replaced in tests.
var (
	osExecutable         = os.Executable
	smartAppControlState = readSmartAppControlState
)

// venvPythonFor returns the interpreter uv creates in venv on goos:
// venv\Scripts\python.exe on Windows and venv/bin/python elsewhere.
func venvPythonFor(goos, venv string) string {
	if goos == goosWindows {
		return filepath.Join(venv, "Scripts", "python.exe")
	}
	return filepath.Join(venv, "bin", "python")
}

// packagedSidecarRootFor returns the packaged Sidecar root for goos. Windows
// builds have none: sidecarRoot stays empty there, and this ignores it.
func packagedSidecarRootFor(goos, root string) string {
	if goos == goosWindows {
		return ""
	}
	return root
}

// userSidecarRootFor returns <data dir>/sesame-street-reader, or "" when there
// is no data dir. The data dir is $XDG_DATA_HOME when set to an absolute path.
// Otherwise it is %LOCALAPPDATA% on Windows, when absolute, and ~/.local/share
// elsewhere.
func userSidecarRootFor(goos string, getenv func(string) string, homeDir func() (string, error)) string {
	base := getenv(sidecarDataDirEnv)
	if !filepath.IsAbs(base) {
		base = defaultDataDirFor(goos, getenv, homeDir)
		if base == "" {
			return ""
		}
	}
	return filepath.Join(base, "sesame-street-reader")
}

func defaultDataDirFor(goos string, getenv func(string) string, homeDir func() (string, error)) string {
	if goos == goosWindows {
		if base := getenv(localAppDataEnv); filepath.IsAbs(base) {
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

// installedSidecarPythonFor returns the venv interpreter under
// <root>/sidecar/.venv for goos if it exists as a non-directory file, or ""
// otherwise.
func installedSidecarPythonFor(goos, root string) string {
	if root == "" {
		return ""
	}
	candidate := venvPythonFor(goos, filepath.Join(root, "sidecar", ".venv"))
	if !isFile(candidate) {
		return ""
	}
	return candidate
}

// resolveSidecarPythonFor returns the Sidecar interpreter on goos. It prefers
// SESAME_SIDECAR_PYTHON, then the packaged Sidecar (never on Windows), then the
// user Sidecar. Choosing the packaged Sidecar, or the user Sidecar on Windows,
// also points SESAME_MODEL_CACHE at <root>/models unless it is already set.
func resolveSidecarPythonFor(goos string, getenv func(string) string, setenv func(string, string) error, packagedRoot, userRoot string) string {
	if python := getenv(sidecarPythonEnv); python != "" {
		return python
	}
	packaged := packagedSidecarRootFor(goos, packagedRoot)
	if python := installedSidecarPythonFor(goos, packaged); python != "" {
		defaultModelCache(getenv, setenv, packaged)
		return python
	}
	python := installedSidecarPythonFor(goos, userRoot)
	if python != "" && goos == goosWindows {
		defaultModelCache(getenv, setenv, userRoot)
	}
	return python
}

// defaultModelCache sets SESAME_MODEL_CACHE to <root>/models when it is unset.
func defaultModelCache(getenv func(string) string, setenv func(string, string) error, root string) {
	if getenv(sidecarModelCacheEnv) == "" {
		_ = setenv(sidecarModelCacheEnv, filepath.Join(root, "models"))
	}
}

// sidecarInstallEnvFor returns the variables `sidecar install` adds to the
// caller's environment for uv and the model prefetch on goos. Windows always
// uses uv-managed Python, and keeps the uv cache and the models inside root
// unless the caller set them. Elsewhere only a packaged root keeps its models
// beside it.
func sidecarInstallEnvFor(goos string, getenv func(string) string, root, packagedRoot string) []string {
	env := []string{
		"UV_PROJECT_ENVIRONMENT=" + filepath.Join(root, "sidecar", ".venv"),
		"UV_PYTHON_INSTALL_DIR=" + filepath.Join(root, "python"),
	}
	windows := goos == goosWindows
	if windows {
		env = append(env, uvManagedPythonEnv+"=1")
		if getenv(uvCacheDirEnv) == "" {
			env = append(env, uvCacheDirEnv+"="+filepath.Join(root, "uv-cache"))
		}
	}
	if (windows || root == packagedRoot) && getenv(sidecarModelCacheEnv) == "" {
		env = append(env, sidecarModelCacheEnv+"="+filepath.Join(root, "models"))
	}
	return env
}

// findUVFor returns the uv to provision with on goos. Windows first uses the
// uv\uv.exe bundled beside the executable, and then uv on PATH. Elsewhere only
// PATH is searched.
func findUVFor(goos string) (string, error) {
	if goos == goosWindows {
		if bundled := bundledUV(); bundled != "" {
			return bundled, nil
		}
	}
	return lookPath("uv")
}

// bundledUV returns uv/uv.exe in the executable's directory when it is a
// file, or "" otherwise. A Scoop shim is a separate stub that starts the real
// executable, so os.Executable already names the app directory. EvalSymlinks
// follows real symlinks and junctions; when it fails, the unresolved
// executable's directory is used.
func bundledUV() string {
	exe, err := osExecutable()
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	candidate := filepath.Join(filepath.Dir(exe), "uv", "uv.exe")
	if !isFile(candidate) {
		return ""
	}
	return candidate
}

// withSmartAppControlHint adds the Smart App Control hint to a failed install's
// err on Windows when state reports Smart App Control on. A state that cannot
// be read adds nothing.
func withSmartAppControlHint(goos string, err error, state func() (uint64, error)) error {
	if goos != goosWindows {
		return err
	}
	value, readErr := state()
	if readErr != nil || value != smartAppControlOn {
		return err
	}
	return fmt.Errorf("%w\n%s", err, smartAppControlHint)
}

// isFile reports whether path exists and is not a directory.
func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
