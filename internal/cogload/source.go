package cogload

import (
	"bytes"
	"regexp"
	"sort"
	"strings"
)

// emptyHeadingPattern matches a line that is an ATX heading with no text, such
// as "#" or "## ##", optionally inside blockquotes or list items.
var emptyHeadingPattern = regexp.MustCompile(
	`^(?:(?:>|[-*+]|[0-9]+[.)])[ \t]*)*#{1,6}(?:[ \t]+#+)?[ \t]*$`)

// blankFrontMatter returns a copy of source in which a YAML front matter block
// at the top is replaced by spaces. Newlines are kept, so every line keeps its
// number. Source without front matter is returned unchanged.
func blankFrontMatter(source []byte) []byte {
	end := frontMatterEnd(source)
	if end == 0 {
		return source
	}
	blanked := bytes.Clone(source)
	for i := range end {
		if blanked[i] != '\n' {
			blanked[i] = ' '
		}
	}
	return blanked
}

// frontMatterEnd returns the offset just past the closing line of front matter
// at the top of source, or 0 when there is none. Front matter opens with a
// "---" line that is line 1 and is followed by a non-blank line. It closes with
// "---" or "...".
func frontMatterEnd(source []byte) int {
	opener, next := splitLine(source)
	if lineText(opener) != "---" || next >= len(source) {
		return 0
	}
	if first, _ := splitLine(source[next:]); strings.TrimSpace(string(first)) == "" {
		return 0
	}
	for next < len(source) {
		line, after := splitLine(source[next:])
		if closer := lineText(line); closer == "---" || closer == "..." {
			return next + after
		}
		next += after
	}
	return 0
}

// splitLine returns the first line of b without its newline, and the offset
// where the next line starts.
func splitLine(b []byte) (line []byte, next int) {
	if i := bytes.IndexByte(b, '\n'); i >= 0 {
		return b[:i], i + 1
	}
	return b, len(b)
}

// lineText returns a line without trailing whitespace, for comparing delimiters.
func lineText(line []byte) string {
	return strings.TrimRight(string(line), " \t\r")
}

// lineIndex maps byte offsets in a source to 1-based line numbers.
type lineIndex struct {
	src    []byte
	starts []int // byte offset where each line starts
}

func indexLines(src []byte) lineIndex {
	starts := []int{0}
	for i, b := range src {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return lineIndex{src: src, starts: starts}
}

// lineOf returns the 1-based line that holds the byte at offset.
func (l lineIndex) lineOf(offset int) int {
	return sort.Search(len(l.starts), func(i int) bool { return l.starts[i] > offset })
}

// emptyHeadingFrom returns the first line at or after from that is an empty
// ATX heading. Thematic breaks, empty code blocks and blank lines before the
// heading are skipped. It returns from when no line qualifies.
func (l lineIndex) emptyHeadingFrom(from int) int {
	for line := from; line <= len(l.starts); line++ {
		if emptyHeadingPattern.MatchString(l.text(line)) {
			return line
		}
	}
	return from
}

// text returns the trimmed text of a 1-based line.
func (l lineIndex) text(line int) string {
	start := l.starts[line-1]
	end := len(l.src)
	if line < len(l.starts) {
		end = l.starts[line]
	}
	return strings.TrimSpace(string(l.src[start:end]))
}
