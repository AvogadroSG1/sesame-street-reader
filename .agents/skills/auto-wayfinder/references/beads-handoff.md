# Beads handoff

Main alone owns this handoff. Start only after independently verifying Data's approval, the worker artifacts and the DAG under `worker-protocol.md`. Use the schema in `schemas.md` for `.scratch/<effort>/handoff-plan.json`; persist the complete plan before any Beads mutation. The plan is the recovery ledger, not evidence that a command succeeded. Never publish to an external tracker or run `bd dolt push`; do not copy a Beads database into a worktree.

## Prepare and recover

1. Resolve the absolute primary checkout root and run every `bd` command there, never from an execution worktree. Before any Beads write, check whether a tracked root `.gitignore` contains a Beads section that `bd init --stealth` would modify. For an existing `.beads/`, inspect `bd config get export.auto` and `bd config get export.path`; resolve the effective export path, defaulting to `.beads/issues.jsonl` when unset, and determine whether it is tracked. If enabled auto-export would mutate that tracked path, or initialization would mutate tracked `.gitignore`, skip all Beads mutations and use the manual scratch handoff with a high `[MANUAL-PREREQ]` flag. If these settings or tracked-file effects cannot be determined safely, use the same fallback. Confirm `bd` is installed and the existing local database is usable. If `.beads/` is missing and policy permits initialization, invoke the `bd init --init-if-missing --non-interactive --stealth` operation as `bd --sandbox init --init-if-missing --non-interactive --stealth`. Do not reinitialize, overwrite, repair destructively, or configure a remote. Use `bd --sandbox` for EVERY write to suppress Dolt auto-push.
2. Assign each epic and child a stable, unique `external_ref` in the format `auto-wayfinder:<effort>:<plan-key>`. Check uniqueness within the plan and with `bd list --all --external-ref "$ref" --json`. A matching existing bead may be reused only after its identity, parent and contents are verified against the plan. More than one match or an unrelated match is a stop, not permission to create a duplicate.
3. Atomically checkpoint the plan to durable scratch storage after each successful creation, update or edge: write a complete temporary file in the same directory, then rename it over `handoff-plan.json`. Record each returned `bead_id`, each confirmed edge's `wired` value and each epic's verified `labelled` value immediately. If a command fails, its result is ambiguous, or checkpointing fails, stop mutations and reconcile actual Beads state using external refs and `bd show "$id" --json` before resuming. Do not retry a create blindly. Preserve partial progress and explain any unresolved failure.
4. If `bd` is unavailable, initialization fails, or safe local writes cannot be established, leave the validated plan and rendered epic and child Markdown in scratch as the full manual handoff; report a high `[MANUAL-PREREQ]` with the exact failed step. Do not claim beads or readiness, and do not dispatch. The same fallback applies to unresolved partial failures; include known IDs, edges and next recovery steps.

On `--resume`, use [Recovery and resumption](./recovery-and-resumption.md) for crash-window reconciliation. For each planned epic or child lacking `bead_id`, first run `bd list --all --external-ref "auto-wayfinder:<effort>:<plan-key>" --json`; adopt only an exact identity, parent and content match, and abort on multiple or unrelated matches. Reconcile incomplete updates against the plan before release; never blindly create a second bead.

## Create, wire, validate, release

Use values from the validated plan, with each shell variable quoted. Set `--external-ref "auto-wayfinder:<effort>:<plan-key>"` for each epic and child, substituting its actual effort and plan key. Each rendered body MUST contain the filled template below, not just a link to scratch. Epic titles MUST be at most 60 characters. The following commands show one item at a time; checkpoint and verify before continuing.

An epic has two different stdin fields. Do **not** pass `--body-file - --design-file -` in the same invocation: both read the same stdin stream, so the second field may be empty. Feed them in separate commands. If the second command fails, retain the recorded ID and reconcile before retrying the update.

```sh
bd --sandbox create "$epic_title" --type epic --priority "$priority" --external-ref "$epic_ref" --body-file - --silent < "$epic_body"
bd --sandbox update "$epic_id" --design-file - < "$epic_design"
bd --sandbox create "$child_title" --type task --priority "$priority" --parent "$epic_id" --no-inherit-labels --external-ref "$child_ref" --body-file - --silent < "$child_body"
```

Capture each create's single ID, confirm it with `bd show`, and checkpoint it before the next mutation. Create every epic and child without `kandev:ready`; children MUST NOT inherit that label. Populate acceptance in the rendered bodies and, when the plan's separate acceptance field is nonempty, also set it with `bd --sandbox update "$id" --acceptance "$acceptance"`. Checkpoint and verify updates as well.

After all IDs exist, wire every planned edge, interpreting the first ID as the blocked issue and the second as its blocker:

```sh
bd --sandbox dep add "$blocked_id" --blocked-by "$blocker_id"
```

For every `wired: false` edge on resume, inspect `bd show "$blocked_id" --json` and `bd list --all --parent "$epic_id" --deps --json`; add the edge only if absent. Confirm the edge in `bd show "$blocked_id" --json` and checkpoint `wired: true` immediately, including when an existing edge is adopted. For an ambiguous failure, inspect the actual edge before any retry. Never wire an unknown or unrelated ID.

Before any readiness label, run `bd dep cycles` and `bd lint` for the created IDs (`bd lint "$id"` per item is acceptable). Inspect `bd list --all --parent "$epic_id" --json` for each epic: the actual child IDs and count MUST equal the plan, and no child may have `kandev:ready`. Inspect all epic and child records and edges against the plan, including bodies, design, acceptance, external refs and parents. Verify that every epic body and every child body names the exact active `Delivery posture` from the verified plan before applying `kandev:ready`. Any cycle, lint finding, missing/extra child, unexpected label, missing content, incorrect or missing delivery posture, or edge blocks release. Make at most one targeted remediation pass, then rerun all these checks once. If any problem persists, stop and use the fallback; do not label or dispatch.

`--draft` and `--no-dispatch` are aliases: either sets `draft: true`, files every epic, child and DAG edge, and leaves every epic unlabelled. Otherwise, strictly last across **all** top-level epics and only after **all** checks pass, inspect `bd show "$epic_id" --json` for each existing `kandev:ready` label. If present, verify and checkpoint `labelled: true` without adding it again; if missing, label that epic:

```sh
bd --sandbox label add "$epic_id" kandev:ready
```

Verify each label and checkpoint `labelled: true`. Label updates are not atomic across epics. If any update or verification fails, stop, remove `kandev:ready` from every epic already labelled in this release with `bd --sandbox update "$epic_id" --remove-label kandev:ready`, verify and checkpoint each removal, and report any removal that cannot be confirmed as an unsafe partial release. Never dispatch unless every epic has been verified ready and all validation remains satisfied. Report exact IDs, flags and audit paths in either case.

## Self-contained exec-worktree templates

Replace every angle-bracket field with concrete run-specific content before creating a bead. Before applying `kandev:ready`, verify that every epic body and every child body names the exact active `Delivery posture` from the verified plan. `primary_repo_root` and audit pointers MUST be absolute paths in the primary checkout, not relative paths in an execution worktree. The issue body MUST carry enough context to execute without access to scratch; the audit pointers are supplementary. Include every high flag prominently and summarize medium flags. Do not put secrets in any field.

### Epic body

```markdown
## Review flags
- High: <typed flags and required action, or none>
- Medium: <typed flags and rationale, or none>

## Goal and scope
<destination, context, in-scope and out-of-scope boundaries>

## Execution context
- Primary checkout: <absolute primary_repo_root>
- Execution: use exec-worktree; work in an isolated worktree, not the primary checkout.
- Audit: <absolute primary checkout path to run artifacts and decisions>
- Delivery posture: <product-production | local-production | poc>

## Design and decisions
<approved architecture, constraints, important alternatives and reopening triggers>

## Success Criteria
- <observable end-to-end outcome>
- Given <context>, when <action>, then <observable outcome>.
- <verification commands or evidence and expected results>

## Dependencies and children
<child scope and named blocker relationships; reference real IDs after creation>
```

The separate epic design field MUST contain the approved design and decisions, including applicable glossary and ADR changes; the body MUST remain self-contained if the design field is not displayed.

### Child body

```markdown
## Context and outcome
<why this slice exists and the concrete outcome>

## Execution context
- Primary checkout: <absolute primary_repo_root>
- Execution: use exec-worktree; work in an isolated worktree, not the primary checkout.
- Audit: <absolute primary checkout path to approved spec and decisions>
- Delivery posture: <product-production | local-production | poc>
- Parent epic: <epic title and ID when known>

## Scope and constraints
<files or components, required changes, boundaries, applicable glossary and ADR updates>

## Design and decisions
<relevant settled architectural decisions, constraints, glossary and ADR updates>

## Dependencies
<names and IDs of blockers, or none>

## Review flags
<applicable high and medium typed flags with action, or none>

## Acceptance Criteria
- Given <initial state>, when <action>, then <observable result>.
- Given <edge or failure state>, when <action>, then <observable result>.

## Verification
<targeted checks and expected evidence>
```
