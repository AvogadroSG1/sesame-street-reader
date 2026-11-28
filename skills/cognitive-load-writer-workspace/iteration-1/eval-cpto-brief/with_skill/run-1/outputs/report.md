# Cognitive Load & Framing Report: CPTO Executive Brief

## Workflow & Reader Intent

- **Workflow mode:** Audience Persona adaptation (Mode 3 — engineering architecture decision record adapted for an executive decision context).
- **Audience Persona:** Executive / CPTO (aligned for Thursday's leadership sync, emphasizing strategic takeaway, ownership rules, open decisions/gates, and key risks).
- **Reading Load Posture:** Low-bandwidth / scannable (short Prose Blocks, one clear thought per sentence with real periods, structured bullets instead of inline lists, consistent terminology, and minimal intra-block entity switching).
- **Active Vocabulary Sets:** Only the built-in `engineering` set (`built-in/engineering.toml`, 24 Immutable Terms, 7 Identifiers, 0 Canonical Preferred Terms, 0 Entities). No `user` or `repo` Vocabulary Sets were active, and `testdata/l2sca/01-architecture-decision.md` was left unmodified.

---

## Baseline Diagnosis (`testdata/l2sca/01-architecture-decision.md`)

All eleven Cognitive Load Metrics ran with full spaCy and GLiNER availability (`status: "ok"`). The source ADR is a single untitled Section of 5 dense paragraphs (384 words, 20 sentences) with several scannability bottlenecks for an executive sync:

- **Walls of text:** Paragraph Length averaged `76.80` words (max `86` words on line 5) with zero headings or bullet structure.
- **Runaway & deeply nested sentences:** Max Sentence Length reached `38` words (line 9, enumerating the three twelve-month review measures inline), and Clauses per T-Unit averaged `1.73` with a `6`-clause peak on line 7 (*"We also agreed that no service would be extracted unless it had an owner who would carry the pager for it, because a service without an owner quickly becomes a second monolith that nobody understands."*).
- **Stacked obligations:** Requirement / Action Density averaged `2.25` Action Units per Sentence, peaking at `5` on line 7.
- **Inline enumerations:** List-as-Prose hit `10.00%` (2 enumerated sentences, including the 3-item list *"invoicing, tax handling or payment retries"* on line 1).
- **High context switching & vocabulary scatter:** Entity / Layer Churn averaged `3.40` distinct entities per Prose Block (max `7` on line 1) with `6` Churn Transitions at a `1.00` transition rate; MTLD was `110.65`.

---

## Before / After Cognitive Load Measurements

Measured with `sesame-street-reader cogload --json` against `testdata/l2sca/01-architecture-decision.md` (before) and `outputs/brief.md` (after):

| Metric | Source ADR (Before) | CPTO Brief (After) | Delta / Notes |
| --- | ---: | ---: | --- |
| Words / Sentences | 384 / 20 | 358 / 26 | -6.8% words; +30% sentences (shorter, single-thought sentences) |
| Mean Sentence Length (MSL) | 19.20 | **13.77** | **-28.3%** |
| Flesch-Kincaid Grade Level | 9.48 | **8.95** | **-0.52 grades** |
| Max Sentence Length | 38 (line 9) | **20** (line 41) | **-47.4%** |
| Paragraph Length (blocks / mean / max) | 5 / 76.80 / 86 | **22 / 16.27 / 30** | **-78.8%** mean; **-65.1%** max |
| MTLD (Lexical Diversity) | 110.65 (`ok`) | **75.28** (`ok`) | **-32.0%** (consistent domain terms) |
| Nominalization Density | 3.39% (13; 0 exempted) | **1.12%** (4; 0 exempted) | **-67.0%** (remaining: `payment` ×3, `action` ×1) |
| Mean T-Unit Length (MLTU) | 14.77 (26 T-units) | **13.11** (19 T-units) | **-11.3%** *(8 short fragments excluded, mostly review-measure list items)* |
| Clauses per T-Unit | 1.73 (max 6, line 7) | **1.21** (max 2, line 13) | **-30.1%** mean; **-66.7%** peak |
| Req / Action Density (mean / max / total) | 2.25 / 5 / 45 | **1.35 / 3 / 35** | **-40.2%** mean; **-40.0%** peak |
| List-as-Prose (% sentences / count) | 10.00% (2 / 2) | **0.00%** (0 / 0) | **-100%** (3-item enumerations converted to bullets) |
| Entity / Layer Churn (mean ent / max / trans / rate) | 3.40 / 7 / 6 / 1.00 (`ok`) | **0.59 / 3 / 0 / `too short`** | **-82.6%** mean entities; **0** transitions (no Prose Block has 2+ entity-bearing sentences) |

### Note on Section-Level `too_short` Statuses

Because the brief is organized into short, scannable sections (22–96 words per section), section-level MTLD reports `too_short` for every section and document-level Entity Churn transition rate reports `too short` (since each Prose Block stays focused on a single entity or topic rather than switching across multiple entity-bearing sentences). Document-level MTLD (`75.28`, `357` eligible words) and all eleven document-level metrics ran normally.

### Iteration Notes (Bounded 3-Pass Loop)

1. **Pass 1** restructured the ADR into CPTO sections and cut Paragraph Length (`76.80 → 15.00`) and Entity Churn (`3.40 → 0.75`), but `cogload --json` caught two regressions: polysyllabic executive filler (*accountability, compatibility, alignment, complexity, frequency*) pushed Flesch-Kincaid Grade up (`9.48 → 10.01`), synonym variation spiked MTLD (`110.65 → 162.21`), and two inline enumerations remained (`6.67%`).
2. **Pass 2** replaced abstract nominalizations with plain active verbs, collapsed the 3-item technical coupling list into an executive-level summary (*"shared tables and drifted field meanings"*), and eliminated List-as-Prose (`0.00%`). Flesch-Kincaid Grade dropped to `7.94` and Nominalization Density to `0.60%`, while MTLD was still slightly above baseline (`123.97`) with `1` remaining Entity Churn transition.
3. **Pass 3 (+ final fidelity polish)** standardized recurring terms (`billing monolith`, `billing service`, `service owner`, `review measures`, `release`) and aligned the Sponsor bullet strictly to the source ADR. This dropped MTLD to `75.28`, kept Entity Churn transitions at `0`, held List-as-Prose at `0.00%`, and avoided the bullet-packing trap (every bullet ends cleanly in periods with max sentence length `20` words).

---

## Persona Framing Decisions & Trade-Offs Preserved

### What Was Emphasized (Executive / CPTO Decision Context)

- **Executive Takeaway:** Front-loaded the strategic choice (staged Year 1 payment-path split over keeping the monolith or a full split), the real goal (independent team release speed, not system simplification), and the twelve-month review gate.
- **Ownership Model:** Separated accountability into four clear roles/rules grounded in the ADR — Sponsor (`platform group`), On-call owner (no extraction without a pager-carrying owner), Database owner (per-service database ownership), and Release owner (independent release pipelines).
- **Open Decisions:** Isolated the twelve-month scope gate and its three review measures as scannable bullets, followed by two concrete leadership-sync decisions that arise directly from gaps in the ADR:
  1. Setting numeric success targets for the three review measures (explicitly noting that the ADR names the measures without setting targets).
  2. Confirming named on-call service owners before approving any future split of invoicing or tax handling.
- **Key Risks and Trade-Offs:** Surfaced the five executive-level exposures: 4x failure surface per user action, hidden-coupling delay risk (anchored in the two months of unplanned compatibility-layer work), ongoing reporting overhead (event stream + read model), orphan-service risk if the owner gate slips, and net system complexity.

### What Was Intentionally Trimmed or Summarized

- Collapsed implementation-level migration mechanics from paragraph 3 (specific foreign-key references into invoicing code, "two reporting jobs reading directly from payment tables", and the narrative about writing down field meanings) into a high-level schedule/coupling risk (*"Shared tables and drifted field meanings forced two months of compatibility-layer work on the payment split"*).
- Collapsed the narrative walkthrough of Option 1 ("better tests and faster builds") into the concise strategic trade-off statement so the CPTO can scan options without wading through rejected-option history.
- Preserved exact factual fidelity: no invented metrics, target dates, team names, or unstated decisions were added.

---

## Optional Vocabulary Set Suggestions

If the team tracks billing architecture docs and executive briefs regularly with `sesame-street-reader`, adding a repo-layer Vocabulary Set under `.sesame-street-reader/vocabulary/` would reduce false-positive nominalizations and make Entity / Layer Churn tracking sharper across documents (not created automatically):

```toml
immutable = [
  "payment",
  "compatibility layer",
  "event stream",
  "read model",
]

[canonical]
"billing monolith" = ["monolith", "old code"]
"billing service" = ["new service", "extracted service"]

[entities]
"Platform Group" = ["platform group"]
"Billing Monolith" = ["billing monolith", "monolith"]
"Payment Path" = ["payment path", "payment split"]
"Invoicing" = ["invoicing"]
"Tax Handling" = ["tax handling"]
```
