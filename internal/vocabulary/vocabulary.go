// Package vocabulary loads Vocabulary Sets: the Immutable Terms, Canonical
// Preferred Terms, Identifiers, and Entities that the Cognitive Load Reading and
// Writing Metrics match against. Sets come from ordered layers, are merged by
// name and are checked for conflicts before any document is measured.
package vocabulary

import (
	"io/fs"
	"os"
	"slices"
	"strings"

	"golang.org/x/text/cases"
)

// Source names the layer a Set was loaded from.
type Source string

const (
	// SourceUser is a set from the user's config directory.
	SourceUser Source = "user"
	// SourceRepo is a set from the .sesame-street-reader/vocabulary directory of
	// the nearest ancestor of a document.
	SourceRepo Source = "repo"
	// SourceBuiltin is a set that ships with the tool.
	SourceBuiltin Source = "built-in"
)

// Mode says how a Set combines with a Set of the same name from a lower layer.
type Mode string

const (
	// ModeAppend keeps a lower-layer Set of the same name alongside this one.
	ModeAppend Mode = "append"
	// ModeOverride drops the lower-layer Sets of the same name.
	ModeOverride Mode = "override"
)

// Layer is one place that holds Vocabulary Sets as *.toml files. Load takes
// layers lowest precedence first. A Layer with a nil FS holds no sets, so a
// layer that was not found can be passed as it is.
type Layer struct {
	// Source names the layer in each Set and in listings.
	Source Source
	// FS holds the set files: os.DirFS for a directory on disk, or an embedded
	// file system for a built-in layer.
	FS fs.FS
	// Root is the directory within FS that holds the *.toml files. It is "." for
	// the whole of FS.
	Root string
	// Display is the path shown for the layer in error messages and listings:
	// the directory on disk, or a name for a built-in layer.
	Display string
}

// DirLayer returns a layer of the *.toml files directly in dir.
func DirLayer(source Source, dir string) Layer {
	return Layer{Source: source, FS: os.DirFS(dir), Root: ".", Display: dir}
}

// Set is one loaded Vocabulary Set. Its terms are kept as written.
type Set struct {
	// Name is the file name without ".toml".
	Name string
	// Source is the layer the Set was loaded from.
	Source Source
	// Path is the file the Set was read from.
	Path string
	// Mode is how the Set combines with a lower-layer Set of the same name.
	Mode Mode
	// Immutable lists the Immutable Terms in file order.
	Immutable []string
	// Identifiers lists the Identifiers in file order.
	Identifiers []string
	// Canonical lists the Canonical Preferred Terms sorted by name.
	Canonical []Canonical
	// Entities lists the canonical Entity names and aliases in file order.
	Entities []Entity
	// EntityIgnore lists phrases that suppress Entity matches, in file order.
	EntityIgnore []string
}

// Canonical is one Canonical Preferred Term and the variants that stand for it.
type Canonical struct {
	Term     string
	Variants []string
}

// Entity is one named Entity and the aliases that stand for it.
type Entity struct {
	Name    string
	Aliases []string
}

// Spelling is one way of writing a term, split into its whitespace-separated
// words, ready for matching.
type Spelling struct {
	// Words are the words of the term. For Immutable Terms, Canonical Preferred
	// Terms, and Entities they are folded by Fold. For Identifiers they are exact.
	Words []string
	// Canonical is the folded Canonical Preferred Term or declared Entity name
	// that a spelling stands for. It is "" for Immutable Terms and Identifiers.
	Canonical string
}

// Vocabulary is the merged, conflict-free set of Vocabulary Sets that a run
// matches against. The zero value and a nil *Vocabulary hold no terms.
type Vocabulary struct {
	sets          []Set
	identifiers   []Spelling
	canonicals    []Spelling
	immutables    []Spelling
	entities      []Spelling
	entityIgnores []Spelling
}

// Load reads the Vocabulary Sets of each layer, lowest precedence first, and
// merges them. A set in a later layer with the same name as one already loaded
// is appended beside it, unless its mode is override, which drops the earlier
// sets of that name. Load returns an error naming the file for a malformed
// set, and naming both files for a conflict between sets.
func Load(layers ...Layer) (*Vocabulary, error) {
	var sets []Set
	for _, layer := range layers {
		if layer.FS == nil {
			continue
		}
		loaded, err := readLayer(layer)
		if err != nil {
			return nil, err
		}
		for _, set := range loaded {
			if set.Mode == ModeOverride {
				sets = slices.DeleteFunc(sets, func(earlier Set) bool {
					return earlier.Name == set.Name
				})
			}
			sets = append(sets, set)
		}
	}
	if err := checkConflicts(sets); err != nil {
		return nil, err
	}
	return build(sets), nil
}

// build compiles the merged sets into the spellings that matching reads.
func build(sets []Set) *Vocabulary {
	v := &Vocabulary{sets: sets}
	entityNames := make(map[string]string)
	entitySpellings := make(map[string]struct{})
	for _, set := range sets {
		for _, identifier := range set.Identifiers {
			v.identifiers = append(v.identifiers, Spelling{Words: strings.Fields(identifier)})
		}
		for _, term := range set.Immutable {
			v.immutables = append(v.immutables, spelling(term, ""))
		}
		for _, entry := range set.Canonical {
			canonical := Key(entry.Term)
			v.canonicals = append(v.canonicals, spelling(entry.Term, canonical))
			for _, variant := range entry.Variants {
				v.canonicals = append(v.canonicals, spelling(variant, canonical))
			}
		}
		for _, entity := range set.Entities {
			key := Key(entity.Name)
			canonical, exists := entityNames[key]
			if !exists {
				canonical = entity.Name
				entityNames[key] = canonical
			}
			addEntitySpelling := func(term string) {
				spellingKey := Key(term)
				if _, exists := entitySpellings[spellingKey]; exists {
					return
				}
				entitySpellings[spellingKey] = struct{}{}
				v.entities = append(v.entities, spelling(term, canonical))
			}
			addEntitySpelling(entity.Name)
			for _, alias := range entity.Aliases {
				addEntitySpelling(alias)
			}
		}
		for _, ignored := range set.EntityIgnore {
			v.entityIgnores = append(v.entityIgnores, spelling(ignored, ""))
		}
	}
	longestFirst := func(a, b Spelling) int {
		return len(b.Words) - len(a.Words)
	}
	slices.SortStableFunc(v.entities, longestFirst)
	slices.SortStableFunc(v.entityIgnores, longestFirst)
	return v
}

func spelling(term, canonical string) Spelling {
	return Spelling{Words: strings.Fields(Fold(term)), Canonical: canonical}
}

// Sets returns the Sets in effect, in layer order. It is empty for a nil
// Vocabulary.
func (v *Vocabulary) Sets() []Set {
	if v == nil {
		return nil
	}
	return slices.Clone(v.sets)
}

// Identifiers returns the Identifier spellings, matched exactly.
func (v *Vocabulary) Identifiers() []Spelling {
	if v == nil {
		return nil
	}
	return v.identifiers
}

// Canonicals returns the spellings of every Canonical Preferred Term and its
// variants. Each carries the folded canonical term it stands for.
func (v *Vocabulary) Canonicals() []Spelling {
	if v == nil {
		return nil
	}
	return v.canonicals
}

// Immutables returns the Immutable Term spellings.
func (v *Vocabulary) Immutables() []Spelling {
	if v == nil {
		return nil
	}
	return v.immutables
}

// Entities returns Entity names and aliases, deduplicated by folded spelling.
// Each spelling carries the first declared canonical Entity name with its
// declared casing. Spellings are ordered longest-first for whole-word matching.
func (v *Vocabulary) Entities() []Spelling {
	if v == nil {
		return nil
	}
	return v.entities
}

// EntityIgnores returns the folded whole-word spellings that suppress Entity
// matches. Spellings are ordered longest-first.
func (v *Vocabulary) EntityIgnores() []Spelling {
	if v == nil {
		return nil
	}
	return v.entityIgnores
}

// Fold returns s in the form in which terms are compared: full Unicode case
// folded, with the typographic apostrophe read as "'". Lowercase ASCII strings
// are returned directly without allocating.
func Fold(s string) string {
	hasUpper := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x80 {
			return cases.Fold().String(strings.ReplaceAll(s, "’", "'"))
		}
		if c >= 'A' && c <= 'Z' {
			hasUpper = true
		}
	}
	if !hasUpper {
		return s
	}
	buf := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		buf[i] = c
	}
	return string(buf)
}

// Key returns the folded form of a term with its words joined by single
// spaces. Two terms with the same Key are the same term for conflict checks.
func Key(term string) string {
	return strings.Join(strings.Fields(Fold(term)), " ")
}
