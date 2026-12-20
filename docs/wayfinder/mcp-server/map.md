# Map: MCP server for sesame-street-reader

This file is the wayfinder map. It is an index, not a store. Each decision lives in one ticket file under [`issues/`](issues/).

## Destination

**Complete.** The [MCP server spec](../../plans/mcp-server.md) and [ADR 0007](../../adr/0007-local-mcp-server.md) cover all 22 decisions. Server implementation is a separate effort.

## Notes

**Domain.** Use the terms in `CONTEXT.md`. Any Markdown this effort writes MUST pass `sesame-street-reader cogload` and the `cognitive-load-writer` skill.

**Tracker.** This folder is the tracker of record for this map. It needs no Beads access. The `Beads` line in each issue file is history. Ignore it.

**Next.** The [Work Items](../../plans/mcp-server-tickets/README.md) track the implementation.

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
    T10[10 Auto-install consent]:::done
    T11[11 Release channels]:::done
    T08[08 Served skill: tools or CLI]:::done
    T12[12 Draft descriptions and instructions]:::done
    T13[13 Verification]:::done
    T14[14 File access boundary]:::done
    T15[15 Native Mermaid validation]:::done
    T16[16 Opt-in host registration]:::done
    T17[17 MCP Registry listing]:::done
    T18[18 Result size limits]:::done
    T19[19 Telemetry for MCP tool calls]:::done
    T20[20 Sidecar reuse across measurements]:::done
    T21[21 Skill version compatibility]:::done
    T22[22 MCP documentation and glossary]:::done
    T09 --> T15
    T05 -.-> T07
    T06 -.-> T07
    T01 -.-> T09
    T02 -.-> T09
    T04 -.-> T10
    T03 --> T11
    T11 --> T13
    T11 --> T16
    T14 --> T16
    T11 --> T17
    T07 --> T08
    T07 --> T12
    T09 --> T12
    T10 --> T12
    T10 --> T13
    T12 --> T13
    T07 --> T13
    T07 -.-> T14
    T07 --> T18
    T13 --> T18
    T18 --> T19
    T10 --> T20
    T18 --> T20
    T08 --> T21
    T09 --> T21
    T20 --> T22
    T21 --> T22
    classDef done fill:#e5e7eb,stroke:#6b7280,color:#111
```

All tickets are resolved. Solid arrows show blockers. Dotted arrows show supporting context.

## Decisions so far

- [Go SDK support for the Skills extension](issues/01-go-sdk-skills-extension.md): Go SDK v1.9.1 can serve the extension with a hand-written skills layer.
- [Which MCP clients load skills today](issues/02-client-skills-support.md): Claude Code and VS Code do. Codex, Cursor, and MCPB installs do not.
- [MCPB packaging for a Go binary with large models](issues/03-mcpb-packaging.md): The bundle holds the binary plus `uv`. Models stay in the per-user data root.
- [Long-running operations in MCP 2026-07-28](issues/04-long-running-operations.md): Three install designs are viable. A stdio server dies with its host.
- [Tool-design guidance in the mcp-server-dev skills](issues/05-tool-design-guidance.md): One tool per action. Descriptions are contracts. Ordering hints go in server instructions.
- [Stdout writes on the code paths the server will reuse](issues/06-stdout-audit.md): Stdout is clean below Cobra. The JSON payload builders need extracting from `cmd/`.
- [Workflow tool list and input shape](issues/07-workflow-tool-list.md): Five tools cover measurement and configuration. Both measure tools accept `path` or `text`.
- [Does the served writer skill call tools or the CLI](issues/08-served-skill-tools-or-cli.md): One byte-identical skill. It prefers the tools and falls back to the CLI.
- [Workflow delivery to clients without the Skills extension](issues/09-fallback-without-skills-extension.md) — `read_workflow` serves Markdown from all five skills on demand.
- [Consent and failure behaviour for model auto-install](issues/10-auto-install-consent.md) — Ask by default. Return available metrics while setup runs in the background. Retry failures manually.
- [Release channels for the MCP server](issues/11-release-channels.md) — Existing CLI installs gain opt-in registration. Each release adds macOS arm64 and Windows x64 bundles.
- [Draft tool descriptions and server instructions](issues/12-tool-descriptions-draft.md) — All six tools have approved wording. Measurement notices vary by setup mode.
- [How we prove the server and its tools work](issues/13-verification.md) — Pull requests test stdio and shared CLI values. Both bundles must pass real setup and repair before publication.
- [File access boundary for path arguments](issues/14-file-access-boundary.md) — The most specific folder controls project access. User Preferences stay editable. Documents may be up to 1 MiB.
- [Mermaid validation when a native host denies execution](issues/15-native-mermaid-validation.md) — Both the writer and server explain the manual check.
- [Opt-in registration through host CLIs](issues/16-host-registration.md) — The register command invokes Codex or Pi. Oh My Pi users merge a JSON entry.
- [Listing the server in the MCP Registry](issues/17-mcp-registry.md) — Defer until clients can select a compatible bundle from one listing.
- [Result size limits for measurement and configuration tools](issues/18-result-size-limits.md) — Five tools cap results at 64 KiB and text at 20 KiB. `read_workflow` is exempt.
- [Telemetry for MCP tool calls](issues/19-tool-telemetry.md) — Each attempt gets an independent trace. Five measurements track call volume, concurrency, duration and sizes.
- [Sidecar reuse across repeated measurements](issues/20-sidecar-reuse.md) — Use fresh Unix sockets. Reuse private children for 10 idle minutes.
- [Skill version compatibility](issues/21-skill-version-compatibility.md) — Follow the connected server. Refresh once on conflict and stop only the unresolved step.
- [MCP documentation and glossary](issues/22-documentation-and-glossary.md) — Separate channel choice, setup, usage and terms. Test examples and synced references.

## Not yet specified

No open decisions remain.

## Out of scope

- **Hosted remote server.** The tool measures local files and needs local models.
- **Retiring the CLI or the `apm` skill.** Peter chose "added alongside both".
- **MCP apps UI widgets.** This effort has no interactive widget surface.
- **Writing the server.** This map ends at the spec and ADR.
