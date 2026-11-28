# Cognitive-Load Diagnosis: `testdata/l2sca/03-quarterly-planning-memo.md`

**Scope:** Diagnostic assessment only (no rewrites applied). Measurements come from `sesame-street-reader cogload --json` run on the full document and per paragraph, paired with structural and semantic analysis for an engineering reader.

---

## 1. Executive Summary

At first glance, the document looks short and manageable: **368 words, 18 sentences, 5 paragraphs**. Its headline averages (`Mean Sentence Length 20.44`, `Flesch-Kincaid Grade 10.60`, `Mean T-Unit Length 13.63`) look only moderately elevated—**because four short 8–10 word topic sentences mask sharp local spikes right where engineering commitments, sequencing gates, and escalation rules live.**

For an engineering reader trying to answer *"What are our priorities, what is my team obligated to do, what is blocked, and what is out of scope?"*, cognitive load clusters into four failure modes:

1. **Zero visual hierarchy (`Sections: 1 (untitled)`, 0 headings, 0 lists):** Five uniform 63–79 word paragraphs fuse priority labels, historical rationale, concrete deliverables, and hard constraints into a single linear wall of prose.
2. **High-density commitment sentences hidden behind simple openers:** Five sentences run **26–32 words**, stacking **2–4 action units** and up to **3 clauses per T-unit** (most acutely in **Paragraph 2 / Line 3** and **Paragraph 1 / Line 1**).
3. **Buried governance, sequencing, and cross-team trade-offs:** Operational rules—a 3-week feature freeze for the order team (Line 3), an unconfirmed feature-cadence slowdown ask to product leadership (Line 5), a cross-team dataset documentation spec (Line 7), and a blanket scope freeze with sign-off escalation (Line 9)—are tucked at the tail ends of compound sentences or misfiled under unrelated topics.
4. **Extraneous referential & logical friction:** An immediate apparent contradiction in Paragraph 1 (*"most of them carried over"* vs. *"We finished roughly three quarters... and the rest moved forward"*), unlinked external artifacts (*"the architecture decision"*, *"the database failover review"*), and drifting system terminology (*"order path"* / *"order processing"* / *"failed checkouts"*; *"billing services"* / *"payment path"*).

---

## 2. Quantitative Baseline (`sesame-street-reader cogload`)

### Document-Level Metrics

| Metric | Value | Basis / Hotspot |
| --- | ---: | --- |
| Words / Sentences | `368` / `18` | 5 prose blocks, `Sections: 1 (untitled)` |
| Mean Sentence Length (MSL) | `20.44` | Skewed by 4 short openers (8–10w) vs. 5 long sentences (26–32w) |
| Max Sentence Length | `32` | **Line 3 (P2.S3):** *"Next quarter the order team will own a…"* |
| Flesch-Kincaid Grade Level | `10.60` | 568 syllables in 368 prose words; spikes to `12.81` in Line 3 |
| Paragraph Length | `73.60` | 5 blocks (63–79w); longest `79`w at **Line 9 (P5)** |
| MTLD (Lexical Diversity) | `95.66` | 368 eligible words; elevated by terminology drift & generic nouns |
| Nominalization Density | `3.53%` | 13/368 words (`extraction` ×4, `reliability` ×3, `commitment` ×2, `cadence`, `decision`, `payment`, `description`); densest **Line 1 (`4.76%`)** |
| Mean T-Unit Length (MLTU) | `13.63` | 27 T-units; spikes sharply to **`18.25`** in **Line 3 (P2)** |
| Clauses per T-Unit | `1.52` | 41 clauses / 27 T-units; densest **3 clauses** at **Line 1 (P1.S3)** (and **Line 9, P5.S2**) |
| Requirement / Action Density | `1.89` | 34 action units; densest **4 action units** at **Line 1 (P1.S3)** |
| List-as-Prose / Enumeration | `11.11%` | 2/18 sentences (2 enumerations), **both in Line 7 (P4)** |
| Entity / Layer Churn | `1.20 / 1.00` | Mean 1.20 distinct entities (max 2 in Lines 3, 5, 9); 2 transitions (1 in Line 3, 1 in Line 5) |

### Per-Paragraph Hotspot Matrix

*(Computed by running `cogload --json` per paragraph; block-level metrics match full-document output.)*

| Block | Line | Topic | Words | Sents | MSL | Max Sent | FK Grade | MLTU | Clauses / TU (Max) | Nom. % | Action Density (Max) | List-as-Prose | Distinct Entities |
| --- | ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| **P1** | 1 | Context & Carryover | 63 | 3 | 21.00 | 26w | 10.96 | 12.60 | **1.80 (3)** | **4.76%** | **3.00 (4)** | 0.00% | 0 |
| **P2** | 3 | Priority 1: Order Reliability | 73 | 3 | **24.33** | **32w** | **12.81** | **18.25** | 1.50 (2) | 2.74% | 1.67 (3) | 0.00% | **2** (1 trans.) |
| **P3** | 5 | Priority 2: Billing Throughput | 76 | 4 | 19.00 | 23w | 10.14 | 12.67 | 1.33 (2) | 3.95% | 2.00 (3) | 0.00% | **2** (1 trans.) |
| **P4** | 7 | Priority 3: Data Ownership | 77 | 4 | 19.25 | 30w | 9.08 | 12.83 | 1.50 (2) | 2.60% | 1.25 (2) | **50.00%** | 0 |
| **P5** | 9 | Staffing & Scope Policy | **79** | 4 | 19.75 | 28w | 10.48 | 13.17 | 1.50 (**3**) | 3.80% | 1.75 (3) | 0.00% | **2** |

---

## 3. Prioritized Triage: What to Tackle First and Why

Below is the exact remediation order, ranked by working-memory reduction and operational clarity for an engineering reader.

### Tackle 1 — Document-Wide Structure & Information Architecture (Lines 1–9)
- **What is broken:** All 368 words sit in a single untitled section of five 63–79 word paragraphs. Every paragraph blends four distinct information types: (a) topic/priority header, (b) historical problem statement, (c) next-quarter action/deliverable, and (d) constraints/trade-offs.
- **Why tackle this first:** Sentence-level edits inside flat prose will still force an engineer to read linearly to locate their team's obligations or the scope-freeze rule. Adding section headings (e.g., Context, Priorities 1–3, Staffing, Scope & Exceptions) and separating *deliverables/constraints* from *rationale* immediately drops Paragraph Length well below `73.60` words and creates scannable landmarks before you rewrite a single sentence.

### Tackle 2 — Paragraph 2, Sentences 2 & 3 (Line 3: Priority 1 — Order Path Reliability)
- **Why this is the #1 prose hotspot:** Paragraph 2 owns the worst **Mean Sentence Length (`24.33`)**, **Max Sentence Length (`32w`)**, **Flesch-Kincaid Grade (`12.81`)**, and **Mean T-Unit Length (`18.25` — ~40% heavier than every other paragraph)**. After a 10-word opener, it hits the reader with two back-to-back marathon sentences totaling 63 words (86% of the paragraph), while switching entities mid-block (`order processing` → `failover follow-up`).
- **Sentence to fix first — P2.S3 (Line 3, 32 words, 3 action units — Document Max Sentence Length):**
  > *"Next quarter the order team will own a reliability budget, expressed as failed checkouts per week, and will spend its first three weeks on the failover follow-ups before it starts new features."*
  - **Cognitive bottleneck:** Packs **three operational commitments + an inline metric definition + a hard sequencing gate** into one sentence:
    1. Ongoing metric ownership (a reliability budget defined as failed checkouts/week—with no target threshold stated).
    2. A 3-week execution commitment (failover follow-ups).
    3. A feature-work freeze/gate (*"before it starts new features"*) buried in the trailing temporal clause.
  - **Engineering risk:** A reader skimming for deliverables can miss the 3-week feature gate or conflate the ongoing SLO budget with the 3-week failover milestone.
- **Sentence to fix second — P2.S2 (Line 3, 31 words, 2 action units, 2-clause T-unit):**
  > *"Over the last two quarters, order processing caused more customer complaints than any other area, and the database failover review showed that our recovery steps had never been tested under load."*
  - **Cognitive bottleneck:** Chains two independent evidence sources—customer support volume and an unlinked post-incident/failover review—into one 31-word compound sentence, shifting focus from `order processing` to database recovery testing mid-sentence. Also shifts terminology across the paragraph (`order path` → `order processing` → `failed checkouts`).

### Tackle 3 — Paragraph 1, Sentences 2 & 3 (Line 1: Context & Carryover)
- **Why this is the #2 prose hotspot:** Paragraph 1 has the **highest Requirement/Action Density (`3.00` mean, `4` max)**, **highest Clauses per T-Unit (`1.80`, max `3`)**, and **highest Nominalization Density (`4.76%`: `commitment`, `extraction`, `decision`)** in the memo. Worse, it imposes an immediate **semantic contradiction** before the reader even reaches Priority 1.
- **Sentence to fix first — P1.S3 (Line 1, 26 words, 4 action units, 3-clause T-unit — Document Densest Clause & Action Sentence):**
  > *"We finished roughly three quarters of the planned work, and the rest moved forward because it depended on the billing extraction that the architecture decision described."*
  - **Cognitive bottleneck:** Stacks **4 action units** and a **3-clause nested dependency chain** (*the rest moved forward* ← *because it depended on the billing extraction* ← *that the architecture decision described*), relying on two nominalizations (`extraction`, `decision`) and an unanchored reference (*"the architecture decision"*). The reader must mentally parse completion rate, carryover scope, causal blocker, and an unnamed ADR in a single breath.
- **Sentence to fix second — P1.S2 (Line 1, 20 words, 3 action units) vs. P1.S3:**
  > *"The planning process began with a review of the commitments we made last quarter, and most of them carried over."*
  - **Cognitive bottleneck (logical friction):** S2 states *"most of them carried over"*, yet S3 immediately states *"We finished roughly three quarters of the planned work, and the rest moved forward"* (~25% carried over, not "most"). Whether *"commitments"* means multi-quarter initiatives while *"planned work"* means quarterly deliverables is never explained—forcing engineers to stop and re-read Paragraph 1 to resolve the apparent contradiction.

### Tackle 4 — Paragraph 5, Sentences 4 & 2 (Line 9: Staffing & Buried Scope-Freeze Policy)
- **Why this is the #3 prose hotspot:** Paragraph 5 is the **longest block (`79` words)**, carries the memo's **second 3-clause T-unit**, has elevated **Nominalization Density (`3.80%`)**, and **hides a binding organizational scope-governance rule inside a headcount paragraph**.
- **Sentence to fix first — P5.S4 (Line 9, 20 words, 3 action units):**
  > *"Work outside these three priorities will wait unless it blocks a customer commitment, and any such exception needs my sign-off."*
  - **Cognitive bottleneck:** This is the memo's sole **scope-freeze and escalation policy** (default deferral + exception criterion + approval gate), yet it sits unmarked at the very end of a paragraph whose topic sentence is *"We are deliberately not requesting a headcount increase this quarter."* An engineer who skips staffing paragraphs misses the escalation policy completely. It also packs 3 conditional/governance actions and leaves *"my sign-off"* unattributed.
- **Sentence to fix second — P5.S2 (Line 9, 28 words, 2 action units, 3-clause T-unit, 2 entities):**
  > *"Two engineers are joining from the platform group, and that is as much as we can absorb while the extraction and the reliability work are still in progress."*
  - **Cognitive bottleneck:** A 28-word sentence containing a **3-clause T-unit** (*that is as much as we can absorb while the extraction and the reliability work are still in progress*), referencing two parallel workstreams through abstract nominalizations (`extraction`, `reliability`) and an ambiguous referent (*"that"*). Separating capacity math from the onboarding constraint—and splitting Sentence 4 into its own "Scope & Exceptions" section—immediately removes both structural misfiling and clause nesting.

### Tackle 5 — Paragraph 3, Sentences 3 & 4 (Line 5: Priority 2 — Billing Services Throughput)
- **Why this is the #4 prose hotspot:** Paragraph 3 has the **second-highest Action Density (`2.00` mean; two back-to-back 3-action sentences)**, **second-highest Nominalization Density (`3.95%`: `cadence`, `extraction`, `payment`)**, and a `1.00` entity transition rate (`billing service` → `pipeline`).
- **Sentences to fix — P3.S3 & P3.S4 (Line 5, 23 words & 3 action units each):**
  > **P3.S3:** *"We will move the remaining manual release steps into the pipeline and remove the release window that still applies to the payment path."*
  > **P3.S4:** *"This work does not produce a visible feature, so we are asking product leadership to accept a slower feature cadence for the quarter."*
  - **Cognitive bottlenecks:**
    - **Scope/system ambiguity in P3.S3:** Shifts from *"billing services"* (S1) to *"payment path"* (S3) without stating whether the payment path is a subset of billing services or a separate system, and combines two distinct CI/CD deliverables (automating manual steps + eliminating a deployment freeze window) under an unnamed *"We"*.
    - **Unconfirmed trade-off in P3.S4:** Buries a major cross-functional dependency—asking product leadership to accept reduced feature velocity—at the end of a delivery paragraph. Engineers need to know whether this trade-off is *agreed* or *still pending approval*, because it directly governs sprint commitments.

### Tackle 6 — Paragraph 4, Sentences 3 & 4 (Line 7: Priority 3 — Data Ownership Documentation)
- **Why this is lowest urgency (tackle last):** Paragraph 4 has the **lowest Flesch-Kincaid Grade (`9.08`)**, **lowest Nominalization Density (`2.60%`)**, and **lowest Action Density (`1.25`)**, so its core prose is already easier to parse than Paragraphs 1, 2, 3, and 5. However, it accounts for **100% of the document's List-as-Prose / Enumeration Density (`50.00%` of its sentences; `11.11%` document-wide)** and contains the memo's third-longest sentence (`30` words).
- **Sentences to fix — P4.S3 (20w, 1 inline enumeration) & P4.S4 (30w, 1 inline enumeration):**
  > **P4.S3:** *"Each team that owns a dataset will publish a short description of its fields, its consumers and its retention rules."*
  > **P4.S4:** *"The work is modest, but it is the cheapest way to prevent the kind of drift we found during the extraction, and it gives new engineers a place to start."*
  - **Cognitive bottlenecks:**
    - **P4.S3** hides a 3-item deliverable checklist (*fields, consumers, retention rules*) inline inside prose, and omits *where* to publish it and *when* it is due.
    - **P4.S4** appends a 30-word three-part rationale chain (*modest* + *prevents extraction-style drift* + *helps new engineers*) after the action item, diluting the specification.

---

## 4. Cross-Cutting Engineering-Reader Friction (Beyond Syntax)

Even after shortening sentences and adding headings, four cross-cutting sources of extraneous load recur across paragraphs:

| Friction Type | Locations | Why It Costs Working Memory |
| --- | --- | --- |
| **Unlinked external artifacts** | *"the architecture decision"* (L1), *"the database failover review"* (L3), *"the extraction"* (L5, L7, L9) | Forces readers to mentally search for prior docs or remember historical context not provided inline. |
| **Terminology drift (`MTLD 95.66`)** | `order path` / `order processing` / `failed checkouts` (L3); `billing extraction` / `the extraction` (L1, L5, L7, L9); `billing services` / `payment path` (L5) | Automated entity churn reads low (`1.20`) only because entities are phrased generically; engineers still must infer whether different phrases denote the same service boundary or distinct components. |
| **Hidden actors & nominalizations (`3.53%`)** | `extraction` (×4), `reliability` (×3), `commitment` (×2), `cadence`, `decision`, `payment`, `description`; vague *"We"* (L1, L5, L9) and *"my sign-off"* (L9) | Abstract nouns and unattributed pronouns hide explicit DRIs/owners, approvers, and concrete actions. |
| **Underspecified operational contracts** | Reliability budget target (L3), product-leadership approval status (L5), dataset doc location/deadline (L7), exception approver identity (L9) | Leaves engineers with open questions that require follow-up meetings to execute on the memo. |

---

## 5. Recommended Remediation Sequence (Summary)

1. **Restructure the memo first (Lines 1–9):** Introduce explicit headings (`Context`, `Priority 1–3`, `Staffing`, `Scope & Exceptions`) and separate *Context/Why* from *Deliverables/Constraints*.
2. **Decompose Paragraph 2 (Line 3 — P2.S3, then P2.S2):** Break the back-to-back 31w/32w sentences (`FK 12.81`, `MLTU 18.25`); isolate the 3-week feature freeze gate from the ongoing reliability budget, and standardize order-service terminology.
3. **Clarify & unpack Paragraph 1 (Line 1 — P1.S3, then P1.S2):** Resolve the *"most carried over"* vs. *"finished ~3/4"* tension, break the 3-clause / 4-action chain in P1.S3, replace nominalizations with active verbs, and name/link the architecture decision.
4. **Extract scope governance & unpack Paragraph 5 (Line 9 — P5.S4, then P5.S2):** Pull the scope-freeze/exception rule (P5.S4) out of the headcount block into its own visible policy item with an explicit approver, and simplify the 3-clause capacity constraint in P5.S2.
5. **Disambiguate Paragraph 3 (Line 5 — P3.S3 & P3.S4):** Separate pipeline automation from release-window removal, clarify `billing services` vs. `payment path`, and surface the product-leadership cadence ask as an explicit dependency/status.
6. **Convert inline checklist & trim Paragraph 4 (Line 7 — P4.S3 & P4.S4):** Turn the 3-item dataset spec (*fields, consumers, retention rules*) into a short bulleted template with a target location/deadline, and tighten the 30-word rationale in P4.S4.
