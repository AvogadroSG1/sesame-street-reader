# Agent Instructions for sesame-street-reader

This repository was scaffolded by `forge`.

## Working Agreement

- Use RFC 2119 terminology for requirements and decisions.
- Prefer Conventional Comments for review feedback.
- Use `bd` for task tracking after `bd init` bootstraps the repository.
- Keep shell operations non-interactive so agent runs do not hang (`cp -f`, `mv -f`, `rm -f`).
- Treat `CLAUDE.md` as a symlink to this file so Claude Code and Codex share one instruction source.

## Repository Map & Patterns

### Context & Specs

- `CONTEXT.md`: canonical domain terms and `_Avoid_` list.
- `docs/adr/0001-python-sidecar-for-syntax-metrics.md`, `docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`, `docs/adr/0003-sidecar-unix-socket-daemon.md`, `docs/adr/0004-bundle-mermaid-skills-in-package.md`: architectural decisions for the Python Sidecar, offline GLiNER, the per-user Unix-socket Sidecar daemon, and bundling the Core 4 Mermaid skills inside `skills/`.
- `docs/plans/cognitive-load-metrics.md`: agreed scope, measurement rules, and implementation decisions for the core Cognitive Load Metrics (alongside `docs/plans/cognitive-load-new-metrics.md`, `docs/plans/prose-comparison-density.md`, and `docs/plans/diagrammable-prose-density.md` for the thirteen implemented metrics).
- `docs/cognitive-load-metrics-reference.md`: factual and definitional reference for all thirteen implemented Cognitive Load Metrics (what each measures, why it matters, formulas, how values move higher/lower, and inspection granularity).

### Package Map

- `cmd/`: Cobra CLI commands (`analyze`, `cogload`, `vocabulary`) and OpenTelemetry bootstrap.
- `internal/textstat/`: pure-Go `textstat` 0.7.13 parity implementation and `testdata/golden.json`.
- `internal/cogload/`: Markdown Prose Block parser, seven Go-computed Cognitive Load Metrics, and syntax-parser interface.
- `internal/vocabulary/`: 3-layer TOML Vocabulary Set loader and cross-file conflict checks.
- `internal/sidecar/`: embedded `tunits.py` JSON-lines client and auto-managed per-user Unix-socket daemon (with automatic stdio subprocess fallback) for spaCy `en_core_web_trf` and offline-pinned GLiNER.

### Established Patterns

- **Exit codes & errors**: `cmd/exit.go` maps `usageError` → exit `2` and all other errors → exit `1`; Cobra suppresses duplicate usage/error output and `main.go` owns final stderr printing.
- **Sidecar degradation**: the Sidecar reports availability independently per model (`spacy` and `gliner`). A missing or failing model MUST mark only the metrics that depend on it `unavailable` with a reason (no silent heuristic fallback) and NEVER fail the seven pure-Go Cognitive Load Metrics.
- **Verification**: run `mise run ci` (`gofmt`, `golangci-lint`, `go test -cover ./...`, `govulncheck`, `mise run gremlins`), `mise run bdd` (`go test ./features/`, supports `BDD_FEATURES` and `BDD_TAGS`; `TestMain` isolates the Sidecar daemon into a temporary `XDG_RUNTIME_DIR` with a `5s` idle TTL), and `mise run test:sidecar` (pytest against `en_core_web_trf`). `mise run gremlins` mutation-tests `cmd`, `internal/textstat`, and `internal/vocabulary` lists surviving mutants, and fails under 80% efficacy; pass a package path to choose another (`./internal/cogload` takes over an hour). `lefthook.yml` configures pre-commit/pre-push hooks.
- **Beads**: `.beads/` may not be initialized locally until `bd init` is run.

<!-- BEGIN FORGE CONVENTIONS -->
## FORGE CONVENTIONS

- Agent-assisted commits SHOULD include explicit `Co-Authored-By` footers for the human author and the agent/tool that produced the change.
- Human authorship SHOULD use `Co-Authored-By: Peter O'Connor <avogadrosg1@gmail.com>`.
- Review feedback SHOULD use Conventional Comments.
- Pull requests SHOULD stay under 300 changed lines when practical.
<!-- END FORGE CONVENTIONS -->

## Observability

- This repository ships an OpenTelemetry bootstrap: a telemetry module plus a real test that proves a span and a metric are exported.
- Traces and metrics are the supported signals. Logs are not yet bridged in every stack; the Aspire Structured Logs page contains only logs an application exports over OTLP and does not imply that every stack has a log bridge. New work SHOULD keep application logging as-is until a logs bridge lands.
- `OTEL_SERVICE_NAME` defaults to the repository slug. Outside `mise`, callers MAY override it via the environment; under `mise`, `.config/mise/conf.d/otel.toml` unsets an inherited value (along with inherited OTLP headers and per-signal protocols), so set it under `[env]` in `mise.local.toml`.
- Run `mise run otel` to start the shared, system-wide OpenTelemetry Collector + Aspire Dashboard stack (Docker required). Open `http://127.0.0.1:18888` and use Aspire's Traces, Metrics, and Structured Logs pages; viewer data is memory-only and resets when the dashboard container restarts. `mise` sets the OTLP endpoint variables automatically. Use `mise run otel:status` to check Collector health and viewer reachability, `mise run otel:logs` to tail retained raw Collector output, and `mise run otel:down` to stop the stack. Raw data also lands in the `forge-otel-data` Docker volume as newline-delimited JSON (`traces.jsonl`, `metrics.jsonl`, `logs.jsonl`).
- Outside `mise` (a bare `go run`, an IDE run configuration, a CI job that does not shell through `mise`), the app MUST stay silent — no collector, no noise — until `OTEL_EXPORTER_OTLP_ENDPOINT` is set explicitly.
- To point at a different collector, set `OTEL_EXPORTER_OTLP_ENDPOINT` (and any per-signal variables you use) under `[env]` in `mise.local.toml`. Precedence under `mise` is `mise.local.toml` > `.config/mise/conf.d/otel.toml` > shell env, so a shell `export` is ignored for tasks `mise` runs.
- New request handlers and commands SHOULD run inside a span from the shared tracer; new counters and histograms SHOULD come from the shared meter.
- Contributors MUST NOT remove or skip the telemetry test; it is part of the walking-skeleton guarantee.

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
