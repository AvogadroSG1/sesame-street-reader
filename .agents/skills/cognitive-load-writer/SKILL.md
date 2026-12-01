---
name: cognitive-load-writer
description: Measure, diagnose, draft, rewrite, and adapt Markdown documents for cognitive load and reader fit using `sesame-street-reader`. Use this skill whenever the user wants to make a technical doc, RFC, design plan, runbook, or brief easier to read or scan, mentions being tired/overloaded/low-bandwidth, asks to reduce density or cognitive load, asks to turn tangled flows/states/handoffs into Mermaid diagrams, asks to adapt a document for a specific audience or persona (such as engineering, CPTO/executive, PMM, or support), or mentions `sesame-street-reader`, `cogload`, or any Cognitive Load Metrics (MSL, Flesch-Kincaid, T-units, nominalizations, MTLD, action density, list-as-prose, entity churn, prose comparison / pseudo-table density, diagrammable prose density).
---

# Cognitive Load Writer

Help any reader succeed with a document at any time. Reading load is situational: the same person who wants a dense engineering spec at 10 a.m. may want low-bandwidth, scannable prose at 4 p.m., and a CPTO, PMM, or Support engineer needs different framing than an implementer.

This skill pairs **Universal Design for Learning (UDL)** principles with objective measurements from `sesame-street-reader cogload`. It does not prescribe a single "correct" score or judge what a reader should want. Instead, it gives you the measurements and editing levers to steer a document toward the reader's chosen **Reading Load Posture** and **Audience Persona**.

## Reference Files

Read these as needed rather than loading everything up front:

- `references/metrics-reference.md` — Factual definitions, formulas, directional levers ("how to move higher / lower"), and inspection granularity for all thirteen Cognitive Load Metrics. Read when interpreting unfamiliar metrics or choosing which lever to pull.
- `references/reader-profiles.md` — How **Reading Load Posture** and **Audience Persona** work as orthogonal dimensions, how to map a reader's request to metric levers, and what changes vs. stays intact in each mode.
- `references/diagram-rewrites.md` — Playbook for turning **Diagrammable Prose Density** hotspots into diagrams: trigger rule, axis-to-grammar map, concrete Mermaid-skill detection check, bounded 3-stage Mermaid pipeline, ask-first fallback (best-effort Mermaid / `cogload`-valid ASCII art / prose-only), and honest delta reporting. Read whenever `diagrammable_prose` flags a Section or the user asks for diagram rewrites.
- `references/examples.md` — Concrete before/after excerpts with real `cogload` numbers, including the `always_bad` → `better_still_dense` → `good` progression (and the bullet-packing trap), CPTO/PMM/Support persona adaptations, a prose-comparison-to-table conversion, and a diagrammable-prose-to-Mermaid rewrite.
- `references/glossary.md` — Canonical definitions for domain terms (`Sentence`, `Word`, `Prose Block`, `Immutable Term`, `Canonical Preferred Term`, `T-Unit`, `Clause`, `Entity`, `Action Unit`, `Inline Enumeration`, `Churn Transition`, `Comparison Marker`, `Repeated Attribute Slot`, `Spec Token`, `Diagrammable Prose Density`, `Reading Load Posture`, `Audience Persona`).

## Choose the Workflow

Identify which of four modes the user needs:

1. **Diagnose**: Measure an existing Markdown document and explain its cognitive-load hotspots without rewriting it.
2. **Fact-preserving load reduction**: Rewrite an existing Markdown document to match a lighter (or denser) **Reading Load Posture** while keeping *every* technical requirement, constraint, and edge case intact.
3. **Audience Persona adaptation**: Reshape an existing document for a different **Audience Persona** (for example, engineering plan → CPTO brief, PMM brief, or Support runbook). Scope, detail level, and framing *intentionally* change to match the persona's decision context.
4. **Draft from scratch**: Write a new Markdown document aimed at the requested posture and persona, then measure and refine it with `cogload`.

Keep modes 2 and 3 strictly distinct: never silently drop technical requirements during a fact-preserving rewrite, and never dump raw implementation minutiae into an executive or PMM brief during a persona adaptation.

## Step 1: Establish Reader Intent

Determine the reader's **Reading Load Posture** and **Audience Persona** before editing:

- **If the user already signaled them** (for example, *"I'm fried today, make this easy to scan"*, *"cut the density without losing any requirements"*, or *"turn this into a support triage guide"*), proceed directly without extra questions.
- **If genuinely ambiguous** (for example, *"clean this up"*), ask 1–2 brief clarifying questions and propose a sensible default (such as *fact-preserving lower cognitive load for the current engineering audience*).

Consult `references/reader-profiles.md` when mapping a posture or persona to specific metric levers.

## Step 2: Check Vocabulary Sets and Measure Baseline

Run commands from the **target repository root** (so repo-layer `.sesame-street-reader/vocabulary/` sets resolve properly):

```bash
sesame-street-reader vocabulary list --json
sesame-street-reader cogload --json path/to/doc.md
```

### Respect Locked Vocabulary

`vocabulary list --json` returns per-set counts and each set's `path` (not the term lists themselves). For any `user` or `repo` set with a non-empty `path`, read that TOML file before editing so you know the exact terms in effect:

- **Immutable Terms** (`immutable`): Fixed domain or org terms. Never reword them; they are already exempted from Nominalization Density.
- **Canonical Preferred Terms** (`[canonical]`): Reuse the canonical spelling consistently instead of cycling synonyms (which inflates MTLD and creates ambiguity).
- **Identifiers** (`identifiers`) and **Entities** (`[entities]`): Preserve exact names; group prose by Entity to lower Entity / Layer Churn.

### Handle Partial Availability Gracefully

`cogload --json` reports `spacy` and `gliner` availability independently:

- Seven metrics run purely in Go (`mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length`, `paragraph_length`, `mtld`, `nominalization_density`, `prose_comparison`).
- Four syntax metrics depend on spaCy (`mean_t_unit_length`, `clauses_per_t_unit`, `requirement_action_density`, `list_as_prose`).
- `entity_layer_churn` and `diagrammable_prose` depend on both spaCy and GLiNER.

When any metric returns `"status": "unavailable"`, **never fabricate or estimate its score**. Report its `reason` honestly, use the available metrics quantitatively, and apply the qualitative editing principles from `references/metrics-reference.md` for the unavailable dimensions.

If `sesame-street-reader` is not installed on `PATH`, tell the user clearly (pointing to `mise run install` or `go install` if relevant) and offer to apply the qualitative UDL and cognitive-load editing principles without tool scores.

Leave `sesame-street-reader analyze` (Simple Readability Metrics) out unless the user explicitly asks for classic `textstat` readability formulas.

## Step 3: Diagnose Hotspots and Edit (Bounded Loop)

Read the `cogload --json` output at the granularity where each bottleneck lives rather than relying on document averages alone:

- **Document extremes**: `document.max_sentence_length`, `document.paragraph_length.max`, `document.clauses_per_t_unit.densest`, `document.nominalization_density.top` and `.densest_block`, `document.requirement_action_density.densest`, `document.list_as_prose.densest`, `document.entity_layer_churn.densest_entities_block` and `.most_transitions_block`, `document.prose_comparison.densest_block` and `.densest_section`, `document.diagrammable_prose.densest_block` and `.densest_section`.
- **Section level**: `sections[]` for pacing (`mean_sentence_length`, `flesch_kincaid_grade`, `mtld`, `mean_t_unit_length`, `clauses_per_t_unit`, `list_as_prose`, `entity_layer_churn`, `prose_comparison`, `tables`, `diagrammable_prose`, `diagrams`).
- **Prose Block and Sentence level**: `blocks[]` and `blocks[].sentences[]` for localized walls of text, stacked Action Units, Inline Enumerations, Entity switching, prose comparisons / pseudo-tables, and diagrammable non-linear flows.

### Watch Out for the Bullet-Packing Trap

Converting long paragraphs into bold-label bullets with semicolons or comma chains cuts Paragraph Length, **but often makes working-memory load worse** by spiking Mean Sentence Length, Flesch-Kincaid Grade, Mean T-Unit Length, Action Density, and List-as-Prose (because removing periods merges multiple thoughts into one long sentence).

Instead:
- Give each bullet or sentence **one clear thought or obligation** ending in a period.
- Break 3+ item Inline Enumerations into structured sub-bullets when they carry distinct requirements or conditions.
- Group sentences by owning **Entity** or architectural layer before describing cross-layer handoffs, rather than ping-ponging across systems inside one Prose Block.
- Replace non-immutable Nominalizations with active verbs and explicit actors (*"make a decision"* → *"decide"*).
- Reuse **Canonical Preferred Terms** consistently rather than varying vocabulary for style.

### Turn Prose Comparisons into Markdown Tables (the 3×3 Rule)

Whenever prose compares **3 or more options/subjects across 3 or more recurring attributes/criteria** (the **3×3 rule**), convert it into a Markdown table with a brief framing sentence. (A 2-option comparison with 4+ repeated attributes also reads faster as a table; 1–2 attribute mentions usually stay cleaner as concise prose or short bullets.)

- **Use both signals:** Check `prose_comparison` hotspots (`densest_block`, `densest_section`, and `table_free_sections`) *and* apply the 3×3 rule directly while reading. Narrative comparisons written with everyday connectors (*"even if"*, *"but"*, *"finally"*) instead of explicit **Comparison Markers** (*whereas, while, instead of, vs.*) or `slot: value` phrasing can score `0` on **Prose Comparison & Pseudo-Table Density** while still spiking **Entity / Layer Churn** and **List-as-Prose**.
- **Structure columns by recurring criteria:** Give each recurring comparison dimension its own column (and group one-off details into a concise `Notes` or `Notable Extras` column when needed). Moving the matrix into a Markdown table removes mental tracking from Prose Blocks and applies the Section's `0.5` table-presence factor to any remaining framing prose.
- **Surface missing comparisons honestly:** In fact-preserving rewrites (Mode 2), fill every unmentioned cell explicitly with `Not stated` rather than inventing values. Exposing blank side-by-side cells is a feature—it shows the author where the source prose compared options unevenly.

### Turn Diagrammable Prose into Diagrams

Whenever a diagram-free `Section` (`diagrams == 0`) has `diagrammable_prose.score > 0` — or when `spacy`/`gliner` are unavailable and you spot compounding branching/loops, state lifecycles, or multi-actor handoffs in prose — read `references/diagram-rewrites.md` and pair a focused diagram with simplified framing prose (keeping flat comparisons as tables, flat enumerations as bullets, and simple linear steps as numbered lists).

- **Check for installed Mermaid skills first:** Look in your available skills list for `mermaid-diagram-builder` (and sibling `mermaid-base`, `mermaid-preview-refinement`, `mermaid-publishing`).
  - **If available:** Run the bounded pipeline in `references/diagram-rewrites.md` (`mermaid-diagram-builder` + `mermaid-base` syntax validation → up to 1–2 rounds of `mermaid-preview-refinement` only if a local renderer exists → `mermaid-publishing` only for constrained target/export surfaces).
  - **If NOT available:** Unless the user already named a format in their prompt, pause and ask whether they want (1) best-effort Mermaid (using the compact guardrails in `references/diagram-rewrites.md`), (2) `cogload`-valid ASCII art, or (3) prose-only simplification.
- **Dual-code inside the flat `Section`:** Place the diagram inside the specific `Section` with the hotspot (`Section` is strictly flat — a parent-heading diagram does not attenuate child subsections). In fact-preserving rewrites (Mode 2), keep every branch, guard, state transition, and edge case intact across the diagram plus concise framing/invariant bullets; in Mode 3, match diagram abstraction to the **Audience Persona**.
- **Validate and disclose honestly:** `cogload` counts *any* ` ```mermaid ` fence toward `Section.Diagrams` even if its syntax is broken, and halves `raw_score` (`0.5` factor) mechanically. Validate with whatever local script or renderer is available, report both `raw_score` and attenuated `score`, and state plainly when visual rendering or syntax could not be verified.

### Re-measure to Verify (Max 2–3 Passes)

After editing, save the revised Markdown (or write to a temporary file if drafting in chat) and re-run `sesame-street-reader cogload --json`. Compare against the baseline:

- Confirm the metrics relevant to the reader's posture moved in the intended direction.
- Check for unintended regressions (especially MSL, MLTU, Action Density, or List-as-Prose spiking after restructuring).
- Interpret structural and per-block metrics (**Paragraph Length**, **Entity / Layer Churn**, **Prose Comparison**, and **Diagrammable Prose Density**) honestly: splitting paragraphs into one-sentence bullets lowers block averages mechanically, and adding a diagram halves a Section's `diagrammable_prose` score (`0.5` factor) even if prose is unchanged—check `raw_score`, axis counts, and actual sentence/prose clarity rather than treating a lower headline number as proof by itself.
- Stop after **2–3 passes** once the document fits the requested posture — avoid over-polishing or sacrificing clarity just to chase a number.

## Step 4: Report Results Clearly

Deliver:

1. **The revised document** (or diagnostic findings, in Diagnose mode).
2. **A concise before/after metric delta table** for the measured document (skipping "before" when drafting from scratch). Show unavailable or `too short` statuses honestly.
3. **Key trade-offs, diagram validation status, and exposed gaps** — for example, Immutable Terms kept intact, a technical list intentionally kept inline, missing side-by-side evaluations (`Not stated` cells) uncovered when converting a prose comparison into a Markdown table, and for any added diagram, whether syntax/visual rendering was verified (noting that a lower `cogload` score alone does not prove a Mermaid fence renders cleanly).
4. **Optional Vocabulary Set suggestions** — if missing domain terms inflated Nominalization Density, MTLD, or Entity / Layer Churn, *suggest* specific `immutable`, `[canonical]`, or `[entities]` entries the user could add to `.sesame-street-reader/vocabulary/`. Never modify Vocabulary Set files silently.
