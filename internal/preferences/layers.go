package preferences

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

const filename = "cogload-preferences.toml"

// File identifies one file in cascade order.
type File struct {
	Source string `json:"source"`
	Path   string `json:"path"`
}

// Target is a resolved value with the layer and path that supplied it.
type Target struct {
	Value  any    `json:"value"`
	Source string `json:"source"`
	Path   string `json:"path"`
}

// PreferencesPayload is the JSON representation shared by CLI consumers.
type PreferencesPayload struct {
	Files   []File         `json:"files"`
	Targets map[string]any `json:"targets"`
}

// Get looks up a canonical dotted target leaf.
func (p PreferencesPayload) Get(key string) (Target, bool) {
	parts := strings.Split(key, ".")
	if len(parts) == 1 {
		value, ok := p.Targets[key].(Target)
		return value, ok
	}
	if len(parts) != 2 {
		return Target{}, false
	}
	child, ok := p.Targets[parts[0]].(map[string]any)
	if !ok {
		return Target{}, false
	}
	value, ok := child[parts[1]].(Target)
	return value, ok
}

// ConfigDir resolves the same configuration base as vocabulary.UserDir.
func ConfigDir() (string, error) {
	return ConfigDirIn(hostenv.Env{})
}

// ConfigDirIn is ConfigDir for the environment env.
func ConfigDirIn(env hostenv.Env) (string, error) {
	dir, err := vocabulary.UserDirIn(env)
	if err != nil {
		return "", err
	}
	return filepath.Dir(filepath.Dir(dir)), nil
}

// UserFile returns the User Preferences path.
func UserFile() (string, error) {
	return UserFileIn(hostenv.Env{})
}

// UserFileIn is UserFile for the environment env.
func UserFileIn(env hostenv.Env) (string, error) {
	dir, err := ConfigDirIn(env)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sesame-street-reader", filename), nil
}

// ProjectFile finds the hidden or visible project file in dir, rejecting a
// collision. Missing files return an empty path; symlinks must point to files.
func ProjectFile(dir string) (string, error) {
	return projectFile(nil, dir)
}

// projectFile is ProjectFile through bound: a link that leaves the granted
// folder is an error, never a file that is read. A nil bound reads the disk.
func projectFile(bound *grants.Bound, dir string) (string, error) {
	hidden := filepath.Join(dir, ".sesame-street-reader", filename)
	visible := filepath.Join(dir, filename)
	hasHidden, err := regularFileIn(bound, hidden)
	if err != nil {
		return "", err
	}
	hasVisible, err := regularFileIn(bound, visible)
	if err != nil {
		return "", err
	}
	if hasHidden && hasVisible {
		return "", fmt.Errorf("conflicting project preferences: %s and %s", hidden, visible)
	}
	if hasHidden {
		return hidden, nil
	}
	if hasVisible {
		return visible, nil
	}
	return "", nil
}

func missing(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

func regularFile(path string) (bool, error) { return regularFileIn(nil, path) }

func regularFileIn(bound *grants.Bound, path string) (bool, error) {
	lstat, stat := os.Lstat, os.Stat
	if bound != nil {
		lstat, stat = bound.Lstat, bound.Stat
	}
	_, err := lstat(path)
	if err != nil {
		if missing(err) {
			return false, nil
		}
		return false, fmt.Errorf("inspect preferences %s: %w", path, err)
	}
	info, err := stat(path)
	if err != nil {
		return false, fmt.Errorf("inspect preferences %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("preferences %s is not a regular file", path)
	}
	return true, nil
}

func emptyPayload() PreferencesPayload {
	return PreferencesPayload{Files: []File{}, Targets: map[string]any{}}
}

// overlay replaces what one file holds, or adds a file that does not exist yet,
// so the effective values after an edit can be computed before anything is
// written. Nil means no replacement.
type overlay struct {
	file File
	// dir is the project folder the file belongs to; empty for User Preferences.
	dir    string
	values map[string]any
}

func (o *overlay) covers(path string) bool { return o != nil && o.file.Path == path }

func (p *PreferencesPayload) load(bound *grants.Bound, file File, ov *overlay) error {
	if ov.covers(file.Path) {
		p.add(file, ov.values)
		return nil
	}
	leaves, err := parseFileIn(bound, file.Path)
	if err != nil {
		return err
	}
	p.add(file, leaves)
	return nil
}

func (p *PreferencesPayload) add(file File, leaves map[string]any) {
	p.Files = append(p.Files, file)
	for key, value := range leaves {
		target := Target{Value: value, Source: file.Source, Path: file.Path}
		parts := strings.SplitN(key, ".", 2)
		if len(parts) == 1 {
			p.Targets[key] = target
			continue
		}
		child, ok := p.Targets[parts[0]].(map[string]any)
		if !ok {
			child = make(map[string]any)
			p.Targets[parts[0]] = child
		}
		child[parts[1]] = target
	}
}

// LoadUser loads only the optional User Preferences file.
func LoadUser() (PreferencesPayload, error) {
	return LoadUserIn(hostenv.Env{})
}

// LoadUserIn is LoadUser for the environment env.
func LoadUserIn(env hostenv.Env) (PreferencesPayload, error) {
	return loadUser(env, nil)
}

func loadUser(env hostenv.Env, ov *overlay) (PreferencesPayload, error) {
	payload := emptyPayload()
	path, err := UserFileIn(env)
	if err != nil {
		return payload, err
	}
	exists := ov.covers(path)
	if !exists {
		exists, err = regularFile(path)
		if err != nil {
			return payload, err
		}
	}
	if exists {
		if err := payload.load(nil, File{Source: "user", Path: path}, ov); err != nil {
			return payload, err
		}
	}
	return payload, nil
}

// LoadForPath loads User Preferences followed by all applicable Project Configs.
// path must exist; symlinks in the target path are not resolved for the walk.
func LoadForPath(path string) (PreferencesPayload, error) {
	return LoadForPathIn(hostenv.Env{}, path)
}

// LoadForPathIn is LoadForPath for the environment env: a relative path
// resolves against the directory of env, and the user directories come from
// env.
func LoadForPathIn(env hostenv.Env, path string) (PreferencesPayload, error) {
	payload, _, err := loadForPath(env, nil, path, nil)
	return payload, err
}

// LoadForPathBounded is LoadForPathIn inside a granted folder. path is absolute
// and lies inside bound. The search never looks above bound's folder, every
// project file is read through bound, and a link that leaves it is an error.
// shortened is true when the folder alone ended the search: the search met no
// earlier stopping rule at the folder, so the CLI might have gone farther.
func LoadForPathBounded(env hostenv.Env, bound *grants.Bound, path string) (payload PreferencesPayload, shortened bool, err error) {
	return loadForPath(env, bound, path, nil)
}

func loadForPath(env hostenv.Env, bound *grants.Bound, path string, ov *overlay) (PreferencesPayload, bool, error) {
	payload := emptyPayload()
	var info fs.FileInfo
	var err error
	if bound != nil {
		info, err = bound.Stat(path)
	} else {
		info, err = os.Stat(env.Path(path))
	}
	if err != nil {
		return payload, false, fmt.Errorf("inspect %s: %w", path, err)
	}
	dir, err := env.Abs(path)
	if err != nil {
		return payload, false, fmt.Errorf("resolve %s: %w", path, err)
	}
	if !info.IsDir() {
		dir = filepath.Dir(dir)
	}
	payload, err = loadUser(env, ov)
	if err != nil {
		return payload, false, err
	}
	userFile, err := UserFileIn(env)
	if err != nil {
		return payload, false, err
	}
	userFile, err = env.Abs(userFile)
	if err != nil {
		return payload, false, fmt.Errorf("resolve user preferences: %w", err)
	}
	userFile = filepath.Clean(userFile)
	userDirInfo, _ := os.Stat(filepath.Dir(userFile))
	home, homeErr := env.UserHomeDir()
	if homeErr == nil {
		home, homeErr = env.Abs(home)
	}
	homeResolved := ""
	var homeInfo fs.FileInfo
	if homeErr != nil {
		home = ""
	} else {
		home = filepath.Clean(home)
		if resolved, resolveErr := filepath.EvalSymlinks(home); resolveErr == nil {
			homeResolved = filepath.Clean(resolved)
		}
		homeInfo, _ = os.Stat(home)
	}
	dirs, shortened, err := discoverProjectDirs(bound, dir, home, homeResolved, homeInfo)
	if err != nil {
		return emptyPayload(), false, err
	}
	var projectFiles []string
	for i := len(dirs) - 1; i >= 0; i-- {
		file, findErr := projectFile(bound, dirs[i])
		if findErr != nil {
			return emptyPayload(), false, findErr
		}
		if file == "" && ov != nil && ov.dir == dirs[i] {
			file = ov.file.Path
		}
		if file != "" && !isUserFile(file, userFile, userDirInfo) {
			projectFiles = append(projectFiles, file)
		}
	}
	for _, file := range projectFiles {
		if err := payload.load(bound, File{Source: "project", Path: file}, ov); err != nil {
			return emptyPayload(), false, err
		}
	}
	return payload, shortened, nil
}

// discoverProjectDirs selects directories eligible for project config discovery
// in innermost-to-outermost order, stopping before excluded ceilings. With a
// bound, the folder it governs is an inclusive ceiling: the search keeps every
// eligible folder up to it and never probes its parent. It applies the usual
// stopping rules at each folder first, so shortened is true only when the
// ceiling alone ended the search.
func discoverProjectDirs(bound *grants.Bound, startDir, home, homeResolved string, homeInfo fs.FileInfo) (dirs []string, shortened bool, err error) {
	stat := os.Stat
	if bound != nil {
		stat = bound.Stat
	}
	dir := startDir
	for {
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		info, err := stat(dir)
		if err != nil {
			return nil, false, fmt.Errorf("inspect %s: %w", dir, err)
		}
		if isGroupOrOtherWritable(info) {
			break
		}
		hasGit, err := isGitRoot(bound, dir)
		if err != nil {
			return nil, false, err
		}
		if hasGit {
			dirs = append(dirs, dir)
			return dirs, false, nil
		}
		if isHomeDir(dir, home, homeResolved, homeInfo) {
			return dirs, false, nil
		}
		dirs = append(dirs, dir)
		if bound != nil && bound.IsCeiling(dir) {
			return dirs, true, nil
		}
		dir = parent
	}
	if len(dirs) == 0 {
		return nil, false, nil
	}
	return dirs[:1], false, nil
}

// isUserFile compares directory identity without following the config entry
// itself, so a symlinked project file in another directory remains a layer.
func isUserFile(path, userFile string, userDirInfo fs.FileInfo) bool {
	if path == userFile {
		return true
	}
	if userDirInfo == nil {
		return false
	}
	dirInfo, err := os.Stat(filepath.Dir(path))
	return err == nil && os.SameFile(dirInfo, userDirInfo)
}

// isHomeDir matches dir against HOME lexically (including HOME's resolved
// spelling on platforms like macOS /var -> /private/var) and recognizes
// alternate path casing on case-insensitive filesystems without following
// symlinks on dir.
func isHomeDir(dir, home, homeResolved string, homeInfo fs.FileInfo) bool {
	if home == "" {
		return false
	}
	if dir == home || (homeResolved != "" && dir == homeResolved) {
		return true
	}
	if homeInfo == nil {
		return false
	}
	if !strings.EqualFold(dir, home) && (homeResolved == "" || !strings.EqualFold(dir, homeResolved)) {
		return false
	}
	info, err := os.Lstat(dir)
	return err == nil && os.SameFile(info, homeInfo)
}

func isGitRoot(bound *grants.Bound, dir string) (bool, error) {
	path := filepath.Join(dir, ".git")
	stat := os.Stat
	if bound != nil {
		stat = bound.Stat
	}
	info, err := stat(path)
	if err != nil {
		if missing(err) {
			return false, nil
		}
		return false, fmt.Errorf("inspect %s: %w", path, err)
	}
	return info.IsDir() || info.Mode().IsRegular(), nil
}
