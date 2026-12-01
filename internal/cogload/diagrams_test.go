package cogload_test

import (
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
)

func TestDiagramDetectionUntitledSectionsAndCursor(t *testing.T) {
	t.Parallel()

	t.Run("diagram before first heading attaches to untitled section when prose follows", func(t *testing.T) {
		t.Parallel()
		src := "![Architecture](arch.png)\n\nIntro prose before heading.\n\n# First\n\nBody prose.\n"
		rep, err := cogload.Analyze([]byte(src))
		if err != nil {
			t.Fatalf("Analyze() error = %v", err)
		}
		if rep.Diagrams != 1 {
			t.Fatalf("Report.Diagrams = %d, want 1", rep.Diagrams)
		}
		if len(rep.Sections) != 2 {
			t.Fatalf("len(Sections) = %d, want 2", len(rep.Sections))
		}
		if rep.Sections[0].Title != "" || rep.Sections[0].Diagrams != 1 {
			t.Errorf("Sections[0] = %+v, want untitled with Diagrams=1", rep.Sections[0])
		}
		if rep.Sections[1].Title != "First" || rep.Sections[1].Diagrams != 0 {
			t.Errorf("Sections[1] = %+v, want First with Diagrams=0", rep.Sections[1])
		}
		if rep.DiagramFreeSections != 1 {
			t.Errorf("Report.DiagramFreeSections = %d, want 1", rep.DiagramFreeSections)
		}
		if len(rep.Blocks) != 2 {
			t.Errorf("len(Blocks) = %d, want 2 (image-only paragraph must not emit a block)", len(rep.Blocks))
		}
	})

	t.Run("leading table before first heading flushes untitled section so section sums match", func(t *testing.T) {
		t.Parallel()
		src := "| a | b |\n|---|---|\n| 1 | 2 |\n\n# First\n\nBody prose.\n"
		rep, err := cogload.Analyze([]byte(src))
		if err != nil {
			t.Fatalf("Analyze() error = %v", err)
		}
		if rep.Tables != 1 {
			t.Fatalf("Report.Tables = %d, want 1", rep.Tables)
		}
		if len(rep.Sections) != 2 {
			t.Fatalf("len(Sections) = %d, want 2: %+v", len(rep.Sections), rep.Sections)
		}
		if rep.Sections[0].Title != "" || rep.Sections[0].Tables != 1 || rep.Sections[0].Words != 0 {
			t.Errorf("Sections[0] = %+v, want untitled Tables=1 Words=0", rep.Sections[0])
		}
		if rep.Sections[1].Title != "First" || rep.Sections[1].Tables != 0 {
			t.Errorf("Sections[1] = %+v, want First Tables=0", rep.Sections[1])
		}
	})

	t.Run("leading diagram before first heading flushes untitled section so section sums match", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name string
			src  string
		}{
			{
				name: "leading image",
				src:  "![Architecture](arch.png)\n\n# First\n\nBody prose.\n",
			},
			{
				name: "leading mermaid fence",
				src:  "```mermaid\ngraph LR\n  A --> B\n```\n\n# First\n\nBody prose.\n",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				rep, err := cogload.Analyze([]byte(tc.src))
				if err != nil {
					t.Fatalf("Analyze() error = %v", err)
				}
				if rep.Diagrams != 1 {
					t.Fatalf("Report.Diagrams = %d, want 1", rep.Diagrams)
				}
				if len(rep.Sections) != 2 {
					t.Fatalf("len(Sections) = %d, want 2: %+v", len(rep.Sections), rep.Sections)
				}
				if rep.Sections[0].Title != "" || rep.Sections[0].Diagrams != 1 || rep.Sections[0].Words != 0 {
					t.Errorf("Sections[0] = %+v, want untitled Diagrams=1 Words=0", rep.Sections[0])
				}
				if rep.Sections[1].Title != "First" || rep.Sections[1].Diagrams != 0 {
					t.Errorf("Sections[1] = %+v, want First Diagrams=0", rep.Sections[1])
				}
				if rep.DiagramFreeSections != 1 {
					t.Errorf("Report.DiagramFreeSections = %d, want 1", rep.DiagramFreeSections)
				}
				if len(rep.Blocks) != 1 {
					t.Errorf("len(Blocks) = %d, want 1 (no 0-word Prose Block emitted)", len(rep.Blocks))
				}
			})
		}
	})

	t.Run("diagram-only document has single untitled section and zero diagram-free sections", func(t *testing.T) {
		t.Parallel()
		src := "![Architecture](arch.png)\n"
		rep, err := cogload.Analyze([]byte(src))
		if err != nil {
			t.Fatalf("Analyze() error = %v", err)
		}
		if rep.Diagrams != 1 {
			t.Fatalf("Report.Diagrams = %d, want 1", rep.Diagrams)
		}
		if len(rep.Sections) != 1 || rep.Sections[0].Diagrams != 1 {
			t.Errorf("Sections = %+v, want 1 untitled section with Diagrams=1", rep.Sections)
		}
		if len(rep.Blocks) != 0 {
			t.Errorf("len(Blocks) = %d, want 0", len(rep.Blocks))
		}
		if rep.DiagramFreeSections != 0 {
			t.Errorf("Report.DiagramFreeSections = %d, want 0", rep.DiagramFreeSections)
		}
	})

	t.Run("image-only paragraph advances cursor before empty heading", func(t *testing.T) {
		t.Parallel()
		src := "![Arch](arch.png)\n\n#\n\nBody.\n"
		rep, err := cogload.Analyze([]byte(src))
		if err != nil {
			t.Fatalf("Analyze() error = %v", err)
		}
		if len(rep.Sections) != 2 || rep.Sections[0].Diagrams != 1 || rep.Sections[1].Line != 3 {
			t.Errorf("Sections = %+v, want untitled diagram section + empty heading at line 3", rep.Sections)
		}
	})
}

func TestDiagramDetectionHTMLEdgeCases(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		src          string
		wantDiagrams int
		wantBlocks   int
	}{
		{
			name:         "multiline svg block counts once",
			src:          "## S\n\n<svg viewBox=\"0 0 100 50\">\n  <rect width=\"100\" height=\"50\"/>\n</svg>\n",
			wantDiagrams: 1,
			wantBlocks:   0,
		},
		{
			name:         "uppercase SVG and IMG tags",
			src:          "## S\n\n<SVG></SVG>\n\n<IMG SRC=\"arch.png\">\n",
			wantDiagrams: 2,
			wantBlocks:   0,
		},
		{
			name:         "html badge variants excluded",
			src:          "## S\n\n<img src='https://badgen.net/badge/cov/90'/>\n\n<img src=https://img.shields.io/badge/ci-ok>\n",
			wantDiagrams: 0,
			wantBlocks:   0,
		},
		{
			name:         "data-src badge does not hide real src",
			src:          "## S\n\n<img data-src=\"https://img.shields.io/badge/x\" src=\"arch.png\">\n",
			wantDiagrams: 1,
			wantBlocks:   0,
		},
		{
			name:         "quoted angle bracket in alt attribute",
			src:          "## S\n\n<img alt=\"a > b\" src=\"arch.png\">\n",
			wantDiagrams: 1,
			wantBlocks:   0,
		},
		{
			name:         "commented html tags ignored",
			src:          "## S\n\n<!-- <svg></svg> <img src=\"arch.png\"> -->\n",
			wantDiagrams: 0,
			wantBlocks:   0,
		},
		{
			name:         "non-matching prefix tags ignored",
			src:          "## S\n\n<svg-icon></svg-icon> and <image href=\"x.png\"/>.\n",
			wantDiagrams: 0,
			wantBlocks:   1,
		},
		{
			name:         "multiple imgs inside figure block",
			src:          "## S\n\n<figure>\n  <img src=\"a.png\">\n  <img src=\"b.png\">\n  <img src=\"https://img.shields.io/badge/x\">\n</figure>\n",
			wantDiagrams: 2,
			wantBlocks:   0,
		},
		{
			name:         "inline code span svg is not a diagram",
			src:          "## S\n\nUse `<svg>` or `<img src=\"a.png\">` here.\n",
			wantDiagrams: 0,
			wantBlocks:   1,
		},
		{
			name:         "badge-only paragraph emits no block",
			src:          "## S\n\n[![CI](https://img.shields.io/badge/ci-green.svg)](https://example.com)\n",
			wantDiagrams: 0,
			wantBlocks:   0,
		},
		{
			name:         "tight list items with image-only and mixed prose",
			src:          "## S\n\n- ![Flow](flow.png)\n- See ![Other](other.png) here.\n",
			wantDiagrams: 2,
			wantBlocks:   1,
		},
		{
			name:         "footnote image is ignored",
			src:          "## S\n\nClaim[^1] here.\n\n[^1]: ![Note](note.png)\n",
			wantDiagrams: 0,
			wantBlocks:   1,
		},
		{
			name:         "img tag inside attribute value is not counted",
			src:          "## S\n\nSee <span title=\"<img src='example.png'>\">this</span>.\n",
			wantDiagrams: 0,
			wantBlocks:   1,
		},
		{
			name:         "svg inside script block is not counted",
			src:          "## S\n\n<script>const sample = '<svg>';</script>\n",
			wantDiagrams: 0,
			wantBlocks:   0,
		},
		{
			name:         "svg inside inline script is not counted",
			src:          "## S\n\nInline <script>const sample = '<svg>';</script> note.\n",
			wantDiagrams: 0,
			wantBlocks:   1,
		},
		{
			name:         "svg inside unclosed html comment is not counted",
			src:          "## S\n\n<!-- <svg>\n",
			wantDiagrams: 0,
			wantBlocks:   0,
		},
		{
			name:         "alt containing src= does not shadow badge src attribute",
			src:          "## S\n\n<img alt=\"Example src=arch.png \" src=\"https://img.shields.io/badge/ci-ok\">\n",
			wantDiagrams: 0,
			wantBlocks:   0,
		},
		{
			name:         "badge pattern in query string does not exclude real diagram",
			src:          "## S\n\n![Topology](https://cdn.example.com/arch.png?ref=shields.io)\n",
			wantDiagrams: 1,
			wantBlocks:   0,
		},
		{
			name:         "html-entity-escaped badge host is still excluded",
			src:          "## S\n\n![CI](https://img.shields&#46;io/badge/ci-ok)\n",
			wantDiagrams: 0,
			wantBlocks:   0,
		},
		{
			name:         "gfm table cell image counts as diagram without emitting prose block",
			src:          "# Charts\n\n| Chart |\n| --- |\n| ![Topology](arch.png) |\n",
			wantDiagrams: 1,
			wantBlocks:   0,
		},
		{
			name:         "gfm table cell badge is excluded",
			src:          "# Charts\n\n| Status |\n| --- |\n| ![CI](https://img.shields.io/badge/ci-ok) |\n",
			wantDiagrams: 0,
			wantBlocks:   0,
		},
		{
			name:         "heading image counts in section and document without emitting prose block",
			src:          "## Architecture ![Topology](arch.png)\n",
			wantDiagrams: 1,
			wantBlocks:   0,
		},
		{
			name:         "heading badge is excluded",
			src:          "## Build ![CI](https://img.shields.io/badge/ci-ok)\n",
			wantDiagrams: 0,
			wantBlocks:   0,
		},
		{
			name:         "dotted tag name svg.icon is not matched as svg",
			src:          "## S\n\n<div><svg.icon></svg.icon><img.thumb src=\"arch.png\"></div>\n",
			wantDiagrams: 0,
			wantBlocks:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rep, err := cogload.Analyze([]byte(tt.src))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if rep.Diagrams != tt.wantDiagrams {
				t.Errorf("Diagrams = %d, want %d", rep.Diagrams, tt.wantDiagrams)
			}
			if len(rep.Blocks) != tt.wantBlocks {
				t.Errorf("len(Blocks) = %d, want %d", len(rep.Blocks), tt.wantBlocks)
			}
		})
	}
}

func TestDiagramDetectionASCIIHeuristicEdgeCases(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		want int
	}{
		{
			name: "arrow-only flow diagram in text fence",
			src:  "## Flow\n\n```text\nClient -> Gateway\nGateway -> Auth\nAuth -> Postgres\n```\n",
			want: 1,
		},
		{
			name: "rounded unicode box in ascii fence",
			src:  "## Box\n\n```ASCII\n╭─────────╮\n│ Gateway │\n╰─────────╯\n```\n",
			want: 1,
		},
		{
			name: "double-line unicode box",
			src:  "## Box\n\n```txt\n╔═════════╗\n║ Gateway ║\n╚═════════╝\n```\n",
			want: 1,
		},
		{
			name: "fence with extra info attributes",
			src:  "## Flow\n\n```mermaid title=\"Checkout\"\ngraph LR\n  A --> B\n```\n",
			want: 1,
		},
		{
			name: "go code with channel arrows is not ASCII candidate",
			src:  "## Code\n\n```go\nch <- req\nresp := <-out\nclose(ch)\n```\n",
			want: 0,
		},
		{
			name: "fewer than 3 non-empty lines rejected",
			src:  "## Short\n\n```\nA -> B\nB -> C\n```\n",
			want: 0,
		},
		{
			name: "single arrow rejected",
			src:  "## Single\n\n```\nStep 1: start\nStep 2: A -> B\nStep 3: stop\n```\n",
			want: 0,
		},
		{
			name: "unbordered psql output rejected",
			src: strings.Join([]string{
				"## Query",
				"",
				"```",
				" id | service | status",
				"----+---------+--------",
				"  1 | auth    | ok",
				"  2 | billing | ok",
				"```",
				"",
			}, "\n"),
			want: 0,
		},
		{
			name: "open left-bracket tree rejected",
			src:  "## Tree\n\n```\n┌── item 1\n├── item 2\n└── item 3\n```\n",
			want: 0,
		},
		{
			name: "directory tree with symlinks rejected",
			src:  "## Tree\n\n```\nconfig/\n├── current -> release-42\n└── previous -> release-41\n```\n",
			want: 0,
		},
		{
			name: "path symlink list rejected",
			src:  "## Links\n\n```\n/usr/bin/a -> /opt/a\n/usr/bin/b -> /opt/b\n/usr/bin/c -> /opt/c\n```\n",
			want: 0,
		},
		{
			name: "bordered cli table with arrows inside cells rejected",
			src: strings.Join([]string{
				"## Table",
				"",
				"```",
				"+----+------------+",
				"| id | link       |",
				"+----+------------+",
				"| 1  | a -> b     |",
				"| 2  | c -> d     |",
				"+----+------------+",
				"```",
				"",
			}, "\n"),
			want: 0,
		},
		{
			name: "multi-column box with external flow connectors accepted",
			src: strings.Join([]string{
				"## Diagram",
				"",
				"```",
				"+-------+-------+",
				"| Input | State |",
				"+-------+-------+",
				"    ▼       ▼",
				"```",
				"",
			}, "\n"),
			want: 1,
		},
		{
			name: "unicode borders without vertical walls rejected",
			src:  "## Box\n\n```\n┌───────┐\n Gateway\n└───────┘\n```\n",
			want: 0,
		},
		{
			name: "ascii borders with single middle pipe and no edge walls rejected",
			src:  "## Box\n\n```\n+-------+\nfoo | bar\n+-------+\n```\n",
			want: 0,
		},
		{
			name: "consecutive cli tables with different widths rejected",
			src: strings.Join([]string{
				"## Tables",
				"",
				"```",
				"+----+-----+",
				"| id | tag |",
				"+----+-----+",
				"",
				"+------+---+",
				"| name | x |",
				"+------+---+",
				"```",
				"",
			}, "\n"),
			want: 0,
		},
		{
			name: "ls -l symlink listing with spaces in target rejected",
			src: strings.Join([]string{
				"## Links",
				"",
				"```text",
				"total 0",
				"lrwxr-xr-x 1 root root 17 Nov 30 current -> release candidate",
				"lrwxr-xr-x 1 root root 17 Nov 30 previous -> release candidate",
				"```",
				"",
			}, "\n"),
			want: 0,
		},
		{
			name: "url flow diagram is not mistaken for path symlinks",
			src: strings.Join([]string{
				"## Routes",
				"",
				"```text",
				"https://gateway.example/api -> Auth",
				"https://gateway.example/jobs -> Queue",
				"https://gateway.example/admin -> Audit",
				"```",
				"",
			}, "\n"),
			want: 1,
		},
		{
			name: "flow arrows outside table border columns accepted",
			src: strings.Join([]string{
				"## Flow",
				"",
				"```",
				"+---+---+",
				"| A | B | --> | C |",
				"| D | E | --> | F |",
				"+---+---+",
				"```",
				"",
			}, "\n"),
			want: 1,
		},
		{
			name: "all-plus border without horizontal rules rejected",
			src:  "## Box\n\n```\n+++++++++\n| text  |\n+++++++++\n```\n",
			want: 0,
		},
		{
			name: "plus-edged non-separator row without vertical walls rejected",
			src:  "## Box\n\n```\n+-------+\n+ text  +\n+-------+\n```\n",
			want: 0,
		},
		{
			name: "plus-edged non-separator row after wall row rejected",
			src:  "## Box\n\n```\n+-------+\n| ok    |\n+ text  +\n+-------+\n```\n",
			want: 0,
		},
		{
			name: "url routes inside tree-prefixed block are not treated as symlinks",
			src: strings.Join([]string{
				"## Routes",
				"",
				"```text",
				"routes/",
				"├── https://api.example/v1 -> Auth",
				"└── https://api.example/v2 -> Billing",
				"```",
				"",
			}, "\n"),
			want: 1,
		},
		{
			name: "unicode table with external flow arrows outside border columns accepted",
			src: strings.Join([]string{
				"## Flow",
				"",
				"```",
				"┌───┬───┐",
				"│ A │ B │ --> │ C │",
				"│ D │ E │ --> │ F │",
				"└───┴───┘",
				"```",
				"",
			}, "\n"),
			want: 1,
		},
		{
			name: "C struct pointer arrows rejected",
			src:  "# C\n\n```\nnode->next = head->next;\ncur->prev = head->prev;\nreturn head;\n```\n",
			want: 0,
		},
		{
			name: "Rust return arrows rejected",
			src:  "# Rust\n\n```\nfn parse(input: &str) -> Result<Ast, Error>\nfn lex(input: &str) -> Result<Tok, Error>\nfn main() {}\n```\n",
			want: 0,
		},
		{
			name: "Go channel arrows rejected",
			src:  "# Go\n\n```\nv := <-ch\ndone <- true\nreturn\n```\n",
			want: 0,
		},
		{
			name: "Log lines with arrows rejected",
			src:  "# Logs\n\n```\nINFO request -> handler\nINFO handler -> db\nINFO done\n```\n",
			want: 0,
		},
		{
			name: "Common status badges excluded",
			src: strings.Join([]string{
				"# Badges",
				"",
				"![Go](https://pkg.go.dev/badge/github.com/x/y.svg)",
				"![Report](https://goreportcard.com/badge/github.com/x/y)",
				"![Circle](https://circleci.com/gh/x/y.svg?style=svg)",
				"![Docs](https://readthedocs.org/projects/x/badge/?version=latest)",
				"",
			}, "\n"),
			want: 0,
		},
		{
			name: "ASCII diagram with parenthetical labels accepted",
			src: strings.Join([]string{
				"# Parenthetical Flow",
				"",
				"```",
				"Client (browser) --> API (gateway)",
				"API (gateway) --> Auth (OAuth2)",
				"Auth (OAuth2) --> Postgres",
				"```",
				"",
			}, "\n"),
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rep, err := cogload.Analyze([]byte(tt.src))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if rep.Diagrams != tt.want {
				t.Errorf("Diagrams = %d, want %d", rep.Diagrams, tt.want)
			}
		})
	}
}
