// Package skills embeds the Markdown that the read_workflow tool serves. The
// files under this directory stay the single source: the apm channel ships them
// from disk and the MCP server serves the same bytes from the binary.
//
// Files holds only each skill's SKILL.md and its Markdown references, so the
// read_workflow tool can never serve a script. Native holds the wider set the
// Skills extension serves. Evals are in neither.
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

// Native holds every file the native Skills extension serves: each skill's
// SKILL.md, its Markdown references, its helper scripts and its agent metadata.
// The skill manifest lists each file with its size and digest, so a host can
// verify what it reads and bind approval to the whole set. The evals directory
// is never embedded here, so no channel can serve it. read_workflow serves the
// Markdown in Files only and never a script.
//
//go:embed cognitive-load-writer/SKILL.md cognitive-load-writer/references/*.md
//go:embed mermaid-base/SKILL.md mermaid-base/references/*.md mermaid-base/scripts/*.py
//go:embed mermaid-diagram-builder/SKILL.md mermaid-diagram-builder/references/*.md mermaid-diagram-builder/agents/*.yaml
//go:embed mermaid-preview-refinement/SKILL.md mermaid-preview-refinement/agents/*.yaml
//go:embed mermaid-publishing/SKILL.md mermaid-publishing/references/*.md mermaid-publishing/agents/*.yaml
var Native embed.FS

// Names lists the bundled skills in serving order: the writer first, then the
// four Mermaid skills.
var Names = []string{
	"cognitive-load-writer",
	"mermaid-base",
	"mermaid-diagram-builder",
	"mermaid-preview-refinement",
	"mermaid-publishing",
}
