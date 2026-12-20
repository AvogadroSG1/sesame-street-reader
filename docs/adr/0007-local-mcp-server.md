# ADR 0007: Serve writing tools and skills from the local CLI

- Status: Accepted
- Date: 2026-12-19

## Context and Problem Statement

An agent revising one Section needs its metrics and the surrounding Document’s targets. Full CLI output can consume five to nine times the input size. Some hosts cannot run shell commands or load skills.

The Sidecar needs local models. Setup can outlast the host. A host may also start the server far from the project the user intends to share.

## Decision Drivers

- Keep the CLI and MCP results consistent for the same input and settings.
- Let users control project access, downloads and preference changes separately.
- Support hosts that expose only tools.
- Keep approved setup alive across host exits without retaining Documents.

## Considered Options

| Option | Benefit | Cost |
| --- | --- | --- |
| Call the CLI for each step | Reuse the command interface. | Shell access, large responses and repeated startup on Windows. |
| Ship a separate server | Release the integration independently. | Coordinate two binaries, model locations and versions. |
| Add a stdio command to the existing binary | Share measurement, setup and release code. | Isolate streams and manage concurrent calls in one process. |

## Decision Outcome

Add `sesame-street-reader mcp` to the existing binary. Each host starts a local process. Reserve stdin and stdout for JSON-RPC. Send diagnostics to stderr. The CLI and server share value builders.

Expose six tools. A compact index leads to whole Sections. Every measurement reads its input again. Reuse warm models across calls without retaining results.

Serve the writer and four Mermaid skills from the same sources as `apm`. Implement the beta Skills extension behind a small adapter. Keep `read_workflow` available for hosts that expose only tools.

The connected server governs MCP calls even when the local skill is newer. Check its live schemas and refresh once on conflict. Stop only the affected step if the conflict persists.

Users can register an installed CLI or open a platform bundle. Each bundle carries its executable and pinned `uv`. Models stay outside the archive. The most specific folder grant limits project access.

## Consequences

- A narrow grant can hide inherited settings. Report where discovery stopped.
- MCP measurement can trigger a large download. CLI `cogload` stays offline. Default to asking for one attempt. Keep available metrics useful during setup.
- CLI and MCP must agree on the installed model revision. A repair can replace a warm worker even when its path stays the same.
- A release must pass setup and repair on both supported bundle platforms. Unsigned bundles can still fail host policy.
- Native skill support varies. The fallback adds a second delivery path that needs byte comparisons and permission checks.

## Links

- [MCP server specification](../plans/mcp-server.md)
- [Sidecar daemon](0003-sidecar-unix-socket-daemon.md)
- [Bundled Mermaid skills](0004-bundle-mermaid-skills-in-package.md)
- [Metric preferences](0005-layered-toml-metric-preferences.md)
- [Sidecar provisioning](0006-self-provisioning-sidecar-and-homebrew-formula.md)
