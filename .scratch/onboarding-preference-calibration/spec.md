# Onboarding and Preference Calibration Specification

- **Delivery Posture:** `product-production`
- **Desktop UI Contract Status:** **Provisional** until live real-host verification evidence (`host-verification-matrix.md`) is recorded on macOS `arm64` and Windows `x64`.
- **Governing Decisions:** `ADR 0005` (layered TOML preferences, zero built-in `Target Value`s, diagnostic exit `0` — unchanged) and `ADR 0007` (local stdio `MCP Server`, `Folder Grant`s, bundled skills, `MCPB Bundle`s).
- **Domain Vocabulary:** Canonical `CONTEXT.md` terms plus three staged terms (`Calibration Session`, `Calibration Evidence`, `Curated Sample`) folded into Slice 1.

---

## Problem Statement

First-time users who install `sesame-street-reader` report a consistent post-install gap: once the binary, `MCP Server`, and skills are connected, they do not know what to do next, how `Cognitive Load Metrics` reduce working-memory strain in practice, or how to choose personal `Target Value`s across thirteen unfamiliar numbers for both a normal day and a lower-bandwidth day.

Because the tool intentionally ships zero built-in `Target Value`s (`ADR 0005`), new readers face a blank slate. They know how a piece of prose feels to read ("hard to read", "I like reading this", "too easy to read"), but translating that lived reading feel into numeric `User Preferences` currently requires manual measurement, manual interpretation across up to fifteen leaf keys, and manual TOML or tool editing.

---

## Solution

Deliver one guided, repeatable, local-only onboarding and preference-calibration workflow (`Calibration Session`) through the existing bundled skill and local `MCP Server` surfaces:

1. **Short, skippable first-win orientation:** Show one live-measured, Pure-Go-led before/after rewrite demonstrating how concrete fact-preserving edits reduce measurable cognitive load—without waiting for or triggering `Sidecar` downloads and without prescribing a `Target Value`.
2. **Two reader-driven input paths sharing one engine:** Let the reader choose either their own `Document`s (authorized via `Folder Grant`s or pasted directly as inline Markdown) or a compact, tier-filtered set of bundled `Curated Sample`s covering all fifteen `Target Value` leaves across Pure-Go (`8`), `spacy` (`+4`), and `spacy+gliner` (`+3`) installs.
3. **Neutral subjective rating into deterministic `Calibration Evidence`:** Collect plain-language whole-sample ratings (`hard_to_read`, `like_reading`, `too_easy`, or `skip`) without showing pre-rating scores or evaluative cues, then derive proposed `Target Value`s deterministically while withholding leaves with unavailable models, insufficient evidence, ties, conflicts, or unrepresentable midpoints.
4. **Interactive desktop experience with graceful 4-tier degradation:** Prefer an offline, zero-network MCP App UI card on supporting desktop `MCP Host`s, degrading cleanly to bounded flat MCP form elicitation, host-native ask tools, and structured conversation—preserving the exact same rating, preview, and explicit save semantics across every surface.
5. **Unified preview-before-save and live posture flexibility:** Before any write, display exact canonical values, the `User Preferences` destination path and rewrite effect, grouped omitted leaves (showing missing models as `unavailable`, never `0`), and any winning `Project Config` overrides. Offer three explicit dispositions: **Save selected leaves to `User Preferences`** (atomic set-only merge guarded by an additive freshness precondition), **Use for this session only** (live `Reading Load Posture` override with zero disk write for a non-normal day), or **Cancel**.

---

## Review Flags

All `high` and `medium` Review Flags carried from Wayfinder Charting, Tickets `01`–`06`, and Specification Checkpoints `1`–`2` are rolled up below. **Release-blocking `high` flags must be satisfied before release or compatibility claims.**

### High-Severity Flags (Release-Blocking)

| Severity | Tag | Provenance | Description |
| --- | --- | --- | --- |
| **high** | `[TRAP-DOOR]` | Tickets `05`, `06`, ToSpec C1–C2 | Adding `if_match` and a structured stale-precondition error extends the public `update_target_values` tool schema. The public save contract MUST prevent stale or ambiguous approvals from becoming unconditional or duplicate writes. Keep backward compatibility for non-calibration callers, destination and snapshot freshness binding (including absent-to-created and retargeted destinations), cooperating cross-process CLI/MCP write preservation, real host write-permission behavior, and exact TOML precision round-trips release-blocking. |
| **high** | `[MANUAL-PREREQ]` | Ticket `06`, ToSpec C1 | Neither static asset checks nor the `node --test` JS check can prove real desktop iframe CSP, host approval UX, or live protocol negotiation. After implementation, an operator MUST execute `host-verification-matrix.md` against the candidate binary in real desktop hosts (macOS `arm64` and Windows `x64`) using isolated preferences—verifying at least one end-to-end interactive desktop route and every claimed host/platform—before publishing desktop compatibility claims or freezing the provisional MCP App wire contract. |
| **high** | `[ASSUMPTION]` | Ticket `06`, ToSpec C1 | Visual quality, contrast, typography, and ADHD-friendly scannability of the rendered card remain unverified. Peter MUST visually inspect the production card inside a real desktop host in both light and dark modes before the visual design is accepted. |

### Medium-Severity Flags (Tracked Verification Items)

| Severity | Tag | Provenance | Description |
| --- | --- | --- | --- |
| **medium** | `[ASSUMPTION]` | Charting, Tickets `01`, `05` | Desktop host support for local stdio MCP Apps (ChatGPT/Codex Desktop where `enable_mcp_apps` and `mcp_2026_07_28` currently report under development / `false`) and local stdio/MCPB form elicitation (Claude Desktop Chat) is unverified in live GUI sessions. Record exact host, version, platform, and observed behavior before locking protocol details or claiming compatibility. |
| **medium** | `[POLICY-TENSION]` | Ticket `01` | Public marketplace distribution of local stdio MCP Apps faces host policy restrictions (OpenAI Plugin Directory partner allowlisting for desktop-only local stdio servers; Anthropic deprecation of `.mcpb` directory listings and remote-only scope for some MCP Apps extensions). User-installed local stdio, self-distributed `MCPB Bundle`s, and local Codex marketplaces remain supported **existing distribution channels—not verified MCP App UI compatibility on those hosts**. |
| **medium** | `[ASSUMPTION]` | Ticket `03` | Host UI rendering may not preserve numeric precision; verify that preview display, approval payload, and TOML disk round-trip agree exactly for small nonzero floats and integer midpoint cases. |
| **medium** | `[ASSUMPTION]` | Ticket `04` | `Curated Sample` metric coverage and byte sizing remain authoring hypotheses until the finished corpus is measured live across all three availability tiers, including the full `spacy+gliner` model tier. |

---

## User Stories

### First-Win Orientation & Entry
1. As a first-time user who just finished installing `sesame-street-reader`, I want an optional handoff from setup into a guided `Calibration Session`, so that I immediately know what to do next without re-running installation.
2. As a first-time user who does not know what the thirteen `Cognitive Load Metrics` mean, I want a brief, live-measured before/after rewrite demonstration led by Pure-Go metrics, so that I see how concrete edits lighten working-memory load before calibrating anything.
3. As a returning user who already understands the workflow, I want to skip the first-win demonstration immediately, so that I can go straight to rating samples or `Document`s.
4. As a user writing with `cognitive-load-writer`, I want concise pointers to start or repeat a `Calibration Session` deliberately, so that I can tune my `User Preferences` whenever my reading needs change without intrusive automatic nudges.
5. As a user who declined automatic MCP registration during setup, I want the onboarding handoff never to silently register the `MCP Server` or repeat install steps, so that my machine configuration stays under my explicit control.

### Path 1 — Calibrating from User Documents
6. As a reader with existing Markdown files on disk, I want to supply my own `Document`s and rate each as hard to read, comfortable to read, or too easy, so that my `Target Value`s reflect prose I actually work with.
7. As a reader working inside an `MCP Host` with `Folder Grant`s, I want every filesystem `Document` read and project-context lookup enforced strictly inside granted folders, so that calibration never bypasses my launch-time permission boundaries.
8. As a reader who supplies a file path outside my `Folder Grant`s, I want the server to refuse that path clearly without routing through a shell or asking an agent to copy the file into inline text, so that access denials stand on every channel.
9. As a reader without a granted project folder who wants to calibrate from a quick excerpt, I want to paste inline Markdown directly into the conversation for live measurement (without echoing my prose back in tool outputs or handoff payloads), so that I can calibrate from my own text privately.
10. As a reader whose own `Document` mixes easy and dense characteristics across different metrics, I want the calibration engine to treat whole-`Document` ratings as statistical associations and withhold contradictory leaves rather than guessing causality, so that noisy real-world files never corrupt unrelated `Target Value`s.

### Path 2 — Calibrating from Curated Samples
11. As a first-time user with no example `Document`s ready, I want to rate a compact set of built-in `Curated Sample`s covering core cognitive-load areas, so that I can calibrate immediately after install.
12. As a reader running a Pure-Go install without Python `Sidecar` models, I want the `Curated Sample` queue to show only the five Pure-Go-relevant samples (`S1`–`S5`) with a brief factual note naming the unavailable dimensions, so that I never waste time rating samples whose target metrics cannot run.
13. As a reader with `spacy` only or full `spacy+gliner` models installed, I want the queue to unlock the matching additional samples (`S6`, then `S7`–`S8`) automatically, so that I can calibrate up to twelve or all fifteen leaves when my runtime supports them.
14. As a reader evaluating `Curated Sample`s, I want excerpts presented with neutral structural titles and zero pre-rating metric scores, highlighted cues, or evaluative hints, so that I judge natural reading comfort rather than anchoring on numbers.
15. As a reader who feels unsure about a particular sample, I want to choose `skip` and have it contribute zero `Calibration Evidence`, so that forced guesses never skew my proposed `Target Value`s.
16. As a reader calibrating from `Curated Sample`s, I want each sample to contribute evidence only to its declared `focus_leaves`, so that incidental values on unrelated metrics never contaminate or invert other leaves.

### Derivation, Partial Tiers & Reading Load Posture
17. As a reader who likes one or two benchmark `Document`s, I want the engine to propose anchored `Target Value`s (transparently marked `single_anchor` or `anchored`) without inventing offsets when I only supply one-sided `hard_to_read` or `too_easy` ratings, so that the tool never manufactures hidden defaults.
18. As a reader who rates only a light contrast and a heavy contrast on a lower-is-lighter metric, I want a `bracketed` midpoint proposal only when the normalized stored value still lies strictly between both bucket medians, so that rounded integers or machine-precision floats never land on a rejected bound.
19. As a reader whose ratings produce equal medians (a tie) or reversed medians (a conflict) on a leaf, I want that leaf withheld as `contradictory` with the exact subreason (`tie`, `conflict`, or `unrepresentable_midpoint`), so that I understand why no change was proposed and can iterate.
20. As a reader calibrating `mtld`, I want `too_easy` ratings ignored for lexical diversity while requiring a `like_reading` anchor, so that clean, consistent terminology is not penalized as "too simple".
21. As a reader having a low-bandwidth or non-normal day, I want to apply selected calibration proposals as a live `Reading Load Posture` override for the current session without writing to disk, so that my normal-day `User Preferences` baseline stays untouched.

### Preview-Before-Save, Concurrency & Failure Honesty
22. As a reader reviewing proposed `Target Value`s, I want to see the exact `User Preferences` file path, whether it will be created or updated, the canonical TOML rewrite notice, current personal values, exact canonical proposed values, evidence counts, grouped omitted leaves, and any winning `Project Config` overrides before confirming, so that every save is fully informed.
23. As a reader who only wants a subset of proposed metrics, I want per-leaf checkboxes in the preview and an atomic set-only merge that preserves every untouched existing leaf (including unavailable, omitted, or deselected leaves), so that incremental calibration never loses prior settings.
24. As a reader who deselects every proposed leaf, I want both **Save** and **Use for this session only** disabled while **Cancel** remains available, so that I cannot accidentally trigger an empty write or empty override.
25. As a reader whose `User Preferences` file changed on disk between preview and confirmation (for example via another session or the CLI), I want the save refused with `"Nothing was written"` and a prompt to refresh the preview and re-approve, so that stale patches never silently overwrite newer preferences.
26. As a reader whose save request times out or disconnects before confirmation, I want the outcome reported honestly as **unknown** with a read-only way to inspect my personal `User Preferences` snapshot—never a blind retry or CLI fallback—so that I know the real state on disk before acting again.
27. As a reader with very small nonzero float proposals or integer midpoints, I want the exact reviewed numeric value preserved verbatim into TOML without display rounding or precision loss, so that what I approved is what gets saved.

### Desktop UI, Progressive Degradation, Consent & Privacy
28. As a desktop `MCP Host` user whose host supports MCP Apps, I want an offline, zero-network interactive calibration card inside chat that respects my host's light/dark theme and resizes inline, so that rating and preview feel native and low-friction.
29. As a desktop user on a host where the card cannot invoke tools directly (`serverTools: false`), I want the card to hand off only my minimal rating selections to chat on my explicit action—never raw `Document` prose and never as a save approval—so that I still complete preview-before-save safely.
30. As a user on a host without MCP Apps (such as Oh My Pi, Codex without MCP Apps, or Pi), I want the same workflow to degrade smoothly through flat form elicitation (strictly gated on host capability), host-native ask tools, or structured conversation without crashing or losing preview-before-save guarantees, so that every supported host works reliably.
31. As a user who has not consented to downloading Python `Sidecar` models, I want calibration never to download models or launch setup prompts under any `SESAME_MCP_AUTO_INSTALL` setting, so that missing metrics simply show `unavailable` until I opt in separately.
32. As a privacy-conscious writer running with OpenTelemetry enabled, I want calibration telemetry never to export `Document` prose, subjective ratings, local file paths, or `if_match` tokens, so that observability stays strictly operational.

---

## Implementation Decisions

### 1. Domain Model & Reading Load Posture Persistence (`ADR 0005` Preserved)

- **Whole-sample scalar rating:** Each evaluated `Document` or `Curated Sample` collects one choice for the reader's active `Reading Load Posture`: `hard_to_read`, `like_reading`, `too_easy`, or `skip` (`skip` contributes zero `Calibration Evidence`).
- **Association, never causal diagnosis:** A whole-`Document` rating records an association between the reader's subjective fit and the `Document`'s usable metric measurements. Tool responses, card copy, and skill prompts MUST NOT claim that a whole-`Document` rating proves which specific metric caused the reaction.
- **Leaf scoping:** Every `Curated Sample` declares canonical `focus_leaves` and contributes `Calibration Evidence` strictly to those declared leaves regardless of rating. User-supplied `Document`s apply no `focus_leaves` filter and contribute every usable leaf.
- **Single saved baseline + live session override:** Keep one canonical `User Preferences` TOML file (`cogload-preferences.toml`, `[targets]` table only) representing the reader's baseline ("normal day") posture. Handle alternate-day ("not normal day") needs through the existing live `Reading Load Posture` session override, including the preview's **Use for this session only** disposition. Do **not** add new top-level TOML keys, posture files, or CLI/MCP `--posture` flags; `ADR 0005` remains unchanged and 100% backward-compatible with older binaries.
- **Incremental set-only merge:** Calibration applies atomic **set-only** edits to `User Preferences`, preserving every untouched leaf (`unavailable`, `insufficient_evidence`, `contradictory`, deselected, or previously calibrated in another tier). Calibration does **not** add an `unset` action; existing explicit unset workflows remain separate.

### 2. Deterministic 15-Leaf Target Value Derivation Engine

Implement a pure-Go calibration derivation module taking raw live measurements plus whole-sample ratings and emitting deterministic per-leaf outcomes across all fifteen canonical leaves.

#### Per-Leaf Usability & Denominator Rules
Evaluate usability from actual numeric measurements, per-leaf availability/status, and structural denominators. Preserve genuine measured `0.0` values whenever the structural denominator is non-zero; exclude unavailable models, `too_short`/`too short`/`undefined`/`n/a` states, and empty denominators.

| # | Canonical Leaf Key | Stored Type & Schema Bounds | Tier | Usability / Non-Empty Denominator Rule |
| ---: | --- | --- | --- | --- |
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

#### Derivation, Ordering, Normalization & Validation
For each leaf, partition usable observations into buckets `E` (`too_easy`), `L` (`like_reading`), and `H` (`hard_to_read`), and compute the exact raw median `med(S)` for each non-empty bucket:

1. **14 lower-is-lighter leaves (all leaves except `mtld`):**
   - **Strict ordering gate:** Require strict `med(E) < med(L) < med(H)` across every pair of non-empty buckets. Equal medians produce `contradictory` (`subreason: "tie"`); reversed medians produce `contradictory` (`subreason: "conflict"`).
   - **Anchor-or-Bracket eligibility:**
     - If `|L| >= 1`: raw candidate `v = med(L)`. Evidence label is `single_anchor` when `|L| == 1` and `anchored` when `|L| >= 2`. Always report `{like, hard, easy}` bucket counts; NEVER emit a `confirmed` label.
     - Else if `|E| >= 1 && |H| >= 1` (and `med(E) < med(H)`): raw candidate `v = (med(E) + med(H)) / 2`, evidence label `bracketed`.
     - Else (empty or one-sided `H`-only / `E`-only): withhold as `insufficient_evidence`. Never invent step-down or step-up offsets.
2. **Asymmetric `mtld`:**
   - Require `|L| >= 1` with raw candidate `v = med(L)` (`single_anchor` if `|L| == 1`, `anchored` if `|L| >= 2`).
   - Ignore `E` (`too_easy`) completely for both ordering and derivation (`E` cannot form a bracket or veto an `L` anchor).
   - If `|H| >= 1` and `med(H) <= med(L)`, withhold as `contradictory` (distinguishing `tie` vs `conflict`).
3. **Type normalization:**
   - **13 `float64` leaves:** Keep proposed `float64` values unrounded, normalize `-0.0` to `0.0`, and format display strings via canonical `Target Value` formatting (`FormatFloatTarget`) without truncating small genuine nonzero values to zero.
   - **2 `int64` count leaves (`max_sentence_length`, `paragraph_length.max`):** Round non-negative candidates to the nearest `int64` with **ties rounded upward** (`10.5 -> 11`), rejecting overflow before `int64` conversion.
4. **Universal post-normalization strict-bound check:**
   - After normalization into the stored type (`float64` or `int64`), verify that the stored candidate still strictly satisfies every applicable non-empty bound (`stored > med(E)` when `|E| > 0` for the 14 lower-is-lighter leaves; `stored < med(H)` when `|H| > 0` for all 15 leaves).
   - Withhold as `contradictory` (`subreason: "unrepresentable_midpoint"`) if normalization causes the candidate to touch or cross an endpoint—both for adjacent integer brackets (e.g., `E = 10`, `H = 11` → `10.5` rounds to `11 == H`) and for `float64` midpoints that collapse onto an endpoint at machine precision.
5. **Schema validation (never clamp):** Validate every stored candidate against existing preference schema bounds and finiteness; reject/report invalid values rather than clamping them.

#### Four-State Leaf Taxonomy
Every one of the 15 leaves resolves to exactly one state in preview:
- `proposed` (`single_anchor` | `anchored` | `bracketed`)
- `unavailable` — emitted **only** when a leaf has zero usable observations and at least one observation was unavailable due to a missing `Sidecar`/model (one missing-model observation MUST NOT override usable evidence from another observation). Reported with the exact unavailability reason and never coerced to `0`.
- `insufficient_evidence` — measurable in the active tier, but failed Anchor-or-Bracket eligibility.
- `contradictory` — measurable in the active tier, withheld with explicit `subreason`: `tie`, `conflict`, or `unrepresentable_midpoint`.

### 3. Compact 8-Sample Tiered Curated Sample Corpus & First-Win Demonstration

- **Single embedded package:** Embed the 8 `Curated Sample` Markdown files, the standalone first-win before/after pair, and a typed manifest (`id`, `title`, `genre`, `tier`, `focus_leaves`) inside one internal Go package via `embed.FS`. Skill files invoke the workflow/tools rather than duplicating excerpt bytes.
- **Live measurement only:** Measure both `Curated Sample`s and the first-win pair live through the shared measurement pipeline under active, permitted `Vocabulary Set`s and read-only `Sidecar` consent rules. Ship **zero** static precomputed scores and **zero** measurement result cache (warm daemon / private-`Sidecar` process reuse per `ADR 0007` remains permitted).
- **8-sample neutral engineering corpus:** Author realistic, domain-general software and platform engineering prose (no repo-internal Microsoft/Teams/Stack Internal jargon; do not reuse legacy example files verbatim). Size each `Curated Sample` at **`120–160` `Word`s** and **at most `1,200` raw bytes** of Markdown. Keep `S1`, `S2`, and `S3` comparable in technical subject and purpose so structural load—not topic shift—drives reader contrast. Isolate `prose_comparison` from `nominalization_density` + `mtld`, and isolate `entity_layer_churn` from `diagrammable_prose`.

| Sample | Tier Gate | Neutral Role & Structural Focus | Declared Canonical `focus_leaves` |
| --- | --- | --- | --- |
| `S1` | Pure-Go (`+spacy`) | Core spectrum — compact prose (low-load anchor, `flesch_kincaid_grade < 9.45`, `>= 100` eligible `Word`s, finite `Sentence`s with periods) | `mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length`, `paragraph_length.mean`, `paragraph_length.max`, `mean_t_unit_length`, `clauses_per_t_unit`, `nominalization_density`, `mtld`, `requirement_action_density` |
| `S2` | Pure-Go (`+spacy`, `+gliner`) | Core spectrum — balanced technical guide (active prose, consistent terminology, `>= 100` eligible `Word`s, `>= 1` `Prose Block` with `>= 2` Entity-bearing `Sentence`s so `transition_status == "ok"` with low/zero churn) | All 15 canonical leaves (mid-level anchor on the 10 three-level leaves; sole clean baseline on the 5 specialized leaves) |
| `S3` | Pure-Go (`+spacy`) | Core spectrum — dense wall-of-text specification (same engineering subject/purpose as `S1`/`S2`) | `mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length`, `paragraph_length.mean`, `paragraph_length.max`, `mean_t_unit_length`, `clauses_per_t_unit` |
| `S4` | Pure-Go | Specialized hotspot — abstract `Nominalization`s & synonym drift (`>= 100` eligible `Word`s, moderate sentence/block length) | `nominalization_density`, `mtld` |
| `S5` | Pure-Go | Specialized hotspot — inline prose comparisons & pseudo-table (`Comparison Marker`s, `Repeated Attribute Slot`s, `Spec Token`s) | `prose_comparison` |
| `S6` | `spacy` | Specialized hotspot — stacked `Action Unit`s & `Inline Enumeration`s | `requirement_action_density`, `list_as_prose` |
| `S7` | `spacy+gliner` | Specialized hotspot — multi-service `Entity`/layer churn (`transition_status == "ok"`) | `entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate` |
| `S8` | `spacy+gliner` | Specialized hotspot — non-linear `Diagrammable Prose Density` exercising all 3 axes (`Control-Flow`, `State Transitions`, `Directed Entity Interactions`) | `diagrammable_prose` |

- **15-leaf reference contrast invariants (internal CI authoring checks, never prescribed targets):**
  - **10 three-level contrasts:** `S1 < S2 < S3` on the 7 core weight leaves; `S1 < S2 < S4` on `nominalization_density` and `mtld`; `S1 < S2 < S6` on `requirement_action_density`.
  - **5 two-level `S2`-anchored contrasts:** `S2 < S5` on `prose_comparison`; `S2 < S6` on `list_as_prose`; `S2 < S7` on `entity_layer_churn.mean_distinct_entities` and `entity_layer_churn.transition_rate`; `S2 < S8` on `diagrammable_prose`.
- **Tier-filtered progressive queue:** Order core samples first (`S1` → `S2` → `S3`), then eligible hotspots in tier order (`S4` → `S5`, then `S6`, then `S7` → `S8`). Queue a sample only when at least one of its `focus_leaves` is available in the active runtime tier: Pure-Go queues `S1`–`S5` (up to 8 leaves), `spacy`-only queues `S1`–`S6` (up to 12 leaves), and `spacy+gliner` queues `S1`–`S8` (up to 15 leaves). Describe each tier strictly by the leaves it can cover, never as a guaranteed count of proposed targets.
- **Pre-rating neutrality:** Present neutral structural titles only. Exclude measured scores, highlighted load cues, intended contrast roles, prescriptive target labels, and evaluative framing (`good`, `bad`, `better`, `ideal`, `recommended`) from pre-rating prompts and manifest metadata. Neutrality checks test for evaluative or prescriptive framing—**not** a raw word blacklist that would falsely reject neutral technical labels or prose terms such as "API rate limits". Reveal evidence and proposed `Target Value`s only after rating; allow returning to samples and re-previewing, which invalidates any prior save approval.
- **Standalone first-win demonstration:** Ship one skippable before/after Markdown pair (`65–85` `Word`s, `<= 600` raw bytes each) strictly excluded from the rating queue and `Calibration Evidence`. Measure live, display 1–2 concrete fact-preserving edits with Pure-Go-led measured deltas (showing unavailable `Sidecar` metrics as `unavailable`, never `0`), and frame it explicitly as one fact-preserving rewrite toward a lighter `Reading Load Posture`, never a prescribed `Target Value`.

### 4. Skill Packaging & Onboarding Entry Points

- **Dedicated bundled `calibrate` skill:** Add a dedicated `calibrate` skill embedded once in the shared skill bundle and exposed uniformly through APM/plugin discovery, the MCP Skills extension (`skills/list`, `skills/get`), and `read_workflow`.
- **Preserve existing entry points:** Keep `setup` as the OpenAI plugin manifest's `onboardingSkill` (outside MCP runtime embed, since installation precedes MCP runtime) and keep `cognitive-load-writer` as `read_workflow`'s default entry.
- **Non-intrusive bridges:** Add an optional post-verification calibration handoff at the end of `setup` and concise pointers in `cognitive-load-writer` (`SKILL.md` and its targets/preferences reference). Never repeat installation or silently register the `MCP Server` if the user declined it.

### 5. Stateless Two-Tool Read-Only MCP Contract & Single Write Surface

Expose **two stateless read-only calibration tools** (`ReadOnlyHint: true`, `OpenWorldHint: false`) governed by existing MCP response caps (`MaxTextBytes = 20,480`, `MaxResultBytes = 65,536`), and keep `update_target_values` as the **single disk-write surface**:

1. **`start_calibration`** (UI-linked entry; `_meta.ui.resourceUri = "ui://sesame-street-reader/calibration-card.html"`, `_meta.ui.visibility = ["model", "app"]`):
   - Accepts optional read-only arguments (such as `include_first_win` boolean defaulting `true`, optional granted `context_directory` for preview context carry-forward, and optional metadata-only Path 1 document descriptors for granted paths—never accepting raw inline `Document` prose to echo back).
   - Returns runtime availability tier (`pure_go` | `spacy` | `spacy+gliner`), factual unavailable-dimension summary and non-actionable setup note when models are absent, optional live-measured Pure-Go-led first-win before/after pair, and the tier-filtered `Curated Sample` queue (neutral titles + Markdown only, zero scores/hints). Defers full existing preference details to `preview_calibration`.
2. **`preview_calibration`** (pure data tool; **no** `_meta.ui.resourceUri` so hosts never remount the card; `_meta.ui.visibility = ["model", "app"]`):
   - Accepts stateless `observations[]` (each entry either `{ kind: "curated_sample", sample_id, rating }`, `{ kind: "document_path", path, directory?, rating }`, or `{ kind: "inline_markdown", label?, text, directory?, rating }`) plus optional granted `context_directory`.
   - **Explicit personal-snapshot-only mode (`observations: []`):** Passing an empty `observations: []` array is a first-class supported read-only mode (not a re-measurement). It reads and returns only the exact personal `User Preferences` `destination` (path and existence) and `current_user_preferences`—with zero `Document` reads, zero project discovery, zero `Sidecar` work, empty `proposed: []`, empty `user_preferences_patch: {}`, and no saveable patch. Read-only verification reports **current personal values on disk**, never claiming which writer produced them.
   - **Explicit aggregate batch request bounds:** Enforce hard request/work bounds **before** running measurement or `Sidecar` work: at most **`20` observations** per call, at most **`1 MiB`** per inline Markdown observation, and at most **`4 MiB` cumulative** inline Markdown + `Document` input bytes per call. Over-budget requests fail immediately with an explicit validation error and zero measurement work.
   - For non-empty `observations[]`, runs live measurement under the read-only calibration policy and the deterministic 15-leaf derivation engine.
   - Returns:
     - `destination`: exact `User Preferences` path (`UserFileIn`), `exists` boolean, `effect` (`"create"` | `"update"`), and `canonical_toml_rewrite: true` (comments not preserved).
     - `if_match`: opaque freshness token returned for non-empty previews as **tool data strictly for the eventual `update_target_values` call**, bound to **both** the exact canonical destination path and the exact file snapshot used for preview (including a distinct absent-file sentinel when `exists == false`). `if_match` MUST NEVER appear in user-facing chat text, degraded handoffs, logs, or telemetry (omitted in `observations: []` snapshot-only mode since no saveable patch is returned).
     - `proposed[]`: canonical `leaf`, exact numeric `value`, canonical `display` string (`FormatFloatTarget` / `FormatInt`), `current_user_display` (or `null`), `delta_display`, `evidence` (`single_anchor` | `anchored` | `bracketed`), and `counts: { like, hard, easy }`.
     - `omitted[]`: canonical `leaf`, `state` (`unavailable` | `insufficient_evidence` | `contradictory`), optional `subreason` (`tie` | `conflict` | `unrepresentable_midpoint`), human-readable `reason`, and `current_user_display` (or `null`).
     - `current_user_preferences`: full map of current personal `User Preferences` leaves (`value` + `display`) so the card and chat can inspect exact personal disk state read-only after an unknown save outcome without requiring a project `Folder Grant` or relying on `list_target_values`.
     - `project_overrides[]` (`leaf`, `value`, `display`, `path`), `context_directory`, and Folder Grant discovery `boundary_notices[]` (or concise note when no project folder was inspected).
     - `user_preferences_patch`: canonical set-only leaf map containing exact numeric values for all proposed leaves (empty in `observations: []` snapshot-only mode).
   - **Privacy & size invariant:** MUST NEVER echo user source `Document` prose into tool responses or handoff context. Both `content[0].text` and `structuredContent` carry identical canonical semantics and stay within `MaxTextBytes = 20,480` and `MaxResultBytes = 65,536`.
3. **`update_target_values` (Single Write Surface + Additive `if_match`):**
   - Retain `update_target_values(scope="user", set=...)` as the sole disk-write surface; declare provisional `_meta.ui.visibility = ["model", "app"]` without granting write authority (hosts continue enforcing write approval prompts). Do **not** expand `list_target_values` app visibility.
   - Add an additive `if_match` string parameter: **optional** for existing non-calibration callers (100% backward-compatible) and **mandatory** for calibration saves.
   - Bind `if_match` to both the exact destination path and exact file snapshot (including the absent-file sentinel). Validate `if_match` both when computing the pending edit and immediately before commit inside a **cross-process lock** serializing cooperating preference writers (CLI `preferences` commands and concurrent `MCP Server` instances) around compare-and-commit. Explicitly document that cross-process serialization covers cooperating CLI/MCP writers and does **not** claim atomic compare-and-swap against arbitrary non-cooperating external text editors.
   - **Structured stale-precondition refusal:** On mismatch (or unsupported precondition / retargeted destination), refuse without writing, return a structured error code (`code: "if_match_mismatch"`, `stale_preview: true`) alongside safe human-readable text including `"Nothing was written"`, NEVER log `if_match`, and NEVER fall through to an unconditional write or rebase the stale patch. A stale refusal invalidates prior approval and requires a fresh `preview_calibration` + fresh explicit user approval.

#### Decision-Rich Contract Shapes (Adapted from Ticket 06 Prototype with Production Corrections)
The following trimmed shapes encode the exact wire invariants validated in the Ticket 06 sandbox prototype, updated with Ticket 06's Data-approved production corrections:

```json
// preview_calibration structuredContent (decision-rich core fields)
{
  "kind": "calibration_preview",
  "destination": {
    "path": "<exact User Preferences TOML path>",
    "exists": true,
    "effect": "update",
    "canonical_toml_rewrite": true
  },
  "if_match": "<opaque destination+snapshot token; never logged or sent to chat>",
  "context_directory": "<granted dir or null>",
  "boundary_notices": ["<Folder Grant discovery notice if applicable>"],
  "current_user_preferences": {
    "mean_sentence_length": { "value": 18, "display": "18.0" }
  },
  "project_overrides": [
    { "leaf": "mean_sentence_length", "value": 14, "display": "14.0", "path": "<winning Project Config>" }
  ],
  "proposed": [
    {
      "leaf": "prose_comparison",
      "value": 0.00125,
      "display": "0.00125",
      "current_user_display": null,
      "delta_display": "new",
      "evidence": "single_anchor",
      "counts": { "like": 1, "hard": 1, "easy": 0 }
    }
  ],
  "omitted": [
    {
      "leaf": "paragraph_length.max",
      "state": "contradictory",
      "subreason": "unrepresentable_midpoint",
      "reason": "Integer midpoint lands on bound",
      "current_user_display": null
    }
  ],
  "user_preferences_patch": { "prose_comparison": 0.00125 }
}
```

```json
// update_target_values stale precondition refusal (structured + safe text)
{
  "isError": true,
  "structuredContent": {
    "code": "if_match_mismatch",
    "stale_preview": true
  },
  "content": [
    {
      "type": "text",
      "text": "User Preferences changed since preview. Nothing was written. Run preview_calibration to inspect current values and approve a fresh save."
    }
  ]
}
```

### 6. Provisional Offline MCP App Card & 4-Tier Progressive Enhancement

#### Offline Embedded Card (`io.modelcontextprotocol/ui`, SEP-1865)
- Register resource `ui://sesame-street-reader/calibration-card.html` (`mimeType: "text/html;profile=mcp-app"`) embedded via `embed.FS` as one self-contained HTML/CSS/JS asset with **zero** external URLs, scripts, stylesheets, fonts, or network calls. Omit `_meta.ui.csp` so hosts enforce the default zero-network CSP (`connect-src 'none'`). Set `_meta.ui.prefersBorder: true`.
- Construct all DOM strictly via data-only APIs (`createElement` / `textContent`); forbid `innerHTML`, `outerHTML`, `insertAdjacentHTML`, `document.write`, `eval`, `new Function`, `fetch`, `XMLHttpRequest`, and `WebSocket`. Treat all Markdown strictly as untrusted data.
- Support `inline`-first rendering (`ResizeObserver` sending `ui/notifications/size-changed`), host light/dark CSS theme variables, and read tool payloads strictly from `structuredContent` (never depending on `CallToolResult._meta`, maintaining portability with hosts that strip `_meta`).
- **Do NOT ship** the Ticket 06 throwaway prototype shell or standalone browser demo fixtures in the production embedded asset.

#### Card State Machine & Production Corrections (From Ticket 06 Prototype)
```text
Views:
  first_win (optional, skippable)
    -> calibrate (neutral Path 2 stepper + Path 1 granted-path status; back-to-samples invalidates prior save approval)
    -> preview (when serverTools permits preview_calibration)
       |-> saved          (ONLY on acknowledged update_target_values success; Save stays locked for this preview)
       |-> rejected       (definite pre-commit refusal -> "Nothing was written"; if code == "if_match_mismatch", previewStale = true and Save stays locked until fresh preview_calibration; non-stale pre-commit refusal establishing no write may re-enable Save or invite refresh)
       |-> unknown        (timeout / disconnect / malformed / ambiguous response -> NEVER proves rollback; Save stays LOCKED on this preview; zero blind retry, zero CLI/project fallback; requires read-only snapshot check via preview_calibration({ observations: [] }), then fresh preview_calibration + fresh explicit approval before any new save)
       |-> session_only   (zero disk write; attempts ui/update-model-context with saved_to_disk=false; if host cannot deliver to chat, displays explicit no-write handoff text and NEVER claims override was applied)
       |-> cancelled      (always available; Cancel itself makes zero disk write, and if triggered after a save was already dispatched MUST NOT promise to undo or prevent the already-dispatched write)
    -> handoff_sent (when serverTools lacks preview_calibration -> minimal rating-only handoff on explicit user click; auto_save=false, save_approved=false, zero raw Document prose, Save hard-blocked)

Guards:
  Save enabled         <=> !busy && !previewStale && (saveState == "idle" || (saveState == "rejected" && definiteNoWrite)) && selectedLeafCount >= 1 && canCallTool("update_target_values") && exactPrecisionPreserved
  Session-only enabled <=> !busy && selectedLeafCount >= 1 && exactPrecisionPreserved
  Cancel enabled       <=> always (post-dispatch Cancel never claims to undo an in-flight/unknown write)
```

Key Ticket 06 production corrections applied above:
1. **Personal snapshot verification via `preview_calibration({ observations: [] })` (NOT `list_target_values({})`):** After an ambiguous, malformed, or timed-out save (`saveState == "unknown"`), Save remains locked on that preview and the card verifies current personal `User Preferences` state via read-only `preview_calibration({ observations: [] })` (`destination` + `current_user_preferences`, zero `Document` reads, zero project grants, zero `Sidecar` work, no saveable patch)—never by calling `list_target_values({})` (which requires a granted path and returns the effective cascade that can mask personal values under a winning `Project Config`). Verification reports current values on disk without claiming which writer produced them; any subsequent save requires a fresh `preview_calibration` with observations and a fresh explicit user approval.
2. **Path 1 direct paste vs. granted file paths:** User-pasted inline Markdown stays agent-carried into `preview_calibration` (never echoed into `start_calibration` or degraded chat handoffs), while `Folder Grant`-authorized filesystem `path` `Document`s may iterate inside the card via `document_path` observations.
3. **Session-only delivery honesty:** If `ui/update-model-context` is unavailable or fails, present an explicit no-write handoff summary for the user to send in chat and **do not** claim the session override was applied.
4. **Precision preservation:** Keep exact numeric `value`s from `structuredContent` when constructing the selected `set` patch—never re-parse formatted `display` strings—and disable Save/Session-only if exact precision cannot be preserved.

#### 4-Tier Progressive Enhancement Ladder (Identical Semantics Across All Hosts)
1. **Tier 1 — Provisional MCP App Card:** Used when the `MCP Host` advertises `io.modelcontextprotocol/ui` (`text/html;profile=mcp-app`). Direct `preview_calibration` and `update_target_values` calls run only when `hostCapabilities.serverTools` exposes and permits them; otherwise the card performs explicit minimal rating-only handoff to chat.
2. **Tier 2 — Opt-In Bounded Single-Round MCP Form Elicitation:** Strictly gated on `supportsFormElicitation(req)` and verified host support. Always render the sample excerpt or full preview table in chat first, then use flat single-choice read-only forms (zero multi-select arrays for Codex compatibility, no required booleans, single-paragraph plain-text `message`). Elicitation returns user selection only—never writes directly and never authorizes a changed patch.
3. **Tier 3 — Host-Native Ask Tool:** Single-choice compatible (`AskUserQuestion`, `request_user_input`, `omp ask`) orchestrated by the bundled `calibrate` skill when higher tiers are unavailable or declined.
4. **Tier 4 — Structured Conversation:** Universal baseline (e.g., Pi, tools-only, headless, or chat-only hosts) executing the exact same `start_calibration` → `preview_calibration` → preview display → explicit `update_target_values(scope="user", set=..., if_match=...)` flow.

Across all four tiers: dismissing an unsupported UI may fall back using observations the client still holds (the stateless server cannot recover observations a host dropped); an explicit **Cancel** ends the session; declining Save never triggers another write path.

#### Shared Preview-Before-Save & Failure Semantics
Before requesting save confirmation on any tier, always show:
1. Exact `User Preferences` destination path, `create` vs `update` effect, and canonical TOML rewrite notice.
2. Proposed leaves with exact canonical `display` values, evidence labels + `{like, hard, easy}` counts, existing personal values/deltas, and per-leaf selection.
3. Grouped omitted leaves (`unavailable` with reason and never `0`, `insufficient_evidence`, `contradictory` with `tie` / `conflict` / `unrepresentable_midpoint`) with per-leaf detail and preserved existing personal values.
4. Known winning `Project Config` overrides (`value`, `display`, `path`), their project context, and any `Folder Grant` discovery `boundary_notices` (or concise note when no project folder was inspected).

Failure classification:
- **Definite pre-commit refusal** (host-disabled tool, declined approval, `if_match_mismatch`, linked path `ErrLinked`, permission error, invalid existing TOML, response size cap): **nothing was written**. Quote the exact error, invalidate stale approval on `if_match_mismatch`, and offer fresh preview, Session-only, or Cancel.
- **Ambiguous / unknown outcome** (disconnect, timeout, missing/malformed response): **never proves rollback**, **locks Save on the dispatched preview**, and **never** silently retries or switches to the CLI. Report the outcome as unknown, offer read-only personal snapshot inspection via `preview_calibration({ observations: [] })` (reporting current disk values without claiming which writer wrote them), and require a fresh `preview_calibration` + fresh explicit user approval before any new save.
- **Cancel honesty:** Choosing **Cancel** makes zero disk writes of its own; however, cancelling *after* an `update_target_values` call has already been dispatched MUST NOT claim to undo or prevent the already-dispatched write.

### 7. Security, Consent, Folder Grants & Telemetry Privacy Boundary

- **Read-only `Sidecar` consent policy:** Calibration invokes the shared measurement pipeline under a strict read-only policy that NEVER downloads models or prompts for setup under any `SESAME_MCP_AUTO_INSTALL` setting (`never`, `ask`, `always`). Already-installed models run; missing models report `unavailable` with only an informational, separate setup hint.
- **`Folder Grant`s & inline Markdown:** Enforce existing `Folder Grant` checks in server code for every `path`, `directory`, and `context_directory`. A denied path terminates that input with no filesystem read and MUST NOT be routed through a shell or transposed into inline `text`. Validate direct-paste inline Markdown (`<= 1 MiB`, valid UTF-8, no NUL byte) with zero project discovery unless an explicit granted directory is provided; when provenance is unclear, ask for a direct paste or an authorized path rather than copying a file.
- **Calibration telemetry privacy boundary:** Reuse the existing MCP OpenTelemetry tracer and meter (`traces` and `metrics` only, silent unless `OTEL_EXPORTER_OTLP_ENDPOINT` is configured). Export only bounded operational attributes (tool name, outcome class, byte sizes, duration, active calls, runtime tier). Telemetry MUST NEVER export `Document` prose, subjective ratings, local file paths, or `if_match` tokens.

### 8. Documentation, Metadata, Drift & Release Wiring

Fold documentation, skill metadata, drift tests, and packaging updates into the corresponding implementation slices:
- Update the five MCP guides (`README`, `SETUP`, `usage`, `CONTEXT.md` + both glossary mirrors, `AGENTS.md`), skill MCP/CLI references, plugin manifests, and MCPB checks to document the `calibrate` skill, `start_calibration`, `preview_calibration`, and additive `if_match` on `update_target_values`.
- State desktop UI support **only** for hosts, versions, and platforms backed by recorded live evidence in `host-verification-matrix.md`; keep unverified hosts explicitly unclaimed or provisional.

---

## Testing Decisions

### What Makes a Good Test Here
Tests verify **external observable behavior only**—never private helper calls or internal struct layouts—and test **each contract once at the highest seam that can genuinely prove it**. In particular:
- Separate **binary-verifiable properties** (exact derivation math, zero disk write on refusal/cancel/session-only, `Folder Grant` enforcement, `if_match` cross-process integrity, telemetry redaction) from **client/skill behaviors** (subsequent chat turns honoring a session-only `Reading Load Posture` override, an agent refusing to transpose a denied file path into inline text), which belong to the embedded card JS check, manual agent evals, and real-host operator verification rather than overstated binary assertions.
- Never let static checks or simulated JS hosts stand in for real desktop iframe CSP, real host approval dialogs, or human visual review.

### Approved Test Seams (6 Automated Seams + 2 Pre-Release Human Gates)

| Seam | Boundary & Responsibility | Prior Art in Repo |
| --- | --- | --- |
| **1. Pure-Go Calibration & Corpus Contract Seam** | Unit/contract tests for all 15-leaf derivation rules (denominators, genuine `0.0`, `focus_leaves` scoping, strict `E < L < H` ties vs conflicts, Anchor-or-Bracket, asymmetric `mtld`, unrounded `float64` + `FormatFloatTarget`, nearest-`int64`-ties-upward, universal post-normalization strict-bound withholding for integer & machine-precision float midpoints, schema validation without clamping, 4-state taxonomy, set-only merge) AND raw corpus invariants (typed manifest, canonical keys, neutral framing lint, `<= 1,200 B` raw cap, 8-leaf Pure-Go usability & reference contrast ordering, first-win Pure-Go delta without `Sidecar` setup under isolated `XDG_CONFIG_HOME` + bundled `engineering` `Vocabulary Set`). | `internal/preferences/*_test.go`, `internal/vocabulary/*_test.go` |
| **2. Live MCP Server Contract, Security, Telemetry & Write Seam** | In-process JSON-RPC stdio harness testing `start_calibration`, `preview_calibration`, and `update_target_values` discovery/fixtures, actual serialized `MaxTextBytes = 20,480` / `MaxResultBytes = 65,536` enforcement, `_meta.ui` metadata & embedded `ui://` asset static safety (zero network URLs/APIs, zero unsafe DOM sinks, byte cap, MIME type), `Folder Grant` & inline Markdown validation, read-only `Sidecar` no-auto-install across `never`/`ask`/`always`, OTel privacy (`rig` asserting zero prose/ratings/paths/`if_match`), `calibrate` skill discovery (`skills/list`, `skills/get`, `read_workflow`), and `update_target_values` additive `if_match` (backward compatibility for non-calibration callers, absent-to-created sentinel, stale/retargeted destination, structured `if_match_mismatch` + `"Nothing was written"`, exact TOML round-trip for small nonzero floats & integer midpoints). | `internal/mcpserver/update_target_values_test.go`, `grants_test.go`, `setup_test.go`, `limits_test.go`, `telemetry_test.go`, `native_skills_test.go`, `testdata/*.tool*.json` |
| **3. Real-Binary Gherkin BDD Seam** | Focused Godog `.feature` journeys running the real compiled binary (onboarding first-win, Path 1 granted/pasted/denied `Document`s, Path 2 tier-filtered `Curated Sample`s, preview-before-save with winning `Project Config` overrides & `boundary_notices`, atomic set-only merge, no-write session-only & Cancel, stale `if_match` refresh-and-reapprove, `Sidecar` consent) PLUS a **real multi-process test** exercising cooperating CLI (`preferences set`) and `MCP Server` (`update_target_values`) writes against the same isolated `User Preferences` file (two calls through one server mutex do not prove cross-process preservation). | `features/30_mcp_folder_grants.feature` through `40_mcp_host_registration.feature`, `features/mcp_*_steps_test.go` |
| **4. Required Pinned-Model CI Reference-Fixture Seam** | Model-backed Go tests running in both Ubuntu `ci` and Windows `windows` CI workflows against pinned `en_core_web_trf` + `urchade/gliner_medium-v2.1` (revision `40ec419335d09393f298636f471328b722c6da9e`, matching ADR 0002) verifying all 15 leaves (`TUnits > 0`, `transition_status == "ok"` on `S2`/`S7`, all 3 `diagrammable_prose` axes on `S8`, strict 15-leaf reference contrast ordering). MUST fail hard in CI when model prerequisites are missing; skips with an explicit reason locally without a `Sidecar`. | Existing Ubuntu `ci` and Windows `windows` workflows in `.github/workflows/ci.yml` |
| **5. Docs, Skill Drift, Marketplace & MCPB Guardrail Seam** | Guards 8 registered tools vs skill MCP reference & frontmatter, `calibrate` skill embedding, byte-identical `CONTEXT.md` + both glossary mirrors, documented JSON tool examples parsed against live advertised schemas, plugin manifests, manual eval runbook checks, MCPB bundle assembly (`macos-15` & `windows-2025`), and ensures documented desktop compatibility claims match recorded host evidence only. | `skills/drift_test.go`, `docs_mcp_test.go`, `plugin_marketplace_test.go`, `skills/mcp_evals_test.go`, `scripts/mcpb/` |
| **6. Pinned-Node Embedded Card Core Seam (`node --test`)** | One required, focused `node --test` CI check over the **production embedded card script** using a **pinned Node version** shared by Ubuntu and Windows CI—standard runner only: zero npm dependencies, zero bundler, zero runtime product dependency, zero silent skip, kept separate from normal `go test`. Verifies `_meta`-free `structuredContent` ingestion, `serverTools` feature detection, degraded rating-only handoff (zero raw prose, `save_approved: false`), exact numeric patch preservation, stale `if_match` invalidation, unknown-outcome personal verification via read-only `preview_calibration`, empty-selection/Cancel guards, and session-only handoff honesty. | Ticket `06` sandboxed protocol suite (`verify_card.mjs`) adapted to zero-dependency `node --test` against the production embedded asset |

### Mandatory Pre-Release Human Gates
1. **Real-Host Desktop Verification (`high [MANUAL-PREREQ]`):** Execute `host-verification-matrix.md` against the candidate binary with isolated preferences (`XDG_CONFIG_HOME` / `%APPDATA%`) and a valid `Project Config` fixture (`[targets]`) across macOS `arm64` and Windows `x64`, verifying at least one end-to-end interactive desktop route and every claimed host/platform before publishing compatibility claims or locking the provisional MCP App wire contract.
2. **Visual Aesthetics Sign-Off (`high [ASSUMPTION]`):** Peter visually inspects the rendered production card in light and dark modes inside a real desktop host before accepting visual design.

---

## BDD Acceptance Scenarios

```gherkin
Feature: Guided onboarding first-win orientation and read-only Sidecar consent

  Scenario: First-win demonstration measures live Pure-Go deltas without installing Sidecar models
    Given an isolated User Preferences directory with no cogload-preferences.toml
    And no Python Sidecar models are installed
    And SESAME_MCP_AUTO_INSTALL is set to "always"
    When the client calls "start_calibration" with default arguments
    Then the response succeeds within MCP text and result byte caps
    And the runtime tier is "pure_go"
    And the first-win before/after pair reports live Pure-Go deltas showing a real load reduction
    And every Sidecar-dependent metric in the first-win delta reports status "unavailable" and never 0
    And no Sidecar download or setup elicitation is started
    And the first-win pair is excluded from the calibration sample queue

  Scenario: Returning user skips the first-win demonstration
    Given an isolated MCP Server session
    When the client calls "start_calibration" with include_first_win set to false
    Then the response omits the first-win pair and returns the tier-filtered Curated Sample queue

Feature: Curated Sample tier filtering, pre-rating neutrality, and skip handling

  Scenario Outline: Curated Sample queue filters strictly by active runtime tier
    Given an MCP Server running in the "<tier>" model availability tier
    When the client calls "start_calibration"
    Then the returned Curated Sample IDs are exactly "<sample_ids>"
    And no Curated Sample entry contains measured metric values, focus-leaf scores, or evaluative hints

    Examples:
      | tier         | sample_ids               |
      | pure_go      | S1,S2,S3,S4,S5           |
      | spacy        | S1,S2,S3,S4,S5,S6        |
      | spacy+gliner | S1,S2,S3,S4,S5,S6,S7,S8  |

  Scenario: Skipped Curated Samples contribute zero Calibration Evidence
    Given an MCP Server running in the "pure_go" tier
    When the client calls "preview_calibration" rating S1 as "too_easy", S2 as "skip", and S3 as "hard_to_read"
    Then S2 is excluded from every leaf bucket count
    And core leaves covered by S1 and S3 derive "bracketed" proposals from S1 and S3 alone

Feature: Path 1 user Documents, Folder Grants, and direct-paste privacy

  Scenario: Authorized Document path and direct-paste inline Markdown preview without echoing prose
    Given a read-only Folder Grant for a project directory containing "guide.md" and a Project Config setting mean_sentence_length to 14.0
    When the client calls "preview_calibration" with "guide.md" rated "like_reading" and an inline Markdown excerpt containing sentinel prose "UNIQUE_SENTINEL_PROSE_9472" rated "hard_to_read" and context_directory set to the granted project directory
    Then the preview succeeds with proposed Target Values and lists the winning Project Config override for mean_sentence_length at 14.0
    And neither structuredContent nor text content contains "UNIQUE_SENTINEL_PROSE_9472"

  Scenario: Document path outside Folder Grants is refused cleanly
    Given a read-only Folder Grant for "/granted-docs"
    When the client calls "preview_calibration" referencing a file path outside "/granted-docs"
    Then the server refuses the request with a Folder Grant denial error
    And no file outside "/granted-docs" is read and no preferences file is written

  Scenario: Invalid inline Markdown or over-budget aggregate batch is rejected before measurement
    Given an MCP Server session
    When the client calls "preview_calibration" with inline Markdown containing a NUL byte, an excerpt exceeding 1 MiB, more than 20 observations, or cumulative input exceeding 4 MiB
    Then the server rejects the request with an explicit validation error before running measurement or Sidecar work
    And writes nothing

  Scenario: Empty-observation personal snapshot verification runs read-only without grants or Sidecar
    Given an isolated User Preferences file containing mean_sentence_length = 17.0 and no granted project folders
    When the client calls "preview_calibration" with observations set to []
    Then the response returns the exact User Preferences destination path, exists true, and current_user_preferences containing mean_sentence_length = 17.0
    And proposed is empty, user_preferences_patch is empty, no if_match save token is issued, and zero Document reads, project discovery, or Sidecar work occur

Feature: Deterministic Target Value derivation edge cases

  Scenario: Equal medians (tie) and reversed medians (conflict) are withheld explicitly
    Given Calibration Evidence on lower-is-lighter leaves where leaf A has med(L) == med(H) and leaf B has med(L) > med(H)
    When the calibration engine derives Target Values
    Then leaf A is omitted with state "contradictory" and subreason "tie"
    And leaf B is omitted with state "contradictory" and subreason "conflict"

  Scenario: Unrepresentable integer and machine-precision float midpoints are withheld after normalization
    Given Calibration Evidence with no like_reading observations where max_sentence_length has E=10 and H=11
    And a float leaf has E and H adjacent representable float64 values whose midpoint equals an endpoint
    When the calibration engine derives Target Values
    Then max_sentence_length is omitted with state "contradictory" and subreason "unrepresentable_midpoint"
    And the float leaf is omitted with state "contradictory" and subreason "unrepresentable_midpoint"

  Scenario: Asymmetric mtld ignores too_easy ratings and requires a like_reading anchor
    Given usable mtld observations (>= 100 eligible Words) rating a low-mtld sample "too_easy" and a high-mtld sample "hard_to_read" with zero "like_reading" observations
    When the calibration engine derives Target Values
    Then mtld is omitted with state "insufficient_evidence"
    When a usable "like_reading" observation with mtld below med(H) is added
    Then mtld is proposed as med(L) with evidence "single_anchor" even if med(E) exceeds med(L)

  Scenario: Genuine measured zero is preserved and a missing model never overrides usable evidence
    Given a Document with Sentences > 0 and Words > 0 whose measured prose_comparison is 0.0 rated "like_reading"
    And a Sidecar leaf with one usable "like_reading" observation and one observation where the model was unavailable
    When the calibration engine derives Target Values
    Then prose_comparison is proposed as 0.0 rather than withheld as empty
    And the Sidecar leaf is proposed from its usable observation rather than marked "unavailable"

Feature: Preview-before-save, exact precision round-trip, and atomic set-only merge

  Scenario: Approved preview saves exact small nonzero float and integer midpoint with set-only preservation
    Given an isolated User Preferences file already containing nominalization_density = 4.5
    And a calibration preview proposing prose_comparison = 0.00125 and max_sentence_length = 18 with destination path, canonical rewrite notice, and if_match token
    When the user explicitly approves saving the selected proposed leaves via "update_target_values" with scope "user" and the preview if_match token
    Then the User Preferences TOML file on disk records prose_comparison = 0.00125 and max_sentence_length = 18 verbatim
    And nominalization_density = 4.5 remains preserved untouched

  Scenario: Session-only Reading Load Posture override and Cancel perform zero disk writes
    Given a completed calibration preview with proposed leaves
    When the user selects "Use for this session only" or "Cancel"
    Then no call to "update_target_values" is made
    And the User Preferences directory and file modification timestamps remain byte-identical

Feature: Additive if_match precondition, backward compatibility, and cross-process cooperation

  Scenario: Existing non-calibration caller omitting if_match remains backward-compatible
    Given an isolated User Preferences directory
    When a caller invokes "update_target_values" with scope "user" and set { "mean_sentence_length": 16.0 } without if_match
    Then the write succeeds and persists mean_sentence_length = 16.0

  Scenario: Absent-to-created if_match sentinel rejects stale creation and preserves competing CLI leaf
    Given an isolated User Preferences directory where cogload-preferences.toml does not exist
    When "preview_calibration" returns an absent-file if_match token proposing max_sentence_length = 18
    And a separate CLI process runs "sesame-street-reader preferences set mean_sentence_length=15" before the MCP save commits
    And the client calls "update_target_values" with scope "user", set { "max_sentence_length": 18 }, and the stale absent-file if_match token
    Then the server refuses with structured code "if_match_mismatch" and text containing "Nothing was written"
    And cogload-preferences.toml on disk contains mean_sentence_length = 15 and does not contain max_sentence_length
    When the client runs a fresh "preview_calibration" and saves max_sentence_length = 18 with the new if_match token
    Then the save succeeds and cogload-preferences.toml on disk contains both mean_sentence_length = 15 and max_sentence_length = 18

  Scenario: Cooperating concurrent CLI and MCP writers preserve distinct leaves without silent overwrite
    Given an isolated User Preferences file containing nominalization_density = 4.5
    And a calibration preview captured if_match from that snapshot proposing max_sentence_length = 18
    When a CLI process runs "sesame-street-reader preferences set mean_sentence_length=15" concurrently with an MCP "update_target_values" call saving max_sentence_length = 18 with that if_match
    Then cogload-preferences.toml parses validly with nominalization_density = 4.5 and mean_sentence_length = 15 preserved
    And either the MCP call committed before the CLI call (so both mean_sentence_length = 15 and max_sentence_length = 18 survive on disk) or the MCP call failed with structured code "if_match_mismatch" and "Nothing was written" leaving max_sentence_length absent

Feature: Progressive host fallback capability gating and telemetry privacy

  Scenario: Host without form elicitation (such as Pi) receives zero elicitation requests
    Given an MCP client whose negotiated capabilities do not advertise form elicitation
    When the client runs "start_calibration" and "preview_calibration"
    Then the server returns zero InputRequests and completes the full preview-before-save flow cleanly

  Scenario: Calibration telemetry exports operational metrics without private content
    Given an MCP Server wired to an in-memory OpenTelemetry exporter
    When a client executes "start_calibration", "preview_calibration" with sentinel inline prose "PRIVATE_PROSE_TOKEN", and "update_target_values" with an if_match token
    Then exported spans and metrics record only operational tool attributes
    And zero span or metric attributes contain "PRIVATE_PROSE_TOKEN", rating labels, filesystem paths, or the if_match value
```

### Client Card Harness (`node --test`) & Real-Host Verification Scenarios

_The scenarios below verify client-side MCP App card behavior in Seam 6 (`node --test` against the production embedded script) and in the pre-release real-host operator gate (`host-verification-matrix.md`); they are client/UI contracts, not binary CLI assertions._

```gherkin
Feature: Embedded MCP App card post-dispatch Save lock, unknown-outcome verification, and degraded handoff

  Scenario: Ambiguous save outcome locks Save, checks personal snapshot read-only, and never proves rollback
    Given an MCP App card displaying an approved preview
    When the user clicks Save and "update_target_values" times out or returns a malformed response
    Then the card enters saveState "unknown", keeps Save disabled on that preview, and does not claim rollback or retry the write
    When the user triggers read-only verification
    Then the card calls "preview_calibration" with observations [] (never "list_target_values") and displays current personal values without claiming which writer wrote them
    And Save remains unavailable until a fresh "preview_calibration" with observations returns a new preview and the user explicitly approves again

  Scenario: Cancelling after a write is dispatched does not promise to undo the write
    Given an MCP App card whose "update_target_values" call has already been dispatched with an unknown outcome
    When the user chooses Cancel
    Then the card issues zero additional write calls and explicitly states that cancellation does not undo or prevent the already-dispatched write

  Scenario: Degraded MCP App card without serverTools hands off ratings only without prose or save approval
    Given an MCP App host reporting hostCapabilities.serverTools as false
    When the user rates Curated Samples and triggers preview handoff in the card
    Then the card sends zero "tools/call" requests
    And the handoff payload contains only sample/document rating identifiers with auto_save false and save_approved false
    And zero raw Document prose or if_match tokens appear in the handoff payload
```

---

## Staged Glossary Updates

Fold these three staged terms into **Slice 1** (updating `CONTEXT.md` and both byte-identical glossary mirrors together—`skills/cognitive-load-writer/references/glossary.md` and `.agents/skills/cognitive-load-writer/references/glossary.md`—so glossary mirror tests stay green):

### Calibration Session
A bounded, interactive onboarding or tuning flow that accepts either user-provided Documents or Curated Samples, previews proposed Target Values derived from the resulting Calibration Evidence, and offers an explicit save to User Preferences.

### Calibration Evidence
Available Cognitive Load Reading and Writing Metric measurements paired with a reader's stated fit for the current Reading Load Posture. Calibration Evidence informs proposed Target Values and is not persisted as universal quality bands.

### Curated Sample
A compact, bundled Markdown excerpt crafted to highlight specific Cognitive Load Reading and Writing Metric characteristics so a reader can calibrate Target Values without supplying their own Documents or relying on prescribed Target Values.

---

## Out of Scope

- Cloud services, hosted calibration backends, external user accounts, or remote telemetry exporting `Document` prose, ratings, or local paths.
- Built-in universal default `Target Value`s, persisted `bad`/`good`/`better` scoring bands in TOML, or pass/fail CI gating (`ADR 0005` neutrality stays intact).
- Standalone external web or desktop GUI applications outside `MCP Host`s and bundled skills.
- Calibration of `Simple Readability Metrics` (`analyze`).
- Interactive CLI TUI wizard and batch calibration CLI commands (`preferences` CLI stays non-interactive and agent-safe; existing inspection and editing commands remain available).
- Guided `Project Config` calibration in v1 onboarding (guided calibration writes only to `User Preferences` after preview and explicit approval; existing explicit project edits via `update_target_values` remain unchanged).
- Proactive recalibration nudges and tracking repeated target overrides during everyday writing (readers may return to a `Calibration Session` deliberately).
- Silent or automatic preference writes, or bypassing `Folder Grant`s or `Sidecar` model download consent.
- Automatic authoring or mutation of `Vocabulary Set`s during calibration.
- Named `User Preferences` posture files, TOML posture tables, and CLI/MCP `--posture` selector flags in v1 (keep one saved `User Preferences` baseline and live `Reading Load Posture` session overrides; `ADR 0005` unchanged).
- Unsetting existing `User Preferences` leaves inside the `Calibration Session` preview (calibration applies set-only additive patches; existing explicit unset workflows remain available).

---

## Further Notes

- **Provisional Desktop Compatibility Posture:** Until the pre-release operator verification checklist in `host-verification-matrix.md` is executed against the built candidate binary on real desktop hosts (macOS `arm64` and Windows `x64`), desktop MCP App UI card support and wire details remain **provisional**. Release notes, `README`, `SETUP`, and plugin metadata MUST cite only observed host/version/platform evidence.
- **Pre-Release Operator Checklist:** Before release, an operator MUST run the isolated-config verification steps in `host-verification-matrix.md` (`XDG_CONFIG_HOME` / `%APPDATA%` + a valid `[targets]` `Project Config` fixture + read-only `Folder Grant`), record observed outcomes per host/version/platform (covering at least one live interactive desktop route end to end, precision TOML round-trip, stale `if_match` refusal, degraded `serverTools: false` handoff, and Pi/Oh My Pi fallback), and collect Peter's light- and dark-mode visual aesthetics sign-off.
- **Throwaway Prototype Boundary:** The Ticket `06` prototype (`calibration-card.html` with standalone browser demo fixtures and `verify_card.mjs`) serves strictly as design evidence. Production implementation MUST embed a clean production card asset with zero demo fixtures and zero standalone mock transport shell.
