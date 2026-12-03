# Reader Profiles: Reading Load Posture & Audience Persona

Reading accessibility is not one-size-fits-all. Under Universal Design for Learning (UDL), the goal is to make a document work for **any reader at any time**.

`cognitive-load-writer` separates two orthogonal choices:
- **Reading Load Posture:** How hard the prose works a reader's memory.
- **Audience Persona:** What information belongs in the document.

## 1. Reading Load Posture

**Reading Load Posture** is the working-memory demand a reader wants from a Document right now. Neither `sesame-street-reader` nor this skill prescribes a universal target score. The reader decides what they need today, and the thirteen metrics provide directional levers to get there.

Optional **Target Values** from User Preferences and Project Config can guide a Reading Load Posture. The tool ships zero built-in targets, and a live posture or persona request wins. See [`targets-and-preferences.md`](targets-and-preferences.md) for precedence and reporting.

| Posture | When a Reader Wants It | Primary Metric Levers to Pull | Editing Focus |
| --- | --- | --- | --- |
| **Low-bandwidth / scannable** | High-fatigue day, rapid triage, review under time pressure, or unfamiliar domain | Lower **Paragraph Length**, **Mean Sentence Length**, **Max Sentence Length**, **Requirement / Action Density**, **List-as-Prose**, **Entity / Layer Churn**, **Prose Comparison & Pseudo-Table Density**, and **Diagrammable Prose Density**; steady/lower **MTLD** | Short Prose Blocks; one obligation per sentence with real periods; sub-bullets for 3+ item enumerations; Markdown tables for side-by-side option comparisons and repeated attribute specs; focused diagrams (paired with short framing bullets) for diagram-free branching, state-lifecycle, and multi-actor hotspots; group by Entity before cross-system handoffs; plain active verbs over nominalizations |
| **Balanced working prose** | Normal engineering review, design collaboration, or team planning | Moderate **MSL** and **MLTU**; eliminate extreme outliers in **Max Sentence Length**, **Clauses per T-Unit** (densest T-unit), **Action Density** (densest sentence), **Entity Churn**, table-free **Prose Comparison & Pseudo-Table Density**, and diagram-free **Diagrammable Prose Density** | Keep natural paragraph flow where ideas belong together; split only runaway sentences, stacked conditionals, and multi-layer walls of text; convert dense multi-option prose comparisons into Markdown tables; add focused diagrams for clear non-linear hotspots (`densest_section` / `densest_block`); reuse Canonical Preferred Terms |
| **Compact / dense reference** | Experienced reader who explicitly wants tight, information-dense prose without extra vertical sprawl | Accept higher **MSL**, **Paragraph Length**, or **Action Density** where appropriate; still guard against **Entity / Layer Churn**, ambiguous synonym drift (**MTLD**), deeply nested **Clauses per T-Unit**, unreadable pseudo-tables (**Prose Comparison & Pseudo-Table Density**), and severe **Diagrammable Prose Density** hotspots | Tighten wordiness without flattening structural grouping; keep terminology exact and consistent; use compact Markdown tables for multi-attribute options; add a concise diagram only where tangled conditionals, state cycles, or multi-actor relays genuinely block comprehension |

> **Important:** Treat these metrics as directional levers, not pass/fail gates. Always honor the reader's explicit request. For example, if they say *"keep it tight, I just want the tangled conditionals fixed"*, focus on **Clauses per T-Unit** and **Max Sentence Length** instead of splitting every paragraph into short bullets.

## 2. Audience Persona

**Audience Persona** is the reader's role and decision context. Changing the persona intentionally shifts *what content is included, omitted, or reframed*. That scope shift is separate from whether the prose is low-bandwidth or compact.

| Persona | Primary Decision Context | What to Emphasize | What to Trim or Summarize |
| --- | --- | --- | --- |
| **Engineering implementer** | Building, reviewing, or testing the system | Contracts, invariants, edge cases, failure modes, API/schema constraints, completion checks | Keep full technical fidelity; reduce cognitive load through structure rather than omission |
| **Executive / CPTO** | Alignment, ownership, investment, risk, and release gates | Executive takeaway, layer/team ownership, open decisions needed before/during build, key risks and launch gates | Compress total length aggressively: collapse endpoint mechanics, flag names, implementation steps, and background rationale into high-level constraints and decisions |
| **Product Marketing (PMM)** | Positioning, customer value, launch messaging, and scope guardrails | What customers get, parity vs. explicit non-gates, open scope decisions that constrain external claims | Remove internal service names, event schemas, key-vault details, and internal engineering tasks |
| **Support & Operations** | Triaging incidents, checking feature flags, escalating failures | Current rollout state and feature gates, known gaps, common failure modes and what to check, ownership and escalation paths | Omit greenfield design debates and pre-build planning work unless they affect current support behavior |

> **Scope compression:** When adapting an engineering doc for an Executive/CPTO or PMM reader, compress total word count rather than just reformatting detail into shorter bullets. If the brief stays nearly as long as the source spec, it still carries implementation detail the reader does not need.

## Combining the Two Dimensions

Because **Reading Load Posture** and **Audience Persona** are independent, you can combine any pair:

- *"Rewrite this design doc for me—I'm fried today, don't drop any requirements"* → **Engineering implementer** (fact-preserving) + **Low-bandwidth / scannable**.
- *"Turn this delivery plan into a CPTO brief"* → **Executive / CPTO** (scope-shifting) + **Balanced or Low-bandwidth** (default to scannable unless asked otherwise).
- *"I'm writing a support runbook from scratch for on-call triage"* → **Support & Operations** + **Low-bandwidth / scannable** (low Entity Churn and short, single-action checks).
