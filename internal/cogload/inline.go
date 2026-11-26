package cogload

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	fast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/util"
)

// charRefPattern matches a character reference: a numeric one such as &#46; or
// &#x2E;, or a named one such as &nbsp;. Whether it is a real reference is
// settled by resolveCharRef.
var charRefPattern = regexp.MustCompile(`&(?:#[xX][0-9a-fA-F]{1,6}|#[0-9]{1,7}|[A-Za-z][A-Za-z0-9]{1,31});`)

// segmentKind says how a piece of inline text is read.
type segmentKind int

const (
	// segmentProse is ordinary text, including link text and line breaks.
	segmentProse segmentKind = iota
	// segmentCode is the content of a Code Span. It is always one Word.
	segmentCode
	// segmentURL is a bare URL or an autolink. It is always one Word.
	segmentURL
)

// breakTags are raw HTML tags that separate Words. Other inline HTML is
// transparent, so foo<b>bar</b> is one Word.
var breakTags = keySet("br", "hr", "img", "p", "div")

// segment is one piece of the visible inline text of a block. offset is the
// byte offset in the source where the piece starts.
type segment struct {
	text   string
	offset int
	kind   segmentKind
}

// blockSegments returns the visible inline text of a block in reading order.
// Emphasis is transparent, link text is prose and the destination is dropped.
// Images and <br>-style raw HTML are word breaks. Other raw HTML, and footnote
// references, contribute nothing.
func blockSegments(block ast.Node, src []byte) []segment {
	r := &inlineReader{src: src}
	if lines := block.Lines(); lines.Len() > 0 {
		r.pos = lines.At(0).Start
	}
	r.children(block)
	return r.segments
}

// inlineReader collects segments. pos is the source offset just after the last
// text read, which places nodes that carry no segment of their own.
type inlineReader struct {
	src      []byte
	pos      int
	segments []segment
}

func (r *inlineReader) children(n ast.Node) {
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		r.node(child)
	}
}

func (r *inlineReader) node(n ast.Node) {
	switch node := n.(type) {
	case *ast.Text:
		r.pos = node.Segment.Stop
		r.prose(node.Segment.Value(r.src), node.Segment.Start)
		if node.SoftLineBreak() || node.HardLineBreak() {
			r.add(segmentProse, " ", r.pos)
		}
	case *ast.String:
		r.add(segmentProse, string(node.Value), r.pos)
	case *ast.CodeSpan:
		r.codeSpan(node)
	case *ast.AutoLink:
		label := string(node.Label(r.src))
		offset := r.pos
		if i := bytes.Index(r.src[r.pos:], []byte(label)); i >= 0 {
			offset += i
		}
		r.add(segmentURL, label, offset)
		r.pos = offset + len(label)
	case *ast.Image:
		r.add(segmentProse, " ", r.pos)
	case *ast.RawHTML:
		r.rawHTML(node)
	case *fast.FootnoteLink, *fast.FootnoteBacklink:
		// A footnote reference contributes nothing to the visible text.
	default:
		r.children(node)
	}
}

// rawHTML adds a word break for a <br>-style tag and nothing for other tags.
func (r *inlineReader) rawHTML(node *ast.RawHTML) {
	var raw strings.Builder
	for i := range node.Segments.Len() {
		piece := node.Segments.At(i)
		raw.Write(piece.Value(r.src))
		r.pos = piece.Stop
	}
	if breakTags[rawHTMLTagName(raw.String())] {
		r.add(segmentProse, " ", r.pos)
	}
}

// rawHTMLTagName returns the lowercase name of an HTML tag, such as "br" for
// "<br/>" or "</br>". It returns "" for text that is not a tag name.
func rawHTMLTagName(raw string) string {
	s := strings.TrimPrefix(raw, "<")
	s = strings.TrimPrefix(s, "/")
	end := 0
	for end < len(s) && (s[end] >= 'a' && s[end] <= 'z' || s[end] >= 'A' && s[end] <= 'Z' || s[end] >= '0' && s[end] <= '9') {
		end++
	}
	return strings.ToLower(s[:end])
}

// codeSpan adds the content of a Code Span as one segment. Line breaks inside
// the span become spaces, and a span with no content adds nothing.
func (r *inlineReader) codeSpan(span *ast.CodeSpan) {
	var content strings.Builder
	offset := -1
	for child := span.FirstChild(); child != nil; child = child.NextSibling() {
		text, ok := child.(*ast.Text)
		if !ok {
			continue
		}
		if offset < 0 {
			offset = text.Segment.Start
		}
		r.pos = text.Segment.Stop
		content.Write(text.Segment.Value(r.src))
		if text.SoftLineBreak() || text.HardLineBreak() {
			content.WriteByte(' ')
		}
	}
	if offset < 0 {
		offset = r.pos
	}
	r.add(segmentCode, strings.Join(strings.Fields(content.String()), " "), offset)
}

// prose adds prose read from the source at offset. A character reference that
// resolves is replaced by the characters it stands for. Each of those characters
// is a segment of its own that starts at the reference, so every segment still
// maps byte for byte onto the source it was read from. A reference that does not
// resolve, such as &notareference;, is kept as written.
func (r *inlineReader) prose(raw []byte, offset int) {
	last := 0
	for _, m := range charRefPattern.FindAllIndex(raw, -1) {
		r.add(segmentProse, string(raw[last:m[0]]), offset+last)
		ref := raw[m[0]:m[1]]
		if resolved := resolveCharRef(ref); resolved != nil {
			for _, ch := range string(resolved) {
				r.add(segmentProse, string(ch), offset+m[0])
			}
		} else {
			r.add(segmentProse, string(ref), offset+m[0])
		}
		last = m[1]
	}
	r.add(segmentProse, string(raw[last:]), offset+last)
}

// resolveCharRef returns the characters a character reference stands for, or nil
// when ref is not a known reference. It uses the rules of goldmark, which follows
// CommonMark: named references come from the HTML5 table.
func resolveCharRef(ref []byte) []byte {
	var resolved []byte
	if ref[1] == '#' {
		resolved = util.ResolveNumericReferences(ref)
	} else {
		resolved = util.ResolveEntityNames(ref)
	}
	if bytes.Equal(resolved, ref) {
		return nil
	}
	return resolved
}

func (r *inlineReader) add(kind segmentKind, text string, offset int) {
	if text == "" {
		return
	}
	r.segments = append(r.segments, segment{text: text, offset: offset, kind: kind})
}

// segmentsText joins the visible text of segments, with runs of whitespace
// collapsed to one space. It gives a heading its title.
func segmentsText(segments []segment) string {
	var b strings.Builder
	for _, s := range segments {
		b.WriteString(s.text)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
