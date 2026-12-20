package cmd

import (
	"fmt"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
	"os"
	"path/filepath"
)

// sidecarGOOS is the OS this build targets. It is a constant, so a build uses
// one venv layout and one set of rules and never probes the other.
const sidecarGOOS = syntaxsidecar.GOOS

// goosWindows is the GOOS value whose Sidecar rules differ from macOS and Linux.
const goosWindows = syntaxsidecar.Windows

// Variables that place the Sidecar and its caches on Windows.
const (
	localAppDataEnv    = syntaxsidecar.LocalAppDataEnv
	uvManagedPythonEnv = "UV_MANAGED_PYTHON"
	uvCacheDirEnv      = "UV_CACHE_DIR"

	sidecarModelCacheEnv = syntaxsidecar.ModelCacheEnv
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
