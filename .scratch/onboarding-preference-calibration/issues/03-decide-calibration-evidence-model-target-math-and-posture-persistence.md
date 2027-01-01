# 03: Decide calibration evidence model, target derivation math, and reading-posture persistence

- **ID**: `03`
- **Type**: `grilling`
- **Status**: `closed`
- **Blocked by**: [02: Audit existing example documents and Go-only vs full metric coverage](./02-audit-existing-example-documents-and-metric-coverage.md)

## Question

Define the Calibration Evidence domain model, deterministic Target Value derivation math, and Reading Load Posture persistence strategy across the 15 Target Value leaves: (1) rating semantics ("hard to read", "I like reading this", "too easy") and deterministic calculation per leaf (including asymmetric `mtld` and integer leaves), (2) minimum evidence threshold for proposing a leaf vs leaving a leaf unset, (3) handling contradictory, outlier, or partial-metric (Go-only vs 13-metric) evidence while showing unavailable metrics as unavailable (never zero) and preserving zero built-in targets, (4) incremental re-calibration merge semantics with existing User Preferences, and (5) whether calibrated "normal day vs not normal day" Reading Load Postures use live overrides only or earn named User Preferences sets (evaluating TOML compatibility, Project Config cascade precedence, and whether ADR 0005 requires revision).

## Answer

**Approved via Data Rounds `6`–`8` (`Delivery-Posture: product-production`, `Status: approved`).**

### 1. Rating Scale & Calibration Evidence Scoping
- **Whole-sample scalar rating:** Each evaluated `Document` or `Curated Sample` collects exactly one choice for the reader's current `Reading Load Posture`: `hard_to_read`, `like_reading`, `too_easy`, or `skip` (`skip` contributes zero `Calibration Evidence`).
- **Association, not causal diagnosis:** A whole-`Document` rating is an association between the reader's judgment and the `Document`'s usable measurements; the workflow must never present a whole-`Document` rating as proving which metric caused the reader's reaction.
- **Curated Sample leaf scoping:** Every `Curated Sample` declares canonical `focus_leaves` and contributes `Calibration Evidence` **only** to those declared leaves regardless of rating (so incidental values or zeros on unrelated metrics never contaminate or invert other leaves). User-supplied `Document`s have no `focus_leaves` filter and contribute all usable leaves. Corpus coverage validates all 15 leaves when Sidecar models are available, without requiring Sidecar setup for the 8-leaf Pure-Go path.

### 2. Per-Leaf Usability, Denominators & Genuine Zeros
Evaluate each observation using raw numeric measurements, actual per-leaf availability/status, and actual structural denominators (never requiring a literal `status: "ok"` field on plain numeric Pure-Go leaves). Preserve genuine measured `0.0` values whenever the structural denominator is non-zero; exclude missing models, `too_short`/`too short`/`undefined`/`n/a` states, and empty denominators:

| # | Canonical Leaf Key | Type & Bounds (`schema.go`) | Tier | Usability / Non-Empty Denominator Rule |
|---:|---|---|---|---|
| 1 | `mean_sentence_length` | `float64` `[0, +∞)` | Pure-Go (8) | `Sentences > 0` |
| 2 | `flesch_kincaid_grade` | `float64` `(-∞, +∞)` finite | Pure-Go (8) | `Sentences > 0 && ProseWords > 0` (non-nil) |
| 3 | `max_sentence_length` | `int64` `[0, +∞)` | Pure-Go (8) | `Sentences > 0` |
| 4 | `paragraph_length.mean` | `float64` `[0, +∞)` | Pure-Go (8) | `Blocks > 0` |
| 5 | `paragraph_length.max` | `int64` `[0, +∞)` | Pure-Go (8) | `Blocks > 0` |
| 6 | `mtld` | `float64` `[0, +∞)` (asymmetric) | Pure-Go (8) | `mtld.status == "ok"` (`>= 100` eligible `Word`s & non-zero factors) |
| 7 | `nominalization_density` | `float64` `[0, 100]` | Pure-Go (8) | `Words > 0` |
| 8 | `prose_comparison` | `float64` `[0, +∞)` | Pure-Go (8) | `Words > 0` |
| 9 | `mean_t_unit_length` | `float64` `[0, +∞)` | `spacy` (+4) | `status == "ok" && TUnits > 0` |
| 10 | `clauses_per_t_unit` | `float64` `[0, +∞)` | `spacy` (+4) | `status == "ok" && TUnits > 0` |
| 11 | `requirement_action_density` | `float64` `[0, +∞)` | `spacy` (+4) | `status == "ok" && Sentences > 0` |
| 12 | `list_as_prose` | `float64` `[0, 100]` | `spacy` (+4) | `status == "ok" && Sentences > 0` |
| 13 | `entity_layer_churn.mean_distinct_entities` | `float64` `[0, +∞)` | `spacy+gliner` (+3) | `status == "ok" && Blocks > 0` |
| 14 | `entity_layer_churn.transition_rate` | `float64` `[0, 1]` | `spacy+gliner` (+3) | `status == "ok" && transition_status == "ok"` |
| 15 | `diagrammable_prose` | `float64` `[0, +∞)` | `spacy+gliner` (+3) | `status == "ok" && Words > 0` |

### 3. Deterministic Target Value Derivation Math & Contradiction/Outlier Policy
For each leaf, partition usable observations into buckets `E` (`too_easy`), `L` (`like_reading`), and `H` (`hard_to_read`). Compute the exact raw median `med(S)` for each non-empty bucket (medians limit extreme-value pull in larger buckets without magic weights or silently discarding conflicting samples).

- **14 lower-is-lighter leaves (all leaves except `mtld`):**
  1. **Strict directional ordering gate:** Compare raw medians across every pair of non-empty buckets and require strict `med(E) < med(L) < med(H)`.
     - **Equal medians** (`med(E) == med(L)`, `med(L) == med(H)`, or `med(E) == med(H)`) are a **tie** (no directional contrast).
     - **Reversed medians** (`med(E) > med(L)`, `med(L) > med(H)`, or `med(E) > med(H)`) are a **conflict**.
     - Withhold a proposal in either case (`contradictory`) and explicitly report whether a tie or conflict occurred.
  2. **Minimum eligibility (Anchor-or-Bracket) & derivation:**
     - If `|L| >= 1`: raw candidate `v = med(L)`. Evidence label is `single_anchor` when `|L| == 1` and `anchored` when `|L| >= 2`. Include bucket counts `{like, hard, easy}` to show whether bounding ratings supported the order (do **not** use a `confirmed` label).
     - Else if `|E| >= 1 && |H| >= 1` (with `med(E) < med(H)`): raw candidate `v = (med(E) + med(H)) / 2`. Evidence label is `bracketed`.
     - Else (empty or one-sided `H`-only / `E`-only): withhold (`insufficient_evidence`). Never invent step-down/step-up offsets or built-in defaults.
- **Asymmetric `mtld`:**
  - Require at least one usable `like_reading` observation (`|L| >= 1`) and use raw candidate `v = med(L)` (`single_anchor` if `|L| == 1`, `anchored` if `|L| >= 2`).
  - Ignore `E` (`too_easy`) completely for `mtld` ordering and derivation (`E` cannot create an `E`/`H` bracket and cannot veto an `L` anchor).
  - If `|H| >= 1` and `med(H) <= med(L)`, withhold as `contradictory` (distinguishing tie vs conflict).
  - Below-target `mtld` remains informational; high lexical diversity is not equated with synonym drift by itself.
- **Type normalization, universal strict-bound check & schema validation:**
  - **Float leaves (13 leaves):** Keep proposed `float64` values **unrounded** (normalize `-0.0` to `0.0`) and format the reviewed and saved value with canonical `Target Value` formatting (`preferences.FormatFloatTarget`), matching `internal/preferences/` without truncating small genuine nonzero values to zero.
  - **Integer count leaves (`max_sentence_length`, `paragraph_length.max`):** Round non-negative candidates to the nearest `int64` with **ties rounded upward** (behaviorally nearest-integer, ties upward), rejecting overflow before `int64` conversion.
  - **Universal post-normalization strict-bound check (every stored type):** After normalization into the stored type (`float64` or `int64`), verify that the stored candidate still strictly satisfies every applicable non-empty bound (`stored > med(E)` when `|E| > 0` for the 14 lower-is-lighter leaves; `stored < med(H)` when `|H| > 0` for all 15 leaves). Withhold with an explicit reason if the stored value touches or crosses an endpoint—whether an integer midpoint rounding onto a bound (e.g., `E = 10`, `H = 11` → midpoint `10.5` rounds to `11 == H`) or a `float64` midpoint landing on an endpoint at machine precision.
  - **Schema validation (never clamp):** Validate every stored candidate against `internal/preferences/schema.go` bounds and finiteness (`preferences.NewEdit`); report invalid values rather than clamping them into apparently valid evidence.

### 4. Partial-Metric Availability, Preview Taxonomy & Incremental Merge Semantics
- **Four semantic leaf states** across the 3 availability tiers (8 Pure-Go / 12 `spacy` / 15 `spacy+gliner`):
  1. `proposed` (`single_anchor` | `anchored` | `bracketed`) — exact canonical proposed value, existing `User Preferences` value (if any), delta (if any), bucket counts, and any known winning `Project Config` override (`value`, `path`).
  2. `unavailable` — emitted only when a leaf has **zero** usable observations and at least one observation was unavailable due to an absent Sidecar/model (a missing model on one observation never overrides usable evidence from another). Displayed as `unavailable`, never coerced to `0`, with the exact unavailability reason.
  3. `insufficient_evidence` — measurable in the current tier, but failed Anchor-or-Bracket eligibility (e.g., one-sided ratings or all samples `too_short`).
  4. `contradictory` — measurable in the current tier, but withheld due to equal medians (tie), reversed medians (conflict), or an unrepresentable strict-bound midpoint after normalization.
- **Preview presentation:** Group omitted proposals by reason in the initial view while keeping individual leaf details accessible. Preserve and display any existing `User Preferences` value alongside omitted states.
- **Incremental set-only merge & three explicit dispositions:**
  - **Save selected leaves to `User Preferences`:** Available only when at least one proposed leaf is selected. Applies accepted proposed leaves as one atomic **set-only** edit (`update_target_values(scope="user")`), preserving every untouched leaf (including `unavailable`, `insufficient_evidence`, `contradictory`, and deselected leaves). Confirms exact leaf changes, destination path, and any winning `Project Config` overrides before writing. Calibration does **not** add an `unset` action; existing explicit unset workflows remain separate.
  - **Use for this session only:** Available only when at least one proposed leaf is selected. Applies selected proposals as a live `Reading Load Posture` override without writing to disk, clearly distinguishing session-only values from configured `Target Value`s and keeping configured targets and sources visible.
  - **Cancel:** Always available; makes zero disk writes and applies no session override.

### 5. Reading Load Posture Persistence & ADR 0005 Impact
- **Single saved baseline + live session override:** Keep one saved `User Preferences` baseline (`cogload-preferences.toml`) and handle "not normal day" adjustments via the existing live `Reading Load Posture` session override (including the calibration preview's no-write session-only disposition).
- **Zero TOML or ADR 0005 changes:** `internal/preferences/parse.go` strictly rejects top-level keys other than `"targets"`; keeping `cogload-preferences.toml` untouched preserves 100% backward compatibility across CLI/MCP versions, avoids `Project Config` cascade ambiguity, adds zero CLI/MCP selector flags, and leaves `ADR 0005` unchanged.

### 6. Carried Review Flag & Downstream Verification
- **`medium [ASSUMPTION]`**: Host rendering may not preserve precision; verify that preview, approval, and TOML round-trip agree for small nonzero floats and integer midpoint cases.
- Downstream `/to-spec` Given/When/Then acceptance coverage must exercise: equal (tie) and inverted (conflict) buckets, an unrepresentable midpoint (integer and float machine-precision boundary), a small nonzero float round-tripping through preview → approval → TOML, single-model-missing mixed observations, and atomic set-only merge vs no-write live session override.

### 7. Approved Graph & Glossary Proposals
- **`new_tickets`**: none.
- **`graduated_fog`**: none.
- **`invalidated_tickets`**: none.
- **`glossary_delta`**: none (staged `Calibration Session`, `Calibration Evidence`, `Curated Sample` and `CONTEXT.md` `Reading Load Posture` already align cleanly).
- **`out_of_scope` additions**:
  - Named `User Preferences` posture files, TOML posture tables, and CLI/MCP `--posture` selector flags in v1 (keep one saved `User Preferences` baseline and live `Reading Load Posture` session overrides; `ADR 0005` unchanged).
  - Unsetting existing `User Preferences` leaves inside the `Calibration Session` preview (calibration applies set-only additive patches; existing explicit unset workflows remain available).
