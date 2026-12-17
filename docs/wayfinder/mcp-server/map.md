# Map: MCP server for sesame-street-reader

This file is the wayfinder map. It is an index, not a store. Each decision lives in one ticket file under [`issues/`](issues/).

## Destination

A decision-complete spec at `docs/plans/mcp-server.md` plus one ADR in `docs/adr/`. Together they let an implementer build an installable MCP server with nothing left to decide. No server code is written on this map.

## Notes

**Domain.** Use the terms in `CONTEXT.md`. Any Markdown this effort writes MUST pass `sesame-street-reader cogload` and the `cognitive-load-writer` skill.

**Tracker.** This folder is the tracker of record for this map. Beads holds a copy as epic `ssr-7yr`, but that copy never reached the Beads remote.

| Operation | How |
| --- | --- |
| Find the frontier | Scan `issues/` for `Status: open` files whose `Blocked by` files are all `resolved`. Lowest number wins. |
| Claim | Set `Status: claimed` and save before any work. |
| Resolve | Append the answer under `## Answer`. Set `Status: resolved`. Add one line to **Decisions so far** below. |
| Ask the human | Always use the question tool, never free prose. |

**Settled while charting** (by Peter, 2026-12-15):

| Topic | Decision |
| --- | --- |
| Surface | The MCP server is added alongside the CLI and the `apm` skill install. Neither is retired. |
| Packaging | A `sesame-street-reader mcp` stdio subcommand in the existing Go binary, plus an MCPB bundle that wraps it. |
| Tools | A few workflow-shaped tools, not a 1:1 mirror of the CLI. |
| Skill content | The server carries `cognitive-load-writer` and all four Mermaid skills in full. |
| Skill delivery | Follow the MCP Skills extension (`io.modelcontextprotocol/skills`, SEP-2640). |
| Models | The Sidecar models auto-install on first use. |

**References every session should read.**

- [Skills extension overview](https://modelcontextprotocol.io/extensions/skills/overview.md)
- [Building with agent skills](https://modelcontextprotocol.io/docs/2026-07-28/develop/build-with-agent-skills.md)
- [Build a server](https://modelcontextprotocol.io/docs/2026-07-28/develop/build-server.md)

**Known watch-outs.**

- A stdio server MUST never write to stdout. A stray write corrupts the JSON-RPC stream.
- The Skills extension spec is marked beta. SDK and host support is still being implemented.
- A server declaring the extension MUST implement `skills/list` and `skills/get`. Each file needs a SHA-256 digest and byte size.
- A served skill's directory name MUST match its `name`. The limit is 512 files or 16 MiB per skill.
- Hosts treat skill content as untrusted. Running `mermaid_validate.py` needs per-skill user approval.

## Route

```mermaid
flowchart TD
    T01[01 Go SDK support]:::done
    T02[02 Client support]:::done
    T03[03 MCPB packaging]:::done
    T04[04 Long-running operations]:::done
    T05[05 Tool-design guidance]:::done
    T06[06 Stdout audit]:::done
    T07[07 Workflow tool list]:::done
    T09[09 Fallback without the Skills extension]:::done
    T10[10 Auto-install consent]:::ready
    T11[11 Release channels]:::ready
    T08[08 Served skill: tools or CLI]:::done
    T12[12 Draft descriptions and instructions]:::ready
    T13[13 Verification]:::ready
    T14[14 File access boundary]:::ready
    T15[15 Mermaid validation without scripts]:::ready
    T05 --> T07
    T06 --> T07
    T01 --> T09
    T02 --> T09
    T04 --> T10
    T03 --> T11
    T07 --> T08
    T07 --> T12
    T09 --> T12
    T07 --> T13
    T07 --> T14
    T09 --> T15
    classDef done fill:#e5e7eb,stroke:#6b7280,color:#111
    classDef ready fill:#dcfce7,stroke:#15803d,color:#111
```

Grey tickets are resolved. Green tickets are the frontier.

## Decisions so far

- [Go SDK support for the Skills extension](issues/01-go-sdk-skills-extension.md): Go SDK v1.9.1 can serve the extension with a hand-written skills layer.
- [Which MCP clients load skills today](issues/02-client-skills-support.md): Claude Code and VS Code do. Codex, Cursor, and MCPB installs do not.
- [MCPB packaging for a Go binary with large models](issues/03-mcpb-packaging.md): The bundle holds the binary plus `uv`. Models stay in the per-user data root.
- [Long-running operations in MCP 2026-07-28](issues/04-long-running-operations.md): Three install designs are viable. A stdio server dies with its host.
- [Tool-design guidance in the mcp-server-dev skills](issues/05-tool-design-guidance.md): One tool per action. Descriptions are contracts. Ordering hints go in server instructions.
- [Stdout writes on the code paths the server will reuse](issues/06-stdout-audit.md): Stdout is clean below Cobra. The JSON payload builders need extracting from `cmd/`.
- [Workflow tool list and input shape](issues/07-workflow-tool-list.md) covers five core tools. Two measure a Document by `path` or `text`. Two list configuration. One writes Target Values.
- [Does the served writer skill call tools or the CLI](issues/08-served-skill-tools-or-cli.md): One byte-identical skill. It prefers the tools and falls back to the CLI.
- [Workflow delivery to clients without the Skills extension](issues/09-fallback-without-skills-extension.md) adds a sixth tool. `get_workflow` reads writer and Mermaid guidance on demand.

## Not yet specified

- **MCP Registry listing.** Whether and how the server is published there. Waits on the release ticket.
- **Telemetry.** How tool calls map onto the shared tracer and meter in a long-lived server.
- **Windows.** The Sidecar is stdio-only on Windows. The effect on a long-lived server and the parity gate is unclear.
- **Skill versioning.** How an older `apm` copy behaves beside a newer binary. Both channels now share one source.
- **Sidecar daemon lifetime.** How the daemon's idle TTL interacts with a server that stays up all session.
- **macOS architecture.** MCPB switches on operating system only. The arm64 and x64 answer is open.
- **Docs and glossary.** New `CONTEXT.md` terms, plus README and SETUP changes.

## Out of scope

- **Hosted remote server.** The tool measures local files and needs local models.
- **Retiring the CLI or the `apm` skill.** Peter chose "added alongside both".
- **MCP apps UI widgets.** This effort has no interactive widget surface.
- **Writing the server.** This map ends at the spec and ADR.
