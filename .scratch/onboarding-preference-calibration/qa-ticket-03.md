<!-- BOUNDARY-START: ticket-03 -->
### Boundary `ticket-03` — Ticket03Worker (Data-Round-IDs 6..8, Data generation 1)

#### Data-Round-ID 6 — Worker Request (`Ticket03Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 6
Caller-ID: Ticket03Worker
Phase: DecisionTicket
Checkpoint: Ticket 03 Round 1 — Rating granularity, minimum evidence rules, Reading Load Posture persistence, and incremental merge semantics
Context: Resolving HITL grilling Decision Ticket 03 (Calibration Evidence domain model, deterministic Target Value derivation math across all 15 leaves, and Reading Load Posture persistence). Prior grounded facts:
- Ticket 02 verified 15 canonical Target Value leaves across 3 availability tiers: 8 Pure-Go (`mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length` [int64], `paragraph_length.mean`, `paragraph_length.max` [int64], `mtld` [asymmetric, requires >=100 eligible Words], `nominalization_density` [0..100], `prose_comparison`), +4 `spacy` (`mean_t_unit_length`, `clauses_per_t_unit`, `requirement_action_density`, `list_as_prose` [0..100]), +3 `spacy+gliner` (`entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate` [0..1], `diagrammable_prose`).
- Ticket 02 also showed real full user Documents confound dimensions (e.g., `example_bad.md` has MSL=44.47 and FKG=26.25 but very low `nominalization_density=2.25%`) and `cogload` emits `0` on `TUnits == 0` fragment inputs.
- Ticket 01 verified Codex form elicitation drops multi-select array fields (`openai/codex#64806`), favoring flat single-value enum fields for cross-host portability.
- `internal/preferences/parse.go:57-60` strictly rejects any top-level TOML key other than `"targets"` (`unknown key %q`), causing older CLI/MCP binaries to warn and drop all targets under ADR 0005.
- `internal/preferences/edit.go` (`NewEdit` + `PlanUser`) already supports atomic leaf-level `set` and `unset` preserving untouched leaves.
- Standing invariants: `product-production`, zero built-in targets, diagnostic exit 0, unavailable metrics reported as `unavailable` (never 0), guided calibration writes only to `User Preferences` after preview and explicit approval.
Round 1 settles the foundational domain & persistence architecture; Round 2 will lock the exact closed-form per-leaf math, `mtld` asymmetry, contradiction/outlier rules, and worked numeric examples.

### Q1
- **Question**: What rating scale and granularity should a `Calibration Session` collect for each evaluated `Document` or `Curated Sample`?
- **Options**: A. Whole-sample 3-point rating (`hard_to_read`, `like_reading`, `too_easy`) plus `skip`, one single-choice enum per sample with no required per-metric breakdown (Curated Samples isolate dimensions; multi-Document confounding is handled by deterministic per-leaf inversion filtering); B. Whole-sample 3-point rating plus optional multi-select focus-area tags (e.g. "long sentences", "walls of text", "term scatter", "buried tables/flows") that restrict which leaves a `hard_to_read` rating applies to; C. Required per-cognitive-load-area rating on every sample.
- **Recommendation**: Option A. It matches the prompt's plain-language reader judgments ("hard to read", "I like reading this", "too easy to read"), avoids forcing novices to self-diagnose linguistic metrics during onboarding, stays 100% portable across MCP App cards, MCP form elicitation (avoiding Codex's multi-select array bug `openai/codex#64806`), native ask, and structured chat, and lets deterministic per-leaf inversion filtering handle confounded user Documents.
- **Consequences**: Simple, fast UX and identical wire schema across all four interaction tiers; requires Round 2's derivation math to filter out non-driver leaves on confounded `hard_to_read` / `too_easy` Documents. Reversible later by adding optional tags without breaking whole-sample evidence.

### Q2
- **Question**: After excluding unusable leaf measurements (`unavailable`, `too_short`, `too short`, `undefined`, `n/a`, and degenerate zero-structure outputs where `Sentences == 0`, `Blocks == 0`, or `TUnits == 0` for T-Unit leaves), what is the minimum `Calibration Evidence` required to propose a `Target Value` for a leaf rather than leaving that leaf unset?
- **Options**: A. Anchor-or-Bracket rule: propose a leaf only when it has (i) at least 1 usable `like_reading` measurement OR (ii) a valid non-inverted bracket (`>= 1` usable `too_easy` AND `>= 1` usable `hard_to_read` with `median(hard_to_read) > median(too_easy)`). One-sided evidence (`hard_to_read`-only or `too_easy`-only with no `like_reading` anchor) leaves the leaf unset (`insufficient_evidence`) rather than inventing an offset; single-anchor proposals are flagged as `single_anchor` in preview; B. Strict `>= 2` usable observations per leaf (at least two `like_reading`, or `like_reading` + a bounding sample, or a valid bracket), leaving 1-sample `like_reading` leaves unset; C. Allow `hard_to_read`-only proposals via a fixed conservative step-down (e.g. `0.85 * min(hard_to_read)`) labeled low-confidence.
- **Recommendation**: Option A. It strictly preserves the zero-built-in-defaults invariant (never inventing magic step sizes from a one-sided bound) while still supporting the natural user flow of calibrating from 1–2 favorite `like_reading` Documents (marking 1-sample proposals transparently as `single_anchor` in preview).
- **Consequences**: Leaves with only `hard_to_read` or `too_easy` evidence stay honestly unset with a clear prompt ("rate one Document you like reading, or a lighter/heavier contrast, to anchor this leaf"). Low risk and easy to tune before release.

### Q3
- **Question**: How should calibrated "normal day vs not normal day" `Reading Load Posture` persistence work across `User Preferences`, TOML compatibility, `Project Config` cascade, and `ADR 0005`?
- **Options**: A. Live session override only — keep `User Preferences` as one canonical `[targets]` TOML file (`cogload-preferences.toml`) representing the user's baseline ("normal day") posture, and handle "not normal day" via the existing live `Reading Load Posture` override in conversation (`CONTEXT.md` + `targets-and-preferences.md:9-13`), keeping `ADR 0005` unchanged; B. Named personal posture sets stored in separate sibling TOML files (`<config dir>/sesame-street-reader/postures/<name>.toml`, leaving `cogload-preferences.toml` strictly backward-compatible) selected via a new explicit `--posture <name>` CLI flag / MCP parameter that substitutes only the `User Preferences` base layer beneath `Project Config`, documented via an `ADR 0005` addendum; C. Named posture tables (`[postures.<name>.targets]`) inside `cogload-preferences.toml`, requiring a breaking `ADR 0005` revision because `internal/preferences/parse.go:57-60` rejects any top-level key besides `"targets"`.
- **Recommendation**: Option A. `CONTEXT.md` and `targets-and-preferences.md` already define `Reading Load Posture` as a live request that immediately overrides configured targets with a one-line override note. Option A keeps zero TOML schema churn, zero `Project Config` cascade ambiguity, zero new CLI/MCP flags, and leaves Option B (sibling `postures/<name>.toml` files) cleanly available as a non-breaking future addition if real users request persisted posture switching.
- **Consequences**: Narrow, clean v1 scope with 100% backward compatibility with all existing CLI/MCP versions and `ADR 0005`. Users who want a lighter/denser day simply say so in chat (live override) rather than switching named saved files; reversible later via sibling files without breaking `cogload-preferences.toml`.

### Q4
- **Question**: What incremental re-calibration merge semantics should govern previewing and saving calibrated `Target Values` into an existing `User Preferences` file?
- **Options**: A. Additive leaf-level merge with explicit per-leaf disposition: automatically preserve all untouched existing `User Preferences` leaves (including leaves that are `unavailable` or `insufficient_evidence` in this session); show per-leaf `(existing_user_value, proposed_value, delta, evidence_status, winning_project_override_if_any)` in preview; allow per-leaf **accept proposed**, **keep existing**, or **explicitly unset** before atomic save via `update_target_values(scope="user")`; B. Replace-all on save (overwrite `User Preferences` with only leaves proposed in the current session, dropping previously calibrated leaves); C. Additive `set`-only merge (preserve untouched leaves and allow accept/keep, but disallow explicit `unset` inside calibration preview).
- **Recommendation**: Option A. It matches `internal/preferences/edit.go` (`NewEdit(set, unset)` + `PlanUser`), cleanly supports progressive calibration (e.g., calibrating 8 Pure-Go leaves first and adding +7 Sidecar leaves later without re-doing Pure-Go), prevents silent data loss, and surfaces winning `Project Config` overrides clearly alongside personal `User Preferences` changes.
- **Consequences**: Preview payload carries per-leaf before/after/project-override metadata (compact, 15 leaves max, well under the 20 KiB MCP text limit); safe, atomic, and directly reuses existing `preferences.Pending` commit mechanics.
```

#### Data-Round-ID 6 — Data Reply (`Data` -> `agent://Ticket03Worker`)

```markdown
Data-Round-ID: 6
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Collect one whole-sample choice: `hard_to_read`, `like_reading`, `too_easy`, or `skip`. Interpret it for the reader’s current Reading Load Posture; a skip contributes no evidence. Curated Samples supply evidence for their intended leaves, and a whole-Document rating must not be presented as diagnosing which metric caused the reader’s reaction.
- **Rationale**: Plain judgments even over asking readers to diagnose their own metrics. A scalar choice also avoids the observed Codex array limitation. Inversion filtering can reject contradictory evidence; it cannot identify causes.
- **Confidence**: high
- **Reopens if**: Representative Documents show that the coarse rating repeatedly yields misleading proposals even with the Round 2 evidence filters.
- **Review Flag**: none

### Q2
- **Selection**: A
- **Answer**: Use Anchor-or-Bracket as a minimum eligibility rule, not a promise that a leaf will produce a proposal. A usable preferred sample can anchor a provisional suggestion; label lone anchors `single_anchor`. Without a preferred anchor, require a valid bracket only for a leaf where the directional comparison is justified; one-sided, inverted, unsupported, or unusable evidence does not create a Target Value. Settle MTLD’s asymmetric handling and contradiction rules in Round 2, and distinguish a genuine measured zero from a missing denominator or structure.
- **Rationale**: A reviewable suggestion from the reader’s own preferred sample even over arbitrary offsets or obligatory extra examples. ADR 0005 keeps the result diagnostic; neither an anchor nor a bracket proves quality.
- **Confidence**: high
- **Reopens if**: Worked examples reveal that the minimum rule routinely proposes values for unmeasurable or unrelated leaves, or that no meaningful anchor/bracket distinction remains.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Keep one saved User Preferences baseline and use the existing live Reading Load Posture override. Let the reader calibrate or use proposed values for a different posture in the current session without saving; clearly distinguish them from configured Target Values and keep configured sources visible. No named files, selector flags, or TOML changes.
- **Rationale**: A lighter-day session must not replace the baseline by default. ADR 0005 and the writer’s precedence rules already separate saved targets from live intent; the strict parser makes in-file expansion incompatible with older readers.
- **Confidence**: high
- **Reopens if**: A real return visit shows that users need to recall a previously calibrated alternate posture and re-stating or recalibrating it is a material barrier.
- **Review Flag**: none

### Q4
- **Selection**: C
- **Answer**: Apply only accepted, proposed leaf sets in one atomic User Preferences edit. Preserve every untouched leaf, including unavailable and insufficient-evidence leaves; allow keeping any existing value, show the personal before/proposed values and any known winning Project Config override, and confirm the exact changes and path before saving. Do not add an unset action to calibration; the existing explicit unset workflow stays available.
- **Rationale**: Incremental calibration even over replacement or adding a preference-management control to onboarding. The existing editor supports a set-only patch without a new storage path; absence of evidence is not consent to remove a value.
- **Confidence**: high
- **Reopens if**: A concrete recalibration journey requires withdrawing an existing value, and the explicit preference-edit workflow cannot serve it.
- **Review Flag**: none
```

#### Data-Round-ID 7 — Worker Request (`Ticket03Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 7
Caller-ID: Ticket03Worker
Phase: DecisionTicket
Checkpoint: Ticket 03 Round 2 — Curated Sample leaf scoping, exact 15-leaf derivation math, asymmetric MTLD, contradiction/outlier rules, rounding, and preview status taxonomy
Context: Building on Round 1 (Data-Round-ID: 6) decisions:
- Q1=A: Whole-sample enum (`hard_to_read`, `like_reading`, `too_easy`, `skip`), with Curated Samples supplying evidence for their intended leaves and whole-Document ratings never claiming causal metric diagnosis.
- Q2=A: Anchor-or-Bracket minimum eligibility (`single_anchor` for lone preferred anchor; genuine measured `0` distinguished from missing denominators/structures).
- Q3=A: Single `User Preferences` baseline (`cogload-preferences.toml` and ADR 0005 unchanged) + existing live `Reading Load Posture` override (supporting "use for this session only" without saving, keeping configured targets/sources visible).
- Q4=C: Set-only atomic additive merge preserving untouched leaves (no `unset` action inside calibration preview; show existing personal value, proposed value, delta, and any winning `Project Config` override before explicit save).
Round 2 locks the exact deterministic per-leaf math and edge cases. Round 3 will present the consolidated Ticket 03 specification, glossary/graph proposals, and request final approval.

### Q1
- **Question**: How should `Curated Sample` evidence scope to metric leaves versus user-supplied `Document` evidence?
- **Options**: A. Each `Curated Sample` declares an explicit `focus_leaves` list (the leaves it was engineered to isolate, e.g., `["nominalization_density"]` or `["mean_sentence_length", "flesch_kincaid_grade", "max_sentence_length"]`), and contributes evidence ONLY to its declared `focus_leaves` (so incidental zeros/values on unrelated metrics never contaminate or invert other leaves); user-supplied `Document`s have no declared `focus_leaves` and contribute all usable leaves, relying on Q2's per-leaf inversion gate to filter out non-driver leaves; B. Both `Curated Sample`s and user `Document`s contribute all 15 measurable leaves equally (no `focus_leaves` scoping); C. `Curated Sample`s contribute to `focus_leaves` only when rated `hard_to_read`/`too_easy`, and to all 15 leaves when rated `like_reading`.
- **Recommendation**: Option A. It matches Round 1 Q1 ("Curated Samples supply evidence for their intended leaves") and prevents a Curated Sample crafted for `prose_comparison` (which naturally has `diagrammable_prose = 0` and low `nominalization_density`) from creating false contradictions or spurious `0.0` proposals on unrelated leaves. Ticket 04 (Curated Sample Corpus) will explicitly declare `focus_leaves` per sample and verify coverage across all 15 leaves.
- **Consequences**: Clean separation between engineered Curated Samples and confounded real user Documents; Ticket 04 must assign `focus_leaves` to every Curated Sample so all 15 leaves have explicit coverage.

### Q2
- **Question**: For the 14 lower-is-lighter leaves (all leaves except `mtld`), what exact deterministic formula and contradiction/outlier policy should derive a proposed `Target Value` from usable bucket values `L` (`like_reading`), `H` (`hard_to_read`), and `E` (`too_easy`)?
- **Options**: A. **Median Anchor-First + Strict Median Inversion Gate**: aggregate each non-empty bucket with its **median** (`med(S)`, naturally resistant to single outliers).
  - Contradiction gate: if (`|L|>0, |H|>0` and `med(H) <= med(L)`) OR (`|L|>0, |E|>0` and `med(E) >= med(L)`) OR (`|H|>0, |E|>0` and `med(H) <= med(E)`), mark the leaf `contradictory` and propose nothing (leave unset / preserve existing).
  - Otherwise:
    - If `|L| >= 1`: propose `v = med(L)` (exact preferred comfort level; extreme `hard_to_read` outliers never drag the comfortable target upward). Confidence tier: `confirmed` if `|H|+|E| >= 1`, `anchored` if `|L| >= 2` with no bounds, `single_anchor` if `|L| == 1` with no bounds.
    - Else if `|E| >= 1` and `|H| >= 1` (with `med(E) < med(H)`): propose `v = (med(E) + med(H)) / 2` (confidence tier: `bracketed`).
    - Else (one-sided `H`-only or `E`-only, or empty): `insufficient_evidence` (leave unset).
  - *Worked Ticket 02 check*: Rating `good.md` (`like_reading`) + `example_bad.md` (`hard_to_read`) passes directional ordering on 13 of 14 lower-is-lighter leaves (proposing `good.md`'s comfortable values, e.g., `MSL=12.22`, `FKG=13.06`, `MaxS=32`, `DP=0.7`) and catches the one confounded inversion (`nominalization_density`: `good=8.19%` vs `example_bad=2.25%`) as `contradictory` → unset.
- B. **Blended Anchor-and-Bound**: when both `L` and `H` exist, blend `med(L)` partway toward `med(H)` (e.g., `0.75*med(L) + 0.25*med(H)`), with the same contradiction gate.
- C. **Per-sample Drop-Inverted-Only**: instead of rejecting the leaf as `contradictory` when `med(H) <= med(L)`, silently discard inverted `H`/`E` samples and still propose `med(L)`.
- **Recommendation**: Option A. Medians give outlier resistance without magic weights; anchor-first prevents an extreme `hard_to_read` document (`MSL=44.47`) from pulling a reader's comfortable target upward; strict median inversion rejection honestly leaves confounded/conflicting leaves unset rather than silently hiding a contradiction or guessing a blend weight.
- **Consequences**: 100% deterministic, zero magic constants, transparent explanation in preview (`med(L)`, `med(E)`, `med(H)`), and safe against confounded Documents. If two docs share identical `0.0` in both `L` and `H` (e.g., `diagrammable_prose=0.0` in both), `med(H) <= med(L)` rightly treats that leaf as uncontrasted/contradictory and leaves it unset.

### Q3
- **Question**: How should asymmetric `mtld` (where higher = synonym drift / lexical scatter, and `Measured < Target` is informational unless artificially repetitive) be derived from `L`, `H`, and `E`?
- **Options**: A. **Upper-Bounded Preferred Anchor Only**: require `|L| >= 1` usable `mtld` observation (`status == "ok"`, i.e., `>= 100` eligible Words and non-zero factors). Propose `v = med(L)` unless `|H| >= 1` and `med(H) <= med(L)` (in which case mark `contradictory` and leave unset). Treat `too_easy` (`E`) as **non-constraining** for `mtld` (neither forming a standalone `E`/`H` bracket without `L`, nor triggering a contradiction when `med(E) >= med(L)`).
- B. **Symmetric with the other 14 leaves**: apply Option A of Q2 identically to `mtld` (allowing `E`/`H` bracketing without `L` and rejecting `L` if `med(E) >= med(L)`).
- **Recommendation**: Option A. A concise, tight-terminology technical doc rated `like_reading` can legitimately have lower `mtld` (e.g., `58`) than a breezy casual excerpt rated `too_easy` (`mtld = 85` using varied everyday words), so `too_easy` does not monotonically bound `mtld` from below and cannot justify an `E`/`H` bracket without a preferred anchor. Checking `med(H) > med(L)` still guards against synonym-drift inversions.
- **Consequences**: Keeps `mtld`'s asymmetry faithful to `targets-and-preferences.md:58`; requires at least one `>= 100`-eligible-Word `like_reading` Document or `mtld`-focused Curated Sample to propose an `mtld` Target Value.

### Q4
- **Question**: What exact unusable-denominator exclusions, rounding precision, and `schema.go` clamping rules should normalize proposed values before preview and TOML save?
- **Options**: A. **Explicit Denominator Exclusions + Uniform 2-Decimal Float / Nearest-Int64 Normalization**:
  - Exclude any observation where `status != "ok"` (`unavailable`, `too_short`, `too short`, `undefined`, `n/a`) OR structural denominator is zero:
    - `Sentences == 0` → exclude `mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length`, `requirement_action_density`, `list_as_prose`, `prose_comparison`, `diagrammable_prose`
    - `ProseWords == 0` → exclude `flesch_kincaid_grade`
    - `Blocks == 0` → exclude `paragraph_length.mean`, `paragraph_length.max`, `entity_layer_churn.mean_distinct_entities`, `prose_comparison`, `diagrammable_prose`
    - `Words == 0` → exclude `nominalization_density`
    - `TUnits == 0` → exclude `mean_t_unit_length`, `clauses_per_t_unit` (prevents Ticket 02's `part1_intermediate` fragment-zero bug)
    - `transition_status != "ok"` → exclude `entity_layer_churn.transition_rate`
    - Genuine measured `0.0` with non-zero structural denominator (e.g., `nominalization_density = 0.0` with `Words > 0`, `prose_comparison = 0.0` with `Sentences > 0 && Blocks > 0`) IS usable.
  - Rounding & clamping:
    - Integer leaves (`max_sentence_length`, `paragraph_length.max`): `int64(math.Round(v))` (half away from zero), clamped to `[0, +∞)`.
    - All 13 float leaves: round to 2 decimal places (`math.Round(v*100)/100`, matching `cogload` display precision; `-0.0` normalized to `0.0`; `FormatFloatTarget` naturally strips trailing zeros on TOML write, e.g., `14.50` → `14.5`), clamped to `schema.go` `[Min, Max]` (`[0, 100]` for `nominalization_density` & `list_as_prose`, `[0, 1]` for `entity_layer_churn.transition_rate`, `[0, +∞)` for non-negative floats, finite `(-∞, +∞)` for `flesch_kincaid_grade`).
- B. **Per-metric mixed rounding** (whole integers for `mtld`/`MSL`, 1 decimal for `FKG`/`Nom%`/`List%`, 2 decimals for ratios) with the same denominator exclusions.
- **Recommendation**: Option A. Uniform 2-decimal rounding matches `cogload`'s existing precision everywhere, avoids per-leaf rounding exceptions across Go and MCP UI code, and `FormatFloatTarget` already writes clean canonical TOML (`14.5`, `12.0`, `0.45`).
- **Consequences**: Every proposed value is guaranteed valid under `preferences.NewEdit` and `parse.go` before preview is even rendered; zero risk of precision mismatch between preview and saved TOML.

### Q5
- **Question**: Across the 3 availability tiers (8 Pure-Go / 12 `spacy` / 15 `spacy+gliner`), what exact per-leaf preview status taxonomy and session-end disposition choices should the shared preview contract expose?
- **Options**: A. **4-State Leaf Status Taxonomy + Dual Save/Session-Only Disposition**:
  Every canonical leaf in preview carries its `status`:
  1. `proposed` (with `evidence_tier`: `confirmed` | `anchored` | `single_anchor` | `bracketed`, `proposed_value`, `existing_user_value?`, `delta?`, `winning_project_override?` `{value, path}`, and summary counts `{like, hard, easy}`)
  2. `unavailable` (Sidecar/model missing; value omitted/shown as `unavailable`, never `0`; preserves `existing_user_value?`; includes exact model reason)
  3. `insufficient_evidence` (measurable in current tier, but failed minimum eligibility or all samples `too_short`; preserves `existing_user_value?`; short actionable note)
  4. `contradictory` (measurable in current tier, but bucket medians inverted; preserves `existing_user_value?`; shows conflicting bucket medians so user understands why no value was proposed)
  And the user explicitly chooses one of three final dispositions (never silent):
  - **Save selected leaves to `User Preferences`** (atomic set-only edit via `update_target_values(scope="user")`, naming exact destination path and warning where a winning `Project Config` still overrides a leaf in the current workspace),
  - **Use for this session only** (applies selected proposals as a live `Reading Load Posture` override without writing disk, keeping configured targets and sources visible), or
  - **Cancel / discard** (no writes, no override).
- B. **Proposed-only preview** (hide `unavailable`, `insufficient_evidence`, and `contradictory` leaves from preview and show only leaves with proposed numbers).
- **Recommendation**: Option A. Showing all 15 leaves explicitly with honest statuses (`unavailable` never zero, `insufficient_evidence`, `contradictory`) directly satisfies the Charting invariants, explains partial-tier coverage transparently to Pure-Go users without pressuring a Sidecar download, and cleanly unifies the baseline save and "not normal day" live-session override paths.
- **Consequences**: Complete, self-explaining preview payload (~3–5 KB JSON for all 15 leaves, well under MCP's 20 KiB text cap) shared identically across MCP App card, form elicitation, native ask, and structured chat.
```

#### Data-Round-ID 7 — Data Reply (`Data` -> `agent://Ticket03Worker`)

```markdown
Data-Round-ID: 7
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Curated Samples contribute only to their declared canonical `focus_leaves`, regardless of rating. User Documents contribute their usable leaves. Validate corpus coverage across all 15 leaves when models are available, without requiring Sidecar setup for the Go-only path.
- **Rationale**: This implements Round 6 Q1. A sample focused on prose comparisons must not calibrate diagram density from an incidental zero. Usable Document measurements are associations with the rating, not causal diagnoses.
- **Confidence**: high
- **Reopens if**: The corpus audit cannot demonstrate the claimed focus or a usable contrast for an assigned leaf.
- **Review Flag**: none

### Q2
- **Selection**: A
- **Answer**: Use the median of each nonempty usable bucket. Require `E < L < H` for every pair that exists; equal medians are a tie with no directional contrast, and reversed medians are a conflict. Withhold either case and explain which occurred. Otherwise use `med(L)` when present, the midpoint of ordered `E` and `H` when both are present without `L`, and no proposal for one-sided or empty evidence. Keep `single_anchor` for one preferred observation, `anchored` for two or more, and `bracketed` for the midpoint; counts show whether other ratings supported the order. Do not label a proposal `confirmed` or silently discard conflicting observations.
- **Rationale**: Preferred evidence even over blending in harder samples. Medians limit the influence of extremes in larger buckets; they do not validate small samples or establish why a Document felt lighter. This is an eligibility rule, not a quality judgment.
- **Confidence**: high
- **Reopens if**: Worked examples or corpus measurements show that the gate routinely withholds useful values or suggests misleading ones for representative reading journeys.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: For MTLD, require a usable preferred anchor and use `med(L)`, unless a usable hard bucket has `med(H) <= med(L)`. Ignore `E` for ordering and derivation; it cannot create a bracket or veto an anchor. Keep below-target MTLD informational and do not equate high lexical diversity with synonym drift by itself.
- **Rationale**: The writer’s preference rules use MTLD asymmetrically, and the metric reference requires at least 100 eligible Words and a defined value. A varied but breezy excerpt is not a lower bound on acceptable diversity.
- **Confidence**: high
- **Reopens if**: Measured MTLD-focused samples show the hard-side check is systematically uninformative for the intended reading posture.
- **Review Flag**: none

### Q4
- **Selection**: Custom
- **Answer**: Use raw numeric measurements, actual per-leaf availability/status, and actual denominators; do not require a literal `ok` field on plain numeric leaves. Use Sentence counts for sentence leaves, also `ProseWords > 0` for grade level; Block counts for paragraph and mean distinct Entities leaves; Word counts for nominalization, prose comparison, and diagrammable prose densities; T-Unit counts for the two T-Unit leaves; and the metric’s own usable status for MTLD and churn transition rate. Preserve genuine zeros. Compare raw medians, keep float proposals unrounded, and use canonical Target Value formatting for the exact reviewed and saved value. Round nonnegative count leaves to nearest `int64`, ties upward. If the normalized value touches or crosses an applicable strict bound, withhold it with a reason—for example, no integer fits between 10 and 11. Validate against the existing preference schema and report invalid values; do not clamp them into apparently valid evidence.
- **Rationale**: Neither rounding preset matches `FormatFloatTarget` or the writer’s unrounded Target Value contract. A two-decimal display convention is not a storage rule; it can turn a small genuine value into zero. The reference also defines comparison and diagram densities per Word, not per Sentence.
- **Confidence**: high
- **Reopens if**: A verified host cannot preview the exact canonical value, or a worked edge case exposes a mismatch with the real measurement denominator or preference validator.
- **Review Flag**: medium [ASSUMPTION]: Do not assume host rendering preserves numeric precision. Verify that preview, approved value, and TOML round-trip agree for small nonzero floats and integer midpoints.

### Q5
- **Selection**: A
- **Answer**: Keep the four semantic leaf states and three dispositions, using the Q2 evidence labels and distinguishing equality, inversion, and insufficient evidence in the reasons. A missing model on one observation does not override usable evidence from another. Group omitted proposals by reason in the first view while keeping individual details accessible. Offer save and session-only only when at least one proposal is selected; cancel always works and changes nothing. Save the exact approved set-only patch to the displayed path, or apply it only to the live session with configured targets and sources still visible.
- **Rationale**: Explain partial results without making readers scan 15 entries before they can act. Consistent semantics across hosts do not require identical rendering or decide the public MCP schema in this ticket.
- **Confidence**: high
- **Reopens if**: Real host evidence shows a surface cannot expose exact changes, omitted-leaf reasons, or an unambiguous consent action within its response limits.
- **Review Flag**: none
```

#### Data-Round-ID 8 — Worker Request (`Ticket03Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 8
Caller-ID: Ticket03Worker
Phase: DecisionTicket
Checkpoint: Ticket 03 Round 3 (Final Approval) — Consolidated Calibration Evidence model, 15-leaf deterministic derivation math, posture persistence, and graph/glossary proposals
Context: Consolidating verified decisions from Rounds 1–2 (Data-Round-IDs 6–7) and code-verified denominators in `internal/cogload/` (`diagrammable.go:1295`, `prose_comparison.go:307`, `entities.go:583`, `internal/measure/payload.go`, `internal/preferences/schema.go`, `diff.go`, `parse.go`, `edit.go`). Requesting explicit final approval (`Status: approved`) to close Ticket 03 and write its `## Answer` section.

### Consolidated Decision Summary for Approval
1. **Rating Scale & Evidence Scoping**:
   - Whole-sample scalar enum per evaluated item: `hard_to_read`, `like_reading`, `too_easy`, or `skip` (no evidence contributed on `skip`). Ratings reflect the reader's current `Reading Load Posture`; whole-`Document` ratings are associations, never presented as causal metric diagnoses.
   - `Curated Sample`s declare canonical `focus_leaves` and contribute evidence ONLY to those leaves regardless of rating. User-supplied `Document`s contribute all usable leaves. Corpus coverage validates all 15 leaves when models are present, without requiring Sidecar setup for the 8-leaf Pure-Go path.
2. **Code-Verified Leaf Usability & Denominators (Genuine Zeros Preserved)**:
   - Use actual numeric measurements, actual per-leaf status/availability, and non-zero denominators (never requiring a literal `ok` field on plain numeric Go leaves):
     - `Sentences > 0`: `mean_sentence_length`, `max_sentence_length`, `requirement_action_density` (with `status=="ok"`), `list_as_prose` (with `status=="ok"`).
     - `Sentences > 0 && ProseWords > 0` (non-nil): `flesch_kincaid_grade`.
     - `Blocks > 0`: `paragraph_length.mean`, `paragraph_length.max`, `entity_layer_churn.mean_distinct_entities` (with `status=="ok"`).
     - `Words > 0`: `nominalization_density`, `prose_comparison`, `diagrammable_prose` (with `status=="ok"`).
     - `status == "ok" && TUnits > 0`: `mean_t_unit_length`, `clauses_per_t_unit`.
     - Metric-specific status: `mtld` (`status=="ok"`, >=100 eligible Words & defined), `entity_layer_churn.transition_rate` (`status=="ok" && transition_status=="ok"`).
   - Genuine measured `0.0` on a valid denominator is preserved as usable evidence.
3. **Deterministic Derivation Math (14 Lower-Is-Lighter Leaves + Asymmetric `mtld`)**:
   - Compute exact raw medians `med(E)`, `med(L)`, `med(H)` over each non-empty usable bucket (naturally resisting extremes in larger buckets without magic weights or silent sample dropping).
   - **14 lower-is-lighter leaves**: Require strict `E < L < H` across every pair of non-empty buckets. Equal medians = tie (no directional contrast); reversed medians = conflict. Withhold both and explain which occurred. Otherwise:
     - If `|L| >= 1`: propose `v = med(L)` (label `single_anchor` if `|L|==1`, `anchored` if `|L|>=2`; show bucket counts `{like, hard, easy}` without a `confirmed` label).
     - Else if `|E| >= 1 && |H| >= 1` (`med(E) < med(H)`): propose `v = (med(E) + med(H)) / 2` (label `bracketed`).
     - Else: withhold (`insufficient_evidence`).
   - **Asymmetric `mtld`**: Require `|L| >= 1` usable `mtld` anchor (`med(L)`); ignore `E` for ordering and derivation (cannot bracket or veto); withhold as tie/conflict if `|H| >= 1` and `med(H) <= med(L)`. Below-target `mtld` remains informational; high lexical diversity is not equated with synonym drift by itself.
   - **Normalization, Strict-Bound Check & Schema Validation**:
     - Compare raw medians; keep float proposals **unrounded** and render/save via canonical Target Value formatting (`FormatFloatTarget`, normalizing `-0.0` to `0.0`).
     - Round non-negative integer count leaves (`max_sentence_length`, `paragraph_length.max`) to nearest `int64`, ties upward (`floor(v + 0.5)`). If the rounded integer touches or crosses an applicable strict bound (e.g., `E=10, H=11` → midpoint `10.5` rounds to `11 == H`), withhold with an explicit reason.
     - Validate against `internal/preferences/schema.go` bounds and report invalid values; NEVER clamp invalid values into apparently valid evidence.
4. **Partial-Metric Tiers, Preview Taxonomy & Merge Semantics**:
   - 4 semantic leaf states across 8 Pure-Go / 12 `spacy` / 15 `spacy+gliner` tiers: `proposed` (`single_anchor` | `anchored` | `bracketed`), `unavailable` (only when zero usable observations exist and at least one was unavailable — a missing model on one observation never overrides usable evidence from another; never coerced to `0`), `insufficient_evidence`, and `contradictory` (distinguishing tie vs conflict vs integer strict-bound collision in reasons).
   - Group omitted proposals by reason in the first preview view while keeping individual leaf details accessible. Show existing personal `User Preferences` value, proposed value, delta, and any known winning `Project Config` override (`value`, `path`).
   - 3 explicit dispositions: (1) **Save selected leaves to `User Preferences`** (atomic set-only patch via `update_target_values(scope="user")`, preserving every untouched leaf, naming exact path; disabled when 0 proposals selected), (2) **Use for this session only** (live `Reading Load Posture` override without disk write, keeping configured targets/sources visible; disabled when 0 proposals selected), (3) **Cancel** (always works, changes nothing). No `unset` action inside calibration preview (existing explicit unset workflow stays available).
5. **Reading Load Posture Persistence & ADR 0005**:
   - Keep one saved `User Preferences` baseline (`cogload-preferences.toml`) and zero TOML/flag/ADR 0005 changes; "not normal day" uses the live `Reading Load Posture` session-only override.
6. **Proposed Graph & Glossary Mutations**:
   - `new_tickets`: `[]`
   - `graduated_fog`: `[]`
   - `invalidated_tickets`: `[]`
   - `glossary_delta`: `[]` (existing staged `Calibration Session`, `Calibration Evidence`, `Curated Sample` and `CONTEXT.md`'s `Reading Load Posture` already align with zero implementation details)
   - `out_of_scope`:
     - `Named User Preferences posture files, TOML posture tables, and CLI/MCP --posture selector flags in v1 (keep one saved User Preferences baseline and live Reading Load Posture session overrides; ADR 0005 unchanged).`
     - `Unsetting existing User Preferences leaves inside the Calibration Session preview (calibration applies set-only additive patches; existing explicit unset workflows remain available).`
   - **Carried Review Flag**: `medium [ASSUMPTION]: Do not assume host rendering preserves numeric precision. Verify that preview, approved value, and TOML round-trip agree for small nonzero floats and integer midpoints.`

### Q1
- **Question**: Do you approve the consolidated Ticket 03 specification above—including the 15-leaf usability/denominator rules, deterministic median derivation math, unrounded float + ties-upward int64 strict-bound handling, 4-state partial-tier preview, set-only merge, live-only Reading Load Posture persistence (ADR 0005 unchanged), and the proposed graph/glossary mutations (`out_of_scope` additions, empty `new_tickets`/`graduated_fog`/`invalidated_tickets`/`glossary_delta`)—and grant final `Status: approved` to close Ticket 03?
- **Options**: A. Approve consolidated Ticket 03 specification and all listed graph/glossary mutations (`Status: approved`); B. Request specific revisions before approval (`Status: continue`).
- **Recommendation**: Option A. Every requirement in Ticket 03 is settled against codebase truth with zero unresolved ambiguities and full preservation of ADR 0005 and Round 1–2 decisions.
- **Consequences**: Closes HITL Ticket 03 and unblocks downstream Ticket 04 (Curated Sample Corpus) and Ticket 05 (MCP tool & interactive UI contract) with an exact, testable evidence and derivation contract.
```

#### Data-Round-ID 8 — Data Reply (`Data` -> `agent://Ticket03Worker`)

```markdown
Data-Round-ID: 8
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: A
- **Answer**: Approve Ticket 03 and its listed graph and glossary mutations. In the Answer, state that the final strict-bound check applies to every stored type: reject a float midpoint that lands on an endpoint at machine precision just as you would an integer midpoint that rounds onto a bound. Specify integer rounding by its behavior (nearest, ties upward, reject overflow before conversion), not by requiring the literal `floor(v + 0.5)` expression. Keep ADR 0005 unchanged, one saved User Preferences baseline, and an atomic set-only save or a no-write live override.
- **Rationale**: This closes the evidence and derivation decisions without fixing a public MCP wire contract. It preserves exact preview-to-save consent, keeps model absence distinct from a measured zero, and unblocks the corpus and interaction tickets. Carry the precision flag into real Given/When/Then acceptance coverage, including equal and inverted buckets, an unrepresentable midpoint, and a small nonzero value that round-trips.
- **Confidence**: high
- **Reopens if**: Corpus measurements expose a material flaw in the derivation rule, or real host verification cannot establish agreement between the displayed, approved, and saved values.
- **Review Flag**: medium [ASSUMPTION]: Host rendering may not preserve precision; verify that preview, approval, and TOML round-trip agree for small nonzero floats and integer midpoint cases.
```

<!-- BOUNDARY-END: ticket-03 -->
