# Diagram Rewrites Playbook

Use this playbook when `cogload --json` flags **Diagrammable Prose Density** hotspots — or when `spacy`/`gliner` are unavailable and you spot compounding branching, state lifecycles, or multi-actor handoffs packed into running prose.

---

## 1. When to Diagram (vs. Prose, Bullets, or a Table)

### Trigger Rule

Consider adding a diagram when **either** signal holds in a diagram-free `Section` (`diagrams == 0`):

- **Quantitative signal:** `diagrammable_prose.score > 0` (start with `document.diagrammable_prose.densest_section` and `densest_block`, then scan `sections[]` where `diagrams == 0`).
- **Qualitative signal (when `spacy` or `gliner` is unavailable):** A Prose Block or sibling list group compounds non-linear structure — nested conditionals with retries/fallbacks, a multi-state lifecycle with guards or cycles, or 3+ actors handing work off across steps.

### Axis-to-Grammar Map

Use the dominant `diagrammable_prose` axis counts (`control_flow_units`, `state_transition_units`, `entity_interaction_units`) to pick the smallest Mermaid grammar that fits the primary question:

| Dominant Axis | Structural Pattern in Source Prose | Default Mermaid Grammar |
| --- | --- | --- |
| **Control-Flow Branching & Loops (`CF`)** | Nested `if`/`unless`/`else`, fallback chains, retry/backoff loops, parallel fork/join | `flowchart TD` (or `flowchart LR` only for short, narrow chains) |
| **State Transitions (`ST`)** | Lifecycle states (`from X to Y`, `to <STATE>`, `while <state>` guards, cyclic returns) | `stateDiagram-v2` |
| **Directed Entity Interactions (`EI`)** | Multi-actor turn-taking, request/response handoffs, `A -> B -> C` relays, human ↔ system journeys | `sequenceDiagram` (temporal handoffs) or `flowchart TD` (static topology / fan-out) |

When two axes are strong in the same Section (for example, a multi-actor handoff that also triggers a state transition), pick the grammar that answers the reader's primary question — or split into two focused diagrams instead of forcing one cluttered graphic.

### When NOT to Diagram

Do not add a diagram when a simpler Markdown structure communicates faster:

- **Flat option comparisons or repeated attribute specs** → use a **Markdown table** (the 3×3 rule).
- **Flat 3+ item enumerations without branching or handoffs** → use a **bulleted list**.
- **Simple linear 2–3 step procedures** with no decisions, loops, or cross-actor handoffs → use **numbered steps**.
- **Decorative restatements** that repeat a short, already-clear paragraph without exposing non-linear relationships → leave as prose.

### Reading Load Posture Guidance

- **Low-bandwidth / scannable:** Diagram every diagram-free hotspot (`score > 0`) so readers can see the branching, states, or handoffs in seconds before reading short supporting bullets.
- **Balanced working prose:** Diagram clear hotspots (`densest_section` / `densest_block` and any multi-branch or multi-actor bottleneck) while keeping concise paragraphs for simple prose.
- **Compact / dense reference:** Diagram only severe structural hotspots where nested conditionals, cycles, or multi-actor relays genuinely tangle comprehension; leave mild prose compact.

### Strictly Flat `Section` Placement

`Section` in `cogload` is strictly flat (prose under one heading up to the next heading of any level). A diagram placed under a parent heading does **not** attenuate child subsections. Always place the diagram inside the specific `Section` that owns the diagrammable prose.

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

Run a bounded 3-stage pipeline so diagrams stay evidence-backed, valid, and lean:

1. **Model & Draft (`mermaid-diagram-builder` + `mermaid-base`):**
   - Identify the single question the diagram answers, the reader/posture, and every source-backed fact (never invent nodes, calls, states, or recovery paths; record open questions outside the diagram).
   - Pick the smallest grammar from the Axis-to-Grammar Map above, keep one abstraction level per diagram, and treat **12 nodes** as a split/review trigger.
   - Keep node labels short and scannable; avoid `classDef`, custom colors, or styling tricks until the structure is right.
   - Validate syntax using `mermaid-base`'s `scripts/mermaid_validate.py` (prefer `--full` when `mmdc` is available, or standard stdin validation when `mmdc` is absent).
2. **Visual Refinement (`mermaid-preview-refinement`, only when a renderer is available):**
   - If a local Mermaid renderer or preview surface is already available (do not install tooling without explicit user approval), render, inspect for clipping/crossings/overflow, and run **at most 1–2 refinement rounds** using structural fixes (`LR` → `TD`, shorter labels, `subgraph` grouping, or splitting).
   - If no renderer is available, disclose plainly that syntax was checked (or not checked) and **visual rendering was not verified**.
3. **Target Publishing (`mermaid-publishing`, opt-in when constrained):**
   - Consult `mermaid-publishing` only when the user specifies a constrained target surface (narrow/mobile docs, presentations, print, or exported SVG/PNG assets).

---

## 4. Path B: Mermaid Skills Are NOT Available (Ask-First Fallback)

If `mermaid-diagram-builder` is absent from your available skills:

- **Unless the user already specified a diagram format in their prompt** (for example, *"add Mermaid diagrams"* or *"use ASCII diagrams only"*), **pause and ask the user** which option they prefer for the flagged Section(s):
  1. **Best-effort Mermaid** using the compact guardrails below.
  2. **`cogload`-valid ASCII art** in a `text`/`ascii` fenced block.
  3. **Prose-only simplification** (untangle conditionals, state clauses, and actor handoffs into crisp single-obligation sentences and bullets without adding a diagram).

### Option 1: Compact Best-Effort Mermaid Guardrails

When the user picks best-effort Mermaid (or already requested Mermaid):

- Start line 1 with the exact diagram declaration (`flowchart TD`, `stateDiagram-v2`, or `sequenceDiagram`).
- Use valid alphanumeric/underscore node IDs (never hyphens, dots, or leading digits) and quote labels containing parentheses, colons, or punctuation: `Retry{"Retries < 3?"}`, `Clear["Return 401 and\nclear cookie"]`.
- Keep one abstraction level and ≤ 12 nodes; prefer `flowchart TD` for narrow viewports; omit decorative `classDef` styling.
- Model only facts explicitly stated in the source — never fabricate missing fallback branches or intermediate services.
- **Validate with whatever local renderer or linter is already available** (for example `mmdc` if installed on `PATH`, without installing new packages).
- **Mandatory honesty disclosure:** `cogload` counts *any* ` ```mermaid ` fenced block toward `Section.Diagrams` even if its syntax is broken. State plainly whether syntax and visual rendering were verified, and never treat a lower `cogload` score as proof that the diagram renders cleanly or is factually accurate.

### Option 2: `cogload`-Valid ASCII Art Rules

When the user picks ASCII art (for example for plain-text, email, or terminal docs where Mermaid does not render), place it in an unlabeled, `text`, `txt`, or `ascii` fenced code block that satisfies `cogload`'s diagram detector:

- Include **at least 3 non-empty lines**.
- Use **either** closed box geometry (`+---+` with `|` walls, or matching Unicode top `┌┐`/`╭╮` and bottom `└┘`/`╰╯` corners with `─`/`│` walls) **or** at least **2 non-code flow arrows** (`-->`, `<--`, `==>`, `->`, `<-`, `▼`, `▶`) bounded by whitespace or box characters.
- Avoid patterns `cogload` intentionally rejects as non-diagrams: directory trees (`├──`/`└──` without boxes or arrows), bordered CLI tables (uniform column grids with `+`/`┬`/`┼`/`┴` junctions), and code/log lines containing `;`, `:=`, `{`, `}`, or function signatures `(...) ->`.
- Keep lines narrow (≤ 72 characters) so boxes do not wrap and break alignment.

### Option 3: Prose-Only Simplification

Simplify the source prose without inserting a diagram:

- Split nested conditionals into one explicit condition + outcome per bullet.
- Order state lifecycles chronologically with one transition per bullet (`From X -> Y when ...`).
- Group statements by owning Entity before describing cross-system handoffs.

---

## 5. Dual-Coding, Personas & Honest Delta Reporting

- **Mode 2 (Fact-preserving load reduction):** Treat the diagram as **dual-coding**, not a lossy replacement. Pair every diagram with a one-sentence framing lead-in and concise supporting bullets for any exact thresholds, error codes, guards, or invariants that do not fit cleanly inside node labels so zero requirements are silently dropped.
- **Mode 3 (Audience Persona adaptation):** Match diagram abstraction to the persona's decision context — for example, high-level system ownership and release gates for **Executive / CPTO**, customer-visible flow for **PMM**, and concrete flags, failure modes, and escalation paths for **Support & Operations**.
- **Honest `cogload` delta reporting:** Adding a recognized diagram to a previously diagram-free `Section` multiplies that Section's `diagrammable_prose.raw_score` by **`0.5`** mechanically even if you do not touch a single word of prose, and moving detail out of prose also reduces the Word denominator. In your Step 4 report:
  1. Show both `raw_score` (and axis units) and attenuated `score` / `value` alongside `diagrams` (`0 → 1`) so the user can tell how much came from **prose simplification** versus the **`0.5` section factor**.
  2. State clearly what was validated (syntax verified via `mermaid_validate.py` / `mmdc`, visually rendered, or unverified).
