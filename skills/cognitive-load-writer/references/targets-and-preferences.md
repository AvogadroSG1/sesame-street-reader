# Target Values and Preferences

Target Values are optional diagnostic goals, not pass/fail gates. The tool ships zero built-in targets. Each diff is **measured minus target**; each target retains its winning source and file path.

User Preferences form the base layer. Project Config cascades from the outermost project folder to the destination folder. Each nearer layer overrides only the leaves it sets.

## Precedence

| Live request | Active targets | Action |
| --- | --- | --- |
| Explicit posture or persona | Any | Honor the request immediately. Show configured targets and add a one-line override note. |
| Silent on posture | One or more | Adopt configured Target Values as the posture goal. Ask one question only if Mode 2 versus Mode 3 is unclear. |
| Silent on posture | None | Follow the existing posture clarification: ask 1–2 brief questions if intent is genuinely ambiguous. |

## Discover the Destination Cascade

| Mode | Discovery |
| --- | --- |
| 1: Diagnose; 2: in-place fact-preserving rewrite | Read `preferences.files` and `preferences.targets` from `sesame-street-reader cogload --json <file>`. Do not run a redundant preferences list. |
| 3: Persona adaptation; 4: new draft | Run `sesame-street-reader preferences list --json <dest-dir-or-existing-ancestor>`, defaulting to `.`. Discover before Draft 1. |

`preferences.files` lists discovered files in cascade order. `preferences.targets` contains the effective values, source layers, and winning paths. Files may exist even when no targets apply.

`cogload --json` embeds `.targets` from the measured file's folder cascade. Use those diffs directly only when that file sits in the destination cascade. For Mode 3 or an external scratch file, measure a temporary copy inside the destination folder and delete it afterward. Alternatively, compare raw scores against `preferences list --json <dest-dir-or-existing-ancestor>`.

`cogload` also loads repo Vocabulary Sets from the measured file's directory. Prefer a destination-local temporary file when repo Vocabulary Sets or Project Config exist. A `/tmp` file skips destination Project Config. Compare external scratch scores only when effective Vocabulary Sets match.

Stop if `preferences list` exits 1 about invalid TOML or a hidden/visible collision. Quote the CLI message and file paths verbatim, and leave the broken files untouched until the user asks for a fix. If `cogload` warns on stderr (`warning: ignoring metric preferences:`), quote the warning and file paths verbatim, continue reporting available metrics without targets, leave the broken files untouched, and never invent a source or diff from an empty `preferences` payload.

## Locate Target Diffs

Every applicable leaf below has the prefix `document.targets.`. Its `target` and optional `diff` are joined by `source` (`user` or `project`). A span leaf has `target` and optional `diff`, but no source. Its source and path come from `preferences.targets`.

The table marks which leaf paths also occur under `sections[].targets.`, `blocks[].targets.`, and `blocks[].sentences[].targets.`. A dash means that span does not expose that target. Missing `.targets`, unset leaves, and unmeasurable `diff` values are omitted, not zero.

| Leaf key | Section | Block | Sentence |
| --- | --- | --- | --- |
| `mean_sentence_length` | Yes | — | — |
| `flesch_kincaid_grade` | Yes | — | — |
| `max_sentence_length` | — | — | Yes |
| `paragraph_length.mean` | — | — | — |
| `paragraph_length.max` | — | Yes | — |
| `mtld` | Yes | — | — |
| `nominalization_density` | — | Yes | — |
| `mean_t_unit_length` | Yes | — | — |
| `clauses_per_t_unit` | Yes | — | — |
| `requirement_action_density` | Yes | Yes | Yes |
| `list_as_prose` | Yes | — | — |
| `entity_layer_churn.mean_distinct_entities` | Yes | Yes | — |
| `entity_layer_churn.transition_rate` | Yes | Yes | — |
| `prose_comparison` | Yes | Yes | — |
| `diagrammable_prose` | Yes | Yes | — |

For example, inspect `document.targets.paragraph_length.max.diff`, then `blocks[].targets.paragraph_length.max.diff`. For sentence spikes, inspect `blocks[].sentences[].targets.max_sentence_length.diff`.

When Step 1 adopted configured targets as the posture goal, rank positive destination document diffs across the 14 lower-is-lighter leaves. Drill into destination section, block, and sentence diffs. Fix clear local spikes even when the document average is at or below its target.

When targets are the goal, treat `mtld` asymmetrically. A positive diff may indicate synonym drift: prioritize it and consolidate on **Canonical Preferred Terms**. A negative diff is informational; keep terms consistent unless the prose sounds artificially repetitive.

For partial configurations, guide targeted metrics toward their values and guard untargeted metrics with the active posture's levers. If live intent overrides configured targets, steer edits using the live posture and persona levers instead. Keep configured targets, signed diffs, and sources in Step 4 with a one-line override note.

If a target is unavailable or unmeasurable, show its value and source, use `-` for its diff, and quote the status and reason verbatim. Give qualitative advice and state that quantitative attainment could not be verified.

## Guardrails and Pass Limit

1. In Mode 2, preserve every technical requirement, invariant, constraint, and edge case.
2. Earn each table with the 3×3 rule and each diagram with compounding non-linear structure. Report `raw_score`, attenuated `score`, `diagrams`, and validation status for diagrams.
3. Keep prose cohesive. Give each sentence or bullet one clear obligation ending in a period.
4. Keep **Immutable Terms** verbatim and reuse **Canonical Preferred Terms** consistently.
5. Stop after 2–3 passes, even when targets remain unmet. Report each remaining signed diff and the clarity or fidelity trade-off.

## Step 4 Report Templates

With zero active targets, retain the existing posture-neutral table. With active targets, use the applicable template below. Replace placeholders with actual output, not invented values.

**Modes 2 and 3: before and after**

| Metric | Before | After | Target Value | After Diff | Source |
| --- | --- | --- | --- | --- | --- |
| `<metric>` | `<before>` | `<after>` | `<target>` | `<signed diff>` | `<source>` |

**Modes 1 and 4: single measurement**

| Metric | Value | Target Value | Diff | Source |
| --- | --- | --- | --- | --- |
| `<metric>` | `<value>` | `<target>` | `<signed diff>` | `<source>` |

Match `cogload` formatting by column:

| Column | Display |
| --- | --- |
| `Value`, `Before`, `After` | Preserve measured statuses verbatim: `unavailable`, `too short`, `n/a`, or `undefined`. Keep Paragraph Length mean-only (maximum stays in `BASIS`). Use `<mean> / <rate>` for measurable Entity / Layer Churn, and a single `unavailable` when unavailable. |
| `Target Value` | Report float targets without rounding (integer counts remain whole numbers). Use `-` for an unset target. A configured but unmeasurable target remains visible. |
| `Diff` or `After Diff` | Use `-` for unset or unmeasurable diffs. Preserve signed nonzero diffs at CLI precision and show zero unsigned. |
| `Source` | Use `user preferences` or `project config`, or `-` when unset. Never invent a source or diff when `cogload` returns an empty `preferences` payload after warning. |

For composite targets and diffs, use `<left> / <right>` with `-` for an unset or unmeasurable half. Collapse `- / -` to `-`.

Render a single source label when only one half is configured or both share a layer. Split `Source` as `user preferences / project config` only when both halves are configured and their layers differ; use the corresponding order.

Measurements and float diffs follow CLI `--precision`; target strings stay unrounded, and integer counts remain whole numbers.

When live intent overrides targets, add one line explaining the override. Keep the configured values and sources visible.

## Preferences Management

| Situation | Action |
| --- | --- |
| Ordinary writing | Read `cogload-preferences.toml` only; do not edit it unless asked. |
| Repeated clash | Optionally suggest an exact `preferences set` command. |
| Direct CLI setup request | Use `preferences list [path]` for a cascade or `list --user` for User Preferences. Run requested `init`, `set`, or `unset` with `--user` or `--dir`; confirm write scope if unclear. |
| Plain-language setup request | Follow the confirmation flow below before running `preferences set`. |

### Plain-Language Setup

1. State that there are zero built-in Target Values.
2. Propose candidate leaf keys and numbers as suggestions. A sample document can inform them; no number is a built-in default.
3. Confirm both the numbers and the scope: `--user` for User Preferences or `--dir <existing-folder>` for Project Config.
4. Once confirmed, run `sesame-street-reader preferences set --user <key=value>...` or `sesame-street-reader preferences set --dir <existing-folder> <key=value>...` with the agreed values.

For a direct request, writes default to User Preferences if no scope is supplied. `set` writes the selected file and does not preserve its comments. `list --json <path>` reads the full effective cascade; `list --user --json` reads only User Preferences.
