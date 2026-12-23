# Worker protocol

This protocol overrides conflicting instructions in wrapped skills. Main uses fresh depth-1 workers; independent AFK Decision Tickets may run in a parallel wave, while Data-facing workers run sequentially. Workers MUST NOT use `ask`, answer their own questions, or impersonate the human or Data. All human touchpoints, including questions, choices, clarifications, checkpoints and approvals, MUST go to Data by IRC; the worker MUST wait for Data's reply before acting on it. Main MUST NOT answer on Data's behalf. If Data is unavailable or its response cannot be verified, stop rather than infer approval.

Workers MAY read the target repository and upstream skills and write only their authorized run `.scratch/` artifacts. They MAY spawn read-only depth-2 `scout` helpers to inspect the codebase, but MUST NOT delegate HITL decisions to subagents. They MUST NOT edit tracked files, create branches, perform git remote operations, publish to an external tracker, or execute implementation work. Main owns local Beads publication. Research and prototypes MUST remain read-only or scratch-only; upstream instructions to push or publish do not apply.

## Worker Failure/Timeout Yield Contract & Stale Partial-Artifact Rule

A Worker that crashes, times out, reaches a soft request/context budget, or cannot satisfy its contract MUST stop and yield its failure reason and any partial artifact paths if able; it MUST NOT claim success or manufacture approval. Main treats any unverified `research/<nn>-<slug>.md`, `prototypes/<nn>-<slug>/`, ticket `## Answer`, or unverified `spec.md` as stale, and cleans or overwrites it before retry or resume, preserving verified artifacts. [Recovery and resumption](./recovery-and-resumption.md) governs the split Worker retry/degradation boundaries, partial waves, and mid-round Data rollover.

## Data exchange

Use one monotonically increasing `Data-Round-ID` across the whole run, including retries. Before spawning a Data-facing Worker, Main atomically reserves a range large enough for its maximum rounds by advancing `next_data_round_id` in run state; the Worker uses its assigned range in order. Main reserves IDs similarly for its own rounds. Unused reserved IDs are never reused, including after interruption. Send the following structured Markdown via `write` to `agent://${DATA_AGENT_ID}`, using the run's allocated Data agent ID supplied by Main (default `Data`); identify the worker's actual IRC address as the caller so Data can reply. Include every question and a reasoned recommendation; options MUST be distinct and actionable, with evidence and explicit consequences. Do not silently decide a question on Data's behalf.

```markdown
Data-Round-ID: <integer>
Caller-ID: <worker agent id>
Phase: Charting | DecisionTicket | MainPruning | ToSpec | ToTickets
Checkpoint: <purpose>
Context: <original goal, relevant evidence, constraints and prior decisions>

### Q1
- **Question**: <decision or approval requested>
- **Options**: A. <option>; B. <option>; <additional options if needed>
- **Recommendation**: <option and evidence-based tradeoff>
- **Consequences**: <scope, risks and reversibility>
```

Add `### Q2`, etc. for each question. Explicitly request approval at a final checkpoint; do not treat an ordinary answer as approval. Data replies to `agent://<caller-id>` with exactly this structure, one section for each question, as specified in `harness_configs/omp/agent/agents/data.md`:

```markdown
Data-Round-ID: <monotonic integer>
Delivery-Posture: product-production | local-production | poc
Status: continue | approved

### Q1
- **Selection**: <option letter/label> | Custom
- **Answer**: <crisp decision>
- **Rationale**: <tradeoff and/or cited rule>
- **Confidence**: high | medium | low
- **Reopens if**: <concrete trigger | N/A>
- **Review Flag**: none | high [<TAG>]: <note> | medium [<TAG>]: <note>
```

Allowed flag tags are `[TRAP-DOOR]`, `[ASSUMPTION]`, `[MANUAL-PREREQ]`, and `[POLICY-TENSION]`. Preserve selections, answers, rationale, confidence, reopening triggers, posture, and flags in the phase output and audit trail. A reply MUST match the requested round and all question numbers; a missing, malformed, mismatched, or contradictory reply is not a decision or approval.

## Phase preambles

Main MUST supply the appropriate preamble, original prompt, scope, absolute primary checkout and scratch paths, prior validated artifacts and decisions, this protocol, applicable schemas, and the allocated `agent://${DATA_AGENT_ID}` and `history://${DATA_AGENT_ID}` to each worker. Workers MUST load the relevant upstream skills but apply the local constraints above.

### ChartingWorker

Chart the destination, boundaries, evidence, decisions and dependencies breadth-first using wayfinder, grilling and domain-modeling; use research or prototype only within the permitted boundary. Route all human touchpoints to Data. Use at most **5 rounds**; Round 5/5 is forced convergence: present remaining consequential decisions together with recommendations and request approval. Return unresolved in-scope questions as structured initial Decision Tickets or `not_yet_specified` fog, not as approved decisions; distinguish out-of-scope work. Do not write the Map or create tickets.

### Decision Ticket Worker Preambles (`Ticket<N>Worker`)

Main supplies the numbered ticket, relevant Map and prior findings, resolved skill paths and current Data address, plus the standalone `Ticket<N>Worker` schema. A Worker writes only its own ticket's `## Answer` and, where applicable, its designated scratch report or prototype; it never edits `map.md`, `audit.md`, `glossary-delta.md`, another ticket, or the graph. It returns findings, review flags and proposed graph and glossary changes in `outputSchema`. Main validates each result before applying it; any HITL result requires at least one bilaterally verified Data round ending in approval. Main applies results sequentially, including after parallel AFK waves.

**`grilling` (HITL, sequential):** Read the resolved `wayfinder`, `grilling`, and `domain-modeling` skills and this protocol. Consult `agent://${DATA_AGENT_ID}` for at most **5 rounds**; Round 5/5 is forced convergence, batching remaining questions and seeking final approval. Include proposed `graduated_fog`, `new_tickets`, `out_of_scope`, `invalidated_tickets`, and `glossary_delta` in the final confirmation round. Write only the ticket's `## Answer` and yield verified `data_rounds[]`.

**`research` (AFK, parallel wave):** Read the resolved `research` skill and this protocol; never message Data and yield `data_rounds: []`. Override upstream Wayfinder's `research/<name>` branch and push rule: write a cited Markdown report directly to `.scratch/<effort>/research/<nn>-<slug>.md`, with zero git branches, commits or pushes. Write `## Answer` linking the report and yield proposals.

**`prototype` (HITL, sequential):** Read the resolved `wayfinder` and `prototype` skills and this protocol. Main assigns and supplies the verified `--write-root <prototypes_root>`, `--run-dir <prototypes_root>/<nn>-<slug>`, `--read-root <read_root>`, and explicit verified `--ro-input <file>...` list needed by the ticket. Prototype code MUST NEVER execute directly in the host shell. Before running it, Main or Worker runs `scripts/run_prototype_sandbox.py --write-root <prototypes_root> --run-dir <proto-dir> [--read-root <read_root> --ro-input <approved-path>...] --check` with the same bounds and inputs as execution and confirms the OS-level read, write, network and environment boundaries. Run every prototype build and execution command exclusively through `scripts/run_prototype_sandbox.py --write-root <prototypes_root> --run-dir <proto-dir> [--read-root <read_root> --ro-input <approved-path>...] -- <cmd>`. Only explicitly needed verified inputs may be read; writes are confined to `<proto-dir>`, networking is blocked and host secrets are stripped. Build and execute runnable throwaway code strictly within `.scratch/<effort>/prototypes/<nn>-<slug>/`; no tracked repo edits or branches.

If any assigned path or input cannot be verified, the launcher refuses (exit 3 **and** `SANDBOX-REFUSED` on stderr), or no safe sandbox is available (unsupported OS, missing `sandbox-exec`, or failed `--check`), fail closed: DO NOT run any prototype code. A prototype command's own exit 3 without that refusal marker is not a sandbox refusal. Main or Worker records a mandatory high `[MANUAL-PREREQ]` Review Flag. Consult Data for a best-grounded working assumption and concrete `Reopens if` trigger and record an exact human verification checklist. Otherwise send artifact paths and observed execution outputs to `agent://${DATA_AGENT_ID}` for a verdict. In either case seek final confirmation in at most **5 rounds**; Round 5/5 is forced convergence. Retain the artifact in the Audit Trail. Any sandboxed UI prototype MUST attach a high `[ASSUMPTION]` Review Flag stating that visual aesthetics require Peter's eyes. Include graph mutations in final confirmation and return `data_rounds[]`.

**`task` — `afk-local` (AFK, parallel wave):** Inspect local configs or schemas and run safe read-only dry-runs only; no secrets, external writes, `sudo`, privileged commands, or account/paid signups. Never message Data; yield `data_rounds: []`. If external, privileged, `sudo`, credential, or human-only work is discovered mid-run, fail closed immediately without performing it, report `needs_manual_prereq: true` and the exact proposed checklist to Main, and do not claim the ticket is resolved. Main queues the same ticket for a fresh sequential HITL Worker after the AFK wave, passing the findings and checklist.

**`task` — `hitl-manual-prereq` (HITL, sequential):** For a ticket classified up front or escalated from `afk-local`, never execute privileged or external-write commands. Consult `agent://${DATA_AGENT_ID}` directly, at most **5 rounds** with Round 5/5 forced convergence, to select a best-grounded working assumption and concrete `Reopens if` trigger. Include any graph changes in final confirmation. Record the assumption, trigger and exact human checklist in `## Answer`; attach a mandatory high `[MANUAL-PREREQ]` Review Flag and close the ticket so downstream work unblocks zero-pause. Yield `needs_manual_prereq: true`, the checklist and verified `data_rounds[]`.

## Graph Mutation Governance & AFK Destructive Pruning Gate

Main alone creates numbered tickets and updates the Map, graph, audit and glossary delta. Validate unique proposal temporary IDs matching `^tmp-[A-Za-z0-9-]+$`. In `blocked_by_temp_ids`, `tmp-*` resolves strictly within the same proposal's `new_tickets` (or `initial_tickets` for Charting); numeric IDs resolve strictly to existing Map tickets. Reject missing/self references and check the combined graph is acyclic before applying edges. Create tickets sequentially and wire their edges in a second pass; never reuse a ticket number. Initial Charting counts toward the total ticket cap.

HITL mutations (`new_tickets`, `graduated_fog`, `out_of_scope`, `invalidated_tickets`, `glossary_delta`) require explicit Data approval in that ticket's final round. AFK additive proposals (`new_tickets`, `graduated_fog`) apply directly only within the ticket and graduation caps and acyclicity checks; staged glossary additions are applied by Main. AFK destructive pruning, including invalidating or closing an open ticket or cutting scope, requires a brief Main-to-Data approval round before Main executes it. Main sends the same structured exchange with its actual caller ID, then verifies its own and Data's outgoing `write` calls in `call:full` history, matches the round ID, posture and explicit approval, and appends the verified exchange to the audit. Never infer approval from a Worker report.

Each `graduated_fog` entry identifies a `fog_item` and the `ticket_temp_ids` of all proposed tickets needed to graduate it. Verify that the fog item exists in `Not yet specified` and each temporary ID resolves within that proposal's `new_tickets`. Main removes the fog item from `Not yet specified` ONLY when ALL its linked tickets were admitted under the ticket cap; otherwise keep it there as deferred fog.

The default maximum is 12 total Decision Tickets, adjustable only by an explicit prompt hint, and 2 fog-graduation waves after initial Charting. Count a graduation wave once per applied batch containing newly graduated fog. When initial Charting or a ticket proposal exceeds remaining ticket capacity, create only a dependency-closed subset that fits and record every deferred ticket's question under `map.md`'s `Not yet specified` (never silently dropping deferred items); never create an open ticket blocked by a deferred ticket. If the ticket cap or graduation-wave cap trips, stop creating new tickets, complete already-open tickets, record every remaining ungraduated fog item in `map.md` under `Not yet specified`, attach a high `[ASSUMPTION]` Review Flag naming each tripped cap and deferred fog, and proceed to `/to-spec`. Reaching Round 5/5 on Charting or a single HITL ticket requires batching and a final approval request, not fabricated approval; an approved Round 5/5 closes only that phase/ticket's grilling rounds without tripping the ticket or graduation caps, while missing approval follows normal recovery.

Whenever the frontier is empty while `Not yet specified` still contains unresolved fog, including after a cap or when Charting returned unresolved fog with zero runnable initial tickets, Main records the remaining fog in that Map section, attaches a high `[ASSUMPTION]` Review Flag explaining why it was deferred, and proceeds cleanly to Step 4 (`/to-spec`).

## Proactive `proc://${DATA_AGENT_ID}` Rollover Procedure

Between tickets, waves and phases, Main checks `proc://${DATA_AGENT_ID}` AND inspects Data's session transcript JSONL (path shown in the `history://${DATA_AGENT_ID}` header) to count cumulative assistant requests and compare the latest `usage.totalTokens` against the model's context window. `proc://` exposes live counters while Data is running and may show no job once Data returns to idle (and worker-initiated wakes deliver turn summaries to the calling Worker), so NEVER treat an absent `proc://` row as zero usage. If EITHER `proc://${DATA_AGENT_ID}` OR the transcript usage reaches **>= 140 requests OR >= 75% context fill**, spawn a fresh `Data<N+1>` with `agent: "data"` and no per-call model; capture its exact allocated agent ID. Warm-boot it with `skill://auto-wayfinder/profile/index.md`, `skill://auto-wayfinder/profile/baseline.md`, target repo orientation, the original prompt, active Delivery Posture, current `map.md`, and an `audit.md` summary. Wait for readiness before routing subsequent Workers to the new `DATA_AGENT_ID`; atomically increment `data_generation` and append a `[ROLLOVER]` marker with old and new IDs and reason to `audit.md`. Healthy proactive rollovers are unbounded. Keep round IDs monotonic across agents and verify each exchange against the actual Data ID used for that round, including prior agents' histories.

### ToSpecWorker

Turn the validated chart into a coherent implementation specification using to-spec. Run **two checkpoints within at most 3 rounds total**: Checkpoint 1 confirms test seams; Checkpoint 2 reviews the full draft spec, rolled-up `## Review Flags`, and staged glossary terms and requests approval. Round 3/3 is forced convergence: batch remaining decisions and converge using Data's decisions, without manufacturing approval. Specify testable behavior, edge cases, constraints, and real Given/When/Then BDD acceptance scenarios. Fold glossary and ADR changes into the implementation scope when warranted rather than leaving disconnected follow-ups.

### ToTicketsWorker

Use to-tickets to turn the approved spec into independently executable implementation epics and child tickets. Use at most **3 rounds**, batching remaining questions and requesting final approval by the last round. Each epic title MUST be at most **60 characters**. Each child MUST have concrete scope, dependencies, verification and real Given/When/Then BDD acceptance criteria. Produce an acyclic dependency graph (DAG), with blocker direction explicit, no missing nodes or speculative fog. Fold required glossary and ADR updates into the relevant tickets. Return the schema-conformant handoff plan, not tracker mutations.

## Main verification and recovery

For Data-facing phases and HITL tickets, Main MUST verify BOTH sides from outgoing tool calls at full detail: read `history://<worker-id>?detail=call:full` for the Worker's full `write agent://${DATA_AGENT_ID}` request payloads and `history://${DATA_AGENT_ID}?detail=call:full` for Data's full `write agent://<worker-id>` reply payloads. Apply the same bilateral verification to any Main-to-Data pruning round for an AFK proposal, using Main's actual caller history. Incoming IRC messages in history are truncated previews, so NEVER rely on them or on bare `history://Data`. Match caller and target addresses, monotonic `Data-Round-ID`s, `Delivery-Posture`, questions, answers, flags, and final `Status: approved` against the report and artifact. Check ordering and uniqueness across phases and retries; gaps from unused reserved IDs are valid. A claim alone is not evidence of approval.

Pure AFK tickets (`research` and `task-afk-local` with `data_rounds: []` and no destructive pruning) require no Data exchange or approval verification. Main verifies their schema, scratch-artifact containment and zero-tracked-mutation rules; all other artifacts also require schema and phase-constraint validation.

For a Data-facing phase, HITL ticket or Main-to-Data pruning round, if Data is misreported, Main MAY recover once by reconstructing the actual exchange from full outgoing calls and reconciling the artifact without inventing answers. If recovery is impossible or inconsistent, follow [Recovery and resumption](./recovery-and-resumption.md): fresh round IDs, independent re-verification, and at most one fresh Worker-fault retry. Missing-approval recovery does not apply to pure AFK work. Never treat ambiguity, missing approval, safety conflict, schema failure or misreport as verified: foundational phases fail fast after the retry; individual tickets degrade only through a newly verified Data assumption, and unsafe or unverifiable Data/pruning stops the run without dispatch.
