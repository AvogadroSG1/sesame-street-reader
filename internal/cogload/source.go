package cogload

import (
	"bytes"
	"sort"
	"strings"
)

// frontMatterDelimiter opens and closes a YAML front matter block.
const frontMatterDelimiter = "---"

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

// frontMatterEnd returns the offset just past the closing delimiter line of
// front matter at the top of source, or 0 when there is none.
func frontMatterEnd(source []byte) int {
	line, next := splitLine(source)
	if !isDelimiter(line) {
		return 0
	}
	for next < len(source) {
		line, after := splitLine(source[next:])
		if isDelimiter(line) {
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

func isDelimiter(line []byte) bool {
	return strings.TrimRight(string(line), " \t\r") == frontMatterDelimiter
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

// firstNonBlankFrom returns the first line at or after line that has text. It
// returns the last line when no line qualifies.
func (l lineIndex) firstNonBlankFrom(line int) int {
	for ; line < len(l.starts); line++ {
		if l.text(line) != "" {
			return line
		}
	}
	return len(l.starts)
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
