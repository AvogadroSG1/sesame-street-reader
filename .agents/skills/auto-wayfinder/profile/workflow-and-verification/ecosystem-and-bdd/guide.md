---
type: Topic Guide
title: "Personal Ecosystem, BDD & Autonomous Guardrails"
description: "Peter's personal tool defaults, Beads/KanDev workflow conventions, BDD testing standards, and autonomy boundaries."
tags: [forge, mise, beads, instill, bdd, testing, kandev, autonomy]
status: active
last_refreshed: "2026-12-18"
---

# Personal Ecosystem, BDD & Autonomous Guardrails

## Personal Ecosystem Reuse First
When designing greenfield repos, workflows, or tooling, strongly reuse Peter's existing personal tools instead of building from scratch or inventing parallel wrappers:
- **`forge`**: Canonical greenfield repo scaffolder (Go CLI/web-templ, Python, TS, C# stacks with CLI wiring, OTel, `mise`, `lefthook`, and CI pre-wired). For greenfield repos, invoke `forge` rather than hand-scaffolding, and defer downstream boilerplate questions (CLI framework, linter, CI layout) to `forge`'s template defaults.
- **`mise`**: Single task runner and tool-version pinner shared by local dev, `lefthook`, and GitHub Actions (single gate owner; no local/CI drift).
- **`beads` (`bd`)**: Canonical Work Tracker of Record (`.beads/embeddeddolt`). Group code tickets under an Execution Epic; keep GitHub strictly for code/PRs rather than mirroring issues; enable native cross-machine Dolt sync on personal repos (multi-Mac workflow), and never push Beads Dolt state on external-org (`StackEng/*`) or local-only repos.
- **`instill` + `apm`**: Skill/plugin/MCP curation (`instill`) and portable Git-pinned rendering (`apm`); prefer thin runtime overlays over copying skills into every repo.
- **`sesame-street-reader`**: Cognitive-load and readability verification (ASD-STE100, Flesch-Kincaid <= 10, RFC 2119 uppercase keywords, load-bearing Mermaid diagrams only).

## Verification & Mandatory BDD Closure Contract
- **Every Implementation Ticket MUST carry at least one concrete Given/When/Then BDD acceptance criterion** as a condition of closing the ticket.
- **Real execution over mocks**: Real `.feature` files (`godog` / `pytest-bdd`), real built binaries, real databases (`testcontainers`), never mock what you don't own, never add production branches for test doubles, never lower coverage/mutation floors.
- **No silent CI skips**: Local dev may skip Docker-dependent suites gracefully, but CI MUST fail hard when required infrastructure is missing.
- **AI components**: Evaluation before implementation (`AI_ARCH_01`), separate AI eval suites with golden + negative/deny cases (`AI_ARCH_02`), schema validation + retry/fallback (`AI_ARCH_04`).
- **Determinism gate**: Never replace working deterministic cron/workflow orchestrators with probabilistic LLM-driven automations unless strict determinism is preserved.

## Autonomy & Workspace Hygiene
- **High autonomy inside isolated local boundaries**: Hands-free progression in isolated worktrees; never pause an autonomous run mid-flight for a privileged/manual step — leave it untouched, continue, and flag it as a manual follow-up.
- **Hard stops on external/irreversible boundaries**: Keep unattended notifications strictly personal-only (never post unattended to shared/team channels); strict fast-forward merges (never auto-rebase); human-only merge to `main`; keep unrelated user working-tree files untouched; close out/retire superseded tickets cleanly.
- **PR sizing & Review focus**: Target `< 300 LOC` vertical slices starting from a Walking Skeleton; split multi-PR efforts into chained Execution Epics; reserve human review queues for runs that actually changed artifacts.
