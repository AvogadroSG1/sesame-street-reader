# Work Items for the local MCP server

These 17 Work Items implement the [MCP server specification](../mcp-server.md). Each cuts one thin path through the server that a host can observe.

**Tracker.** This folder is the tracker of record. It needs no Beads access. Each Work Item is one file. Its `Status` line is the truth.

## Read first

| Document | Use it for |
| --- | --- |
| [Specification](../mcp-server.md) | The contract for every tool, limit and gate. |
| [ADR 0007](../../adr/0007-local-mcp-server.md) | Why the server lives in the CLI binary. |
| [Decision map](../../wayfinder/mcp-server/map.md) | The 22 resolved decisions. Each Work Item links the ones that govern it. |
| [Glossary](../../../CONTEXT.md) | The domain terms to use in code and prose. |

## Track the work

| Operation | How |
| --- | --- |
| Find the frontier | Pick an `open` Work Item whose blockers are all `done`. Lowest number wins. |
| Claim | Set `Status: claimed` and `Claimed by` in the file. Update the table below. Commit before any work. |
| Record progress | Append a dated note under `## Progress` in the file. |
| Finish | Tick every criterion. Set `Status: done`. Update the table below. Add the pull request link under `## Progress`. |
| Get stuck | Set `Status: blocked`. Write the question under `## Progress`. Ask the human. |
| Find new work | Add a file with the next number. List its blockers. Add a row and an edge below. |

A status is one of `open`, `claimed`, `blocked` or `done`. Change the file and the table in one commit.

## Order of work

Start at 01. A Work Item is ready when every blocker is done.

```mermaid
flowchart TD
    T01["01 Prefactor"]
    T02["02 Walking skeleton"]
    T03["03 Folder Grants and inline text for measurement"]
    T04["04 Section index paging and result size limits"]
    T05["05 measure_sections"]
    T06["06 list_target_values and list_vocabulary_sets"]
    T07["07 update_target_values"]
    T08["08 Writer skill split and read_workflow fallback"]
    T09["09 Model consent, detached setup and manual repair"]
    T10["10 Native Skills extension"]
    T11["11 Sidecar reuse across MCP measurements"]
    T12["12 Tool call telemetry without private content"]
    T13["13 Opt-in host registration"]
    T14["14 MCPB Bundles for macOS arm64 and Windows x64 with pull request validation"]
    T15["15 Release publication and post-release smoke checks for the MCP Server"]
    T16["16 User documentation, glossary and documentation checks"]
    T17["17 Manual agent and host compatibility evals"]
    T01 --> T02
    T02 --> T03
    T02 --> T04
    T02 --> T09
    T03 --> T06
    T03 --> T13
    T03 --> T14
    T04 --> T05
    T04 --> T12
    T05 --> T08
    T06 --> T07
    T07 --> T08
    T08 --> T10
    T09 --> T11
    T09 --> T13
    T09 --> T14
    T10 --> T16
    T10 --> T17
    T11 --> T16
    T13 --> T15
    T13 --> T16
    T14 --> T15
    T14 --> T16
```

## Work Items

| Work Item | Delivers | Blocked by | Status |
| --- | --- | --- | --- |
| [01](01-prefactor.md) | Prefactor: stream-safe measurement builders | None | done |
| [02](02-walking-skeleton.md) | Walking skeleton: mcp serves measure_document over stdio | 01 | done |
| [03](03-folder-grants-and-inline-text-for-measurement.md) | Folder Grants and inline text for measurement | 02 | done |
| [04](04-section-index-paging-and-result-size-limits.md) | Section index paging and result size limits | 02 | done |
| [05](05-measure-sections.md) | measure_sections: inspect whole Sections by position | 04 | done |
| [06](06-list-target-values-and-list-vocabulary-sets.md) | list_target_values and list_vocabulary_sets | 03 | done |
| [07](07-update-target-values.md) | update_target_values: atomic preference edits | 06 | done |
| [08](08-writer-skill-split-and-read-workflow-fallback.md) | Writer skill split and read_workflow fallback | 05, 07 | done |
| [09](09-model-consent-detached-setup-and-manual-repair.md) | Model consent, detached setup and manual repair | 02 | done |
| [10](10-native-skills-extension.md) | Native Skills extension: list, get and skill resources | 08 | done |
| [11](11-sidecar-reuse-across-mcp-measurements.md) | Sidecar reuse across MCP measurements | 09 | done |
| [12](12-tool-call-telemetry-without-private-content.md) | Tool call telemetry without private content | 04 | done |
| [13](13-opt-in-host-registration.md) | Opt-in host registration: mcp register for Codex, Pi and Oh My Pi | 03, 09 | done |
| [14](14-mcpb-bundles-for-macos-arm64-and-windows-x64-with-pull-request-validation.md) | MCPB Bundles for macOS arm64 and Windows x64 with pull request validation | 03, 09 | done |
| [15](15-release-publication-and-post-release-smoke-checks-for-the-mcp-server.md) | Release publication and post-release smoke checks for the MCP Server | 13, 14 | claimed |
| [16](16-user-documentation-glossary-and-documentation-checks.md) | User documentation, glossary and documentation checks | 10, 11, 13, 14 | claimed |
| [17](17-manual-agent-and-host-compatibility-evals.md) | Manual agent and host compatibility evals | 10 | open |

## Rules for every Work Item

- Follow the linked decision answers, including literal wording, limits and recovery rules.
- Keep CLI output, exit codes and cross-OS parity unchanged.
- Keep stdout for JSON-RPC only.
- A denial stands on every channel.
- Measure every edited Markdown file with `sesame-street-reader cogload`.
- Keep each pull request to one Work Item.
