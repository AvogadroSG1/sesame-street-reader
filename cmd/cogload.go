package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/mattn/go-runewidth"
	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/metric"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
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
	vocab, err := loadVocabulary(file)
	if err != nil {
		return err
	}
	prefs, err := preferences.LoadForPath(file)
	if err != nil {
		recordSpanError(span, err)
		cmd.PrintErrf("warning: ignoring metric preferences: %s\n", printable(err.Error()))
		prefs = preferences.PreferencesPayload{}
	}
	syntax, stopSyntax := startSyntax(ctx)
	defer stopSyntax()
	report, err := cogload.New(cogload.WithVocabulary(vocab), syntax).Analyze(ctx, source)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if err := recordAnalyzedDocument(ctx); err != nil {
		return err
	}

	if opts.asJSON {
		return writeCogloadJSON(cmd.OutOrStdout(), report, vocab.Sets(), prefs)
	}
	return writeCogloadTableWithPreferences(cmd.OutOrStdout(), report, prefs, opts.precision)
}

// loadVocabulary loads the Vocabulary Sets that apply to the document at file.
func loadVocabulary(file string) (*vocabulary.Vocabulary, error) {
	return loadVocabularyFor(filepath.Dir(file))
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

// fkGradePtr returns a pointer to grade when measurable, or nil when omitted.
func fkGradePtr(has bool, grade float64) *float64 {
	if !has {
		return nil
	}
	return &grade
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

// cogloadJSON is the --json object: the document, the Vocabulary Sets in effect,
// every Section and every Prose Block.
type cogloadJSON struct {
	Preferences preferences.PreferencesPayload `json:"preferences"`
	Document    cogloadDocumentJSON            `json:"document"`
	Vocabulary  cogloadVocabularyJSON          `json:"vocabulary"`
	Sections    []cogloadSectionJSON           `json:"sections"`
	Blocks      []cogloadBlockJSON             `json:"blocks"`
}

// cogloadVocabularyJSON lists the Vocabulary Sets in effect, in layer order.
type cogloadVocabularyJSON struct {
	Sets []cogloadSetJSON `json:"sets"`
}

type cogloadSetJSON struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Path   string `json:"path"`
	Mode   string `json:"mode"`
}

type cogloadDocumentJSON struct {
	Words                    int                          `json:"words"`
	Sentences                int                          `json:"sentences"`
	ProseWords               int                          `json:"prose_words"`
	Syllables                int                          `json:"syllables"`
	MeanSentenceLength       float64                      `json:"mean_sentence_length"`
	FleschKincaidGrade       *float64                     `json:"flesch_kincaid_grade,omitempty"`
	MaxSentenceLength        cogloadLongestJSON           `json:"max_sentence_length"`
	ParagraphLength          cogloadParagraphJSON         `json:"paragraph_length"`
	MTLD                     cogloadMTLDJSON              `json:"mtld"`
	NominalizationDensity    cogloadNominalizationJSON    `json:"nominalization_density"`
	MeanTUnitLength          cogloadMeanTUnitJSON         `json:"mean_t_unit_length"`
	ClausesPerTUnit          cogloadClausesJSON           `json:"clauses_per_t_unit"`
	RequirementActionDensity cogloadActionDensityJSON     `json:"requirement_action_density"`
	ListAsProse              cogloadListAsProseJSON       `json:"list_as_prose"`
	EntityLayerChurn         cogloadEntityLayerChurnJSON  `json:"entity_layer_churn"`
	Tables                   int                          `json:"tables"`
	Diagrams                 int                          `json:"diagrams"`
	DiagramFreeSections      int                          `json:"diagram_free_sections"`
	ProseComparison          cogloadProseComparisonJSON   `json:"prose_comparison"`
	DiagrammableProse        cogloadDiagrammableProseJSON `json:"diagrammable_prose"`
	Targets                  *cogloadTargetsJSON          `json:"targets,omitempty"`
	// The T-unit counts are present only when MeanTUnitLength is ok.
	TUnits            *int `json:"t_units,omitempty"`
	Clauses           *int `json:"clauses,omitempty"`
	FragmentsExcluded *int `json:"fragments_excluded,omitempty"`
}

// cogloadMeanTUnitJSON is a Mean T-Unit Length. A value is present only when the
// status is ok, and a reason only when it is unavailable.
type cogloadMeanTUnitJSON struct {
	Status string   `json:"status"`
	Value  *float64 `json:"value,omitempty"`
	Reason *string  `json:"reason,omitempty"`
}

// newCogloadMeanTUnitJSON converts a Mean T-Unit Length.
func newCogloadMeanTUnitJSON(m cogload.MeanTUnitLength) cogloadMeanTUnitJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadMeanTUnitJSON{Status: "unavailable", Reason: &reason}
	}
	value := m.Value
	return cogloadMeanTUnitJSON{Status: "ok", Value: &value}
}

// cogloadClausesJSON is a Clauses per T-Unit. A value is present only when the
// status is ok, a reason only when it is unavailable, and densest only on the
// Document when it has a T-unit.
type cogloadClausesJSON struct {
	Status  string                   `json:"status"`
	Value   *float64                 `json:"value,omitempty"`
	Reason  *string                  `json:"reason,omitempty"`
	Densest *cogloadDensestTUnitJSON `json:"densest,omitempty"`
}

// cogloadDensestTUnitJSON is the T-unit with the most Clauses in the Document.
type cogloadDensestTUnitJSON struct {
	Clauses int    `json:"clauses"`
	Line    int    `json:"line"`
	Text    string `json:"text"`
}

// newCogloadClausesJSON converts a Clauses per T-Unit.
func newCogloadClausesJSON(m cogload.ClausesPerTUnit) cogloadClausesJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadClausesJSON{Status: "unavailable", Reason: &reason}
	}
	value := m.Value
	out := cogloadClausesJSON{Status: "ok", Value: &value}
	if d := m.Densest; d != nil {
		out.Densest = &cogloadDensestTUnitJSON{Clauses: d.Clauses, Line: d.Line, Text: d.Text}
	}
	return out
}

// cogloadActionDensityJSON is a Requirement / Action Density summary.
type cogloadActionDensityJSON struct {
	Status  string                            `json:"status"`
	Value   *float64                          `json:"value,omitempty"`
	Total   *int                              `json:"total,omitempty"`
	Densest *cogloadDensestActionSentenceJSON `json:"densest,omitempty"`
	Reason  *string                           `json:"reason,omitempty"`
}

type cogloadDensestActionSentenceJSON struct {
	ActionUnits int    `json:"action_units"`
	Line        int    `json:"line"`
	Text        string `json:"text"`
}

func newCogloadActionDensityJSON(m cogload.RequirementActionDensity) cogloadActionDensityJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadActionDensityJSON{Status: "unavailable", Reason: &reason}
	}
	value, total := m.Value, m.Total
	out := cogloadActionDensityJSON{Status: "ok", Value: &value, Total: &total}
	if d := m.Densest; d != nil {
		out.Densest = &cogloadDensestActionSentenceJSON{
			ActionUnits: d.ActionUnits,
			Line:        d.Line,
			Text:        d.Text,
		}
	}
	return out
}

// cogloadListAsProseJSON is a Document or Section enumeration summary.
type cogloadListAsProseJSON struct {
	Status              string                                 `json:"status"`
	Value               *float64                               `json:"value,omitempty"`
	EnumeratedSentences *int                                   `json:"enumerated_sentences,omitempty"`
	InlineEnumerations  *int                                   `json:"inline_enumerations,omitempty"`
	Densest             *cogloadDensestEnumerationSentenceJSON `json:"densest,omitempty"`
	Reason              *string                                `json:"reason,omitempty"`
}

type cogloadDensestEnumerationSentenceJSON struct {
	InlineEnumerations int    `json:"inline_enumerations"`
	MaxItems           int    `json:"max_items"`
	Line               int    `json:"line"`
	Text               string `json:"text"`
}

func newCogloadListAsProseJSON(m cogload.ListAsProse) cogloadListAsProseJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadListAsProseJSON{Status: "unavailable", Reason: &reason}
	}
	value, enumerated, enumerations := m.Value, m.EnumeratedSentences, m.InlineEnumerations
	out := cogloadListAsProseJSON{
		Status:              "ok",
		Value:               &value,
		EnumeratedSentences: &enumerated,
		InlineEnumerations:  &enumerations,
	}
	if d := m.Densest; d != nil {
		out.Densest = &cogloadDensestEnumerationSentenceJSON{
			InlineEnumerations: d.InlineEnumerations,
			MaxItems:           d.MaxItems,
			Line:               d.Line,
			Text:               d.Text,
		}
	}
	return out
}

// cogloadEntityLayerChurnJSON summarizes a Document or Section.
type cogloadEntityLayerChurnJSON struct {
	Status               string                           `json:"status"`
	Reason               *string                          `json:"reason,omitempty"`
	MeanDistinctEntities *float64                         `json:"mean_distinct_entities,omitempty"`
	MaxDistinctEntities  *int                             `json:"max_distinct_entities,omitempty"`
	Transitions          *int                             `json:"transitions,omitempty"`
	TransitionStatus     *string                          `json:"transition_status,omitempty"`
	TransitionRate       *float64                         `json:"transition_rate,omitempty"`
	DensestEntitiesBlock *cogloadDensestEntitiesBlockJSON `json:"densest_entities_block,omitempty"`
	MostTransitionsBlock *cogloadMostTransitionsBlockJSON `json:"most_transitions_block,omitempty"`
}

type cogloadDensestEntitiesBlockJSON struct {
	DistinctEntities int    `json:"distinct_entities"`
	Line             int    `json:"line"`
	Text             string `json:"text"`
}

type cogloadMostTransitionsBlockJSON struct {
	Transitions    int     `json:"transitions"`
	TransitionRate float64 `json:"transition_rate"`
	Line           int     `json:"line"`
	Text           string  `json:"text"`
}

func newCogloadEntityLayerChurnJSON(m cogload.EntityLayerChurn) cogloadEntityLayerChurnJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadEntityLayerChurnJSON{Status: "unavailable", Reason: &reason}
	}
	mean, max, transitions := m.MeanDistinctEntities, m.MaxDistinctEntities, m.Transitions
	status := string(m.TransitionStatus)
	out := cogloadEntityLayerChurnJSON{
		Status:               "ok",
		MeanDistinctEntities: &mean,
		MaxDistinctEntities:  &max,
		Transitions:          &transitions,
		TransitionStatus:     &status,
	}
	if m.TransitionStatus == cogload.ChurnOK {
		rate := m.TransitionRate
		out.TransitionRate = &rate
	}
	if d := m.DensestEntitiesBlock; d != nil {
		out.DensestEntitiesBlock = &cogloadDensestEntitiesBlockJSON{
			DistinctEntities: d.DistinctEntities,
			Line:             d.Line,
			Text:             d.Text,
		}
	}
	if d := m.MostTransitionsBlock; d != nil {
		out.MostTransitionsBlock = &cogloadMostTransitionsBlockJSON{
			Transitions:    d.Transitions,
			TransitionRate: d.TransitionRate,
			Line:           d.Line,
			Text:           d.Text,
		}
	}
	return out
}

type cogloadBlockEntityLayerChurnJSON struct {
	Status           string   `json:"status"`
	Reason           *string  `json:"reason,omitempty"`
	DistinctEntities *int     `json:"distinct_entities,omitempty"`
	Transitions      *int     `json:"transitions,omitempty"`
	TransitionStatus *string  `json:"transition_status,omitempty"`
	TransitionRate   *float64 `json:"transition_rate,omitempty"`
}

func newCogloadBlockEntityLayerChurnJSON(m cogload.BlockEntityLayerChurn) cogloadBlockEntityLayerChurnJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadBlockEntityLayerChurnJSON{Status: "unavailable", Reason: &reason}
	}
	distinct, transitions := m.DistinctEntities, m.Transitions
	status := string(m.TransitionStatus)
	out := cogloadBlockEntityLayerChurnJSON{
		Status:           "ok",
		DistinctEntities: &distinct,
		Transitions:      &transitions,
		TransitionStatus: &status,
	}
	if m.TransitionStatus == cogload.ChurnOK {
		rate := m.TransitionRate
		out.TransitionRate = &rate
	}
	return out
}

type cogloadBlockListAsProseJSON struct {
	Status              string  `json:"status"`
	EnumeratedSentences *int    `json:"enumerated_sentences,omitempty"`
	InlineEnumerations  *int    `json:"inline_enumerations,omitempty"`
	Reason              *string `json:"reason,omitempty"`
}

func newCogloadBlockListAsProseJSON(m cogload.BlockListAsProse) cogloadBlockListAsProseJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadBlockListAsProseJSON{Status: "unavailable", Reason: &reason}
	}
	enumerated, enumerations := m.EnumeratedSentences, m.InlineEnumerations
	return cogloadBlockListAsProseJSON{
		Status:              "ok",
		EnumeratedSentences: &enumerated,
		InlineEnumerations:  &enumerations,
	}
}

type cogloadProseComparisonJSON struct {
	Value                  float64                              `json:"value"`
	Score                  float64                              `json:"score"`
	RawScore               float64                              `json:"raw_score"`
	ComparisonMarkers      int                                  `json:"comparison_markers"`
	RepeatedAttributeSlots int                                  `json:"repeated_attribute_slots"`
	SpecTokens             int                                  `json:"spec_tokens"`
	Tables                 int                                  `json:"tables"`
	TableFreeSections      int                                  `json:"table_free_sections"`
	DensestBlock           *cogloadDensestComparisonBlockJSON   `json:"densest_block,omitempty"`
	DensestSection         *cogloadDensestComparisonSectionJSON `json:"densest_section,omitempty"`
}

type cogloadSectionProseComparisonJSON struct {
	Value                  float64 `json:"value"`
	Score                  float64 `json:"score"`
	RawScore               float64 `json:"raw_score"`
	ComparisonMarkers      int     `json:"comparison_markers"`
	RepeatedAttributeSlots int     `json:"repeated_attribute_slots"`
	SpecTokens             int     `json:"spec_tokens"`
	Tables                 int     `json:"tables"`
}

type cogloadBlockProseComparisonJSON struct {
	Value                  float64 `json:"value"`
	Score                  float64 `json:"score"`
	RawScore               float64 `json:"raw_score"`
	ComparisonMarkers      int     `json:"comparison_markers"`
	RepeatedAttributeSlots int     `json:"repeated_attribute_slots"`
	SpecTokens             int     `json:"spec_tokens"`
}

type cogloadDensestComparisonBlockJSON struct {
	Score                  float64 `json:"score"`
	Value                  float64 `json:"value"`
	ComparisonMarkers      int     `json:"comparison_markers"`
	RepeatedAttributeSlots int     `json:"repeated_attribute_slots"`
	SpecTokens             int     `json:"spec_tokens"`
	Line                   int     `json:"line"`
	Text                   string  `json:"text"`
}

type cogloadDensestComparisonSectionJSON struct {
	Title  string  `json:"title"`
	Line   int     `json:"line"`
	Score  float64 `json:"score"`
	Value  float64 `json:"value"`
	Tables int     `json:"tables"`
}

func newCogloadProseComparisonJSON(m cogload.ProseComparisonDensity) cogloadProseComparisonJSON {
	out := cogloadProseComparisonJSON{
		Value:                  m.Value,
		Score:                  m.Score,
		RawScore:               m.RawScore,
		ComparisonMarkers:      m.ComparisonMarkers,
		RepeatedAttributeSlots: m.RepeatedAttributeSlots,
		SpecTokens:             m.SpecTokens,
		Tables:                 m.Tables,
		TableFreeSections:      m.TableFreeSections,
	}
	if m.DensestBlock != nil {
		out.DensestBlock = &cogloadDensestComparisonBlockJSON{
			Score:                  m.DensestBlock.Score,
			Value:                  m.DensestBlock.Value,
			ComparisonMarkers:      m.DensestBlock.ComparisonMarkers,
			RepeatedAttributeSlots: m.DensestBlock.RepeatedAttributeSlots,
			SpecTokens:             m.DensestBlock.SpecTokens,
			Line:                   m.DensestBlock.Line,
			Text:                   m.DensestBlock.Text,
		}
	}
	if m.DensestSection != nil {
		out.DensestSection = &cogloadDensestComparisonSectionJSON{
			Title:  m.DensestSection.Title,
			Line:   m.DensestSection.Line,
			Score:  m.DensestSection.Score,
			Value:  m.DensestSection.Value,
			Tables: m.DensestSection.Tables,
		}
	}
	return out
}

func newCogloadSectionProseComparisonJSON(m cogload.ProseComparisonDensity) cogloadSectionProseComparisonJSON {
	return cogloadSectionProseComparisonJSON{
		Value:                  m.Value,
		Score:                  m.Score,
		RawScore:               m.RawScore,
		ComparisonMarkers:      m.ComparisonMarkers,
		RepeatedAttributeSlots: m.RepeatedAttributeSlots,
		SpecTokens:             m.SpecTokens,
		Tables:                 m.Tables,
	}
}

func newCogloadBlockProseComparisonJSON(m cogload.BlockProseComparison) cogloadBlockProseComparisonJSON {
	return cogloadBlockProseComparisonJSON{
		Value:                  m.Value,
		Score:                  m.Score,
		RawScore:               m.RawScore,
		ComparisonMarkers:      m.ComparisonMarkers,
		RepeatedAttributeSlots: m.RepeatedAttributeSlots,
		SpecTokens:             m.SpecTokens,
	}
}

type cogloadDiagrammableProseJSON struct {
	Status                 string                                 `json:"status"`
	Reason                 *string                                `json:"reason,omitempty"`
	Value                  *float64                               `json:"value,omitempty"`
	Score                  *float64                               `json:"score,omitempty"`
	RawScore               *float64                               `json:"raw_score,omitempty"`
	ControlFlowUnits       *int                                   `json:"control_flow_units,omitempty"`
	StateTransitionUnits   *int                                   `json:"state_transition_units,omitempty"`
	EntityInteractionUnits *int                                   `json:"entity_interaction_units,omitempty"`
	Diagrams               *int                                   `json:"diagrams,omitempty"`
	DiagramFreeSections    *int                                   `json:"diagram_free_sections,omitempty"`
	DensestBlock           *cogloadDensestDiagrammableBlockJSON   `json:"densest_block,omitempty"`
	DensestSection         *cogloadDensestDiagrammableSectionJSON `json:"densest_section,omitempty"`
}

type cogloadSectionDiagrammableProseJSON struct {
	Status                 string   `json:"status"`
	Reason                 *string  `json:"reason,omitempty"`
	Value                  *float64 `json:"value,omitempty"`
	Score                  *float64 `json:"score,omitempty"`
	RawScore               *float64 `json:"raw_score,omitempty"`
	ControlFlowUnits       *int     `json:"control_flow_units,omitempty"`
	StateTransitionUnits   *int     `json:"state_transition_units,omitempty"`
	EntityInteractionUnits *int     `json:"entity_interaction_units,omitempty"`
	Diagrams               *int     `json:"diagrams,omitempty"`
}

type cogloadBlockDiagrammableProseJSON struct {
	Status                 string   `json:"status"`
	Reason                 *string  `json:"reason,omitempty"`
	Value                  *float64 `json:"value,omitempty"`
	Score                  *float64 `json:"score,omitempty"`
	RawScore               *float64 `json:"raw_score,omitempty"`
	ControlFlowUnits       *int     `json:"control_flow_units,omitempty"`
	StateTransitionUnits   *int     `json:"state_transition_units,omitempty"`
	EntityInteractionUnits *int     `json:"entity_interaction_units,omitempty"`
}

type cogloadDensestDiagrammableBlockJSON struct {
	Score                  float64 `json:"score"`
	Value                  float64 `json:"value"`
	ControlFlowUnits       int     `json:"control_flow_units"`
	StateTransitionUnits   int     `json:"state_transition_units"`
	EntityInteractionUnits int     `json:"entity_interaction_units"`
	Line                   int     `json:"line"`
	Text                   string  `json:"text"`
}

type cogloadDensestDiagrammableSectionJSON struct {
	Title    string  `json:"title"`
	Line     int     `json:"line"`
	Score    float64 `json:"score"`
	Value    float64 `json:"value"`
	Diagrams int     `json:"diagrams"`
}

func newCogloadDiagrammableProseJSON(m cogload.DiagrammableProseDensity) cogloadDiagrammableProseJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadDiagrammableProseJSON{Status: "unavailable", Reason: &reason}
	}
	value, score, rawScore := m.Value, m.Score, m.RawScore
	cf, st, ei := m.ControlFlowUnits, m.StateTransitionUnits, m.EntityInteractionUnits
	diagrams, diagramFree := m.Diagrams, m.DiagramFreeSections
	out := cogloadDiagrammableProseJSON{
		Status:                 "ok",
		Value:                  &value,
		Score:                  &score,
		RawScore:               &rawScore,
		ControlFlowUnits:       &cf,
		StateTransitionUnits:   &st,
		EntityInteractionUnits: &ei,
		Diagrams:               &diagrams,
		DiagramFreeSections:    &diagramFree,
	}
	if m.DensestBlock != nil {
		out.DensestBlock = &cogloadDensestDiagrammableBlockJSON{
			Score:                  m.DensestBlock.Score,
			Value:                  m.DensestBlock.Value,
			ControlFlowUnits:       m.DensestBlock.ControlFlowUnits,
			StateTransitionUnits:   m.DensestBlock.StateTransitionUnits,
			EntityInteractionUnits: m.DensestBlock.EntityInteractionUnits,
			Line:                   m.DensestBlock.Line,
			Text:                   m.DensestBlock.Text,
		}
	}
	if m.DensestSection != nil {
		out.DensestSection = &cogloadDensestDiagrammableSectionJSON{
			Title:    m.DensestSection.Title,
			Line:     m.DensestSection.Line,
			Score:    m.DensestSection.Score,
			Value:    m.DensestSection.Value,
			Diagrams: m.DensestSection.Diagrams,
		}
	}
	return out
}

func newCogloadSectionDiagrammableProseJSON(m cogload.DiagrammableProseDensity) cogloadSectionDiagrammableProseJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadSectionDiagrammableProseJSON{Status: "unavailable", Reason: &reason}
	}
	value, score, rawScore := m.Value, m.Score, m.RawScore
	cf, st, ei, diagrams := m.ControlFlowUnits, m.StateTransitionUnits, m.EntityInteractionUnits, m.Diagrams
	return cogloadSectionDiagrammableProseJSON{
		Status:                 "ok",
		Value:                  &value,
		Score:                  &score,
		RawScore:               &rawScore,
		ControlFlowUnits:       &cf,
		StateTransitionUnits:   &st,
		EntityInteractionUnits: &ei,
		Diagrams:               &diagrams,
	}
}

func newCogloadBlockDiagrammableProseJSON(m cogload.BlockDiagrammableProse) cogloadBlockDiagrammableProseJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadBlockDiagrammableProseJSON{Status: "unavailable", Reason: &reason}
	}
	value, score, rawScore := m.Value, m.Score, m.RawScore
	cf, st, ei := m.ControlFlowUnits, m.StateTransitionUnits, m.EntityInteractionUnits
	return cogloadBlockDiagrammableProseJSON{
		Status:                 "ok",
		Value:                  &value,
		Score:                  &score,
		RawScore:               &rawScore,
		ControlFlowUnits:       &cf,
		StateTransitionUnits:   &st,
		EntityInteractionUnits: &ei,
	}
}

// cogloadNominalizationJSON is the Document's Nominalization Density. Top is an
// empty list when there are no Nominalizations, and densest_block is left out
// when no block has one. Untagged sentences are those the tagger could not align
// with their Words.
type cogloadNominalizationJSON struct {
	Value             float64                  `json:"value"`
	Nominalizations   int                      `json:"nominalizations"`
	Exempted          int                      `json:"exempted"`
	UntaggedSentences int                      `json:"untagged_sentences"`
	Top               []cogloadLemmaCountJSON  `json:"top"`
	DensestBlock      *cogloadDensestBlockJSON `json:"densest_block,omitempty"`
}

type cogloadLemmaCountJSON struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

type cogloadDensestBlockJSON struct {
	Line  int      `json:"line"`
	Value float64  `json:"value"`
	Words []string `json:"words"`
}

// newCogloadNominalizationJSON converts the Document's Nominalization Density.
func newCogloadNominalizationJSON(d cogload.NominalizationDensity) cogloadNominalizationJSON {
	out := cogloadNominalizationJSON{
		Value:             d.Value,
		Nominalizations:   d.Nominalizations,
		Exempted:          d.Exempted,
		UntaggedSentences: d.UntaggedSentences,
		Top:               make([]cogloadLemmaCountJSON, 0, len(d.Top)),
	}
	for _, lemma := range d.Top {
		out.Top = append(out.Top, cogloadLemmaCountJSON{Word: lemma.Lemma, Count: lemma.Count})
	}
	if block := d.DensestBlock; block != nil {
		out.DensestBlock = &cogloadDensestBlockJSON{
			Line:  block.Line,
			Value: block.Value,
			Words: append([]string{}, block.Lemmas...),
		}
	}
	return out
}

// cogloadMTLDJSON is an MTLD. Its value is present only when the status is ok.
type cogloadMTLDJSON struct {
	Status        string   `json:"status"`
	Value         *float64 `json:"value,omitempty"`
	EligibleWords int      `json:"eligible_words"`
}

// newCogloadMTLDJSON converts an MTLD, leaving out the value unless it has one.
func newCogloadMTLDJSON(m cogload.MTLD) cogloadMTLDJSON {
	out := cogloadMTLDJSON{Status: string(m.Status), EligibleWords: m.EligibleWords}
	if m.Status == cogload.MTLDOK {
		value := m.Value
		out.Value = &value
	}
	return out
}

// cogloadParagraphJSON summarises the Prose Blocks: their count, the mean Words
// per block and the longest block. An empty Document has zeros.
type cogloadParagraphJSON struct {
	Blocks int                `json:"blocks"`
	Mean   float64            `json:"mean"`
	Max    cogloadLongestJSON `json:"max"`
}

// cogloadLongestJSON is a longest Sentence or Prose Block: its Word count, start
// line and display text. An empty one has zeros and an empty text.
type cogloadLongestJSON struct {
	Words int    `json:"words"`
	Line  int    `json:"line"`
	Text  string `json:"text"`
}

type cogloadBlockActionDensityJSON struct {
	Status string   `json:"status"`
	Mean   *float64 `json:"mean,omitempty"`
	Max    *int     `json:"max,omitempty"`
	Total  *int     `json:"total,omitempty"`
	Reason *string  `json:"reason,omitempty"`
}

func newCogloadBlockActionDensityJSON(m cogload.BlockActionDensity) cogloadBlockActionDensityJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadBlockActionDensityJSON{Status: "unavailable", Reason: &reason}
	}
	mean, max, total := m.Mean, m.Max, m.Total
	return cogloadBlockActionDensityJSON{
		Status: "ok",
		Mean:   &mean,
		Max:    &max,
		Total:  &total,
	}
}

type cogloadSentenceJSON struct {
	Line               int                 `json:"line"`
	Words              int                 `json:"words"`
	Text               string              `json:"text"`
	ActionUnits        *int                `json:"action_units,omitempty"`
	InlineEnumerations *int                `json:"inline_enumerations,omitempty"`
	Entities           *[]string           `json:"entities,omitempty"`
	PrimaryEntity      string              `json:"primary_entity,omitempty"`
	Targets            *cogloadTargetsJSON `json:"targets,omitempty"`
}

type cogloadSectionJSON struct {
	Title                    string                              `json:"title"`
	Line                     int                                 `json:"line"`
	Sentences                int                                 `json:"sentences"`
	Words                    int                                 `json:"words"`
	ProseWords               int                                 `json:"prose_words"`
	Syllables                int                                 `json:"syllables"`
	MeanSentenceLength       float64                             `json:"mean_sentence_length"`
	FleschKincaidGrade       *float64                            `json:"flesch_kincaid_grade,omitempty"`
	MTLD                     cogloadMTLDJSON                     `json:"mtld"`
	MeanTUnitLength          cogloadMeanTUnitJSON                `json:"mean_t_unit_length"`
	ClausesPerTUnit          cogloadClausesJSON                  `json:"clauses_per_t_unit"`
	RequirementActionDensity cogloadActionDensityJSON            `json:"requirement_action_density"`
	ListAsProse              cogloadListAsProseJSON              `json:"list_as_prose"`
	EntityLayerChurn         cogloadEntityLayerChurnJSON         `json:"entity_layer_churn"`
	Tables                   int                                 `json:"tables"`
	Diagrams                 int                                 `json:"diagrams"`
	ProseComparison          cogloadSectionProseComparisonJSON   `json:"prose_comparison"`
	DiagrammableProse        cogloadSectionDiagrammableProseJSON `json:"diagrammable_prose"`
	Targets                  *cogloadTargetsJSON                 `json:"targets,omitempty"`
}

type cogloadBlockJSON struct {
	Line                     int                               `json:"line"`
	Kind                     string                            `json:"kind"`
	Section                  int                               `json:"section"`
	Words                    int                               `json:"words"`
	NominalizationDensity    cogloadBlockNominalizationJSON    `json:"nominalization_density"`
	RequirementActionDensity cogloadBlockActionDensityJSON     `json:"requirement_action_density"`
	ListAsProse              cogloadBlockListAsProseJSON       `json:"list_as_prose"`
	EntityLayerChurn         cogloadBlockEntityLayerChurnJSON  `json:"entity_layer_churn"`
	ProseComparison          cogloadBlockProseComparisonJSON   `json:"prose_comparison"`
	DiagrammableProse        cogloadBlockDiagrammableProseJSON `json:"diagrammable_prose"`
	Targets                  *cogloadTargetsJSON               `json:"targets,omitempty"`
	Sentences                []cogloadSentenceJSON             `json:"sentences"`
}

// cogloadBlockNominalizationJSON is a block's Nominalization Density. Its value
// is present only when the status is ok.
type cogloadBlockNominalizationJSON struct {
	Status string   `json:"status"`
	Value  *float64 `json:"value,omitempty"`
}

// newCogloadBlockNominalizationJSON converts a block's Nominalization Density,
// leaving out the value unless it has one.
func newCogloadBlockNominalizationJSON(n cogload.BlockNominalization) cogloadBlockNominalizationJSON {
	out := cogloadBlockNominalizationJSON{Status: string(n.Status)}
	if n.Status == cogload.NominalizationOK {
		value := n.Value
		out.Value = &value
	}
	return out
}

// writeCogloadJSON prints the report as one JSON object. Empty lists print as
// [] rather than null.
func writeCogloadJSON(out io.Writer, report cogload.Report, sets []vocabulary.Set, prefs preferences.PreferencesPayload) error {
	if prefs.Files == nil {
		prefs.Files = []preferences.File{}
	}
	if prefs.Targets == nil {
		prefs.Targets = map[string]any{}
	}
	longest := report.LongestSentence()
	paragraphs := report.ParagraphLength()
	payload := cogloadJSON{
		Preferences: prefs,
		Document: cogloadDocumentJSON{
			Words:              report.Words,
			Sentences:          report.Sentences,
			ProseWords:         report.ProseWords,
			Syllables:          report.Syllables,
			MeanSentenceLength: report.MeanSentenceLength(),
			FleschKincaidGrade: fkGradePtr(report.HasFleschKincaidGrade(), report.FleschKincaidGrade()),
			MaxSentenceLength: cogloadLongestJSON{
				Words: longest.Words,
				Line:  longest.Line,
				Text:  longest.Text,
			},
			ParagraphLength: cogloadParagraphJSON{
				Blocks: paragraphs.Blocks,
				Mean:   paragraphs.Mean,
				Max: cogloadLongestJSON{
					Words: paragraphs.Max.Words,
					Line:  paragraphs.Max.Line,
					Text:  paragraphs.Max.Text,
				},
			},
			MTLD:                     newCogloadMTLDJSON(report.MTLD),
			NominalizationDensity:    newCogloadNominalizationJSON(report.NominalizationDensity),
			MeanTUnitLength:          newCogloadMeanTUnitJSON(report.MeanTUnitLength),
			ClausesPerTUnit:          newCogloadClausesJSON(report.ClausesPerTUnit),
			RequirementActionDensity: newCogloadActionDensityJSON(report.RequirementActionDensity),
			ListAsProse:              newCogloadListAsProseJSON(report.ListAsProse),
			EntityLayerChurn:         newCogloadEntityLayerChurnJSON(report.EntityLayerChurn),
			Tables:                   report.Tables,
			Diagrams:                 report.Diagrams,
			DiagramFreeSections:      report.DiagramFreeSections,
			ProseComparison:          newCogloadProseComparisonJSON(report.ProseComparison),
			DiagrammableProse:        newCogloadDiagrammableProseJSON(report.DiagrammableProse),
		},
		Vocabulary: cogloadVocabularyJSON{Sets: make([]cogloadSetJSON, 0, len(sets))},
		Sections:   make([]cogloadSectionJSON, 0, len(report.Sections)),
		Blocks:     make([]cogloadBlockJSON, 0, len(report.Blocks)),
	}
	payload.Document.Targets = documentTargets(prefs, &payload.Document)
	if m := report.MeanTUnitLength; m.Available {
		tunits, clauses, fragments := m.TUnits, m.Clauses, m.FragmentsExcluded
		payload.Document.TUnits = &tunits
		payload.Document.Clauses = &clauses
		payload.Document.FragmentsExcluded = &fragments
	}
	for _, set := range sets {
		payload.Vocabulary.Sets = append(payload.Vocabulary.Sets, cogloadSetJSON{
			Name:   set.Name,
			Source: string(set.Source),
			Path:   set.Path,
			Mode:   string(set.Mode),
		})
	}
	for _, section := range report.Sections {
		sectionJSON := cogloadSectionJSON{
			Title:                    section.Title,
			Line:                     section.Line,
			Sentences:                section.Sentences,
			Words:                    section.Words,
			ProseWords:               section.ProseWords,
			Syllables:                section.Syllables,
			MeanSentenceLength:       section.MeanSentenceLength(),
			FleschKincaidGrade:       fkGradePtr(section.HasFleschKincaidGrade(), section.FleschKincaidGrade()),
			MTLD:                     newCogloadMTLDJSON(section.MTLD),
			MeanTUnitLength:          newCogloadMeanTUnitJSON(section.MeanTUnitLength),
			ClausesPerTUnit:          newCogloadClausesJSON(section.ClausesPerTUnit),
			RequirementActionDensity: newCogloadActionDensityJSON(section.RequirementActionDensity),
			ListAsProse:              newCogloadListAsProseJSON(section.ListAsProse),
			EntityLayerChurn:         newCogloadEntityLayerChurnJSON(section.EntityLayerChurn),
			Tables:                   section.Tables,
			Diagrams:                 section.Diagrams,
			ProseComparison:          newCogloadSectionProseComparisonJSON(section.ProseComparison),
			DiagrammableProse:        newCogloadSectionDiagrammableProseJSON(section.DiagrammableProse),
		}
		sectionJSON.Targets = sectionTargets(prefs, &sectionJSON)
		payload.Sections = append(payload.Sections, sectionJSON)
	}
	for _, block := range report.Blocks {
		blockJSON := cogloadBlockJSON{
			Line:                     block.Line,
			Kind:                     string(block.Kind),
			Section:                  block.Section,
			Words:                    block.Words,
			NominalizationDensity:    newCogloadBlockNominalizationJSON(block.Nominalization),
			RequirementActionDensity: newCogloadBlockActionDensityJSON(block.ActionDensity),
			ListAsProse:              newCogloadBlockListAsProseJSON(block.ListAsProse),
			Sentences:                make([]cogloadSentenceJSON, 0, len(block.Sentences)),
			EntityLayerChurn:         newCogloadBlockEntityLayerChurnJSON(block.EntityLayerChurn),
			ProseComparison:          newCogloadBlockProseComparisonJSON(block.ProseComparison),
			DiagrammableProse:        newCogloadBlockDiagrammableProseJSON(block.DiagrammableProse),
		}
		blockJSON.Targets = blockTargets(prefs, &blockJSON)
		for _, sentence := range block.Sentences {
			text := sentence.Text
			var actionUnits *int
			if block.ActionDensity.Available {
				value := sentence.ActionUnits
				actionUnits = &value
			}
			var inlineEnumerations *int
			if block.ListAsProse.Available {
				value := len(sentence.InlineEnumerations)
				inlineEnumerations = &value
			}
			var entities *[]string
			if block.EntityLayerChurn.Available {
				value := append([]string{}, sentence.Entities...)
				entities = &value
			}
			blockJSON.Sentences = append(blockJSON.Sentences, cogloadSentenceJSON{
				Line:               sentence.Line,
				Words:              len(sentence.Words),
				Text:               text,
				ActionUnits:        actionUnits,
				InlineEnumerations: inlineEnumerations,
				Entities:           entities,
				PrimaryEntity:      sentence.PrimaryEntity,
				Targets:            sentenceTargets(prefs, len(sentence.Words), actionUnits),
			})
		}
		payload.Blocks = append(payload.Blocks, blockJSON)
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

// Target fields follow the canonical metric order. Pointers omit unset leaves
// and composite objects without conflating an unmeasurable value with zero.
type cogloadTargetJSON[T int64 | float64] struct {
	Target T      `json:"target"`
	Diff   *T     `json:"diff,omitempty"`
	Source string `json:"source,omitempty"`
}

type cogloadParagraphTargetsJSON struct {
	Mean *cogloadTargetJSON[float64] `json:"mean,omitempty"`
	Max  *cogloadTargetJSON[int64]   `json:"max,omitempty"`
}

type cogloadChurnTargetsJSON struct {
	MeanDistinctEntities *cogloadTargetJSON[float64] `json:"mean_distinct_entities,omitempty"`
	TransitionRate       *cogloadTargetJSON[float64] `json:"transition_rate,omitempty"`
}

type cogloadTargetsJSON struct {
	MeanSentenceLength       *cogloadTargetJSON[float64]  `json:"mean_sentence_length,omitempty"`
	FleschKincaidGrade       *cogloadTargetJSON[float64]  `json:"flesch_kincaid_grade,omitempty"`
	MaxSentenceLength        *cogloadTargetJSON[int64]    `json:"max_sentence_length,omitempty"`
	ParagraphLength          *cogloadParagraphTargetsJSON `json:"paragraph_length,omitempty"`
	MTLD                     *cogloadTargetJSON[float64]  `json:"mtld,omitempty"`
	NominalizationDensity    *cogloadTargetJSON[float64]  `json:"nominalization_density,omitempty"`
	MeanTUnitLength          *cogloadTargetJSON[float64]  `json:"mean_t_unit_length,omitempty"`
	ClausesPerTUnit          *cogloadTargetJSON[float64]  `json:"clauses_per_t_unit,omitempty"`
	RequirementActionDensity *cogloadTargetJSON[float64]  `json:"requirement_action_density,omitempty"`
	ListAsProse              *cogloadTargetJSON[float64]  `json:"list_as_prose,omitempty"`
	EntityLayerChurn         *cogloadChurnTargetsJSON     `json:"entity_layer_churn,omitempty"`
	ProseComparison          *cogloadTargetJSON[float64]  `json:"prose_comparison,omitempty"`
	DiagrammableProse        *cogloadTargetJSON[float64]  `json:"diagrammable_prose,omitempty"`
}

type cogloadTargetBuilder struct {
	prefs      preferences.PreferencesPayload
	document   bool
	hasTargets bool
}

func (b *cogloadTargetBuilder) float(key string, measured *float64) *cogloadTargetJSON[float64] {
	target, ok := b.prefs.Get(key)
	if !ok {
		return nil
	}
	value, ok := target.FloatValue()
	if !ok {
		return nil
	}
	if value == 0 {
		value = 0
	}
	out := &cogloadTargetJSON[float64]{Target: value}
	if b.document {
		out.Source = target.Source
	}
	if measured != nil {
		diff := preferences.FloatDiff(*measured, value)
		out.Diff = &diff
	}
	b.hasTargets = true
	return out
}

func (b *cogloadTargetBuilder) integer(key string, measured int) *cogloadTargetJSON[int64] {
	target, ok := b.prefs.Get(key)
	if !ok {
		return nil
	}
	value, ok := target.IntValue()
	if !ok {
		return nil
	}
	diff := preferences.IntDiff(measured, value)
	out := &cogloadTargetJSON[int64]{Target: value, Diff: &diff}
	if b.document {
		out.Source = target.Source
	}
	b.hasTargets = true
	return out
}

func (b *cogloadTargetBuilder) churn(mean, rate *float64) *cogloadChurnTargetsJSON {
	out := cogloadChurnTargetsJSON{
		MeanDistinctEntities: b.float("entity_layer_churn.mean_distinct_entities", mean),
		TransitionRate:       b.float("entity_layer_churn.transition_rate", rate),
	}
	if out.MeanDistinctEntities == nil && out.TransitionRate == nil {
		return nil
	}
	return &out
}

func (b *cogloadTargetBuilder) result(targets cogloadTargetsJSON) *cogloadTargetsJSON {
	if !b.hasTargets {
		return nil
	}
	return &targets
}

func documentTargets(prefs preferences.PreferencesPayload, doc *cogloadDocumentJSON) *cogloadTargetsJSON {
	if len(prefs.Targets) == 0 {
		return nil
	}
	b := cogloadTargetBuilder{prefs: prefs, document: true}
	out := cogloadTargetsJSON{
		MeanSentenceLength:       b.float("mean_sentence_length", &doc.MeanSentenceLength),
		FleschKincaidGrade:       b.float("flesch_kincaid_grade", doc.FleschKincaidGrade),
		MaxSentenceLength:        b.integer("max_sentence_length", doc.MaxSentenceLength.Words),
		MTLD:                     b.float("mtld", doc.MTLD.Value),
		NominalizationDensity:    b.float("nominalization_density", &doc.NominalizationDensity.Value),
		MeanTUnitLength:          b.float("mean_t_unit_length", doc.MeanTUnitLength.Value),
		ClausesPerTUnit:          b.float("clauses_per_t_unit", doc.ClausesPerTUnit.Value),
		RequirementActionDensity: b.float("requirement_action_density", doc.RequirementActionDensity.Value),
		ListAsProse:              b.float("list_as_prose", doc.ListAsProse.Value),
		EntityLayerChurn:         b.churn(doc.EntityLayerChurn.MeanDistinctEntities, doc.EntityLayerChurn.TransitionRate),
		ProseComparison:          b.float("prose_comparison", &doc.ProseComparison.Value),
		DiagrammableProse:        b.float("diagrammable_prose", doc.DiagrammableProse.Value),
	}
	paragraph := cogloadParagraphTargetsJSON{
		Mean: b.float("paragraph_length.mean", &doc.ParagraphLength.Mean),
		Max:  b.integer("paragraph_length.max", doc.ParagraphLength.Max.Words),
	}
	if paragraph.Mean != nil || paragraph.Max != nil {
		out.ParagraphLength = &paragraph
	}
	return b.result(out)
}

func sectionTargets(prefs preferences.PreferencesPayload, section *cogloadSectionJSON) *cogloadTargetsJSON {
	if len(prefs.Targets) == 0 {
		return nil
	}
	b := cogloadTargetBuilder{prefs: prefs}
	out := cogloadTargetsJSON{
		MeanSentenceLength:       b.float("mean_sentence_length", &section.MeanSentenceLength),
		FleschKincaidGrade:       b.float("flesch_kincaid_grade", section.FleschKincaidGrade),
		MTLD:                     b.float("mtld", section.MTLD.Value),
		MeanTUnitLength:          b.float("mean_t_unit_length", section.MeanTUnitLength.Value),
		ClausesPerTUnit:          b.float("clauses_per_t_unit", section.ClausesPerTUnit.Value),
		RequirementActionDensity: b.float("requirement_action_density", section.RequirementActionDensity.Value),
		ListAsProse:              b.float("list_as_prose", section.ListAsProse.Value),
		EntityLayerChurn:         b.churn(section.EntityLayerChurn.MeanDistinctEntities, section.EntityLayerChurn.TransitionRate),
		ProseComparison:          b.float("prose_comparison", &section.ProseComparison.Value),
		DiagrammableProse:        b.float("diagrammable_prose", section.DiagrammableProse.Value),
	}
	return b.result(out)
}

func blockTargets(prefs preferences.PreferencesPayload, block *cogloadBlockJSON) *cogloadTargetsJSON {
	if len(prefs.Targets) == 0 {
		return nil
	}
	b := cogloadTargetBuilder{prefs: prefs}
	var distinct *float64
	if block.EntityLayerChurn.DistinctEntities != nil {
		value := float64(*block.EntityLayerChurn.DistinctEntities)
		distinct = &value
	}
	out := cogloadTargetsJSON{
		NominalizationDensity:    b.float("nominalization_density", block.NominalizationDensity.Value),
		RequirementActionDensity: b.float("requirement_action_density", block.RequirementActionDensity.Mean),
		EntityLayerChurn:         b.churn(distinct, block.EntityLayerChurn.TransitionRate),
		ProseComparison:          b.float("prose_comparison", &block.ProseComparison.Value),
		DiagrammableProse:        b.float("diagrammable_prose", block.DiagrammableProse.Value),
	}
	if maxTarget := b.integer("paragraph_length.max", block.Words); maxTarget != nil {
		out.ParagraphLength = &cogloadParagraphTargetsJSON{Max: maxTarget}
	}
	return b.result(out)
}

func sentenceTargets(prefs preferences.PreferencesPayload, words int, actionUnits *int) *cogloadTargetsJSON {
	if len(prefs.Targets) == 0 {
		return nil
	}
	b := cogloadTargetBuilder{prefs: prefs}
	var action *float64
	if actionUnits != nil {
		value := float64(*actionUnits)
		action = &value
	}
	out := cogloadTargetsJSON{
		MaxSentenceLength:        b.integer("max_sentence_length", words),
		RequirementActionDensity: b.float("requirement_action_density", action),
	}
	return b.result(out)
}
