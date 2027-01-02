# Agent Instructions for sesame-street-reader

This repository was scaffolded by `forge`.

## Working Agreement

- Use RFC 2119 terminology for requirements and decisions.
- Prefer Conventional Comments for review feedback.
- Use `bd` for task tracking after `bd init` bootstraps the repository.
- Keep shell operations non-interactive so agent runs do not hang (`cp -f`, `mv -f`, `rm -f`).
- Treat `CLAUDE.md` as a symlink to this file so Claude Code and Codex share one instruction source.
- After writing or editing Markdown docs, agents MUST run `sesame-street-reader cogload` and apply `cognitive-load-writer` before finishing. Target clean, crisp, visually scannable prose suited to a visual reader with ADHD (short sentences, concise blocks, tables for comparisons, and diagrams when relational structure earns one). See `docs/usage.md#agent-documentation-workflow`.

## Agent skills

- Issue tracker adapter (Beads CRUD, Wayfinding, and `kandev:ready` Execution Handoff): [`docs/agents/issue-tracker.md`](docs/agents/issue-tracker.md)

## Repository Map & Patterns

### Context & Specs

| Document | Purpose |
| --- | --- |
| `CONTEXT.md` | Canonical domain terms and `_Avoid_` list. |
| `docs/cognitive-load-metrics-reference.md` | Factual and definitional reference for all thirteen Cognitive Load Metrics (what each measures, why it matters, formulas, levers, and inspection granularity). |
| `docs/adr/0001-python-sidecar-for-syntax-metrics.md` | ADR for the Python Sidecar. |
| `docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md` | ADR for offline GLiNER expansion. |
| `docs/adr/0003-sidecar-unix-socket-daemon.md` | ADR for the per-user Unix-socket Sidecar daemon. |
| `docs/adr/0004-bundle-mermaid-skills-in-package.md` | ADR for bundling the Core 4 Mermaid skills inside `skills/`. |
| `docs/adr/0005-layered-toml-metric-preferences.md` | ADR for layered TOML metric preferences and top-down folder cascade. |
| `docs/adr/0006-self-provisioning-sidecar-and-homebrew-formula.md` | ADR for `sidecar install` and the Homebrew Formula. |
| `docs/adr/0007-local-mcp-server.md` | ADR for the local MCP server, its bundled skills, and the two MCPB Bundles. |
| `docs/adr/0008-serve-target-value-tuning-on-loopback.md` | ADR for local browser tuning and session authorization. |
| `docs/plans/mcp-server.md` | Specification for the local MCP server: tools, Folder Grants, model consent, host registration, bundles, and documentation checks. |
| `docs/plans/target-value-tuning.md` | Target Value tuning specification. |
| `docs/plans/cognitive-load-metrics.md` | Scope, measurement rules, and implementation decisions for the core Cognitive Load Metrics. |
| `docs/plans/cognitive-load-new-metrics.md`, `docs/plans/prose-comparison-density.md`, `docs/plans/diagrammable-prose-density.md` | Implementation plans covering the remaining implemented metrics (thirteen total). |
| `docs/releasing.md` | Label-driven release flow (`release:patch`, `release:minor`, `release:major`). |
| `docs/plans/metric-preferences.md` | Decision-complete specification for layered TOML metric preferences, `cogload` target/diff output, `preferences` CLI, and `cognitive-load-writer` integration. |
| `docs/plans/windows-x64-distribution.md` | Decision-complete specification for Windows x64 distribution parity, **Release Artifact**, **Install Script**, Scoop bucket, CI/parity gates, and implementation slices. |

### Package Map

| Package | Responsibility |
| --- | --- |
| `cmd/` | Cobra CLI commands (`analyze`, `cogload`, `mcp`, `mcp register`, `preferences`, `sidecar`, `vocabulary`) and OpenTelemetry bootstrap. |
| `sidecar/` | The Sidecar's uv project, lock, and model prefetch script, embedded by `embed.go` for `sidecar install`. |
| `Formula/` | Homebrew Formula source of truth. `release.yml` publishes it to the tap repo `AvogadroSG1/homebrew-sesame-street-reader`. |
| `internal/textstat/` | Pure-Go `textstat` 0.7.13 parity implementation and `testdata/golden.json`. |
| `internal/cogload/` | Markdown Prose Block parser, seven Go-computed Cognitive Load Metrics, and syntax-parser interface. |
| `internal/vocabulary/` | 3-layer TOML Vocabulary Set loader and cross-file conflict checks. |
| `internal/preferences/` | 15-key TOML schema, strict parser, layered XDG and folder cascade, atomic writer, and unrounded diff formatting. |
| `internal/sidecar/` | Embedded `tunits.py` JSON-lines client and auto-managed per-user Unix-socket daemon (with automatic stdio subprocess fallback) for spaCy `en_core_web_trf` and offline-pinned GLiNER. Windows is stdio-only. Every OS runs `tunits.py` from a hashed script cache file. macOS and Linux fall back to `python -c` when that cache is unusable. |
| `internal/hostenv/` | The one place that reads the process environment. An explicit `Env` carries variables, base directory, and user directories so a server can serve many callers. |
| `internal/measure/` | The `cogload --json` payload, target differences, and the measurement behind them. Shared by the CLI and the MCP Server. |
| `internal/settings/` | The effective Target Values and active Vocabulary Sets that `preferences list` and `vocabulary list` print. |
| `internal/syntaxsidecar/` | Lazy Sidecar start and the syntax-parser adapter. Windows has no packaged root. |
| `internal/grants/` | Folder Grants: launch argument syntax, validation, and the checks that keep each read and write inside a grant. |
| `internal/mcpserver/` | MCP tools, result limits, model consent, Sidecar reuse, native skills, tool telemetry, and local tuning sessions. Only JSON-RPC reaches stdout. |
| `internal/sidecarsetup/` | One install lock and one persistent install state per Sidecar root, shared by `sidecar install` and the MCP Server. |
| `internal/skillsext/` | The MCP Skills extension adapter (`skills/list` and `skills/get`) over an `fs.FS`. |
| `internal/hostreg/` | Opt-in `mcp register` for Codex, Pi, and Oh My Pi. `hostreg/fakehost/` and `hostreg/hosttest/` hold the fake hosts that tests run against. |
| `skills/` | Skill sources and the `embed.go` embed that `read_workflow` and the Skills extension serve. `skills/cognitive-load-writer/references/glossary.md` mirrors `CONTEXT.md` byte for byte. |
| `packaging/windows/` | Bundled `uv` pin (`uv.env`), vendored `uv` licences, and the Scoop manifest template (`scoop/sesame-street-reader.json`). |
| `scripts/install.ps1` | The Windows **Install Script**. Each release uploads it unchanged as `install.ps1`. |
| `scripts/release-windows/` | Go tool that checks the `uv` pin, assembles and verifies the Windows **Release Artifact**, and renders the Scoop manifest. |
| `packaging/macos/` | Bundled `uv` pin for the macOS arm64 MCPB Bundle (`uv.env`). It moves in step with `packaging/windows/uv.env`. |
| `scripts/mcpb/`, `scripts/mcpb-build.sh` | Go tool and script that assemble and validate the macOS arm64 and Windows x64 MCPB Bundles. The `mcpb` job in `ci.yml` runs them on pull requests. |
| `scripts/parity/` | Go tool that captures and compares the cross-OS parity corpus for `parity.yml`. |

### Established Patterns

- **Exit codes & errors**: `cmd/exit.go` maps `usageError` → exit `2` and all other errors → exit `1`. Cobra suppresses duplicate usage/error output, and `main.go` owns final stderr printing.
- **Releases**: A merged pull request with one release label cuts a release. `release-prepare.yml` sets the Formula tag before merge, and `release.yml` tags after merge. Agents MUST NOT create tags or edit the Formula `tag:` by hand.
  - `release.yml` also attests and uploads the Windows **Release Artifact** and **Install Script**.
  - It then pushes the Scoop manifest to `AvogadroSG1/scoop-sesame-street-reader` and dispatches `windows-release.yml` and `parity.yml`.
  - Agents MUST NOT edit the Scoop bucket by hand. Bundled `uv` bumps change all three `packaging/windows/` files in one pull request. See `docs/releasing.md`.
  - Releases are immutable. Fix a broken release by cutting a new version.
- **Sidecar degradation**: The Sidecar reports availability independently per model (`spacy` and `gliner`). A missing or failing model MUST mark only its dependent metrics `unavailable` with a reason (no silent heuristic fallback) and NEVER fail the seven pure-Go Cognitive Load Metrics.
- **MCP Server**: `mcp` writes only JSON-RPC to stdout. A denial stands on every channel. Tool arguments MUST NOT widen a Folder Grant. Setup steps live once, in `SETUP.md#9-connect-an-mcp-host-optional`. Other guides link to them.
- **Documentation checks**: `docs_mcp_test.go` guards the five MCP guides:
  - Each guide MUST hold its required coverage.
  - Tool examples MUST parse against the discovery schemas.
  - Launch and registration examples run against fake hosts.
  - Local links and anchors MUST resolve.
  - Update `CONTEXT.md` and both glossary mirrors together.
- **Verification**:
  - `mise run ci`: runs `gofmt`, `golangci-lint`, `go test -cover ./...`, `govulncheck`, and `mise run gremlins`.
  - `mise run bdd`: runs `go test ./features/` and supports `BDD_FEATURES` and `BDD_TAGS`. `TestMain` isolates the Sidecar daemon into a temporary `XDG_RUNTIME_DIR` with a `5s` idle TTL.
  - `mise run test:sidecar`: runs pytest against `en_core_web_trf`.
  - `mise run gremlins`: mutation-tests `cmd`, `internal/textstat`, and `internal/vocabulary`, lists surviving mutants, and fails under 80% efficacy. Pass a package path to target another package (`./internal/cogload` takes over an hour).
  - `lefthook.yml`: configures pre-commit and pre-push hooks.
  - `mise` and `lefthook` are macOS/Linux-only. On Windows, run `go test` and `uv run --project sidecar pytest sidecar/tests` directly.
  - `ci.yml` runs a required `windows-2025` job beside `ubuntu-latest`. It runs the unit and BDD suites without `mise`, plus `scripts/install.tests.ps1` (a local HttpListener `pwsh` suite for `install.ps1`).
  - `ci.yml` runs on pull requests and on pushes to `main`.
  - Docs-only pull requests skip the `ci` and `windows` jobs. The `changes` job in `ci.yml` lists the Markdown folders that qualify.
  - `parity.yml` MUST show byte-identical `cogload` output on `macos-15` and `windows-2025`.
- **Beads**: `.beads/` may not be initialized locally until `bd init` is run.

<!-- BEGIN FORGE CONVENTIONS -->
## FORGE CONVENTIONS

- Agent-assisted commits SHOULD include explicit `Co-Authored-By` footers for the human author and the agent/tool that produced the change.
- Human authorship SHOULD use `Co-Authored-By: Peter O'Connor <avogadrosg1@gmail.com>`.
- Review feedback SHOULD use Conventional Comments.
- Pull requests SHOULD stay under 300 changed lines when practical.
<!-- END FORGE CONVENTIONS -->

## Observability

- This repository ships an OpenTelemetry bootstrap: a telemetry module plus a real test proving a span and a metric are exported.
- Traces and metrics are the supported signals. Logs are not bridged in every stack; Aspire's Structured Logs page shows only logs exported over OTLP. New work SHOULD keep application logging as-is until a logs bridge lands.
- `OTEL_SERVICE_NAME` defaults to the repository slug. Outside `mise`, callers MAY override it via the environment. Under `mise`, `.config/mise/conf.d/otel.toml` unsets inherited `OTEL_SERVICE_NAME`, OTLP headers, and per-signal protocols; set overrides under `[env]` in `mise.local.toml`.
- Local stack commands (Docker required; `mise` sets OTLP endpoint variables automatically):
  - `mise run otel`: starts the shared, system-wide OpenTelemetry Collector + Aspire Dashboard stack. Open `http://127.0.0.1:18888` for Traces, Metrics, and Structured Logs (viewer data is memory-only and resets on dashboard restart).
  - `mise run otel:status`: checks Collector health and viewer reachability.
  - `mise run otel:logs`: tails retained raw Collector output.
  - `mise run otel:down`: stops the stack.
  - Raw data also lands in the `forge-otel-data` Docker volume as newline-delimited JSON (`traces.jsonl`, `metrics.jsonl`, `logs.jsonl`).
- Outside `mise` (bare `go run`, IDE run configs, or CI jobs outside `mise`), the app MUST stay silent—no collector, no noise—until `OTEL_EXPORTER_OTLP_ENDPOINT` is set explicitly.
- To target a different collector, set `OTEL_EXPORTER_OTLP_ENDPOINT` (and any per-signal variables) under `[env]` in `mise.local.toml`. Precedence under `mise` is `mise.local.toml` > `.config/mise/conf.d/otel.toml` > shell env, so shell `export` is ignored for `mise` tasks.
- New request handlers and commands SHOULD run inside a span from the shared tracer. New counters and histograms SHOULD come from the shared meter.
- Contributors MUST NOT remove or skip the telemetry test; it is part of the walking-skeleton guarantee.

## Beads via mise

`bd` (beads) is pinned in `mise.toml` and is not on the bare shell `PATH`. Run beads through mise:

| Command | Runs |
|---|---|
| `mise run beads:install` | `mise install github:gastownhall/beads`, then `bd version` |
| `mise run beads:list` | `bd list` |
| `mise run beads:show <id>` | `bd show <id>` |
| `mise run beads:close <id> "<reason>"` | `bd close <id> --reason "<reason>"` |

- For any other beads function, MUST run `mise exec -- bd <args>`. NEVER run bare `bd` in this repo.
- Where the managed Beads blocks below show bare `bd`, run `mise exec -- bd` instead.
- If `bd` reports `no beads database found`, the local tracker is not initialized; follow `.beads/README.md`.

<!-- BEGIN BEADS INTEGRATION v:1 profile:minimal hash:46cd31e7 -->
## Beads Issue Tracker

This project uses **bd (beads)** for issue tracking. Run `bd prime` to see full workflow context and commands.

### Quick Reference

```bash
bd ready              # Find available work
bd show <id>          # View issue details
bd update <id> --claim  # Claim work
bd close <id>         # Complete work
```

### Rules

- Use `bd` for ALL task tracking — do NOT use TodoWrite, TaskCreate, or markdown TODO lists
- Run `bd prime` for detailed command reference and session close protocol
- Use `bd remember` for persistent knowledge — do NOT use MEMORY.md files

**Architecture in one line:** issues live in a local Dolt DB; sync uses `refs/dolt/data` on your git remote; `.beads/issues.jsonl` is a passive export. See https://github.com/gastownhall/beads/blob/main/docs/core-concepts/sync-concepts.md for details and anti-patterns.

## Agent Context Profiles

The managed Beads block is task-tracking guidance, not permission to override repository, user, or orchestrator instructions.

- **Conservative (default)**: Use `bd` for task tracking. Do not run git commits, git pushes, or Dolt remote sync unless explicitly asked. At handoff, report changed files, validation, and suggested next commands.
- **Minimal**: Keep tool instruction files as pointers to `bd prime`; use the same conservative git policy unless active instructions say otherwise.
- **Team-maintainer**: Only when the repository explicitly opts in, agents may close beads, run quality gates, commit, and push as part of session close. A current "do not commit" or "do not push" instruction still wins.

## Session Completion

This protocol applies when ending a Beads implementation workflow. It is subordinate to explicit user, repository, and orchestrator instructions.

1. **File issues for remaining work** - Create beads for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **Handle git/sync by active profile**:
   ```bash
   # Conservative/minimal/default: report status and proposed commands; wait for approval.
   git status

   # Team-maintainer opt-in only, unless current instructions forbid it:
   git pull --rebase
   bd dolt push
   git push
   git status
   ```
5. **Hand off** - Summarize changes, validation, issue status, and any blocked sync/commit/push step

**Critical rules:**
- Explicit user or orchestrator instructions override this Beads block.
- Do not commit or push without clear authority from the active profile or the current user request.
- If a required sync or push is blocked, stop and report the exact command and error.
<!-- END BEADS INTEGRATION -->


<!-- BEGIN BEADS CODEX SETUP: generated by bd setup codex -->
## Beads Issue Tracker

Use Beads (`bd`) for durable task tracking in repositories that include it. Use the `beads` skill at `.agents/skills/beads/SKILL.md` (project install) or `~/.agents/skills/beads/SKILL.md` (global install) for Beads workflow guidance, then use the `bd` CLI for issue operations.

### Quick Reference

```bash
bd ready                # Find available work
bd show <id>            # View issue details
bd update <id> --claim  # Claim work
bd close <id>           # Complete work
bd prime                # Refresh Beads context
```

### Rules

- Use `bd` for all task tracking; do not create markdown TODO lists.
- Run `bd prime` when Beads context is missing or stale. Codex 0.129.0+ can load Beads context automatically through native hooks; use `/hooks` to inspect or toggle them.
- Keep persistent project memory in Beads via `bd remember`; do not create ad hoc memory files.

**Architecture in one line:** issues live in a local Dolt DB; sync uses `refs/dolt/data` on your git remote; `.beads/issues.jsonl` is a passive export. See https://github.com/gastownhall/beads/blob/main/docs/core-concepts/sync-concepts.md for details and anti-patterns.
<!-- END BEADS CODEX SETUP -->
