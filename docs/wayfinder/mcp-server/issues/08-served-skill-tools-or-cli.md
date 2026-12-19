# Does the served writer skill call tools or the CLI

- Type: grilling
- Status: resolved
- Blocked by: 07
- Beads: `ssr-7yr.8`

## Question

The `cognitive-load-writer` skill tells the agent to run `sesame-street-reader cogload --json`. When served over MCP, does the skill text reference MCP tools instead? If so, is it one source with two renderings, or two maintained copies?

## Answer

One skill serves both surfaces. Decided with Peter on 2026-12-16.

```mermaid
flowchart TD
    S[SKILL.md, surface-neutral workflow] --> Q{Is measure_document available?}
    Q -->|Yes| M[references/measure-with-mcp.md]
    Q -->|No| C[references/measure-with-cli.md]
```

**Shape.**

- `skills/cognitive-load-writer/` stays the single source. Both channels deliver the same bytes for `SKILL.md` and `references/`.
- Nothing is rendered or templated. No second copy exists.
- Same-release copies agree. For differing copies, follow [Skill version compatibility](21-skill-version-compatibility.md#answer). It also [assigns its rules](21-skill-version-compatibility.md#where-agents-find-the-rules) to `SKILL.md` and `measure-with-mcp.md`.

**Routing.** The skill prefers the MCP tools when `measure_document` is available. Otherwise it uses the CLI.

- A host may expose `measure_document` but disable `update_target_values`.
- The skill then reports the write as unavailable. It MUST NOT route the write through the CLI.

**Where names live.**

| File | Holds |
| --- | --- |
| The body of `SKILL.md` and the unsynced shared references | Neutral verbs only, such as "measure the Document" and "list Target Values". |
| `references/measure-with-mcp.md` | All six tool names and their workflow. |
| `references/measure-with-cli.md` | The `cogload`, `preferences`, `vocabulary`, and `analyze` commands. |

- The front-matter description keeps its CLI trigger words and adds the five measurement and configuration tools.
- It omits [`read_workflow`](09-fallback-without-skills-extension.md). An agent reading the skill already has the entry point.
- The existing CLI mentions move into `measure-with-cli.md`, apart from the synced mirrors below.
- Payload paths, exit codes, stderr warnings, and flags are surface-specific too. Each surface file owns its own.
- The preference-write steps also live in the surface files.

**Synced mirrors.** Two references are byte-synced copies of canonical docs. `skills_reference_sync_test.go` enforces the match.

| Mirror | Canonical doc |
| --- | --- |
| `references/glossary.md` | `CONTEXT.md` |
| `references/metrics-reference.md` | `docs/cognitive-load-metrics-reference.md` |

- Both stay untouched and keep their CLI mentions.
- The canonical docs do not change for this decision.
- The "missing from `PATH`" advice and the temporary-copy rule move there too.
- On the MCP surface, `text` plus `directory` replaces the temporary copy.

**Tool gaps.** Two steps have no tool: `analyze` and `vocabulary init`.

- `measure-with-mcp.md` names the exact CLI command for each. It stays self-contained.
- The agent runs it only with a shell and a user request.
- Without a shell, the agent says the step is CLI-only.

**Served files.**

- The server serves `SKILL.md` and `references/`. It leaves `evals/` out.
- The four Mermaid skills never name the CLI. They are served unchanged.

**Drift check.** The spec MUST require a Go test over every file that carries names.

- It fails when `measure-with-mcp.md` names a tool the server does not register, or omits one.
- It fails when `measure-with-cli.md` names a command that Cobra does not register.
- It checks that the front-matter description names all five measurement and configuration tools and omits `read_workflow`.
- It checks subcommands too, such as `vocabulary init` and `preferences set`.
- It also covers the gap commands in `measure-with-mcp.md`.
