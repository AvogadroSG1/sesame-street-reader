# Cognitive Load Metrics: Plan for the Three New Metrics

Implementation plan for adding the three remaining Cognitive Load Reading and Writing Metrics to `sesame-street-reader cogload`:

1. **Requirement / Action Density per Sentence**
2. **List-as-Prose / Enumeration Density**
3. **Entity / Layer Churn**

Canonical domain terms are defined in `CONTEXT.md`. Architectural decisions are recorded in `docs/adr/0001-python-sidecar-for-syntax-metrics.md` and `docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`.

---

## Agreed Rules & Formulas

All three metrics are strictly **local, offline, deterministic, and quantitative** (no cloud LLMs, no qualitative labels, no pass/fail thresholds or exit codes).

### 1. Requirement / Action Density per Sentence

- **Runtime:** Python Sidecar (`en_core_web_trf` dependency parse). Reports `unavailable` if `en_core_web_trf` is unavailable.
- **What counts as 1 Action Unit:**
  - Imperative verbs (`is_imperative`).
  - Obligation modals (`must`, `shall`, `should`) and obligation predicates (`require`, `expected to`, `needed to`).
  - Active finite verbs, their coordinated verb phrases (`conj`), and action complements (`xcomp`, e.g., *"requires the caller to retry"*).
- **Copular and existential exclusion (with invariant exception):**
  - Bare copular or existential descriptions count as **0** (e.g., *"The router is a Go binary."*, *"There are three regions."*).
  - When governed by an obligation modal or obligation predicate, they count as **1** (e.g., *"The handler must be idempotent."*, *"Retries should be bounded."*, *"Tokens are required to expire."*).
- **Immutable Terms:**
  - Matched Immutable Terms (such as *ingress and egress* or *build and deploy*) are sent as protected non-splittable spans whose interior tokens are excluded from action counting.
  - A governing modal or outer verb still contributes **1** Action Unit (*"We must build and deploy releases daily."* → `1`).
  - A guarded verb-phrase Immutable Term with no governing modal or outer verb scores **0**.

**Aggregation & Reporting:**

| Scope | Reported metrics & formulas | Tie-break / edge cases |
|---|---|---|
| Per Sentence | `action_units` (int) | Not stated |
| Per Prose Block | Mean and max `action_units` per Sentence | Not stated |
| Per Section & Document | Mean `action_units` per Sentence (`total_action_units / total_sentences`), total Action Units, worst-offender Sentence (highest count, line number, opening text) | Mean is `0` when no Sentences; first wins a tie |

**Measured accuracy & limits (`en_core_web_trf`):**

- Achieves **37/40 (92.5%)** on the checked-in hand-labelled engineering benchmark in `testdata/action_units_benchmark.json`, verified by `sidecar/tests/test_action_units_benchmark.py`.
- Three documented parser/rule limits:
  1. **Noun-verb homographs in coordinated object position:** `en_core_web_trf` can parse *"verify signatures and log failures"* identically to compound noun objects (*"store logs and database credentials"*). They are not heuristically promoted from `compound+NOUN`, avoiding false positives.
  2. **Fronted purpose infinitives:** Clauses such as *"To avoid loops, ..."* (`advcl`) are not counted as `xcomp` action complements.
  3. **Non-`be` linking verbs:** Verbs such as *"remains"* in *"Latency remains below fifty milliseconds."* are not in `BE_FORMS`, so they count as active verbs.

### 2. List-as-Prose / Enumeration Density

- **Runtime:** Python Sidecar (`en_core_web_trf` dependency parse). Reports `unavailable` if `en_core_web_trf` is unavailable.
- **What counts as an Inline Enumeration:**
  - Any syntactic coordination chain of **3 or more parallel items**, including nouns, noun phrases, adjectives, prepositional phrases, **and** coordinated verb/clause chains.
  - `find_inline_enumerations` walks transitive `conj` chains from each coordination head. This handles both fan-shaped spaCy dependencies (`A -> conj(B), conj(C)`) and right-branching chains (`A -> conj(B) -> conj(C)`).
  - Parentheticals/appositives (`appos`, `relcl`), dates, and 2-item pairings (*input and output*) do not count.
  - Immutable Terms (such as *ingress and egress*) count as 1 unit, never 2.
  - Applies across **all Prose Blocks** (both `paragraph` and `list_item`).

**Aggregation & Reporting:**

| Scope | Reported metrics & formulas | Tie-break / edge cases |
|---|---|---|
| Per Sentence | `inline_enumerations` (int count of 3+ item chains in the Sentence) | Not stated |
| Per Prose Block | Count of Sentences with ≥1 Inline Enumeration and total Inline Enumerations | Not stated |
| Per Section & Document | Percentage of Sentences with an Inline Enumeration (`(enumerated_sentences / total_sentences) * 100`), raw count of enumerated Sentences / total Inline Enumerations, and worst-offender Sentence | Percentage is `0` when no Sentences; worst offender ranks by most Inline Enumerations, then highest item count; first wins a tie |

### 3. Entity / Layer Churn

- **Runtime:** Python Sidecar (`en_core_web_trf` + offline-pinned `urchade/gliner_medium-v2.1`) plus Go Vocabulary Set (`[entities]` and `entity_ignore`).
- **Strict availability:** Reports `unavailable` if either `en_core_web_trf` or pinned GLiNER weights are absent. There is no silent fallback to Vocabulary-only.

**Entity Discovery & Normalization:**

1. **Vocabulary Set `[entities]` (highest precedence):** Exact or case-insensitive whole-word matches of declared canonical Entity names and their aliases map directly to their canonical Entity name.
2. **GLiNER zero-shot extraction:** Run `urchade/gliner_medium-v2.1` (pinned HF revision hash, loaded with `local_files_only=True`) at a tuned confidence threshold (default `0.5`). Default labels are `["software system", "architectural layer", "platform", "service", "actor"]`.
3. **Suppression:** Discard any span matching `entity_ignore` (case-insensitive whole-word).
4. **Unlisted span normalization** (for GLiNER spans not matched by `[entities]`):
   - Strip leading determiners (`the`, `a`, `an`).
   - Case-fold.
   - Lemmatize the head noun via spaCy's lookup lemmatizer **only when its Penn tag is `NNS`** (common plural noun). Proper nouns (`PROPN`/`NNPS` such as *Teams*, *Kubernetes*, *Redis*, *Jenkins*) MUST NOT be lemmatized.

**Primary Entity per Sentence & Churn Transitions:**

- Each Sentence has at most **1 primary Entity**:
  1. The Entity whose character span `[start, end)` overlaps the root clause's grammatical subject (`nsubj` or `nsubjpass`) token in spaCy.
  2. Fallback: the first Entity mentioned in the Sentence (by character offset).
- **Churn Transition:** Walk a Prose Block's Sentences in order, **skipping zero-entity Sentences**. Each adjacent pair of Entity-bearing Sentences with different primary Entities adds `1` to `transitions`.
- **Transition Rate:**
  - When `entity_bearing_sentences >= 2`: status is `ok` and rate is `transitions / (entity_bearing_sentences - 1)`.
  - When `entity_bearing_sentences < 2`: status is `too short` (matching MTLD's `too short` pattern).
  - For `too short` blocks, `transition_rate` is omitted/null in `--json`, shown as `too short` in tables, and excluded from Document/Section mean Transition Rate so "no data" is never conflated with "0 churn".

**Aggregation & Reporting:**

| Scope | Reported fields & formulas | Edge cases |
|---|---|---|
| Per Sentence | `entities` (ordered canonical/normalized names found), `primary_entity` (string or empty) | Not stated |
| Per Prose Block | `distinct_entities` (unique count), `transitions` (count), `transition_status` (`ok` \| `too short`), `transition_rate` | `transition_rate` present only when `ok` |
| Per Section & Document | Mean and max **Distinct Entities per Prose Block**; total **Churn Transitions** and mean **Transition Rate** across eligible (`ok`) Prose Blocks; worst-offender Prose Block by distinct entities and by transitions in `BASIS` | Reports `too short` when no Prose Block has ≥2 Entity-bearing Sentences |

---

## Vocabulary Set Schema Extensions

Extend `internal/vocabulary` and `cmd/vocabulary_templates/org.toml` (and `engineering.toml` if appropriate):

```toml
immutable = []
identifiers = []
entity_ignore = []

[canonical]
# failover = ["fail over", "fail-over"]

[entities]
# "Knowledge Layer" = ["KL", "knowledge layer"]
# "Content Ingestion" = ["ingestion pipeline"]
# "Slack" = []
```

- **Overlap rules:**
  - `[entities]` MAY overlap with `immutable` and `identifiers` (so a term like `"Content Ingestion"` can be both an Entity and an Immutable Term).
  - Conflict checks MUST fail and name both files if two different canonical Entities claim the same alias.
  - Conflict checks MUST also fail and name both files if an Entity or alias appears in `entity_ignore`.
- **Layering:** `[entities]` and `entity_ignore` follow the existing 3-layer (`built-in` → `user` → `repo`) `append` / `override` semantics.

---

## Sidecar Protocol Extensions

1. **Ready handshake:** extend the startup JSON line from `{"ready": true, "model": "en_core_web_trf"}` to advertise per-model availability:
   ```json
   {
     "ready": true,
     "model": "en_core_web_trf",
     "capabilities": {
       "spacy": {"available": true, "model": "en_core_web_trf"},
       "gliner": {"available": true, "model": "urchade/gliner_medium-v2.1", "revision": "<pinned-sha>"}
     }
   }
   ```
   If GLiNER weights are not cached locally (`local_files_only=True` fails), the sidecar still starts cleanly with `gliner.available = false` and an explicit `reason`.
   The Go adapter eagerly starts and probes a configured sidecar for empty documents too, so startup failures and per-model capabilities determine availability consistently with non-empty documents. It does not send an empty parse batch.
2. **Request / Response:** Batched JSON-lines requests send `syntaxText` (where Code Spans and bare URLs are replaced by the `CODE` placeholder, matching `internal/cogload/syntax.go`). Requests also include per-Sentence `immutable_spans` and `code_spans` arrays (one list per Sentence), with each range shaped as `{ "start": int, "end": int }` in `syntaxText` character offsets.
   - **Immutable Term handling in Python:** `tunits.py` validates and normalizes each Sentence's `immutable_spans` into sorted, non-overlapping protected character ranges via `normalize_immutable_spans(doc, spans)`. It runs on the unmodified spaCy parse rather than calling `doc.retokenize()`, avoiding T-unit parse corruption and quadratic split reindexing. As a result, `count_action_units` and `find_inline_enumerations` treat multi-word Immutable Terms such as *ingress and egress* as single non-splittable units without shifting character offsets.
   - **Explicit Code Span masks:** Each `code_spans` entry gives the `[start, end)` range of a masked Code Span or bare URL placeholder. GLiNER entities overlapping any such range are discarded, including when a code placeholder is directly adjacent to prose (for example, `` `api`Gateway ``). An explicit empty list means no text is masked, so a literal prose word `CODE` is not mistaken for a placeholder. Omitted or `null` `code_spans` remain supported for legacy direct Python callers, which retain the `CODE` token fallback.
   - **Code Spans & offset alignment:** Both spaCy and GLiNER run on `syntaxText`, so GLiNER spans and spaCy `nsubj_span` share the exact same character coordinate frame and map back to `visible` text via `syntaxAt`. Prose mentions and Vocabulary `[entities]` matches remain unaffected by code masking.

**Per-Sentence response fields:**

| Field | Shape / availability | Purpose |
|---|---|---|
| `t_units` / `fragment` | Existing fields | T-unit length and clause counts |
| `action_units` | `int` | Requirement / Action Unit count |
| `inline_enumerations` | List of `{start, end, items}` | Detected 3+ item coordination chains |
| `entities` | When `gliner.available`: list of `{text, normalized, start, end, score}` | Raw and normalized GLiNER entity spans |
| `nsubj_span` | `{start, end}` or `null` | Root grammatical subject span for primary-Entity alignment |

Go owns merging Vocabulary `[entities]` with `entity_ignore` and GLiNER spans, and computing final `primary_entity`, `distinct_entities`, and `transitions` with character-offset alignment. This keeps Vocabulary Set logic in one place and keeps the Python sidecar stateless with respect to repo vocabularies.

---

## Phased Implementation Plan

### Phase 1 — Vocabulary Set `[entities]` & `entity_ignore` (Pure Go)
- **Targets:** `internal/vocabulary/` (`vocabulary.go`, `parse.go`, `conflict.go`, tests), `cmd/vocabulary.go`, `cmd/vocabulary_templates/org.toml`, and `features/08_vocabulary_templates.feature`.
- **Work:**
  - Parse `[entities]` and `entity_ignore` from TOML and merge them across layers (`append`/`override`).
  - Add conflict checks for duplicate entity aliases across sets and for entity vs. `entity_ignore` collisions. Explicitly permit `[entities]` overlap with `immutable` and `identifiers`.
  - Expose entity and ignore matching helpers on `*vocabulary.Vocabulary`.
  - List entities in `sesame-street-reader vocabulary`.
- **Verification:** `go test ./internal/vocabulary/... ./cmd/...` and the BDD vocabulary feature.

### Phase 2 — Sidecar Capabilities & Syntax Extraction (Python + Go Sidecar Wrapper)
- **Targets:** `internal/sidecar/tunits.py`, `internal/sidecar/sidecar.go`, `sidecar/tests/test_tunits.py`, and `internal/sidecar/sidecar_test.go`.
- **Work:**
  - Remove `"lemmatizer"` from `EXCLUDED` in `tunits.py` (`EXCLUDED = ["ner"]`).
  - Implement `count_action_units(doc)` covering imperatives, modals, coordinated verbs, `xcomp`, and copular exclusion with the modal/obligation exception.
  - Implement `find_inline_enumerations(doc)` covering 3+ item `conj` chains while excluding appositives, parentheticals, and 2-item pairs.
  - Implement `root_nsubj_span(doc)` (character span of root `nsubj`/`nsubjpass`) and the `NNS`-only lemmatization helper.
  - Extend the sidecar handshake with `capabilities.spacy` and `capabilities.gliner`, and update Go `sidecar.go` to decode per-capability availability.
- **Verification:**
  - `mise run test:sidecar` with new unit tests on 20+ hand-checked engineering sentences covering copular invariants, verb chains, parentheticals, imperatives, and `NNS` vs. `PROPN`.
  - `go test ./internal/sidecar/...`.

### Phase 3 — Offline-Pinned GLiNER Integration (Python Sidecar + Setup Tooling)
- **Targets:** `sidecar/pyproject.toml`, `sidecar/uv.lock`, `internal/sidecar/tunits.py`, `mise.toml`, `scripts/install.sh`, and `sidecar/tests/test_tunits.py`.
- **Work:**
  - Add the `gliner` dependency to `sidecar/pyproject.toml` and pin an exact Hugging Face revision hash for `urchade/gliner_medium-v2.1`.
  - Add a pre-fetch step to sidecar setup (`mise.toml` and `scripts/install.sh`) that caches the pinned revision locally.
  - Load GLiNER in `tunits.py` with `local_files_only=True`. If weights are absent, report `gliner.available = false` with a clear setup hint and continue serving spaCy metrics.
  - Return normalized GLiNER spans (`text`, `normalized` via `NNS`-only spaCy lemmatizer, `start`, `end`, `score`) per Sentence.
- **Verification:** `mise run test:sidecar`, covering both a cached model and simulated missing-cache offline degradation.

### Phase 4 — Go Metric Computation in `internal/cogload`
- **Targets:** New files `internal/cogload/actions.go`, `enumerations.go`, `entities.go`, and unit tests; updates to `internal/cogload/cogload.go` and `syntax.go`.
- **Work:**
  - Extend the `SyntaxParser` interface and the `Report`, `Section`, `Block`, and `Sentence` structs with the three new metrics and their availability/reason fields.
  - Wire **Requirement / Action Density** and **List-as-Prose / Enumeration Density** from sidecar results, preserving Immutable Term spans as single units.
  - Implement **Entity / Layer Churn** in Go:
    - Merge Vocabulary `[entities]` (precedence) with GLiNER spans and filter `entity_ignore`.
    - Align the primary Entity to `nsubj_span` by character-offset overlap, falling back to the first mentioned Entity.
    - Skip zero-entity Sentences when counting Churn Transitions.
    - Aggregate results per Block, Section, and Document.
- **Verification:** `go test -cover ./internal/cogload/...` using deterministic stub parsers. Tests cover ties, zero-entity sentences, pronoun continuity, `NNS` vs. `PROPN` entities, and independent `spacy`/`gliner` unavailability.

### Phase 5 — CLI Table, `--json` Output & End-to-End BDD
- **Targets:** `cmd/cogload.go`, `cmd/cogload_test.go`, `docs/cognitive-load-metrics-reference.md`, `README.md`, and three new BDD features (`features/13_requirement_action_density.feature`, `features/14_list_as_prose.feature`, `features/15_entity_layer_churn.feature`).
- **Work:**
  - Add 3 rows to the Document table (`METRIC | VALUE | BASIS` with worst-offender line and opening), Section summary columns, and full per-Sentence/per-Block `--json` fields.
  - Update `docs/cognitive-load-metrics-reference.md` to mark all ten metrics implemented and align wording with `CONTEXT.md`.
  - Run full quality gates (`mise run ci`, `mise run bdd`, `mise run test:sidecar`) plus a live smoke run of `sesame-street-reader cogload` on sample Markdown files.
