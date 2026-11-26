package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/metric"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
)

// cogloadDocumentsCounter counts documents measured by the cogload command.
const cogloadDocumentsCounter = "cogload.documents.analyzed"

// cogloadOptions holds the flag values for one cogload invocation.
type cogloadOptions struct {
	asJSON bool
}

var cogloadCmd = newCogloadCommand()

func init() {
	rootCmd.AddCommand(cogloadCmd)
}

// newCogloadCommand builds a fresh cogload command. Each call owns its own flag
// state, so tests can run it repeatedly without leaking flags between runs.
func newCogloadCommand() *cobra.Command {
	opts := &cogloadOptions{}
	command := &cobra.Command{
		Use:   "cogload <file>",
		Short: "Measure the cognitive load of Markdown prose",
		Long: `Measure the cognitive load of a Markdown file.

Finds the Prose Blocks (paragraphs and list items) and the Sections (the prose
under each heading) and counts their Words. Front matter, headings, code,
tables and HTML are not measured. Table output is the default; --json prints
one object with the document, every Section and every Prose Block.`,
		Example: `  sesame-street-reader cogload docs/guide.md
  sesame-street-reader cogload --json docs/guide.md`,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 {
				return newUsageError("cogload takes exactly one file, got %d", len(args))
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCogload(cmd, opts, args[0])
		},
	}
	command.SetFlagErrorFunc(usageFlagError)
	command.Flags().BoolVar(&opts.asJSON, "json", false, "print JSON instead of a table")
	return command
}

func runCogload(cmd *cobra.Command, opts *cogloadOptions, file string) error {
	ctx, span := tracer().Start(commandContext(cmd), "cogload.analyze")
	defer span.End()

	source, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	report, err := cogload.Analyze(source)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if err := recordAnalyzedDocument(ctx); err != nil {
		return err
	}

	if opts.asJSON {
		return writeCogloadJSON(cmd.OutOrStdout(), report)
	}
	return writeCogloadTable(cmd.OutOrStdout(), report)
}

// recordAnalyzedDocument increments the analyzed-documents counter from the shared meter.
func recordAnalyzedDocument(ctx context.Context) error {
	counter, err := meter().Int64Counter(
		cogloadDocumentsCounter,
		metric.WithDescription("Documents measured by the cogload command."),
		metric.WithUnit("{document}"),
	)
	if err != nil {
		return fmt.Errorf("create %s counter: %w", cogloadDocumentsCounter, err)
	}
	counter.Add(ctx, 1)
	return nil
}

// writeCogloadTable prints the document counts, then one row per Section.
func writeCogloadTable(out io.Writer, report cogload.Report) error {
	w := &lineWriter{out: out}
	w.line(fmt.Sprintf("Document words: %d, sentences: %d", report.Words, report.Sentences))
	w.line("")
	w.line(fmt.Sprintf("%4s  %5s  %9s  %s", "LINE", "WORDS", "SENTENCES", "SECTION"))
	for _, section := range report.Sections {
		title := section.Title
		if title == "" {
			title = "(untitled)"
		}
		w.line(fmt.Sprintf("%4d  %5d  %9d  %s", section.Line, section.Words, section.Sentences, title))
	}
	if w.err != nil {
		return fmt.Errorf("write table: %w", w.err)
	}
	return nil
}

// cogloadJSON is the --json object: the document, every Section and every Prose Block.
type cogloadJSON struct {
	Document cogloadDocumentJSON  `json:"document"`
	Sections []cogloadSectionJSON `json:"sections"`
	Blocks   []cogloadBlockJSON   `json:"blocks"`
}

type cogloadDocumentJSON struct {
	Words     int `json:"words"`
	Sentences int `json:"sentences"`
}

type cogloadSectionJSON struct {
	Title     string `json:"title"`
	Line      int    `json:"line"`
	Sentences int    `json:"sentences"`
	Words     int    `json:"words"`
}

type cogloadBlockJSON struct {
	Line    int    `json:"line"`
	Kind    string `json:"kind"`
	Section int    `json:"section"`
	Words   int    `json:"words"`
}

// writeCogloadJSON prints the report as one JSON object. Empty lists print as
// [] rather than null.
func writeCogloadJSON(out io.Writer, report cogload.Report) error {
	payload := cogloadJSON{
		Document: cogloadDocumentJSON{Words: report.Words, Sentences: report.Sentences},
		Sections: make([]cogloadSectionJSON, 0, len(report.Sections)),
		Blocks:   make([]cogloadBlockJSON, 0, len(report.Blocks)),
	}
	for _, section := range report.Sections {
		payload.Sections = append(payload.Sections, cogloadSectionJSON{
			Title:     section.Title,
			Line:      section.Line,
			Sentences: section.Sentences,
			Words:     section.Words,
		})
	}
	for _, block := range report.Blocks {
		payload.Blocks = append(payload.Blocks, cogloadBlockJSON{
			Line:    block.Line,
			Kind:    string(block.Kind),
			Section: block.Section,
			Words:   block.Words,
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
