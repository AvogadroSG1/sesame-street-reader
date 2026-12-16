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
    M -.->|two gaps only| C
```

**Shape.**

- `skills/cognitive-load-writer/` stays the single source. The `apm` channel and the MCP server deliver the same bytes.
- Nothing is rendered or templated. No second copy exists.
- A host with both the `apm` copy and the served copy holds harmless duplicates.

**Routing.** The skill prefers the MCP tools when `measure_document` is available. Otherwise it uses the CLI.

**Where names live.**

| File | Holds |
| --- | --- |
| `SKILL.md` and the shared references | Neutral verbs only, such as "measure the Document" and "list Target Values". |
| `references/measure-with-mcp.md` | The five tool names and their workflow. |
| `references/measure-with-cli.md` | The `cogload`, `preferences`, and `vocabulary` commands. |

- The front-matter description keeps its CLI trigger words and gains the tool names.
- The 16 existing CLI mentions move into `measure-with-cli.md`.
- The "missing from `PATH`" advice and the temporary-copy rule move there too.
- On the MCP surface, `text` plus `directory` replaces the temporary copy.

**Tool gaps.** Two steps have no tool: `analyze` and `vocabulary init`.

- `measure-with-mcp.md` names the exact CLI command for each.
- The agent runs it only with a shell and a user request.
- Without a shell, the agent says the step is CLI-only.

**Served files.**

- The server serves `SKILL.md` and `references/`. It leaves `evals/` out.
- The four Mermaid skills never name the CLI. They are served unchanged.

**Drift check.** The spec MUST require a Go test over the two surface files.

- It fails when `measure-with-mcp.md` names a tool the server does not register, or omits one.
- It fails when `measure-with-cli.md` names a command that Cobra does not register.
