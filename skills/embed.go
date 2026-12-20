// Package skills embeds the Markdown that the read_workflow tool serves. The
// files under this directory stay the single source: the apm channel ships them
// from disk and the MCP server serves the same bytes from the binary.
//
// Only each skill's SKILL.md and its Markdown references are embedded. Evals,
// scripts and agent metadata stay out of the binary, so no tool can serve them.
package skills

import "embed"

// Files holds the servable Markdown of the writer and the four Mermaid skills.
//
//go:embed cognitive-load-writer/SKILL.md cognitive-load-writer/references/*.md
//go:embed mermaid-base/SKILL.md mermaid-base/references/*.md
//go:embed mermaid-diagram-builder/SKILL.md mermaid-diagram-builder/references/*.md
//go:embed mermaid-preview-refinement/SKILL.md
//go:embed mermaid-publishing/SKILL.md mermaid-publishing/references/*.md
var Files embed.FS

// Names lists the bundled skills in serving order: the writer first, then the
// four Mermaid skills.
var Names = []string{
	"cognitive-load-writer",
	"mermaid-base",
	"mermaid-diagram-builder",
	"mermaid-preview-refinement",
	"mermaid-publishing",
}
