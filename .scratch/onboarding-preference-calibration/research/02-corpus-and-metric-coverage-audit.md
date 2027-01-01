# Ticket 02 Audit: Existing Example Documents, 15-Leaf Schema & Metric Coverage

- **Ticket**: `02` (`task-afk-local`, read-only local audit)
- **Measurement environment**: Repo `HEAD` built via `go build` to a temporary directory (removed after run), invoked as `cogload --json <file>` with isolated `XDG_CONFIG_HOME` (active Vocabulary Set: built-in `engineering` only; zero active User Preferences or Project Config), matching a clean post-install external user. Both `spacy` (`en_core_web_trf`) and `gliner` (`urchade/gliner_small-v2.1`) were already installed locally (zero downloads or installs performed). Pure-Go degradation was verified with `SESAME_SIDECAR_NO_DAEMON=1` and a non-existent `SESAME_SIDECAR_PYTHON`.

---

## 1. Canonical 15-Leaf Schema, Bounds, Directionality & Availability Tiers

Source: `internal/preferences/schema.go:15-31`, `internal/preferences/parse.go:92-119`, `internal/preferences/diff.go:31-41`, `internal/measure/payload.go:870-1057`, `internal/cogload/`, and `skills/cognitive-load-writer/references/targets-and-preferences.md:36-62`.

All 13 **Cognitive Load Reading and Writing Metrics** map to **15 canonical Target Value leaves** (`paragraph_length` and `entity_layer_churn` are composite parents with 2 leaves each). Every leaf computes `Diff = Measured - Target` on unrounded values, rejects `NaN`/`Inf` and out-of-range values, and requires TOML integers on integer leaves.

| # | Canonical Leaf Key | Cognitive Load Metric | Type | Bounds | Directionality | Tier | Granularity (`targets.*`) | Unmeasurable / Minimum-Input Semantics |
|---:|---|---|---|---|---|---|---|---|
| 1 | `mean_sentence_length` | Mean Sentence Length | float | `[0, +∞)` | Lower is lighter | Pure-Go (8) | Doc, Section | `0` when `Sentences == 0` |
| 2 | `flesch_kincaid_grade` | Flesch-Kincaid Grade Level | float | `(-∞, +∞)` (finite) | Lower is lighter | Pure-Go (8) | Doc, Section | Omitted (`n/a`) when `Sentences == 0` or `ProseWords == 0`; unclamped |
| 3 | `max_sentence_length` | Max Sentence Length | **int64** | `[0, +∞)` | Lower is lighter | Pure-Go (8) | Doc, Sentence | `0` when `Sentences == 0` |
| 4 | `paragraph_length.mean` | Paragraph Length (mean) | float | `[0, +∞)` | Lower is lighter | Pure-Go (8) | Doc | `0` when `Blocks == 0` |
| 5 | `paragraph_length.max` | Paragraph Length (max) | **int64** | `[0, +∞)` | Lower is lighter | Pure-Go (8) | Doc, Block | `0` when `Blocks == 0` |
| 6 | `mtld` | MTLD | float | `[0, +∞)` | **Asymmetric** (see note) | Pure-Go (8) | Doc, Section | `status: "too_short"` if `< 100` eligible Words (excludes Code Spans, Identifiers, numbers); `status: "undefined"` if forward or backward factors `== 0` |
| 7 | `nominalization_density` | Nominalization Density | float | `[0, 100]` | Lower is lighter | Pure-Go (8) | Doc, Block | Doc has no word floor (`0` if `Words == 0`); per-Block requires `>= 20` Words (`too_short` below 20) |
| 8 | `prose_comparison` | Prose Comparison & Pseudo-Table Density | float | `[0, +∞)` | Lower is lighter | Pure-Go (8) | Doc, Section, Block | Pure-Go lexicon + slot + Spec Token formula; `0.5` Section factor when `Section.Tables >= 1` |
| 9 | `mean_t_unit_length` | Mean T-Unit Length | float | `[0, +∞)` | Lower is lighter | `spacy` (+4) | Doc, Section | `status: "unavailable"` without spaCy; `status: "ok", value: 0` if `TUnits == 0` (all fragments) |
| 10 | `clauses_per_t_unit` | Clauses per T-Unit | float | `[0, +∞)` | Lower is lighter | `spacy` (+4) | Doc, Section | `status: "unavailable"` without spaCy; `status: "ok", value: 0` if `TUnits == 0` (all fragments) |
| 11 | `requirement_action_density` | Requirement / Action Density | float | `[0, +∞)` | Lower is lighter | `spacy` (+4) | Doc, Section, Block, Sentence | `status: "unavailable"` without spaCy; `0` when `Sentences == 0` |
| 12 | `list_as_prose` | List-as-Prose / Enumeration Density | float | `[0, 100]` | Lower is lighter | `spacy` (+4) | Doc, Section | `status: "unavailable"` without spaCy; `0` when `Sentences == 0` |
| 13 | `entity_layer_churn.mean_distinct_entities` | Entity / Layer Churn (mean) | float | `[0, +∞)` | Lower is lighter | `spacy+gliner` (+3) | Doc, Section, Block | `status: "unavailable"` unless **both** `spacy` and `gliner` are available (`internal/cogload/entities.go:77`) |
| 14 | `entity_layer_churn.transition_rate` | Entity / Layer Churn (rate) | float | `[0, 1]` | Lower is lighter | `spacy+gliner` (+3) | Doc, Section, Block | `status: "unavailable"` without `spacy+gliner`; `transition_status: "too short"` (rate omitted) if no Prose Block has `>= 2` Entity-bearing Sentences (`internal/cogload/entities.go:566-588`) |
| 15 | `diagrammable_prose` | Diagrammable Prose Density | float | `[0, +∞)` | Lower is lighter | `spacy+gliner` (+3) | Doc, Section, Block | `status: "unavailable"` unless **both** `spacy` and `gliner` are available (`internal/cogload/diagrammable.go:173-201`); requires structural compounding gate (`any axis >= 2`, OR `>= 2` axes each `>= 1` with total `>= 3`); `0.5` Section factor when `Section.Diagrams >= 1` |

### Tier Availability & Unavailability Contract
- **Pure-Go tier (8 leaves, 7 metrics)**: `mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length`, `paragraph_length.mean`, `paragraph_length.max`, `mtld`, `nominalization_density`, `prose_comparison`. Verified live via `SESAME_SIDECAR_NO_DAEMON=1 SESAME_SIDECAR_PYTHON=<nonexistent>` on `docs/legacy_examples/always_bad.md`: all 8 leaves returned `ok` with identical values; all 7 remaining leaves returned `status: "unavailable"`, omitted `value` (and `transition_rate`), and populated `reason`.
- **`spacy`-only tier (+4 leaves → 12 cumulative, 11 metrics)**: adds `mean_t_unit_length`, `clauses_per_t_unit`, `requirement_action_density`, `list_as_prose` (`internal/cogload/cogload.go:635`, `actions.go:55`, `enumerations.go:34` gate only on `w.syntaxParsed`). When `spacy` runs without `gliner`, `entities.go:77-94` and `diagrammable.go:182-200` mark the remaining 3 leaves `unavailable` with `"GLiNER: <reason>"`.
- **`spacy+gliner` full tier (+3 leaves → 15 cumulative, 13 metrics)**: adds `entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate`, and `diagrammable_prose`.
- **No fabricated zeros**: In `internal/measure/payload.go:926-929`, when a measured value pointer is `nil` (`unavailable`, `too_short`, `too short`, `undefined`, or `n/a`), JSON omits `value` and omits `targets.<leaf>.diff` while preserving configured `target` and `source`.
- **Asymmetric `mtld` directionality**: All 14 other leaves are lower-is-lighter; `mtld` is treated asymmetrically (`targets-and-preferences.md:58`, `docs/plans/metric-preferences.md:123`): a positive diff (`Measured > Target`) indicates synonym drift / lexical scatter (consolidate on Canonical Preferred Terms), whereas a negative diff (`Measured < Target`) is informational unless the prose feels artificially repetitive.
- **Calibration implication for Sidecar-less users**: A pure-Go user can calibrate **8 of 15 leaves** immediately (including `prose_comparison` and `mtld`), while the 7 Sidecar-dependent leaves MUST remain unset / reported as `unavailable` (never defaulted to `0`) unless the user consents to Sidecar setup.

---

## 2. Empirical Measurements Across Existing Repository Examples

### 2.1 Full Repository Example Files (9 files)

| File | Raw Bytes | Words | Sent | MTLD Elig | Sec / Blk | Tbl / Diag | MSL | FKG | MaxS | Para Mean / Max | MTLD | Nom% | MLTU | Cl/TU | Act | List% | ELC Mean | ELC Rate | PC | DP (CF/ST/EI) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `docs/legacy_examples/always_bad.md` | 19,377 | 2,224 | 150 | 2,194 | 11 / 33 | 1 / 0 | 14.83 | 13.96 | 33 | 67.39 / 186 | 100.37 | 7.96 | 14.06 | 1.15 | 1.31 | 32.67 | 6.36 | 0.99 | 0.16 | 1.08 (`5/0/12`) |
| `docs/legacy_examples/better_still_dense.md` | 20,857 | 2,086 | 102 | 2,029 | 20 / 99 | 1 / 0 | 20.45 | 16.65 | 40 | 21.07 / 57 | 94.42 | 8.39 | 17.33 | 1.17 | 1.23 | 41.18 | 1.92 | 1.00 | 0.82 | 1.44 (`2/0/18`) |
| `docs/legacy_examples/good.md` | 20,983 | 2,150 | 176 | 2,105 | 20 / 122 | 1 / 0 | 12.22 | 13.06 | 32 | 17.62 / 62 | 83.86 | 8.19 | 12.23 | 1.14 | 1.14 | 26.70 | 1.80 | 0.81 | 0.74 | 0.70 (`1/0/9`) |
| `docs/legacy_examples/ctpo.md` | 3,066 | 315 | 19 | 298 | 5 / 17 | 1 / 0 | 16.58 | 14.75 | 30 | 18.53 / 54 | 137.20 | 6.67 | 21.17 | 1.33 | 1.16 | 47.37 | 2.06 | 1.00 | 1.11 | 0.00 (`0/0/0`) |
| `docs/legacy_examples/pmm.md` | 2,268 | 223 | 17 | 217 | 5 / 16 | 1 / 0 | 13.12 | 14.49 | 32 | 13.94 / 40 | 69.90 | 11.21 | 20.00 | 1.50 | 0.71 | 5.88 | 0.94 | 1.00 | 0.67 | 0.00 (`0/0/0`) |
| `docs/legacy_examples/support.md` | 5,221 | 535 | 44 | 506 | 4 / 43 | 1 / 0 | 12.16 | 12.64 | 34 | 12.44 / 34 | 104.60 | 6.73 | 12.00 | 1.30 | 1.14 | 27.27 | 0.86 | `too short` | 1.78 | 0.00 (`0/0/0`) |
| `docs/example_bad/example_bad.md` | 16,603 | 2,090 | 47 | 1,979 | 12 / 40 | 0 / 0 | 44.47 | 26.25 | 85 | 52.25 / 130 | 191.40 | 2.25 | 38.40 | 2.00 | 2.21 | 53.19 | 3.83 | 1.00 | 2.18 | 1.82 (`9/0/18`) |
| `docs/example_bad/example_bad-Revised.md` | 15,588 | 934 | 110 | 902 | 21 / 102 | 6 / 0 | 8.49 | 9.45 | 24 | 9.16 / 35 | 149.70 | 1.18 | 11.09 | 1.19 | 0.79 | 5.46 | 0.73 | 1.00 | 0.78 | 0.80 (`2/0/3`) |
| `skills/cognitive-load-writer/references/examples.md` | 15,289 | 1,029 | 64 | 972 | 12 / 41 | 6 / 1 | 16.08 | 12.93 | 40 | 25.10 / 113 | 127.10 | 3.79 | 14.80 | 1.46 | 1.28 | 14.06 | 1.00 | 0.75 | 1.73 | 1.14 (`12/0/0`) |

### 2.2 Embedded Concrete Excerpts Inside `skills/cognitive-load-writer/references/examples.md` (7 excerpts)

| Embedded Excerpt | Raw Bytes | Words | Sent | MTLD Elig | Tbl / Diag | MSL | FKG | MaxS | Para Mean / Max | MTLD | Nom% | MLTU | Cl/TU | Act | List% | ELC Mean | ELC Rate | PC | DP (CF/ST/EI) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `part1_before` (`always_bad` para) | 920 | 113 | 6 | 110 | 0 / 0 | 18.83 | 16.96 | 28 | 113.00 / 113 | 62.19 | 4.43 | 18.00 | 1.17 | 1.67 | 16.67 | 10.00 | 1.00 | 0.00 | 0.00 (`0/0/0`) |
| `part1_intermediate` (`better_still_dense` bullets) | 625 | 70 | 2 | 66 | 0 / 0 | 35.00 | 23.45 | 39 | 35.00 / 39 | `too_short` | 4.29 | 0.00* | 0.00* | 0.50 | 50.00 | 1.50 | `too short` | 2.14 | 0.00 (`0/0/0`) |
| `part1_after` (`good` bullets) | 959 | 116 | 10 | 112 | 0 / 0 | 11.60 | 14.11 | 22 | 16.57 / 27 | 38.62 | 5.17 | 11.60 | 1.10 | 1.40 | 10.00 | 1.00 | 1.00 | 1.29 | 0.00 (`0/0/0`) |
| `part3_before` (Rootly/Datadog/PagerDuty prose) | 437 | 75 | 3 | 75 | 0 / 0 | 25.00 | 13.04 | 30 | 75.00 / 75 | `too_short` | 8.00 | 12.50 | 1.50 | 2.67 | 33.33 | 7.00 | 1.00 | **0.00** | 4.00 (`3/0/0`) |
| `part3_after` (framing + table) | 472 | 10 | 1 | 10 | 1 / 0 | 10.00 | 16.63 | 10 | 10.00 / 10 | `too_short` | 10.00 | 10.00 | 1.00 | 1.00 | 0.00 | 1.00 | `too short` | 0.00 | 0.00 (`0/0/0`) |
| `part4_before` (Token Refresh Policy prose) | 444 | 73 | 2 | 70 | 0 / 0 | 36.50 | 17.69 | 40 | 73.00 / 73 | `too_short` | 0.00 | 24.33 | 3.00 | 4.00 | 0.00 | 2.00 | 0.00 | 0.00 | **10.27** (`7/0/0`) |
| `part4_after` (Mermaid + framing + bullets) | 1,022 | 67 | 5 | 63 | 0 / 1 | 13.40 | 10.24 | 18 | 13.40 / 18 | `too_short` | 1.49 | 15.25 | 1.50 | 1.40 | 0.00 | 0.20 | `too short` | 2.24 | 1.87 (`2/0/0`) |

*\*Note on `part1_intermediate`: both semicolon-packed bullet items omit terminal periods and begin with bold labels (`- **Label:** Replace …`), causing spaCy to classify both Sentences as fragments (`TUnits == 0`). `cogload` therefore emits `status: "ok", value: 0` for `mean_t_unit_length` and `clauses_per_t_unit`. Curated Samples MUST use complete finite Sentences ending in periods so `TUnits > 0`.*

---

## 3. Leaf-by-Leaf Coverage Analysis & Concrete Gaps

### 3.1 Observed Range Across the 8 Standalone Example Documents (`legacy_examples/` + `example_bad/`)

| Leaf Key | Observed Min → Max (8 Standalone Docs) | Exercised Well? | Coverage Gap for Preference Calibration |
|---|---|---|---|
| `mean_sentence_length` | `8.49` (`example_bad-Revised`) → `44.47` (`example_bad`) | Partial | Strong mid/high spread (`12.16–44.47`), but only 1 doc `< 12` (`8.49`) and **zero** ultra-plain `"too easy to read"` samples (`~6–8` MSL paired with low FKG). |
| `flesch_kincaid_grade` | `9.45` (`example_bad-Revised`) → `26.25` (`example_bad`) | **Gap (low end)** | **Zero** docs below Grade `9.45` (all 6 `legacy_examples/` are Grade `12.64–16.65`). No `"too easy to read"` anchor (`FKG ~5–8`). |
| `max_sentence_length` | `24` (`example_bad-Revised`) → `85` (`example_bad`) | Partial | Good mid/high (`30–85`), weak low end (`< 20` absent in standalone docs). |
| `paragraph_length.mean` | `9.16` (`example_bad-Revised`) → `67.39` (`always_bad`) | Good | Covers compact bullets (`9–21`) through wall-of-text paragraphs (`52–67`). |
| `paragraph_length.max` | `34` (`support`) → `186` (`always_bad`) | Good | Covers short (`34–62`) through severe walls (`130–186`); mild gap `< 30`. |
| `mtld` | `69.90` (`pmm`) → `191.40` (`example_bad`) | **Gap (low end & length trap)** | 7 of 8 docs sit at `83.86–191.40`; **zero** standalone docs demonstrate tight Canonical Preferred Term reuse (`MTLD ~45–65`). Meanwhile **5 of 7** `examples.md` excerpts fail the `>= 100` eligible Words minimum (`too_short`). |
| `nominalization_density` | `1.18%` (`example_bad-Revised`) → `11.21%` (`pmm`) | **Gap (high end & isolation)** | `example_bad` is low (`2.25%`) despite being "bad"; `legacy_examples` cluster tightly at `6.67%–8.39%`. **Zero** examples show heavy bureaucratic nominalization (`14%–20%+`) cleanly contrasted against active-verb prose (`< 3%`). |
| `mean_t_unit_length` | `11.09` (`example_bad-Revised`) → `38.40` (`example_bad`) | Good | Covers `11.09–38.40`; slight gap at `< 10` (choppy simple clauses). |
| `clauses_per_t_unit` | `1.14` (`good`) → `2.00` (`example_bad`) | Partial | Most standalone docs cluster at `1.14–1.50`; only `part4_before` (`3.00`) shows deep clause stacking, and it is `< 100` Words. |
| `requirement_action_density` | `0.71` (`pmm`) → `2.21` (`example_bad`) | Partial | Good `0.71–2.21`, but severe obligation-packing (`3.0–4.0+`) appears only in `part4_before` (`4.00`, `too_short` for MTLD). |
| `list_as_prose` | `5.46%` (`example_bad-Revised`) → `53.19%` (`example_bad`) | Good | Broad spread (`5.46%`, `5.88%`, `26.70%`, `32.67%`, `41.18%`, `47.37%`, `53.19%`). |
| `entity_layer_churn.mean_distinct_entities` | `0.73` (`example_bad-Revised`) → `6.36` (`always_bad`) | Good | Broad spread (`0.73`, `0.86`, `0.94`, `1.80`, `1.92`, `2.06`, `3.83`, `6.36`). |
| `entity_layer_churn.transition_rate` | `0.81` (`good`) → `1.00` (5 docs); `support` = `too short` | **Severe Gap (`0.00–0.74`)** | **Zero** standalone docs have a low or moderate `transition_rate` (`0.00–0.74`). Every measurable full doc is pinned at `0.81–1.00` (even `example_bad-Revised` hits `1.00` because its few multi-sentence blocks switch entities once). |
| `prose_comparison` | `0.16` (`always_bad`) → `2.18` (`example_bad`) | **Severe Gap (high end)** | **Zero** repo docs or excerpts score `> 2.24`. Even the dedicated comparison example (`examples.md#part3_before`) scores **`0.00`** because its connectors (`even if`, `but`, `finally`) are outside `comparisonPhrases` and it has zero Repeated Attribute Slots or Spec Tokens. |
| `diagrammable_prose` | `0.00` (3 docs) → `1.82` (`example_bad`) | **Severe Gap (density & `ST` axis)** | **Zero** standalone docs score `> 1.82`. **`state_transition_units` (`ST`) is `0` across all 9 files and all 7 embedded excerpts.** Only `part4_before` scores high (`10.27`), solely on `CF: 7` (with `ST: 0, EI: 0`), and it is `too_short` for `mtld`. |

### 3.2 Domain Suitability Note (Why Repo Examples Cannot Be Reused Verbatim as Curated Samples)
1. **Length**: The main contrast docs (`always_bad.md`, `better_still_dense.md`, `good.md`, `example_bad.md`, `example_bad-Revised.md`) are **934–2,224 Words (15.6–21.0 KB each)** — far too long for a reader to rate interactively inside an onboarding card or chat prompt.
2. **Domain specificity**: `docs/legacy_examples/*` are internal Microsoft Teams / "Stack Internal" delivery plans ("Knowledge Layer", "Trust Layer", "Hangfire:MicrosoftTeams:Enabled", "Entra"). External users calibrating personal preferences benefit from compact, domain-general technical prose.
3. **Confounded dimensions**: Every long repo doc varies many metrics simultaneously (e.g., `example_bad.md` has extreme MSL/FKG/MLTU/List% yet *very low* `nominalization_density = 2.25%` and mild `prose_comparison = 2.18` / `diagrammable_prose = 1.82`), making it impossible to isolate specific dimensions without purpose-built compact **Curated Samples**.

---

## 4. MCP Response-Size Audit (`20,480` / `65,536` Byte Limits)

Source: `internal/mcpserver/limits.go:15-137`, `internal/mcpserver/access.go:18-20`, `internal/mcpserver/read_workflow.go:104-106`, `internal/mcpserver/measure_document.go`, `internal/mcpserver/measure_sections.go`.

### 4.1 Exact MCP Enforcement Mechanics
- **Input limit**: `maxDocumentBytes = 1 MiB` (`1,048,576` bytes) for both `path` reads and inline `text` (`access.go:20`).
- **Output limits for every capped tool** (`measure_document`, `measure_sections`, `list_target_values`, `list_vocabulary_sets`, `update_target_values`, and any new capped calibration tool):
  - `MaxTextBytes = 20,480` bytes (20 KiB) on the UTF-8 decoded bytes of `Content[*].Text`.
  - `MaxResultBytes = 65,536` bytes (64 KiB) on the UTF-8 JSON-encoded `CallToolResult` including `resultTypeExtra` (`,"resultType":"complete"`, 24 bytes) and `_meta.serverInfo` (~105 bytes).
- **Double-copy rule (`limits.go:126-137`)**: Every capped tool emits compact JSON `encoded` **twice** — once as `Content[0].Text` (a JSON-escaped string) and once as `StructuredContent` (raw JSON). Therefore:
  - `text_bytes = len(encoded) <= 20,480`
  - `result_bytes ≈ (2 + escape_overhead) * len(encoded) + ~200 <= 65,536`
  - Because JSON string escaping adds ~5–15% (worst case ~25% for heavily quoted/newline Markdown), **`MaxTextBytes = 20,480` is ALWAYS the binding limit** (`20,480 × 2.25 + 200 ≈ 46,280 <= 65,536`).
- **Exemption**: `read_workflow` is explicitly exempt from `cappedTools` (`limits.go:26-28`) and serves embedded Markdown from `skills.Files` (`skills/embed.go:14-19`).

### 4.2 Exact Measured MCP Payload Sizes for Existing Repo Examples

| File | Raw MD Bytes | CLI Compact JSON | `measure_document` `text` / `result` (bytes) | Fits `measure_document`? | `measure_sections` ALL sections (`include_text=false`) `text` / `result` | `measure_sections` ALL sections (`include_text=true`) `text` / `result` |
|---|---:|---:|---:|---|---:|---:|
| `docs/legacy_examples/always_bad.md` | 19,377 | 78,777 | 4,662 / 10,015 | Yes (1 page) | 54,989 / 117,127 *(overflows 20 KiB)* | 75,950 / 159,888 *(overflows)* |
| `docs/legacy_examples/better_still_dense.md` | 20,857 | 126,722 | 5,521 / 11,805 | Yes (1 page) | 102,891 / 219,233 *(overflows)* | 124,262 / 262,664 *(overflows)* |
| `docs/legacy_examples/good.md` | 20,983 | 150,745 | 5,557 / 11,876 | Yes (1 page) | 125,720 / 267,851 *(overflows)* | 148,251 / 313,928 *(overflows)* |
| `docs/legacy_examples/ctpo.md` | 3,066 | 25,743 | 3,795 / 8,191 | Yes (1 page) | 19,482 / 41,689 *(barely fits)* | 23,144 / 49,154 *(overflows 20 KiB)* |
| `docs/legacy_examples/pmm.md` | 2,268 | 22,797 | 3,776 / 8,151 | Yes (1 page) | 17,739 / 37,985 *(fits)* | 20,234 / 43,083 *(barely fits)* |
| `docs/legacy_examples/support.md` | 5,221 | 45,357 | 3,658 / 7,897 | Yes (1 page) | 37,531 / 80,119 *(overflows)* | 42,839 / 90,968 *(overflows)* |
| `docs/example_bad/example_bad.md` | 16,603 | 70,372 | 4,906 / 10,502 | Yes (1 page) | 49,050 / 104,597 *(overflows)* | 67,658 / 142,191 *(overflows)* |
| `docs/example_bad/example_bad-Revised.md` | 15,588 | 113,204 | 5,266 / 11,292 | Yes (1 page) | 100,904 / 215,169 *(overflows)* | 110,889 / 235,778 *(overflows)* |
| `skills/cognitive-load-writer/references/examples.md` | 15,289 | 60,553 | 4,805 / 10,308 | Yes (1 page) | 47,772 / 101,866 *(overflows)* | 57,835 / 122,404 *(overflows)* |

### 4.3 Excerpt Sizing Budget for Bundled Curated Samples (Inputs to Tickets 04 & 05)
1. **Per-sample minimum length**: To keep all 15 leaves measurable (no `mtld: too_short` and no `entity_layer_churn.transition_rate: too short`), any **Curated Sample** covering `mtld` MUST contain **`>= 100` eligible Words** (typically **`120–160` total Words ≈ `850–1,200` bytes** of Markdown, accounting for Code Spans/Identifiers/numbers excluded from MTLD), with complete finite sentences ending in periods (so `TUnits > 0`) and multi-sentence Prose Blocks containing `>= 2` Entity-bearing Sentences (so `entity_layer_churn.transition_rate` is `ok`, not `too short`).
2. **Per-sample `measure_document` footprint**: A single 1-section, ~130-word (~1,000-byte) Curated Sample produces a `measure_document` response of **`~3,200–3,800` bytes (`text`) / `~7,000–8,200` bytes (`result`)**, fitting comfortably with >80% headroom under `MaxTextBytes = 20,480` and `MaxResultBytes = 65,536`. Even full `measure_sections` (`include_text=true`) on a single ~130-word sample fits well under `12,000` bytes (`text`).
3. **Multi-sample bundle footprint under `MaxTextBytes = 20,480`**:
   - Returning **all** Curated Samples in one capped MCP tool call with `~1,200` bytes Markdown + `~600` bytes metadata/precomputed-or-live summary each:
     - **5 samples**: `9,333 B` text / `19,253 B` result → **fits cleanly (46% of 20 KiB cap)**.
     - **6 samples**: `11,197 B` text / `23,061 B` result → **fits cleanly (55% of 20 KiB cap)**.
     - **8 samples**: `14,925 B` text / `30,677 B` result → **fits cleanly (73% of 20 KiB cap)**.
     - **8 samples at 1,500 B MD + 800 B metadata**: `18,989 B` text / `38,869 B` result → **near ceiling (93% of 20 KiB cap — fragile)**.
   - By contrast, bundling even **one** full legacy doc (`~19–21 KB` raw Markdown) cannot fit inside a single `20,480`-byte capped tool response at all.
   - **Design takeaway for Tickets 04 & 05**: Target **5–8 compact Curated Samples of ~120–160 Words (~850–1,200 bytes each)**, keeping total raw Markdown under `~7–9 KB` so the entire set + metadata + measurement summary fits in a single capped MCP response (`< 16 KB` text / `< 33 KB` result) — OR paginate / serve one sample per call if richer payloads are needed.

---

## 5. Summary of Actionable Design Requirements for Downstream Tickets

- **For Ticket 03 (Evidence Model & Target Math)**:
  - Handle 3 availability tiers cleanly: 8 Pure-Go leaves, +4 `spacy` leaves, +3 `spacy+gliner` leaves; never coerce `unavailable`/`too_short`/`too short`/`n/a`/`undefined` to `0`, and leave unsupported leaves unset.
  - Enforce `schema.go` types and bounds before preview/save: integer rounding (`int64`) for `max_sentence_length` and `paragraph_length.max`; bounded ranges `[0, 100]` for `nominalization_density` and `list_as_prose`, `[0, 1]` for `entity_layer_churn.transition_rate`, `[0, +∞)` for other non-negative leaves, and finite `(-∞, +∞)` for `flesch_kincaid_grade`.
  - Respect asymmetric `mtld` interpretation (avoid treating lower MTLD as blindly "always better" or raising an artificial floor conflict).
- **For Ticket 04 (Curated Sample Corpus Design)**:
  - Do **not** reuse `docs/legacy_examples/` or `docs/example_bad/` verbatim (too large at 15–21 KB, domain-specific, confounded, and missing critical coverage bands).
  - Purpose-author compact domain-neutral Markdown excerpts (`~120–160` Words / `~850–1,200` bytes each, `>= 100` MTLD-eligible Words, finite sentences ending in periods, multi-sentence blocks with `>= 2` Entity-bearing Sentences) that explicitly close the 6 empirically verified corpus gaps:
    1. **"Too easy / ultra-scannable" low-load anchor**: `FKG ~5–8`, `MSL ~6–10`, `max_sentence_length < 18`, short paragraphs.
    2. **Strong `prose_comparison` hotspot**: explicit `comparisonPhrases` (`whereas`, `instead of`, `compared to`) + Repeated Attribute Slots + Spec Tokens (`prose_comparison >= 8–15`), paired with a clean low-comparison contrast (`0–1`).
    3. **Multi-axis `diagrammable_prose` hotspot**: hits high density (`>= 6–12`) exercising **all three axes** — including **`State Transitions` (`ST`)** (currently `0` across the entire repo!) alongside `CF` and `EI`.
    4. **Low-to-moderate `entity_layer_churn.transition_rate` (`0.00–0.50`)** vs high churn (`0.85–1.00`): multi-sentence Prose Blocks staying anchored on one Primary Entity so `transition_rate` is measurable (`ok`) and spans `0.00` to `1.00`.
    5. **Isolated high `nominalization_density` (`14%–20%+`)** vs active-verb prose (`< 3%`).
    6. **Tight-terminology low `mtld` (`45–65`)** vs synonym-drift high `mtld` (`130–180+`), both strictly `>= 100` eligible Words.
- **For Ticket 05 (MCP Tool / UI Contract)**:
  - Keep any capped tool response strictly under `MaxTextBytes = 20,480` (the binding limit under `limits.go`'s double-copy encoding). A 5–8 sample set at `~1,000–1,200` bytes per excerpt comfortably fits in one response (`~9–15 KB` text / `~19–31 KB` result), and `read_workflow` remains exempt if skill reference docs carry supplementary examples.
