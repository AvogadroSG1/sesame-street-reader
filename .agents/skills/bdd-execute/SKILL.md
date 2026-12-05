---
name: bdd-execute
description: "Execute Beads tickets in sesame-street-reader using a red-first BDD orchestrator loop with implementer and reviewer subagents."
disable-model-invocation: true
---

# BDD Execute

Orchestrate Beads ticket delivery in `sesame-street-reader`.

- **TASK**: Beads ticket ID(s) passed after `/bdd-execute`. If none were passed, run `bd ready` and ask which ticket(s) to execute.
- **STOP POINT**: Every task and sub-ticket is complete. Each piece has green contracts, a clean review, a pushed commit, and a closed Beads ticket.

## Roles

| Role | Default Subagent | Owns | Boundaries |
| --- | --- | --- | --- |
| **Orchestrator (you)** | Current session | Plan, Gherkin contracts, local verification, Beads, git | Do not write feature code unless a piece stays stuck after review rounds; state clearly when you intervene |
| **Implementer** | Configured implementer, else `task` with `openai/gpt-6.1-terra:medium` | Feature code and unit tests | One implementer per code area at a time; start a fresh subagent when context grows large |
| **Reviewer** | Configured reviewer, else read-only `reviewer` with `openai/gpt-6.2-sol` | Adversarial audit and defect hunting | Read-only; never edits files, commits, or pushes |

## Before Any Code

Complete these three steps before writing contracts or delegating code:

1. **Inspect Beads**: Run `bd show <id>` and `bd list` to inspect TASK and every sub-ticket, including blocked children. Use `bd ready` to find the unblocked frontier. Ensure every piece has a tracked work item with **Given / When / Then** acceptance criteria.
2. **Ask only user decisions**: Look up repo facts and conventions yourself. Ask the user only for decisions that are theirs to make. Format questions as multiple-choice with your recommendation first.
3. **Create a worktree branch**: Create a worktree and branch named after the work (for example, `git worktree add .worktrees/<slug> -b <slug>`). Run all work inside that worktree.

## Piece Loop

Work through ready Beads pieces. Independent pieces touching disjoint files may run in parallel. Serialize pieces that touch the same area.

### 1. RED

- Write the acceptance contract as a Gherkin scenario in `features/`. Add step definitions in `features/bdd_test.go` only when needed.
- Exercise the real built `sesame-street-reader` binary end to end.
- Work out expected values independently from the spec or worked examples. Never derive expected values from the implementation.
- Run the targeted contract and confirm it fails for the right reason:

```bash
BDD_FEATURES=<NN_name.feature> mise run bdd
```

### 2. IMPLEMENT

Claim the ticket with `bd update <id> --claim`. Brief the implementer with:

- The piece goal and Given/When/Then criteria.
- The exact contract command (`BDD_FEATURES=<NN_name.feature> mise run bdd`).
- The files to read (code, plan, `CONTEXT.md`, and relevant ADRs).
- What later pieces will need from this piece.
- The **Subagent Brief Rules** section below.

### 3. VERIFY

Never treat a subagent report as proof. Rerun the contract and local gates yourself:

| Gate Command | When to Run |
| --- | --- |
| `BDD_FEATURES=<NN_name.feature> mise run bdd` | Every piece |
| `mise run ci` (`gofmt`, `golangci-lint`, `go test -count=1 -cover ./...`, `govulncheck ./...`, `mise run gremlins`) | Before every commit |
| `mise run bdd` | When changes can affect other features, and at Finish |
| `mise run test:sidecar` | Whenever `sidecar/` or `internal/sidecar/` changes |

### 4. REVIEW

Send the reviewer the git diff and the intended behavior. Omit your own conclusions so the review stays independent.

Ask the reviewer to run checks and hunt for real defects:

- Hostile or malformed inputs.
- Hangs or missing timeouts.
- Performance on large inputs.
- Tests that were skipped, deleted, or weakened.

Require **Conventional Comments** with a concrete reproduction and an explicit verdict.

### 5. FIX

- Send blocking findings back to the implementer.
- Rerun **3. VERIFY** and **4. REVIEW** after each fix.
- Cap at **3 review rounds**. You may ask the user for 1 more round.
- Still stuck after the cap? Finish the piece yourself, verify locally, and say so in your report.

### 6. COMMIT

Commit only when the contract is green, local gates pass, and review is resolved.

- Make one focused commit per piece.
- Include `Co-Authored-By` footers per `AGENTS.md`.
- Push the worktree branch before starting the next piece.
- After the first push, open a draft PR with `gh pr create --draft` if the branch has no PR yet.

### 7. CLOSE

Close the implemented Beads ticket and record the commit SHA in the reason:

```bash
bd close <id> --reason "Implemented and verified in commit <sha>"
```

## Subagent Brief Rules

Include these five rules in every implementer brief:

- **Leave git untouched**: Keep changes in the working tree. Never commit, push, or rewrite git history.
- **Keep tests strong**: Never skip, delete, or weaken a test to get green. When a comparison must ignore a new field, ignore only that field.
- **Keep contracts read-only**: Never edit `features/` contracts. Stop and explain why a contract looks wrong instead of changing it.
- **Verify before reporting**: Run every listed check. Report anything you could not verify.
- **Keep reports short**: List changed files, commands with pass/fail status, and judgement calls.

## Orchestrator Discipline

- **Commit per piece**: Commit after each completed implementation task.
- **Never rely on CI**: Run the full local gate before every commit.
- **Reproduce bugs first**: Reproduce any reported bug and add a failing test before fixing it.
- **Record decisions continuously**: Add domain terms to `CONTEXT.md`. Write an ADR under `docs/adr/` for hard-to-reverse choices. Keep agreed definitions in one plan under `docs/plans/`.
- **Surface, never bury**: Report measured accuracy limits, untested paths, and every deviation from what the user asked.
- **Update docs before finishing**: Update `AGENTS.md`, `CONTEXT.md`, and `README.md`. Run `sesame-street-reader cogload` and apply `cognitive-load-writer` on edited Markdown docs.
- **Respect release rules**: Never create git tags or edit `Formula/sesame-street-reader.rb` `tag:` by hand.

## Finish

Complete these steps after all tasks and sub-tickets are closed:

1. Run the whole system end to end against every contract (`mise run ci`, `mise run bdd`, and `mise run test:sidecar` when sidecar code is in scope).
2. Update the PR description.
3. Give the user a short final summary covering:
   - What works.
   - What the user still needs to decide.
   - What remains unverified.
