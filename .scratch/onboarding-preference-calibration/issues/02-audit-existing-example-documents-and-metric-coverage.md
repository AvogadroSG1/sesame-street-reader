# 02: Audit existing example documents and Go-only vs full metric coverage

- **ID**: `02`
- **Type**: `task-afk-local`
- **Status**: `closed`
- **Blocked by**: None

## Question

Run safe read-only local measurements and inventory across existing repository example documents (`docs/legacy_examples/`, `docs/example_bad/`, and `skills/cognitive-load-writer/references/examples.md`), `internal/preferences/schema.go`, and `internal/cogload/` metric ranges/dependencies. Report: (1) which of the 15 Target Value leaves each existing example exercises and which dimensions (e.g., `prose_comparison`, `diagrammable_prose`, `nominalization_density`, `mtld`, `entity_layer_churn`) have coverage gaps, (2) leaf availability across pure-Go (8 leaves) vs `spacy` (+4) vs `spacy+gliner` (+3), and (3) excerpt sizes and byte counts relative to the 20,480 / 65,536-byte MCP response limits. Do not modify any files.

## Answer

Full structured measurements, leaf tables, and byte-budget calculations are recorded in [research/02-corpus-and-metric-coverage-audit.md](../research/02-corpus-and-metric-coverage-audit.md). All measurements ran read-only against a clean isolated `XDG_CONFIG_HOME` (built-in `engineering` Vocabulary Set only, zero active Target Values) using the already-installed local `spacy+gliner` Sidecar, plus a verified pure-Go pass (`SESAME_SIDECAR_NO_DAEMON=1`, missing `SESAME_SIDECAR_PYTHON`).

### 1. Coverage of the 15 Target Value Leaves & Empirical Gaps

Across the 8 standalone example files (`docs/legacy_examples/*`, `docs/example_bad/*`), `skills/cognitive-load-writer/references/examples.md`, and its 7 embedded excerpts, existing repo documents are **not sufficient to reuse verbatim as Curated Samples** (the main pairs are 934–2,224 Words / 15.6–21.0 KB, domain-specific to Microsoft Teams / Stack Internal or C# cloud messaging, and confound multiple dimensions). Six concrete coverage gaps emerged:

1. **`prose_comparison` (severe high-end gap):** Never exceeds **`2.18`** across all 9 files (`0.16–2.18`), and the dedicated prose-comparison excerpt (`examples.md#part3_before`) scores **`0.00`** because its connectors (`even if`, `but`, `finally`) fall outside `comparisonPhrases` with zero Repeated Attribute Slots or Spec Tokens.
2. **`diagrammable_prose` (severe density & `ST` axis gap):** Never exceeds **`1.82`** across all 9 full files (`ctpo`, `pmm`, `support` are `0.00`). **`state_transition_units` (`ST`) is `0` across every file and excerpt in the repository.** Only `examples.md#part4_before` reaches high density (`10.27`, purely `CF: 7`), and it is too short (`70` eligible Words) for `mtld`.
3. **`entity_layer_churn.transition_rate` (severe `0.00–0.74` gap + `too short` trap):** Every measurable standalone file is pinned between **`0.81` and `1.00`** (even `example_bad-Revised.md` scores `1.00`), while `support.md` and 4 of 7 excerpts report `too short` because no Prose Block has `>= 2` Entity-bearing Sentences. Zero standalone docs demonstrate low-to-moderate transition rates (`0.00–0.50`).
4. **`mtld` (`>= 100` eligible Words floor & low-end gap):** 5 of 7 embedded excerpts in `examples.md` report **`too_short`** (`10–75` eligible Words). Standalone files cluster high (`83.86–191.40`, with only `pmm.md` at `69.90`); zero standalone files demonstrate tight Canonical Preferred Term consistency (`~45–65`). Note also that `mtld` is the sole **asymmetric** leaf (`Diff = Measured - Target`: positive diff signals synonym drift; negative diff is informational).
5. **`nominalization_density` (high-end & isolation gap):** `example_bad.md` is unexpectedly low (`2.25%`), and `legacy_examples/` cluster tightly at `6.67%–8.39%` (max `11.21%` in `pmm.md`). Zero examples show severe abstract/bureaucratic nominalization (`14%–20%+`) contrasted against plain active prose (`< 3%`).
6. **`flesch_kincaid_grade` / `"too easy to read"` low-end gap:** Lowest standalone `flesch_kincaid_grade` is **`9.45`** (`example_bad-Revised.md`; all 6 `legacy_examples/` are `12.64–16.65`). Zero repo docs provide a Grade `5–8` / `MSL 6–10` `"too easy to read"` anchor.

*(Additional parser subtlety observed on `examples.md#part1_intermediate`: bullet items without terminal periods parsed as 0 T-units / 2 fragments, yielding `status: "ok", value: 0` for `mean_t_unit_length` and `clauses_per_t_unit`. Purpose-built Curated Samples must use complete finite Sentences ending in periods.)*

### 2. Leaf Availability Across Pure-Go (8) vs `spacy` (+4) vs `spacy+gliner` (+3)

Confirmed against `internal/preferences/schema.go`, `internal/preferences/parse.go`, `internal/cogload/`, and `internal/measure/payload.go`:

- **Pure-Go — 8 leaves (7 Cognitive Load Metrics):** `mean_sentence_length` (float `[0,+∞)`), `flesch_kincaid_grade` (float `(-∞,+∞)` finite, `n/a` if no sentences/prose words), `max_sentence_length` (**int64** `[0,+∞)`), `paragraph_length.mean` (float `[0,+∞)`), `paragraph_length.max` (**int64** `[0,+∞)`), `mtld` (float `[0,+∞)`, asymmetric, `too_short` `< 100` eligible Words), `nominalization_density` (float `[0,100]`, block floor `20` Words), `prose_comparison` (float `[0,+∞)`).
- **`spacy` (`en_core_web_trf`) — +4 leaves (12 cumulative, 11 metrics):** `mean_t_unit_length` (float `[0,+∞)`), `clauses_per_t_unit` (float `[0,+∞)`), `requirement_action_density` (float `[0,+∞)`), `list_as_prose` (float `[0,100]`).
- **`spacy+gliner` (`urchade/gliner_small-v2.1`) — +3 leaves (15 cumulative, 13 metrics):** `entity_layer_churn.mean_distinct_entities` (float `[0,+∞)`), `entity_layer_churn.transition_rate` (float `[0,1]`, `too short` without a block having `>= 2` Entity-bearing Sentences), `diagrammable_prose` (float `[0,+∞)`, structural compounding gate + `0.5` diagram factor).
- **Unavailability semantics:** Missing Sidecar models omit `value` (and `targets.<leaf>.diff`) and return `status: "unavailable"` with `reason` — never `0`. When `spacy` is present without `gliner`, 12 leaves measure normally and the 3 GLiNER leaves report `unavailable` with `"GLiNER: <reason>"`.

### 3. Excerpt Sizes & Byte Counts vs MCP `20,480` / `65,536`-Byte Limits

- Under `internal/mcpserver/limits.go`, every capped tool writes compact JSON **twice** (`Content[0].Text` escaped string + `StructuredContent` raw JSON), enforcing `MaxTextBytes = 20,480` (20 KiB) and `MaxResultBytes = 65,536` (64 KiB). Because `result_bytes ≈ (2.05–2.25) × text_bytes + ~200`, **`MaxTextBytes = 20,480` is always the binding limit** (`read_workflow` is exempt).
- Existing full repo examples range from `2,268 B` (`pmm.md`) to `20,983 B` (`good.md`) raw Markdown. All 9 fit in a single `measure_document` page (`3,658–5,557 B` text / `7,897–11,876 B` result), but 7 of 9 overflow `MaxTextBytes` when requesting all sections in `measure_sections` (`37,531–125,720 B` text without text; `42,839–148,251 B` with text), and a single `~20 KB` raw doc cannot be returned inside a capped tool response.
- **Curated Sample sizing target (for Tickets 04 & 05):** Purpose-author **5–8 compact excerpts of `~120–160` Words (`~850–1,200 B` Markdown each)** so every sample exceeds the `100` eligible-Word `mtld` floor, exercises finite T-units and multi-sentence Entity blocks, measures in `~3.2–3.8 KB` via `measure_document`, and allows the entire bundle + metadata to fit cleanly in one capped MCP response (`5` samples ≈ `9.3 KB` text / `19.3 KB` result; `8` samples ≈ `14.9 KB` text / `30.7 KB` result, well below `20,480` / `65,536` B).
