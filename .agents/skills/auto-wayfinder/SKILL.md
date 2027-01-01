---
name: auto-wayfinder
description: Run Wayfinder, /to-spec, and /to-tickets autonomously via Data and file kandev:ready Beads Epics (or refresh the Peter Profile).
disable-model-invocation: true
---

# Auto-Wayfinder

For `/skill:auto-wayfinder --resume <effort> [--draft | --no-dispatch | --dispatch] [--posture <tier>]`,
go directly to [Recovery and resumption](./references/recovery-and-resumption.md).

For `/skill:auto-wayfinder refresh-profile [--full | --since YYYY-MM-DD] [--eval]`
(or `/auto-wayfinder refresh-profile ...`), go directly to
[Profile refresh](./references/profile-refresh.md) and stop before Steps 0–6.

## Overview & Non-Negotiable Invariants

Run a zero-pause discovery-to-handoff workflow. Main is a thin orchestrator;
it MUST NOT run upstream `wayfinder`, `to-spec`, or `to-tickets` inline.
Each wrapped phase MUST run in a fresh depth-1 Worker, which has no `ask` tool.
All human touchpoints MUST go to the single persistent Data agent, created
with `agent: "data"`; its agent definition resolves `model: "@plan"`.
Workers MUST NOT self-answer.
Run Data-facing Workers sequentially so only one steers Data at a time.

Main and Workers MUST NOT pause for a human, commit, push, create a branch,
or mutate tracked files on target repo `main`. NEVER run `bd dolt push`.
The durable Audit Trail MUST live exclusively under untracked `.scratch/<effort>/`;
Beads handoff is a local delivery artifact, not the Audit Trail.
Stage glossary terms there rather than editing the tracked glossary.
Do not overwrite pre-existing Audit Trails. Do not dispatch unverified work.

## Invocation & Flags

```text
/skill:auto-wayfinder <prompt> [--draft | --no-dispatch] [--posture product-production|local-production|poc]
/skill:auto-wayfinder --resume <effort> [--draft | --no-dispatch | --dispatch] [--posture product-production|local-production|poc]
```

`/auto-wayfinder` is shorthand for the skill name; use the command above in OMP.

`--draft` and `--no-dispatch` are aliases: file every Epic, child, and DAG
edge, but withhold `kandev:ready`. `--posture <tier>` pins the active Delivery
Posture for Data in Round 1. Without it, Data determines the posture from context.
`--resume <effort>` accepts a slug or `.scratch/<effort>` path. On resume,
`--dispatch` explicitly clears saved `--draft` / `--no-dispatch`; other
explicit overrides and the immutable original prompt follow the recovery guide.

## Step 0 — Fail-Fast Preflight

1. FIRST resolve `PRIMARY_REPO_ROOT`. Compare absolute paths from
   `git rev-parse --git-dir` and `git rev-parse --git-common-dir`. If equal,
   use `git rev-parse --show-toplevel`. In a linked worktree, use the first
   entry of `git worktree list --porcelain` and verify it is a valid checkout
   root for the same repository. Abort before scratch or Beads writes if the
   primary checkout cannot be resolved safely.
2. Verify the custom `agent: data` is discoverable in this session. If missing,
   abort IMMEDIATELY; NEVER fall back to a default agent. Print: run
   `chezmoi apply ~/.omp/agent/agents ~/.omp/agent/commands ~/.agents/skills` (chezmoi manages these links) and start a fresh
   `omp` session, then invoke this skill again.
3. Resolve all seven wrapped upstream skills: `wayfinder`, `to-spec`,
   `to-tickets`, `grilling`, `domain-modeling`, `research`, and `prototype`.
   Prefer target-repo `skill://<name>`; it remains readable even when
   `disable-model-invocation: true`. For each unavailable URI, try
   `~/peter_code/ai_support/plugins/marketplaces/mattpocock/skills/{engineering,productivity}/<name>/SKILL.md`:
   `grilling` is in `productivity`, the other six are in `engineering`.
   Save each resolved path for Worker prompts. If both sources are unavailable
   for any skill, abort before starting and name all missing skills.
4. Derive a strict kebab-case slug. Before any artifact, Worker spawn, or Beads
   command, Main MUST run `scripts/prepare_scratch_run.py --repo <cwd> --new <slug>`.
   The helper safely suffixes collisions (`-2`, `-3`, ...); abort on non-zero
   exit. Use its `primary_repo_root` for Beads. Main and Workers MUST derive
   every scratch artifact path (`run-state.json`, `map.md`, `audit.md`,
   `glossary-delta.md`, `spec.md`, `handoff-plan.json`, `issues/`, `research/`,
   `prototypes/`) strictly from its canonical `run_dir`, never a relative
   `.scratch/...` against a linked-worktree cwd. Pass only its canonical
   `run_dir` and `prototypes_root` as scratch paths to Workers. For Main's
   initial state and every atomic state, plan, or audit checkpoint, pipe the
   complete contents to `scripts/prepare_scratch_run.py --repo <cwd> --effort <effort> --write-file <relpath>`
   with `<effort>` returned by the helper and `<relpath>` relative to `run_dir`;
   abort on non-zero exit. Respect repo policy; do not modify tracked ignore rules.

## Step 1 — Warm-Boot Persistent Data

Spawn one persistent `name: "Data"`, `agent: "data"` without a per-call
`model` parameter. The `data.md` agent definition resolves `model: "@plan"`;
the `task` tool's per-call `model` parameter does not accept role aliases.
Capture the exact allocated agent ID as `DATA_AGENT_ID` (for example `Data`
or `Data-2`). Pass `agent://${DATA_AGENT_ID}` and `history://${DATA_AGENT_ID}`
to every Worker in its prompt and use that same ID for every verification.
Instruct Data to warm-boot per its agent definition: read
`skill://auto-wayfinder/profile/index.md` and
`skill://auto-wayfinder/profile/baseline.md`, the original user prompt,
and target-repo orientation `AGENTS.md`, `GLOSSARY.md` or `CONTEXT.md`,
and the `docs/adr/` index when present. Supply `--posture` if specified.
Ask for a brief readiness acknowledgment and let Data yield into `idle` with
its cache warm before any Worker sends questions.
Initialize `.scratch/<effort>/run-state.json` using its schema. At verified
boundaries, checkpoint atomically (same-directory temp file then rename),
updating `status`, `current_phase`, `verified_phases[]`, `completed_tickets[]`,
`degraded_tickets[]`, and `data_generation` as applicable. The recovery guide
defines initialization, audit ordering, failures, and exact restart boundaries.

## Step 2 — Charting and No-Fog Fast-Path

Read [Worker protocol](./references/worker-protocol.md) for the interception
contract and [schemas](./references/schemas.md) for `ChartingWorker`'s
`outputSchema`. Spawn a fresh depth-1 `ChartingWorker` with that schema.
Tell it to read `skill://auto-wayfinder/references/worker-protocol.md` and the
resolved `wayfinder`, `grilling`, and `domain-modeling` skills, and provide the
prompt, active posture flag, resolved paths, and scratch directory.

It MUST settle the Destination, Delivery Posture, and breadth-first frontier
with Data, using at most five rounds and forced convergence in Round 5/5.
Main MUST cross-check yielded `data_rounds[]` against both Worker and Data
outgoing `write` calls in full history, per [Worker protocol](./references/worker-protocol.md),
and the matching `Data-Round-ID`s before accepting the result; follow the
protocol's recovery and retry rules. Do not accept self-answered decisions.

Main stages and writes `.scratch/<effort>/map.md`, `glossary-delta.md`, the
`audit.md` header, active Delivery Posture, and rolled-up Review Flags, AND
when `no_fog: false` creates the initial `.scratch/<effort>/issues/01-<slug>.md`
through `NN-<slug>.md` files and wires their acyclic blocking edges in a second
pass BEFORE committing Charting as a verified boundary in `run-state.json`.
Create an empty glossary terms section if none were discovered; never edit
tracked `GLOSSARY.md`. After the checkpoint, append verified verbatim Q&A and
`Data-Round-ID`s per the recovery guide. Fold staged terms into Slice 1 in Step 5.

When ChartingWorker and Data agree `no_fog: true`, skip Decision Tickets,
record the compact Map and Audit Trail, and proceed directly to Step 4.

## Step 3 — Wayfinder Frontier Loop

When `no_fog: false`, Main owns the Map and ticket graph already initialized at
the Charting boundary. Workers never edit `map.md` or create sibling tickets:
they return graph proposals via `outputSchema`. Main applies Map updates,
monotonic numbering, two-pass acyclic edge wiring, `audit.md` appends and
`glossary-delta.md` updates sequentially.
Between waves/tickets and phases, check `proc://${DATA_AGENT_ID}` AND inspect
Data's transcript JSONL (from the `history://${DATA_AGENT_ID}` header) for
cumulative assistant request count and latest context fill: `proc://` may show
no job when Data is idle. If EITHER reports >= 140 requests OR >= 75% context
fill, warm-boot a fresh `Data<N+1>`, capture its allocated ID as active
`DATA_AGENT_ID`, and log rollover in `audit.md`. Healthy rollovers are
unbounded; use the [Worker protocol](./references/worker-protocol.md).

Compute the unblocked frontier. Dispatch ALL AFK `research` and safe-local
`task` (`afk-local`) tickets in one parallel wave whenever any exist; commit
their findings and Map updates sequentially before the next sequential HITL
`grilling`, `prototype`, or `hitl-manual-prereq` `task` ticket, lowest ID first.
Two Workers MUST NEVER message `agent://${DATA_AGENT_ID}` concurrently. Spawn
each fresh `Ticket<N>Worker` with its matching preamble and schema; validate
its result and verify every HITL Data round bilaterally before applying it.
For `prototype` tickets Main supplies the verified `--write-root` prototypes
root, its direct-child `--run-dir`, and `--read-root` plus explicit verified
`--ro-input` paths. Run exclusively via `scripts/run_prototype_sandbox.py`;
`--check` must pass with the same bounds and inputs. If verification fails or
the launcher refuses (exit 3 and `SANDBOX-REFUSED` on stderr), execute no
prototype code and flag high `[MANUAL-PREREQ]`.

HITL graph mutations (`new_tickets`, `graduated_fog`, `out_of_scope`,
`invalidated_tickets`, `glossary_delta`) require Data approval in that ticket's
final confirmation round. AFK additions apply within caps and acyclicity
checks; AFK destructive pruning or scope cuts require a brief verified
Main-to-Data approval round before execution.

Defaults are 5 rounds per HITL ticket or Charting, 12 total Decision Tickets
(overridable by an explicit prompt hint), and 2 fog-graduation waves after
initial Charting. If a cap leaves unresolved fog, never hard-abort: stop
creating tickets, finish already-open tickets, record remaining ungraduated
fog under `map.md`'s `Not yet specified`, attach a high `[ASSUMPTION]` Review
Flag naming the tripped cap and deferred fog, and proceed to Step 4.

If the frontier is empty while `Not yet specified` still contains unresolved
fog, whether from a cap or Charting with no runnable initial tickets, record
the remaining fog there, add a high `[ASSUMPTION]` Review Flag explaining
why it was deferred, and proceed to Step 4 (`/to-spec`).

## Step 4 — Spec Synthesis

Read [schemas](./references/schemas.md) for `ToSpecWorker`'s `outputSchema`.
Spawn a fresh depth-1 `ToSpecWorker` with that schema and instruct it to read
`skill://auto-wayfinder/references/worker-protocol.md`, the resolved `to-spec`
skill, `.scratch/<effort>/map.md`, `audit.md`, and `glossary-delta.md`.
Pass the scratch directory and the active Delivery Posture.

The Worker runs the Data review loop: Checkpoint 1 confirms test seams;
Checkpoint 2 reviews the full draft spec, rolled-up `## Review Flags`, and
staged glossary terms. Use at most three rounds, with Round 3/3 forced
convergence. The Worker writes `.scratch/<effort>/spec.md`; it MUST NOT publish
a separate tracker issue. Main cross-checks `data_rounds[]` against both
Worker and Data outgoing calls per the protocol, updates rolled-up Review Flags
and stages the verbatim Q&A before committing the verified boundary, then
appends verified Q&A to `audit.md`.

## Step 5 — Vertical-Slice BDD Ticket Planning

Read [schemas](./references/schemas.md) for `ToTicketsWorker`'s `outputSchema`.
Spawn a fresh depth-1 `ToTicketsWorker` with that schema and instruct it to
read `skill://auto-wayfinder/references/worker-protocol.md`, the resolved
`to-tickets` skill, `.scratch/<effort>/spec.md`, `map.md`, and
`glossary-delta.md`. Pass the active Delivery Posture and scratch directory.

The Worker iterates with Data for at most three rounds; Round 3/3 is forced
convergence. Review vertical behavioral slices, minimal genuine DAG edges,
Given/When/Then BDD acceptance criteria, Epic titles of at most 60 characters,
and a uniform shape of at least one Epic and at least one child per Epic.
Fold staged glossary changes and ADRs into Slice 1, not a docs-only ticket.
Use one PR-sized Epic by default; chain Epics for multi-PR specifications.

Main cross-checks `data_rounds[]` against both Worker and Data outgoing calls
per the protocol, writes the complete `.scratch/<effort>/handoff-plan.json`
BEFORE touching `.beads/`, updates rolled-up Review Flags and stages verbatim
Q&A before committing the verified boundary, and then appends verified Q&A to
`audit.md`. The plan MUST include all filing fields and durable checkpoints.

## Step 6 — Main-Owned Beads Handoff & Final Summary

Read [Beads handoff](./references/beads-handoff.md) and execute its exact
Main-owned `bd` readiness, filing, verification, fallback, and final
`kandev:ready` sequence. Workers MUST NOT run `bd` or publish to trackers.
For `--draft` / `--no-dispatch`, complete filing and verification but withhold
labels. On a hard structural failure, withhold labels and surface a high
`[MANUAL-PREREQ]` flag. NEVER run `bd dolt push`.

Verify `git status --short` shows zero tracked-file mutations on target repo
`main`, without changing or discarding pre-existing user work. Report any
tracked changes rather than claiming a clean checkout if they exist.

Print a crisp summary containing:

- `<effort>` and active Delivery Posture.
- Filed Epic and child IDs, or absolute `.scratch/` fallback paths.
- `kandev:ready` dispatch status, including draft or withheld reason.
- Every top-level `high` Review Flag and the `medium` flag count.
- Absolute Audit Trail paths under `${PRIMARY_REPO_ROOT}/.scratch/<effort>/`.

## Error & Recovery Branches

For Worker failures, mid-round Data failures, or interrupted Beads handoffs,
follow [Recovery and resumption](./references/recovery-and-resumption.md).
