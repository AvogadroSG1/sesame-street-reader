---
name: cognitive-load-writer
description: Measure, diagnose, draft, rewrite, and adapt Markdown documents for cognitive load and reader fit using `sesame-street-reader`. Use this skill whenever the user wants to make a technical doc, RFC, design plan, runbook, or brief easier to read or scan, mentions being tired/overloaded/low-bandwidth, asks to reduce density or cognitive load, asks to turn tangled flows/states/handoffs into Mermaid diagrams, asks to adapt a document for a specific audience or persona (such as engineering, CPTO/executive, PMM, or support), or mentions `sesame-street-reader`, `cogload`, or any Cognitive Load Metrics (MSL, Flesch-Kincaid, T-units, nominalizations, MTLD, action density, list-as-prose, entity churn, prose comparison / pseudo-table density, diagrammable prose density).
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
| `references/diagram-rewrites.md` | Handling a `diagrammable_prose` hotspot or a user request to turn tangled flows, states, or handoffs into diagrams. Covers the trigger rule, axis-to-grammar map, Mermaid-skill check, bounded 3-stage pipeline, ask-first fallback, and delta reporting. |
| `references/examples.md` | Reviewing concrete before/after rewrites with real `cogload` deltas (`always_bad` → `better_still_dense` → `good`, bullet-packing trap, CPTO/PMM/Support adaptations, 3×3 comparison table, and Mermaid rewrite). |
| `references/glossary.md` | Checking canonical definitions for domain terms (`Sentence`, `Word`, `Prose Block`, `Immutable Term`, `Canonical Preferred Term`, `T-Unit`, `Clause`, `Entity`, `Action Unit`, `Inline Enumeration`, `Churn Transition`, `Comparison Marker`, `Repeated Attribute Slot`, `Spec Token`, `Diagrammable Prose Density`, `Reading Load Posture`, `Audience Persona`). |

## Choose the Workflow

Identify which of four modes the user needs:

1. **Diagnose**: Measure an existing Markdown document and explain its cognitive-load hotspots without rewriting it.
2. **Fact-preserving load reduction**: Rewrite an existing Markdown document to match a lighter or denser **Reading Load Posture**. Keep *every* technical requirement, constraint, and edge case intact.
3. **Audience Persona adaptation**: Reshape an existing document for a different **Audience Persona** (for example, engineering plan → CPTO brief, PMM brief, or Support runbook). Scope, detail level, and framing *intentionally* change to match the persona's decision context.
4. **Draft from scratch**: Write a new Markdown document for the requested posture and persona, then measure and refine it with `cogload`.

Keep Modes 2 and 3 strictly separate. Preserve every technical requirement during a fact-preserving rewrite. Trim raw implementation minutiae when adapting for an executive or PMM persona.

## Step 1: Establish Reader Intent

Confirm the reader's **Reading Load Posture** and **Audience Persona** before editing:

- **Intent already signaled:** Proceed directly without extra questions (for example, *"I'm fried today, make this easy to scan"*, *"cut the density without losing any requirements"*, or *"turn this into a support triage guide"*).
- **Intent genuinely ambiguous:** Ask 1–2 brief clarifying questions (for example, after *"clean this up"*). Propose a sensible default, such as *fact-preserving lower cognitive load for the current engineering audience*.

Consult `references/reader-profiles.md` to map the chosen posture and persona to metric levers.

**Done when:** You know the workflow mode, Reading Load Posture, and Audience Persona.

## Step 2: Check Vocabulary Sets and Measure Baseline

Run commands from the **target repository root** (so repo-layer `.sesame-street-reader/vocabulary/` sets resolve properly):

```bash
sesame-street-reader vocabulary list --json
sesame-street-reader cogload --json path/to/doc.md
```

### Respect Locked Vocabulary

`vocabulary list --json` outputs per-set counts and each set's `path`, not the term lists themselves. For every `user` or `repo` set with a non-empty `path`, read that TOML file before editing:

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
- **`sesame-street-reader` is missing from `PATH`:** Tell the user clearly (mentioning `mise run install` or `go install` if relevant). Offer to apply qualitative UDL and cognitive-load editing principles without tool scores.
- **Classic readability formulas:** Omit `sesame-street-reader analyze` (Simple Readability Metrics) unless the user explicitly asks for `textstat` formulas.

**Done when:** You have read all active `user`/`repo` vocabulary TOMLs and captured the baseline `cogload --json` output (or noted missing CLI availability).

## Step 3: Diagnose Hotspots and Edit (Bounded Loop)

Inspect `cogload --json` at the granularity where each bottleneck lives rather than relying on document averages alone:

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
3. **Validate and disclose honestly:** `cogload` counts *any* ```` ```mermaid ```` fence toward `Section.Diagrams`, even with broken syntax, and halves `raw_score` (`0.5` factor) mechanically. Validate with whatever local script or renderer is available. Report both `raw_score` and attenuated `score`, and state plainly when syntax or visual rendering could not be verified.

### Re-measure to Verify (Max 2–3 Passes)

Save the revised Markdown (or write to a temporary file if drafting in chat) and re-run `sesame-street-reader cogload --json`. Compare against baseline:

1. Confirm posture-relevant metrics moved in the intended direction.
2. Check for unintended regressions, especially spikes in MSL, MLTU, Action Density, or List-as-Prose after restructuring.
3. Interpret structural and per-block metrics honestly (**Paragraph Length**, **Entity / Layer Churn**, **Prose Comparison**, **Diagrammable Prose Density**):
   - Splitting paragraphs into one-sentence bullets lowers block averages mechanically.
   - Adding a diagram halves a Section's `diagrammable_prose` score (`0.5` factor) even if prose is unchanged.
   - Check `raw_score`, axis counts, and actual prose clarity rather than treating a lower headline score as proof by itself.
4. Stop after **2–3 passes** once the document fits the requested posture. Avoid over-polishing or sacrificing clarity to chase a number.

## Step 4: Report Results Clearly

Deliver all four items:

1. **The revised document** (or diagnostic findings in Diagnose mode).
2. **A before/after metric delta table** for the measured document (omit "before" when drafting from scratch). Show unavailable or `too short` statuses honestly.
3. **Key trade-offs, diagram validation status, and exposed gaps:**
   - Note Immutable Terms kept intact or technical lists intentionally left inline.
   - Call out missing side-by-side evaluations (`Not stated` cells) uncovered by Markdown table conversion.
   - For each added diagram, state whether syntax and visual rendering were verified. Note that a lower `cogload` score alone does not prove a Mermaid fence renders cleanly.
4. **Optional Vocabulary Set suggestions:** If missing domain terms inflated Nominalization Density, MTLD, or Entity / Layer Churn, *suggest* specific `immutable`, `[canonical]`, or `[entities]` entries for `.sesame-street-reader/vocabulary/`. Never modify Vocabulary Set files silently.
