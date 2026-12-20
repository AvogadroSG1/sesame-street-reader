package preferences

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	toml "github.com/pelletier/go-toml/v2"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// ParseFile validates a TOML file and returns its configured leaves, keyed by
// canonical dotted name. Integer leaves retain their int64 representation.
func ParseFile(path string) (map[string]any, error) {
	return parseFileIn(nil, path)
}

// parseFileIn is ParseFile through bound when it is not nil: the file is read
// inside the granted folder and a link that leaves it is an error.
func parseFileIn(bound *grants.Bound, path string) (map[string]any, error) {
	if bound == nil {
		data, _, err := readPreferencesFile(path, false)
		if err != nil {
			return nil, err
		}
		return parseBytes(path, data)
	}
	data, err := bound.ReadFile(path, maxPreferenceBytes)
	switch {
	case errors.Is(err, grants.ErrTooLarge):
		return nil, fmt.Errorf("preferences %s exceeds %d bytes", path, maxPreferenceBytes)
	case errors.Is(err, grants.ErrNotRegular):
		return nil, fmt.Errorf("preferences %s is not a regular file", path)
	case err != nil:
		return nil, fmt.Errorf("read preferences %s: %w", path, err)
	}
	return parseBytes(path, data)
}

func parseBytes(path string, data []byte) (map[string]any, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("preferences %s: invalid UTF-8", path)
	}
	data = bytes.TrimPrefix(data, utf8BOM)
	var doc map[string]any
	if err := toml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse preferences %s: %w", path, err)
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
