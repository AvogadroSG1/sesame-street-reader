---
type: Topic Guide
title: "Local-First, Boundaries, Config & CALM Floor"
description: "Peter's architectural preferences for CLIs, daemons, services, configuration cascades, and module boundaries."
tags: [architecture, local-first, hexagonal, config, cli, daemon, calm]
status: active
last_refreshed: "2026-12-18"
---

# Local-First, Boundaries, Config & CALM Floor

## Language & Stack Defaults (When Repo Has None)
- **Go**: Default for CLIs, local daemons, hooks, and infra tools — single static binary, stdlib first (`cobra` for complex CLIs, `chi`/`templ`+HTMX for local Go web UIs), stdlib `testing` + `google/go-cmp` (no assertion libs).
- **Python**: Data pipelines, ML/NLP sidecars, scripts — `uv` + committed `uv.lock`, `typer`, `pydantic`, `ruff`, strict `mypy`, `pytest` + `pytest-bdd` (no `behave`).
- **TypeScript / C#**: Strict TS (`pnpm`, `vitest`, `Zod`, no `enum`/`any`) for web/harness extensions; .NET for web dashboards/enterprise apps.
- **Bash**: Thin glue ONLY (`<= 200 LOC`); escalate stateful/complex logic to Go or Python.
- **Always preserve target repo's existing toolchain and CLI conventions** unless the prompt explicitly requests a migration.

## Local-First & Trust Boundaries
- Prefer single multi-role binaries over proliferated binaries/wrappers.
- Prefer embedded local storage (embedded DBs, SQLite, local files) over external database daemons for `local-production`.
- Structural loopback enforcement (`127.0.0.1` bind + client IP + Host/Origin validation + `0600` bearer token when needed) beats redundant boolean posture flags or local mTLS cert plumbing on developer workstations.
- Clean stdout (machine output) vs. stderr (diagnostics) and explicit exit codes (`0` ok, `1` runtime/config, `2` usage).

## Boundaries, Config & Service Decomposition
- **Journey-first discovery**: Trace user journeys and producer/consumer contracts before drawing boxes or choosing storage.
- **Hexagonal (Ports & Adapters)** with clean domain/application/infrastructure layering; NO catch-all `util`/`utils`/`helpers`/`common` packages; NO circular deps; Go interfaces belong in the consumer package only (YAGNI).
- **Config hygiene**: Policy in config ONLY for genuine runtime variability (no config-for-constants); bounded upward directory walks (stop at `$HOME`, refuse group/other-writable dirs); fail fast on same-folder collisions; keep cascading semantics strictly additive/override without speculative escape-hatch verbs unless a concrete problem requires them.
- **Service splits**: Never split a service before removing shared-DB coupling; logical datastore separation with unique per-app creds beats physical DB proliferation by default.
- **CALM fitness floor**: Small cohesive functions (`cyclomatic-complexity <= 9`), narrow interfaces (`<= 20` methods), real implementation depth, timezone-aware timestamps, parameterized SQL, deterministic ordering.
