// Package settings builds the values `preferences list` and `vocabulary list`
// print: the effective Target Values and the active Vocabulary Sets. Every
// function takes its environment and writer as arguments and touches no
// process state.
package settings

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

// TargetValues returns the effective Target Values for path, or only the user's
// when userOnly is set. A relative path resolves against the directory of env.
func TargetValues(env hostenv.Env, path string, userOnly bool) (preferences.PreferencesPayload, error) {
	if userOnly {
		return preferences.LoadUserIn(env)
	}
	return preferences.LoadForPathIn(env, path)
}

// TargetValuesBounded is TargetValues inside a granted folder. path is absolute
// and lies inside bound. The search never looks above the folder and reads only
// through it. shortened is true when the folder alone ended the search, so the
// CLI might have found more.
func TargetValuesBounded(env hostenv.Env, bound *grants.Bound, path string) (payload preferences.PreferencesPayload, shortened bool, err error) {
	return preferences.LoadForPathBounded(env, bound, path)
}

// WriteTargetValuesJSON writes payload as the indented JSON `preferences list
// --json` prints.
func WriteTargetValuesJSON(out io.Writer, payload preferences.PreferencesPayload) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(payload); err != nil {
		return fmt.Errorf("write preferences JSON: %w", err)
	}
	return nil
}

// VocabularySet is one entry of the `vocabulary list --json` array.
type VocabularySet struct {
	Name         string `json:"name"`
	Source       string `json:"source"`
	Mode         string `json:"mode"`
	Immutable    int    `json:"immutable"`
	Canonical    int    `json:"canonical"`
	Identifiers  int    `json:"identifiers"`
	Entities     int    `json:"entities"`
	EntityIgnore int    `json:"entity_ignore"`
	Path         string `json:"path"`
}

// VocabularySets returns the Vocabulary Sets in effect for documents in dir. A
// relative dir resolves against the directory of env.
func VocabularySets(env hostenv.Env, dir string) ([]VocabularySet, error) {
	vocab, err := measure.LoadVocabularyFor(env, dir)
	if err != nil {
		return nil, err
	}
	return Summarize(vocab.Sets()), nil
}

// VocabularySetsBounded is VocabularySets inside a granted folder. dir is
// absolute and lies inside bound. shortened is true when the folder alone ended
// the repo search.
func VocabularySetsBounded(env hostenv.Env, bound *grants.Bound, dir string) (sets []VocabularySet, shortened bool, err error) {
	vocab, shortened, err := measure.LoadVocabularyBounded(env, bound, dir)
	if err != nil {
		return nil, false, err
	}
	return Summarize(vocab.Sets()), shortened, nil
}

// Summarize lists each set with the size of its lists.
func Summarize(sets []vocabulary.Set) []VocabularySet {
	out := make([]VocabularySet, 0, len(sets))
	for _, set := range sets {
		out = append(out, VocabularySet{
			Name:         set.Name,
			Source:       string(set.Source),
			Mode:         string(set.Mode),
			Immutable:    len(set.Immutable),
			Canonical:    len(set.Canonical),
			Identifiers:  len(set.Identifiers),
			Entities:     len(set.Entities),
			EntityIgnore: len(set.EntityIgnore),
			Path:         set.Path,
		})
	}
	return out
}

// WriteVocabularySetsJSON writes sets as the indented JSON array `vocabulary
// list --json` prints. No sets encode as [].
func WriteVocabularySetsJSON(out io.Writer, sets []VocabularySet) error {
	if sets == nil {
		sets = []VocabularySet{}
	}
	encoded, err := json.MarshalIndent(sets, "", "  ")
	if err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	if _, err := fmt.Fprintln(out, string(encoded)); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	return nil
}
