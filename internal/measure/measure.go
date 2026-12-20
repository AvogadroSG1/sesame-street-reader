package measure

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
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
}

// Input is one document. Path locates the Vocabulary Sets and Preferences that
// apply to it; Source is its text. Measure never reads the file or any stream.
type Input struct {
	Path   string
	Source []byte
}

// Result is a measured document with the settings in effect for it.
type Result struct {
	Report      cogload.Report
	Sets        []vocabulary.Set
	Preferences preferences.PreferencesPayload
	// PreferencesErr is why the Preferences are empty when they could not be
	// loaded. A bad Preferences file never stops a measurement.
	PreferencesErr error
}

// Measure analyzes in.Source with the Vocabulary Sets and Preferences that apply
// to in.Path. A failure to load the Vocabulary Sets or to analyze the document
// is an error; the Result then still carries the Preferences outcome. A failure
// to load Preferences is reported in the Result and never stops the measurement.
func Measure(ctx context.Context, opts Options, in Input) (Result, error) {
	vocab, err := loadVocabulary(opts.Env, in.Path)
	if err != nil {
		return Result{}, err
	}
	var result Result
	result.Preferences, result.PreferencesErr = preferences.LoadForPathIn(opts.Env, in.Path)
	if result.PreferencesErr != nil {
		result.Preferences = preferences.PreferencesPayload{}
	}
	syntax, stopSyntax := syntaxsidecar.Start(ctx, syntaxsidecar.Options{
		Env:          opts.Env,
		PackagedRoot: opts.PackagedRoot,
		Warn:         opts.Warn,
		Connect:      opts.Connect,
	})
	defer stopSyntax()
	result.Report, err = cogload.New(cogload.WithVocabulary(vocab), syntax).Analyze(ctx, in.Source)
	if err != nil {
		// The Preferences still come back, so a caller can report them.
		return Result{Preferences: result.Preferences, PreferencesErr: result.PreferencesErr}, fmt.Errorf("%s: %w", in.Path, err)
	}
	result.Sets = vocab.Sets()
	return result, nil
}

// LoadVocabularyFor loads the Vocabulary Sets that apply to documents in dir:
// the built-in starter sets, then the user's sets, then the repo sets found from
// dir upward. Later layers take precedence, so repo sets can override user sets
// of the same name.
func LoadVocabularyFor(env hostenv.Env, dir string) (*vocabulary.Vocabulary, error) {
	user, err := vocabulary.UserLayerIn(env)
	if err != nil {
		return nil, err
	}
	repo, err := vocabulary.RepoLayerIn(env, dir)
	if err != nil {
		return nil, err
	}
	return vocabulary.Load(vocabulary.BuiltinLayer(), user, repo)
}

func loadVocabulary(env hostenv.Env, file string) (*vocabulary.Vocabulary, error) {
	return LoadVocabularyFor(env, filepath.Dir(file))
}
