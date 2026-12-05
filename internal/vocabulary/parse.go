package vocabulary

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// setExtension is the file extension of a Vocabulary Set.
const setExtension = ".toml"

// setFile is the shape of one Vocabulary Set file. Every key is optional.
type setFile struct {
	Mode         string              `toml:"mode"`
	Immutable    []string            `toml:"immutable"`
	Identifiers  []string            `toml:"identifiers"`
	Canonical    map[string][]string `toml:"canonical"`
	Entities     map[string][]string `toml:"entities"`
	EntityIgnore []string            `toml:"entity_ignore"`
}

// readLayer loads every *.toml file directly under the layer's root, sorted by
// file name. A missing directory holds no sets. An entry that is not a regular
// file once symbolic links are followed is skipped, so a directory named
// "x.toml" or a dangling link is not a set.
func readLayer(layer Layer) ([]Set, error) {
	entries, err := fs.ReadDir(layer.FS, layer.Root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read vocabulary directory %s: %w", layer.Display, err)
	}
	var sets []Set
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, setExtension) {
			continue
		}
		file := path.Join(layer.Root, name)
		info, err := fs.Stat(layer.FS, file)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read vocabulary set %s: %w", displayPath(layer, name), err)
		}
		if !info.Mode().IsRegular() {
			continue
		}
		set, err := readSet(layer, file, name)
		if err != nil {
			return nil, err
		}
		sets = append(sets, set)
	}
	return sets, nil
}

// displayPath names a set file for listings and error messages.
func displayPath(layer Layer, name string) string {
	return joinDisplay(layer, name, filepath.Join)
}

// joinDisplay joins a layer's display path and a set file name. A built-in
// layer is a virtual embedded path, so it always joins with a forward slash
// on every OS. A layer on disk joins with nativeJoin, which keeps the
// OS-native separator. Tests pass a stand-in to check Windows on any OS.
func joinDisplay(layer Layer, name string, nativeJoin func(...string) string) string {
	if layer.Source == SourceBuiltin {
		return path.Join(layer.Display, name)
	}
	return nativeJoin(layer.Display, name)
}

// readSet parses one Vocabulary Set file. The file is read from the layer's
// FS, and an error names it by its display path.
func readSet(layer Layer, file, name string) (Set, error) {
	display := displayPath(layer, name)
	data, err := fs.ReadFile(layer.FS, file)
	if err != nil {
		return Set{}, fmt.Errorf("read vocabulary set %s: %w", display, err)
	}
	text := string(data)
	var raw map[string]any
	meta, err := toml.Decode(text, &raw)
	if err != nil {
		return Set{}, fmt.Errorf("vocabulary set %s: %w", display, err)
	}
	keys := meta.Keys()
	seenRoots := make(map[string]string, len(raw))
	for _, key := range keys {
		root := key[0]
		lower, ok := asciiLowerSchemaKey(root)
		if !ok {
			return Set{}, fmt.Errorf("vocabulary set %s: unknown top-level key %q", display, root)
		}
		if prev, dup := seenRoots[lower]; dup && prev != root {
			return Set{}, fmt.Errorf("vocabulary set %s: duplicate top-level key %q (conflicts with %q)", display, root, prev)
		}
		seenRoots[lower] = root
		if lower == "entities" {
			if _, isTable := raw[root].(map[string]any); !isTable {
				return Set{}, fmt.Errorf("vocabulary set %s: entities must be a table", display)
			}
		}
	}
	var doc setFile
	docMeta, err := toml.Decode(text, &doc)
	if err != nil {
		return Set{}, fmt.Errorf("vocabulary set %s: %w", display, err)
	}
	if undecoded := docMeta.Undecoded(); len(undecoded) > 0 {
		return Set{}, fmt.Errorf("vocabulary set %s: unknown key %q", display, undecoded[0].String())
	}
	setName := strings.TrimSuffix(name, setExtension)
	if setName == "" {
		return Set{}, fmt.Errorf("vocabulary set %s: the file name is empty", display)
	}
	mode, err := parseMode(doc.Mode)
	if err != nil {
		return Set{}, fmt.Errorf("vocabulary set %s: %w", display, err)
	}
	set := Set{
		Name:         setName,
		Source:       layer.Source,
		Path:         display,
		Mode:         mode,
		Immutable:    doc.Immutable,
		Identifiers:  doc.Identifiers,
		EntityIgnore: doc.EntityIgnore,
	}
	if err := checkTerms(display, "immutable", set.Immutable); err != nil {
		return Set{}, err
	}
	if err := checkTerms(display, "identifiers", set.Identifiers); err != nil {
		return Set{}, err
	}
	if err := checkTerms(display, "entity_ignore", set.EntityIgnore); err != nil {
		return Set{}, err
	}
	for term, variants := range doc.Canonical {
		if err := checkTerms(display, "canonical", append([]string{term}, variants...)); err != nil {
			return Set{}, err
		}
		set.Canonical = append(set.Canonical, Canonical{Term: term, Variants: variants})
	}
	slices.SortFunc(set.Canonical, func(a, b Canonical) int {
		return strings.Compare(a.Term, b.Term)
	})
	for _, key := range keys {
		if len(key) != 2 || !strings.EqualFold(key[0], "entities") {
			continue
		}
		entityName := key[1]
		aliases := doc.Entities[entityName]
		if err := checkTerms(display, "entities", append([]string{entityName}, aliases...)); err != nil {
			return Set{}, err
		}
		set.Entities = append(set.Entities, Entity{Name: entityName, Aliases: aliases})
	}
	return set, nil
}

// asciiLowerSchemaKey checks that root is an unambiguous ASCII case variant of
// one of the six Vocabulary Set top-level keys, preventing Unicode case-fold
// lookalikes from bypassing validation.
func asciiLowerSchemaKey(root string) (string, bool) {
	for i := range len(root) {
		if root[i] >= 0x80 {
			return "", false
		}
	}
	lower := strings.ToLower(root)
	switch lower {
	case "mode", "immutable", "identifiers", "canonical", "entities", "entity_ignore":
		return lower, true
	default:
		return "", false
	}
}

// parseMode reads the mode key. An absent mode is append.
func parseMode(value string) (Mode, error) {
	switch Mode(value) {
	case "", ModeAppend:
		return ModeAppend, nil
	case ModeOverride:
		return ModeOverride, nil
	}
	return "", fmt.Errorf("mode %q is not %q or %q", value, ModeAppend, ModeOverride)
}

// checkTerms rejects a term that is blank, since it would match nothing.
func checkTerms(display, key string, terms []string) error {
	for _, term := range terms {
		if len(strings.Fields(term)) == 0 {
			return fmt.Errorf("vocabulary set %s: %s holds an empty term", display, key)
		}
	}
	return nil
}
