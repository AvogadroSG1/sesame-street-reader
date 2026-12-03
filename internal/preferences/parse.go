package preferences

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

// ParseFile validates a TOML file and returns its configured leaves, keyed by
// canonical dotted name. Integer leaves retain their int64 representation.
func ParseFile(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read preferences %s: %w", path, err)
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("preferences %s: invalid UTF-8", path)
	}
	var doc map[string]any
	meta, err := toml.Decode(string(data), &doc)
	if err != nil {
		return nil, fmt.Errorf("parse preferences %s: %w", path, err)
	}
	if err := validateMetadata(meta); err != nil {
		return nil, fmt.Errorf("preferences %s: %w", path, err)
	}
	if err := validateTableDeclarations(string(data)); err != nil {
		return nil, fmt.Errorf("preferences %s: %w", path, err)
	}
	result := make(map[string]any)
	for _, key := range sortedKeys(doc) {
		if key != "targets" {
			return nil, fmt.Errorf("preferences %s: unknown key %q", path, key)
		}
		table, ok := doc[key].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("preferences %s: targets must be a table", path)
		}
		if err := parseTargets(table, "", result); err != nil {
			return nil, fmt.Errorf("preferences %s: %w", path, err)
		}
	}
	return result, nil
}

// validateMetadata checks the declared TOML types independently of the
// decoded map, which can retain implicit tables after a scalar redefinition.
func validateMetadata(meta toml.MetaData) error {
	for _, key := range meta.Keys() {
		kind := meta.Type(key...)
		if len(key) == 0 || key[0] != "targets" {
			return fmt.Errorf("unknown key %q", key)
		}
		if len(key) == 1 {
			if kind != "Hash" {
				return fmt.Errorf("targets must be a table")
			}
			continue
		}
		if len(key) == 2 && IsComposite(key[1]) {
			if kind != "Hash" {
				return fmt.Errorf("%s must be a table", key[1])
			}
			continue
		}
		if len(key) > 3 || (len(key) == 3 && !IsComposite(key[1])) {
			return fmt.Errorf("unknown target %q", key)
		}
		name := strings.Join(key[1:], ".")
		metric, ok := Lookup(name)
		if !ok || (len(key) == 2 && strings.Contains(key[1], ".")) {
			return fmt.Errorf("unknown target %q", name)
		}
		if kind != "Integer" && (metric.Integer || kind != "Float") {
			return fmt.Errorf("%s has invalid TOML type %s", name, kind)
		}
	}
	return nil
}

// validateTableDeclarations enforces TOML table declaration rules that
// BurntSushi/toml skips: a table created by dotted keys cannot be reopened as
// an explicit header, and a header-declared table cannot be extended via a
// dotted key from an outer scope. By the time this runs, validateMetadata has
// already verified that the document contains only tables and numeric leaves.
func validateTableDeclarations(src string) error {
	headerTables := make(map[string]bool)
	dottedTables := make(map[string]bool)
	var currentHeader []string

	for _, rawLine := range strings.Split(src, "\n") {
		line := strings.TrimSpace(stripTOMLComment(rawLine))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			header := splitTOMLKeyPath(strings.TrimSpace(line[1 : len(line)-1]))
			name := strings.Join(header, ".")
			if dottedTables[name] {
				return fmt.Errorf("table %q was already defined by a dotted key", name)
			}
			headerTables[name] = true
			currentHeader = header
			continue
		}
		lhs, _, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		parts := splitTOMLKeyPath(strings.TrimSpace(lhs))
		full := make([]string, 0, len(currentHeader)+len(parts))
		full = append(full, currentHeader...)
		full = append(full, parts...)
		for i := len(currentHeader) + 1; i < len(full); i++ {
			prefix := strings.Join(full[:i], ".")
			if headerTables[prefix] {
				return fmt.Errorf("table %q was already declared by a header", prefix)
			}
			dottedTables[prefix] = true
		}
	}
	return nil
}

func stripTOMLComment(line string) string {
	var quote byte
	escaped := false
	for i := range len(line) {
		ch := line[i]
		if quote != 0 {
			if quote == '"' && ch == '\\' && !escaped {
				escaped = true
				continue
			}
			if ch == quote && !escaped {
				quote = 0
			}
			escaped = false
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if ch == '#' {
			return line[:i]
		}
	}
	return line
}

func splitTOMLKeyPath(expr string) []string {
	var parts []string
	var current strings.Builder
	var quote byte
	escaped := false
	for i := range len(expr) {
		ch := expr[i]
		if quote != 0 {
			if quote == '"' && ch == '\\' && !escaped {
				escaped = true
				continue
			}
			if ch == quote && !escaped {
				quote = 0
				continue
			}
			escaped = false
			current.WriteByte(ch)
			continue
		}
		switch ch {
		case '"', '\'':
			quote = ch
		case '.':
			parts = append(parts, strings.TrimSpace(current.String()))
			current.Reset()
		default:
			current.WriteByte(ch)
		}
	}
	if part := strings.TrimSpace(current.String()); part != "" {
		parts = append(parts, part)
	}
	return parts
}

func parseTargets(table map[string]any, parent string, result map[string]any) error {
	for _, key := range sortedKeys(table) {
		name := key
		if parent != "" {
			name = parent + "." + key
		}
		if strings.Contains(key, ".") {
			return fmt.Errorf("unknown target %q", name)
		}
		value := table[key]
		if parent == "" && IsComposite(name) {
			child, ok := value.(map[string]any)
			if !ok {
				return fmt.Errorf("%s must be a table", name)
			}
			if err := parseTargets(child, name, result); err != nil {
				return err
			}
			continue
		}
		metric, ok := Lookup(name)
		if !ok {
			return fmt.Errorf("unknown target %q", name)
		}
		var number float64
		switch v := value.(type) {
		case int64:
			number = float64(v)
			if metric.Integer {
				result[name] = v
			}
		case float64:
			if metric.Integer {
				return fmt.Errorf("%s must be an integer", name)
			}
			number = v
		default:
			return fmt.Errorf("%s must be numeric", name)
		}
		if math.IsNaN(number) || math.IsInf(number, 0) || number < metric.Min || number > metric.Max {
			return fmt.Errorf("%s is outside its valid range", name)
		}
		if !metric.Integer {
			result[name] = number
		}
	}
	return nil
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
