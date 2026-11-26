package cogload

import (
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
)

// visibleText returns the text a reader sees in an inline subtree. Each line
// break becomes a space, so words on separate lines stay separate. Image alt
// text is left out because it is not shown as text.
func visibleText(n ast.Node, src []byte) string {
	var b strings.Builder
	writeVisibleText(&b, n, src)
	return b.String()
}

func writeVisibleText(b *strings.Builder, n ast.Node, src []byte) {
	switch node := n.(type) {
	case *ast.Text:
		b.Write(node.Segment.Value(src))
		if node.SoftLineBreak() || node.HardLineBreak() {
			b.WriteByte(' ')
		}
		return
	case *ast.String:
		b.Write(node.Value)
		return
	case *ast.AutoLink:
		b.Write(node.Label(src))
		return
	case *ast.Image:
		return
	}
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		writeVisibleText(b, child, src)
	}
}

// countWords counts Words in visible text. For this slice a Word is a
// whitespace-separated token with at least one letter or digit. Later slices
// replace this rule with the full Word definition from CONTEXT.md.
func countWords(text string) int {
	count := 0
	for _, token := range strings.Fields(text) {
		if strings.ContainsFunc(token, isWordRune) {
			count++
		}
	}
	return count
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
