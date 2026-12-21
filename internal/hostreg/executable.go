package hostreg

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	binaryName    = "sesame-street-reader"
	windowsBinary = "sesame-street-reader.exe"
)

// errAmbiguous means no install channel claims the running binary, so the user
// must name the executable.
var errAmbiguous = errors.New("this copy of sesame-street-reader is not a Homebrew, Scoop or Install Script install, so no stable path can be chosen")

// ResolveExecutable returns the absolute command to save: the stable spelling
// of the running binary for its install channel, or the explicit override. The
// candidate must be an executable file that is the running binary, compared by
// file identity. It never guesses between copies.
//
//	Homebrew        <prefix>/bin/sesame-street-reader, not the versioned Cellar path
//	Scoop           <root>\apps\sesame-street-reader\current\sesame-street-reader.exe
//	Install Script  sesame-street-reader.exe in the install folder, spelled as run
func ResolveExecutable(running, override string) (string, error) {
	if override != "" {
		if !filepath.IsAbs(override) {
			return "", fmt.Errorf("--executable %q is not an absolute path", override)
		}
		candidate := filepath.Clean(override)
		if err := verifyExecutable(candidate, running); err != nil {
			return "", fmt.Errorf("--executable %q %w", override, err)
		}
		return candidate, nil
	}
	if running == "" || !filepath.IsAbs(running) {
		return "", errAmbiguous
	}
	spellings := []string{running}
	if resolved, err := filepath.EvalSymlinks(running); err == nil && resolved != running {
		spellings = append(spellings, resolved)
	}
	for _, find := range []func(string) string{homebrewPath, scoopPath} {
		for _, spelling := range spellings {
			candidate := find(spelling)
			if candidate != "" && verifyExecutable(candidate, running) == nil {
				return candidate, nil
			}
		}
	}
	if installScriptLayout(running) && verifyExecutable(running, running) == nil {
		return running, nil
	}
	return "", errAmbiguous
}

// verifyExecutable checks that path is an executable regular file and the same
// file as running. Its errors complete the sentence "<path> ...".
func verifyExecutable(path, running string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("cannot be used: %v", errors.Unwrap(err))
	}
	if !info.Mode().IsRegular() {
		return errors.New("is not a file")
	}
	if runtime.GOOS == "windows" {
		if !strings.EqualFold(filepath.Ext(path), ".exe") {
			return errors.New("is not an .exe file")
		}
	} else if info.Mode().Perm()&0o111 == 0 {
		return errors.New("is not executable")
	}
	if running == "" {
		return errors.New("cannot be compared with the running binary")
	}
	runningInfo, err := os.Stat(running)
	if err != nil {
		return fmt.Errorf("cannot be compared with the running binary: %v", errors.Unwrap(err))
	}
	if !os.SameFile(info, runningInfo) {
		return errors.New("is not the running sesame-street-reader binary")
	}
	return nil
}

// segments splits a path on both separators, so a Windows path is read the same
// way on every system.
func segments(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' })
}

// homebrewPath maps <prefix>/Cellar/sesame-street-reader/<version>/bin/<exe> to
// <prefix>/bin/sesame-street-reader.
func homebrewPath(path string) string {
	clean := filepath.Clean(path)
	sep := string(filepath.Separator)
	marker := sep + "Cellar" + sep + binaryName + sep
	at := strings.Index(clean, marker)
	if at < 0 {
		return ""
	}
	prefix := clean[:at]
	if prefix == "" {
		prefix = sep
	}
	return filepath.Join(prefix, "bin", binaryName)
}

// scoopPath maps <root>\apps\sesame-street-reader\<version>\sesame-street-reader.exe
// (or ...\current\...) to the current spelling.
func scoopPath(path string) string {
	clean := filepath.Clean(path)
	parts := segments(clean)
	n := len(parts)
	if n < 4 || !strings.EqualFold(parts[n-1], windowsBinary) ||
		!strings.EqualFold(parts[n-3], binaryName) || !strings.EqualFold(parts[n-4], "apps") {
		return ""
	}
	dir := filepath.Dir(filepath.Dir(clean)) // .../apps/sesame-street-reader
	return filepath.Join(dir, "current", parts[n-1])
}

// installScriptLayout reports whether path looks like the Install Script's
// result: sesame-street-reader.exe beside its bundled uv\uv.exe.
func installScriptLayout(path string) bool {
	if !strings.EqualFold(filepath.Base(path), windowsBinary) {
		return false
	}
	info, err := os.Stat(filepath.Join(filepath.Dir(path), "uv", "uv.exe"))
	return err == nil && info.Mode().IsRegular()
}
