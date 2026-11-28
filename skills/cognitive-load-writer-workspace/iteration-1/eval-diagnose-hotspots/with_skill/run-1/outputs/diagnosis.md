# Cognitive-Load Diagnosis: `testdata/l2sca/03-quarterly-planning-memo.md`

- **Workflow Mode**: Diagnose only (source file unmodified)
- **Audience Persona**: Engineering implementer (fact-preserving — every priority, owner, metric, timebox, dependency, and escalation rule must stay intact)
- **Reading Load Posture**: Evaluated for engineering review (defaulting to balanced working prose, with low-bandwidth / scannable levers called out where obligations are buried)
- **Active Vocabulary Sets**: Only the built-in `engineering` set (`built-in/engineering.toml`, `mode: append`: 24 Immutable Terms, 7 Identifiers, 0 Canonical Preferred Terms, 0 Entities, 0 entity ignores). No user or repo `.sesame-street-reader/vocabulary/` sets are loaded.
- **Tool Availability**: All 11 Cognitive Load Metrics ran cleanly via `sesame-street-reader cogload --json` (`status: "ok"`, both spaCy and GLiNER active, `0` untagged sentences, `0` fragments excluded).

---

## 1. Baseline Measurement

### Document Summary (`368` words, `18` sentences, `1` untitled Section, `5` Prose Blocks)

| Cognitive Load Metric | Baseline Value | Status | Basis & Measured Hotspot |
| --- | ---: | --- | --- |
| **Mean Sentence Length (MSL)** | **20.44** | `ok` | `368` words across `18` sentences |
| **Flesch-Kincaid Grade Level** | **10.60** | `ok` | `568` syllables in `368` prose words (`18` sentences) |
| **Max Sentence Length** | **32 words** | `ok` | **Line 3, S3**: *"Next quarter the order team will own a reliability budget, expressed as failed checkouts per week, and will spend its first three weeks on the failover follow-ups before it starts new features."* |
| **Paragraph Length** (mean / max) | **73.60 / 79 words** | `ok` | `5` Prose Blocks (`63`, `73`, `76`, `77`, `79` words); longest at **Line 9** (*"We are deliberately not requesting a headcount increase..."*) |
| **MTLD (Lexical Diversity)** | **95.66** | `ok` | `368` eligible words |
| **Nominalization Density** | **3.53%** | `ok` | `13` of `368` words (`0` exempt); top: `extraction` (4), `reliability` (3), `commitment` (2), `cadence` (1), `decision` (1); densest block **Line 1** (`4.76%`: `commitment`, `extraction`, `decision`) |
| **Mean T-Unit Length (MLTU)** | **13.63** | `ok` | `27` T-Units across `18` sentences (`1.50` T-Units/sentence) |
| **Clauses per T-Unit** | **1.52** | `ok` | `41` Clauses in `27` T-Units; densest **`3` Clauses** at **Line 1, S3**: *"the rest moved forward because it depended on the billing extraction that the architecture decision described"* |
| **Requirement / Action Density** | **1.89** | `ok` | `34` Action Units total; densest **`4` Action Units** at **Line 1, S3**: *"We finished roughly three quarters of the planned work, and the rest moved forward because it depended on the billing extraction that the architecture decision described."* |
| **List-as-Prose / Enumeration Density** | **11.11%** | `ok` | `2` of `18` sentences (`2` Inline Enumerations), both in **Line 7**; densest **`1` enumeration (3 items)** at **Line 7, S3**: *"Each team that owns a dataset will publish a short description of its fields, its consumers and its retention rules."* |
| **Entity / Layer Churn** (mean ent / max / trans / rate) | **1.20 / 2 / 2 / 1.00** | `ok` | `2` Churn Transitions across the 2 blocks with ≥2 entity-bearing sentences (**Lines 3 & 5**, both rate `1.00`); Lines 1, 7, and 9 are `too short` for transition rate. First-in-document tie-breaker flags **Line 3** as densest entities and most transitions block. |

### Prose Block Breakdown

Because the memo contains **no Markdown headings**, `cogload` sees a single untitled `Section` (Line 1). Inspecting `blocks[]` reveals where each bottleneck actually concentrates:

| Block (Line) | Topic | Words | Sentences (Avg Words) | Nom. Density | Action Density (Mean / Max / Total) | Inline Enumerations | Entities & Transitions |
| --- | --- | ---: | ---: | ---: | ---: | ---: | --- |
| **Block 1 (Line 1)** | Context & Q-1 carryover | 63 | 3 (21.00) | **4.76%** *(max)* | **3.00 / 4** *(max)* / 9 | 0 | 0 (`too short`) |
| **Block 2 (Line 3)** | Priority 1: Order path reliability | 73 | 3 (**24.33**) | 2.74% | 1.67 / 3 / 5 | 0 | **2 ent, 1 trans (1.00)**: `order processing` → `failover follow-up` |
| **Block 3 (Line 5)** | Priority 2: Billing services throughput | 76 | 4 (19.00) | 3.95% | 2.00 / 3 / 8 | 0 | **2 ent, 1 trans (1.00)**: `billing service` → `pipeline` |
| **Block 4 (Line 7)** | Priority 3: Data ownership docs | 77 | 4 (19.25) | 2.60% | 1.25 / 2 / 5 | **2** *(100% of doc)* | 0 (`too short`) |
| **Block 5 (Line 9)** | Staffing & scope guardrails | **79** *(max)* | 4 (19.75) | 3.80% | 1.75 / 3 / 7 | 0 | 2 ent (`extraction`, `reliability work` in S2), 0 trans (`too short`) |

---

## 2. Biggest Cognitive-Load Bottlenecks for an Engineering Reader

Overall readability (`Flesch-Kincaid Grade 10.60`, `Nominalization Density 3.53%`) is not obstructed by academic jargon. Instead, working-memory friction for an engineering reader comes from **four structural and syntactic bottlenecks**:

1. **Flat, unheaded structure with uniform 63–79 word Prose Blocks (`1` untitled Section; `73.60` words/block mean)**
   - Five distinct topics—and two unrelated governance rules inside Block 5—sit as five nearly identical paragraphs with no headings, lists, or visual separation between **context/rationale** ("why we chose this") and **engineering commitments/constraints** ("what teams must build, defer, or escalate").
   - An engineer checking what applies to their team or how scope exceptions work has to scan every paragraph linearly.

2. **Compound and nested sentences packing multiple clauses and obligations (`MSL 20.44` vs. `MLTU 13.63`; `Clauses/T-Unit 1.52`; `Action Density 1.89`, peak `4`)**
   - The gap between `MSL` (`20.44`) and `MLTU` (`13.63`) shows `27` T-Units squeezed into `18` sentences (`1.50` T-Units per sentence). Half the memo glues two independent clauses together with `, and`, `, but`, or `, so`, then layers subordinate clauses (`because`, `before`, `unless`, `while`, `that`) on top.
   - Four of the five paragraphs contain a 26–32 word sentence (`32w` at Line 3 S3, `31w` at Line 3 S2, `30w` at Line 7 S4, `28w` at Line 9 S2, `26w` at Line 1 S3), and six of the 18 sentences carry `3–4` Action Units.

3. **Critical engineering gates and deliverables buried inside prose**
   - **Sequencing gate** (Line 3, S3): the 3-week feature freeze for the order team is attached to the end of a 32-word sentence defining a reliability budget.
   - **Release-process changes + roadmap trade-off** (Line 5, S3–S4): two pipeline deliverables and a product-leadership cadence ask sit across two 23-word, 3-action sentences.
   - **Deliverable checklist** (Line 7, S3): the 3 required sections of each dataset doc (`fields`, `consumers`, `retention rules`) are hidden in an Inline Enumeration.
   - **Scope freeze & escalation rule** (Line 9, S4): the exception policy (`blocks a customer commitment` + `my sign-off`) is tacked onto the end of the headcount paragraph.

4. **Terminology drift inflating lexical diversity (`MTLD 95.66`) and obscuring system boundaries (`Entity Churn 1.20 / 1.00`)**
   - Recurring systems and workstreams shift names across blocks: `order path` vs. `order processing` vs. `order team`; `billing extraction` vs. `extraction`; `billing services` vs. `their services` vs. `payment path`; `headcount increase` vs. `more people`.
   - For an engineer, it is immediately ambiguous whether `payment path` (Line 5, S3) is the same surface as `billing services` (Line 5, S1) or a separate checkout/payment surface.
   - Note also a measurement caveat: `Entity / Layer Churn` reports only `max 2` entities/block largely because no `[entities]` Vocabulary Set is configured yet—GLiNER detects ad-hoc phrases (`failover follow-up`, `extraction`, `reliability work`) while missing actual teams and systems (`order team`, `payment path`, `platform group`, `product leadership`). Even so, both entity-bearing blocks (`Lines 3 & 5`) switch Primary Entity on 100% of adjacent pairs (`rate: 1.00`).

---

## 3. Priority Order: What to Tackle First and Why

Tackle the memo in this sequence to get the biggest reduction in working-memory load for engineers with minimal churn:

### Priority 1 — Document Structure (All 5 Blocks, Lines 1–9)
- **What to target**: The single untitled Section (`5` uniform `63–79` word blocks).
- **Why first**: Adding concise topic headings (e.g., *Q-1 Carryover*, *Priority 1: Order Path Reliability*, *Priority 2: Billing Services Throughput*, *Priority 3: Data Ownership Documentation*, *Staffing*, and *Scope & Exceptions*) immediately unlocks scanning by team/topic and exposes per-section `cogload` metrics before any sentence-level tuning.
- **Editing lever**: Separate *why* (context/rationale) from *what* (obligations, metrics, dates, gates) inside each section.
- **Avoid the Bullet-Packing Trap**: Do not turn paragraphs into long bold-label bullets joined by semicolons or comma chains—that shrinks Paragraph Length while driving MSL, FK Grade, MLTU, Action Density, and List-as-Prose *up*. Every bullet or split sentence should hold one clear thought or obligation and end in a period.

### Priority 2 — Block 2 (Line 3: Priority 1 — Order Path Reliability)
Block 2 has the **highest average sentence length (`24.33` words/sentence)**, the **document's longest sentence (`32` words)**, the **second-longest sentence (`31` words)**, and a **`1.00` Entity Churn transition rate**.

- **Sentence to tackle first — Line 3, S3 (`32` words [Doc Max], `3` Action Units)**:
  > *"Next quarter the order team will own a reliability budget, expressed as failed checkouts per week, and will spend its first three weeks on the failover follow-ups before it starts new features."*
  - **Why**: Packs three separate engineering facts into one 32-word sentence: (1) budget ownership, (2) the metric definition (`failed checkouts per week`), and (3) a hard 3-week sequencing gate before new feature work.
  - **Lever**: Split into 2–3 short sentences or single-obligation bullets (lowers Max Sentence Length, MSL, MLTU, and Action Density).
- **Sentence to tackle second — Line 3, S2 (`31` words [2nd longest], `2` Action Units, Entity `order processing`)**:
  > *"Over the last two quarters, order processing caused more customer complaints than any other area, and the database failover review showed that our recovery steps had never been tested under load."*
  - **Why**: Glues two independent risk findings (customer complaint volume vs. untested failover recovery under load) at `, and`, then jumps from `order processing` to `failover follow-up` in S3.
  - **Lever**: Split at `, and` into two rationale sentences, and keep the failover review finding directly adjacent to the failover follow-up commitment.

### Priority 3 — Block 1 (Line 1: Context & Carryover)
Block 1 hits **three document-level peaks at once**: highest Action Density (**`3.00` mean, `4` max**), densest Clause embedding (**`3` Clauses in one T-Unit**), and highest Nominalization Density (**`4.76%`**: `commitment`, `extraction`, `decision`).

- **Sentence to tackle first — Line 1, S3 (`26` words, `4` Action Units [Doc Max], `3` Clauses in 1 T-Unit [Doc Max])**:
  > *"We finished roughly three quarters of the planned work, and the rest moved forward because it depended on the billing extraction that the architecture decision described."*
  - **Why**: The second T-Unit nests three finite Clauses (*moved forward* → *because it depended on* → *that the architecture decision described*), forcing the reader to parse two layers of subordination to extract a simple dependency fact.
  - **Lever**: Split the Q-1 completion rate from the carryover reason, and flatten the nested relative clause (*"that the architecture decision described"* → link/name the ADR directly or state actively). Cuts Clauses/T-Unit, Action Density, and `decision` nominalization.
- **Sentence to tackle second — Line 1, S2 (`20` words, `3` Action Units)**:
  > *"The planning process began with a review of the commitments we made last quarter, and most of them carried over."*
  - **Why**: Abstract subject (*"The planning process"*) + nominalized phrase (*"a review of the commitments"*) + compound clause.
  - **Lever**: Use an explicit actor and active verb (*"We reviewed last quarter's commitments..."*) and split or tighten the carryover point.

### Priority 4 — Block 5 (Line 9: Staffing & Scope Guardrails)
Block 5 is the **longest Prose Block in the memo (`79` words)** and silently merges **two unrelated policies** (headcount/onboarding capacity vs. scope freeze & exception sign-off).

- **Sentence to tackle first — Line 9, S4 (`20` words, `3` Action Units)**:
  > *"Work outside these three priorities will wait unless it blocks a customer commitment, and any such exception needs my sign-off."*
  - **Why**: High-impact engineering governance rule (default-defer + `unless` condition + approval gate) buried at the very end of a staffing paragraph.
  - **Lever**: Extract into its own short *Scope & Exceptions* block/subsection and split the exception trigger from the sign-off requirement (cuts Block 5 Paragraph Length and reduces Action Density per sentence).
- **Sentence to tackle second — Line 9, S2 (`28` words [4th longest], `2` Action Units, `2` Entities)**:
  > *"Two engineers are joining from the platform group, and that is as much as we can absorb while the extraction and the reliability work are still in progress."*
  - **Why**: Compound sentence + trailing `while` clause combining a staffing fact with a bandwidth constraint referencing two active streams.
  - **Lever**: Split at `, and` so the onboarding headcount stands cleanly apart from the capacity constraint.

### Priority 5 — Block 3 (Line 5: Priority 2 — Billing Services Throughput)
Block 3 has the **second-highest Action Density (`2.00` mean, `8` total)**, **second-highest Nominalization Density (`3.95%`)**, and a **`1.00` Churn Transition rate** (`billing service` → `pipeline`).

- **Sentence to tackle first — Line 5, S3 (`23` words, `3` Action Units, Entity `pipeline`)**:
  > *"We will move the remaining manual release steps into the pipeline and remove the release window that still applies to the payment path."*
  - **Why**: Combines two distinct engineering deliverables (automating manual steps + removing a release window) and switches naming from `billing services` (S1) to `payment path` (S3) without clarifying their relationship.
  - **Lever**: Split into two concrete deliverables (bullets or standalone sentences) and explicitly align or disambiguate `billing services` vs. `payment path`.
- **Sentence to tackle second — Line 5, S4 (`23` words, `3` Action Units)**:
  > *"This work does not produce a visible feature, so we are asking product leadership to accept a slower feature cadence for the quarter."*
  - **Why**: Combines a technical scope expectation with a cross-functional ask in a single compound sentence.
  - **Lever**: Split cause and stakeholder expectation (or pull the cadence trade-off out clearly) so engineers know what product alignment is being requested.

### Priority 6 — Block 4 (Line 7: Priority 3 — Data Ownership Documentation)
Block 4 is the **second-longest Prose Block (`77` words)** and holds **100% of the memo's List-as-Prose / Inline Enumerations (`2` of `2`, `11.11%` doc-wide)**.

- **Sentence to tackle first — Line 7, S3 (`20` words, `2` Action Units, `1` Inline Enumeration [3 items — Doc Max])**:
  > *"Each team that owns a dataset will publish a short description of its fields, its consumers and its retention rules."*
  - **Why**: The 3-part deliverable specification is hidden inside prose, making it easy for dataset owners to omit one item when writing docs.
  - **Lever**: Convert *"its fields, its consumers and its retention rules"* into a 3-item bulleted checklist under the owning-team obligation (eliminates List-as-Prose while keeping `retention` intact).
- **Sentence to tackle second — Line 7, S4 (`30` words [3rd longest], `2` Action Units, `1` Inline Enumeration)**:
  > *"The work is modest, but it is the cheapest way to prevent the kind of drift we found during the extraction, and it gives new engineers a place to start."*
  - **Why**: A 30-word 3-way coordinated chain (`but ... and ...`) that triggers the memo's second Inline Enumeration and mixes effort estimate, drift prevention, and onboarding value.
  - **Lever**: Split into two concise sentences separating effort/drift prevention from onboarding value.

---

## 4. Key Trade-Offs to Preserve When Editing

- **Keep every engineering requirement intact**: Preserve the reliability budget unit (`failed checkouts per week`), the `first three weeks` failover gate, the billing-extraction ADR dependency, the CI/CD + payment-path release-window removal, the 3 dataset-doc elements (`fields`, `consumers`, `retention rules`), the `two engineers from the platform group`, the next-cycle headcount criterion (`throughput numbers from this quarter`), and the exception gate (`blocks a customer commitment` + author `sign-off`).
- **Respect built-in Immutable Terms**: `throughput` (Lines 5, 9) and `retention` (Line 7) are already Immutable Terms in `built-in/engineering.toml`—keep them verbatim.
- **Do not over-optimize Nominalization Density**: At `3.53%` (`13` words), nominalizations are *not* the main bottleneck. Seven of the 13 hits are `extraction` (4) and `reliability` (3), which are legitimate domain/program nouns here. Only convert nominalizations where active verbs directly clarify ownership or cut wordiness (e.g., *"review of the commitments we made"*, *"documentation of data ownership"*, *"architecture decision described"*).
- **Clarify rather than blindly merge system names**: Before collapsing `order path` / `order processing` or `billing services` / `payment path` to reduce `MTLD` (`95.66`), confirm with the author whether each pair names the same system or distinct components—never erase a real architectural boundary to chase a lower MTLD score.

---

## 5. Optional Vocabulary Set Suggestions (Not Applied)

No Vocabulary Set files were modified. If the team measures planning memos and engineering docs regularly with `sesame-street-reader`, adding a repo-level `.sesame-street-reader/vocabulary/org.toml` (or extending `engineering.toml`) would sharpen future `cogload` diagnostics:

```toml
# Suggested additions for .sesame-street-reader/vocabulary/org.toml
immutable = [
  "reliability",
]

[canonical]
# Only add pairs confirmed to refer to the same concept/system
# (note: a term cannot appear in both `immutable` and `[canonical]`):
"billing extraction" = ["the extraction", "extraction"]
"order path" = ["order processing"]

[entities]
"Order Path" = ["order path", "order processing"]
"Order Team" = ["order team"]
"Billing Services" = ["billing services"]
"Payment Path" = ["payment path"]
"Release Pipeline" = ["pipeline"]
"Platform Group" = ["platform group"]
"Product Leadership" = ["product leadership"]

entity_ignore = [
  "failover follow-up",
  "reliability work",
  "extraction",
]
```

**Why this helps**:
- `immutable` prevents fixed engineering domain terms (`reliability`, or `extraction` if preferred over `[canonical]` normalization) from inflating Nominalization Density.
- `[canonical]` keeps MTLD focused on true synonym drift rather than shorthand references.
- `[entities]` + `entity_ignore` lets `Entity / Layer Churn` track real system and team handoffs instead of GLiNER falling back to ad-hoc workstream noun phrases.
