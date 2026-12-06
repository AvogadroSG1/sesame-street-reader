package cmd

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

// engineeringTemplate and orgTemplate are the templates that vocabulary init
// writes into the user config directory. Each loads as an empty Vocabulary Set.
//
//go:embed vocabulary_templates/engineering.toml
var engineeringTemplate string

//go:embed vocabulary_templates/org.toml
var orgTemplate string

var vocabularyCmd = newVocabularyCommand()

func init() {
	rootCmd.AddCommand(vocabularyCmd)
}

// newVocabularyCommand builds a fresh vocabulary command with its init and list
// subcommands. Each call owns its own flag state, so tests can run it repeatedly.
func newVocabularyCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "vocabulary",
		Short: "Set up and list Vocabulary Sets",
		Long: `Set up and list the Vocabulary Sets that the cogload command matches against.

The vocabulary init subcommand writes an engineering and an org template into
the user config directory. The vocabulary list subcommand shows the sets that
would load for the current directory.`,
	}
	command.AddCommand(newVocabularyInitCommand(), newVocabularyListCommand())
	return command
}

func newVocabularyInitCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "init",
		Short: "Write engineering and org Vocabulary Set templates",
		Long: `Write the engineering and org templates into <config dir>/sesame-street-reader/vocabulary/.

Each template is a valid, empty Vocabulary Set with comments that explain its
lists. An existing file is never overwritten: it is left as it is and a line
naming it is written to stderr. Files written are listed on stdout.`,
		Example: `  sesame-street-reader vocabulary init`,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 0 {
				return newUsageError("vocabulary init takes no arguments, got %d", len(args))
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runVocabularyInit(cmd)
		},
	}
	command.SetFlagErrorFunc(usageFlagError)
	return command
}

// vocabularyTemplate is one template file that vocabulary init writes.
type vocabularyTemplate struct {
	name string
	text string
}

var vocabularyTemplates = []vocabularyTemplate{
	{name: "engineering.toml", text: engineeringTemplate},
	{name: "org.toml", text: orgTemplate},
}

func runVocabularyInit(cmd *cobra.Command) error {
	_, span := tracer().Start(commandContext(cmd), "vocabulary.init")
	defer span.End()

	dir, err := vocabulary.UserDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}

	out := &lineWriter{out: cmd.OutOrStdout()}
	errOut := &lineWriter{out: cmd.ErrOrStderr()}
	var errs []error
	for _, template := range vocabularyTemplates {
		path := filepath.Join(dir, template.name)
		written, existing, err := writeTemplate(path, template.text)
		switch {
		case err != nil:
			errs = append(errs, err)
		case written:
			out.line("wrote " + path)
		case existing.Mode().IsRegular():
			errOut.line("kept " + path + ": the file exists and was not overwritten")
		default:
			errOut.line("kept " + path + ": a file or directory already exists at this path and was not overwritten")
		}
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	if out.err != nil || errOut.err != nil {
		return fmt.Errorf("write output: %w", errors.Join(out.err, errOut.err))
	}
	return nil
}

// writeTemplate creates path holding text. The file is created exclusively, so
// an existing entry, or one that appears after a check, is never overwritten.
// It reports whether the file was written; when it was not, existing describes
// the entry that is there, read without following symbolic links.
func writeTemplate(path, text string) (written bool, existing fs.FileInfo, err error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	// Windows reports an existing directory as EISDIR, not ErrExist, when it is opened exclusively.
	if errors.Is(err, fs.ErrExist) || errors.Is(err, syscall.EISDIR) {
		info, statErr := os.Lstat(path)
		if statErr != nil {
			return false, nil, fmt.Errorf("inspect %s: %w", path, statErr)
		}
		return false, info, nil
	}
	if err != nil {
		return false, nil, fmt.Errorf("create %s: %w", path, err)
	}
	if _, err := io.WriteString(file, text); err != nil {
		return false, nil, errors.Join(fmt.Errorf("write %s: %w", path, err), file.Close(), os.Remove(path))
	}
	if err := file.Close(); err != nil {
		return false, nil, fmt.Errorf("close %s: %w", path, err)
	}
	return true, nil, nil
}

func newVocabularyListCommand() *cobra.Command {
	var asJSON bool
	command := &cobra.Command{
		Use:   "list",
		Short: "List the Vocabulary Sets that apply to the current directory",
		Long: `List the Vocabulary Sets that would load for the current directory.

The sets are the built-in starter sets, the user's sets from <config dir>/sesame-street-reader/vocabulary/,
and the repo sets from .sesame-street-reader/vocabulary/ in the nearest directory
above the current one, up to the repo root. Table output is the default; --json
prints an array with one object per set. A conflict or a malformed set stops the
run, as it does for cogload.`,
		Example: `  sesame-street-reader vocabulary list
  sesame-street-reader vocabulary list --json`,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 0 {
				return newUsageError("vocabulary list takes no arguments, got %d", len(args))
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runVocabularyList(cmd, asJSON)
		},
	}
	command.SetFlagErrorFunc(usageFlagError)
	command.Flags().BoolVar(&asJSON, "json", false, "print JSON instead of a table")
	return command
}

func runVocabularyList(cmd *cobra.Command, asJSON bool) error {
	_, span := tracer().Start(commandContext(cmd), "vocabulary.list")
	defer span.End()

	vocab, err := loadVocabularyFor(".")
	if err != nil {
		return err
	}
	if asJSON {
		return writeVocabularyListJSON(cmd.OutOrStdout(), vocab.Sets())
	}
	return writeVocabularyListTable(cmd.OutOrStdout(), vocab.Sets())
}

// writeVocabularyListTable prints one row per Vocabulary Set: its name, layer,
// mode, the counts of each list and its path.
func writeVocabularyListTable(out io.Writer, sets []vocabulary.Set) error {
	table := textTable{
		columns: []tableColumn{
			{header: "NAME"},
			{header: "SOURCE"},
			{header: "MODE"},
			{header: "IMMUTABLE", right: true},
			{header: "CANONICAL", right: true},
			{header: "IDENTIFIERS", right: true},
			{header: "ENTITIES", right: true},
			{header: "ENTITY_IGNORE", right: true},
			{header: "PATH"},
		},
	}
	for _, set := range sets {
		table.rows = append(table.rows, []string{
			printable(set.Name),
			string(set.Source),
			string(set.Mode),
			fmt.Sprint(len(set.Immutable)),
			fmt.Sprint(len(set.Canonical)),
			fmt.Sprint(len(set.Identifiers)),
			fmt.Sprint(len(set.Entities)),
			fmt.Sprint(len(set.EntityIgnore)),
			printable(set.Path),
		})
	}
	w := &lineWriter{out: out}
	table.write(w)
	if w.err != nil {
		return fmt.Errorf("write table: %w", w.err)
	}
	return nil
}

// vocabularySetJSON is one entry of the vocabulary list --json array.
type vocabularySetJSON struct {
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

// writeVocabularyListJSON prints the Vocabulary Sets as one JSON array.
func writeVocabularyListJSON(out io.Writer, sets []vocabulary.Set) error {
	payload := make([]vocabularySetJSON, 0, len(sets))
	for _, set := range sets {
		payload = append(payload, vocabularySetJSON{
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
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	if _, err := fmt.Fprintln(out, string(encoded)); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	return nil
}

// loadVocabularyFor loads the Vocabulary Sets that apply to documents in dir: the
// built-in starter sets, then the user's sets, then the repo sets found from dir
// upward. Later layers take precedence, so repo sets can override user sets of
// the same name.
func loadVocabularyFor(dir string) (*vocabulary.Vocabulary, error) {
	user, err := vocabulary.UserLayer()
	if err != nil {
		return nil, err
	}
	repo, err := vocabulary.RepoLayer(dir)
	if err != nil {
		return nil, err
	}
	return vocabulary.Load(vocabulary.BuiltinLayer(), user, repo)
}
