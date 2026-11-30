# Cognitive Load Metrics: Diagrammable Prose Density

Specification for the thirteenth **Cognitive Load Reading and Writing Metric** in `sesame-street-reader cogload`: **Diagrammable Prose Density**.

Canonical domain terms are defined in [`CONTEXT.md`](../../CONTEXT.md). Architectural decisions for the Python Sidecar and offline GLiNER dependency are recorded in [`docs/adr/0001-python-sidecar-for-syntax-metrics.md`](../adr/0001-python-sidecar-for-syntax-metrics.md), [`docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`](../adr/0002-expand-sidecar-and-gliner-for-new-metrics.md), and [`docs/adr/0003-sidecar-unix-socket-daemon.md`](../adr/0003-sidecar-unix-socket-daemon.md).

Empirical research foundations are documented in:
- [`docs/research/udl-cogload-prose-vs-diagram.md`](../research/udl-cogload-prose-vs-diagram.md) (UDL 3.0, Cognitive Load Theory, Multimedia Learning, diagrammatic reasoning)
- [`docs/research/linguistic-nlp-signals-diagrammable-prose.md`](../research/linguistic-nlp-signals-diagrammable-prose.md) (syntactic, discourse, and entity-interaction signals)
- [`docs/research/prior-art-diagram-readiness-detection.md`](../research/prior-art-diagram-readiness-detection.md) (prior art, false-positive traps, evaluation methodology)

---

## 1. Scope, Posture & Taxonomy

**Diagrammable Prose Density** is a strictly **local, offline, deterministic, and quantitative** metric (no pass/fail thresholds or exit codes). It is framed around **Reading Load Posture** and **Audience Persona** rather than VARK-style learning styles, measuring when engineering/technical prose encodes high-element-interactivity, non-linear relational structure that forces a reader to reconstruct a spatial mental model in working memory.

### 1.1 Target Diagram Families (4 Non-Linear Structural Families)

The metric targets four non-linear engineering diagram families:
1. **Branching & Non-Linear Control Flow**: decision trees, nested `if`/`unless`/`otherwise` forks, retry/feedback loops, and parallel fork/join pipelines.
2. **Multi-Actor Sequences & Handoffs**: time-ordered directed exchanges across $\ge 2$–$3$ distinct actors/services, including user-to-system interaction journeys and request/response round-trips.
3. **State Lifecycles & Transitions**: entities moving across named states via `from X to Y`, lifecycle predicates, event/guard-driven state changes, and cyclic transitions.
4. **System & Architecture Topology**: non-linear directed entity graphs with fan-in/fan-out, layering, or containment boundaries.

**Explicit exclusions**:
- Purely linear step-by-step lists belong in numbered lists (*List-as-Prose / Enumeration Density*), not diagrams.
- Isolated Connextra user stories (`As a <role>, I want...`) and single `Given/When/Then` acceptance criteria are structured requirements, not diagram-worthy prose, unless they exhibit branching or multi-turn handoffs.
- **Past-tense prose is allowed**: structural compounding (rather than tense filtering) distinguishes diagrammable incident/postmortem timelines from linear historical narrative.

### 1.2 Four-Way Representational Disjointness

To prevent double-flagging prose that already belongs to another representation, `cogload` maintains a clean four-way boundary (*Plain Prose* vs. *List* vs. *Table* vs. *Diagram*):
- Flat, stateless `if`/`then` attribute/value rules (e.g., *"If tier is Free, limit is 100; if Pro, 1,000"*) belong to **Prose Comparison & Pseudo-Table Density**, NOT *Diagrammable Prose Density*.
- Bare co-mention of multiple services without directed interaction or containment predicates (e.g., *"Our stack uses Go, Postgres, Redis, and Kafka"*) belongs to **List-as-Prose / Enumeration Density** and **Entity / Layer Churn**, NOT topology.

---

## 2. Runtime Architecture & Ownership Boundary

*Diagrammable Prose Density* reuses the **existing local Python Sidecar** (`en_core_web_trf` + offline-pinned `urchade/gliner_medium-v2.1`) and pure-Go Markdown/Vocabulary layer. No new offline NLP model, runtime dependency, or model weight download is introduced.

### 2.1 Capability Degradation (Strict ADR 0002 Semantics)

- *Diagrammable Prose Density* requires **both** `capabilities.spacy` and `capabilities.gliner` (matching *Entity / Layer Churn* under ADR 0002).
- When either spaCy or GLiNER is unavailable, the metric MUST report `status: "unavailable"` with the Sidecar's reason string. There is **no** silent pure-Go or partial-axis fallback.
- Unavailability MUST NOT fail the seven pure-Go Cognitive Load Metrics or spaCy-only metrics.

### 2.2 Thin Python Sidecar Extensions (`internal/sidecar/tunits.py`)

Python MUST return thin, per-Sentence structural primitives without owning Vocabulary merging, attenuation, or final scoring:
1. **Preserve GLiNER `label`**: Keep the existing GLiNER entity label (`actor` vs. `software system` / `service` / `platform` / `architectural layer`) in `_format_gliner_entities` so Go can detect human-actor $\leftrightarrow$ system turn alternation.
2. **Per-Sentence syntactic primitives**: Extend the Sidecar response with per-Sentence:
   - Control-flow features (disambiguated conditional/branching `mark` clauses excluding interrogative `ccomp`/`xcomp` and 2nd-person hedging meta-prose, nesting depth, `otherwise`/`else`/`fallback` sibling branches, retry/loop cues, and parallel fork/join cues).
   - State-transition features (non-numeric `from X to Y` transitions, `to <STATE>` transitions targeting uppercase/code-span state tokens, EARS state-driven `while <state>` guards, and explicit state-change predicates).
   - Directed predicate-argument role spans (`predicate`, `verb_class`, `subject_span`, `object_span`, `recipient_span` via `to`/`into`/`via`/`from`, plus non-pleonastic `it`/`they` bound deterministically to the immediately preceding subject/object entity span — no neural coreference model).
3. **Protocol compatibility**: Extensions MUST be additive and backward-compatible with the Unix-socket daemon protocol (ADR 0003), with daemon binary-hash/version locking preventing stale-daemon mismatches.

### 2.3 Pure-Go Ownership (`internal/cogload/`)

Go owns:
- Markdown AST traversal, `Section` boundaries, and `Section.Diagrams` counting.
- Merging Vocabulary Set `[entities]` (respecting `entity_ignore`) with normalized GLiNER entity spans.
- Binding Sidecar predicate-argument role spans to merged canonical entities to construct directed edges (`A -> B`), relay handoff chains (`O -> S` across consecutive sentences), actor $\leftrightarrow$ system alternation, and fan-in/fan-out topology counts.
- `listGroup` aggregation across sibling `list_item` Prose Blocks in the same Markdown list (mirroring *Prose Comparison & Pseudo-Table Density*).
- Structural compounding gates, balanced axis weighting, Section attenuation, Document/Section/Block rollups, and worst-offender ranking.

---

## 3. Signal Axes, Weights & Scoring Formula

### 3.1 Three Orthogonal Signal Axes

Each Prose Block (and each sibling `listGroup` of `list_item` Prose Blocks in the same Markdown list) measures three non-overlapping structural axes:

1. **Control-Flow Branching & Loops (`CF`)**:
   - Disambiguated conditional branch (`if`/`unless`/`whenever`/`provided`/`assuming` functioning as adverbial clause `advcl`, excluding interrogative complements, 2nd-person hedging meta-prose, stateless copular attribute rules, and 2nd-person CLI flag-option rules whose consequence is a stateless copula): `1.0` per branch. Temporal `when` `advcl` clauses contribute `1.0` only when the block (or eligible `listGroup`) contains at least one other non-`when` structural cue across `CF`, `ST`, or `EI`, so linear sequential `When X finishes... When Y completes...` prose stays at `0`.
   - Conditional nesting depth $\ge 2$ (nested `advcl` inside `advcl` or compound `and`/`or` guard): `+1.0` bonus per nesting level beyond 1 (does not count as a primary unit toward the compounding gate).
   - Explicit fallback/alternative branch (`otherwise`, `else`, `in which case`, `in all other cases`, elliptical `if not`, `fall back to`, operational `default to`, excluding stateless scalar/code/format defaults and deduplicated per governing clause so `otherwise it defaults to ...` / `else fall back to ...` counts once): `1.0` each.
   - Retry / feedback loop (`retry`, `back off`, `backoff`, `loop`, `loop back`, `re-enqueue`, `repeat until`, `poll until`; deduplicated per governing clause so co-occurring `retries ... backoff ... until` in one clause counts once, and bare blocking `until` without an iterative verb does not count): `1.5` each.
   - Parallel fork / join (`in parallel`, `concurrently`, `simultaneously`, `fan out`, `fan-out`, `fan-in`, `join` in parallel/sync context, `await all`, `fork`, `fork/join`): `1.5` each.

2. **State Transitions (`ST`)**:
   - Explicit `from <X> to <Y>` state transition (excluding numeric/time/size ranges, spatial object moves, and infrastructure/platform/service migrations whose endpoints overlap recognized entities or lack state tokens without a state head noun): `1.5` each.
   - Explicit `to/into <STATE>` transition targeting an uppercase/snake_case state token (e.g., `OPEN`, `` `READY` ``, `HALF_OPEN`, `` `half_open` ``) or a corroborated lowercase single-word Code Span target (requiring either an explicit `state`/`mode`/`status`/`phase`/`stage` head noun or a repeat of the same token elsewhere in the block/`listGroup`): `1.5` each.
   - State-driven EARS guard (`while <state>`, which also records `<state>` for cyclic-return tracking) or explicit lifecycle predicate (`transition`, `promote`, `demote`, `enter`, `exit`, `trip`, `reset`, `move` with state target): `1.0` each.
   - Cyclic state return (re-entering an earlier state in the same block/`listGroup`): `+1.0` bonus (does not count as a primary unit toward the compounding gate).

3. **Directed Entity Interactions (`EI`)**:
   - Directed entity-to-entity interaction edge (`Entity_A` acts on/transfers to/contains `Entity_B` via the 34-verb interaction class — `send`, `route`, `forward`, `publish`, `emit`, `call`, `invoke`, `query`, `read`, `write`, `store`, `persist`, `enqueue`, `consume`, `return`, `respond`, `notify`, `trigger`, `authenticate`, `delegate`, `contain`, `host`, `deploy`, plus sequence/UI handoff verbs `dispatch`, `redirect`, `deliver`, `exchange`, `subscribe`, `submit`, `click`, `approve`, `render`, `exhaust`, `update` — where `Entity_A != Entity_B`): `1.5` per distinct directed edge. Entities recognized anywhere in the Document (from Vocabulary or GLiNER) are propagated lexically across all Sentences for `EI` binding; subject pronouns prefer the previous sentence's subject before its target; sibling bullets in a `listGroup` share edge deduplication; unbound interaction frames are counted and surfaced in the CLI basis when `> 0`.
   - Multi-hop relay handoff (`O -> S` chain where the object/recipient of sentence $i$ is the subject/actor of sentence $i+1$): `+1.5` bonus per relay hop.
   - Human-actor $\leftrightarrow$ system turn alternation (using GLiNER `actor` vs. `software system`/`service`/`platform`/`architectural layer` labels): `+1.0` bonus per alternation beyond the first.
   - Topology fan-in/fan-out ($\ge 3$ distinct entities with $\ge 2$ directed edges AND at least one entity with `inDegree >= 2` or `outDegree >= 2` in the block/`listGroup`): `+1.5` bonus.

*Note on `listGroup` attribution*: When sibling `list_item` Prose Blocks in the same Markdown list collectively cross the compounding gate (e.g., a multi-branch decision tree or state machine written across sibling bullets), the `listGroup` structural units are attributed to the contributing sibling items' Prose Blocks so Block totals sum cleanly to Section and Document totals. Purely linear numbered/bulleted steps (no branching, state transitions, or directed entity edges) score `0`.

### 3.2 Structural Compounding Gate (Minimum Structural Mass)

To prevent isolated single cues (e.g., *"If you pass `--json`, output is JSON; otherwise it defaults to text."* or *"The CLI calls the Sidecar"*) from generating noise on ordinary engineering prose, a Prose Block (or sibling `listGroup`) activates **only** when its **primary structural units** (excluding structural bonuses — nesting beyond 1, cyclic state return, relay hop, fan-in/fan-out, and actor$\leftrightarrow$system alternation — and excluding standalone sequential `when` clauses) meet **at least one** of:

1. **Same-axis compounding**: Any single axis (`CF`, `ST`, or `EI`) has $\ge 2$ primary structural units; **OR**
2. **Cross-axis compounding**: At least **2 distinct axes** each have $\ge 1$ primary structural unit **AND** total primary structural units across all 3 axes $\ge 3$.

If neither condition is met, the block's `RawScore` is `0` and its gated axis unit counts report `0`. This captures hybrid multi-axis blocks (such as past-tense postmortem timelines combining a condition, a state transition, and entity handoffs) while keeping isolated shallow pairs (`1` shallow `if` + `1` single-hop call = `2` total units) and single-cue + bonus pairs at `0`.
### 3.3 Raw Score, Attenuation & Normalization

- **Per Prose Block**:
  - `RawScore = CF_score + ST_score + EI_score` (after the structural compounding gate; `0` if ungated).
  - `Score = RawScore * section_diagram_factor`
  - `Value (Density) = (Score / Words) * 100` (`0` when `Words == 0`).
- **Per Section & Document**:
  - Sum `ControlFlowUnits`, `StateTransitionUnits`, `EntityInteractionUnits`, `RawScore`, and `Score` across constituent Prose Blocks.
  - `Value (Density) = (Score / Words) * 100` (`0` when `Words == 0`).
  - Document also tracks `Diagrams`, `DiagramFreeSections` (prose-bearing Sections with `Diagrams == 0`), and identifies `DensestBlock` and `DensestSection` ranked by attenuated **`Score`** (first wins a tie; `nil`/omitted when no block or section has `Score > 0`).

---

## 4. Existing-Diagram Detection & Section Attenuation

### 4.1 Existing-Diagram Inventory (`Section.Diagrams` & `Document.Diagrams`)

A `Section` counts every existing visual diagram from four sources:

1. **Explicit diagram fenced code blocks** (case-insensitive language tag):
   `mermaid`, `plantuml`, `puml`, `dot`, `graphviz`, `d2`, `pikchr`, `ditaa`, `svgbob`, `nomnoml`, `erd`, `vega`, `vega-lite`, `blockdiag`, `seqdiag`, `actdiag`, `nwdiag`, `wavedrom`, `excalidraw`, `drawio`, `c4`, `structurizr`, `svg`.
2. **Inline HTML `<svg>` and `<img>` elements** (both block-level HTML and inline HTML inside paragraphs, headings, and GFM table cells).
3. **Non-badge Markdown image embeds** (`![alt](url)` inside paragraphs, headings, and GFM table cells):
   - Exclude status/shield badges matching known badge host/path patterns (`shields.io`, `badgen.net`, `badge.fury.io`, `goreportcard.com`, `circleci.com`, `travis-ci.org`, `travis-ci.com`, `codecov.io`, `coveralls.io`, `badge.svg`, `/badges/`, `/badge/`, trailing `/badge`).
   - **AST implementation requirement**: Because `walker.visit` (`internal/cogload/cogload.go`) returns early for non-block nodes, Markdown `*ast.Image` nodes and inline HTML `<svg>`/`<img>` tags inside paragraphs, headings, and table cells MUST be detected via an inline walk over block children (alongside `inline.go`'s existing `*ast.Image` handling).
   - **Image-only and badge-only paragraphs**: A Markdown paragraph containing **only** an image or badge embed (`Words == 0`) MUST NOT be emitted as a 0-word Prose Block (preventing standalone diagrams and README badge rows from distorting `Prose Block` count or `Paragraph Length`); non-badge images increment `Section.Diagrams`. Leading diagrams before the first heading open an `(untitled)` Section so `sum(Section.Diagrams) == Document.Diagrams`. Paragraphs mixing prose and an inline image count both the prose and the diagram.
4. **ASCII-art heuristic on unlabeled / `text` / `txt` / `ascii` fenced code blocks**:
   - Eligible only when the fence has $\ge 3$ non-empty lines AND either:
     - $\ge 2$ flow arrows (`-->`, `<--`, `==>`, `->`, `<-`, `▼`, `▲`, `▶`, `◀`) where ASCII arrows are bounded by whitespace or box/bracket characters and the line does not look like code or logs (rejecting `;`, `:=`, `{`, `}`, `= `, function signatures `(...) -> `, code keywords like `fn`/`func`/`return`/`let`/`var`/`const`, and log-level/timestamp prefixes), **OR**
     - a closed box geometry (`+---+` with `|` walls, or **both** Unicode top corners `┌┐╭╮` **and** bottom corners `└┘╰╯` with `─`/`│` walls).
   - **Mandatory false-positive rejections** (MUST NOT count as diagrams):
     - Directory trees (`├──`, `└──` with no closed box and no flow arrows).
     - Bordered CLI tables (`psql`, `MySQL`, `prettytable`, Unicode `┌─┬─┐` / `├─┼─┤` / `└─┴─┘` where box rows form a uniform column grid with repeated `+`/`┬`/`┼`/`┴` junctions across border rows and no external flow connectors).
     - `ls -l` symlink listings (blocks whose only arrows are trailing `\S+ -> \S+` pairs at the end of lines).
     - Code and log snippets containing arrows (`node->next`, `fn parse(...) -> Result<...>`, `v := <-ch`, `INFO request -> handler`).
- **Known out-of-scope heuristic limits**: (a) CJK/wide-character terminal display-width alignment in ASCII tables, (b) backslash-escaped badge hostnames (`shields\.io`), and (c) HTML comments spanning across Goldmark block boundaries.

### 4.2 Section Attenuation Rules

- **Scope**: Strictly **flat `Section`** (matching `CONTEXT.md` and *Prose Comparison & Pseudo-Table Density*; a diagram under a parent heading does NOT attenuate child subsections).
- **Diagram factor**:
  - `1.0` when `Section.Diagrams == 0`.
  - `0.5` when `Section.Diagrams >= 1`.

---

## 5. CLI & JSON Output Shape

### 5.1 JSON Schema (`--json`)

JSON key: `diagrammable_prose` at Document, Section, and Block levels, combining `prose_comparison`'s structure with `entity_layer_churn`'s `status`/`reason` availability contract:

```json
{
  "diagrammable_prose": {
    "status": "ok",
    "value": 12.4,
    "score": 8.5,
    "raw_score": 8.5,
    "control_flow_units": 4,
    "state_transition_units": 2,
    "entity_interaction_units": 3,
    "diagrams": 0,
    "diagram_free_sections": 2,
    "densest_block": {
      "score": 8.5,
      "value": 15.18,
      "control_flow_units": 4,
      "state_transition_units": 0,
      "entity_interaction_units": 0,
      "line": 42,
      "text": "..."
    },
    "densest_section": {
      "title": "Retry & Failover Flow",
      "line": 38,
      "score": 8.5,
      "value": 12.4,
      "diagrams": 0
    }
  }
}
```

When either `spacy` or `gliner` is unavailable:

```json
{
  "diagrammable_prose": {
    "status": "unavailable",
    "reason": "pinned GLiNER weights are unavailable; run mise run setup"
  }
}
```

Section objects include `status`, `reason?`, `value`, `score`, `raw_score`, `control_flow_units`, `state_transition_units`, `entity_interaction_units`, and `diagrams`. Block objects include `status`, `reason?`, `value`, `score`, `raw_score`, `control_flow_units`, `state_transition_units`, and `entity_interaction_units`.

### 5.2 CLI Table Output

- **Summary table**: Adds row `Diagrammable Prose Density` with `Value` (per 100 Words) and basis string:
  - When available: `CF: <n>, ST: <n>, EI: <n>; <d> diagrams; <df> diagram-free sections` (plus `; <u> unbound frames` when `UnboundFrames > 0`, and worst block/section offenders when `Score > 0`).
  - When unavailable: `<reason>` (matching *Entity / Layer Churn* and *Clauses per T-Unit* without duplicating the `unavailable` value cell).
- **Section breakdown table** (rendered by default in `cogload` table output): Adds `DIAGRAMMABLE` column showing `<density> (<score>)` (or `unavailable`), so long high-score Sections are visible alongside normalized density.
- **Offender inspection**: Surfaces `DensestBlock` and `DensestSection` in the same worst-offender inspection layout as *Prose Comparison & Pseudo-Table Density*.

---

## 6. Benchmark Corpus & Empirical Evaluation Plan

Implementation MUST ship a deterministic benchmark suite (`testdata/diagrammable_benchmark.json`) and evaluation test covering 5 strata with 0–3 ordinal ratings (`0` = prose/list/table is better, `1` = already diagrammed / marginal, `2` = diagram clearly helps, `3` = strongly diagrammable):

1. **Stratum A (`A_positive`, rating 2–3)**: Multi-branch control flows, multi-actor handoffs, cyclic state lifecycles, architecture topologies, hybrid past-tense postmortems, `listGroup` decision trees, and verbatim real-repo passages.
2. **Stratum B (`B_already_diagrammed`, rating 1)**: Paired copies of Stratum A passages augmented with each valid diagram form (Mermaid fence, Markdown image, inline `<svg>`, valid ASCII box-and-arrow).
3. **Stratum C (`C_table_worthy`, rating 0)**: Stateless `if`/`then` attribute tables, comparison markers, spec-token prose (4-way disjointness verification).
4. **Stratum D (`D_linear_list`, rating 0)**: Linear numbered steps, isolated Connextra user stories, single `Given/When/Then` criteria, clean bulleted scope lists.
5. **Stratum E (`E_negative_or_cli_trap`, rating 0 and paired rating 3 traps)**: Lexical/syntactic homonyms (interrogative `if`/`whether`, hedging `if`, numeric `from X to Y`, bare entity lists, isolated single cues, linear historical narrative) **plus** paired CLI/Markdown traps (README status badge, `psql`/MySQL bordered CLI table, Unicode CLI table, directory tree + `ls -l` symlink listing).

### 6.1 Required Real-Repo Corpus Expansion

The `ssr-dxe.7` prototype validated the schema on 40 cases (36 synthetic + 4 real-repo cases: `dp-14`, `dp-15`, `dp-22`, `dp-29`). During implementation, `testdata/diagrammable_benchmark.json` MUST expand the real-repo set with additional **verbatim, unedited Sections** from `docs/example_bad/example_bad.md` (§2, §8), `docs/legacy_examples/always_bad.md`, `docs/legacy_examples/good.md`, and `docs/legacy_examples/support.md`, and report metrics **separately** for real-repo vs. synthetic subsets.

### 6.2 Evaluation Gates

- **Hard CI Gates (MUST pass 100% in CI)**:
  1. **Existing-Diagram Detector Exact Match**: `100%` exact match on `expected_diagrams` across all cases (including all 4 valid diagram formats and all 4 CLI/badge traps).
  2. **Paired Perturbation Invariants**: `100%` pass — Stratum B pairs MUST attenuate by exactly `0.5x`, and Stratum E CLI/badge trap pairs MUST stay `1.0x` unattenuated.
- **Provisional Calibration Targets** (reported separately for real-repo vs. synthetic subsets until independent human rating review):
  3. **Rank Correlation**: Spearman $\rho \ge 0.75$ against ordinal 0–3 ratings.
  4. **Discrimination**: ROC-AUC $\ge 0.90$ separating Stratum A positives from rating-0 negatives.
  5. **Per-Stratum False-Positive Rate**: $\le 10\%$ of rating-0 negatives in Strata C, D, and E scoring at or above the Stratum A median density.

### 6.3 Prototype Coverage & Unvalidated Sub-Cues

The `ssr-dxe.7` / `ssr-dxe.8` prototype (`scripts/prototype_eval_diagrammable.py` against `testdata/prototype_diagrammable_benchmark.json`, using production `tunits.load_gliner()` at `GLINER_THRESHOLD=0.5`) empirically exercised the core formula and cross-axis compounding gate on:
- **Validated in prototype**: Control-Flow (`cond_clauses`, `max_cond_depth`, `else_branches`, `loop_parallel`, `guard_bools`), State Transitions (`from X to Y` and `to <STATE>` with uppercase/code-span state tokens), and Directed Entity Interactions (`unique_edges`, `relays`, `fan-out` bonus) — achieving `40/40` diagram exact match, `8/8` paired perturbation invariants, `0/17` rating-0 false positives (including `dp-35`), `dp-07 = 8.04`, real-repo `dp-14 = 11.54` / `dp-15 = 8.59` vs. `dp-22 = 0.00` / `dp-29 = 0.00`, overall Spearman $\rho = 0.876$, and ROC-AUC $= 1.000$ (synthetic `n=36`: $\rho = 0.887$, AUC $= 1.000$).
- **Not yet exercised in prototype (MUST be verified during implementation)**:
  1. State-driven EARS `while <state>` guards (`1.0`).
  2. Standalone lifecycle predicates (`enter`, `exit`, `reset`, `move`, `transition`) outside explicit `from X to Y` / `to <STATE>` frames (`1.0`) — implementation MUST require an explicit state-token target so ordinary UI instructions (e.g., *"enter your password, then reset..."*) do NOT trip the cross-axis compounding gate on Stratum D lists.
  3. Cyclic state-return bonus (`+1.0`).
  4. Human-actor $\leftrightarrow$ system turn-alternation bonus (`+1.0`) via preserved GLiNER `label`.
- **Implementation requirement**: Re-measure and report the provisional calibration targets (§6.2: per-stratum rating-0 FP rate $\le 10\%$ at or above Stratum A median, Spearman $\rho \ge 0.75$, ROC-AUC $\ge 0.90$, separately for real-repo vs. synthetic — reported rather than hard-failing CI) once all four remaining sub-cues are wired in production, checking specifically whether the 17 prototype rating-0 negatives stay clean.

### 6.4 Shipped Calibration & Measured Accuracy (2026-11-30)

Running `features/diagrammable_benchmark_test.go` against the 54-case corpus (`testdata/diagrammable_benchmark.json`: 46 synthetic/adapted cases including 6 adversarial everyday-prose negatives `dp-49`..`dp-54` + 8 strictly verbatim unedited real-repo Sections) with all four §6.3 sub-cues and PR #8 review hardening enabled yields:
- **Hard CI Gate #1 (`expected_diagrams` exact match)**: `54/54` (`100%`) — PASS.
- **Hard CI Gate #2 (paired perturbation invariants)**: `8/8` (`100%`; all 4 Stratum B pairs attenuate by exact `0.5x`, all 4 Stratum E CLI/badge traps remain `1.0x`) — PASS.
- **Overall (`n=54`)**: Spearman $\rho = 0.890$ (target $\ge 0.75$), ROC-AUC $= 0.974$ (target $\ge 0.90$), rating-0 FP $\ge \text{median}(A) = 0/27$ (`0.0%`: Stratum C `0/6`, Stratum D `0/7`, Stratum E `0/14`).
- **Real-repo verbatim (`n=8`)**: Spearman $\rho = 0.973$ (target $\ge 0.75$), ROC-AUC $= 1.000$ (target $\ge 0.90$), rating-0 FP $= 0/4$ (`0.0%`). Document-wide lexical propagation of GLiNER-recognized entities resolved `dp-43` without requiring a Vocabulary Set.
- **Synthetic (`n=46`)**: Spearman $\rho = 0.907$ (target $\ge 0.75$), ROC-AUC $= 0.967$ (target $\ge 0.90$), rating-0 FP $= 0/23$ (`0.0%`); all `17/17` prototype rating-0 negatives (`dp-20`..`dp-36`) and all `6/6` adversarial everyday-prose negatives (`dp-49`..`dp-54`) stay at `0.00`.
- **Verb-class deviation**: Eleven sequence/handoff verbs (`dispatch`, `redirect`, `deliver`, `exchange`, `subscribe`, `submit`, `click`, `approve`, `render`, `exhaust`, `update`) were added alongside the original 23 verbs in §3.1.
---

## 7. Delivery Plan (Vertical Implementation Tickets — Epic `ssr-b8o`)

Implementation is tracked in Beads epic **`ssr-b8o`** as six vertical tracer-bullet slices (each labeled `ready-for-agent`, sized for `< 300`-line PRs and one fresh agent session, using TDD and gated by `mise run test:sidecar`, `mise run ci`, and `mise run bdd`):

1. **`ssr-b8o.1` — Expand & Freeze Gold-Standard Benchmark Corpus (Real Repo + Synthetic)** *(unblocked)*: Promote the 40-case prototype seed (`prototype/ssr-dxe-7`), expand with verbatim unedited repo Sections, obtain human 0–3 rating sign-off, and add a Go schema/completeness validation test.
2. **`ssr-b8o.2` — Pure-Go Existing-Diagram Detection & Flat-Section Inventory** *(blocked by `ssr-b8o.1`)*: Inline AST pass for `*ast.Image` / inline `<svg>` / `<img>`, image-only paragraph rule, explicit diagram fences, strict ASCII-art guardrails, and flat-`Section` inventory; proves `100%` exact match on `expected_diagrams` (Hard CI Gate #1).
3. **`ssr-b8o.3` — Tracer Bullet: End-to-End Diagrammable Prose Density Walking Skeleton** *(blocked by `ssr-b8o.2`)*: First complete vertical slice (Sidecar Control-Flow primitives $\rightarrow$ Go client & scorer $\rightarrow$ `listGroup` aggregation, `0.5` attenuation, strict ADR 0002 `spacy && gliner` degradation $\rightarrow$ CLI summary/section tables, `--json`, worst-offender ranking $\rightarrow$ `features/18_diagram_inventory.feature` and `features/19_diagrammable_prose_density.feature`).
4. **`ssr-b8o.4` — State Transitions Axis (`ST`) & Cross-Axis Compounding Gate** *(blocked by `ssr-b8o.3`)*: End-to-end `ST` axis (non-numeric `from X to Y`, `to <STATE>`, EARS `while <state>`, state-token-anchored lifecycle predicates, cyclic return bonus) + cross-axis compounding gate ($\ge 2$ axes with $\ge 3$ total units) + BDD scenarios.
5. **`ssr-b8o.5` — Directed Entity Interactions Axis (`EI`), Actor$\leftrightarrow$System Alternation & Full Benchmark CI Gates** *(blocked by `ssr-b8o.4`)*: End-to-end `EI` axis (preserved GLiNER `label`, predicate-argument role spans, Vocabulary+GLiNER edge binding, `O->S` relays, actor$\leftrightarrow$system alternation, fan-out bonus) + full deterministic benchmark CI test suite (Hard CI Gates #1 & #2 + provisional calibration reporting per §6.2–§6.3, separately for real-repo vs. synthetic, without hard-failing CI on provisional targets).
6. **`ssr-b8o.6` — Glossary & Metrics Reference Finalization** *(blocked by `ssr-b8o.5`)*: Update `CONTEXT.md` (twelve $\rightarrow$ thirteen metric count) and add the factual **Diagrammable Prose Density** reference section to `docs/cognitive-load-metrics-reference.md`.

### Follow-On Effort (Out of Scope Here)

After `cogload` ships **Diagrammable Prose Density**, spin up a separate follow-on effort to update `skills/cognitive-load-writer` so it uses the new metric to guide diagram rewrites.

