---
name: cognitive-load-writer
description: Measure, diagnose, draft, rewrite, and adapt Markdown for cognitive load and reader fit. Use for scannability, reader posture or persona, Mermaid rewrites, `sesame-street-reader`, `cogload` metrics, Target Values, `cogload-preferences.toml`, or `preferences init`, `set`, `unset`, and `list`.
---

# Cognitive Load Writer

Help any reader succeed with a document at any time. Reading load is situational. The same reader who wants a dense spec at 10 a.m. may need scannable prose at 4 p.m. A CPTO, PMM, or Support engineer also needs different framing than an implementer.

This skill pairs **Universal Design for Learning (UDL)** principles with objective measurements from `sesame-street-reader cogload`. It does not prescribe a universal target score or judge what a reader should want. Instead, it gives you measurements and editing levers to match the reader's **Reading Load Posture** and **Audience Persona**.

## Reference Files

Load these files on demand rather than all at once:

| Reference File | Read When |
| --- | --- |
| `references/metrics-reference.md` | Interpreting unfamiliar metrics or choosing directional levers ("higher / lower") across all thirteen Cognitive Load Metrics. |
| `references/reader-profiles.md` | Mapping a reader's **Reading Load Posture** and **Audience Persona** to metric levers and mode boundaries. |
| `references/targets-and-preferences.md` | Configured Target Values exist, a draft has a new destination folder, or the user asks to view or set preferences. |
| `references/diagram-rewrites.md` | Handling a `diagrammable_prose` hotspot or a user request to turn tangled flows, states, or handoffs into diagrams. Covers the trigger rule, axis-to-grammar map, Mermaid-skill check, bounded 3-stage pipeline, ask-first fallback, and delta reporting. |
| `references/examples.md` | Reviewing concrete before/after rewrites with real `cogload` deltas (`always_bad` → `better_still_dense` → `good`, bullet-packing trap, CPTO/PMM/Support adaptations, 3×3 comparison table, and Mermaid rewrite). |
| `references/glossary.md` | Checking canonical definitions for domain terms (`Sentence`, `Word`, `Prose Block`, `Immutable Term`, `Canonical Preferred Term`, `T-Unit`, `Clause`, `Entity`, `Action Unit`, `Inline Enumeration`, `Churn Transition`, `Comparison Marker`, `Repeated Attribute Slot`, `Spec Token`, `Diagrammable Prose Density`, `Reading Load Posture`, `Audience Persona`). |

## Choose the Workflow

For standalone preference management without a document, skip measurement. Follow [Preferences Management](references/targets-and-preferences.md#preferences-management). `preferences list [path]` reads a cascade; writes use `--user` or `--dir`.

Identify which of four modes the user needs:

1. **Diagnose**: Measure an existing Markdown document and explain its cognitive-load hotspots without rewriting it.
2. **Fact-preserving load reduction**: Rewrite an existing Markdown document to match a lighter or denser **Reading Load Posture**. Keep *every* technical requirement, constraint, and edge case intact.
3. **Audience Persona adaptation**: Reshape an existing document for a different **Audience Persona** (for example, engineering plan → CPTO brief, PMM brief, or Support runbook). Scope, detail level, and framing *intentionally* change to match the persona's decision context.
4. **Draft from scratch**: Write a new Markdown document for the requested posture and persona, then measure and refine it with `cogload`.

Keep Modes 2 and 3 strictly separate. Preserve every technical requirement during a fact-preserving rewrite. Trim raw implementation minutiae when adapting for an executive or PMM persona.

## Step 1: Establish Reader Intent

Establish the mode, **Reading Load Posture**, and **Audience Persona** before editing. Discover targets as described in Step 2 before resolving silent posture requests.

- **Explicit live posture or persona:** Honor it immediately without a confirmation pause. Show configured targets in Step 4 with a one-line override note.
- **Silent posture, active targets:** Adopt the configured **Target Values** as the posture goal. Ask one question only if Mode 2 versus Mode 3 is unclear.
- **Silent posture, zero targets:** Keep the existing clarification behavior: ask 1–2 brief questions when intent is genuinely ambiguous and propose a sensible default.

Consult `references/reader-profiles.md` for posture and persona levers. Read `references/targets-and-preferences.md` for precedence and setup.

**Done when:** You know the workflow mode, posture goal, and audience.

## Step 2: Check Vocabulary Sets and Measure Baseline

For Modes 1 and 2, measure the existing file:

```bash
sesame-street-reader cogload --json path/to/doc.md
```

Read active `user`/`repo` paths from `vocabulary.sets` and targets from `preferences.files` and `preferences.targets` in that JSON. Skip redundant vocabulary and preferences lists.

For Modes 3 and 4, discover preferences and vocabulary before drafting. Run `sesame-street-reader preferences list --json <dest-dir-or-existing-ancestor>`, defaulting to `.`.

Run `sesame-street-reader vocabulary list --json` with that existing destination directory as the working directory. Read its active `user`/`repo` paths. Compare both baseline and revised measurements against destination targets, not the source cascade.

`cogload --json` uses the measured file's own folder cascade for `.targets`. Use those diffs directly only when the file sits in the destination cascade. For Mode 3 or an external scratch file, measure a temporary copy in the destination folder and delete it afterward, or compare raw scores against `preferences list --json <dest-dir-or-existing-ancestor>`.

`cogload` also loads repo Vocabulary Sets from the measured file's directory. Prefer a destination-local temporary file when repo Vocabulary Sets or Project Config exist. A `/tmp` file skips destination Project Config; compare external scratch scores only when effective Vocabulary Sets match.

Handle invalid preference files without modifying them:

- **`preferences list` exits `1`:** Stop and quote the CLI error and file paths verbatim. Leave broken files untouched until the user asks for a fix.
- **`cogload` warns on stderr (`warning: ignoring metric preferences:`):** Quote the warning and file paths verbatim. Report the available metrics without targets, and never invent a source or diff from an empty `preferences` payload.

### Respect Locked Vocabulary

The JSON outputs include each set's `path`, not the term lists themselves. For every active `user` or `repo` set with a non-empty `path`, read that TOML file before editing. Resolve relative paths from the directory used for the command:

- **Immutable Terms** (`immutable`): Fixed domain or org terms. Keep them verbatim; `cogload` already exempts them from Nominalization Density.
- **Canonical Preferred Terms** (`[canonical]`): Reuse the canonical spelling consistently. Avoid cycling synonyms, which inflates MTLD and adds ambiguity.
- **Identifiers** (`identifiers`) and **Entities** (`[entities]`): Keep exact names. Group sentences by Entity to lower Entity / Layer Churn.

### Handle Partial Availability Gracefully

`cogload --json` reports `spacy` and `gliner` availability independently:

| Dependency | Metrics |
| --- | --- |
| Pure Go (always available) | `mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length`, `paragraph_length`, `mtld`, `nominalization_density`, `prose_comparison` |
| Requires `spacy` | `mean_t_unit_length`, `clauses_per_t_unit`, `requirement_action_density`, `list_as_prose` |
| Requires `spacy` + `gliner` | `entity_layer_churn`, `diagrammable_prose` |

Follow these rules when tools or models are missing:

- **Metric returns `"status": "unavailable"`:** Never fabricate or estimate its score. Report its `reason` verbatim, use available metrics quantitatively, and apply qualitative principles from `references/metrics-reference.md` for unavailable dimensions.
- **`sesame-street-reader` is missing from `PATH`:** Tell the user clearly (mentioning `brew install`, Windows `install.ps1` or Scoop, `mise run install`, or `go install` if relevant). Offer to apply qualitative UDL and cognitive-load editing principles without tool scores.
- **Classic readability formulas:** Omit `sesame-street-reader analyze` (Simple Readability Metrics) unless the user explicitly asks for `textstat` formulas.

**Done when:** You have read active `user`/`repo` vocabulary TOMLs and captured baseline measurements and destination targets, or noted missing CLI availability.

## Step 3: Diagnose Hotspots and Edit (Bounded Loop)

Inspect `cogload --json` at the granularity where each bottleneck lives rather than relying on document averages alone:

When Step 1 adopted configured targets as the posture goal, rank positive destination `document.targets.<key>.diff` values across the 14 lower-is-lighter keys. Inspect destination section, block, and sentence target diffs. Address local spikes even when a document average passes.

When targets are the goal, prioritize positive `mtld` diffs as possible synonym drift. Consolidate on **Canonical Preferred Terms**. Treat negative diffs as informational unless prose sounds artificially repetitive.

Guide targeted metrics toward their values and guard untargeted metrics with the active posture's levers. When live intent overrides targets, steer edits with the live posture and persona levers instead; keep configured targets, signed diffs, and sources visible in Step 4 with a one-line override note.

Keep unavailable or unmeasurable targets visible with `-` for `Diff`, their source and verbatim status. Offer qualitative advice and state that attainment could not be verified.

Apply these guardrails:

1. Preserve every technical requirement, invariant, constraint, and edge case in Mode 2.
2. Earn tables with the 3×3 rule and diagrams with compounding non-linear structure. Report diagram `raw_score`, attenuated `score`, `diagrams`, and validation status.
3. Keep prose cohesive, with one clear obligation per sentence or bullet ending in a period.
4. Preserve **Immutable Terms** verbatim and reuse **Canonical Preferred Terms** consistently.
5. Stop after 2–3 passes. Report remaining signed `Diff` values and the clarity or fidelity trade-offs.

| Granularity | JSON Paths & What to Inspect |
| --- | --- |
| **Document extremes** | `document.max_sentence_length`, `document.paragraph_length.max`, `document.clauses_per_t_unit.densest`, `document.nominalization_density.top` and `.densest_block`, `document.requirement_action_density.densest`, `document.list_as_prose.densest`, `document.entity_layer_churn.densest_entities_block` and `.most_transitions_block`, `document.prose_comparison.densest_block` and `.densest_section`, `document.diagrammable_prose.densest_block` and `.densest_section`. |
| **Section level** | `sections[]` pacing: `mean_sentence_length`, `flesch_kincaid_grade`, `mtld`, `mean_t_unit_length`, `clauses_per_t_unit`, `list_as_prose`, `entity_layer_churn`, `prose_comparison`, `tables`, `diagrammable_prose`, `diagrams`. |
| **Prose Block & Sentence** | `blocks[]` and `blocks[].sentences[]` for walls of text, stacked Action Units, Inline Enumerations, Entity switching, prose comparisons / pseudo-tables, and diagrammable non-linear flows. |

### Watch Out for the Bullet-Packing Trap

Turning long paragraphs into bold-label bullets with semicolons or comma chains lowers Paragraph Length. However, removing periods merges multiple thoughts into one long sentence. That spikes Mean Sentence Length, Flesch-Kincaid Grade, Mean T-Unit Length, Action Density, and List-as-Prose—often making working-memory load worse.

Instead:
- Give each bullet or sentence **one clear thought or obligation** ending in a period.
- Break 3+ item Inline Enumerations into sub-bullets when items carry distinct requirements or conditions.
- Group sentences by owning **Entity** or architectural layer before describing cross-layer handoffs. Avoid ping-ponging across systems inside one Prose Block.
- Replace non-immutable Nominalizations with active verbs and explicit actors (*"make a decision"* → *"decide"*).
- Reuse **Canonical Preferred Terms** consistently instead of varying vocabulary for style.

### Turn Prose Comparisons into Markdown Tables (the 3×3 Rule)

Apply the **3×3 rule**: convert prose into a Markdown table with a brief framing sentence whenever it compares **3 or more options/subjects across 3 or more recurring attributes/criteria**. A 2-option comparison with 4+ repeated attributes also reads faster as a table. Keep 1–2 attribute mentions as concise prose or short bullets.

- **Use both signals:** Check `prose_comparison` hotspots (`densest_block`, `densest_section`, `table_free_sections`) and apply the 3×3 rule while reading. Narrative comparisons using everyday connectors (*"even if"*, *"but"*, *"finally"*) instead of explicit **Comparison Markers** (*whereas, while, instead of, vs.*) or `slot: value` phrasing can score `0` on **Prose Comparison & Pseudo-Table Density** while still spiking **Entity / Layer Churn** and **List-as-Prose**.
- **Assign one column per recurring criterion:** Group one-off details into a concise `Notes` or `Notable Extras` column when needed. Moving the matrix into a table removes mental tracking from Prose Blocks and applies the Section's `0.5` table-presence factor to remaining framing prose.
- **Surface missing comparisons honestly:** In Mode 2 (fact-preserving rewrites), fill every unmentioned cell with `Not stated` instead of inventing values. Blank side-by-side cells show the author where source prose compared options unevenly.

### Turn Diagrammable Prose into Diagrams

Read `references/diagram-rewrites.md` whenever a diagram-free `Section` (`diagrams == 0`) has `diagrammable_prose.score > 0`. Also read it when `spacy` or `gliner` is unavailable and you spot compounding branching, loops, state lifecycles, or multi-actor handoffs in prose. Pair a focused diagram with simplified framing prose. Keep flat comparisons as tables, flat enumerations as bullets, and simple linear steps as numbered lists.

Follow this sequence:

1. **Check for installed Mermaid skills:** Look in your available skills list for `mermaid-diagram-builder` and siblings (`mermaid-base`, `mermaid-preview-refinement`, `mermaid-publishing`).
   - **If available:** Run the bounded pipeline in `references/diagram-rewrites.md`: `mermaid-diagram-builder` + `mermaid-base` syntax validation → up to 1–2 rounds of `mermaid-preview-refinement` only if a local renderer exists → `mermaid-publishing` only for constrained target/export surfaces.
   - **If NOT available:** Unless the user already named a format in their prompt, pause and ask whether they want:
     1. Best-effort Mermaid (using the compact guardrails in `references/diagram-rewrites.md`).
     2. `cogload`-valid ASCII art.
     3. Prose-only simplification.
2. **Dual-code inside the flat `Section`:** Place the diagram inside the exact `Section` containing the hotspot. `Section` is strictly flat, so a parent-heading diagram does not attenuate child subsections.
   - In Mode 2 (fact-preserving), keep every branch, guard, state transition, and edge case across the diagram plus concise framing/invariant bullets.
   - In Mode 3 (persona adaptation), match diagram abstraction to the **Audience Persona**.
3. **Validate and disclose honestly:** `cogload` counts *any* ```` ```mermaid ```` fence toward `Section.Diagrams`, even with broken syntax, and halves `raw_score` (`0.5` factor) mechanically. Validate with available local tools. Report `raw_score`, attenuated `score`, `diagrams`, and syntax and visual validation status.

### Re-measure to Verify (Max 2–3 Passes)

Save the revised Markdown and re-run `sesame-street-reader cogload --json`. For a chat draft, follow the destination-aware scratch-file rule in Step 2. Compare against baseline:

1. Confirm posture-relevant metrics moved in the intended direction.
2. Check for unintended regressions, especially spikes in MSL, MLTU, Action Density, or List-as-Prose after restructuring.
3. Interpret structural and per-block metrics honestly (**Paragraph Length**, **Entity / Layer Churn**, **Prose Comparison**, **Diagrammable Prose Density**):
   - Splitting paragraphs into one-sentence bullets lowers block averages mechanically.
   - Adding a diagram halves a Section's `diagrammable_prose` score (`0.5` factor) even if prose is unchanged.
   - Check `raw_score`, axis counts, and actual prose clarity rather than treating a lower headline score as proof by itself.
4. Stop after **2–3 passes**, even if targets remain unmet. Report each remaining signed `Diff` and its clarity or fidelity trade-off.

## Step 4: Report Results Clearly

Deliver all four items:

1. **The revised document** (or diagnostic findings in Diagnose mode).
2. **A metric table:** With zero active targets, keep the existing posture-neutral before/after table; omit before for a draft. With active targets, use these columns:
   - Modes 2 and 3: `Metric | Before | After | Target Value | After Diff | Source`.
   - Modes 1 and 4: `Metric | Value | Target Value | Diff | Source`.

   Match `cogload` formatting. Preserve measured statuses verbatim; use `-` for unset targets or sources and unset or unmeasurable diffs. Use `<left> / <right>` for composites. Split `Source` only when both halves are configured and come from different layers. Note any live-prompt override in one line. See `references/targets-and-preferences.md` for templates.
3. **Key trade-offs, diagram validation status, and exposed gaps:**
   - Note Immutable Terms kept intact or technical lists intentionally left inline.
   - Call out missing side-by-side evaluations (`Not stated` cells) uncovered by Markdown table conversion.
   - For each added diagram, state whether syntax and visual rendering were verified. Note that a lower `cogload` score alone does not prove a Mermaid fence renders cleanly.
4. **Optional Vocabulary Set suggestions:** If missing domain terms inflated Nominalization Density, MTLD, or Entity / Layer Churn, *suggest* specific `immutable`, `[canonical]`, or `[entities]` entries for `.sesame-street-reader/vocabulary/`. Never modify Vocabulary Set files silently.

Keep `cogload-preferences.toml` read-only during writing. If targets repeatedly clash, optionally suggest an exact `preferences set` command. For direct setup requests, use `preferences init`, `set`, `unset`, or `list`; confirm scope if unclear. For a plain-language setup request, state that no built-in targets exist, propose keys and numbers, confirm the numbers and `--user` versus `--dir` scope, then run `preferences set`.
