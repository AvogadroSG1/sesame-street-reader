package measure

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

// Options says where a measurement runs and how it reports.
type Options struct {
	// Env supplies the variables and the base directory for relative paths. The
	// zero value is the process environment.
	Env hostenv.Env
	// PackagedRoot is the directory a packaged build keeps its Sidecar in.
	PackagedRoot string
	// Warn receives the warning printed when the Sidecar does not stop cleanly.
	// Nil discards it.
	Warn io.Writer
	// Connect replaces the real Sidecar connection. Tests set it.
	Connect func(context.Context, sidecar.Config) (syntaxsidecar.Client, error)
	// Reuse, when set, queues this measurement for the Sidecar and keeps a
	// healthy private child between measurements. The CLI leaves it nil.
	Reuse *syntaxsidecar.Reuse
	// Ceiling, when set, is the absolute folder a Folder Grant governs. The
	// settings searches read only inside it, never look above it and report in
	// the Result when it alone ended a search. Empty means no limit, as in the
	// CLI.
	Ceiling string
	// Bound, when set, is the already-open granted folder. It takes precedence
	// over Ceiling, so the settings searches read the folder that was validated
	// and never reopen it by name. The caller closes it.
	Bound *grants.Bound
}

// Input is one document. Path locates the Vocabulary Sets and Preferences that
// apply to it; Source is its text. Measure never reads the file or any stream.
//
// Inline text has no file. Dir then names the folder whose project settings
// apply, as if the text were a file in it. With neither Path nor Dir, no project
// settings apply: only User Preferences and the user's Vocabulary Sets do.
type Input struct {
	Path   string
	Source []byte
	Dir    string
}

// Shortened says which settings searches the Ceiling alone ended early. The CLI
// may have searched farther.
type Shortened struct {
	Preferences bool
	Vocabulary  bool
}

// settingsDir is the folder whose project settings apply, or "" for none.
func (in Input) settingsDir() string {
	if in.Dir != "" {
		return in.Dir
	}
	if in.Path != "" {
		return filepath.Dir(in.Path)
	}
	return ""
}

// label names the document in an error message.
func (in Input) label() string {
	switch {
	case in.Path != "":
		return in.Path
	case in.Dir != "":
		return "text in " + in.Dir
	}
	return "text"
}

// Result is a measured document with the settings in effect for it.
type Result struct {
	Report      cogload.Report
	Sets        []vocabulary.Set
	Preferences preferences.PreferencesPayload
	// PreferencesErr is why the Preferences are empty when they could not be
	// loaded. A bad Preferences file never stops a measurement.
	PreferencesErr error
	// Shortened says which searches the Ceiling ended.
	Shortened Shortened
}

// Measure analyzes in.Source with the Vocabulary Sets and Preferences that apply
// to in.Path. A failure to load the Vocabulary Sets or to analyze the document
// is an error; the Result then still carries the Preferences outcome. A failure
// to load Preferences is reported in the Result and never stops the measurement.
func Measure(ctx context.Context, opts Options, in Input) (Result, error) {
	bound := opts.Bound
	if bound == nil && opts.Ceiling != "" {
		var err error
		if bound, err = grants.OpenBound(opts.Ceiling); err != nil {
			return Result{}, fmt.Errorf("open the granted folder: %w", err)
		}
		defer bound.Close()
	}
	var result Result
	vocab, shortened, err := loadVocabularyIn(opts.Env, bound, in)
	if err != nil {
		return Result{}, err
	}
	result.Shortened.Vocabulary = shortened
	result.Preferences, result.Shortened.Preferences, result.PreferencesErr = loadPreferences(opts.Env, bound, in)
	if result.PreferencesErr != nil {
		result.Preferences = preferences.PreferencesPayload{}
		result.Shortened.Preferences = false
	}
	syntax, stopSyntax := syntaxsidecar.Start(ctx, syntaxsidecar.Options{
		Env:          opts.Env,
		PackagedRoot: opts.PackagedRoot,
		Warn:         opts.Warn,
		Connect:      opts.Connect,
		Reuse:        opts.Reuse,
	})
	defer stopSyntax()
	result.Report, err = cogload.New(cogload.WithVocabulary(vocab), syntax).Analyze(ctx, in.Source)
	if err != nil {
		// The Preferences still come back, so a caller can report them.
		return Result{Preferences: result.Preferences, PreferencesErr: result.PreferencesErr}, fmt.Errorf("%s: %w", in.label(), err)
	}
	result.Sets = vocab.Sets()
	return result, nil
}

// LoadVocabularyFor loads the Vocabulary Sets that apply to documents in dir:
// the built-in starter sets, then the user's sets, then the repo sets found from
// dir upward. Later layers take precedence, so repo sets can override user sets
// of the same name.
func LoadVocabularyFor(env hostenv.Env, dir string) (*vocabulary.Vocabulary, error) {
	repo, err := vocabulary.RepoLayerIn(env, dir)
	if err != nil {
		return nil, err
	}
	return loadVocabularyLayers(env, repo)
}

// LoadVocabularyBounded is LoadVocabularyFor inside a granted folder. dir is
// absolute and lies inside bound. The repo search never looks above the folder
// and reads only through it. shortened is true when the folder alone ended the
// search, so the CLI might have searched farther.
func LoadVocabularyBounded(env hostenv.Env, bound *grants.Bound, dir string) (*vocabulary.Vocabulary, bool, error) {
	return loadVocabularyIn(env, bound, Input{Dir: dir})
}

// loadPreferences loads the Preferences that apply to in. It reads the project
// layers only when the input names a place for them.
func loadPreferences(env hostenv.Env, bound *grants.Bound, in Input) (preferences.PreferencesPayload, bool, error) {
	dir := in.settingsDir()
	switch {
	case dir == "":
		payload, err := preferences.LoadUserIn(env)
		return payload, false, err
	case bound != nil:
		return preferences.LoadForPathBounded(env, bound, dir)
	case in.Dir == "":
		payload, err := preferences.LoadForPathIn(env, in.Path)
		return payload, false, err
	}
	payload, err := preferences.LoadForPathIn(env, in.Dir)
	return payload, false, err
}

// loadVocabularyIn loads the Vocabulary Sets that apply to in.
func loadVocabularyIn(env hostenv.Env, bound *grants.Bound, in Input) (*vocabulary.Vocabulary, bool, error) {
	dir := in.settingsDir()
	if bound == nil {
		if dir == "" {
			vocab, err := loadVocabularyLayers(env, vocabulary.Layer{})
			return vocab, false, err
		}
		vocab, err := LoadVocabularyFor(env, dir)
		return vocab, false, err
	}
	var repo vocabulary.Layer
	var shortened bool
	if dir != "" {
		var err error
		if repo, shortened, err = vocabulary.RepoLayerBounded(bound, dir); err != nil {
			return nil, false, err
		}
	}
	vocab, err := loadVocabularyLayers(env, repo)
	return vocab, shortened, err
}

func loadVocabularyLayers(env hostenv.Env, repo vocabulary.Layer) (*vocabulary.Vocabulary, error) {
	user, err := vocabulary.UserLayerIn(env)
	if err != nil {
		return nil, err
	}
	return vocabulary.Load(vocabulary.BuiltinLayer(), user, repo)
}
