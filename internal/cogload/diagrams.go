package cogload

import (
	"html"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
)

var (
	// diagramFenceLanguages lists the explicit diagram fence language tags.
	diagramFenceLanguages = keySet(
		"mermaid", "plantuml", "puml", "dot", "graphviz", "d2",
		"pikchr", "ditaa", "svgbob", "nomnoml", "erd", "vega", "vega-lite",
		"blockdiag", "seqdiag", "actdiag", "nwdiag", "wavedrom", "excalidraw",
		"drawio", "c4", "structurizr", "svg",
	)

	// asciiCandidateLanguages are fenced code block tags eligible for the strict
	// ASCII-art diagram heuristic.
	asciiCandidateLanguages = keySet("", "text", "txt", "ascii")

	// badgeHostDomains identify status and shield badge hosts excluded from diagram counts.
	badgeHostDomains = []string{
		"shields.io",
		"badgen.net",
		"badge.fury.io",
		"goreportcard.com",
		"circleci.com",
		"travis-ci.org",
		"travis-ci.com",
		"codecov.io",
		"coveralls.io",
	}

	flowArrowRe          = regexp.MustCompile(`<-+>|<=+>|─+>|<─+|-+>|<-+|==+>|<==+|[▼▲▶◀]`)
	symlinkModeArrowRe   = regexp.MustCompile(`^\s*[dlcbps-][rwxstST-]{9}[@+.]?\s+.*\S+\s+->\s+\S.*$`)
	treeSymlinkArrowRe   = regexp.MustCompile(`^\s*[│├└─ ]+\S+\s+->\s+\S.*$`)
	logPrefixArrowRe     = regexp.MustCompile(`^\s*(?:\[\s*)?(?:INFO|DEBUG|WARN|WARNING|ERROR|FATAL|TRACE)(?:\s*\])?(?:[\s:\]|-]+|$)`)
	isoLogPrefixRe       = regexp.MustCompile(`^\s*\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}`)
	codeKeywordArrowRe   = regexp.MustCompile(`(?:^|[\s(])(?:fn|func|return|let|var|const|pub|def|class|struct|type|interface|enum|impl|import)\s`)
	codeCallParenArrowRe = regexp.MustCompile(`\w\([^)]*\)`)
)

// isBadgeURL reports whether rawURL matches a known status/shield badge host or
// path pattern. Query strings and fragments are excluded from matching.
func isBadgeURL(rawURL string) bool {
	unescaped := strings.TrimSpace(html.UnescapeString(rawURL))
	if unescaped == "" {
		return false
	}
	u, err := url.Parse(unescaped)
	if err != nil {
		// Fall back to stripping query/fragment when a relative URL contains
		// characters rejected by net/url.
		pathOnly := unescaped
		if cut := strings.IndexAny(pathOnly, "?#"); cut >= 0 {
			pathOnly = pathOnly[:cut]
		}
		return isBadgePath(pathOnly)
	}
	host := strings.ToLower(u.Hostname())
	for _, domain := range badgeHostDomains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return isBadgePath(u.Path)
}

func isBadgePath(rawPath string) bool {
	lower := strings.ToLower(rawPath)
	return strings.Contains(lower, "badge.svg") ||
		strings.Contains(lower, "/badges/") ||
		strings.HasPrefix(lower, "badges/") ||
		strings.Contains(lower, "/badge/") ||
		strings.HasPrefix(lower, "badge/") ||
		strings.HasSuffix(lower, "/badge") ||
		lower == "badge"
}

// fencedCodeDiagrams returns 1 when node is an explicit diagram code fence or
// passes the strict ASCII-art heuristic, and 0 otherwise.
func fencedCodeDiagrams(node *ast.FencedCodeBlock, src []byte) int {
	lang := fenceLanguage(node, src)
	if diagramFenceLanguages[lang] {
		return 1
	}
	if asciiCandidateLanguages[lang] && isASCIIDiagram(blockLinesText(node, src)) {
		return 1
	}
	return 0
}

// fenceLanguage returns the lowercased first whitespace-delimited token of a
// fenced code block's info string, or "" when unlabeled.
func fenceLanguage(node *ast.FencedCodeBlock, src []byte) string {
	if node.Info == nil {
		return ""
	}
	fields := strings.Fields(string(node.Info.Segment.Value(src)))
	if len(fields) == 0 {
		return ""
	}
	return strings.ToLower(fields[0])
}

func blockLinesText(n ast.Node, src []byte) string {
	lines := n.Lines()
	var b strings.Builder
	for i := range lines.Len() {
		seg := lines.At(i)
		b.Write(seg.Value(src))
	}
	return b.String()
}

func htmlBlockText(node *ast.HTMLBlock, src []byte) string {
	var b strings.Builder
	lines := node.Lines()
	for i := range lines.Len() {
		seg := lines.At(i)
		b.Write(seg.Value(src))
	}
	if node.HasClosure() {
		b.Write(node.ClosureLine.Value(src))
	}
	return b.String()
}

func rawHTMLText(node *ast.RawHTML, src []byte) string {
	var b strings.Builder
	for i := range node.Segments.Len() {
		seg := node.Segments.At(i)
		b.Write(seg.Value(src))
	}
	return b.String()
}

// htmlScanner is a small state-machine HTML tokenizer that counts opening
// <svg> tags and non-badge <img> tags while skipping comments (including
// unclosed ones), raw-text elements (<script>, <style>), and attribute values.
type htmlScanner struct {
	rawTextTag string
	diagrams   int
	hasVisual  bool
}

// countHTMLDiagrams counts opening <svg> tags and non-badge <img> tags in raw
// HTML. hasVisual reports whether any <svg> or <img> tag was seen (including
// status badges).
func countHTMLDiagrams(raw string) (diagrams int, hasVisual bool) {
	var s htmlScanner
	s.scan(raw)
	return s.diagrams, s.hasVisual
}

func (s *htmlScanner) scan(raw string) {
	for i := 0; i < len(raw); {
		if s.rawTextTag != "" {
			next, closed := consumeRawText(raw, i, s.rawTextTag)
			i = next
			if closed {
				s.rawTextTag = ""
			}
			continue
		}

		lt := strings.IndexByte(raw[i:], '<')
		if lt < 0 {
			return
		}
		i += lt
		if i+1 >= len(raw) {
			return
		}

		// HTML comment (including unclosed comments).
		if strings.HasPrefix(raw[i:], "<!--") {
			end := strings.Index(raw[i+4:], "-->")
			if end < 0 {
				return
			}
			i += 4 + end + 3
			continue
		}

		// CDATA sections (<![CDATA[...]]>).
		if strings.HasPrefix(raw[i:], "<![CDATA[") {
			end := strings.Index(raw[i+9:], "]]>")
			if end < 0 {
				return
			}
			i += 9 + end + 3
			continue
		}

		// Declarations (<!DOCTYPE ...>) and processing instructions (<?...?>).
		if raw[i+1] == '!' || raw[i+1] == '?' {
			gt := strings.IndexByte(raw[i+2:], '>')
			if gt < 0 {
				return
			}
			i += 2 + gt + 1
			continue
		}

		// End tag (</...>).
		if raw[i+1] == '/' {
			gt := strings.IndexByte(raw[i+2:], '>')
			if gt < 0 {
				return
			}
			i += 2 + gt + 1
			continue
		}

		// Start tag must begin with an ASCII letter.
		if !isASCIILetter(raw[i+1]) {
			i++
			continue
		}

		tag, imgSrc, selfClosing, next, closed := parseStartTag(raw, i+1)
		i = next
		if !closed {
			return
		}
		switch tag {
		case "script", "style", "textarea":
			if !selfClosing {
				s.rawTextTag = tag
			}
		case "svg":
			s.hasVisual = true
			s.diagrams++
		case "img":
			s.hasVisual = true
			if !isBadgeURL(imgSrc) {
				s.diagrams++
			}
		}
	}
}

func consumeRawText(raw string, start int, tag string) (next int, closed bool) {
	for i := start; i < len(raw); {
		lt := strings.IndexByte(raw[i:], '<')
		if lt < 0 {
			return len(raw), false
		}
		i += lt
		if i+2+len(tag) <= len(raw) && raw[i+1] == '/' && strings.EqualFold(raw[i+2:i+2+len(tag)], tag) {
			after := i + 2 + len(tag)
			if after == len(raw) || isHTMLSpace(raw[after]) || raw[after] == '/' || raw[after] == '>' {
				gt := strings.IndexByte(raw[after:], '>')
				if gt < 0 {
					return len(raw), true
				}
				return after + gt + 1, true
			}
		}
		i++
	}
	return len(raw), false
}

func parseStartTag(raw string, start int) (tag, imgSrc string, selfClosing bool, next int, closed bool) {
	j := start
	for j < len(raw) && !isHTMLSpace(raw[j]) && raw[j] != '/' && raw[j] != '>' {
		j++
	}
	tag = strings.ToLower(raw[start:j])
	seenSrc := false

	for j < len(raw) {
		for j < len(raw) && isHTMLSpace(raw[j]) {
			j++
		}
		if j >= len(raw) {
			return tag, imgSrc, selfClosing, j, false
		}
		if raw[j] == '>' {
			return tag, imgSrc, selfClosing, j + 1, true
		}
		if raw[j] == '/' {
			if j+1 < len(raw) && raw[j+1] == '>' {
				return tag, imgSrc, true, j + 2, true
			}
			j++
			continue
		}

		// Parse attribute name.
		nameStart := j
		for j < len(raw) && !isHTMLSpace(raw[j]) && raw[j] != '=' && raw[j] != '>' && raw[j] != '/' {
			j++
		}
		attrName := strings.ToLower(raw[nameStart:j])

		for j < len(raw) && isHTMLSpace(raw[j]) {
			j++
		}

		attrVal := ""
		if j < len(raw) && raw[j] == '=' {
			j++
			for j < len(raw) && isHTMLSpace(raw[j]) {
				j++
			}
			if j < len(raw) && (raw[j] == '"' || raw[j] == '\'') {
				quote := raw[j]
				j++
				valStart := j
				for j < len(raw) && raw[j] != quote {
					j++
				}
				attrVal = raw[valStart:j]
				if j < len(raw) {
					j++
				}
			} else {
				valStart := j
				for j < len(raw) && !isHTMLSpace(raw[j]) && raw[j] != '>' {
					if raw[j] == '/' && j+1 < len(raw) && raw[j+1] == '>' {
						break
					}
					j++
				}
				attrVal = raw[valStart:j]
			}
		}

		if tag == "img" && attrName == "src" && !seenSrc {
			seenSrc = true
			imgSrc = attrVal
		}
	}
	return tag, imgSrc, selfClosing, j, false
}

func isHTMLSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

// inspectInlineDiagrams walks the inline descendants of a Paragraph, TextBlock,
// or table cell, counting non-badge Markdown images and inline raw HTML <svg>
// and non-badge <img> tags. hasVisual reports whether any image or <svg>/<img>
// element (including status badges) was present.
func inspectInlineDiagrams(block ast.Node, src []byte) (diagrams int, hasVisual bool) {
	var scanner htmlScanner
	var walk func(n ast.Node)
	walk = func(n ast.Node) {
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			switch node := child.(type) {
			case *ast.Image:
				if scanner.rawTextTag != "" {
					continue
				}
				hasVisual = true
				if !isBadgeURL(string(node.Destination)) {
					diagrams++
				}
			case *ast.RawHTML:
				scanner.scan(rawHTMLText(node, src))
			case *ast.CodeSpan:
				// Inline code spans are literal text, not HTML or image embeds.
			default:
				walk(node)
			}
		}
	}
	walk(block)
	diagrams += scanner.diagrams
	if scanner.hasVisual {
		hasVisual = true
	}
	return diagrams, hasVisual
}

// countTableDiagrams counts inline diagrams inside every cell of a GFM table
// without emitting Prose Blocks.
func countTableDiagrams(table ast.Node, src []byte) int {
	total := 0
	for row := table.FirstChild(); row != nil; row = row.NextSibling() {
		for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
			diagrams, _ := inspectInlineDiagrams(cell, src)
			total += diagrams
		}
	}
	return total
}

// isASCIIDiagram applies the strict ASCII-art diagram heuristic on unlabeled,
// text, txt, or ascii fenced code blocks.
func isASCIIDiagram(body string) bool {
	var rawLines []string
	nonEmpty := 0
	hasTree := false
	for raw := range strings.SplitSeq(body, "\n") {
		trimmedRight := strings.TrimRightFunc(raw, unicode.IsSpace)
		rawLines = append(rawLines, trimmedRight)
		if strings.TrimSpace(trimmedRight) != "" {
			nonEmpty++
			if !hasTree && (strings.Contains(trimmedRight, "├──") || strings.Contains(trimmedRight, "└──")) {
				hasTree = true
			}
		}
	}
	if nonEmpty < 3 {
		return false
	}

	runeLines := make([][]rune, len(rawLines))
	for i, ln := range rawLines {
		runeLines[i] = []rune(ln)
	}

	// Identify uniform bordered CLI table spans independently (split on blank
	// lines or grid changes) and mask only spans that have no external flow
	// connectors outside their table border columns.
	spans := findUniformTableSpans(runeLines)
	var maskedSpans []tableSpan
	for _, sp := range spans {
		if !spanHasExternalFlowArrow(rawLines, sp) {
			maskedSpans = append(maskedSpans, sp)
		}
	}

	effectiveLines := rawLines
	effectiveRunes := runeLines
	if len(maskedSpans) > 0 {
		effectiveLines = make([]string, len(rawLines))
		effectiveRunes = make([][]rune, len(runeLines))
		copy(effectiveLines, rawLines)
		copy(effectiveRunes, runeLines)
		for _, sp := range maskedSpans {
			for r := sp.first; r <= sp.last; r++ {
				row := slices.Clone(effectiveRunes[r])
				end := min(sp.rightCol, len(row)-1)
				for c := sp.leftCol; c <= end; c++ {
					row[c] = ' '
				}
				effectiveRunes[r] = row
				effectiveLines[r] = string(row)
			}
		}
	}

	if hasFlowArrows(effectiveLines, hasTree) {
		return true
	}
	return hasClosedBox(effectiveRunes)
}

type tableKind int

const (
	tableNone tableKind = iota
	tableASCII
	tableUnicode
)

type tableSpan struct {
	first    int
	last     int
	leftCol  int
	rightCol int
}

// findUniformTableSpans segments contiguous bordered CLI tables independently,
// splitting on blank lines, non-table lines, or column-grid changes.
func findUniformTableSpans(runeLines [][]rune) []tableSpan {
	var spans []tableSpan
	for i := 0; i < len(runeLines); {
		cols, kind, ok := tableBorderCols(runeLines[i])
		if !ok || len(cols) < 2 {
			i++
			continue
		}
		leftCol, rightCol := cols[0], cols[len(cols)-1]
		lastBorder := i
		borderCount := 1
		for j := i + 1; j < len(runeLines); j++ {
			if len(runeLines[j]) == 0 {
				break
			}
			jCols, jKind, jOK := tableBorderCols(runeLines[j])
			if jOK {
				if jKind == kind && slices.Equal(jCols, cols) {
					lastBorder = j
					borderCount++
					continue
				}
				break
			}
			if !hasTableRowWalls(runeLines[j], leftCol, rightCol, kind) {
				break
			}
		}
		minBorders := 2
		if len(cols) == 2 {
			// Single-column MySQL/psql tables have top, header-separator, and bottom borders;
			// a plain 2-border closed box is still a valid diagram box.
			minBorders = 3
		}
		if borderCount >= minBorders {
			spans = append(spans, tableSpan{
				first:    i,
				last:     lastBorder,
				leftCol:  leftCol,
				rightCol: rightCol,
			})
			i = lastBorder + 1
			continue
		}
		i++
	}
	return spans
}

func spanHasExternalFlowArrow(rawLines []string, sp tableSpan) bool {
	for r := sp.first; r <= sp.last; r++ {
		ln := rawLines[r]
		if looksLikeCodeOrLogArrowLine(ln) {
			continue
		}
		if sp.leftCol > 0 {
			leftByte := runeColByteOffset(ln, sp.leftCol)
			if leftByte > 0 && countLineFlowArrows(ln[:leftByte], 1) > 0 {
				return true
			}
		}
		rightByte := runeColByteOffset(ln, sp.rightCol+1)
		if rightByte < len(ln) && countLineFlowArrows(ln[rightByte:], 1) > 0 {
			return true
		}
	}
	// Check immediately adjacent lines above/below the span for aligned vertical flow arrows.
	for _, adj := range []int{sp.first - 1, sp.last + 1} {
		if adj < 0 || adj >= len(rawLines) {
			continue
		}
		ln := rawLines[adj]
		startByte := runeColByteOffset(ln, sp.leftCol)
		endByte := runeColByteOffset(ln, sp.rightCol+1)
		if startByte < endByte && strings.ContainsAny(ln[startByte:endByte], "▼▲") {
			return true
		}
	}
	return false
}

func runeColByteOffset(s string, col int) int {
	if col <= 0 {
		return 0
	}
	i := 0
	for off := range s {
		if i == col {
			return off
		}
		i++
	}
	return len(s)
}

func hasTableRowWalls(row []rune, leftCol, rightCol int, kind tableKind) bool {
	if len(row) <= rightCol {
		return false
	}
	left, right := row[leftCol], row[rightCol]
	switch kind {
	case tableASCII:
		return left == '|' && right == '|'
	case tableUnicode:
		return (left == '│' || left == '║') && (right == '│' || right == '║')
	default:
		return false
	}
}

func tableBorderCols(row []rune) ([]int, tableKind, bool) {
	if cols, ok := asciiTableBorderCols(row); ok {
		return cols, tableASCII, true
	}
	if cols, ok := unicodeTableBorderCols(row); ok {
		return cols, tableUnicode, true
	}
	return nil, tableNone, false
}

func asciiTableBorderCols(row []rune) ([]int, bool) {
	start, end := trimmedBounds(row)
	if end-start < 3 || row[start] != '+' || row[end-1] != '+' {
		return nil, false
	}
	hasRule := false
	var cols []int
	for i := start; i < end; i++ {
		switch row[i] {
		case '-', '=':
			hasRule = true
		case '+':
			cols = append(cols, i)
		case ':':
		default:
			return nil, false
		}
	}
	if !hasRule {
		return nil, false
	}
	return cols, true
}

func unicodeTableBorderCols(row []rune) ([]int, bool) {
	start, end := trimmedBounds(row)
	if end-start < 3 {
		return nil, false
	}
	first, last := row[start], row[end-1]
	if !strings.ContainsRune("┌├└╔╠╚╭╰", first) || !strings.ContainsRune("┐┤┘╗╣╝╮╯", last) {
		return nil, false
	}
	hasRule := false
	var cols []int
	for i := start; i < end; i++ {
		r := row[i]
		switch r {
		case '─', '═':
			hasRule = true
		case '┌', '┬', '┐', '├', '┼', '┤', '└', '┴', '┘',
			'╔', '╦', '╗', '╠', '╬', '╣', '╚', '╩', '╝',
			'╭', '╮', '╰', '╯':
			cols = append(cols, i)
		default:
			return nil, false
		}
	}
	if !hasRule {
		return nil, false
	}
	return cols, true
}

func trimmedBounds(row []rune) (start, end int) {
	start = 0
	for start < len(row) && unicode.IsSpace(row[start]) {
		start++
	}
	end = len(row)
	for end > start && unicode.IsSpace(row[end-1]) {
		end--
	}
	return start, end
}

// hasFlowArrows reports whether lines contain at least 2 flow arrows that are
// not solely symlink listings. Scans are bounded to at most 2 matches per line
// and stop as soon as the threshold is satisfied.
func hasFlowArrows(lines []string, hasTree bool) bool {
	totalArrows := 0
	allSymlink := true
	for _, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			continue
		}
		if looksLikeCodeOrLogArrowLine(ln) {
			continue
		}
		count := countLineFlowArrows(ln, 2)
		if count == 0 {
			continue
		}
		totalArrows += count
		if allSymlink {
			isSymlink := count == 1 && isSymlinkArrowLine(ln, hasTree)
			if !isSymlink {
				allSymlink = false
			}
		}
		if totalArrows >= 2 && !allSymlink {
			return true
		}
	}
	return false
}

func looksLikeCodeOrLogArrowLine(ln string) bool {
	if logPrefixArrowRe.MatchString(ln) || isoLogPrefixRe.MatchString(ln) {
		return true
	}
	if strings.ContainsAny(ln, ";{}") || strings.Contains(ln, ":=") {
		return true
	}
	if codeKeywordArrowRe.MatchString(ln) {
		return true
	}
	if strings.Contains(ln, " = ") {
		return true
	}
	if codeCallParenArrowRe.MatchString(ln) {
		return true
	}
	return false
}

func countLineFlowArrows(ln string, limit int) int {
	matches := flowArrowRe.FindAllStringIndex(ln, -1)
	if len(matches) == 0 {
		return 0
	}
	count := 0
	for _, m := range matches {
		tok := ln[m[0]:m[1]]
		if isUnicodeDiagramArrow(tok) || hasDiagramArrowBounds(ln, m[0], m[1]) {
			count++
			if count >= limit {
				return count
			}
		}
	}
	return count
}

func isUnicodeDiagramArrow(tok string) bool {
	return strings.ContainsAny(tok, "▼▲▶◀─")
}

func hasDiagramArrowBounds(ln string, start, end int) bool {
	if start > 0 {
		r, _ := utf8.DecodeLastRuneInString(ln[:start])
		if !isArrowBoundaryRune(r) {
			return false
		}
	}
	if end < len(ln) {
		r, _ := utf8.DecodeRuneInString(ln[end:])
		if !isArrowBoundaryRune(r) {
			return false
		}
	}
	return true
}

func isArrowBoundaryRune(r rune) bool {
	if unicode.IsSpace(r) {
		return true
	}
	return strings.ContainsRune("|│║+[]┌┐└┘├┤┬┴┼╭╮╰╯", r)
}

func isSymlinkArrowLine(ln string, hasTree bool) bool {
	if symlinkModeArrowRe.MatchString(ln) {
		return true
	}
	if strings.Contains(ln, "://") {
		return false
	}
	if hasTree && treeSymlinkArrowRe.MatchString(ln) {
		return true
	}
	return isPathSymlinkLine(ln)
}

func isPathSymlinkLine(ln string) bool {
	idx := strings.Index(ln, " -> ")
	if idx <= 0 {
		return false
	}
	left := strings.TrimSpace(ln[:idx])
	right := strings.TrimSpace(ln[idx+4:])
	if left == "" || right == "" || strings.ContainsAny(left, " \t") {
		return false
	}
	if strings.Contains(left, "://") || strings.Contains(right, "://") {
		return false
	}
	if strings.HasPrefix(left, "/") || strings.HasPrefix(left, "./") || strings.HasPrefix(left, "../") {
		return true
	}
	return strings.ContainsRune(left, '/') && strings.ContainsRune(right, '/')
}

// hasClosedBox reports whether runeLines contain at least one closed ASCII or
// Unicode box whose top and bottom horizontal borders align at the same columns
// and whose intervening lines have vertical walls at both edges.
func hasClosedBox(runeLines [][]rune) bool {
	for top := 0; top+2 < len(runeLines); top++ {
		for _, sp := range asciiBoxSpans(runeLines[top]) {
			if hasClosedASCIIBoxFrom(runeLines, top, sp[0], sp[1]) {
				return true
			}
		}
		for _, sp := range unicodeBoxTopSpans(runeLines[top]) {
			if hasClosedUnicodeBoxFrom(runeLines, top, sp[0], sp[1]) {
				return true
			}
		}
	}
	return false
}

func asciiBoxSpans(row []rune) [][2]int {
	var spans [][2]int
	for i := 0; i < len(row); {
		if row[i] != '+' {
			i++
			continue
		}
		pluses := []int{i}
		j := i + 1
		for j < len(row) {
			switch row[j] {
			case '-', '=':
				j++
			case '+':
				pluses = append(pluses, j)
				j++
			default:
				goto doneRun
			}
		}
	doneRun:
		if len(pluses) >= 2 {
			for k := 0; k+1 < len(pluses); k++ {
				if isASCIIBoxBorder(row, pluses[k], pluses[k+1]) {
					spans = append(spans, [2]int{pluses[k], pluses[k+1]})
				}
			}
			if len(pluses) >= 3 && isASCIIBoxBorder(row, pluses[0], pluses[len(pluses)-1]) {
				spans = append(spans, [2]int{pluses[0], pluses[len(pluses)-1]})
			}
			i = pluses[len(pluses)-1] + 1
		} else {
			i++
		}
	}
	return spans
}

func hasClosedASCIIBoxFrom(runeLines [][]rune, top, left, right int) bool {
	hasWallRow := false
	for mid := top + 1; mid < len(runeLines); mid++ {
		row := runeLines[mid]
		if len(row) <= right {
			return false
		}
		if hasWallRow && isASCIIBoxBorder(row, left, right) {
			return true
		}
		if row[left] == '|' && row[right] == '|' {
			hasWallRow = true
			continue
		}
		return false
	}
	return false
}

func isASCIIBoxBorder(row []rune, left, right int) bool {
	if len(row) <= right || row[left] != '+' || row[right] != '+' {
		return false
	}
	rules := 0
	for c := left + 1; c < right; c++ {
		switch row[c] {
		case '-', '=':
			rules++
		case '+':
		default:
			return false
		}
	}
	return rules >= 2
}

func unicodeBoxTopSpans(row []rune) [][2]int {
	var spans [][2]int
	for i := 0; i < len(row); {
		if !strings.ContainsRune("┌╭╔", row[i]) {
			i++
			continue
		}
		j := i + 1
		rules := 0
		for j < len(row) {
			r := row[j]
			if r == '─' || r == '═' {
				rules++
				j++
				continue
			}
			if r == '┬' || r == '╦' {
				j++
				continue
			}
			if strings.ContainsRune("┐╮╗", r) && rules >= 1 {
				spans = append(spans, [2]int{i, j})
				j++
			}
			break
		}
		if j > i+1 {
			i = j
		} else {
			i++
		}
	}
	return spans
}

func hasClosedUnicodeBoxFrom(runeLines [][]rune, top, left, right int) bool {
	hasWallRow := false
	for mid := top + 1; mid < len(runeLines); mid++ {
		row := runeLines[mid]
		if len(row) <= right {
			return false
		}
		if hasWallRow && isUnicodeBoxBottom(row, left, right) {
			return true
		}
		l, r := row[left], row[right]
		if (l == '│' || l == '║') && (r == '│' || r == '║') {
			hasWallRow = true
			continue
		}
		if strings.ContainsRune("│║├╠", l) && strings.ContainsRune("│║┤╣", r) {
			continue
		}
		return false
	}
	return false
}

func isUnicodeBoxBottom(row []rune, left, right int) bool {
	if len(row) <= right {
		return false
	}
	if !strings.ContainsRune("└╰╚", row[left]) || !strings.ContainsRune("┘╯╝", row[right]) {
		return false
	}
	rules := 0
	for c := left + 1; c < right; c++ {
		switch row[c] {
		case '─', '═':
			rules++
		case '┴', '╩':
		default:
			return false
		}
	}
	return rules >= 1
}
