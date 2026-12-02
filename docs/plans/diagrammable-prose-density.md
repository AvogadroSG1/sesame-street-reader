# Cognitive Load Metrics: Diagrammable Prose Density

Specification for the thirteenth **Cognitive Load Reading and Writing Metric** in `sesame-street-reader cogload`: **Diagrammable Prose Density**.

Canonical domain terms are defined in [`CONTEXT.md`](../../CONTEXT.md). Architectural decisions for the Python Sidecar and offline GLiNER dependency live in [`docs/adr/0001-python-sidecar-for-syntax-metrics.md`](../adr/0001-python-sidecar-for-syntax-metrics.md), [`docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`](../adr/0002-expand-sidecar-and-gliner-for-new-metrics.md), and [`docs/adr/0003-sidecar-unix-socket-daemon.md`](../adr/0003-sidecar-unix-socket-daemon.md).

Empirical research foundations are documented in:
- [`docs/research/udl-cogload-prose-vs-diagram.md`](../research/udl-cogload-prose-vs-diagram.md) (UDL 3.0, Cognitive Load Theory, Multimedia Learning, diagrammatic reasoning)
- [`docs/research/linguistic-nlp-signals-diagrammable-prose.md`](../research/linguistic-nlp-signals-diagrammable-prose.md) (syntactic, discourse, and entity-interaction signals)
- [`docs/research/prior-art-diagram-readiness-detection.md`](../research/prior-art-diagram-readiness-detection.md) (prior art, false-positive traps, evaluation methodology)

---

## 1. Scope, Posture & Taxonomy

**Diagrammable Prose Density** is a local, offline, deterministic, and quantitative metric. It defines no pass/fail thresholds or exit codes.

The metric is framed around **Reading Load Posture** and **Audience Persona** rather than VARK-style learning styles. It flags technical prose that packs high-element-interactivity, non-linear relational structure into text, forcing readers to build a spatial mental model in working memory.

### 1.1 Target Diagram Families (4 Non-Linear Structural Families)

The metric targets four non-linear engineering diagram families:

| Diagram Family | Target Structural Patterns |
|---|---|
| **1. Branching & Non-Linear Control Flow** | Decision trees, nested `if`/`unless`/`otherwise` forks, retry/feedback loops, and parallel fork/join pipelines |
| **2. Multi-Actor Sequences & Handoffs** | Time-ordered directed exchanges across $\ge 2$–$3$ distinct actors/services, including user-to-system interaction journeys and request/response round-trips |
| **3. State Lifecycles & Transitions** | Entities moving across named states via `from X to Y`, lifecycle predicates, event/guard-driven state changes, and cyclic transitions |
| **4. System & Architecture Topology** | Non-linear directed entity graphs with fan-in/fan-out, layering, or containment boundaries |

**Explicit exclusions:**

- Purely linear step-by-step lists belong in numbered lists (*List-as-Prose / Enumeration Density*), not diagrams.
- Isolated Connextra user stories (`As a <role>, I want...`) and single `Given/When/Then` acceptance criteria are structured requirements, not diagram-worthy prose, unless they include branching or multi-turn handoffs.
- **Past-tense prose is allowed.** Structural compounding (rather than tense filtering) separates diagrammable incident/postmortem timelines from linear historical narrative.

### 1.2 Four-Way Representational Disjointness

To avoid double-flagging prose that fits another representation, `cogload` maintains a four-way boundary across *Plain Prose*, *List*, *Table*, and *Diagram*:

- Flat, stateless `if`/`then` attribute-value rules belong to **Prose Comparison & Pseudo-Table Density**, NOT *Diagrammable Prose Density*. Example: *"If tier is Free, limit is 100; if Pro, 1,000."*
- Bare co-mention of multiple services without directed interaction or containment predicates belongs to **List-as-Prose / Enumeration Density** and **Entity / Layer Churn**, NOT topology. Example: *"Our stack uses Go, Postgres, Redis, and Kafka."*

---

## 2. Runtime Architecture & Ownership Boundary

*Diagrammable Prose Density* reuses the **existing local Python Sidecar** (`en_core_web_trf` + offline-pinned `urchade/gliner_medium-v2.1`) and pure-Go Markdown/Vocabulary layer. No new offline NLP model, runtime dependency, or model weight download is introduced.

### 2.1 Capability Degradation (Strict ADR 0002 Semantics)

- *Diagrammable Prose Density* requires **both** `capabilities.spacy` and `capabilities.gliner` (matching *Entity / Layer Churn* under ADR 0002).
- When either spaCy or GLiNER is unavailable, the metric MUST report `status: "unavailable"` with the Sidecar's reason string. There is **no** silent pure-Go or partial-axis fallback.
- Unavailability MUST NOT fail the seven pure-Go Cognitive Load Metrics or spaCy-only metrics.

### 2.2 Thin Python Sidecar Extensions (`internal/sidecar/tunits.py`)

Python MUST return thin, per-Sentence structural primitives without owning Vocabulary merging, attenuation, or final scoring.

- **Preserve GLiNER `label`:** Keep the existing GLiNER entity label (`actor` vs. `software system` / `service` / `platform` / `architectural layer`) in `_format_gliner_entities`. Go uses this label to detect human-actor $\leftrightarrow$ system turn alternation.
- **Protocol compatibility:** Extensions MUST be additive and backward-compatible with the Unix-socket daemon protocol (ADR 0003). Daemon binary-hash/version locking prevents stale-daemon mismatches.
- **Per-Sentence syntactic primitives:** Extend the Sidecar response with three primitive groups:

| Primitive Group | Extracted Signals | Exclusions & Binding Rules |
|---|---|---|
| **Control-flow features** | Disambiguated conditional/branching `mark` clauses, nesting depth, `otherwise`/`else`/`fallback` sibling branches, retry/loop cues, and parallel fork/join cues | Excludes interrogative `ccomp`/`xcomp` and 2nd-person hedging meta-prose |
| **State-transition features** | Non-numeric `from X to Y` transitions, `to <STATE>` transitions targeting uppercase/code-span state tokens, EARS state-driven `while <state>` guards, and explicit state-change predicates | Rejects numeric ranges |
| **Directed predicate-argument role spans** | `predicate`, `verb_class`, `subject_span`, `object_span`, and `recipient_span` (via `to`/`into`/`via`/`from`) | Binds non-pleonastic `it`/`they` deterministically to the immediately preceding subject/object entity span (no neural coreference model) |

### 2.3 Pure-Go Ownership (`internal/cogload/`)

Go owns all AST parsing, vocabulary merging, graph assembly, gating, and scoring:

- Traverse the Markdown AST, determine `Section` boundaries, and count `Section.Diagrams`.
- Merge Vocabulary Set `[entities]` (respecting `entity_ignore`) with normalized GLiNER entity spans.
- Bind Sidecar predicate-argument role spans to merged canonical entities to construct directed edges (`A -> B`).
- Detect relay handoff chains (`O -> S` across consecutive sentences), actor $\leftrightarrow$ system alternation, and fan-in/fan-out topology counts.
- Aggregate sibling `list_item` Prose Blocks in the same Markdown list into a `listGroup` (mirroring *Prose Comparison & Pseudo-Table Density*).
- Apply structural compounding gates, balanced axis weighting, and Section attenuation.
- Compute Document/Section/Block rollups and worst-offender rankings.

---

## 3. Signal Axes, Weights & Scoring Formula

### 3.1 Three Orthogonal Signal Axes

Each Prose Block — and each sibling `listGroup` of `list_item` Prose Blocks in the same Markdown list — measures three non-overlapping structural axes.

**1. Control-Flow Branching & Loops (`CF`)**

| Signal | Weight | Gate Role | Matching Rules & Exclusions |
|---|---|---|---|
| Conditional branch (`if`, `unless`, `whenever`, `provided`, `assuming` as `advcl`) | `1.0` per branch | Primary | Excludes interrogative complements, 2nd-person hedging meta-prose, stateless copular attribute rules, and 2nd-person CLI flag-option rules whose consequence is a stateless copula |
| Temporal `when` (`advcl`) | `1.0` per branch | Paired only | Counts only when the block or eligible `listGroup` has at least one other non-`when` cue across `CF`, `ST`, or `EI`, keeping linear `When X finishes... When Y completes...` prose at `0` |
| Conditional nesting depth $\ge 2$ | `+1.0` per level beyond 1 | Bonus | Triggered by nested `advcl` inside `advcl` or compound `and`/`or` guard; does not count as a primary unit toward the compounding gate |
| Fallback / alternative branch (`otherwise`, `else`, `in which case`, `in all other cases`, elliptical `if not`, `fall back to`, operational `default to`) | `1.0` each | Primary | Excludes stateless scalar/code/format defaults; deduplicated per governing clause so `otherwise it defaults to ...` / `else fall back to ...` counts once |
| Retry / feedback loop (`retry`, `back off`, `backoff`, `loop`, `loop back`, `re-enqueue`, `repeat until`, `poll until`) | `1.5` each | Primary | Deduplicated per governing clause so co-occurring `retries ... backoff ... until` counts once; bare blocking `until` without an iterative verb does not count |
| Parallel fork / join (`in parallel`, `concurrently`, `simultaneously`, `fan out`, `fan-out`, `fan-in`, `join` in parallel/sync context, `await all`, `fork`, `fork/join`) | `1.5` each | Primary | Not stated |

**2. State Transitions (`ST`)**

| Signal | Weight | Gate Role | Matching Rules & Exclusions |
|---|---|---|---|
| Explicit `from <X> to <Y>` state transition | `1.5` each | Primary | Excludes numeric/time/size ranges, spatial object moves, and infrastructure/platform/service migrations whose endpoints overlap recognized entities or lack state tokens without a state head noun |
| Explicit `to`/`into <STATE>` transition | `1.5` each | Primary | Targets uppercase/snake_case state tokens (e.g., `OPEN`, `` `READY` ``, `HALF_OPEN`, `` `half_open` ``) or a corroborated lowercase single-word Code Span (requiring an explicit `state`/`mode`/`status`/`phase`/`stage` head noun or a repeat of the same token elsewhere in the block/`listGroup`) |
| State-driven EARS guard (`while <state>`) or explicit lifecycle predicate (`transition`, `promote`, `demote`, `enter`, `exit`, `trip`, `reset`, `move` with state target) | `1.0` each | Primary | `while <state>` also records `<state>` for cyclic-return tracking |
| Cyclic state return (re-entering an earlier state in the same block/`listGroup`) | `+1.0` | Bonus | Does not count as a primary unit toward the compounding gate |

**3. Directed Entity Interactions (`EI`)**

| Signal | Weight | Gate Role | Matching Rules & Exclusions |
|---|---|---|---|
| Directed entity-to-entity interaction edge (`Entity_A` acts on/transfers to/contains `Entity_B`, `Entity_A != Entity_B`) | `1.5` per distinct directed edge | Primary | Uses the 34-verb interaction class listed below |
| Multi-hop relay handoff (`O -> S` chain) | `+1.5` per relay hop | Bonus | Object/recipient of sentence $i$ is the subject/actor of sentence $i+1$ |
| Human-actor $\leftrightarrow$ system turn alternation | `+1.0` per alternation beyond the first | Bonus | Uses GLiNER `actor` vs. `software system`/`service`/`platform`/`architectural layer` labels |
| Topology fan-in/fan-out | `+1.5` | Bonus | Requires $\ge 3$ distinct entities, $\ge 2$ directed edges, AND at least one entity with `inDegree >= 2` or `outDegree >= 2` in the block/`listGroup` |

**34-verb interaction class and `EI` binding rules:**

- **Core 23 verbs:** `send`, `route`, `forward`, `publish`, `emit`, `call`, `invoke`, `query`, `read`, `write`, `store`, `persist`, `enqueue`, `consume`, `return`, `respond`, `notify`, `trigger`, `authenticate`, `delegate`, `contain`, `host`, `deploy`.
- **Additional 11 sequence/UI handoff verbs:** `dispatch`, `redirect`, `deliver`, `exchange`, `subscribe`, `submit`, `click`, `approve`, `render`, `exhaust`, `update`.
- Entities recognized anywhere in the Document (from Vocabulary or GLiNER) are propagated lexically across all Sentences for `EI` binding.
- Subject pronouns prefer the previous sentence's subject before its target.
- Sibling bullets in a `listGroup` share edge deduplication.
- Unbound interaction frames are counted and surfaced in the CLI basis when `> 0`.

**`listGroup` attribution:** Sibling `list_item` Prose Blocks in the same Markdown list can collectively cross the compounding gate, such as a multi-branch decision tree or state machine across sibling bullets. When they do, `listGroup` structural units are attributed to the contributing sibling Prose Blocks so Block totals sum cleanly to Section and Document totals. Purely linear numbered or bulleted steps (with no branching, state transitions, or directed entity edges) score `0`.

### 3.2 Structural Compounding Gate (Minimum Structural Mass)

The compounding gate keeps isolated single cues from creating noise on ordinary engineering prose. A Prose Block (or sibling `listGroup`) activates only when its primary structural units satisfy either the same-axis or cross-axis threshold:

```mermaid
flowchart TD
    Input["Prose Block or sibling listGroup"] --> Count["Count primary units per axis"]
    Count --> SameAxis{"Any single axis >= 2?"}
    SameAxis -->|Yes| Activate["Gate activates: keep gated units and bonuses"]
    SameAxis -->|No| CrossAxis{"At least 2 axes >= 1 AND total >= 3?"}
    CrossAxis -->|Yes| Activate
    CrossAxis -->|No| Zero["Gate stays closed: RawScore = 0, gated axis counts = 0"]
```

**Gate invariants and boundary behavior:**

- **Excluded from primary unit counts:** Structural bonuses (nesting beyond 1, cyclic state return, relay hop, fan-in/fan-out, and actor$\leftrightarrow$system alternation) and standalone sequential `when` clauses do not count toward the gate.
- **Same-axis compounding:** Any single axis (`CF`, `ST`, or `EI`) has $\ge 2$ primary structural units.
- **Cross-axis compounding:** At least **2 distinct axes** each have $\ge 1$ primary structural unit **AND** total primary structural units across all 3 axes $\ge 3$.
- **Closed-gate output:** When neither condition holds, `RawScore` is `0` and all gated axis unit counts report `0`.
- **Examples kept at `0`:** Isolated single cues (e.g., *"If you pass `--json`, output is JSON; otherwise it defaults to text."* or *"The CLI calls the Sidecar"*), isolated shallow pairs (`1` shallow `if` + `1` single-hop call = `2` total units), and single-cue + bonus pairs.
- **Examples that activate:** Hybrid multi-axis blocks such as past-tense postmortem timelines combining a condition, a state transition, and entity handoffs.

### 3.3 Raw Score, Attenuation & Normalization

| Scope | Formulas & Rollups | Edge Cases & Ranking |
|---|---|---|
| **Prose Block** | `RawScore = CF_score + ST_score + EI_score` (after the compounding gate); `Score = RawScore * section_diagram_factor`; `Value (Density) = (Score / Words) * 100` | `RawScore = 0` if ungated; `Value = 0` when `Words == 0` |
| **Section** | Sum `ControlFlowUnits`, `StateTransitionUnits`, `EntityInteractionUnits`, `RawScore`, and `Score` across constituent Prose Blocks; `Value (Density) = (Score / Words) * 100` | `Value = 0` when `Words == 0` |
| **Document** | Sum axis units, `RawScore`, and `Score` across constituent Prose Blocks; `Value (Density) = (Score / Words) * 100`; track `Diagrams` and `DiagramFreeSections` (prose-bearing Sections with `Diagrams == 0`) | `DensestBlock` and `DensestSection` rank by attenuated **`Score`** (first wins a tie; `nil`/omitted when no block or section has `Score > 0`) |

---

## 4. Existing-Diagram Detection & Section Attenuation

### 4.1 Existing-Diagram Inventory (`Section.Diagrams` & `Document.Diagrams`)

A `Section` counts every existing visual diagram from four sources:

| Source | Matching Syntax / Criteria | Exclusions |
|---|---|---|
| **1. Explicit diagram fenced code blocks** | Case-insensitive language tag: `mermaid`, `plantuml`, `puml`, `dot`, `graphviz`, `d2`, `pikchr`, `ditaa`, `svgbob`, `nomnoml`, `erd`, `vega`, `vega-lite`, `blockdiag`, `seqdiag`, `actdiag`, `nwdiag`, `wavedrom`, `excalidraw`, `drawio`, `c4`, `structurizr`, `svg` | Not stated |
| **2. Inline HTML `<svg>` and `<img>`** | Block-level HTML and inline HTML inside paragraphs, headings, and GFM table cells | Not stated |
| **3. Non-badge Markdown image embeds** | `![alt](url)` inside paragraphs, headings, and GFM table cells | Status/shield badges matching `shields.io`, `badgen.net`, `badge.fury.io`, `goreportcard.com`, `circleci.com`, `travis-ci.org`, `travis-ci.com`, `codecov.io`, `coveralls.io`, `badge.svg`, `/badges/`, `/badge/`, or trailing `/badge` |
| **4. ASCII-art fenced code blocks** | Unlabeled, `text`, `txt`, or `ascii` fence with $\ge 3$ non-empty lines plus flow arrows or closed box geometry (details below) | Directory trees, bordered CLI tables, `ls -l` symlinks, and code/log snippets (details below) |

**AST and image-only paragraph rules:**

- `walker.visit` (`internal/cogload/cogload.go`) returns early for non-block nodes. Therefore, Markdown `*ast.Image` nodes and inline HTML `<svg>`/`<img>` tags inside paragraphs, headings, and table cells MUST be detected via an inline walk over block children (alongside `inline.go`'s existing `*ast.Image` handling).
- A Markdown paragraph containing **only** an image or badge embed (`Words == 0`) MUST NOT be emitted as a 0-word Prose Block. This keeps standalone diagrams and README badge rows from distorting `Prose Block` count or `Paragraph Length`.
- Non-badge images still increment `Section.Diagrams`.
- Leading diagrams before the first heading open an `(untitled)` Section so `sum(Section.Diagrams) == Document.Diagrams`.
- Paragraphs mixing prose and an inline image count both the prose and the diagram.

**ASCII-art heuristic criteria:**

An unlabeled, `text`, `txt`, or `ascii` fenced code block must have $\ge 3$ non-empty lines AND meet at least one of two geometry checks:

- **Flow arrows:** $\ge 2$ flow arrows (`-->`, `<--`, `==>`, `->`, `<-`, `▼`, `▲`, `▶`, `◀`). ASCII arrows must be bounded by whitespace or box/bracket characters. The line must not look like code or logs (rejecting `;`, `:=`, `{`, `}`, `= `, function signatures `(...) -> `, code keywords like `fn`/`func`/`return`/`let`/`var`/`const`, and log-level/timestamp prefixes).
- **Closed box geometry:** `+---+` with `|` walls, OR **both** Unicode top corners (`┌┐╭╮`) **and** bottom corners (`└┘╰╯`) with `─`/`│` walls.

**Mandatory ASCII false-positive rejections (MUST NOT count as diagrams):**

- Directory trees (`├──`, `└──` with no closed box and no flow arrows).
- Bordered CLI tables (`psql`, `MySQL`, `prettytable`, and Unicode `┌─┬─┐` / `├─┼─┤` / `└─┴─┘` where box rows form a uniform column grid with repeated `+`/`┬`/`┼`/`┴` junctions across border rows and no external flow connectors).
- `ls -l` symlink listings (blocks whose only arrows are trailing `\S+ -> \S+` pairs at the end of lines).
- Code and log snippets containing arrows (`node->next`, `fn parse(...) -> Result<...>`, `v := <-ch`, `INFO request -> handler`).

**Known out-of-scope heuristic limits:**

- (a) CJK/wide-character terminal display-width alignment in ASCII tables.
- (b) Backslash-escaped badge hostnames (`shields\.io`).
- (c) HTML comments spanning across Goldmark block boundaries.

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

**Per-level JSON fields:**

| Level | Fields under `diagrammable_prose` |
|---|---|
| **Document** | `status`, `reason?`, `value`, `score`, `raw_score`, `control_flow_units`, `state_transition_units`, `entity_interaction_units`, `diagrams`, `diagram_free_sections`, `densest_block?`, `densest_section?` |
| **Section** | `status`, `reason?`, `value`, `score`, `raw_score`, `control_flow_units`, `state_transition_units`, `entity_interaction_units`, `diagrams` |
| **Block** | `status`, `reason?`, `value`, `score`, `raw_score`, `control_flow_units`, `state_transition_units`, `entity_interaction_units` |

### 5.2 CLI Table Output

- **Summary table:** Adds row `Diagrammable Prose Density` with `Value` (per 100 Words) and a basis string:
  - When available: `CF: <n>, ST: <n>, EI: <n>; <d> diagrams; <df> diagram-free sections`. Appends `; <u> unbound frames` when `UnboundFrames > 0`, plus worst block and section offenders when `Score > 0`.
  - When unavailable: `<reason>` (matching *Entity / Layer Churn* and *Clauses per T-Unit* without duplicating the `unavailable` value cell).
- **Section breakdown table** (rendered by default in `cogload` table output): Adds a `DIAGRAMMABLE` column showing `<density> (<score>)` (or `unavailable`). Showing both values keeps long, high-score Sections visible alongside normalized density.
- **Offender inspection:** Surfaces `DensestBlock` and `DensestSection` in the same worst-offender inspection layout as *Prose Comparison & Pseudo-Table Density*.

---

## 6. Benchmark Corpus & Empirical Evaluation Plan

Implementation MUST ship a deterministic benchmark suite (`testdata/diagrammable_benchmark.json`) and evaluation test across 5 strata. Each case carries a 0–3 ordinal rating:

- `0` = prose/list/table is better
- `1` = already diagrammed / marginal
- `2` = diagram clearly helps
- `3` = strongly diagrammable

| Stratum | Ordinal Rating | Contents & Verification Role |
|---|---|---|
| **A (`A_positive`)** | 2–3 | Multi-branch control flows, multi-actor handoffs, cyclic state lifecycles, architecture topologies, hybrid past-tense postmortems, `listGroup` decision trees, and verbatim real-repo passages |
| **B (`B_already_diagrammed`)** | 1 | Paired copies of Stratum A passages augmented with each valid diagram form (Mermaid fence, Markdown image, inline `<svg>`, valid ASCII box-and-arrow) |
| **C (`C_table_worthy`)** | 0 | Stateless `if`/`then` attribute tables, comparison markers, and spec-token prose (4-way disjointness verification) |
| **D (`D_linear_list`)** | 0 | Linear numbered steps, isolated Connextra user stories, single `Given/When/Then` criteria, and clean bulleted scope lists |
| **E (`E_negative_or_cli_trap`)** | 0 and paired 3 traps | Lexical/syntactic homonyms (interrogative `if`/`whether`, hedging `if`, numeric `from X to Y`, bare entity lists, isolated single cues, linear historical narrative) **plus** paired CLI/Markdown traps (README status badge, `psql`/MySQL bordered CLI table, Unicode CLI table, directory tree + `ls -l` symlink listing) |

### 6.1 Required Real-Repo Corpus Expansion

The `ssr-dxe.7` prototype validated the schema on 40 cases: 36 synthetic cases plus 4 real-repo cases (`dp-14`, `dp-15`, `dp-22`, `dp-29`).

During implementation, `testdata/diagrammable_benchmark.json` MUST expand the real-repo subset with additional **verbatim, unedited Sections** from:

- `docs/example_bad/example_bad.md` (§2, §8)
- `docs/legacy_examples/always_bad.md`
- `docs/legacy_examples/good.md`
- `docs/legacy_examples/support.md`

Evaluation output MUST report metrics **separately** for the real-repo and synthetic subsets.

### 6.2 Evaluation Gates

- **Hard CI Gates (MUST pass 100% in CI):**
  1. **Existing-Diagram Detector Exact Match:** `100%` exact match on `expected_diagrams` across all cases, covering all 4 valid diagram formats and all 4 CLI/badge traps.
  2. **Paired Perturbation Invariants:** `100%` pass. Stratum B pairs MUST attenuate by exactly `0.5x`, and Stratum E CLI/badge trap pairs MUST stay `1.0x` unattenuated.
- **Provisional Calibration Targets** (reported separately for real-repo vs. synthetic subsets until independent human rating review):
  3. **Rank Correlation:** Spearman $\rho \ge 0.75$ against ordinal 0–3 ratings.
  4. **Discrimination:** ROC-AUC $\ge 0.90$ separating Stratum A positives from rating-0 negatives.
  5. **Per-Stratum False-Positive Rate:** $\le 10\%$ of rating-0 negatives in Strata C, D, and E scoring at or above the Stratum A median density.

### 6.3 Prototype Coverage & Unvalidated Sub-Cues

The `ssr-dxe.7` / `ssr-dxe.8` prototype ran `scripts/prototype_eval_diagrammable.py` against `testdata/prototype_diagrammable_benchmark.json` using production `tunits.load_gliner()` at `GLINER_THRESHOLD=0.5`.

**Validated in prototype:**

- **Signals exercised:** Control-Flow (`cond_clauses`, `max_cond_depth`, `else_branches`, `loop_parallel`, `guard_bools`), State Transitions (`from X to Y` and `to <STATE>` with uppercase/code-span state tokens), and Directed Entity Interactions (`unique_edges`, `relays`, `fan-out` bonus).
- **Diagram and perturbation gates:** `40/40` diagram exact match and `8/8` paired perturbation invariants.
- **False positives and anchor scores:** `0/17` rating-0 false positives (including `dp-35`), `dp-07 = 8.04`, and real-repo `dp-14 = 11.54` / `dp-15 = 8.59` vs. `dp-22 = 0.00` / `dp-29 = 0.00`.
- **Rank and discrimination:** Overall Spearman $\rho = 0.876$ and ROC-AUC $= 1.000$ (synthetic `n=36`: $\rho = 0.887$, AUC $= 1.000$).

**Not yet exercised in prototype (MUST be verified during implementation):**

1. State-driven EARS `while <state>` guards (`1.0`).
2. Standalone lifecycle predicates (`enter`, `exit`, `reset`, `move`, `transition`) outside explicit `from X to Y` / `to <STATE>` frames (`1.0`). Implementation MUST require an explicit state-token target so ordinary UI instructions (e.g., *"enter your password, then reset..."*) do NOT trip the cross-axis compounding gate on Stratum D lists.
3. Cyclic state-return bonus (`+1.0`).
4. Human-actor $\leftrightarrow$ system turn-alternation bonus (`+1.0`) via preserved GLiNER `label`.

**Implementation requirement:** Re-measure and report the §6.2 provisional calibration targets once all four remaining sub-cues are wired in production. Report per-stratum rating-0 FP rate ($\le 10\%$ at or above Stratum A median), Spearman $\rho \ge 0.75$, and ROC-AUC $\ge 0.90$ separately for real-repo vs. synthetic subsets without hard-failing CI. Verify specifically that all 17 prototype rating-0 negatives stay clean.

### 6.4 Shipped Calibration & Measured Accuracy (2026-11-30)

Running `features/diagrammable_benchmark_test.go` against the 54-case corpus (`testdata/diagrammable_benchmark.json`) with all four §6.3 sub-cues and PR #8 review hardening enabled yields the results below. The corpus contains 46 synthetic/adapted cases (including 6 adversarial everyday-prose negatives `dp-49`..`dp-54`) plus 8 strictly verbatim unedited real-repo Sections.

- **Hard CI Gate #1 (`expected_diagrams` exact match):** `54/54` (`100%`) — PASS.
- **Hard CI Gate #2 (paired perturbation invariants):** `8/8` (`100%`) — PASS. All 4 Stratum B pairs attenuate by exact `0.5x`, and all 4 Stratum E CLI/badge traps remain `1.0x`.

| Subset | Spearman $\rho$ (target $\ge 0.75$) | ROC-AUC (target $\ge 0.90$) | Rating-0 FP $\ge \text{median}(A)$ | Notes |
|---|---|---|---|---|
| **Overall (`n=54`)** | `0.890` | `0.974` | `0/27` (`0.0%`) | Stratum C `0/6`, Stratum D `0/7`, Stratum E `0/14` |
| **Real-repo verbatim (`n=8`)** | `0.973` | `1.000` | `0/4` (`0.0%`) | Document-wide lexical propagation of GLiNER-recognized entities resolved `dp-43` without requiring a Vocabulary Set |
| **Synthetic (`n=46`)** | `0.907` | `0.967` | `0/23` (`0.0%`) | All `17/17` prototype rating-0 negatives (`dp-20`..`dp-36`) and all `6/6` adversarial everyday-prose negatives (`dp-49`..`dp-54`) stay at `0.00` |

- **Verb-class deviation:** Eleven sequence/handoff verbs (`dispatch`, `redirect`, `deliver`, `exchange`, `subscribe`, `submit`, `click`, `approve`, `render`, `exhaust`, `update`) were added alongside the original 23 verbs in §3.1.

---

## 7. Delivery Plan (Vertical Implementation Tickets — Epic `ssr-b8o`)

Implementation is tracked in Beads epic **`ssr-b8o`** as six vertical tracer-bullet slices. Each slice is labeled `ready-for-agent`, sized for `< 300`-line PRs and one fresh agent session, built with TDD, and gated by `mise run test:sidecar`, `mise run ci`, and `mise run bdd`.

| Ticket | Title | Blocked By | Scope & Acceptance |
|---|---|---|---|
| `ssr-b8o.1` | Expand & Freeze Gold-Standard Benchmark Corpus (Real Repo + Synthetic) | None *(unblocked)* | Promote the 40-case prototype seed (`prototype/ssr-dxe-7`), expand with verbatim unedited repo Sections, obtain human 0–3 rating sign-off, and add a Go schema/completeness validation test. |
| `ssr-b8o.2` | Pure-Go Existing-Diagram Detection & Flat-Section Inventory | `ssr-b8o.1` | Implement inline AST pass for `*ast.Image` / inline `<svg>` / `<img>`, image-only paragraph rule, explicit diagram fences, strict ASCII-art guardrails, and flat-`Section` inventory. Proves `100%` exact match on `expected_diagrams` (Hard CI Gate #1). |
| `ssr-b8o.3` | Tracer Bullet: End-to-End Diagrammable Prose Density Walking Skeleton | `ssr-b8o.2` | First complete vertical slice: Sidecar Control-Flow primitives $\rightarrow$ Go client & scorer $\rightarrow$ `listGroup` aggregation, `0.5` attenuation, and strict ADR 0002 `spacy && gliner` degradation $\rightarrow$ CLI summary/section tables, `--json`, and worst-offender ranking $\rightarrow$ `features/18_diagram_inventory.feature` and `features/19_diagrammable_prose_density.feature`. |
| `ssr-b8o.4` | State Transitions Axis (`ST`) & Cross-Axis Compounding Gate | `ssr-b8o.3` | Implement end-to-end `ST` axis (non-numeric `from X to Y`, `to <STATE>`, EARS `while <state>`, state-token-anchored lifecycle predicates, cyclic return bonus), cross-axis compounding gate ($\ge 2$ axes with $\ge 3$ total units), and BDD scenarios. |
| `ssr-b8o.5` | Directed Entity Interactions Axis (`EI`), Actor$\leftrightarrow$System Alternation & Full Benchmark CI Gates | `ssr-b8o.4` | Implement end-to-end `EI` axis (preserved GLiNER `label`, predicate-argument role spans, Vocabulary+GLiNER edge binding, `O->S` relays, actor$\leftrightarrow$system alternation, fan-out bonus) plus full deterministic benchmark CI suite (Hard CI Gates #1 & #2 and provisional §6.2–§6.3 calibration reporting, separately for real-repo vs. synthetic, without hard-failing CI on provisional targets). |
| `ssr-b8o.6` | Glossary & Metrics Reference Finalization | `ssr-b8o.5` | Update `CONTEXT.md` (twelve $\rightarrow$ thirteen metric count) and add the factual **Diagrammable Prose Density** reference section to `docs/cognitive-load-metrics-reference.md`. |

### Follow-On Effort (Out of Scope Here)

After `cogload` ships **Diagrammable Prose Density**, spin up a separate follow-on effort to update `skills/cognitive-load-writer` so it uses the new metric to guide diagram rewrites.

