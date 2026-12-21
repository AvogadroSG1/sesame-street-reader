# Diagram Rewrites Playbook

Use this playbook when the measurement flags **Diagrammable Prose Density** hotspots. Also use it when `spacy` or `gliner` is unavailable and you spot compounding branching, state lifecycles, or multi-actor handoffs in prose.

---

## 1. When to Diagram (vs. Prose, Bullets, or a Table)

### Trigger Rule

Consider adding a diagram when **either** signal holds in a diagram-free `Section` (`diagrams == 0`):

- **Quantitative signal:** `diagrammable_prose.score > 0`. Start with `document.diagrammable_prose.densest_section` and `densest_block`, then scan `sections[]` where `diagrams == 0`.
- **Qualitative signal (when `spacy` or `gliner` is unavailable):** A Prose Block or sibling list group packs non-linear structure into prose. Watch for nested conditionals with retries or fallbacks, multi-state lifecycles with guards or cycles, or 3+ actors handing work off across steps.

Configured target diffs at `document.targets.diagrammable_prose`, `sections[].targets.diagrammable_prose`, and `blocks[].targets.diagrammable_prose` help locate hotspots. A recognized diagram mechanically applies a `0.5` section factor. Earn each diagram with compounding non-linear structure; never add a decorative diagram solely to improve a target diff.

### Axis-to-Grammar Map

Check the dominant `diagrammable_prose` axis counts (`control_flow_units`, `state_transition_units`, `entity_interaction_units`). Pick the smallest Mermaid grammar that answers the primary question:

| Dominant Axis | Structural Pattern in Source Prose | Default Mermaid Grammar |
| --- | --- | --- |
| **Control-Flow Branching & Loops (`CF`)** | Nested `if`/`unless`/`else`, fallback chains, retry/backoff loops, parallel fork/join | `flowchart TD` (or `flowchart LR` only for short, narrow chains) |
| **State Transitions (`ST`)** | Lifecycle states (`from X to Y`, `to <STATE>`, `while <state>` guards, cyclic returns) | `stateDiagram-v2` |
| **Directed Entity Interactions (`EI`)** | Multi-actor turn-taking, request/response handoffs, `A -> B -> C` relays, human ↔ system journeys | `sequenceDiagram` (temporal handoffs) or `flowchart TD` (static topology / fan-out) |

When two axes are strong in one Section (for example, a multi-actor handoff that also triggers a state transition), pick the grammar that answers the reader's primary question. If both questions matter, split into two focused diagrams instead of one cluttered graphic.

### When NOT to Diagram

Do not add a diagram when a simpler Markdown structure communicates faster:

- **Flat option comparisons or repeated attribute specs** → use a **Markdown table** (the 3×3 rule).
- **Flat 3+ item enumerations without branching or handoffs** → use a **bulleted list**.
- **Simple linear 2–3 step procedures** with no decisions, loops, or cross-actor handoffs → use **numbered steps**.
- **Decorative restatements** that repeat a short, already-clear paragraph without exposing non-linear relationships → leave as prose.

### Reading Load Posture Guidance

| Posture | When to Diagram |
| --- | --- |
| **Low-bandwidth / scannable** | Diagram every diagram-free hotspot (`score > 0`). Readers can scan branches, states, or handoffs in seconds before reading short supporting bullets. |
| **Balanced working prose** | Diagram clear hotspots (`densest_section`, `densest_block`, and multi-branch or multi-actor bottlenecks). Keep concise paragraphs for simple prose. |
| **Compact / dense reference** | Diagram only severe hotspots where nested conditionals, cycles, or multi-actor relays block comprehension. Leave mild prose compact. |

### Strictly Flat `Section` Placement

In the measurement, a `Section` is strictly flat: prose under one heading up to the next heading of any level. A diagram under a parent heading does **not** attenuate child subsections. Place each diagram inside the exact `Section` that owns the diagrammable prose.

---

## 2. Detect Available Mermaid Skills (Concrete Check)

Before writing a diagram, check your **available skills list** (or sibling installed skills directory) for:

- `mermaid-diagram-builder` (required trigger for Path A)
- `mermaid-base` (syntax reference + `scripts/mermaid_validate.py`)
- `mermaid-preview-refinement` (visual render → inspect → refine loop)
- `mermaid-publishing` (target platform, mobile width, and SVG/PNG export rules)

Branch strictly on what you find:

- If **`mermaid-diagram-builder` is available** → follow **Path A**.
- If **`mermaid-diagram-builder` is NOT available** → follow **Path B**.

---

## 3. Path A: Mermaid Skills ARE Available

Run this bounded 3-stage pipeline to keep diagrams source-backed, valid, and lean:

1. **Model & Draft (`mermaid-diagram-builder` + `mermaid-base`):**
   - Identify the single question the diagram answers, the reader/posture, and every source-backed fact. Never invent nodes, calls, states, or recovery paths; record open questions outside the diagram.
   - Pick the smallest grammar from the Axis-to-Grammar Map and keep one abstraction level per diagram. Treat **12 nodes** as a split/review trigger.
   - Keep node labels short and scannable. Omit `classDef`, custom colors, or styling tricks until the structure is right.
   - Validate syntax with `mermaid-base`'s `scripts/mermaid_validate.py` only when the user has approved running it. Use `--full` when `mmdc` is available, or standard stdin validation when `mmdc` is absent.
   - If the user declines mermaid_validate.py, use another validator only with separate approval for this diagram. If no validator is approved, use the Quick Validation Checklist in mermaid-base/SKILL.md. Report the manual check and say you skipped automated validation.
2. **Visual Refinement (`mermaid-preview-refinement`, only when a renderer is available):**
   - Check whether a local Mermaid renderer or preview surface is already installed (do not install tooling without explicit user approval).
   - If a renderer exists, render and inspect for clipping, crossings, or overflow. Run **at most 1–2 refinement rounds** using structural fixes (`LR` → `TD`, shorter labels, `subgraph` grouping, or splitting).
   - If no renderer exists, state plainly whether syntax was checked and note that **visual rendering was not verified**.
3. **Target Publishing (`mermaid-publishing`, opt-in when constrained):**
   - Consult `mermaid-publishing` only when the user specifies a constrained surface (narrow/mobile docs, presentations, print, or exported SVG/PNG assets).

---

## 4. Path B: Mermaid Skills Are NOT Available (Ask-First Fallback)

Follow this rule when `mermaid-diagram-builder` is absent from your available skills. Unless the user already named a diagram format (for example, *"add Mermaid diagrams"* or *"use ASCII diagrams only"*), **pause and ask** which option they prefer for the flagged Section(s):

1. **Best-effort Mermaid** using the compact guardrails below.
2. **Measurement-valid ASCII art** in a `text`/`ascii` fenced block.
3. **Prose-only simplification** using crisp single-obligation sentences and bullets without a diagram.

### Option 1: Compact Best-Effort Mermaid Guardrails

Apply these guardrails when the user picks best-effort Mermaid (or already requested Mermaid):

- Start line 1 with the exact diagram declaration (`flowchart TD`, `stateDiagram-v2`, or `sequenceDiagram`).
- Use alphanumeric/underscore node IDs (no hyphens, dots, or leading digits).
- Quote labels containing parentheses, colons, or punctuation: `Retry{"Retries < 3?"}`, `Clear["Return 401 and\nclear cookie"]`.
- Keep one abstraction level and ≤ 12 nodes. Prefer `flowchart TD` for narrow viewports, and omit decorative `classDef` styling.
- Model only facts stated in the source. Never fabricate fallback branches or intermediate services.
- Validate with whatever local renderer or linter is already installed (such as `mmdc` on `PATH`), without installing new packages.
- **Mandatory honesty disclosure:** The measurement counts *any* ```` ```mermaid ```` fence toward `Section.Diagrams`, even if its syntax is broken. State plainly whether syntax and visual rendering were verified. Never treat a lower score as proof that a diagram renders cleanly or matches the source.

### Option 2: Measurement-Valid ASCII Art Rules

Use ASCII art when the user requests it (such as for plain-text, email, or terminal docs where Mermaid does not render). Place it in an unlabeled, `text`, `txt`, or `ascii` fenced code block that satisfies the diagram detector:

- Include **at least 3 non-empty lines**.
- Keep lines narrow (≤ 72 characters) so boxes do not wrap and break alignment.
- Include **either** valid diagram geometry:
  - Closed box geometry: `+---+` with `|` walls, or matching Unicode top (`┌┐`/`╭╮`) and bottom (`└┘`/`╰╯`) corners with `─`/`│` walls.
  - At least **2 non-code flow arrows** (`-->`, `<--`, `==>`, `->`, `<-`, `▼`, `▶`) bounded by whitespace or box characters.
- Avoid patterns the detector rejects as non-diagrams:
  - Directory trees (`├──`/`└──` without boxes or arrows).
  - Bordered CLI tables (uniform column grids with `+`/`┬`/`┼`/`┴` junctions).
  - Code or log lines containing `;`, `:=`, `{`, `}`, or function signatures `(...) ->`.

### Option 3: Prose-Only Simplification

Simplify the source prose without adding a diagram:

- Split nested conditionals into one condition and outcome per bullet.
- Order state lifecycles chronologically with one transition per bullet (`From X -> Y when ...`).
- Group statements by owning Entity before describing cross-system handoffs.

---

## 5. Dual-Coding, Personas & Honest Delta Reporting

- **Mode 2 (Fact-preserving load reduction):** Treat the diagram as **dual-coding**, not a lossy replacement. Pair every diagram with a one-sentence lead-in and short supporting bullets for exact thresholds, error codes, guards, or invariants that do not fit inside node labels. Zero requirements may be dropped.
- **Mode 3 (Audience Persona adaptation):** Match diagram abstraction to the persona's decision context:
  - **Executive / CPTO:** High-level system ownership and release gates.
  - **PMM:** Customer-visible flow.
  - **Support & Operations:** Concrete flags, failure modes, and escalation paths.
- **Honest delta reporting:** Adding a recognized diagram to a diagram-free `Section` multiplies `diagrammable_prose.raw_score` by **`0.5`** mechanically, even without prose edits. Moving detail out of prose also shrinks the Word denominator. In Step 4:
  1. Report `raw_score`, axis units, attenuated `score` / `value`, and `diagrams` (`0 → 1`). This separates **prose simplification** from the **`0.5` section factor**.
  2. State plainly what was validated (syntax via `mermaid_validate.py` or `mmdc`, visually rendered, or unverified).
