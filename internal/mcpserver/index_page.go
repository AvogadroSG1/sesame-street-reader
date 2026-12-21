package mcpserver

import (
	"fmt"
	"sort"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// checkIndexStart rejects an index_start outside an index of count rows.
func checkIndexStart(start *int, count int) error {
	first := 0
	if start != nil {
		first = *start
	}
	// Zero is the first position of an index with no rows too.
	if first < 0 || first > count || (first == count && first != 0) {
		return newToolError(
			fmt.Sprintf("index_start %d is outside the Section index, which has %d Sections.", first, count),
			"Restart with index_start 0, or omit it.")
	}
	return nil
}

// indexPage returns the page of the Section index that starts at *start (zero
// when nil). It holds the longest run of whole rows that keeps the encoded
// result and its text copy within both limits, with the Document summary and,
// when rows remain, next_index_start. It never cuts JSON and never returns a
// page that makes no progress: when no row fits it is a bounded size error.
// out carries everything but the rows; it is not changed.
func (s *Server) indexPage(sh shape, out MeasureDocumentResult, rows []SectionRow, start *int) (*mcp.CallToolResult, error) {
	if err := checkIndexStart(start, len(rows)); err != nil {
		return nil, err
	}
	first := 0
	if start != nil {
		first = *start
	}
	candidate := func(count int) (*mcp.CallToolResult, error) {
		page := out
		page.Sections = rows[first : first+count : first+count]
		if next := first + count; next < len(rows) {
			page.NextIndexStart = &next
		}
		return sh.build(page)
	}
	fitting := func(count int) (*mcp.CallToolResult, bool, error) {
		res, err := candidate(count)
		if err != nil {
			return nil, false, err
		}
		return res, sh.fits(res), nil
	}
	// A page grows with each row, and a row is longer than the next_index_start
	// field it can remove, so the fitting counts are a prefix of 0..remaining.
	remaining := len(rows) - first
	empty, ok, err := fitting(0)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, newSizeError("the Document summary is too large to return within the result limit.", "Measure a smaller excerpt of the Document.")
	}
	if remaining == 0 {
		sh.note.IndexPage()
		return empty, nil
	}
	count := sort.Search(remaining, func(i int) bool {
		_, ok, err := fitting(i + 1)
		return err != nil || !ok
	})
	if count == 0 {
		return nil, newSizeError(
			fmt.Sprintf("the Section index row at position %d is too large to return within the result limit.", first),
			"Use a shorter heading or measure a smaller excerpt of the Document.")
	}
	res, ok, err := fitting(count)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, newSizeError("the Section index page is too large to return within the result limit.", "Measure a smaller excerpt of the Document.")
	}
	// A continuation, or a page that starts above zero, is an index page.
	if first > 0 || first+count < len(rows) {
		sh.note.IndexPage()
	}
	return res, nil
}
