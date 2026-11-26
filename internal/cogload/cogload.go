// Package cogload measures the Cognitive Load Reading and Writing Metrics. This
// first slice finds the Prose Blocks and Sections of a Markdown document and
// counts their Words. The metrics themselves are added in later slices.
package cogload

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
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
	// Sections lists the Sections in document order.
	Sections []Section
	// Blocks lists the Prose Blocks in document order.
	Blocks []Block
}

// Section is the Prose Blocks directly under one heading.
type Section struct {
	// Title is the heading text, or "" for the untitled Section.
	Title string
	// Line is the 1-based line of the heading, or 1 for the untitled Section.
	Line int
	// Words is the number of Words in the Section's Prose Blocks.
	Words int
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
}

// Analyze parses Markdown source and returns its Prose Blocks and Sections.
// YAML front matter at the top of the source is ignored, and line numbers refer
// to the original source. It returns an error when source is not valid UTF-8.
func Analyze(source []byte) (Report, error) {
	if !utf8.Valid(source) {
		return Report{}, errors.New("input is not valid UTF-8")
	}
	src := blankFrontMatter(source)
	markdown := goldmark.New(goldmark.WithExtensions(extension.GFM))
	doc := markdown.Parser().Parse(text.NewReader(src))

	w := &walker{src: src, lines: indexLines(src), cursor: 1, current: -1}
	if err := ast.Walk(doc, w.visit); err != nil {
		return Report{}, err
	}
	return w.report(), nil
}

// walker collects Sections and Blocks while it walks the syntax tree in
// document order.
type walker struct {
	src   []byte
	lines lineIndex
	// cursor is the first line after the last block placed. It locates an empty
	// heading, which goldmark gives no text segment.
	cursor int
	// current is the index of the open Section, or -1 before the first Section.
	current int
	result  Report
}

func (w *walker) visit(n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering || n.Type() != ast.TypeBlock {
		return ast.WalkContinue, nil
	}
	switch node := n.(type) {
	case *ast.Heading:
		w.startSection(node)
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
// previous Section ends here.
func (w *walker) startSection(heading *ast.Heading) {
	line := w.place(heading)
	title := strings.Join(strings.Fields(visibleText(heading, w.src)), " ")
	w.result.Sections = append(w.result.Sections, Section{Title: title, Line: line})
	w.current = len(w.result.Sections) - 1
}

// addBlock records a Prose Block in the open Section. Prose before the first
// heading opens the untitled Section.
func (w *walker) addBlock(n ast.Node) {
	if w.current < 0 {
		w.result.Sections = append(w.result.Sections, Section{Title: "", Line: 1})
		w.current = 0
	}
	kind := KindParagraph
	if _, inItem := n.Parent().(*ast.ListItem); inItem {
		kind = KindListItem
	}
	words := countWords(visibleText(n, w.src))
	w.result.Blocks = append(w.result.Blocks, Block{
		Line:    w.place(n),
		Kind:    kind,
		Section: w.current,
		Words:   words,
	})
	w.result.Sections[w.current].Words += words
	w.result.Words += words
}

// place returns the 1-based line where a block's text starts and moves the
// cursor past the block.
func (w *walker) place(n ast.Node) int {
	segments := n.Lines()
	if segments.Len() == 0 {
		// An empty ATX heading such as "#" has no segment. It is the first
		// non-blank line after the previous block.
		line := w.lines.firstNonBlankFrom(w.cursor)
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
		w.result.Sections = []Section{{Title: "", Line: 1}}
	}
	return w.result
}
