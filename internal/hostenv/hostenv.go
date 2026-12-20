// Package hostenv carries the environment a library call runs in: environment
// variables, the base directory for relative paths and the user directories.
// The zero Env is the process environment. An explicit Env, built with New,
// reads nothing from the process, so a server can serve many callers.
package hostenv

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Env is an environment. Its zero value is the process environment.
type Env struct {
	explicit bool
	vars     map[string]string
	cwd      string
	// processCwd marks a copy of the process environment: relative paths still
	// resolve against the process working directory.
	processCwd bool
}

// New returns an explicit Env. cwd is the base for relative paths; it may be
// empty when every path is absolute. vars is copied.
func New(cwd string, vars map[string]string) Env {
	copied := make(map[string]string, len(vars))
	for key, value := range vars {
		copied[envKey(key)] = value
	}
	return Env{explicit: true, vars: copied, cwd: cwd}
}

// envKey is the map key for a variable name. Windows variable names ignore
// case, so an explicit Env folds them there as the operating system does.
func envKey(name string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(name)
	}
	return name
}

// IsProcess reports whether e is the process environment.
func (e Env) IsProcess() bool { return !e.explicit }

// Getenv returns the value of key, or "" when it is unset.
func (e Env) Getenv(key string) string {
	if !e.explicit {
		return os.Getenv(key)
	}
	return e.vars[envKey(key)]
}

// LookupEnv returns the value of key and whether it is set. An empty value that
// is set differs from an unset variable.
func (e Env) LookupEnv(key string) (string, bool) {
	if !e.explicit {
		return os.LookupEnv(key)
	}
	value, ok := e.vars[envKey(key)]
	return value, ok
}

// With returns a copy of e with key set to value. Copying the process
// environment leaves the process unchanged, and the copy still resolves
// relative paths against the process working directory.
func (e Env) With(key, value string) Env {
	next := e
	if !e.explicit {
		next = Env{explicit: true, vars: processVars(), processCwd: true}
	} else {
		next = New(e.cwd, e.vars)
		next.processCwd = e.processCwd
	}
	next.vars[envKey(key)] = value
	return next
}

// Environ returns the variables as KEY=VALUE pairs, sorted, for a child
// process. The process environment returns nil, which a child inherits.
func (e Env) Environ() []string {
	if !e.explicit {
		return nil
	}
	keys := make([]string, 0, len(e.vars))
	for key := range e.vars {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		out = append(out, key+"="+e.vars[key])
	}
	return out
}

// Path returns the path to hand to the file system. The process environment
// returns it unchanged. An explicit Env makes a relative path absolute against
// its own directory, and returns it unchanged when that fails.
func (e Env) Path(path string) string {
	if !e.explicit || e.processCwd {
		return path
	}
	if abs, err := e.Abs(path); err == nil {
		return abs
	}
	return path
}

// Abs returns an absolute, cleaned path. A relative path resolves against the
// directory the Env was built with. The process environment uses
// filepath.Abs.
func (e Env) Abs(path string) (string, error) {
	if !e.explicit || e.processCwd {
		return filepath.Abs(path)
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	if e.cwd == "" {
		return "", fmt.Errorf("resolve %q: the environment has no base directory", path)
	}
	return filepath.Join(e.cwd, path), nil
}

// UserHomeDir returns the home directory, with the rules of os.UserHomeDir.
func (e Env) UserHomeDir() (string, error) {
	if !e.explicit {
		return os.UserHomeDir()
	}
	name := "HOME"
	switch runtime.GOOS {
	case "windows":
		name = "USERPROFILE"
	case "plan9":
		name = "home"
	}
	if home := e.vars[envKey(name)]; home != "" {
		return home, nil
	}
	return "", errors.New("$" + name + " is not defined")
}

// UserConfigDir returns the user config directory, with the rules of
// os.UserConfigDir.
func (e Env) UserConfigDir() (string, error) {
	if !e.explicit {
		return os.UserConfigDir()
	}
	switch runtime.GOOS {
	case "windows":
		return e.required("AppData")
	case "darwin", "ios":
		return e.underHome("Library", "Application Support")
	case "plan9":
		return e.underHome("lib")
	}
	return e.xdg("XDG_CONFIG_HOME", ".config")
}

// UserCacheDir returns the user cache directory, with the rules of
// os.UserCacheDir.
func (e Env) UserCacheDir() (string, error) {
	if !e.explicit {
		return os.UserCacheDir()
	}
	switch runtime.GOOS {
	case "windows":
		return e.required("LocalAppData")
	case "darwin", "ios":
		return e.underHome("Library", "Caches")
	case "plan9":
		return e.underHome("lib", "cache")
	}
	return e.xdg("XDG_CACHE_HOME", ".cache")
}

func (e Env) required(name string) (string, error) {
	if value := e.vars[envKey(name)]; value != "" {
		return value, nil
	}
	return "", errors.New("%" + name + "% is not defined")
}

func (e Env) underHome(parts ...string) (string, error) {
	home, err := e.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(append([]string{home}, parts...)...), nil
}

func (e Env) xdg(name, fallback string) (string, error) {
	if dir := e.vars[envKey(name)]; dir != "" {
		if !filepath.IsAbs(dir) {
			return "", errors.New("path in $" + name + " is relative")
		}
		return dir, nil
	}
	home, err := e.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("neither $%s nor $HOME is defined", name)
	}
	return filepath.Join(home, fallback), nil
}

func processVars() map[string]string {
	vars := map[string]string{}
	for _, pair := range os.Environ() {
		for i := 0; i < len(pair); i++ {
			if pair[i] == '=' && i > 0 {
				vars[envKey(pair[:i])] = pair[i+1:]
				break
			}
		}
	}
	return vars
}
