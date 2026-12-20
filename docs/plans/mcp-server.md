# Local MCP server for sesame-street-reader

The [decision map](../wayfinder/mcp-server/map.md) records all 22 decisions. [ADR 0007](../adr/0007-local-mcp-server.md) records the architectural choice.

## Problem Statement

I want my agent to use my project’s terms and Target Values. My host may lack a shell or skill support. Full CLI output makes long drafts hard to review.

## Solution

Connect the installed CLI or open a bundle. Choose the folders to share. The agent can find the densest Sections, inspect their Prose Blocks and measure the revision. It can explain missing metrics while models install.

## User Stories

1. As a CLI user, I want to opt into MCP so that installing an upgrade leaves my host settings alone.
2. As a desktop user, I want one bundle for my platform so that setup works without shell tools.
3. As a team member, I want to verify the download so that I know which release I am running.
4. As a host user, I want to inspect an existing entry so that registration preserves my configuration.
5. As a reviewer, I want to share a read-only subtree so that the agent can measure a draft safely.
6. As a project owner, I want to grant writes to one folder so that the agent can update its Project Config.
7. As a writer, I want to check the destination before drafting so that I use the right Vocabulary Sets.
8. As a writer, I want to measure inline text so that I can review a draft before saving it.
9. As an editor, I want ranked Sections so that I can focus on the largest differences from my targets.
10. As an editor, I want a position for each heading so that I can distinguish repeated headings.
11. As a reviewer, I want to opt into Sentence text so that I control how much prose appears in the result.
12. As an agent, I want complete Sections and continuation positions so that I can request missing details.
13. As an author, I want a fresh measurement after each edit so that I can see its effect.
14. As a maintainer, I want the winning source of each setting so that I can explain inherited values.
15. As a user, I want to remove an override so that an inherited target can apply again.
16. As a user, I want a failed edit to preserve the original file so that I can retry safely.
17. As a first-time user, I want to approve model downloads so that I control disk and network use.
18. As an offline user, I want available metrics and reasons for gaps so that I can keep writing.
19. As a desktop user, I want a repair command for my installation so that I fix the right Sidecar.
20. As a frequent reviewer, I want to reuse warm models so that successive checks start quickly.
21. As an agent, I want the writer workflow through a tool so that I can work without a shell.
22. As a diagram author, I want a manual check so that I can decline script execution.
23. As an operator, I want call timings and sizes so that I can diagnose slow tools without collecting drafts.
24. As a release maintainer, I want real setup checks so that users receive the same bundles we tested.
25. As a writer, I want to recognize stale instructions so that I can update the right installation.
26. As a new user, I want a tested example so that I can verify my first measurement.

## Implementation Decisions

The linked decision answers define the detailed contracts and acceptance cases. Implementers MUST follow them, including literal wording, limits and recovery rules. The tables below identify which contract governs each operation.

### Start the server

Run `sesame-street-reader mcp` over stdio. Use the [Go SDK v1.9.1 and Skills adapter](../wayfinder/mcp-server/issues/01-go-sdk-skills-extension.md#answer) for MCP 2026-07-28. Support legacy initialization too.

Follow the [stdout audit](../wayfinder/mcp-server/issues/06-stdout-audit.md#answer) and its [stream isolation requirements](../research/mcp-stdout-audit.md#refactors-a-spec-would-need-to-require). Only JSON-RPC may read stdin or write stdout. Handlers MUST call libraries directly. Extract the CLI payload builders, target differences and lazy Sidecar startup.

Pass directories, environment and writers explicitly. Isolate child streams. Contain panics at the call boundary. Preserve ordinary CLI output and exit codes.

### Connect a host

[Registration](../wayfinder/mcp-server/issues/16-host-registration.md#answer) is per user and opt-in. Save one verified, stable absolute executable, folder arguments and an explicit mode. Default registration to `ask` even if the shell says otherwise.

| Host | Supported version | Action |
| --- | --- | --- |
| Codex | 0.179.x | Check the user and effective entries. Use the host CLI. |
| Pi | 1.10.0 through 1.x | Inspect global settings without starting servers. Use the host CLI. |
| Oh My Pi | 19.8.2 through 19.x | Print one mergeable JSON object. Send pending status and instructions to stderr. |

Serialize automatic changes. Leave exact matches alone. Stop on conflicts. Recheck before adding and verify afterwards. A different editor can still race the host CLI. Provide manual setup and removal steps.

### Enforce project access

Apply the [file access boundary](../wayfinder/mcp-server/issues/14-file-access-boundary.md#answer) during each operation. Never use host roots to enlarge access.

- Use absolute folder groups after `--read-only` and `--writable`. Explicit grants replace defaults. The most specific grant wins.
- Direct and bundle launches default to read-only access under the startup directory. An empty folder group adds no paths there.
- When both folder flags are omitted, registration saves the registration directory as read-only. It rejects an implicit home or root grant. It also rejects any empty folder group.
- Resolve relative tool inputs from startup. Reject escapes and linked write paths. Check implicit reads and atomic replacement too.
- Stop each settings search at the governing folder or its usual earlier stop. Return `boundary_notices` only for searches the grant shortened.
- Accept regular UTF-8 text or decoded inline text through 1 MiB. Reject NUL bytes. Reject invalid requests before setup or mutation.

### Measure and configure

Follow the [workflow inputs](../wayfinder/mcp-server/issues/07-workflow-tool-list.md#answer) and [approved discovery text](../wayfinder/mcp-server/issues/12-tool-descriptions-draft.md#answer). Use identical instructions for discovery and initialization. Apply [tool design rules](../wayfinder/mcp-server/issues/05-tool-design-guidance.md#answer) to every schema and annotation.

| Tool | Input | Successful result |
| --- | --- | --- |
| `measure_document` | Source and optional `index_start` | Document metrics, signed differences and a page of the Section index. |
| `measure_sections` | Source, ordered `sections` and optional `include_text` | Whole Sections with line numbers and Prose Block metrics. Sentence text defaults off. |
| `list_target_values` | File or directory `path` | Effective Target Values and their winning sources. |
| `list_vocabulary_sets` | Explicit `directory` | Active Vocabulary Sets. |
| `update_target_values` | Scope, edits and project directory when applicable | Complete effective values and sources after the edit. |
| `read_workflow` | Optional exact `file` key | Bundled Markdown and Mermaid guidance. Omission adds the full index. |

Both measurements MUST take exactly one of `path` or `text`. Only text accepts `directory`. Omission for text skips project discovery. Re-measure on every call.

Rank the top three Sections per metric across the Document. Use absolute differences where a target exists. Show signed differences. Otherwise rank raw values. State the rule. Keep targets diagnostic.

Only `update_target_values` may edit preferences. Require disjoint `set` and `unset` collections with at least one edit. Validate the full change and response before writing atomically.

- `project` requires one existing writable directory. Never redirect a failed change.
- `user` forbids a directory. User Preferences remain editable with read-only projects.

### Bound responses

Return schema-valid `structuredContent` and the same compact JSON in one text block. Tool errors carry `isError: true` and a recovery hint.

Enforce [both inclusive limits](../wayfinder/mcp-server/issues/18-result-size-limits.md#answer) except on `read_workflow`. Allow 65,536 UTF-8 bytes for the encoded result and 20,480 for decoded text. Count SDK fields and both copies. Exclude the JSON-RPC envelope. Check pre-handler errors too.

- Page complete index rows. Return `section_count` and, when needed, `next_index_start`. Restart at zero after input, settings or model changes.
- For ambiguous headings, return a tool error. List all matching positions if they fit. Otherwise direct the caller to the index.
- Preserve repeated selectors. Fit the longest whole prefix with every omitted position in `omitted_positions`. Include the summary `showing N of M Sections` on partial success.
- Fail with a bounded hint if no row or Section fits. Never truncate JSON. Configuration results must fit in full before any write.

### Deliver the workflow

Use one [writer source](../wayfinder/mcp-server/issues/08-served-skill-tools-or-cli.md#answer) across `apm` and MCP. Keep shared steps in the writer. Separate MCP and CLI details into their own references. Prefer MCP when `measure_document` is available. Never bypass a disabled write through the CLI.

Keep `analyze` and `vocabulary init` CLI-only. Require a shell and a user request to run either. Explain the limitation when the host lacks a shell.

Serve the writer and all four Mermaid skills. Embed eligible files at build time. Exclude evals. Advertise `io.modelcontextprotocol/skills` and base Resources. Follow the [Skills extension](https://modelcontextprotocol.io/extensions/skills/overview) for complete manifests.

- Bind each skill name to its directory. Enforce 512 files and 16 MiB per skill. Preserve frontmatter. Compute SHA-256 and byte length from each served file.
- Implement paged `skills/list`, independent `skills/get` and `resources/read` for `skill://` URIs. Keep entries whole. Include `ttlMs` and `cacheScope`. Set `resultType` to `complete`. Reject unknown URIs with JSON-RPC `-32602`.
- Offer [read_workflow](../wayfinder/mcp-server/issues/09-fallback-without-skills-extension.md#answer) regardless of [host support](../wayfinder/mcp-server/issues/02-client-skills-support.md#answer). Default to the writer entry. Return only indexed Markdown. Never open a host file, serve a script through this tool or grant execution rights.
- Apply the [approved Mermaid rule](../wayfinder/mcp-server/issues/15-native-mermaid-validation.md#answer) to native and fallback guidance. Without an approved validator, use the manual checklist and disclose the skipped automation.

### Resolve skill conflicts

Follow the [connected server’s guidance](../wayfinder/mcp-server/issues/21-skill-version-compatibility.md#answer) for MCP and the local skill for CLI use. The agent MUST check live tool names, input parameters and result schemas. Add no workflow version field.

The writer skill carries these rules. Both channels serve the same two files.

| Home | Carries |
| --- | --- |
| `SKILL.md` | Channel-neutral rules. Keep each copy with its origin. A denial stands on every channel. |
| `references/measure-with-mcp.md` | The schema check, the single refresh, the stop rule and the upgrade guidance. |
| Server instructions | No compatibility text. Keep the [approved wording](../wayfinder/mcp-server/issues/12-tool-descriptions-draft.md#server-instructions) unchanged. |

| Situation | Guidance to use | Recovery |
| --- | --- | --- |
| Both copies agree | Use the selected server’s workflow for MCP. | No upgrade or redundant read. |
| Older local copy | Use verified guidance from that server. | Update the local skill through its original installation channel. |
| Older server | Use only its exposed tools, parameters and results. | Upgrade the CLI or replace the bundle for newer features. |
| Tools-only host | Use the same server’s workflow index and exact Markdown keys. | Retrieve only missing or conflicting guidance. |
| No MCP measurement surface | Use the local CLI workflow if permitted. | Report missing access or dependencies. |

1. Check the advertised schema before a call. On a conflict, refresh discovery and the affected guidance once.
2. If the conflict persists, stop only the affected step. Explain the missing capability and suggest the relevant upgrade.
3. After an upgrade, reconnect and rediscover.

Never guess renamed arguments, replay writes or mix reference versions.

A disabled tool, denied file or declined script stays denied across channels. Reading Markdown cannot activate another skill.

Native approval is a host duty. The server cannot enforce it.

| Party | Responsibility |
| --- | --- |
| Server | Serve each file’s byte length, SHA-256 digest and intact frontmatter. Any change to a served file changes its manifest entry. |
| Host | Bind native approval to the server and complete manifest. Verify sizes, digests and frontmatter. Renew approval after any manifest change. |

### Start and repair models

Follow the [consent contract](../wayfinder/mcp-server/issues/10-auto-install-consent.md#answer) for both measurement tools. Only missing managed files can trigger setup. Neither an inference failure nor a broken interpreter override qualifies.

| Effective mode | Start condition | Discovery hints |
| --- | --- | --- |
| `ask` or unset | A matching retry explicitly approves one attempt after form elicitation. | May write, open world, non-idempotent. |
| `always` | Eligible missing files, with no live install or outstanding failure. | Same as ask. |
| `never` | No automatic setup. | Read-only, closed world, idempotent. |

Read `SESAME_MCP_AUTO_INSTALL` at launch. Invalid values select `never` and warn once on stderr. Both measurements are non-destructive. An absent prompt or retry grants nothing. Decline or cancellation suppresses prompts for this session.

Share one lock and persistent install state per root. Detach approved setup so it can [survive host exit](../wayfinder/mcp-server/issues/04-long-running-operations.md#answer). Return available metrics promptly with stage, model availability and reasons for gaps. Preserve all seven Go metrics and any working model results.

After failure or interruption, require manual repair. Supply a shell-quoted command for the running executable and effective root. For a broken override, explain how to fix it instead. Later calls must detect recovery.

### Reuse loaded models

Follow the [Sidecar lifecycle](../wayfinder/mcp-server/issues/20-sidecar-reuse.md#answer). Never cache a Document, parse or index. Keep Go work concurrent. Queue one exclusive Sidecar turn per Document in arrival order. After 25 seconds waiting, return Go metrics with a busy reason.

| Transport | Reuse | During setup at that root |
| --- | --- | --- |
| Unix daemon | Open a fresh socket per measurement. Always close it afterwards. | Never dial, probe or start a fallback. |
| Windows or Unix private stdio | Reuse one healthy child per server for ten idle minutes. | Only reuse a safe idle child that needs no changing files. |

Coordinate installer mutation with worker startup through the ready handshake. Recheck the root before queueing and on admission. Publish a new revision atomically after every successful install or repair. CLI and MCP share the revision in the daemon key.

Recheck capabilities each time. Retire stale private workers. Cancel only the affected waiter or client. Discard failed batches without replay. On exit, reap owned children and leave shared daemons and approved installers independent.

### Observe calls

Apply the [telemetry contract](../wayfinder/mcp-server/issues/19-tool-telemetry.md#answer). Each dispatched tool attempt starts an independent server trace before validation. Finish exactly once when the response is ready. Preserve committed outcomes across disconnects.

Record active and completed calls, duration and both final byte counts. Use fixed tool and outcome labels. Exclude request content, paths, settings, raw errors and incoming trace context.

Keep export off without endpoints. Failures must leave service usable. Limit diagnostics to one generic stderr warning. Give both providers one five-second shutdown budget.

### Ship the server

Follow the [release contract](../wayfinder/mcp-server/issues/11-release-channels.md#answer). Ship macOS arm64 and Windows x64 [binary bundles](../wayfinder/mcp-server/issues/03-mcpb-packaging.md#answer) with the matching CLI release. Bundle the verified platform build of `uv` and its licences. Keep models in the user data root.

Both bundles expose two independent directory lists and the setup mode. Launch the bundled executable and prefer its bundled `uv`. Publish only tested bytes with checksums and provenance. Document manual upgrades and unsigned bundle restrictions.

### Document the workflow

Implementation MUST follow the [documentation and glossary requirements](../wayfinder/mcp-server/issues/22-documentation-and-glossary.md#answer).

| Document | Reader task | Required coverage |
| --- | --- | --- |
| [README](../../README.md) | Choose a starting point. | Compare CLI, local skill and MCP. Link one short measurement walkthrough and setup. |
| [Setup guide](../../SETUP.md) | Install, verify and recover. | Show bundle selection and upgrades, registration and removal, folder defaults, consent and manual repair. |
| [Usage guide](../usage.md) | Run the workflow and diagnose differences. | Show all six tools, paging, permissions, partial metrics, Sidecar reuse and mismatched skill copies. |
| [Domain glossary](../../CONTEXT.md) | Interpret the contracts. | Define MCP Host, MCP Server, MCPB Bundle and Folder Grant. Distinguish a private Sidecar from the shared daemon. |
| [Agent instructions](../../AGENTS.md) | Find the specs and packages. | List ADR 0007 and this specification. Add the new packages to the Package Map. |

Keep the writer glossary byte-identical to the domain glossary. Keep the metrics mirror identical from the metrics table header onwards. Update the canonical source and its mirror together when affected.

## Testing Decisions

The primary test runs the real server over stdio. Assert what a host observes. Use focused Go tests for contracts and failure cases. Follow the [verification matrix](../wayfinder/mcp-server/issues/13-verification.md#answer) for fixtures and expected outcomes.

Pull request checks MUST pass before merge. Both bundles MUST pass real setup and repair before publication. After publication, report failures by install channel.

| Gate | Exercise | Required evidence |
| --- | --- | --- |
| Pull request | Launch the real command over stdio in Go BDD. | Both discovery paths, all six tools and clean JSON-RPC on success and failure. |
| Pull request | Compare shared values with CLI JSON using identical inputs, settings and model state. | Exact equality, with narrower searches explained by boundary notices. |
| Pull request | Run table-driven Go cases and controlled installers, clocks, workers and host CLIs. | Consent, concurrency, cancellation, recovery and containment across both transports. |
| Pull request | Verify schemas, discovery fixtures, skill manifests and indexed reads. | Matching bytes, digests, approved text and bounded errors. |
| Pull request | Capture raw stdio and local OTLP signals. | Both byte limits at and around each boundary, correct outcomes and no private markers. |
| Pull request | Validate both bundles and run controlled setup and repair. | Correct architecture, pins, launch arguments and rejection of corrupt archives. |
| Before publication | Run real setup and repair from each bundle on its target OS. | All thirteen metrics after repair without relying on a CLI or uv on PATH. |
| After publication | Smoke-test Homebrew, Scoop and the Windows Install Script. | Matching version, tool discovery, workflow read and measurement. Report any failing channel. |

Build on the existing Go BDD suite, CLI parity corpus, skill reference sync tests and telemetry collector tests. Keep cross-OS parity intact. MCP Inspector is optional.

Keep the nine CLI writer evals. Live agent runs stay outside CI. When wording or workflows change, the author MUST run the separate MCP cases and share tool traces for review.

### Check skill compatibility

Pull request checks cover what the server guarantees. Live agent and host behaviour stays outside CI.

| Scope | Where it runs | Required evidence |
| --- | --- | --- |
| Server manifest | Pull request Go tests | `skills/list` and `skills/get` return stable byte lengths, SHA-256 digests and intact frontmatter. Changing any served file changes its entry. |
| Served rules | Pull request Go tests | Both writer files carry their compatibility rules. The server instructions still match the approved text. |
| Agent behaviour | Manual MCP cases | Matching copies and both mismatch directions on native and tools-only hosts. |
| Host approval | Manual host check | A changed manifest requires new approval on a native host. |

The manual rows extend the [agent review cases](../wayfinder/mcp-server/issues/13-verification.md#review-agent-behaviour). The author runs them when wording or workflows change.

- Check a denied write, a missing tool, a renamed parameter and a missing result field. Verify no fallback bypass or repeated mutation.
- Test recovery after one refresh. If a conflict persists, check that unaffected steps continue.
- Verify that a reconnect uses the upgraded server’s guidance.

### Check documentation on pull requests

- Parse documented tool examples against the advertised schemas. Run launch and registration examples against isolated folders and fake hosts. Include spaces, missing models and a rejected grant.
- Run the existing reference sync tests. Check glossary links and compare documented tool and flag names against discovery and command help.

## Out of Scope

- Hosting a remote server or adding interactive widgets.
- Retiring the CLI or `apm`, writing Documents or Vocabulary Sets, or exposing every CLI command.
- Adding a model management tool or sending progress after a call completes.
- Certificate signing and [Registry publication](../wayfinder/mcp-server/issues/17-mcp-registry.md#answer). Revisit listing when clients can select the compatible bundle reliably.

## Further Notes

The map ends with planning. The implementation effort owns server code, packaging, host checks and user documentation.

The [Work Items](mcp-server-tickets/README.md) split that effort into 17 slices with blocking edges. That folder is the tracker of record. It needs no Beads access.
