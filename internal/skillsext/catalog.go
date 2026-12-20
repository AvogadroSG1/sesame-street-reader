// Package skillsext is the small adapter that serves the MCP Skills extension
// (io.modelcontextprotocol/skills) from an fs.FS. Go SDK v1.9.1 has no Skills
// code, so this package hand-writes the wire types, the manifest builder and
// the three handlers. Its names mirror the SDK's unreleased extensions/skills
// package (ExtensionID, MethodList, MethodGet, Skill, Limits, BaselineLimits),
// so a tagged official package can replace it behind Add and Declare.
package skillsext

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// The extension identifier and its two methods.
const (
	ExtensionID = "io.modelcontextprotocol/skills"
	MethodList  = "skills/list"
	MethodGet   = "skills/get"
)

// Scheme is the URI scheme of every served file.
const Scheme = "skill://"

const skillFile = "SKILL.md"

// evalsDir is the one directory a skill keeps that no channel may serve.
const evalsDir = "evals"

// Limits are the two per-skill limits of the extension. Both are inclusive.
type Limits struct {
	MaxResources int
	MaxBytes     int64
}

// BaselineLimits returns the limits every conforming host must accept: 512
// files and 16 MiB per skill.
func BaselineLimits() Limits {
	return Limits{MaxResources: 512, MaxBytes: 16 * 1024 * 1024}
}

// SkillResource is one file of a skill with the digest and size of its raw bytes.
type SkillResource struct {
	URI    string `json:"uri"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

// Skill is the manifest entry of one skill, identical in skills/list and
// skills/get.
type Skill struct {
	URI         string          `json:"uri"`
	Frontmatter map[string]any  `json:"frontmatter"`
	Resources   []SkillResource `json:"resources"`
}

// File is one servable file.
type File struct {
	URI      string
	MIMEType string
	Content  []byte
}

// Catalog is the immutable set of skills a server serves. It holds the bytes it
// digested, so a manifest entry and the content it describes cannot disagree.
type Catalog struct {
	skills []Skill
	files  map[string]File
	order  []string
}

var (
	// nameRule is the Agent Skills naming rule: lowercase letters, digits and
	// single hyphens, 1 to 64 characters, no leading or trailing hyphen.
	nameRule = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	// segmentRule limits every path segment to characters that need no URI
	// escaping, so a served URI has exactly one spelling.
	segmentRule = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

// NewCatalog builds the catalog of the named skills. Each name is bound to the
// directory of the same name at the root of fsys. The first problem fails the
// build: a skill over a limit is never served in part.
func NewCatalog(fsys fs.FS, names []string, limits Limits) (*Catalog, error) {
	c := &Catalog{files: map[string]File{}}
	seen := map[string]bool{}
	for _, name := range names {
		if len(name) > 64 || !nameRule.MatchString(name) {
			return nil, fmt.Errorf("skill name %q is not a valid skill name", name)
		}
		if seen[name] {
			return nil, fmt.Errorf("skill %q is listed twice", name)
		}
		seen[name] = true
		skill, files, err := buildSkill(fsys, name, limits)
		if err != nil {
			return nil, fmt.Errorf("skill %q: %w", name, err)
		}
		c.skills = append(c.skills, skill)
		for _, file := range files {
			c.files[file.URI] = file
			c.order = append(c.order, file.URI)
		}
	}
	return c, nil
}

func buildSkill(fsys fs.FS, name string, limits Limits) (Skill, []File, error) {
	if info, err := fs.Stat(fsys, name); err != nil || !info.IsDir() {
		return Skill{}, nil, errors.New("directory not found")
	}
	var paths []string
	err := fs.WalkDir(fsys, name, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, name)
		rel = strings.TrimPrefix(rel, "/")
		if entry.IsDir() {
			if rel == evalsDir {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", rel)
		}
		for _, segment := range strings.Split(rel, "/") {
			if !segmentRule.MatchString(segment) {
				return fmt.Errorf("file name %q has a segment outside A-Z a-z 0-9 . _ -", rel)
			}
		}
		paths = append(paths, rel)
		return nil
	})
	if err != nil {
		return Skill{}, nil, err
	}
	sort.Strings(paths)
	// SKILL.md leads, then the other files in path order.
	ordered := make([]string, 0, len(paths))
	found := false
	for _, p := range paths {
		if p == skillFile {
			found = true
			ordered = append([]string{p}, ordered...)
		} else {
			ordered = append(ordered, p)
		}
	}
	if !found {
		return Skill{}, nil, errors.New("has no SKILL.md")
	}
	if len(ordered) > limits.MaxResources {
		return Skill{}, nil, fmt.Errorf("has %d files, over the limit of %d", len(ordered), limits.MaxResources)
	}
	var (
		files     []File
		resources []SkillResource
		total     int64
	)
	for _, rel := range ordered {
		content, err := fs.ReadFile(fsys, path.Join(name, rel))
		if err != nil {
			return Skill{}, nil, err
		}
		total += int64(len(content))
		uri := Scheme + name + "/" + rel
		digest := sha256.Sum256(content)
		resources = append(resources, SkillResource{URI: uri, Digest: "sha256:" + hex.EncodeToString(digest[:]), Size: int64(len(content))})
		files = append(files, File{URI: uri, MIMEType: mimeType(rel), Content: content})
	}
	if total > limits.MaxBytes {
		return Skill{}, nil, fmt.Errorf("totals %d bytes, over the limit of %d", total, limits.MaxBytes)
	}
	frontmatter, err := parseFrontmatter(files[0].Content)
	if err != nil {
		return Skill{}, nil, err
	}
	if frontmatter["name"] != name {
		return Skill{}, nil, fmt.Errorf("frontmatter name %v does not match the directory", frontmatter["name"])
	}
	if description, _ := frontmatter["description"].(string); description == "" {
		return Skill{}, nil, errors.New("frontmatter has no description")
	}
	return Skill{URI: Scheme + name + "/" + skillFile, Frontmatter: frontmatter, Resources: resources}, files, nil
}

func mimeType(rel string) string {
	switch path.Ext(rel) {
	case ".md":
		return "text/markdown"
	case ".py":
		return "text/x-python"
	case ".yaml", ".yml":
		return "application/yaml"
	case ".json":
		return "application/json"
	default:
		return "text/plain"
	}
}

// parseFrontmatter reads the YAML block at the top of a SKILL.md and renders it
// as a JSON-compatible object. Every field the author wrote passes through.
func parseFrontmatter(source []byte) (map[string]any, error) {
	lines := bytes.SplitAfter(source, []byte("\n"))
	if len(lines) == 0 || strings.TrimRight(string(lines[0]), "\r\n") != "---" {
		return nil, errors.New("SKILL.md does not start with a --- frontmatter line")
	}
	var block []byte
	closed := false
	for _, line := range lines[1:] {
		if strings.TrimRight(string(line), "\r\n") == "---" {
			closed = true
			break
		}
		block = append(block, line...)
	}
	if !closed {
		return nil, errors.New("SKILL.md frontmatter has no closing --- line")
	}
	var decoded any
	if err := yaml.Unmarshal(block, &decoded); err != nil {
		return nil, fmt.Errorf("frontmatter is not valid YAML: %w", err)
	}
	object, err := jsonValue(decoded)
	if err != nil {
		return nil, err
	}
	frontmatter, ok := object.(map[string]any)
	if !ok {
		return nil, errors.New("frontmatter is not a YAML mapping")
	}
	if _, err := json.Marshal(frontmatter); err != nil {
		return nil, fmt.Errorf("frontmatter has no JSON form: %w", err)
	}
	return frontmatter, nil
}

// jsonValue turns a decoded YAML value into one that marshals to JSON, and
// rejects a mapping with a key that is not a string.
func jsonValue(value any) (any, error) {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			converted, err := jsonValue(item)
			if err != nil {
				return nil, err
			}
			out[key] = converted
		}
		return out, nil
	case map[any]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			text, ok := key.(string)
			if !ok {
				return nil, fmt.Errorf("frontmatter key %v is not a string", key)
			}
			converted, err := jsonValue(item)
			if err != nil {
				return nil, err
			}
			out[text] = converted
		}
		return out, nil
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			converted, err := jsonValue(item)
			if err != nil {
				return nil, err
			}
			out[i] = converted
		}
		return out, nil
	default:
		return value, nil
	}
}

// Skills returns every entry in serving order. The slice is a copy.
func (c *Catalog) Skills() []Skill {
	return append([]Skill(nil), c.skills...)
}

// Skill returns the entry whose SKILL.md has exactly this URI.
func (c *Catalog) Skill(uri string) (Skill, bool) {
	for _, skill := range c.skills {
		if skill.URI == uri {
			return skill, true
		}
	}
	return Skill{}, false
}

// File returns the file with exactly this URI. There is no normalization: a
// URI with dot segments, percent escapes, a query or a fragment is not a key,
// so no spelling reaches a file the manifest does not list.
func (c *Catalog) File(uri string) (File, bool) {
	file, ok := c.files[uri]
	return file, ok
}

// Files returns every servable file in serving order.
func (c *Catalog) Files() []File {
	out := make([]File, 0, len(c.order))
	for _, uri := range c.order {
		out = append(out, c.files[uri])
	}
	return out
}

// IsText reports whether a file's bytes are valid UTF-8 and can travel as text.
func (f File) IsText() bool { return utf8.Valid(f.Content) }
