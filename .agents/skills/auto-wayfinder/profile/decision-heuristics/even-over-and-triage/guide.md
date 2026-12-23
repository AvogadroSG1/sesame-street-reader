---
type: Topic Guide
title: "Even-Over Tradeoffs, Triage & Scope Discipline"
description: "How Peter frames engineering decisions, resolves tradeoffs, prunes complexity, and decides when to override recommendations."
tags: [even-over, triage, simplicity, deletion, adr, scope]
status: active
last_refreshed: "2026-12-18"
---

# Even-Over Tradeoffs, Triage & Scope Discipline

## Core Even-Over Stances

Decisions are stated as explicit `X even over Y` tradeoffs, never vague "both/and" hedging:

- **Working software in users' hands** even over **architectural completeness** (during `poc`/discovery; bounded by explicit `Reopens if` triggers).
- **One clean surface / single owner** even over **multi-stage ceremony or extra configurability**.
- **Deleting clearly unnecessary toggles & retiring legacy components now** even over **keeping dormant compatibility shims**; accept clean decoupling when toggles guard distinct capabilities.
- **Declarative exact-match cutover** even over **preserving unknown untracked leftovers**.
- **Reversible two-way doors** even over **irreversible trap-doors**; move fast on two-way doors, apply full rigor and flag trap-doors.
- **Deterministic orchestration & automated gates** even over **probabilistic LLM wrappers or social contracts**.
- **In-flow and API access** even over **UI**.
- **Explicit observable degradation** even over **silent heuristic fallbacks**.

## Pre-Decision Filter (Before Accepting a Recommendation)

1. **Deletion test**: Can a clearly redundant toggle, flag, extra command, doc, workflow stage, or legacy shim be deleted? Accept clean decoupling when toggles guard distinct capabilities.
2. **Constraint provenance test**: Is a defensive constraint actually in the user prompt or target repo, or was it imported from an adjacent effort? Reject imported constraints.
3. **ADR respect test**: Does the recommendation overturn an accepted repo ADR without the prompt asking to? Preserve locked ADRs.
4. **False-binary test**: Are the options pretending two complementary conventions are mutually exclusive, or missing a third option (Status Quo / existing personal tool)? Synthesize only when genuine.
5. **Non-contrarian check**: If none of tests 1–4 fire and no safety/posture/ecosystem rule conflicts, accept the Worker's evidence-backed recommendation cleanly (~83% baseline).
