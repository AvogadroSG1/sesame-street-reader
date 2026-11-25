package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/metric"

	"github.com/AvogadroSG1/sesame-street-reader/internal/textstat"
)

// stdinSource is the argument that means "read standard input", as in `cat -`.
const stdinSource = "-"

// analyzedTextsCounter counts texts scored by the analyze command.
const analyzedTextsCounter = "textstat.texts.analyzed"

// analyzeOptions holds the flag values for one analyze invocation.
type analyzeOptions struct {
	asJSON    bool
	metrics   []string
	precision int
}

// analysisResult pairs a source name with its computed report.
type analysisResult struct {
	Source  string
	Report  textstat.Report
	metrics []string
}

var analyzeCmd = newAnalyzeCommand()

func init() {
	rootCmd.AddCommand(analyzeCmd)
}

// newAnalyzeCommand builds a fresh analyze command. Each call owns its own flag
// state, so tests can run it repeatedly without leaking flags between runs.
func newAnalyzeCommand() *cobra.Command {
	opts := &analyzeOptions{}
	command := &cobra.Command{
		Use:   "analyze [file...]",
		Short: "Score text with English readability metrics",
		Long: `Score text with the English readability metrics of Python textstat.

Reads each file, or standard input when no file is given or the argument is "-".
Table output is the default; --json prints an array with one object per input.`,
		Example: `  echo "The cat sat on the mat." | sesame-street-reader analyze
  sesame-street-reader analyze --json -m flesch_reading_ease,spache_readability README.md`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAnalyze(cmd, opts, args)
		},
	}
	command.SetFlagErrorFunc(usageFlagError)
	command.Flags().BoolVar(&opts.asJSON, "json", false, "print JSON instead of a table")
	command.Flags().StringSliceVarP(&opts.metrics, "metric", "m", nil,
		"comma-separated metrics to report (default: all); repeatable")
	command.Flags().IntVar(&opts.precision, "precision", 2, "decimal places for table output")
	if err := command.RegisterFlagCompletionFunc("metric", completeMetricNames); err != nil {
		panic(fmt.Sprintf("register --metric completion: %v", err))
	}
	return command
}

func completeMetricNames(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	return textstat.MetricNames, cobra.ShellCompDirectiveNoFileComp
}

func runAnalyze(cmd *cobra.Command, opts *analyzeOptions, args []string) error {
	selected, err := selectMetrics(opts.metrics)
	if err != nil {
		return err
	}
	if opts.precision < 0 {
		return newUsageError("--precision must be zero or greater, got %d", opts.precision)
	}

	ctx, span := tracer().Start(commandContext(cmd), "textstat.analyze")
	defer span.End()

	sources := args
	if len(sources) == 0 {
		sources = []string{stdinSource}
	}
	results := make([]analysisResult, 0, len(sources))
	for _, source := range sources {
		text, err := readSource(cmd.InOrStdin(), source)
		if err != nil {
			return err
		}
		results = append(results, analysisResult{
			Source:  displayName(source),
			Report:  textstat.Analyze(text),
			metrics: selected,
		})
		if err := recordAnalyzedText(ctx); err != nil {
			return err
		}
	}

	if opts.asJSON {
		return writeJSONResults(cmd.OutOrStdout(), results)
	}
	return writeTableResults(cmd.OutOrStdout(), results, opts.precision)
}

// selectMetrics validates the requested metric names. An empty request selects
// every metric, in report order.
func selectMetrics(requested []string) ([]string, error) {
	if len(requested) == 0 {
		return textstat.MetricNames, nil
	}
	var selected []string
	for _, name := range requested {
		name = strings.TrimSpace(name)
		if !slices.Contains(textstat.MetricNames, name) {
			return nil, newUsageError("unknown metric %q (valid: %s)", name, strings.Join(textstat.MetricNames, ", "))
		}
		if !slices.Contains(selected, name) {
			selected = append(selected, name)
		}
	}
	return selected, nil
}

// readSource reads one input. Standard input is read when source is "-". Text
// must be valid UTF-8, as textstat requires.
func readSource(stdin io.Reader, source string) (string, error) {
	var data []byte
	var err error
	if source == stdinSource {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(source)
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", displayName(source), err)
	}
	if !utf8.Valid(data) {
		return "", fmt.Errorf("%s: input is not valid UTF-8", displayName(source))
	}
	return string(data), nil
}

func displayName(source string) string {
	if source == stdinSource {
		return "<stdin>"
	}
	return source
}

// recordAnalyzedText increments the analyzed-texts counter from the shared meter.
func recordAnalyzedText(ctx context.Context) error {
	counter, err := meter().Int64Counter(
		analyzedTextsCounter,
		metric.WithDescription("Texts scored by the analyze command."),
		metric.WithUnit("{text}"),
	)
	if err != nil {
		return fmt.Errorf("create %s counter: %w", analyzedTextsCounter, err)
	}
	counter.Add(ctx, 1)
	return nil
}

// writeTableResults prints a two-column METRIC/VALUE table per input. With more
// than one input, each table is preceded by a "==> source <==" header.
func writeTableResults(out io.Writer, results []analysisResult, precision int) error {
	w := &lineWriter{out: out}
	for i, result := range results {
		if len(results) > 1 {
			if i > 0 {
				w.line("")
			}
			w.line("==> " + result.Source + " <==")
		}
		width := len("METRIC")
		for _, name := range result.metrics {
			width = max(width, len(name))
		}
		w.line(fmt.Sprintf("%-*s  %s", width, "METRIC", "VALUE"))
		for _, name := range result.metrics {
			value, _ := result.Report.Value(name)
			w.line(fmt.Sprintf("%-*s  %s", width, name, formatValue(value, precision)))
		}
	}
	if w.err != nil {
		return fmt.Errorf("write table: %w", w.err)
	}
	return nil
}

// lineWriter writes newline-terminated lines and latches the first write error,
// so a table is written in full or reports the failure once.
type lineWriter struct {
	out io.Writer
	err error
}

func (w *lineWriter) line(text string) {
	if w.err != nil {
		return
	}
	_, w.err = io.WriteString(w.out, text+"\n")
}

// formatValue renders a metric value. Floats use fixed precision; counts and
// labels print as they are.
func formatValue(value any, precision int) string {
	switch v := value.(type) {
	case float64:
		return strconv.FormatFloat(v, 'f', precision, 64)
	case int:
		return strconv.Itoa(v)
	case string:
		return v
	}
	return fmt.Sprint(value)
}

// jsonResult is one entry of the --json array.
type jsonResult struct {
	Source  string         `json:"source"`
	Metrics map[string]any `json:"metrics"`
}

// writeJSONResults prints an array with one object per input. Floats keep full
// precision so JSON consumers see the same values the tests compare.
func writeJSONResults(out io.Writer, results []analysisResult) error {
	payload := make([]jsonResult, 0, len(results))
	for _, result := range results {
		metrics := make(map[string]any, len(result.metrics))
		for _, name := range result.metrics {
			value, _ := result.Report.Value(name)
			metrics[name] = value
		}
		payload = append(payload, jsonResult{Source: result.Source, Metrics: metrics})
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
