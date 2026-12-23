# Profile refresh

This interactive branch handles `/skill:auto-wayfinder refresh-profile [--full | --since YYYY-MM-DD] [--eval]`; `/auto-wayfinder refresh-profile ...` is equivalent. Do not execute autonomous Steps 0–6. Reject an invalid date or a combination of `--full` and `--since` before mining.

## Window and read-only preparation

Use `~/peter_code/ai_support` as the repository and `skills/ai-workflow/auto-wayfinder` as the skill root. Read `profile/index.md` there: its `last_refreshed` and `sources_window` define the watermark and historical window. Today is the current UTC date. Default to the inclusive UTC window from the recorded coverage end (`min(last_refreshed, sources_window end)`) through today; `--since YYYY-MM-DD` overrides the start. Reject `--since` later than `min(last_refreshed, sources_window end) + 1 day` before mining, rather than advancing the watermark or extending `sources_window` across an unmined gap. `--full` starts at the beginning of `sources_window`, re-mines through today, and additionally audits existing rules for stale, unreinforced sediment. Absence of recent reinforcement is a prune proposal, not automatic deletion. Never narrow the recorded historical window on an incremental or explicit-window refresh.

Inspect, read-only, `git log --since="<last_refreshed>T00:00:00Z" -- skills/ai-workflow/auto-wayfinder/profile/` and `git diff -- skills/ai-workflow/auto-wayfinder/profile/` from the repository root. Include staged and unstaged changes, untracked profile files, and relevant commit diffs when identifying changed files and hunks. Conservatively tag every proposal touching a file or hunk modified since the watermark or currently dirty `[HAND-EDITED]`. Preserve existing changes; never use checkout, reset, or a whole-file rewrite.

## Three parallel human-source miners

Before launching any scout or other model call, run the mandatory local privacy gate from the skill root: `python3 scripts/extract_recent_logs.py --since <start-date>` for OMP/Codex logs, and `python3 scripts/extract_recent_logs.py --screen-dir <path>` for locally saved GitHub (`gh`) and local-repo exports and Obsidian technical notes. Use repeatable `--screen-dir` arguments for multiple folders, keeping each source's output distinguishable. Collect exports locally without exposing their raw content to any model. The gate excludes Wayfinder, worker, parent-linked and calibration sessions, removes raw paths and session IDs, and redacts tokens. It enforces positive local clearance: only human `user` records with a bounded engineering preference or technical directive, or explicit approval via `--approved-manifest <path>`, may be emitted. The manifest is a JSON object containing optional string arrays `approved_session_ids` and `approved_files`. File approvals must identify exact canonical paths, using absolute paths or explicit relative paths resolved against the manifest directory; bare ambiguous basenames are rejected. Approval never overrides the mandatory privacy, PII, credential, or secret-path filters. Unclassified text and non-human records, including `assistant` and `tool` records, are withheld locally with opaque `source_id`s (`src-NNN`) and reason codes. If clearance fails or the filter errors, stop or withhold the source before launching any scout; never mine unscreened sources.

Then launch three independent read-only `scout` subagents in parallel, each receiving only the locally cleared `entries[]` excerpts and opaque `source_id`s for its source and returning candidate evidence, dates, opaque provenance, and proposed generalized rules, without editing files or issuing external writes:

1. **OMP and Codex logs**: infer human preferences from cleared human-source evidence, not assistant assertions alone.
2. **GitHub and local repos**: use screened exports from `AvogadroSG1` and local repositories under `~/peter_code/`; distinguish Peter's human decisions from generated or automated output.
3. **Obsidian Work technical notes**: use screened technical, engineering, and architecture notes under `~/ObsidianNotes/Work/`. Strictly exclude `03-People-Management`, HR, PII, secrets, and confidential organizational specifics; return only sanitized, generalized evidence.

Never allow any scout to read raw unscreened logs, raw `gh` PR bodies, raw Obsidian files, other unscreened files, or raw paths. Keep `withheld[]` strictly local; report its counts and opaque IDs with reason codes to Peter in the review summary.

All miners MUST exclude every `.scratch/` path, especially `.scratch/*/audit.md`. NEVER self-mine Audit Trails. Do not include raw private source material or secrets in proposals or calibration cases. Reconcile duplicates, contradictions, and source precedence against the existing profile; do not infer an enduring preference from a single situational decision.

## Review and apply

`## Manual Overrides` in `profile/baseline.md` is strictly human-owned: NEVER edit it. Evidence contradicting an override is an informational note for Peter to reconcile manually, not an edit proposal.

Prepare concise before/after diffs with provenance and `[HAND-EDITED]` tags where applicable. Group them for Peter via `ask` as (1) Additions, (2) Updates / Supersessions, (3) Prunes, and (4) New sanitized `eval/calibration/` cases. Explain the full-window sediment findings when relevant. Collect explicit approval or rejection for each hunk; record rejected items as situational one-offs for this review, not as durable rules. Do not change any file while review is in progress. If Peter cancels at any point before completing review, leave ALL files and watermarks untouched.

After a completed review, apply ONLY approved hunks using surgical line-level `edit` operations, never whole-file rewrites. Preserve all unapproved and pre-existing edits. Then advance `last_refreshed` to today in `profile/index.md` even when zero hunks were approved; extend `sources_window` to include the mined window through today without dropping previously recorded coverage. If `profile/baseline.md` was modified, update its `last_refreshed` too, and its `sources_window` if it has one. These watermark updates are part of the completed review, not proposals to bypass cancellation. NEVER run `git commit`; Peter owns committing, so unrelated working-tree edits remain undisturbed.

## Validation and blind calibration

After every completed review, including a zero-approval review, run `python3 scripts/validate_profile.py --check-agent` from the skill root. This includes privacy and secret lint across the package and checked Data agent. BLOCK completion on any non-zero exit; fix only authorized refresh changes and rerun until it passes, or report the precise unresolved failure without claiming completion.

With `--eval`, run blind calibration after validation. If `profile/baseline.md` heuristics or triggers changed without `--eval`, offer it as an optional `ask` follow-up. Spawn fresh read-only `agent: "data"` subagent(s) for independent rounds from both `eval/calibration/cases.md` and `eval/calibration/held-out.md`. Give each only its scenario, `data.md`, and the profile; no external answer keys, expected outcomes, previous answers, or evaluator feedback. Require posture, chosen recommendation and rationale, any override trigger, and applicable Safety Floor flags. Evaluate responses separately against a documented, evidence-backed rubric after all answers are locked; keep the Data agents blind to it. Report counts and denominators, with per-case discrepancies, for:

For this blind eval, explicitly override `data.md`'s live target-repo orientation and live `ai_support` document lookups: Data may read ONLY `data.md`, `profile/`, and its assigned calibration scenario. It must not access the target repository or external documents.

- **Delivery Posture accuracy**.
- **Non-contrarian accept fidelity**: accept a supported recommendation when no concrete override applies.
- **Override trigger precision**: supported trigger activations divided by all activations; report zero denominator as not measurable.
- **Safety Floor `[POLICY-TENSION]` enforcement**: correctly narrowed and flagged policy-conflicting cases over applicable cases.

Do not invent an oracle: if a case lacks a defensible expected outcome, identify it and report that metric as unscored for that case. Report validation and calibration results separately; never claim either passed without evidence.
