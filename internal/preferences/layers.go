package preferences

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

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
	dir, err := vocabulary.UserDir()
	if err != nil {
		return "", err
	}
	return filepath.Dir(filepath.Dir(dir)), nil
}

// UserFile returns the User Preferences path.
func UserFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sesame-street-reader", filename), nil
}

// ProjectFile finds the hidden or visible project file in dir, rejecting a
// collision. Missing files return an empty path; symlinks must point to files.
func ProjectFile(dir string) (string, error) {
	hidden := filepath.Join(dir, ".sesame-street-reader", filename)
	visible := filepath.Join(dir, filename)
	hasHidden, err := regularFile(hidden)
	if err != nil {
		return "", err
	}
	hasVisible, err := regularFile(visible)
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

func regularFile(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err != nil {
		if missing(err) {
			return false, nil
		}
		return false, fmt.Errorf("inspect preferences %s: %w", path, err)
	}
	info, err := os.Stat(path)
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

func (p *PreferencesPayload) load(file File) error {
	leaves, err := ParseFile(file.Path)
	if err != nil {
		return err
	}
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
	return nil
}

// LoadUser loads only the optional User Preferences file.
func LoadUser() (PreferencesPayload, error) {
	payload := emptyPayload()
	path, err := UserFile()
	if err != nil {
		return payload, err
	}
	exists, err := regularFile(path)
	if err != nil {
		return payload, err
	}
	if exists {
		if err := payload.load(File{Source: "user", Path: path}); err != nil {
			return payload, err
		}
	}
	return payload, nil
}

// LoadForPath loads User Preferences followed by all applicable Project Configs.
// path must exist; symlinks in the target path are not resolved for the walk.
func LoadForPath(path string) (PreferencesPayload, error) {
	payload := emptyPayload()
	info, err := os.Stat(path)
	if err != nil {
		return payload, fmt.Errorf("inspect %s: %w", path, err)
	}
	dir, err := filepath.Abs(path)
	if err != nil {
		return payload, fmt.Errorf("resolve %s: %w", path, err)
	}
	if !info.IsDir() {
		dir = filepath.Dir(dir)
	}
	payload, err = LoadUser()
	if err != nil {
		return payload, err
	}
	userFile, err := UserFile()
	if err != nil {
		return payload, err
	}
	userFile, err = filepath.Abs(userFile)
	if err != nil {
		return payload, fmt.Errorf("resolve user preferences: %w", err)
	}
	userFile = filepath.Clean(userFile)
	userDirInfo, _ := os.Stat(filepath.Dir(userFile))
	home, homeErr := os.UserHomeDir()
	if homeErr == nil {
		home, homeErr = filepath.Abs(home)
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
	var projectFiles []string
	for {
		hasGit, gitErr := isGitRoot(dir)
		if gitErr != nil {
			return payload, gitErr
		}
		if !hasGit && isHomeDir(dir, home, homeResolved, homeInfo) {
			break
		}
		file, findErr := ProjectFile(dir)
		if findErr != nil {
			return payload, findErr
		}
		if file != "" && !isUserFile(file, userFile, userDirInfo) {
			projectFiles = append(projectFiles, file)
		}
		if hasGit {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	for i := len(projectFiles) - 1; i >= 0; i-- {
		if err := payload.load(File{Source: "project", Path: projectFiles[i]}); err != nil {
			return payload, err
		}
	}
	return payload, nil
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

func isGitRoot(dir string) (bool, error) {
	path := filepath.Join(dir, ".git")
	info, err := os.Stat(path)
	if err != nil {
		if missing(err) {
			return false, nil
		}
		return false, fmt.Errorf("inspect %s: %w", path, err)
	}
	return info.IsDir() || info.Mode().IsRegular(), nil
}
