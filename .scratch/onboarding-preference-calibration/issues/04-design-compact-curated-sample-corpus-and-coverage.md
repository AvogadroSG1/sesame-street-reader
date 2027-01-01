# 04: Design the compact curated sample corpus and cognitive-load coverage

- **ID**: `04`
- **Type**: `grilling`
- **Status**: `closed`
- **Blocked by**: [02: Audit existing example documents and Go-only vs full metric coverage](./02-audit-existing-example-documents-and-metric-coverage.md), [03: Decide calibration evidence model, target derivation math, and reading-posture persistence](./03-decide-calibration-evidence-model-target-math-and-posture-persistence.md)

## Question

Design the compact bundled Curated Sample corpus for Path 2 and the short first-win onboarding demonstration: how many samples, which realistic technical genres/topics, how samples isolate core cognitive-load areas (sentence/clause weight, paragraph length, stacked actions and inline enumerations, entity churn, prose comparisons, diagrammable flows, nominalizations and lexical scatter), how the set stays useful on pure-Go installs (7 metrics) while unlocking richer calibration on full installs (13 metrics), where samples live in the repo/binary (`embed.FS` vs skill references), and how they avoid prescribing built-in numeric defaults.

## Answer

**Approved via Data Rounds `11`–`12` (`Delivery-Posture: product-production`, `Status: approved`).**

### 1. Compact 8-Sample Tiered Corpus & Canonical `focus_leaves` Matrix
Ship **8 bundled `Curated Sample` Markdown excerpts** organized into three availability tiers (**5 Pure-Go-active + 1 `spacy` + 2 `spacy+gliner`**). Keep `prose_comparison` isolated from abstract/drifting phrasing (`nominalization_density` + `mtld`), and keep `entity_layer_churn` isolated from `diagrammable_prose`. Make the core load-spectrum samples (`S1`/`S2`/`S3`) as comparable in technical subject and purpose as practical so sentence, paragraph, and clause weight—not topic shift—drives reader contrast.

| Sample ID | Tier Gate | Neutral Role & Genre Direction | Declared Canonical `focus_leaves` |
|---|---|---|---|
| `S1` | Pure-Go (`+spacy`) | Core spectrum — compact prose (same core engineering subject/purpose as `S2`/`S3`, e.g., API gateway timeout/routing rollout) | `mean_sentence_length`, `flesch_kincaid_grade` (`< 9.45` low-load anchor), `max_sentence_length`, `paragraph_length.mean`, `paragraph_length.max`, `mean_t_unit_length`, `clauses_per_t_unit`, `nominalization_density`, `mtld` (`>= 100` eligible `Word`s), `requirement_action_density` |
| `S2` | Pure-Go (`+spacy`, `+gliner`) | Core spectrum — balanced technical guide (same core subject/purpose as `S1`/`S3`; natural active prose, consistent terminology, at least one multi-sentence `Prose Block` with `>= 2` Entity-bearing `Sentence`s so a genuine low/zero `transition_rate` is usable rather than `too short`) | All 15 canonical leaves (mid-level anchor on the 10 three-level leaves; sole clean baseline on the 5 specialized structural/entity leaves: `prose_comparison`, `list_as_prose`, `entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate`, `diagrammable_prose`) |
| `S3` | Pure-Go (`+spacy`) | Core spectrum — dense wall-of-text specification (same core subject/purpose as `S1`/`S2`) | `mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length`, `paragraph_length.mean`, `paragraph_length.max`, `mean_t_unit_length`, `clauses_per_t_unit` |
| `S4` | Pure-Go | Specialized hotspot — abstract nominalizations & synonym drift (engineering governance/policy memo, moderate sentence/block length) | `nominalization_density`, `mtld` (`>= 100` eligible `Word`s) |
| `S5` | Pure-Go | Specialized hotspot — inline prose comparisons & pseudo-table (storage/service tier comparison using `Comparison Marker`s, `Repeated Attribute Slot`s, and `Spec Token`s, moderate length) | `prose_comparison` |
| `S6` | `spacy` | Specialized hotspot — stacked obligations & inline enumerations (release/retry compliance procedure) | `requirement_action_density`, `list_as_prose` |
| `S7` | `spacy+gliner` | Specialized hotspot — multi-service entity/layer churn (cross-layer incident narrative with `transition_status == "ok"`) | `entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate` |
| `S8` | `spacy+gliner` | Specialized hotspot — non-linear diagrammable flow (job/deployment lifecycle exercising all 3 axes: `Control-Flow`, `State Transitions`, and `Directed Entity Interactions`) | `diagrammable_prose` |

- **15-leaf coverage & gap closure:**
  - **10 three-level reference contrasts:** `S1 < S2 < S3` on the 7 core weight leaves (`mean_sentence_length`, `flesch_kincaid_grade` closing the `< 9.45` gap, `max_sentence_length`, `paragraph_length.mean`, `paragraph_length.max`, `mean_t_unit_length`, `clauses_per_t_unit`); `S1 < S2 < S4` on `nominalization_density` (low active vs bureaucratic high) and `mtld` (tight preferred-term anchor vs synonym drift, both `>= 100` eligible `Word`s); `S1 < S2 < S6` on `requirement_action_density`.
  - **5 two-level `S2`-anchored reference contrasts:** `S2 < S5` on `prose_comparison`, `S2 < S6` on `list_as_prose`, `S2 < S7` on `entity_layer_churn.mean_distinct_entities` and `entity_layer_churn.transition_rate` (closing the `0.00–0.74` gap while ensuring `S2` has `>= 1` `Prose Block` with `>= 2` Entity-bearing `Sentence`s), and `S2 < S8` on `diagrammable_prose` (closing the density and `State Transitions` gap). Using `S2` alone as the clean baseline keeps `S1`/`S2` natural, avoids `S1 == S2` zero-ties under Ticket `03`, and avoids inflated `bracketed` midpoints while honoring Ticket `03` withholding on one-sided `hard_to_read` ratings.
- **Reference checks, not prescribed targets:** Authoring bands and intended reference orderings are internal authoring and CI checks only—never shipped `Target Value`s, expected reader ratings, or guaranteed proposals. Ticket `03` remains authoritative for ties, conflicts, insufficient evidence, and asymmetric `mtld` (this matrix does not add an easy-side bound to `mtld`).

### 2. Tier-Filtered Progressive Queue (Pure-Go vs `spacy` vs `spacy+gliner`)
- **Ordering:** Present core samples first (`S1` → `S2` → `S3`), then eligible focused hotspots in tier order (`S4` → `S5`, then `S6`, then `S7` → `S8`).
- **Eligibility filter:** Queue a `Curated Sample` **only** if at least one of its declared `focus_leaves` is available in the active runtime tier:
  - Pure-Go install: queues `S1`–`S5` (covers up to 8 leaves).
  - `spacy`-only install: queues `S1`–`S6` (covers up to 12 leaves).
  - `spacy+gliner` full install: queues `S1`–`S8` (covers up to 15 leaves).
- **Skip, transparency & consent:** Let the reader skip any sample (`skip` contributes zero `Calibration Evidence`). Show one concise factual note naming unavailable dimensions when models are absent; never coerce unavailable metrics to `0`, never start or trigger Sidecar installation from the queue, and always describe each tier by the **leaves it can cover** (never a guaranteed number of proposed `Target Value`s). Later recalibration after optional Sidecar install preserves untouched `User Preferences` via Ticket `03`'s set-only merge.

### 3. Genres, Sizing, Usability & Neutral Reader Framing
- **Genres:** Realistic, domain-general software and platform engineering excerpts (zero repo-internal Microsoft/Teams/Stack Internal jargon; do not reuse `docs/legacy_examples/` or `docs/example_bad/` verbatim).
- **Sizing:** Target **`120–160` `Word`s** and **at most `1,200` raw bytes** of Markdown per `Curated Sample`.
- **Leaf-specific Ticket `03` usability:** Enforce usability strictly for each sample's declared `focus_leaves` (without forcing artificial structure for undeclared leaves): `>= 100` eligible `Word`s on `mtld`-focused samples (`S1`, `S2`, `S4`), `TUnits > 0` (complete finite `Sentence`s ending in periods) on T-Unit-focused samples (`S1`–`S3`), and `transition_status == "ok"` (`>= 1` `Prose Block` with `>= 2` Entity-bearing `Sentence`s) on `entity_layer_churn.transition_rate`-focused samples (`S2`, `S7`).
- **Neutral framing:** Present neutral structural titles only; keep measured metric scores, intended contrast roles, and evaluative hints (`good`, `bad`, `better`, `ideal`, `recommended`, `target`, `threshold`, `limit`, `grade level`, `difficulty`) out of the pre-rating prompt so readers judge prose comfort rather than anchoring on numbers. Neutrality governs framing and metadata, not a blanket ban on ordinary technical terms (e.g., an API rate limit) inside excerpt prose.

### 4. Standalone First-Win Onboarding Demonstration
- **Separate, skippable pair:** Ship one compact, standalone before/after Markdown pair (`~65–85` `Word`s, `<= 600` raw bytes each) embedded alongside the corpus, strictly excluded from the calibration queue and `Calibration Evidence`, and skippable on entry for returning users.
- **Live, Pure-Go-led deltas:** Measure both texts live through the shared measurement pipeline in the same permitted `Vocabulary Set` context. Display 1–2 concrete fact-preserving edits alongside their available measured deltas, **led by Pure-Go leaves** so the first win never waits for or triggers Sidecar model setup (showing any unavailable Sidecar leaves as `unavailable`, never `0`).
- **Neutral framing:** Frame the pair explicitly as one fact-preserving rewrite toward a lighter `Reading Load Posture`, never as a prescribed `Target Value`.

### 5. Packaging (`embed.FS`), Live Measurement & Two-Tier CI Verification
- **Single embedded package:** Embed the 8 `Curated Sample` Markdown files, the standalone first-win before/after pair, and a typed manifest (`id`, `title`, `genre`, `tier`, `focus_leaves`) inside one internal Go package (e.g., `internal/calibration/corpus` via `//go:embed`, following `internal/vocabulary/builtin.go`). Skill references invoke the workflow/tools rather than duplicating sample bytes into `skills/embed.go`.
- **Live measurement only:** Measure samples and the first-win demo live through the shared `internal/measure` / `cogload` pipeline under active, permitted `Vocabulary Set`s and existing Sidecar consent rules. **Do not** ship static precomputed scores and **do not** add a measurement result cache (ADR `0007` already permits warm Sidecar daemon / private-Sidecar reuse without retaining results).
- **Two-tier CI invariant contract** (controlled reference fixture: isolated `XDG_CONFIG_HOME` + isolated project context + bundled `engineering` `Vocabulary Set` only):
  1. **Fast Pure-Go `go test` (always runs):** validates typed manifest schema, canonical `focus_leaves` keys against `internal/preferences/schema.go`, neutral framing lint on manifest titles/descriptions, per-sample raw byte cap (`<= 1,200 B`), actual serialized MCP tool result and decoded text against both `MaxTextBytes = 20,480` and `MaxResultBytes = 65,536` without losing required content (without pre-deciding Ticket `05`'s payload grouping or wire schema), Ticket `03` usability and strict reference contrast ordering across all 8 Pure-Go leaves, and a real Pure-Go reduction while preserving facts on the first-win demo pair without triggering model setup.
  2. **Required pinned-model CI tests (Ubuntu `ci` and Windows `windows` workflows):** validates Ticket `03` usability across all 15 leaves (`TUnits > 0`, `transition_status == "ok"` on `S2` and `S7`), all three `diagrammable_prose` axes (`ControlFlowUnits > 0`, `StateTransitionUnits > 0`, `EntityInteractionUnits > 0`) on `S8`, and strict reference contrast ordering across all 15 leaves. **Required model-backed CI MUST fail when prerequisites are missing; local developer runs without a Sidecar skip with an explicit reason.**

### 6. Carried Review Flag & Downstream Handoff
- **`medium [ASSUMPTION]`**: Coverage and sizing remain authoring hypotheses until the finished corpus is measured, including the full-model tier.
- Pass these settled corpus, demo, and verification contracts as inputs to Tickets `05` and `06` without adding blocking dependencies or freezing their wire schema or interaction design.

### 7. Approved Graph & Glossary Proposals
- **`new_tickets`**: none.
- **`graduated_fog`**: none.
- **`out_of_scope`**: none.
- **`invalidated_tickets`**: none.
- **`glossary_delta`**: none (existing staged `Calibration Session`, `Calibration Evidence`, and `Curated Sample` align cleanly).
