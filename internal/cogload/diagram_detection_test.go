package cogload_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
)

func TestDiagramDetectionHardGateBenchmarkExactMatch(t *testing.T) {
	t.Parallel()
	corpus := loadDiagrammableBenchmarkCorpus(t)
	for _, c := range corpus.Cases {
		c := c
		t.Run(c.ID, func(t *testing.T) {
			t.Parallel()
			report, err := cogload.Analyze([]byte(c.Markdown))
			if err != nil {
				t.Fatalf("Analyze(%s) error = %v", c.ID, err)
			}
			want := *c.ExpectedDiagrams
			if report.Diagrams != want {
				t.Errorf("%s (%s): report.Diagrams = %d, want %d", c.ID, c.Stratum, report.Diagrams, want)
			}
			sectionSum := 0
			for _, s := range report.Sections {
				sectionSum += s.Diagrams
			}
			if sectionSum != report.Diagrams {
				t.Errorf("%s: sum(Sections.Diagrams) = %d != report.Diagrams = %d", c.ID, sectionSum, report.Diagrams)
			}
		})
	}
}

func TestDiagramDetectionImageOnlyParagraphDoesNotEmitProseBlock(t *testing.T) {
	t.Parallel()
	withImage := "## Architecture\n\nThe gateway routes requests to backend services.\n\n![Architecture](arch.png)\n"
	withoutImage := "## Architecture\n\nThe gateway routes requests to backend services.\n"

	repWith, err := cogload.Analyze([]byte(withImage))
	if err != nil {
		t.Fatalf("Analyze(withImage) error = %v", err)
	}
	repWithout, err := cogload.Analyze([]byte(withoutImage))
	if err != nil {
		t.Fatalf("Analyze(withoutImage) error = %v", err)
	}

	if repWith.Diagrams != 1 {
		t.Fatalf("repWith.Diagrams = %d, want 1", repWith.Diagrams)
	}
	if len(repWith.Sections) != 1 || repWith.Sections[0].Diagrams != 1 {
		t.Fatalf("repWith.Sections[0].Diagrams = %+v, want 1", repWith.Sections)
	}
	if len(repWith.Blocks) != len(repWithout.Blocks) {
		t.Fatalf("len(Blocks) with image = %d, without = %d; image-only paragraph must not emit a Prose Block",
			len(repWith.Blocks), len(repWithout.Blocks))
	}
	if repWith.Words != repWithout.Words {
		t.Fatalf("Words with image = %d, without = %d", repWith.Words, repWithout.Words)
	}
}

func TestDiagramDetectionMixedProseAndInlineImageCountsBoth(t *testing.T) {
	t.Parallel()
	src := "## Overview\n\nSee the flow ![Flow](flow.png) for routing details.\n"
	rep, err := cogload.Analyze([]byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if rep.Diagrams != 1 {
		t.Fatalf("Diagrams = %d, want 1", rep.Diagrams)
	}
	if len(rep.Blocks) != 1 || rep.Words == 0 {
		t.Fatalf("expected 1 prose block with words > 0, got %d blocks, %d words", len(rep.Blocks), rep.Words)
	}
}

func TestDiagramDetectionExplicitFenceLanguagesCaseInsensitive(t *testing.T) {
	t.Parallel()
	tags := []string{
		"mermaid", "MERMAID", "plantuml", "puml", "dot", "graphviz", "d2",
		"pikchr", "ditaa", "svgbob", "nomnoml", "erd", "vega", "vega-lite",
		"blockdiag", "seqdiag", "actdiag", "nwdiag", "wavedrom", "excalidraw",
		"drawio", "c4", "structurizr", "svg",
	}
	for _, tag := range tags {
		tag := tag
		t.Run(tag, func(t *testing.T) {
			t.Parallel()
			src := fmt.Sprintf("## Diagram\n\n```%s\nA -> B\n```\n", tag)
			rep, err := cogload.Analyze([]byte(src))
			if err != nil {
				t.Fatalf("Analyze(%s) error = %v", tag, err)
			}
			if rep.Diagrams != 1 {
				t.Errorf("tag %q: Diagrams = %d, want 1", tag, rep.Diagrams)
			}
		})
	}
}

func TestDiagramDetectionInlineAndBlockHTML(t *testing.T) {
	t.Parallel()
	src := strings.Join([]string{
		"## Visuals",
		"",
		"<svg viewBox=\"0 0 100 50\"><rect width=\"100\" height=\"50\"/></svg>",
		"",
		"Inline diagram <img src=\"arch.png\" alt=\"arch\"> inside prose.",
		"",
		"<img src=\"https://img.shields.io/badge/build-passing-green\" alt=\"build\">",
		"",
	}, "\n")
	rep, err := cogload.Analyze([]byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if rep.Diagrams != 2 {
		t.Fatalf("Diagrams = %d, want 2 (block <svg> + inline non-badge <img>, excluding shields.io badge)", rep.Diagrams)
	}
}

func TestDiagramDetectionRejectsCLITrapsAndBadges(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "shields badge",
			src:  "## Status\n\n![CI](https://img.shields.io/badge/ci-passing-brightgreen)\n![Cov](https://badgen.net/badge/cov/90)\n![Gem](https://badge.fury.io/rb/foo.svg)\n![Local](https://example.com/assets/badge.svg)\n![Path](https://example.com/badges/status.png)\n",
		},
		{
			name: "psql table",
			src:  "## Query\n\n```\n+----+---------+--------+\n| id | service | status |\n+----+---------+--------+\n| 1  | auth    | ok     |\n| 2  | billing | ok     |\n+----+---------+--------+\n```\n",
		},
		{
			name: "unicode cli table",
			src:  "## Stats\n\n```text\n┌─────────┬────────┬─────────┐\n│ Service │ Status │ Latency │\n├─────────┼────────┼─────────┤\n│ Auth    │ OK     │ 12ms    │\n│ Billing │ OK     │ 18ms    │\n└─────────┴────────┴─────────┘\n```\n",
		},
		{
			name: "directory tree",
			src:  "## Layout\n\n```\nproject/\n├── cmd/\n│   └── main.go\n├── internal/\n│   └── cogload/\n└── README.md\n```\n",
		},
		{
			name: "ls -l symlinks",
			src:  "## Links\n\n```text\nlrwxr-xr-x 1 root root 10 Nov 30 current -> release-42\nlrwxr-xr-x 1 root root 10 Nov 30 prev -> release-41\nlrwxr-xr-x 1 root root 10 Nov 30 latest -> release-42\n```\n",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rep, err := cogload.Analyze([]byte(tc.src))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if rep.Diagrams != 0 {
				t.Errorf("%s: Diagrams = %d, want 0", tc.name, rep.Diagrams)
			}
		})
	}
}

func TestDiagramDetectionFlatSectionScopeAndDiagramFreeSections(t *testing.T) {
	t.Parallel()
	src := strings.Join([]string{
		"# Parent",
		"",
		"Parent prose describes the high-level flow.",
		"",
		"```mermaid",
		"graph LR",
		"  A --> B",
		"```",
		"",
		"## Child Without Diagram",
		"",
		"Child prose has no diagram of its own.",
		"",
		"## Empty Heading",
		"",
	}, "\n")
	rep, err := cogload.Analyze([]byte(src))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if len(rep.Sections) != 3 {
		t.Fatalf("len(Sections) = %d, want 3", len(rep.Sections))
	}
	if rep.Sections[0].Diagrams != 1 {
		t.Errorf("Parent.Diagrams = %d, want 1", rep.Sections[0].Diagrams)
	}
	if rep.Sections[1].Diagrams != 0 {
		t.Errorf("Child.Diagrams = %d, want 0 (flat Section scope)", rep.Sections[1].Diagrams)
	}
	if rep.Sections[2].Diagrams != 0 {
		t.Errorf("EmptyHeading.Diagrams = %d, want 0", rep.Sections[2].Diagrams)
	}
	if rep.Diagrams != 1 {
		t.Errorf("Report.Diagrams = %d, want 1", rep.Diagrams)
	}
	// Only prose-bearing Sections (Words > 0) with Diagrams == 0 count toward DiagramFreeSections.
	if rep.DiagramFreeSections != 1 {
		t.Errorf("Report.DiagramFreeSections = %d, want 1 (only Child Without Diagram)", rep.DiagramFreeSections)
	}
}

func TestDiagramDetectionRound3EdgeCases(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		src  string
		want int
	}{
		{
			name: "single-column mysql table rejected",
			src:  "```text\n+----+\n| id |\n+----+\n|  1 |\n+----+\n1 row in set (0.00 sec)\n```\n",
			want: 0,
		},
		{
			name: "multi-column box with vertical arrow accepted",
			src:  "```text\n+-------+-------+\n| Input | State |\n+-------+-------+\n    ▼\n  Output\n```\n",
			want: 1,
		},
		{
			name: "img inside textarea ignored",
			src:  "<div><textarea><img src=\"example.png\"></textarea></div>\n",
			want: 0,
		},
		{
			name: "img inside svg CDATA not double-counted",
			src:  "<svg>\n<text><![CDATA[1 > 0 <img src=example.png>]]></text>\n</svg>\n",
			want: 1,
		},
		{
			name: "rootless badges/ relative path excluded",
			src:  "## Status\n\nThe current build status is ![CI](badges/ci.svg).\n",
			want: 0,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rep, err := cogload.Analyze([]byte(tc.src))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if rep.Diagrams != tc.want {
				t.Errorf("%s: Diagrams = %d, want %d", tc.name, rep.Diagrams, tc.want)
			}
		})
	}
}

func FuzzDiagramDetection(f *testing.F) {
	seeds := []string{
		"![Architecture](arch.png)\n\n# First\n\nBody prose.\n",
		"See <span title=\"<img src='example.png'>\">this</span>.\n",
		"<div><textarea><img src=\"example.png\"></textarea></div>\n",
		"<svg>\n<text><![CDATA[1 > 0 <img src=example.png>]]></text>\n</svg>\n",
		"```text\n+----+-----+\n| id | tag |\n+----+-----+\n\n+------+---+\n| name | x |\n+------+---+\n```\n",
		"```text\n+-------+-------+\n| Input | State |\n+-------+-------+\n    ▼\n  Output\n```\n",
		"```text\n+---+---+\n| A | B | --> | C |\n| D | E | --> | F |\n+---+---+\n```\n",
		"# Heading ![Logo](arch.png)\n\nProse.\n",
		"<img alt=\"src=arch.png\" src=\"https://img.shields.io/badge/ci-ok\">\n",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		rep, err := cogload.New().Analyze(ctx, data)
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("Analyze took %v on %d-byte input %q", elapsed, len(data), string(data[:min(len(data), 120)]))
		}
		if err != nil {
			return
		}
		sum := 0
		for _, s := range rep.Sections {
			if s.Diagrams < 0 {
				t.Fatalf("negative Section.Diagrams = %d", s.Diagrams)
			}
			sum += s.Diagrams
		}
		if sum != rep.Diagrams {
			t.Fatalf("sum(Sections.Diagrams) = %d != Report.Diagrams = %d", sum, rep.Diagrams)
		}
	})
}
