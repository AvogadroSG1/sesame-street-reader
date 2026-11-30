package cogload

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// ignoreSentences leaves Sentence detail out of comparisons that test Blocks or Sections
// for other reasons. Sentences have their own tests. A Block's unexported opening
// text is left out too, since those tests check the Block's position and counts.
// A Block's Nominalization Density has its own tests too.
var (
	ignoreBlockSentences = cmp.Options{
		cmpopts.IgnoreFields(Block{}, "Sentences", "Nominalization", "ActionDensity", "ListAsProse", "EntityLayerChurn", "DiagrammableProse"),
		cmpopts.IgnoreUnexported(Block{}),
	}
	// ignoreSectionSentencesAndMTLD leaves out each Section's Sentences, which have
	// their own tests, and its metric summaries, which have their own tests.
	ignoreSectionSentencesAndMTLD = cmpopts.IgnoreFields(
		Section{},
		"Sentences",
		"Syllables",
		"ProseWords",
		"MTLD",
		"MeanTUnitLength",
		"ClausesPerTUnit",
		"RequirementActionDensity",
		"ListAsProse",
		"EntityLayerChurn",
		"DiagrammableProse",
	)
	// ignoreSectionMTLD leaves out Section metric summaries, which have their own tests.
	ignoreSectionMTLD = cmpopts.IgnoreFields(
		Section{},
		"Syllables",
		"ProseWords",
		"MTLD",
		"MeanTUnitLength",
		"ClausesPerTUnit",
		"RequirementActionDensity",
		"ListAsProse",
		"EntityLayerChurn",
		"DiagrammableProse",
	)
	// ignoreWordLemma leaves out each Word's Lemma, which has its own tests.
	ignoreWordLemma = cmpopts.IgnoreFields(Word{}, "Lemma")
	// ignoreWordPOS leaves out each Word's POS, which has its own tests.
	ignoreWordPOS = cmpopts.IgnoreFields(Word{}, "POS")
)

func TestAnalyzeBlocks(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   []Block
	}{
		{
			name:   "paragraph",
			source: "One two three.\n",
			want:   []Block{{Line: 1, Kind: KindParagraph, Words: 3}},
		},
		{
			name:   "tight list items are list_item blocks",
			source: "- Item one\n- Item two\n",
			want: []Block{
				{Line: 1, Kind: KindListItem, Words: 2},
				{Line: 2, Kind: KindListItem, Words: 2},
			},
		},
		{
			name:   "nested list items each count as one block",
			source: "- outer\n  - inner words\n",
			want: []Block{
				{Line: 1, Kind: KindListItem, Words: 1},
				{Line: 2, Kind: KindListItem, Words: 2},
			},
		},
		{
			name:   "loose list item with two paragraphs is two blocks",
			source: "- first para\n\n  second para\n",
			want: []Block{
				{Line: 1, Kind: KindListItem, Words: 2},
				{Line: 3, Kind: KindListItem, Words: 2},
			},
		},
		{
			name:   "paragraph in a blockquote is a paragraph",
			source: "> quoted text here\n",
			want:   []Block{{Line: 1, Kind: KindParagraph, Words: 3}},
		},
		{
			name:   "headings, code, tables and html are not blocks",
			source: "# Heading\n\n```go\ncode here\n```\n\n    indented code\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n<div>\nhtml here\n</div>\n",
			want:   nil,
		},
		{
			name:   "soft line break separates words and starts on the first line",
			source: "first line\nsecond line\n",
			want:   []Block{{Line: 1, Kind: KindParagraph, Words: 4}},
		},
		{
			name:   "link text counts and image alt text does not",
			source: "See [the guide](https://example.com/guide) ![diagram of parts](d.png) now.\n",
			want:   []Block{{Line: 1, Kind: KindParagraph, Words: 4}},
		},
		{
			name:   "emphasis does not split a word",
			source: "un*believ*able here\n",
			want:   []Block{{Line: 1, Kind: KindParagraph, Words: 2}},
		},
		{
			name:   "empty paragraph-free document has no blocks",
			source: "",
			want:   nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			for i := range report.Blocks {
				report.Blocks[i].Section = 0
			}
			if diff := cmp.Diff(tt.want, report.Blocks, ignoreBlockSentences); diff != "" {
				t.Errorf("Blocks (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnalyzeSections(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   []Section
	}{
		{
			name:   "no headings is one untitled section",
			source: "Some words here.\n\nMore words here.\n",
			want:   []Section{{Title: "", Line: 1, Words: 6}},
		},
		{
			name:   "empty document is one untitled section with no words",
			source: "",
			want:   []Section{{Title: "", Line: 1, Words: 0}},
		},
		{
			name:   "prose before the first heading is an untitled section",
			source: "Intro words.\n\n# Alpha\n\nAlpha words here.\n",
			want: []Section{
				{Title: "", Line: 1, Words: 2},
				{Title: "Alpha", Line: 3, Words: 3},
			},
		},
		{
			name:   "document starting with a heading has no untitled section",
			source: "# Only\n\nSome words here.\n",
			want:   []Section{{Title: "Only", Line: 1, Words: 3}},
		},
		{
			name:   "code before the first heading is not prose, so no untitled section",
			source: "```\ncode\n```\n\n# Alpha\n\nWords.\n",
			want:   []Section{{Title: "Alpha", Line: 5, Words: 1}},
		},
		{
			name:   "heading without prose is a section with no words",
			source: "# Empty\n\n# Next\n\nWords here.\n",
			want: []Section{
				{Title: "Empty", Line: 1, Words: 0},
				{Title: "Next", Line: 3, Words: 2},
			},
		},
		{
			name:   "every heading level ends a section",
			source: "# One\n\nA.\n\n### Three\n\nB.\n\n## Two\n\nC.\n",
			want: []Section{
				{Title: "One", Line: 1, Words: 1},
				{Title: "Three", Line: 5, Words: 1},
				{Title: "Two", Line: 9, Words: 1},
			},
		},
		{
			name:   "setext heading is a heading",
			source: "Title Words\n===\n\nBody here.\n",
			want:   []Section{{Title: "Title Words", Line: 1, Words: 2}},
		},
		{
			name:   "heading text is visible text with whitespace collapsed",
			source: "##   Use `go   test` *now*\n\nBody.\n",
			want:   []Section{{Title: "Use go test now", Line: 1, Words: 1}},
		},
		{
			name:   "empty ATX heading takes the line it is on",
			source: "# Alpha\n\nWords.\n\n#\n\nMore words.\n",
			want: []Section{
				{Title: "Alpha", Line: 1, Words: 1},
				{Title: "", Line: 5, Words: 2},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, report.Sections, ignoreSectionSentencesAndMTLD); diff != "" {
				t.Errorf("Sections (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnalyzeBlocksBelongToTheirSection(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte("Intro.\n\n# A\n\nOne.\n\n- two\n\n## B\n\n> three\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	want := []Block{
		{Line: 1, Kind: KindParagraph, Section: 0, Words: 1},
		{Line: 5, Kind: KindParagraph, Section: 1, Words: 1},
		{Line: 7, Kind: KindListItem, Section: 1, Words: 1},
		{Line: 11, Kind: KindParagraph, Section: 2, Words: 1},
	}
	if diff := cmp.Diff(want, report.Blocks, ignoreBlockSentences); diff != "" {
		t.Errorf("Blocks (-want +got):\n%s", diff)
	}
	if got, want := report.Words, 4; got != want {
		t.Errorf("Words = %d, want %d", got, want)
	}
}

func TestAnalyzeLineNumbersFollowTheOriginalFile(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   []int // lines of the Blocks, in order
	}{
		{
			name:   "front matter keeps its lines",
			source: "---\ntitle: Doc\ntags: [a, b]\n---\nFirst.\n\nSecond.\n",
			want:   []int{5, 7},
		},
		{
			name:   "leading blank lines are counted",
			source: "\n\n\nText here.\n",
			want:   []int{4},
		},
		{
			name:   "CRLF line endings count one line each",
			source: "# A\r\n\r\nFirst.\r\n\r\n- second\r\n",
			want:   []int{3, 5},
		},
		{
			name:   "a multi-line paragraph starts on its first line",
			source: "a\nb\nc\n\nd\n",
			want:   []int{1, 5},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			var got []int
			for _, block := range report.Blocks {
				got = append(got, block.Line)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("block lines (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnalyzeFrontMatter(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   []Block
	}{
		{
			name:   "front matter is not prose",
			source: "---\ntitle: One two three\nauthor: Me\n---\nBody.\n",
			want:   []Block{{Line: 5, Kind: KindParagraph, Words: 1}},
		},
		{
			name:   "front matter closed at end of file",
			source: "---\ntitle: x\n---",
			want:   nil,
		},
		{
			name:   "a rule in the middle of a document is not front matter",
			source: "Para one.\n\n---\n\nPara two.\n",
			want: []Block{
				{Line: 1, Kind: KindParagraph, Words: 2},
				{Line: 5, Kind: KindParagraph, Words: 2},
			},
		},
		{
			name:   "an opening rule without a closing rule is not front matter",
			source: "---\ntitle: x\nNo closing rule here\n",
			want: []Block{
				{Line: 2, Kind: KindParagraph, Words: 6},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			for i := range report.Blocks {
				report.Blocks[i].Section = 0
			}
			if diff := cmp.Diff(tt.want, report.Blocks, ignoreBlockSentences); diff != "" {
				t.Errorf("Blocks (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnalyzeRejectsInvalidUTF8(t *testing.T) {
	t.Parallel()
	if _, err := Analyze([]byte("\xff\xfe not utf-8")); err == nil {
		t.Fatal("Analyze() error = nil, want invalid UTF-8 error")
	}
}

func TestEmptyHeadingLineAfterOtherBlocks(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   []int // lines of the Sections, in order
	}{
		{
			name:   "after a thematic break",
			source: "para\n\n***\n\n#\n\ntext\n",
			want:   []int{1, 5},
		},
		{
			name:   "after an empty fenced code block",
			source: "para\n\n```\n```\n\n#\n\ntext\n",
			want:   []int{1, 6},
		},
		{
			name:   "after an empty heading with a closing sequence",
			source: "para\n\n## ##\n\n#\n\ntext\n",
			want:   []int{1, 3, 5},
		},
		{
			name:   "inside a blockquote",
			source: "para\n\n> #\n> body\n",
			want:   []int{1, 3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			var got []int
			for _, section := range report.Sections {
				got = append(got, section.Line)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("section lines (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFrontMatterOpenerNeedsContentOnTheNextLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   []int // lines of the Blocks, in order
	}{
		{
			name:   "a rule with a blank line after it is not front matter",
			source: "---\n\nText para.\n\n---\n\nMore.\n",
			want:   []int{3, 7},
		},
		{
			name:   "front matter may close with an ellipsis",
			source: "---\ntitle: x\n...\nBody here.\n",
			want:   []int{4},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			var got []int
			for _, block := range report.Blocks {
				got = append(got, block.Line)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("block lines (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFootnotesAreNotProseButReferencesCountNothing(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte("Claim[^1] here.\n\n[^1]: The note text words.\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if len(report.Blocks) != 1 {
		t.Fatalf("blocks = %d, want 1 (the footnote definition is not a block)", len(report.Blocks))
	}
	block := report.Blocks[0]
	if block.Words != 2 || len(block.Sentences) != 1 || block.Sentences[0].Text != "Claim here." {
		t.Errorf("block = %+v, want one sentence \"Claim here.\" with 2 words", block)
	}
	if report.Words != 2 {
		t.Errorf("Words = %d, want 2", report.Words)
	}
}

func TestParagraphInBlockquoteInsideListItemIsParagraph(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte("- > quoted words here\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if len(report.Blocks) != 1 {
		t.Fatalf("blocks = %d, want 1", len(report.Blocks))
	}
	if got := report.Blocks[0].Kind; got != KindParagraph {
		t.Errorf("Kind = %q, want %q", got, KindParagraph)
	}
	if got := report.Blocks[0].Words; got != 3 {
		t.Errorf("Words = %d, want 3", got)
	}
}

func TestHeadingInsideBlockquoteOpensASection(t *testing.T) {
	t.Parallel()
	report, err := Analyze([]byte("> # Quoted\n> body words\n"))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	want := []Section{{Title: "Quoted", Line: 1, Sentences: 1, Words: 2}}
	if diff := cmp.Diff(want, report.Sections, ignoreSectionMTLD); diff != "" {
		t.Errorf("sections (-want +got):\n%s", diff)
	}
}
