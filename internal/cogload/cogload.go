// Package cogload measures the Cognitive Load Reading and Writing Metrics. This
// package finds the Prose Blocks, Sections, Sentences and Words of a Markdown
// document, then measures the metrics over them.
package cogload

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	fast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"

	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

// BlockKind names the kind of a Prose Block.
type BlockKind string

const (
	// KindParagraph is a paragraph that is not inside a list item. A paragraph
	// inside a blockquote is a KindParagraph.
	KindParagraph BlockKind = "paragraph"
	// KindListItem is the text of a list item. A list item that holds several
	// paragraphs yields one KindListItem block per paragraph.
	KindListItem BlockKind = "list_item"
)

// Report is the measurement of one Markdown document.
type Report struct {
	// Words is the number of Words in all Prose Blocks.
	Words int
	// Sentences is the number of Sentences in all Prose Blocks.
	Sentences int
	// Syllables is the number of syllables in all ordinary prose Words
	// (WordKindWord) in all Prose Blocks.
	Syllables int
	// ProseWords is the number of ordinary prose Words (WordKindWord) in all
	// Prose Blocks.
	ProseWords int
	// Sections lists the Sections in document order.
	Sections []Section
	// Blocks lists the Prose Blocks in document order.
	Blocks []Block
	// MTLD is the lexical diversity of all eligible Words in the Document.
	MTLD MTLD
	// NominalizationDensity is the Nominalization Density of the Document.
	NominalizationDensity NominalizationDensity
	// MeanTUnitLength is the Mean T-Unit Length of the Document.
	MeanTUnitLength MeanTUnitLength
	// ClausesPerTUnit is the Clauses per T-Unit of the Document, with its densest T-unit.
	ClausesPerTUnit ClausesPerTUnit
	// RequirementActionDensity is the mean number of Action Units per Sentence.
	RequirementActionDensity RequirementActionDensity
	// ListAsProse is the share of Sentences containing inline enumerations.
	ListAsProse ListAsProse
	// EntityLayerChurn measures distinct Entities and transitions between their primary mentions.
	EntityLayerChurn EntityLayerChurn
	// Tables is the number of Markdown tables in the Document.
	Tables int
	// Diagrams is the number of existing visual diagrams in the Document.
	Diagrams int
	// DiagramFreeSections is the number of prose-bearing Sections (Words > 0)
	// with no existing visual diagrams (Diagrams == 0).
	DiagramFreeSections int
	// ProseComparison measures Prose Comparison & Pseudo-Table Density for the Document.
	ProseComparison ProseComparisonDensity
	// DiagrammableProse measures Diagrammable Prose Density for the Document.
	DiagrammableProse DiagrammableProseDensity
	// SyntaxCapabilities reports the sidecar models available during parsing.
	SyntaxCapabilities SyntaxCapabilities
}

// Section is the Prose Blocks directly under one heading.
type Section struct {
	// Title is the heading text, or "" for the untitled Section.
	Title string
	// Line is the 1-based line of the heading, or 1 for the untitled Section.
	Line int
	// Sentences is the number of Sentences in the Section.
	Sentences int
	// Words is the number of Words in the Section.
	Words int
	// Syllables is the number of syllables in all ordinary prose Words
	// (WordKindWord) in the Section.
	Syllables int
	// ProseWords is the number of ordinary prose Words (WordKindWord) in the
	// Section.
	ProseWords int
	// MTLD is the lexical diversity of the Section's eligible Words.
	MTLD MTLD
	// MeanTUnitLength is the Mean T-Unit Length of the Section.
	MeanTUnitLength MeanTUnitLength
	// RequirementActionDensity is the mean number of Action Units per Sentence.
	RequirementActionDensity RequirementActionDensity
	// ClausesPerTUnit is the Clauses per T-Unit of the Section. Its Densest is nil.
	ClausesPerTUnit ClausesPerTUnit
	// ListAsProse is the share of Sentences containing inline enumerations.
	ListAsProse ListAsProse
	// EntityLayerChurn measures distinct Entities and primary Entity transitions in the Section.
	EntityLayerChurn EntityLayerChurn
	// Tables is the number of Markdown tables in the Section.
	Tables int
	// Diagrams is the number of existing visual diagrams in the Section.
	Diagrams int
	// ProseComparison measures Prose Comparison & Pseudo-Table Density for the Section.
	ProseComparison ProseComparisonDensity
	// DiagrammableProse measures Diagrammable Prose Density for the Section.
	DiagrammableProse DiagrammableProseDensity
}

// Block is one Prose Block.
type Block struct {
	// Line is the 1-based line of the original file where the block's text starts.
	Line int
	// Kind is the kind of the block.
	Kind BlockKind
	// Section is the index into Report.Sections of the Section holding the block.
	Section int
	// Words is the number of Words in the block.
	Words int
	// Sentences lists the Sentences of the block in order.
	Sentences []Sentence
	// Nominalization is the Nominalization Density of the block.
	Nominalization BlockNominalization
	// ActionDensity is the Action Unit mean and maximum for this Prose Block.
	ActionDensity BlockActionDensity
	// ListAsProse counts enumerated Sentences and chains in this Prose Block.
	ListAsProse BlockListAsProse
	// EntityLayerChurn counts distinct Entities and primary Entity transitions.
	EntityLayerChurn BlockEntityLayerChurn
	// ProseComparison measures Prose Comparison & Pseudo-Table Density for this Prose Block.
	ProseComparison BlockProseComparison
	// DiagrammableProse measures Diagrammable Prose Density for this Prose Block.
	DiagrammableProse BlockDiagrammableProse
	// listGroup and listItem identify sibling list items belonging to the same
	// Markdown list (0 when the block is not a list item).
	listGroup int
	listItem  int
	// opening is the block's opening Words: its whole text when it has eight
	// Words or fewer, otherwise the text up to the eighth Word followed by "…".
	opening string
}

// Sentence is a run of Words ending at a sentence ender, or at the end of its
// Prose Block.
type Sentence struct {
	// Line is the 1-based line of the original file where the Sentence starts.
	Line int
	// Text is the visible text of the Sentence.
	Text string
	// Words lists the Words of the Sentence in order.
	Words []Word
	// Fragment reports whether the syntax parser found no T-unit in the Sentence.
	// It is false when the Sentences were not parsed.
	Fragment bool
	// ActionUnits is the number of distinct action predicates found by the parser.
	ActionUnits int
	// TUnits lists the T-units of the Sentence in order. It is empty for a
	// fragment, and when the Sentences were not parsed.
	TUnits []TUnit
	// InlineEnumerations are the coordination chains found by the syntax parser.
	InlineEnumerations []InlineEnumeration
	// Entities are ordered canonical or normalized Entity names found in syntaxText.
	Entities []string
	// PrimaryEntity is the subject-aligned Entity, or the first Entity mention.
	PrimaryEntity string
	// NsubjSpan is the first independent clause's grammatical subject span.
	NsubjSpan *SyntaxSpan
	// ControlFlow holds control-flow branching, loop, and parallelism counts.
	ControlFlow ControlFlow
	// StateTransitions holds state-transition span primitives in syntaxText coordinates.
	StateTransitions StateTransitions
	// EntityInteractions holds directed predicate-argument interaction frames.
	EntityInteractions []EntityInteraction
	opening            string
	// syntaxText is the Sentence's text as the syntax parser reads it.
	syntaxText string
	// visible is the Sentence's text as written, before whitespace is collapsed.
	visible string
	// wordEnds holds the offset within visible just after each Word.
	wordEnds []int
	// syntaxAt holds, for each character of syntaxText, the span of visible it came from.
	syntaxAt []span
	// syntaxEntities are raw GLiNER spans in syntaxText coordinates.
	syntaxEntities []EntitySpan
	// entityMentions are merged Vocabulary+GLiNER spans retained until releaseSyntaxScratch.
	entityMentions []entityMention
	// immutableSpans are matched Immutable Term ranges in syntaxText character coordinates.
	immutableSpans []SyntaxSpan
	// codeSpans are masked Code Span / URL ranges in syntaxText coordinates.
	codeSpans []SyntaxSpan
	// tokenLines locates each token of the Sentence, so a T-unit's first character
	// can be placed on its source line.
	tokenLines []tokenLine
}

// Word is one countable unit of prose.
type Word struct {
	// Text is the Word as written in the visible text. A Word merged from
	// several tokens by the Vocabulary is the source text from its first token
	// to its last.
	Text string
	// Lower is Text in lowercase.
	Lower string
	// Kind is the kind of the Word. A Word matched as an Identifier has kind
	// identifier, and a Word matched as a Canonical Preferred Term variant has
	// kind word.
	Kind WordKind
	// Canonical is the lowercase Canonical Preferred Term this Word stands for,
	// or "" when it is not a variant or the term itself.
	Canonical string
	// Immutable reports whether the Word is part of an Immutable Term. Each Word
	// of an Immutable Term is a separate Word.
	Immutable bool
	// Lemma is the lowercase base form of a Word of kind word, looked up with a
	// possessive "'s" removed. It is "" for other kinds.
	Lemma string
	// POS is the Penn Treebank tag the tagger gave the Word. It is "" for a Word
	// of any kind but word, and for every Word of a Sentence whose tokens could not
	// be aligned with the Words.
	POS string
}

// Analyzer measures documents with the options it was built with.
type Analyzer struct {
	vocab            *vocabMatcher
	lemmatizer       Lemmatizer
	tagger           Tagger
	syntax           SyntaxParser
	entityVocabulary *vocabulary.Vocabulary
	// syntaxReason is why the syntax metrics are unavailable when syntax is nil.
	syntaxReason string
}

// Option configures an Analyzer built by New.
type Option func(*Analyzer)

// WithVocabulary matches the Vocabulary's Identifiers, Canonical Preferred
// Terms, Immutable Terms, and Entity names and aliases against the prose.
// A nil Vocabulary matches nothing.
func WithVocabulary(v *vocabulary.Vocabulary) Option {
	return func(a *Analyzer) {
		a.vocab = newVocabMatcher(v)
		a.entityVocabulary = v
	}
}

// WithLemmatizer sets the lemmatizer that gives each Word its Lemma. The default
// is the English dictionary. A nil Lemmatizer leaves each Lemma as the Word's
// lowercase text.
func WithLemmatizer(l Lemmatizer) Option {
	return func(a *Analyzer) {
		a.lemmatizer = l
	}
}

// New returns an Analyzer with the given options.
func New(opts ...Option) *Analyzer {
	a := &Analyzer{lemmatizer: defaultLemmatizer(), tagger: defaultTagger(), syntaxReason: defaultSyntaxReason}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// Analyze parses Markdown source and returns its Prose Blocks, Sections,
// Sentences and Words. YAML front matter at the top of the source is ignored,
// and line numbers refer to the original source. It returns an error when
// source is not valid UTF-8, or when ctx is done before the source is measured.
func (a *Analyzer) Analyze(ctx context.Context, source []byte) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	if !utf8.Valid(source) {
		return Report{}, errors.New("input is not valid UTF-8")
	}
	src := blankFrontMatter(source)
	markdown := goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Footnote))
	doc := markdown.Parser().Parse(text.NewReader(src))

	w := &walker{
		ctx:              ctx,
		vocab:            a.vocab,
		entityVocabulary: a.entityVocabulary,
		lemmatizer:       a.lemmatizer,
		tagger:           a.tagger,
		syntax:           a.syntax,
		syntaxReason:     a.syntaxReason,
		src:              src,
		lines:            indexLines(src),
		cursor:           1,
		current:          -1,
	}
	if err := ast.Walk(doc, w.visit); err != nil {
		return Report{}, err
	}
	if err := w.parseSyntax(); err != nil {
		return Report{}, err
	}
	result := w.report()
	w.releaseSyntaxScratch()
	return result, nil
}

// Analyze measures source with no options: no Vocabulary is matched. It is
// New().Analyze with a background context.
func Analyze(source []byte) (Report, error) {
	return New().Analyze(context.Background(), source)
}

// walker collects Sections and Blocks while it walks the syntax tree in
// document order.
type walker struct {
	ctx              context.Context
	vocab            *vocabMatcher
	lemmatizer       Lemmatizer
	tagger           Tagger
	syntax           SyntaxParser
	entityVocabulary *vocabulary.Vocabulary
	// syntaxReason is why the syntax metrics are unavailable, when they are not parsed.
	syntaxReason string
	// syntaxParsed reports whether every Sentence got its syntax from the parser.
	syntaxParsed bool
	// untagged counts the Sentences whose tokens could not be aligned with their Words.
	untagged int
	src      []byte
	lines    lineIndex
	// cursor is the first line after the last block placed. It locates an empty
	// heading, which goldmark gives no text segment.
	cursor int
	// current is the index of the open Section, or -1 before the first Section.
	current          int
	untitledTables   int
	untitledDiagrams int
	listGroups       map[*ast.List]int
	listItems        map[*ast.ListItem]int
	result           Report
}

func (w *walker) visit(n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering || n.Type() != ast.TypeBlock {
		return ast.WalkContinue, nil
	}
	if err := w.ctx.Err(); err != nil {
		return ast.WalkStop, err
	}
	switch node := n.(type) {
	case *fast.FootnoteList, *fast.Footnote:
		// Footnote definitions are not Prose Blocks.
		return ast.WalkSkipChildren, nil
	case *fast.Table:
		w.addTable(node)
		return ast.WalkSkipChildren, nil
	case *ast.Heading:
		w.startSection(node)
	case *ast.FencedCodeBlock:
		w.addFencedCode(node)
		return ast.WalkSkipChildren, nil
	case *ast.HTMLBlock:
		w.addHTMLBlock(node)
		return ast.WalkSkipChildren, nil
	case *ast.Paragraph, *ast.TextBlock:
		w.addBlock(node)
	default:
		if n.Lines().Len() > 0 {
			w.place(n)
		}
	}
	return ast.WalkContinue, nil
}

// startSection opens a Section for a heading. Sections do not nest, so the
// previous Section ends here. If diagrams or tables appeared before the first
// heading with no leading prose, an untitled Section is opened to hold them so
// Section.Diagrams and Section.Tables always sum to the Report's counts without
// attributing leading diagrams or tables to the first heading.
func (w *walker) startSection(heading *ast.Heading) {
	if w.current < 0 && (w.untitledDiagrams > 0 || w.untitledTables > 0) {
		w.result.Sections = append(w.result.Sections, Section{
			Title:    "",
			Line:     1,
			Tables:   w.untitledTables,
			Diagrams: w.untitledDiagrams,
		})
		w.untitledTables = 0
		w.untitledDiagrams = 0
	}
	line := w.place(heading)
	title := segmentsText(blockSegments(heading, w.src))
	w.result.Sections = append(w.result.Sections, Section{Title: title, Line: line})
	w.current = len(w.result.Sections) - 1
	diagrams, _ := inspectInlineDiagrams(heading, w.src)
	w.addDiagrams(diagrams)
}

// addTable records a Markdown table in the open Section (or defers it until
// an untitled Section opens), along with any inline diagrams inside its cells.
func (w *walker) addTable(n ast.Node) {
	w.result.Tables++
	if w.current >= 0 {
		w.result.Sections[w.current].Tables++
	} else {
		w.untitledTables++
	}
	if n.Lines().Len() > 0 {
		w.place(n)
	}
	w.addDiagrams(countTableDiagrams(n, w.src))
}

// addDiagrams records count existing visual diagrams in the open Section (or
// defers them until an untitled Section opens).
func (w *walker) addDiagrams(count int) {
	if count <= 0 {
		return
	}
	w.result.Diagrams += count
	if w.current >= 0 {
		w.result.Sections[w.current].Diagrams += count
	} else {
		w.untitledDiagrams += count
	}
}

// addFencedCode records any diagram found in a fenced code block and advances
// the cursor past it.
func (w *walker) addFencedCode(node *ast.FencedCodeBlock) {
	if node.Lines().Len() > 0 {
		w.place(node)
	}
	w.addDiagrams(fencedCodeDiagrams(node, w.src))
}

// addHTMLBlock records any <svg> or non-badge <img> diagrams in a block-level
// HTML block and advances the cursor past it.
func (w *walker) addHTMLBlock(node *ast.HTMLBlock) {
	if node.Lines().Len() > 0 {
		w.place(node)
	}
	if node.HasClosure() {
		last := node.ClosureLine
		next := w.lines.lineOf(max(last.Start, last.Stop-1)) + 1
		if next > w.cursor {
			w.cursor = next
		}
	}
	diagrams, _ := countHTMLDiagrams(htmlBlockText(node, w.src))
	w.addDiagrams(diagrams)
}

// addBlock records a Prose Block in the open Section. Prose before the first
// heading opens the untitled Section.
func (w *walker) addBlock(n ast.Node) {
	inlineDiagrams, hasVisual := inspectInlineDiagrams(n, w.src)
	tokens, visible := tokenize(blockSegments(n, w.src))
	infos := classifyTokens(tokens)
	units := buildUnits(infos, visible, w.vocab)
	sentences := splitSentences(infos, units, visible, w.lines.lineOf)
	words := 0
	for _, s := range sentences {
		words += len(s.Words)
	}
	if hasVisual && words == 0 {
		if n.Lines().Len() > 0 {
			w.place(n)
		}
		w.addDiagrams(inlineDiagrams)
		return
	}
	if w.current < 0 {
		w.result.Sections = append(w.result.Sections, Section{
			Title:    "",
			Line:     1,
			Tables:   w.untitledTables,
			Diagrams: w.untitledDiagrams,
		})
		w.untitledTables = 0
		w.untitledDiagrams = 0
		w.current = 0
	}
	w.addDiagrams(inlineDiagrams)
	kind := KindParagraph
	listGroup, listItem := 0, 0
	if item, inItem := n.Parent().(*ast.ListItem); inItem {
		kind = KindListItem
		listGroup, listItem = w.listIDs(item)
	}
	w.lemmatize(sentences)
	w.tag(sentences)
	syllables, proseWords := countSentenceSyllables(sentences)
	block := Block{
		Line:      w.place(n),
		Kind:      kind,
		Section:   w.current,
		Words:     words,
		Sentences: sentences,
		opening:   blockOpening(units, visible),
		listGroup: listGroup,
		listItem:  listItem,
	}
	w.result.Blocks = append(w.result.Blocks, block)

	section := &w.result.Sections[w.current]
	section.Sentences += len(sentences)
	section.Words += words
	section.Syllables += syllables
	section.ProseWords += proseWords
	w.result.Sentences += len(sentences)
	w.result.Words += words
	w.result.Syllables += syllables
	w.result.ProseWords += proseWords
}

func (w *walker) listIDs(item *ast.ListItem) (groupID, itemID int) {
	if w.listItems == nil {
		w.listItems = make(map[*ast.ListItem]int)
	}
	if id, ok := w.listItems[item]; ok {
		itemID = id
	} else {
		itemID = len(w.listItems) + 1
		w.listItems[item] = itemID
	}
	if list, ok := item.Parent().(*ast.List); ok {
		if w.listGroups == nil {
			w.listGroups = make(map[*ast.List]int)
		}
		if id, ok := w.listGroups[list]; ok {
			groupID = id
		} else {
			groupID = len(w.listGroups) + 1
			w.listGroups[list] = groupID
		}
	}
	return groupID, itemID
}

// lemmatize sets the Lemma of each Word of kind word in the Sentences.
func (w *walker) lemmatize(sentences []Sentence) {
	for i := range sentences {
		words := sentences[i].Words
		for j := range words {
			if words[j].Kind == WordKindWord {
				words[j].Lemma = lemmaOf(w.lemmatizer, words[j].Lower)
			}
		}
	}
}

// tag sets the POS of the Words in the Sentences, when the walker has a tagger.
func (w *walker) tag(sentences []Sentence) {
	if w.tagger == nil {
		return
	}
	for i := range sentences {
		if !tagSentence(w.tagger, sentences[i].Words) {
			w.untagged++
		}
	}
}

// place returns the 1-based line where a block's text starts and moves the
// cursor past the block. A node with no segment is an empty heading, and its
// line is found from the cursor.
func (w *walker) place(n ast.Node) int {
	segments := n.Lines()
	if segments.Len() == 0 {
		line := w.lines.emptyHeadingFrom(w.cursor)
		w.cursor = line + 1
		return line
	}
	first := segments.At(0)
	last := segments.At(segments.Len() - 1)
	w.cursor = w.lines.lineOf(max(last.Start, last.Stop-1)) + 1
	return w.lines.lineOf(first.Start)
}

// report returns the finished Report. A document with no Prose Blocks before its
// first heading has no untitled Section, and a document with no headings is
// one untitled Section.
func (w *walker) report() Report {
	if len(w.result.Sections) == 0 {
		w.result.Sections = []Section{{
			Title:    "",
			Line:     1,
			Tables:   w.untitledTables,
			Diagrams: w.untitledDiagrams,
		}}
		w.untitledTables = 0
		w.untitledDiagrams = 0
	}
	w.result.DiagramFreeSections = 0
	for _, s := range w.result.Sections {
		if s.Words > 0 && s.Diagrams == 0 {
			w.result.DiagramFreeSections++
		}
	}
	sectionTypes := make([][]string, len(w.result.Sections))
	var documentTypes []string
	for _, block := range w.result.Blocks {
		for _, sentence := range block.Sentences {
			for _, word := range sentence.Words {
				t, ok := mtldType(word)
				if !ok {
					continue
				}
				sectionTypes[block.Section] = append(sectionTypes[block.Section], t)
				documentTypes = append(documentTypes, t)
			}
		}
	}
	for i := range w.result.Sections {
		w.result.Sections[i].MTLD = measureMTLD(sectionTypes[i])
	}
	w.result.MTLD = measureMTLD(documentTypes)
	w.result.NominalizationDensity = measureNominalizations(w.result.Blocks, defaultBaseLexicon())
	w.result.NominalizationDensity.UntaggedSentences = w.untagged
	w.measureTUnits()
	w.measureActionDensity()
	w.measureListAsProse()
	w.measureEntityLayerChurn()
	w.measureProseComparison()
	w.measureDiagrammableProse()
	return w.result
}

// measureTUnits sets the Mean T-Unit Length and the Clauses per T-Unit of the
// Document and of each Section. When the Sentences were not parsed, each is
// unavailable with the reason.
func (w *walker) measureTUnits() {
	if !w.syntaxParsed {
		for i := range w.result.Sections {
			w.result.Sections[i].MeanTUnitLength = unavailableTUnits(w.syntaxReason)
			w.result.Sections[i].ClausesPerTUnit = unavailableClauses(w.syntaxReason)
		}
		w.result.MeanTUnitLength = unavailableTUnits(w.syntaxReason)
		w.result.ClausesPerTUnit = unavailableClauses(w.syntaxReason)
		return
	}
	sectionTallies := make([]tunitTally, len(w.result.Sections))
	var document tunitTally
	for _, block := range w.result.Blocks {
		for _, sentence := range block.Sentences {
			document.add(sentence)
			sectionTallies[block.Section].add(sentence)
		}
	}
	for i := range w.result.Sections {
		w.result.Sections[i].MeanTUnitLength = sectionTallies[i].metric()
		w.result.Sections[i].ClausesPerTUnit = sectionTallies[i].clausesMetric()
	}
	w.result.MeanTUnitLength = document.metric()
	w.result.ClausesPerTUnit = document.clausesMetric()
	w.result.ClausesPerTUnit.Densest = densestTUnit(w.result.Blocks)
}

// mtldType returns the type a Word counts as in MTLD, and whether the Word takes
// part at all. Identifiers, Code Spans and numbers do not. A Word that stands
// for a Canonical Preferred Term has that term as its type; any other Word has
// its lemma.
func mtldType(word Word) (string, bool) {
	if word.Kind != WordKindWord {
		return "", false
	}
	if word.Canonical != "" {
		return word.Canonical, true
	}
	if word.Lemma != "" {
		return word.Lemma, true
	}
	return word.Lower, true
}
