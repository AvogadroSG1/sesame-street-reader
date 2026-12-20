package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/mattn/go-runewidth"
	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/metric"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

// cogloadDocumentsCounter counts documents measured by the cogload command.
const cogloadDocumentsCounter = "cogload.documents.analyzed"

// cogloadOptions holds the flag values for one cogload invocation.
type cogloadOptions struct {
	asJSON    bool
	precision int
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
one object with the document, the Vocabulary Sets in effect, every Section and
every Prose Block.

Vocabulary Sets are TOML files of Immutable Terms, Canonical Preferred Terms and
Identifiers. They are read from <config dir>/sesame-street-reader/vocabulary/,
where the config dir is $XDG_CONFIG_HOME or the user config directory, and from
.sesame-street-reader/vocabulary/ in the nearest directory above the file, up to
the repo root (the first directory holding .git). A set in a later layer with
the same name appends to an earlier one, unless its mode is "override". A
conflict between sets stops the run and names both files.`,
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
	command.Flags().IntVar(&opts.precision, "precision", 2, "decimal places for table output")
	return command
}

func runCogload(cmd *cobra.Command, opts *cogloadOptions, file string) error {
	if opts.precision < 0 {
		return newUsageError("--precision must be zero or greater, got %d", opts.precision)
	}

	ctx, span := tracer().Start(commandContext(cmd), "cogload.analyze")
	defer span.End()

	source, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	result, err := measure.Measure(ctx, measure.Options{PackagedRoot: sidecarRoot, Warn: cmd.ErrOrStderr()}, measure.Input{Path: file, Source: source})
	prefs := result.Preferences
	if result.PreferencesErr != nil {
		recordSpanError(span, result.PreferencesErr)
		cmd.PrintErrf("warning: ignoring metric preferences: %s\n", printable(result.PreferencesErr.Error()))
	}
	if err != nil {
		return err
	}
	if err := recordAnalyzedDocument(ctx); err != nil {
		return err
	}

	if opts.asJSON {
		return writeCogloadJSON(cmd.OutOrStdout(), result.Report, result.Sets, prefs)
	}
	return writeCogloadTableWithPreferences(cmd.OutOrStdout(), result.Report, prefs, opts.precision)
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

// writeCogloadTable prints the Document part, a table with one row per Document
// metric, then the Sections part, a table with one row per Section.
func writeCogloadTable(out io.Writer, report cogload.Report, precision int) error {
	return writeCogloadTableWithPreferences(out, report, preferences.PreferencesPayload{}, precision)
}

func writeCogloadTableWithPreferences(out io.Writer, report cogload.Report, prefs preferences.PreferencesPayload, precision int) error {
	w := &lineWriter{out: out}
	w.line(fmt.Sprintf("Document: %s, %s", countOf(report.Words, "word"), countOf(report.Sentences, "sentence")))
	w.line("")
	documentTable(report, prefs, precision).write(w)
	w.line("")
	w.line(fmt.Sprintf("Sections: %d", len(report.Sections)))
	w.line("")
	sectionTable(report, precision).write(w)
	if w.err != nil {
		return fmt.Errorf("write table: %w", w.err)
	}
	return nil
}

// documentTable lists the Document's metrics, one labelled row each. The basis
// column shows the count the metric is computed from. Later metrics add rows here.
func documentTable(report cogload.Report, prefs preferences.PreferencesPayload, precision int) textTable {
	longest := report.LongestSentence()
	paragraphs := report.ParagraphLength()
	hasTargets := prefs.HasTargets()
	columns := []tableColumn{{header: "METRIC"}, {header: "VALUE", right: true}, {header: "BASIS"}}
	if hasTargets {
		columns = []tableColumn{
			{header: "METRIC"}, {header: "VALUE", right: true},
			{header: "TARGET VALUE", right: true}, {header: "DIFF", right: true},
			{header: "SOURCE"}, {header: "BASIS"},
		}
	}
	table := textTable{
		columns: columns,
		rows:    make([][]string, 0, 13),
	}
	addRow := func(label, value, basis string, buildCells func() targetCells) {
		if !hasTargets {
			table.rows = append(table.rows, []string{label, value, basis})
			return
		}
		cell := buildCells()
		target, diff := cell.target, cell.diff
		if target == "" {
			target = "-"
		}
		if diff == "" {
			diff = "-"
		}
		source := preferences.SourceLabel(cell.source)
		if cell.composite {
			source = cell.source
		}
		table.rows = append(table.rows, []string{label, value, target, diff, source, basis})
	}
	addRow(
		"Mean Sentence Length",
		formatValue(report.MeanSentenceLength(), precision),
		countOf(report.Sentences, "sentence"),
		func() targetCells {
			return floatTargetCells(prefs, "mean_sentence_length", report.MeanSentenceLength(), true, precision)
		},
	)
	addRow(
		"Flesch-Kincaid Grade Level",
		fkGradeCell(report.HasFleschKincaidGrade(), report.FleschKincaidGrade(), precision),
		fmt.Sprintf("%s, %s; %s in %s", countOf(report.Words, "word"), countOf(report.Sentences, "sentence"), countOf(report.Syllables, "syllable"), countOf(report.ProseWords, "prose word")),
		func() targetCells {
			return floatTargetCells(prefs, "flesch_kincaid_grade", report.FleschKincaidGrade(), report.HasFleschKincaidGrade(), precision)
		},
	)
	addRow(
		"Max Sentence Length",
		strconv.Itoa(longest.Words),
		longestBasis(longest),
		func() targetCells {
			return intTargetCells(prefs, "max_sentence_length", longest.Words)
		},
	)
	addRow(
		"Paragraph Length",
		formatValue(paragraphs.Mean, precision),
		paragraphBasis(paragraphs),
		func() targetCells {
			return compositeTargetCells(
				floatTargetCells(prefs, "paragraph_length.mean", paragraphs.Mean, true, precision),
				intTargetCells(prefs, "paragraph_length.max", paragraphs.Max.Words),
			)
		},
	)
	addRow(
		"MTLD",
		mtldCell(report.MTLD, precision),
		countOf(report.MTLD.EligibleWords, "eligible word"),
		func() targetCells {
			return floatTargetCells(prefs, "mtld", report.MTLD.Value, report.MTLD.Status == cogload.MTLDOK, precision)
		},
	)
	addRow(
		"Nominalization Density",
		formatValue(report.NominalizationDensity.Value, precision),
		nominalizationBasis(report.NominalizationDensity, report.Words, precision),
		func() targetCells {
			return floatTargetCells(prefs, "nominalization_density", report.NominalizationDensity.Value, true, precision)
		},
	)
	addRow(
		"Mean T-Unit Length",
		tUnitCell(report.MeanTUnitLength, precision),
		tUnitBasis(report.MeanTUnitLength),
		func() targetCells {
			return floatTargetCells(prefs, "mean_t_unit_length", report.MeanTUnitLength.Value, report.MeanTUnitLength.Available, precision)
		},
	)
	addRow(
		"Clauses per T-Unit",
		clausesCell(report.ClausesPerTUnit, precision),
		clausesBasis(report.ClausesPerTUnit),
		func() targetCells {
			return floatTargetCells(prefs, "clauses_per_t_unit", report.ClausesPerTUnit.Value, report.ClausesPerTUnit.Available, precision)
		},
	)
	addRow(
		"Requirement / Action Density",
		actionDensityCell(report.RequirementActionDensity, precision),
		actionDensityBasis(report.RequirementActionDensity),
		func() targetCells {
			return floatTargetCells(prefs, "requirement_action_density", report.RequirementActionDensity.Value, report.RequirementActionDensity.Available, precision)
		},
	)
	addRow(
		"List-as-Prose / Enumeration Density",
		listAsProseCell(report.ListAsProse, precision),
		listAsProseBasis(report.ListAsProse, report.Sentences),
		func() targetCells {
			return floatTargetCells(prefs, "list_as_prose", report.ListAsProse.Value, report.ListAsProse.Available, precision)
		},
	)
	addRow(
		"Entity / Layer Churn",
		entityLayerChurnCell(report.EntityLayerChurn, precision),
		entityLayerChurnBasis(report.EntityLayerChurn, precision),
		func() targetCells {
			return compositeTargetCells(
				floatTargetCells(prefs, "entity_layer_churn.mean_distinct_entities", report.EntityLayerChurn.MeanDistinctEntities, report.EntityLayerChurn.Available, precision),
				floatTargetCells(prefs, "entity_layer_churn.transition_rate", report.EntityLayerChurn.TransitionRate, report.EntityLayerChurn.Available && report.EntityLayerChurn.TransitionStatus == cogload.ChurnOK, precision),
			)
		},
	)
	addRow(
		"Prose Comparison & Pseudo-Table Density",
		formatValue(report.ProseComparison.Value, precision),
		proseComparisonBasis(report.ProseComparison, precision),
		func() targetCells {
			return floatTargetCells(prefs, "prose_comparison", report.ProseComparison.Value, true, precision)
		},
	)
	addRow(
		"Diagrammable Prose Density",
		diagrammableProseCell(report.DiagrammableProse, precision),
		diagrammableProseBasis(report.DiagrammableProse, precision),
		func() targetCells {
			return floatTargetCells(prefs, "diagrammable_prose", report.DiagrammableProse.Value, report.DiagrammableProse.Available, precision)
		},
	)
	return table
}

type targetCells struct {
	target, diff, source string
	composite            bool
}

func floatTargetCells(prefs preferences.PreferencesPayload, key string, measured float64, available bool, precision int) targetCells {
	target, ok := prefs.Get(key)
	if !ok {
		return targetCells{}
	}
	value, ok := target.FloatValue()
	if !ok {
		return targetCells{}
	}
	cell := targetCells{target: preferences.FormatFloatTarget(value), source: target.Source}
	if available {
		cell.diff = preferences.FormatFloatDiff(preferences.FloatDiff(measured, value), precision)
	}
	return cell
}

func intTargetCells(prefs preferences.PreferencesPayload, key string, measured int) targetCells {
	target, ok := prefs.Get(key)
	if !ok {
		return targetCells{}
	}
	value, ok := target.IntValue()
	if !ok {
		return targetCells{}
	}
	return targetCells{target: preferences.FormatIntTarget(value), diff: preferences.FormatIntDiff(preferences.IntDiff(measured, value)), source: target.Source}
}

func compositeTargetCells(left, right targetCells) targetCells {
	return targetCells{
		target:    preferences.FormatCompositeTarget(left.target, right.target),
		diff:      preferences.FormatCompositeDiff(left.diff, right.diff),
		source:    preferences.FormatCompositeSource(left.source, right.source),
		composite: true,
	}
}

// fkGradeCell renders a Flesch-Kincaid Grade Level cell, returning "n/a" when
// unmeasurable and normalizing formatted negative zero (such as "-0.00") to zero.
func fkGradeCell(has bool, grade float64, precision int) string {
	if !has {
		return "n/a"
	}
	zero := formatValue(0.0, precision)
	formatted := formatValue(grade, precision)
	if formatted == "-"+zero {
		return zero
	}
	return formatted
}

// clausesCell renders a Clauses per T-Unit value, or "unavailable".
func clausesCell(m cogload.ClausesPerTUnit, precision int) string {
	if !m.Available {
		return "unavailable"
	}
	return formatValue(m.Value, precision)
}

// actionDensityCell renders the requirement/action mean, or "unavailable".
func actionDensityCell(m cogload.RequirementActionDensity, precision int) string {
	if !m.Available {
		return "unavailable"
	}
	return formatValue(m.Value, precision)
}

// actionDensityBasis shows the total and densest Sentence or the unavailable reason.
func actionDensityBasis(m cogload.RequirementActionDensity) string {
	if !m.Available {
		return m.Reason
	}
	basis := countOf(m.Total, "action unit")
	if d := m.Densest; d != nil {
		basis += fmt.Sprintf(
			"; densest %s, line %d: %s",
			countOf(d.ActionUnits, "action unit"),
			d.Line,
			printable(d.Text),
		)
	}
	return basis
}

// listAsProseCell renders the enumeration percentage, or "unavailable".
func listAsProseCell(m cogload.ListAsProse, precision int) string {
	if !m.Available {
		return "unavailable"
	}
	return formatValue(m.Value, precision)
}

// listAsProseBasis shows the enumerated Sentence and chain counts plus their
// densest Sentence, or the reason the metric is unavailable.
func listAsProseBasis(m cogload.ListAsProse, sentences int) string {
	if !m.Available {
		return m.Reason
	}
	basis := fmt.Sprintf(
		"%d of %d sentences (%d enumerations)",
		m.EnumeratedSentences,
		sentences,
		m.InlineEnumerations,
	)
	if d := m.Densest; d != nil {
		basis += fmt.Sprintf(
			"; densest %s (max %s), line %d: %s",
			countOf(d.InlineEnumerations, "enumeration"),
			countOf(d.MaxItems, "item"),
			d.Line,
			printable(d.Text),
		)
	}
	return basis
}

// entityLayerChurnCell shows mean distinct Entities and the transition rate.
func entityLayerChurnCell(m cogload.EntityLayerChurn, precision int) string {
	if !m.Available {
		return "unavailable"
	}
	rate := string(m.TransitionStatus)
	if m.TransitionStatus == cogload.ChurnOK {
		rate = formatValue(m.TransitionRate, precision)
	}
	return formatValue(m.MeanDistinctEntities, precision) + " / " + rate
}

// entityLayerChurnBasis describes aggregate churn counts and the two worst blocks.
func entityLayerChurnBasis(m cogload.EntityLayerChurn, precision int) string {
	if !m.Available {
		return m.Reason
	}
	basis := fmt.Sprintf(
		"%d transitions; mean %s distinct entities (max %d",
		m.Transitions,
		formatValue(m.MeanDistinctEntities, precision),
		m.MaxDistinctEntities,
	)
	if d := m.DensestEntitiesBlock; d != nil {
		basis += fmt.Sprintf(", line %d: %s", d.Line, printable(d.Text))
	}
	basis += ")"
	if d := m.MostTransitionsBlock; d != nil {
		basis += fmt.Sprintf(
			"; most transitions %d (rate %s), line %d: %s",
			d.Transitions,
			formatValue(d.TransitionRate, precision),
			d.Line,
			printable(d.Text),
		)
	}
	return basis
}

// entityChurnSectionCell shows a section rate, status, or unavailability.
func entityChurnSectionCell(m cogload.EntityLayerChurn, precision int) string {
	if !m.Available {
		return "unavailable"
	}
	if m.TransitionStatus == cogload.ChurnTooShort {
		return "too short"
	}
	return formatValue(m.TransitionRate, precision)
}

// proseComparisonBasis summarizes the Prose Comparison score, component counts,
// table count, and worst-offender Prose Block (ranked by raw Score).
func proseComparisonBasis(m cogload.ProseComparisonDensity, precision int) string {
	base := fmt.Sprintf("score %s (%s, %s, %s); %s",
		formatValue(m.Score, precision),
		countOf(m.ComparisonMarkers, "marker"),
		countOf(m.RepeatedAttributeSlots, "slot"),
		countOf(m.SpecTokens, "spec token"),
		countOf(m.Tables, "table"),
	)
	if m.DensestBlock == nil {
		return base
	}
	return fmt.Sprintf("%s; worst block %s, line %d: %s",
		base,
		formatValue(m.DensestBlock.Score, precision),
		m.DensestBlock.Line,
		printable(m.DensestBlock.Text),
	)
}

// diagrammableProseCell renders a Diagrammable Prose Density value, or "unavailable".
func diagrammableProseCell(m cogload.DiagrammableProseDensity, precision int) string {
	if !m.Available {
		return "unavailable"
	}
	return formatValue(m.Value, precision)
}

// diagrammableProseSectionCell renders a Section's Diagrammable Prose Density
// alongside its attenuated Score, or "unavailable".
func diagrammableProseSectionCell(m cogload.DiagrammableProseDensity, precision int) string {
	if !m.Available {
		return "unavailable"
	}
	return fmt.Sprintf("%s (%s)", formatValue(m.Value, precision), formatValue(m.Score, precision))
}

// diagrammableProseBasis summarizes the axis counts, diagram inventory, and
// worst offenders, or reports why the metric is unavailable.
func diagrammableProseBasis(m cogload.DiagrammableProseDensity, precision int) string {
	if !m.Available {
		if m.Reason == "" {
			return "unavailable"
		}
		return m.Reason
	}
	base := fmt.Sprintf("CF: %d, ST: %d, EI: %d; %s; %s",
		m.ControlFlowUnits,
		m.StateTransitionUnits,
		m.EntityInteractionUnits,
		countOf(m.Diagrams, "diagram"),
		countOf(m.DiagramFreeSections, "diagram-free section"),
	)
	if m.UnboundFrames > 0 {
		base += "; " + countOf(m.UnboundFrames, "unbound frame")
	}
	if m.DensestBlock != nil {
		base += fmt.Sprintf("; worst block %s, line %d: %s",
			formatValue(m.DensestBlock.Score, precision),
			m.DensestBlock.Line,
			printable(m.DensestBlock.Text),
		)
	}
	if m.DensestSection != nil {
		title := printable(m.DensestSection.Title)
		if title == "" {
			title = "(untitled)"
		}
		base += fmt.Sprintf("; worst section %s, line %d: %s",
			formatValue(m.DensestSection.Score, precision),
			m.DensestSection.Line,
			title,
		)
	}
	return base
}

// clausesBasis shows the Clause and T-unit counts, then the densest T-unit's Clause
// count, line and text when there is one, or the reason the metric is unavailable.
func clausesBasis(m cogload.ClausesPerTUnit) string {
	if !m.Available {
		return m.Reason
	}
	basis := fmt.Sprintf("%s in %s", countOf(m.Clauses, "clause"), countOf(m.TUnits, "T-unit"))
	if d := m.Densest; d != nil {
		basis += fmt.Sprintf("; densest %s, line %d: %s", countOf(d.Clauses, "clause"), d.Line, printable(d.Text))
	}
	return basis
}

// tUnitCell renders a Mean T-Unit Length value, or "unavailable".
func tUnitCell(m cogload.MeanTUnitLength, precision int) string {
	if !m.Available {
		return "unavailable"
	}
	return formatValue(m.Value, precision)
}

// tUnitBasis shows the T-unit count and the fragments left out, or the reason the
// metric is unavailable.
func tUnitBasis(m cogload.MeanTUnitLength) string {
	if !m.Available {
		return m.Reason
	}
	basis := countOf(m.TUnits, "T-unit")
	if m.FragmentsExcluded > 0 {
		basis += "; " + countOf(m.FragmentsExcluded, "fragment") + " left out"
	}
	return basis
}

// nominalizationBasis shows the Nominalization count over the Document's Words,
// the exempt count, the most frequent lemmas and the densest block, when there is one.
func nominalizationBasis(d cogload.NominalizationDensity, words, precision int) string {
	parts := []string{
		fmt.Sprintf("%d of %s", d.Nominalizations, countOf(words, "word")),
		fmt.Sprintf("%d exempt", d.Exempted),
	}
	if d.UntaggedSentences > 0 {
		parts = append(parts, countOf(d.UntaggedSentences, "sentence")+" untagged")
	}
	if len(d.Top) > 0 {
		terms := make([]string, len(d.Top))
		for i, lemma := range d.Top {
			terms[i] = fmt.Sprintf("%s (%d)", printable(lemma.Lemma), lemma.Count)
		}
		parts = append(parts, "top: "+strings.Join(terms, ", "))
	}
	if block := d.DensestBlock; block != nil {
		parts = append(parts, fmt.Sprintf("densest block line %d (%s)", block.Line, formatValue(block.Value, precision)))
	}
	return strings.Join(parts, "; ")
}

// mtldCell renders an MTLD value, or the reason it has none.
func mtldCell(m cogload.MTLD, precision int) string {
	switch m.Status {
	case cogload.MTLDOK:
		return formatValue(m.Value, precision)
	case cogload.MTLDTooShort:
		return "too short"
	case cogload.MTLDUndefined:
		return "undefined"
	}
	return "?"
}

// paragraphBasis shows the block count, then the longest block's Words, line and text.
func paragraphBasis(paragraphs cogload.ParagraphLength) string {
	blocks := countOf(paragraphs.Blocks, "block")
	if paragraphs.Blocks == 0 {
		return blocks
	}
	return fmt.Sprintf("%s; longest %s, line %d: %s",
		blocks, countOf(paragraphs.Max.Words, "word"), paragraphs.Max.Line, printable(paragraphs.Max.Text))
}

// longestBasis shows where the longest Sentence starts and its text.
func longestBasis(longest cogload.MaxSentence) string {
	if longest.Words == 0 {
		return "no sentences"
	}
	return fmt.Sprintf("line %d: %s", longest.Line, printable(longest.Text))
}

// printable replaces each control character, such as an ANSI escape, and each
// format character, such as the right-to-left override U+202E, with "?". A title
// or sentence cannot then move the cursor, change colour, reorder its text or
// shift the columns. The zero-width joiner U+200D is a format character that
// emoji sequences need, so it is kept.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '‍' {
			return r
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return '?'
		}
		return r
	}, s)
}

// sectionTable lists one row per Section. Later metrics add columns here.
func sectionTable(report cogload.Report, precision int) textTable {
	table := textTable{
		columns: []tableColumn{
			{header: "LINE", right: true},
			{header: "SECTION"},
			{header: "WORDS", right: true},
			{header: "SENTENCES", right: true},
			{header: "MEAN SENTENCE LENGTH", right: true},
			{header: "FK GRADE", right: true},
			{header: "MTLD", right: true},
			{header: "MEAN T-UNIT LENGTH", right: true},
			{header: "CLAUSES PER T-UNIT", right: true},
			{header: "ACTION DENSITY", right: true},
			{header: "LIST-AS-PROSE", right: true},
			{header: "ENTITY CHURN", right: true},
			{header: "PROSE COMPARISON", right: true},
			{header: "DIAGRAMMABLE", right: true},
		},
	}
	for _, section := range report.Sections {
		title := printable(section.Title)
		if title == "" {
			title = "(untitled)"
		}
		table.rows = append(table.rows, []string{
			strconv.Itoa(section.Line),
			title,
			strconv.Itoa(section.Words),
			strconv.Itoa(section.Sentences),
			formatValue(section.MeanSentenceLength(), precision),
			fkGradeCell(section.HasFleschKincaidGrade(), section.FleschKincaidGrade(), precision),
			mtldCell(section.MTLD, precision),
			tUnitCell(section.MeanTUnitLength, precision),
			clausesCell(section.ClausesPerTUnit, precision),
			actionDensityCell(section.RequirementActionDensity, precision),
			listAsProseCell(section.ListAsProse, precision),
			entityChurnSectionCell(section.EntityLayerChurn, precision),
			formatValue(section.ProseComparison.Value, precision),
			diagrammableProseSectionCell(section.DiagrammableProse, precision),
		})
	}
	return table
}

// countOf renders a count with its noun, such as "1 sentence" or "5 sentences".
func countOf(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// tableColumn is one column of a textTable. A right-aligned column holds numbers.
type tableColumn struct {
	header string
	right  bool
}

// textTable is a table of aligned columns separated by two spaces.
type textTable struct {
	columns []tableColumn
	rows    [][]string
}

// write prints the header line and then each row. A column is as wide as its
// widest cell, measured in terminal columns so that East Asian wide characters
// line up. A left-aligned last column is not padded, so no line ends in spaces.
func (t textTable) write(w *lineWriter) {
	headers := make([]string, len(t.columns))
	for i, column := range t.columns {
		headers[i] = column.header
	}
	rows := [][]string{t.fit(headers)}
	for _, row := range t.rows {
		rows = append(rows, t.fit(row))
	}
	widths := make([]int, len(t.columns))
	for _, row := range rows {
		for i, cell := range row {
			widths[i] = max(widths[i], runewidth.StringWidth(cell))
		}
	}
	for _, row := range rows {
		w.line(t.join(row, widths))
	}
}

// fit returns a row with exactly one cell per column. A missing cell is empty,
// and a cell beyond the last column is not printed.
func (t textTable) fit(row []string) []string {
	cells := make([]string, len(t.columns))
	copy(cells, row)
	return cells
}

// join lays out one row of cells, which must have one cell per column.
func (t textTable) join(cells []string, widths []int) string {
	parts := make([]string, len(cells))
	for i, cell := range cells {
		last := i == len(cells)-1
		if last && !t.columns[i].right {
			parts[i] = cell
			continue
		}
		gap := strings.Repeat(" ", max(0, widths[i]-runewidth.StringWidth(cell)))
		if t.columns[i].right {
			parts[i] = gap + cell
		} else {
			parts[i] = cell + gap
		}
	}
	return strings.Join(parts, "  ")
}

// writeCogloadJSON prints the report as one JSON object. Empty lists print as
// [] rather than null.
func writeCogloadJSON(out io.Writer, report cogload.Report, sets []vocabulary.Set, prefs preferences.PreferencesPayload) error {
	return measure.WriteJSON(out, measure.BuildPayload(report, sets, prefs))
}
