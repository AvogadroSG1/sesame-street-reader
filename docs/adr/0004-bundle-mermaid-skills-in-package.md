# ADR 0004: Bundle Core Mermaid Skills Inside the Package

- Status: Accepted
- Date: 2026-11-30

## Context and Problem Statement

`sesame-street-reader cogload` ships **Diagrammable Prose Density** as its thirteenth Cognitive Load Metric. The consumer-facing `skills/cognitive-load-writer` skill uses that metric to rewrite dense branching, state-lifecycle, and multi-actor prose into Mermaid diagrams.

The workflow relies on four Mermaid authoring skills: `mermaid-diagram-builder`, `mermaid-base`, `mermaid-preview-refinement`, and `mermaid-publishing`. They originated in a private authoring repository (`AvogadroSG1/ai_support`) and were previously referenced only as local-path `devDependencies` in `apm.yml`.

`AvogadroSG1/sesame-street-reader` is a **public** package. `TestAPMPackageManifest` forbids local paths in runtime `dependencies:` so remote `apm install` calls never fail. Pointing `dependencies.apm` at the private `ai_support` repository would also fail for any external consumer without access to that repo.

## Decision Drivers

- Public consumers running `apm install AvogadroSG1/sesame-street-reader` MUST receive both `cognitive-load-writer` and the Mermaid skills cleanly without private repository credentials.
- Consumers who install only `cognitive-load-writer` (for example via `apm install ... --skill cognitive-load-writer` or manual file copy) MUST still have a clear, honest fallback workflow.
- The package MUST remain compatible across all APM-supported harnesses (Claude Code, Copilot, Cursor, Codex, Agent Skills) rather than restricting delivery via a hardcoded `targets:` list in `apm.yml`.
- Bundled skills MUST be self-contained, with no `.DS_Store` artifacts and no machine-specific hardcoded paths such as `~/.claude/skills/...`.

## Considered Options

Three packaging options were evaluated for public `apm install` reliability and skill availability:

| Option | Packaging Approach | Public Install Behavior | Trade-off |
| --- | --- | --- | --- |
| Option A | Keep `dependencies.apm` empty and leave Mermaid skills external | Succeeds for public installs | Consumers never receive the Mermaid skills automatically and always fall back to the no-skills path. |
| Option B | Declare `AvogadroSG1/ai_support/...` in `dependencies.apm` | Fails for external consumers | Breaks `apm install` because `ai_support` is private. |
| Option C | Co-host the Core 4 Mermaid skills directly under `skills/` in this repository | Succeeds in one public `apm install AvogadroSG1/sesame-street-reader` | Uses APM's multi-skill `skills/<name>/SKILL.md` collection layout (`includes: auto`) to deploy `cognitive-load-writer`, `mermaid-diagram-builder`, `mermaid-base`, `mermaid-preview-refinement`, and `mermaid-publishing` together. Requires manual sync if upstream changes. |

## Decision Outcome

Chosen option: **Option C — Bundle the Core 4 Mermaid skills directly under `skills/` in `sesame-street-reader`**. This change also removes the four local `ai_support/.../mermaid-*` `devDependencies` entries and the restrictive `targets:` field from `apm.yml`.

- `mermaid-architecture-review` is intentionally excluded. It targets pre-implementation architecture audits rather than cognitive-load prose rewrites.
- `skills/mermaid-base` is cleaned up to strip `.DS_Store` and use relative `scripts/mermaid_validate.py` paths.
- `skills/cognitive-load-writer` keeps an explicit runtime skill check and ask-first fallback for users who install only `cognitive-load-writer` without the sibling Mermaid skills.

## Consequences

- **Positive:** One public `apm install AvogadroSG1/sesame-street-reader` delivers the full cognitive-load + Mermaid rewriting workflow with zero private-repo authentication failures. Advanced users can still cherry-pick with `--skill`.
- **Positive:** Removing `targets:` from `apm.yml` lets every consumer's own harness receive the skills.
- **Negative:** The four bundled Mermaid skills live as a copy in this repository. Maintainers must update them here when upstream improvements land in `ai_support`.
- **Migration path:** If the Mermaid skills are later published in a dedicated public repository, this package MAY switch from bundled `skills/mermaid-*` directories to pinned public entries in `dependencies.apm`.

## Links

- `apm.yml`, `plugin.json`, `skills_reference_sync_test.go`
- `docs/plans/diagrammable-prose-density.md`
- `skills/cognitive-load-writer/SKILL.md`
- `skills/cognitive-load-writer/references/diagram-rewrites.md`
