<!-- BOUNDARY-START: ticket-04 -->
### Boundary `ticket-04` — Ticket04Worker (Data-Round-IDs 11..12, Data generation 1)

#### Data-Round-ID 11 — Worker Request (`Ticket04Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 11
Caller-ID: Ticket04Worker
Phase: DecisionTicket
Checkpoint: Ticket 04 Round 1 — Curated Sample corpus topology, tiering, genres/neutrality, first-win demo, and packaging
Context: Resolving HITL Decision Ticket 04 ("Design the compact curated sample corpus and cognitive-load coverage") under Delivery Posture `product-production`.
Prior settled facts:
- Ticket 02 empirically audited all 15 Target Value leaves across 3 model-availability tiers (8 Pure-Go, +4 `spacy`, +3 `spacy+gliner`), measured all 9 repo examples + 7 embedded excerpts, and found 6 concrete gaps: (1) zero standalone docs below FKG 9.45 ("too easy" anchor), (2) `prose_comparison` <= 2.18 everywhere (`examples.md#part3_before` = 0.00), (3) `diagrammable_prose` <= 1.82 on full docs with zero `State Transition` (`ST`) units across the entire repo, (4) `entity_layer_churn.transition_rate` pinned at 0.81–1.00 or `too short` (zero 0.00–0.74 full docs), (5) 5/7 short excerpts `too_short` for `mtld`'s 100-eligible-Word floor and no low-MTLD full doc, (6) no isolated high-nominalization (14–20%+) vs low (< 3%) contrast.
- Ticket 02 also proved MCP `MaxTextBytes = 20,480` is the binding response cap (double-copy JSON in `limits.go`); 5–8 excerpts of ~120–160 Words (~850–1,200 B Markdown each) fit comfortably in a single capped MCP response (~9–15 KB text / ~19–31 KB result).
- Ticket 03 settled that Curated Samples declare canonical `focus_leaves` and contribute Calibration Evidence ONLY to those declared leaves, with strict directional ordering `med(E) < med(L) < med(H)` (equal medians are ties and withhold the proposal), Anchor-or-Bracket eligibility (`|L| >= 1`, or `|E| >= 1 && |H| >= 1` for the 14 lower-is-lighter leaves), and asymmetric `mtld` (requires `|L| >= 1`, ignores `E`). Crucially, if multiple samples declare the same leaf and share an identical `0.0` score (e.g., `E = 0.0` and `L = 0.0`), strict ordering triggers a tie and withholds the proposal—so any multi-sample leaf coverage needs strict monotonic separation across its low/mid/high anchors.

### Q1
- **Question**: How many Curated Samples should the bundled corpus contain, and how should `focus_leaves` be distributed across them to close all 6 Ticket 02 gaps and give genuine directional contrast across all 15 leaves without creating zero-value ties or reading fatigue?
- **Options**:
  A. **8-sample tiered corpus (5 Pure-Go-active + 1 `spacy` + 2 `spacy+gliner`)**:
     - Core load spectrum (3 samples, Pure-Go + `spacy` syntax weight): `S1` Ultra-scannable/plain (`FKG ~6–8`, `MSL ~7–9`, `MaxS < 18`, short paragraphs, simple clauses), `S2` Balanced technical guide (mid-range sentence/paragraph/clause anchor + clean active/low-scatter baseline: `Nom% < 3%`, `MTLD ~50–65`, moderate `transition_rate ~0.25–0.45`), `S3` Dense wall-of-text spec (high `MSL`, `FKG`, `MaxS`, `Para Mean/Max`, `MLTU`, `Cl/TU`).
     - Pure-Go specialized hotspots (2 samples): `S4` Abstract nominalizations & synonym drift (`Nom% ~15–20%`, `MTLD ~140–185`, moderate sentence/paragraph length so phrasing—not wall length—drives reaction), `S5` Prose comparison & pseudo-table hotspot (`PC ~10–16` using explicit `comparisonPhrases` + Repeated Attribute Slots + Spec Tokens, moderate length).
     - `spacy` specialized hotspot (1 sample): `S6` Stacked obligations & inline enumerations (`requirement_action_density ~3.0–4.0`, `list_as_prose ~45–65%`).
     - `spacy+gliner` specialized hotspots (2 samples): `S7` High entity/layer churn (`ELC mean ~5–7`, `transition_rate ~0.85–1.00`), `S8` Non-linear diagrammable flow (`diagrammable_prose ~8–14` exercising all three axes including `State Transitions`, `CF`, and `EI`).
     - Each specialized leaf is declared on its hotspot plus a clean contrasting low/moderate baseline (strictly separated, avoiding duplicate `0.0` ties between `S1` and `S2`).
  B. **7-sample tiered corpus (5 Pure-Go-active + 1 `spacy` + 1 combined `spacy+gliner`)**: Same as A, except `S7` and `S8` merge into one combined entity-churn + diagrammable-prose sample.
  C. **6-sample compact corpus (3 load spectrum + 3 combined hotspots)**: Merges Pure-Go specialized hotspots (`nominalization` + `mtld` + `prose_comparison` in one sample) and merges `entity_layer_churn` + `diagrammable_prose` in one sample.
  D. **10–12 explicit low/high paired samples**: Separate dedicated low and high contrast samples for every metric group, requiring pagination across MCP calls and ~1,500–1,800 words of reading.
- **Recommendation**: Option A (**8-sample tiered corpus**). Pure-Go users only read 5 samples (~650–750 words, ~2–3 min) while calibrating all 8 Pure-Go leaves with zero confounding between abstract wording (`S4`) and pseudo-tables (`S5`); full installs read 8 samples (~1,050–1,200 words, ~4–5 min) with `entity_layer_churn` (`S7`) cleanly separated from `diagrammable_prose` (`S8`) so a reader who dislikes tangled state-transition prose but tolerates multi-component narrative isn't confounded; and all 8 samples still fit comfortably inside a single `MaxTextBytes = 20,480` MCP response (~14–15 KB text).
- **Consequences**: Slightly longer full-install run than 6–7 samples (+1–2 ~130-word excerpts), but avoids confounded specialized hotspots while staying well under the 20 KiB MCP budget and avoiding pagination fatigue. Reversible before release, though corpus IDs/structure anchor downstream BDD tests and Ticket 05/06 UI flows.

### Q2
- **Question**: How should the corpus be ordered and presented across the 3 model-availability tiers (Pure-Go 8 leaves, `spacy`-only 12 leaves, `spacy+gliner` 15 leaves) so Pure-Go users get a crisp experience without feeling broken or pressured into downloading Sidecar models?
- **Options**:
  A. **Tier-filtered progressive queue**: Order samples Pure-Go core spectrum first (`S1`→`S2`→`S3`), then Pure-Go hotspots (`S4`→`S5`), then `spacy` (`S6`), then `spacy+gliner` (`S7`→`S8`). Automatically include a sample in the rating queue ONLY when at least one of its declared `focus_leaves` is available in the active runtime tier. On Pure-Go or `spacy`-only installs, omit unavailable-only samples silently from the rating queue and display one brief factual note naming the unavailable leaves (never coercing them to zero and never forcing or auto-starting Sidecar setup).
  B. **Always show all 8 samples regardless of tier**: Ask Pure-Go users to rate `S6`–`S8` too, even though 100% of their declared `focus_leaves` are `unavailable` and contribute zero Calibration Evidence.
  C. **Require every sample to declare Pure-Go fallback `focus_leaves`**: Keep all 8 samples active on Pure-Go by attaching sentence/paragraph leaves to `S6`–`S8` even though those samples target Sidecar-only dimensions.
- **Recommendation**: Option A (**Tier-filtered progressive queue**). Pure-Go users never waste effort rating a sample that produces zero evidence (eliminating Option B's broken feel), and Sidecar-focused samples never pollute Pure-Go leaves with incidental sentence-length reactions (eliminating Option C's confounding). Full installs seamlessly unlock `S6`–`S8` in the same progressive order.
- **Consequences**: Pure-Go sessions complete in 5 ratings (all 8 Pure-Go leaves calibrated), `spacy`-only in 6 ratings (12 leaves), full installs in 8 ratings (15 leaves). If a user later installs the Sidecar and re-runs calibration, the newly unlocked samples calibrate the remaining 7 leaves cleanly via Ticket 03's set-only merge. Highly reversible.

### Q3
- **Question**: What excerpt sizing, technical genre palette, and reader-facing labeling rules should govern all Curated Samples so they stay readable, technically realistic, measurable on every leaf, and completely free of prescribed numeric targets or value judgments?
- **Options**:
  A. **Domain-general engineering genres + strict measurability & neutral-label contract**:
     - **Genres**: Realistic, domain-general software/platform technical prose (e.g., deployment/rollout checklist, API rate-limiting/caching guide, architecture spec, engineering governance/policy memo, service/storage tier comparison, release/retry obligation spec, multi-service incident narrative, job/order state-machine workflow) — zero repo-internal Microsoft/Teams/Stack Internal jargon.
     - **Sizing & structural invariants**: `~120–160` Words (`<= 1,200` B raw Markdown each), `>= 100` MTLD-eligible Words on every `mtld`-focused sample (and ideally all samples so none surprises users with `too_short`), complete finite Sentences ending in periods (`TUnits > 0`), and multi-sentence Prose Blocks with `>= 2` Entity-bearing Sentences on `entity_layer_churn.transition_rate` samples (`transition_status == "ok"`).
     - **Neutral presentation**: Show neutral, structural titles and brief focus hints (e.g., *"Sample 1: Rollout checklist (short sentences & blocks)"*, *"Sample 5: Storage options (inline prose comparison)"*). Strictly forbid evaluative or prescriptive terms (`good`, `bad`, `better`, `ideal`, `recommended`, `target`, `threshold`, `limit`, `grade level`, `difficulty`) and hide raw numeric scores until after rating (or in preview) so numbers don't anchor/bias the reader's gut judgment.
  B. **Show live numeric metric scores alongside each sample before the user rates it**: Same genres and sizing as A, but display measured values next to the excerpt before rating.
  C. **Reuse trimmed excerpts from `docs/legacy_examples/` and `docs/example_bad/`**: Keep existing repo prose to save authoring effort.
- **Recommendation**: Option A (**Domain-general genres + strict measurability & neutral-label contract, keeping raw numbers off the rating prompt until preview/after rating**). Ticket 02 already proved Option C fails on length, domain specificity, and all 6 coverage gaps. Keeping raw metric scores out of the pre-rating prompt prevents numerical anchoring ("oh FKG is 16 so I should click hard") so the reader rates genuine reading comfort for their current Reading Load Posture, while still surfacing exact measured numbers and derivations in the post-rating preview.
- **Consequences**: Requires authoring 8 crisp, technically credible Markdown excerpts and verifying them against the real `cogload` binary/Sidecar, but guarantees clean signal, zero ADR 0005 neutrality drift, and low reader fatigue. Easily tunable per sample.

### Q4
- **Question**: How should the short first-win onboarding demonstration ("what do I do with it now?") be structured relative to the Curated Sample corpus?
- **Options**:
  A. **Dedicated tiny standalone before/after demo pair (excluded from Calibration Evidence, skippable)**: One compact ~65–85 Word realistic engineering excerpt plus its fact-preserving lighter rewrite, measured **live** against the user's active install tier and Vocabulary Sets. In < 60 seconds it demonstrates the exact loop: *measure prose → spot top available hotspot(s) → inspect concrete rewrite → observe measurable metric deltas* (showing unavailable Sidecar metrics as `unavailable`, never zero). Explicitly framed as *"one example of shifting toward a lighter Reading Load Posture—not a prescribed Target Value"*. Excluded from Calibration Evidence so it never biases or contaminates ratings, and immediately skippable (`Skip to calibration`) for returning users.
  B. **Reuse one Curated Sample as the first-win demo**: Measure and rewrite `S3` or `S5` first, then ask the user to rate the remaining samples.
  C. **Static pre-written walkthrough text with hardcoded example numbers**: Show fixed numbers in Markdown without running live measurement.
- **Recommendation**: Option A (**Dedicated tiny standalone before/after demo pair, measured live, excluded from Calibration Evidence, skippable**). Reusing a Curated Sample (Option B) either removes a needed calibration anchor or primes the user to label it "bad" before rating; hardcoded numbers (Option C) break trust on Pure-Go installs (showing Sidecar scores the user can't run) and drift when formulas or Vocabulary Sets change. Option A gives an instant live "aha!" under 60 seconds on both Pure-Go and full installs while keeping Calibration Evidence 100% uncontaminated.
- **Consequences**: Adds ~1.2 KB of embedded Markdown (two ~75-word snippets) and one lightweight live measurement pair at onboarding start; zero contamination of Path 1 or Path 2 evidence; trivially skippable on repeat calibration.

### Q5
- **Question**: Where should the Curated Samples and first-win demo live in the repo/binary, should samples be measured live at runtime or precomputed, and what CI invariant tests should lock corpus quality?
- **Options**:
  A. **Dedicated embedded Go package (`internal/calibration/corpus`) + live runtime measurement + two-tier CI invariant tests**:
     - **Packaging (`embed.FS`)**: Store the 8 Curated Samples, the standalone first-win demo pair, and a typed manifest (`id`, `title`, `genre`, `tier`, `focus_leaves`) inside a dedicated Go package (e.g., `internal/calibration/corpus` via `//go:embed`, mirroring `internal/vocabulary/builtin.go`) as the single source of truth for the MCP server and tests. Skill references describe the workflow and invoke MCP tools rather than duplicating sample text into `skills/embed.go`.
     - **Live runtime measurement**: Measure Curated Samples and the first-win demo live through `internal/measure` / `cogload` using the user's active Vocabulary Sets and exact local Sidecar state (with optional in-process caching keyed by `(sample_id, active_vocab_fingerprint, sidecar_tier)` so repeated reads in one session stay instant). Never ship hardcoded static scores.
     - **CI invariant tests**:
       1. Fast Pure-Go `go test` (always runs): validates manifest schema, canonical `focus_leaves` against `internal/preferences/schema.go`, neutral-label lint (forbids evaluative/prescriptive words), byte-size & 20 KiB MCP-bundle caps, `>= 100` MTLD-eligible Words on `mtld` samples, and strict directional separation / non-tie contrast across all 8 Pure-Go leaves.
       2. Full-Sidecar CI/BDD test (runs in existing `ubuntu-latest` and `windows-2025` CI where `spacy` + `gliner` are pre-provisioned, skipping cleanly with reason if Sidecar is absent locally): verifies `TUnits > 0` on all samples, `transition_status == "ok"` on `entity_layer_churn.transition_rate` samples, `StateTransitionUnits > 0` (plus `CF > 0`, `EI > 0`) on `S8`, and strict directional separation / non-tie contrast across all 15 leaves.
  B. **Store samples inside `skills/cognitive-load-writer/references/` (`skills/embed.go`) with precomputed JSON scores**: Serve samples as skill Markdown and ship static precomputed measurements.
  C. **Dedicated embedded Go package (`internal/calibration/corpus`) with precomputed static scores**: Avoid runtime Sidecar calls by checking in static measurement snapshots.
- **Recommendation**: Option A (**Dedicated `internal/calibration/corpus` `embed.FS` package + live runtime measurement + two-tier CI invariant tests**). Live measurement respects active user/repo Vocabulary Sets (which directly alter `nominalization_density`, `mtld`, `entity_layer_churn`, and `prose_comparison`), matches local Sidecar availability honestly, and stays fast (< 10 ms Pure-Go; ~0.5–1.5 s warm Sidecar for 8 ~130-word excerpts, cached in-process per session). Putting the corpus in `internal/calibration/corpus` follows `internal/vocabulary/builtin.go` cleanly and eliminates dual-copy drift with `skills/`.
- **Consequences**: Full-tier session start spends ~1 s measuring the 8 short excerpts once (cached afterward); CI runs both Pure-Go and full-Sidecar invariant checks automatically on every PR touching code (`.github/workflows/ci.yml` already provisions `spacy` + `gliner` on Ubuntu and Windows). Cleanly separates corpus assets from skill prose.
```

#### Data-Round-ID 11 — Data Reply (`Data` -> `agent://Ticket04Worker`)

```markdown
Data-Round-ID: 11
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Use the eight-sample design: five usable without models, one additional spaCy sample, and two additional spaCy+GLiNER samples. Keep comparison separate from abstract wording, and entity churn separate from diagrammable flow. Make the core contrast as comparable in subject and purpose as practical. Test strictly ordered intended contrasts per focused leaf across all 15 leaves, including a usable preferred-anchor candidate for MTLD; authoring bands and expected order are internal checks, not shipped targets or expected reader ratings.
- **Rationale**: Cleaner contrasts even over saving one or two short reads. The user’s actual ratings may still tie, contradict, or supply too little evidence; Ticket 03 remains authoritative in those cases.
- **Confidence**: high
- **Reopens if**: Measured samples fail their declared contrasts, serialized results exceed the actual transport cap, or usability evidence shows the full queue is too long.
- **Review Flag**: medium [ASSUMPTION]: The proposed coverage and sizing are authoring hypotheses until the real corpus is measured, including the full-model tier.

### Q2
- **Selection**: A
- **Answer**: Present core samples first, then the eligible focused samples in the proposed order. Only queue a sample if at least one focused leaf is available, and let the reader skip any sample. Give one factual note about missing dimensions; never start an installation from the queue. Describe each tier as the leaves it can cover, not the number of Target Values it guarantees.
- **Rationale**: No wasted ratings and no artificial Pure-Go focus labels. A skipped or unavailable sample provides no evidence, and a later recalibration preserves untouched settings under Ticket 03.
- **Confidence**: high
- **Reopens if**: Real model availability cannot be determined without triggering setup or a host cannot present an eligible queue without implying missing metrics are zero.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Use neutral domain-general engineering excerpts, targeting 120–160 Words and at most 1,200 raw bytes per sample. Enforce actual Ticket 03 usability for declared leaves, including at least 100 eligible Words for MTLD, a usable transition denominator for churn rate, and nonzero T-Units for T-Unit leaves. Use neutral titles; keep metric scores, intended contrast roles, and evaluative hints out of the rating prompt. Neutrality governs framing, not a blanket ban on ordinary technical language inside an excerpt, such as an API rate limit.
- **Rationale**: Readers should judge the prose, not a score or the author’s intended answer. Leaf-specific invariants preserve genre realism without requiring every sample to satisfy every metric.
- **Confidence**: high
- **Reopens if**: A focused metric cannot be measured reliably within the size cap, or user observation shows the sample framing biases ratings.
- **Review Flag**: none

### Q4
- **Selection**: A
- **Answer**: Ship a separate, skippable before/after pair excluded from Calibration Evidence. Measure both texts live in the same permitted vocabulary context; show one or two concrete edits with their available measured differences, led by Pure-Go results so the first win never waits for model setup. Frame it as one fact-preserving rewrite toward lighter prose, not a recommended Target Value.
- **Rationale**: Real visible benefit without priming the calibration samples, showing stale numbers, or ranking unrelated metrics on incompatible scales.
- **Confidence**: high
- **Reopens if**: A real host cannot show a live first win promptly without provisioning a model, or the pair fails to preserve the original requirements.
- **Review Flag**: none

### Q5
- **Selection**: A
- **Answer**: Embed one corpus and typed manifest in an internal Go package, using the existing vocabulary embed as precedent. Use the shared measurement path with active, permitted Vocabulary Sets and existing Sidecar consent rules; do not add a result cache or static scores. Require focused Pure-Go checks and real pinned-model coverage on the supported Ubuntu and Windows CI paths: validate manifest focus, usable and strictly ordered measurements in a controlled reference context, all three diagram axes on S8, and the actual serialized MCP payload against its cap. Required model-backed CI must fail when prerequisites are missing; a local skip names its reason.
- **Rationale**: One asset source and live measurement keep skill and MCP behavior consistent. ADR 0007 already permits warm model reuse without retaining results. Controlled fixture ordering should be reproducible in CI but is not a promise about every Vocabulary Set or user rating.
- **Confidence**: high
- **Reopens if**: Focused measurements show a real latency problem, current CI wiring cannot make pinned models available to the required check, or the actual transport envelope exceeds its cap.
- **Review Flag**: none
```

#### Data-Round-ID 12 — Worker Request (`Ticket04Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 12
Caller-ID: Ticket04Worker
Phase: DecisionTicket
Checkpoint: Ticket 04 Round 2 (Final Confirmation) — Exact 8-sample focus_leaves matrix, first-win & CI invariant contracts, and approval
Context: Incorporating all Round 11 decisions and refinements for Ticket 04 (`product-production`):
- 8-sample tiered corpus (`S1`–`S5` Pure-Go-active, `S6` `spacy`, `S7`–`S8` `spacy+gliner`), comparable subject/purpose across core `S1`/`S2`/`S3`, tier-filtered progressive queue with skip support and factual unavailable notice (describing tiers by leaves covered, never guaranteed Target Values), neutral framing/titles with scores hidden until post-rating preview, separate skippable live-measured before/after first-win demo led by Pure-Go results, dedicated `internal/calibration/corpus` `embed.FS` package measured live via the shared pipeline (no result cache, no static scores), and two-tier CI invariants (Pure-Go + required pinned-model Ubuntu/Windows CI failing on missing prerequisites).
- Remaining detail to lock before closing Ticket 04: exact `focus_leaves` assignment for the 5 specialized structural/entity leaves (`prose_comparison`, `list_as_prose`, `entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate`, `diagrammable_prose`) under Ticket 03's strict `med(E) < med(L) < med(H)` tie rule, plus final confirmation of all contracts and graph/glossary proposals.

### Q1
- **Question**: Should we lock the exact 8-sample × 15-leaf `focus_leaves` assignment matrix below—specifically using `S2` (not `S1`) as the clean baseline for the 5 specialized structural/entity leaves (`prose_comparison`, `list_as_prose`, `entity_layer_churn.*`, `diagrammable_prose`) while giving the 10 sentence/paragraph/clause/lexical/action leaves a 3-level monotonic contrast (`S1 < S2 < S3/S4/S6`)?
  Proposed matrix:
  - `S1` (Core compact, Pure-Go + `spacy`): `mean_sentence_length`, `flesch_kincaid_grade` (`< 9.45`), `max_sentence_length`, `paragraph_length.mean`, `paragraph_length.max`, `mean_t_unit_length`, `clauses_per_t_unit`, `nominalization_density`, `mtld` (`>= 100` eligible Words), `requirement_action_density`.
  - `S2` (Core balanced, same core subject/purpose as `S1`/`S3`, clean active prose with single-entity paragraphs): all 15 canonical leaves (mid-level anchor on the 10 3-level leaves; clean low baseline on `prose_comparison`, `list_as_prose`, `entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate` [`transition_status == "ok"`, low `0.00–0.45`], and `diagrammable_prose`).
  - `S3` (Core dense wall-of-text, same core subject/purpose as `S1`/`S2`): the 7 core weight leaves (`mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length`, `paragraph_length.mean`, `paragraph_length.max`, `mean_t_unit_length`, `clauses_per_t_unit`).
  - `S4` (Pure-Go hotspot — abstract nominalizations & synonym drift, moderate length): `nominalization_density`, `mtld` (`>= 100` eligible Words).
  - `S5` (Pure-Go hotspot — inline prose comparisons & pseudo-table, moderate length): `prose_comparison`.
  - `S6` (`spacy` hotspot — stacked obligations & inline enumerations): `requirement_action_density`, `list_as_prose`.
  - `S7` (`spacy+gliner` hotspot — multi-service entity/layer churn): `entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate` (`transition_status == "ok"`).
  - `S8` (`spacy+gliner` hotspot — non-linear diagrammable flow exercising all 3 axes `CF`, `ST`, `EI`): `diagrammable_prose`.
- **Options**:
  A. **Lock the matrix above (`S2`-anchored 2-level contrast for the 5 structural/entity leaves; 3-level strict monotonic contrast for the 10 core/lexical/action leaves)**: Keeps `S1` and `S2` completely natural (no forced structural clutter in `S2`), prevents `S1 == S2` `0.0`-ties under Ticket 03 when `S1 = too_easy` and `S2 = like_reading`, and avoids inflated `E(0)+H(12) -> 6.0` bracket midpoints. Tradeoff: an ultra-scannable reader who rates `S1 = like_reading` and BOTH `S2` and `S5`–`S8` `hard_to_read` gets clean proposals on 10 leaves while those 5 structural/entity leaves honestly withhold as `insufficient_evidence` (since they gave only `hard_to_read` ratings on those leaves).
  B. **Also attach the 5 structural/entity leaves to `S1` and inject mild synthetic comparisons/lists/compound-flows into `S2`**: Gives 3-level `S1 < S2 < Hotspot` on all 15 leaves, at the cost of turning `S2` into a contrived kitchen-sink excerpt (e.g., forcing a 2-branch compound diagrammable flow inside the balanced core sample just to keep `S2 > S1 = 0.0`).
  C. **Attach the 5 structural/entity leaves to `S1` (omitting `S2`)**: Keeps `S2` clean and gives ultra-scannable readers `L = 0.0` anchors, at the cost of giving balanced readers (`S1 = too_easy`, `S2 = like_reading`, `Hotspot = hard_to_read`) inflated `bracketed` midpoints like `(0 + 12)/2 = 6.0` on `prose_comparison` and `(0 + 10)/2 = 5.0` on `diagrammable_prose`.
- **Recommendation**: Option A (**Lock the `S2`-anchored matrix above**). It preserves natural comparable core prose across `S1`/`S2`/`S3`, guarantees strict non-tie separation across all 15 leaves in CI, avoids inflated `bracketed` midpoints for the common balanced-reader profile, and honors Ticket 03's honest withholding whenever a reader supplies only one-sided `hard_to_read` evidence on a dimension.
- **Consequences**: `S1`–`S5` cover all 8 Pure-Go leaves, `S1`–`S6` cover all 12 `spacy` leaves, and `S1`–`S8` cover all 15 `spacy+gliner` leaves. Reversible during corpus authoring if real measurements reveal a cleaner separation (already tracked under the Round 11 `medium [ASSUMPTION]` flag).

### Q2
- **Question**: Should we lock the exact first-win demonstration and two-tier CI reference-fixture contracts as follows?
  - **First-win demo contract**: One standalone before/after pair (~65–85 Words each, <= 600 B Markdown each) embedded alongside the corpus in `internal/calibration/corpus`, strictly excluded from `Calibration Evidence` and the rating queue, skippable on entry, measured live via the shared measurement pipeline in the same permitted Vocabulary Set context, displaying 1–2 concrete fact-preserving edits with available measured deltas led by Pure-Go leaves (unavailable Sidecar leaves shown as `unavailable`, never zero, never triggering model download), and framed neutrally as one directional rewrite toward lighter prose rather than a Target Value.
  - **CI corpus invariant contract**: Controlled reference context uses clean isolated `XDG_CONFIG_HOME` + built-in `engineering` Vocabulary Set only (no user/project overrides).
    1. Fast Pure-Go `go test` (always runs): validates typed manifest schema, every `focus_leaves` key against `internal/preferences/schema.go`, neutral framing lint on manifest titles/descriptions (never banning ordinary technical nouns inside excerpt prose), per-sample raw byte cap (`<= 1,200 B`), actual serialized MCP tool envelope against `MaxTextBytes = 20,480` / `MaxResultBytes = 65,536`, Ticket 03 usability on all 8 Pure-Go leaves (`>= 100` eligible Words for `mtld`-focused samples), and strict monotonic separation across the intended contrasts on all 8 Pure-Go leaves (plus non-zero Pure-Go reduction on the first-win before/after pair).
    2. Required pinned-model CI test on Ubuntu (`ci`) and Windows (`windows`) workflows (fails if Sidecar prerequisites are missing in CI; local developer runs without a Sidecar skip with an explicit reason): validates Ticket 03 usability across all 15 leaves (`TUnits > 0` on T-Unit-focused samples, `transition_status == "ok"` on `S2` and `S7`), all 3 `diagrammable_prose` axes (`ControlFlowUnits > 0`, `StateTransitionUnits > 0`, `EntityInteractionUnits > 0`) on `S8`, and strict monotonic separation across all 15 leaves.
- **Options**:
  A. **Approve both contracts as stated**.
  B. **Modify any invariant, size bound, or CI requirement** (specify changes).
- **Recommendation**: Option A (**Approve both contracts as stated**). Matches Round 11 decisions verbatim, enforces real pinned-model CI guarantees on both supported CI OS paths, and makes corpus regressions impossible to ship silently.
- **Consequences**: Gives implementation tickets crisp, testable Given/When/Then acceptance criteria and guarantees that the real authored Markdown excerpts actually satisfy every Ticket 02 gap and Ticket 03 usability invariant before merge.

### Q3
- **Question**: Do you approve closing Ticket 04 (`04: Design the compact curated sample corpus and cognitive-load coverage`) with the settled Round 11–12 decisions, carrying the single `medium [ASSUMPTION]` Review Flag from Round 11 (*"The proposed coverage and sizing are authoring hypotheses until the real corpus is measured, including the full-model tier"*), and proposing zero graph or glossary mutations (`new_tickets: []`, `graduated_fog: []`, `out_of_scope: []`, `invalidated_tickets: []`, `glossary_delta: []`)?
- **Options**:
  A. **Approve Ticket 04 resolution and empty graph/glossary delta** (`Status: approved`).
  B. **Continue for another round** to adjust corpus details, flags, or graph/glossary proposals (`Status: continue`).
- **Recommendation**: Option A (**Approve Ticket 04 resolution**). Every part of Ticket 04 is settled cleanly; existing staged glossary terms (`Calibration Session`, `Calibration Evidence`, `Curated Sample`) align without modification; downstream Tickets 05 and 06 remain valid and unblocked once 04 closes; and all remaining `Not yet specified` fog items properly wait on Ticket 05/06.
- **Consequences**: Closes Ticket 04 and allows Main to advance the frontier cleanly to Ticket 05 (`entry point, MCP tool/UI contract, fallback`) and Ticket 06 (`desktop prototype`).
```

#### Data-Round-ID 12 — Data Reply (`Data` -> `agent://Ticket04Worker`)

```markdown
Data-Round-ID: 12
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: A
- **Answer**: Approve the matrix as the authoring and verification plan. Use S2 alone as the clean baseline for the five specialized leaves; keep the other ten on the proposed three-level contrasts. For S2’s low churn-rate anchor, require at least one Prose Block with two Entity-bearing Sentences, so a genuine zero is usable rather than `too short`. Treat all intended orders as reference-fixture checks, not predictions about reader ratings or guaranteed proposals.
- **Rationale**: Natural comparable prose even over adding artificial structure to force three levels on every leaf. Ticket 03 still withholds one-sided or contradictory evidence, and the matrix does not add an easy-side bound to MTLD.
- **Confidence**: high
- **Reopens if**: Real measurements show that a declared contrast ties, reverses, or lacks a usable denominator in the controlled context.
- **Review Flag**: none

### Q2
- **Selection**: A
- **Answer**: Approve the separate, skippable live demo and the two-tier CI contract. Verify a real Pure-Go reduction on a named metric while preserving the demo facts, without requiring or triggering model setup. Isolate the reference config and project context, use the bundled engineering Vocabulary Set, and require pinned-model success on Ubuntu and Windows. Test the actual serialized tool result and decoded text against both caps without losing required content; this does not choose Ticket 05’s payload grouping or wire schema.
- **Rationale**: The demo earns trust with observable changes. The CI checks verify usability and contrast under controlled inputs rather than hard-coding scores or promising the same order under every user Vocabulary Set.
- **Confidence**: high
- **Reopens if**: The finished demo cannot preserve facts within its cap, required model runs cannot establish the reference contrast, or the shipped response exceeds either cap.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Close Ticket 04 with the approved corpus, demo, and verification contracts, no graph or glossary changes, and the existing coverage and sizing flag. Pass this as input to Tickets 05 and 06 without adding dependencies or freezing their interaction choices.
- **Rationale**: The remaining uncertainty concerns measured fixture performance, not the scope or terminology. Implementation acceptance criteria must exercise the real corpus, measurement paths, tier filtering, and response sizing.
- **Confidence**: high
- **Reopens if**: Measured fixture or real-host evidence invalidates a settled contract above.
- **Review Flag**: medium [ASSUMPTION]: Coverage and sizing remain authoring hypotheses until the finished corpus is measured, including the full-model tier.
```

<!-- BOUNDARY-END: ticket-04 -->
