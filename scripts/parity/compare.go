package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	configPlaceholder  = "<CONFIG_ROOT>"
	projectPlaceholder = "<PROJECT_ROOT>"
)

func runCompare(args []string, stdout io.Writer) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: compare <dirA> <dirB>")
	}
	n, err := compareDirs(args[0], args[1], stdout)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "%d differences\n", n)
	if n > 0 {
		return errFailed
	}
	return nil
}

// compareDirs prints one line per differing or missing capture file and
// returns how many there were.
func compareDirs(dirA, dirB string, stdout io.Writer) (int, error) {
	hostA, err := readHost(dirA)
	if err != nil {
		return 0, err
	}
	hostB, err := readHost(dirB)
	if err != nil {
		return 0, err
	}
	filesA, err := captureFiles(dirA)
	if err != nil {
		return 0, err
	}
	filesB, err := captureFiles(dirB)
	if err != nil {
		return 0, err
	}
	for dir, files := range map[string]map[string]bool{dirA: filesA, dirB: filesB} {
		if len(files) == 0 {
			return 0, fmt.Errorf("%s holds no capture files: nothing to compare", dir)
		}
	}
	names := map[string]bool{}
	for name := range filesA {
		names[name] = true
	}
	for name := range filesB {
		names[name] = true
	}
	sorted := make([]string, 0, len(names))
	for name := range names {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)
	rootsA, rootsB := hostA.replacements(), hostB.replacements()
	diffs := 0
	for _, name := range sorted {
		switch {
		case !filesA[name]:
			diffs++
			_, _ = fmt.Fprintf(stdout, "%s: missing in %s\n", name, dirA)
			continue
		case !filesB[name]:
			diffs++
			_, _ = fmt.Fprintf(stdout, "%s: missing in %s\n", name, dirB)
			continue
		}
		a, err := os.ReadFile(filepath.Join(dirA, name))
		if err != nil {
			return 0, err
		}
		b, err := os.ReadFile(filepath.Join(dirB, name))
		if err != nil {
			return 0, err
		}
		a, b = normalize(a, rootsA), normalize(b, rootsB)
		if !bytes.Equal(a, b) {
			diffs++
			_, _ = fmt.Fprintf(stdout, "%s: %s\n", name, firstDifference(a, b))
		}
	}
	return diffs, nil
}

func readHost(dir string) (host, error) {
	var h host
	data, err := os.ReadFile(filepath.Join(dir, hostFile))
	if err != nil {
		return h, fmt.Errorf("read capture host record: %w", err)
	}
	if err := json.Unmarshal(data, &h); err != nil {
		return h, fmt.Errorf("parse %s: %w", filepath.Join(dir, hostFile), err)
	}
	if h.ConfigRoot == "" || h.ProjectRoot == "" {
		return h, fmt.Errorf("%s lacks config_root or project_root", filepath.Join(dir, hostFile))
	}
	return h, nil
}

// captureFiles lists the .json and .txt capture files directly in dir, leaving
// out the host record.
func captureFiles(dir string) (map[string]bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	files := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || name == hostFile {
			continue
		}
		if strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".txt") {
			files[name] = true
		}
	}
	return files, nil
}

// replacement is one spelling of a host prefix and its placeholder.
type replacement struct {
	spelling    string
	placeholder string
	// escaped spellings come from JSON string encoding, where a backslash
	// separator is written as two backslashes.
	escaped bool
}

// replacements lists every spelling of the host's config and project roots,
// longest first so a nested root is replaced before its parent.
func (h host) replacements() []replacement {
	var out []replacement
	add := func(root, placeholder string) {
		root = strings.TrimRight(root, `/\`)
		if root == "" {
			return
		}
		seen := map[string]bool{}
		for _, spelling := range []string{root, strings.ReplaceAll(root, `\`, "/")} {
			for _, r := range []replacement{
				{spelling: spelling, placeholder: placeholder},
				{spelling: jsonEscape(spelling), placeholder: placeholder, escaped: true},
			} {
				key := fmt.Sprintf("%s\x00%v", r.spelling, r.escaped)
				if !seen[key] {
					seen[key] = true
					out = append(out, r)
				}
			}
		}
	}
	add(h.ConfigRoot, configPlaceholder)
	for _, alias := range h.ConfigAlias {
		add(alias, configPlaceholder)
	}
	add(h.ProjectRoot, projectPlaceholder)
	if h.RepoRoot != "" {
		add(h.RepoRoot, projectPlaceholder)
	}
	for _, alias := range h.Aliases {
		add(alias, projectPlaceholder)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if len(out[i].spelling) != len(out[j].spelling) {
			return len(out[i].spelling) > len(out[j].spelling)
		}
		return out[i].escaped && !out[j].escaped
	})
	return out
}

// jsonEscape spells s the way encoding/json writes it inside a string.
func jsonEscape(s string) string {
	data, err := json.Marshal(s)
	if err != nil {
		return s
	}
	return string(data[1 : len(data)-1])
}

// normalize replaces each host root prefix with its placeholder. The rest of a
// path rooted at that prefix has its separators written as "/", because the
// host spells its own paths with native separators. Nothing else changes:
// built-in paths, floats and table digits stay as printed.
func normalize(data []byte, roots []replacement) []byte {
	s := string(data)
	var out strings.Builder
	for i := 0; i < len(s); {
		r, ok := matchRoot(s, i, roots)
		if !ok {
			out.WriteByte(s[i])
			i++
			continue
		}
		out.WriteString(r.placeholder)
		i += len(r.spelling)
		i = writeTail(&out, s, i, r.escaped)
	}
	return []byte(out.String())
}

// matchRoot reports the replacement whose spelling starts at s[i] as a whole
// path prefix: not preceded or followed by a path name character.
func matchRoot(s string, i int, roots []replacement) (replacement, bool) {
	if i > 0 && isNameByte(s[i-1]) {
		return replacement{}, false
	}
	for _, r := range roots {
		if !strings.HasPrefix(s[i:], r.spelling) {
			continue
		}
		end := i + len(r.spelling)
		if end < len(s) && isNameByte(s[end]) {
			continue
		}
		return r, true
	}
	return replacement{}, false
}

// isNameByte reports whether b can continue a path element or separator, so
// a prefix that touches it is part of a longer path.
func isNameByte(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9':
		return true
	case b == '_', b == '-', b == '.', b == ':', b == '~':
		return true
	}
	return b >= 0x80
}

// writeTail copies the rest of a path that follows a replaced prefix, writing
// each separator as "/". The path ends at a quote, whitespace, or any byte
// that cannot be part of it.
func writeTail(out *strings.Builder, s string, i int, escaped bool) int {
	for i < len(s) {
		c := s[i]
		switch {
		case c == '/':
			out.WriteByte('/')
			i++
		case c == '\\' && escaped:
			if i+1 < len(s) && s[i+1] == '\\' {
				out.WriteByte('/')
				i += 2
				continue
			}
			return i
		case c == '\\':
			out.WriteByte('/')
			i++
		case isNameByte(c) && c != ':':
			out.WriteByte(c)
			i++
		default:
			return i
		}
	}
	return i
}

// firstDifference describes the first line where a and b differ.
func firstDifference(a, b []byte) string {
	linesA := strings.SplitAfter(string(a), "\n")
	linesB := strings.SplitAfter(string(b), "\n")
	for n := 0; n < len(linesA) || n < len(linesB); n++ {
		var la, lb string
		if n < len(linesA) {
			la = linesA[n]
		}
		if n < len(linesB) {
			lb = linesB[n]
		}
		if la == lb {
			continue
		}
		col := 0
		for col < len(la) && col < len(lb) && la[col] == lb[col] {
			col++
		}
		return fmt.Sprintf("first difference at line %d: %q vs %q", n+1, excerpt(la, col), excerpt(lb, col))
	}
	return "contents differ"
}

// excerpt returns up to 60 bytes of line around col.
func excerpt(line string, col int) string {
	start := max(col-30, 0)
	end := min(col+30, len(line))
	out := line[start:end]
	if start > 0 {
		out = "…" + out
	}
	if end < len(line) {
		out += "…"
	}
	return out
}
