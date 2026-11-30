# ADR 0002: Expand Python sidecar and add offline GLiNER for the three new Cognitive Load Metrics

- Status: Accepted
- Date: 2026-11-26

## Context and Problem Statement

Three new Cognitive Load Reading and Writing Metrics are being added to `cogload`:

1. **Requirement / Action Density per Sentence** (counting distinct Action Units per Sentence)
2. **List-as-Prose / Enumeration Density** (detecting Inline Enumerations of 3+ parallel items)
3. **Entity / Layer Churn** (measuring distinct Entities per Prose Block and Churn Transitions between adjacent Sentences)

ADR 0001 scoped the Python Sidecar (`en_core_web_trf`) exclusively to Mean T-Unit Length and Clauses per T-Unit. The three new metrics require accurate dependency parses (for coordinated verbs, obligation modals, `conj` chains, and grammatical subjects) and open-vocabulary entity recognition for architectural layers, systems, and platforms without forcing teams to maintain exhaustive Vocabulary Sets.

## Decision Drivers

- All metrics MUST remain 100% local, offline, and deterministic (reproducible in CI without cloud LLM APIs).
- A metric MUST mean one thing wherever it is reported; when a required model is missing, dependent metrics MUST report `unavailable` rather than silently falling back to weaker heuristics.
- Pure-Go metrics (the original five) MUST keep working without Python installed.
- Teams SHOULD get useful Entity / Layer Churn out of the box on unlabeled docs while retaining deterministic override and alias folding via Vocabulary Sets.

## Considered Options

- **Pure-Go POS/punctuation heuristics + Vocabulary-only entities:** Keeps the sidecar minimal, but `prose/v3` lacks dependency trees (breaking coordination vs. parenthetical detection and verb tagging on technical prose) and Vocabulary-only entity matching silently misses unlisted systems/layers.
- **Expand the existing spaCy `en_core_web_trf` sidecar + spaCy built-in OntoNotes `ner`:** Reuses weights already on disk, but OntoNotes `ner` misses generic-sounding internal layer names (*Knowledge Layer*, *Content Ingestion*, *Platform*) and introduces unrelated entity noise.
- **Expand the existing spaCy `en_core_web_trf` sidecar + offline-pinned local GLiNER (`urchade/gliner_medium-v2.1`) layered with Vocabulary Set `[entities]`:** Uses spaCy's dependency parse and lookup lemmatizer for Action Units, Inline Enumerations, grammatical subjects (`nsubj`), and common-noun (`NNS`) normalization, while Apache-2.0 GLiNER provides zero-shot entity discovery on CPU PyTorch (already installed in `sidecar/`) and Vocabulary Set `[entities]` provides guaranteed recall, alias folding, and `entity_ignore` suppression.

## Decision Outcome

Chosen option: **Expand the existing Python Sidecar with spaCy syntax/lemmatizer rules and offline-pinned local GLiNER (`urchade/gliner_medium-v2.1`).**

- **Scope amendment to ADR 0001:** The Sidecar now serves five metrics:
  - Powered by `en_core_web_trf` (4 metrics): Mean T-Unit Length, Clauses per T-Unit, Requirement / Action Density per Sentence, and List-as-Prose / Enumeration Density.
  - Powered by `en_core_web_trf` + `urchade/gliner_medium-v2.1` (1 metric): Entity / Layer Churn.
- **Independent capability degradation:** The Sidecar reports readiness per model (`spacy` and `gliner`). If `en_core_web_trf` is available and GLiNER is absent, the four spaCy metrics run normally and only Entity / Layer Churn reports `unavailable` with the reason. There is no silent fallback to Vocabulary-only matching.
- **Strict offline execution:** GLiNER weights MUST be pinned to an exact Hugging Face revision hash, pre-fetched during sidecar setup (`mise run setup:sidecar` / `scripts/install.sh`), and loaded with `local_files_only=True` at runtime. `cogload` MUST NEVER initiate network downloads during measurement.
- **Tool-owned model cache:** Set `SESAME_MODEL_CACHE` to store the optional Sidecar's downloaded models in `<path>/hub`, overriding ambient Hugging Face cache variables for setup and runtime.
- **Lemmatizer re-enabled:** `en_core_web_trf` removes `"lemmatizer"` from `EXCLUDED` (leaving `EXCLUDED = ["ner"]`) so unlisted GLiNER spans can lemmatize common plural head nouns (`NNS`) without mangling proper nouns (`PROPN`/`NNPS` such as *Teams*, *Kubernetes*, *Redis*).

## Consequences

- Five of ten Cognitive Load Metrics remain pure-Go single-binary; four require `en_core_web_trf`; one additionally requires the pinned GLiNER model.
- Sidecar install footprint increases by ~700–800 MB for `urchade/gliner_medium-v2.1` plus `gliner`/`transformers` dependencies, and per-document CPU latency increases when GLiNER runs.
- `SESAME_MODEL_CACHE` optionally relocates the downloaded model cache; these model files are fetched for the Python Sidecar and are not embedded in the Go binary.
- `CONTEXT.md` and Vocabulary Sets gain a fourth list (`[entities]`) plus optional `entity_ignore` suppression, separate from `[canonical]` so general writing-style canonicals never pollute Entity / Layer Churn.

## Links

- `docs/adr/0001-python-sidecar-for-syntax-metrics.md`
- `docs/plans/cognitive-load-new-metrics.md`
- `CONTEXT.md`

## Amendment (2026-11-30): Diagrammable Prose Density

The existing `en_core_web_trf` + offline-pinned `urchade/gliner_medium-v2.1` Sidecar now serves a **second** `spacy && gliner` metric: **Diagrammable Prose Density** (bringing Sidecar-served metrics to six: four `spacy`-only and two `spacy && gliner`, with zero new model weights or runtime dependencies).

- **Additive protocol extensions**: `internal/sidecar/tunits.py` preserves the existing GLiNER entity `label` (`actor` vs. `software system` / `service` / `platform` / `architectural layer`) in `_format_gliner_entities` and emits thin per-Sentence control-flow, state-transition, and predicate-argument role primitives. Go (`internal/cogload/`) owns Vocabulary merging, entity-to-edge binding, `listGroup` aggregation, compounding gates, Section attenuation, and final scoring.
- **Capability degradation**: *Diagrammable Prose Density* follows the exact same strict `capabilities.spacy && capabilities.gliner` contract as *Entity / Layer Churn* (reporting `unavailable` with the Sidecar reason if either model is absent, with no silent fallback).
- **Reference**: `docs/plans/diagrammable-prose-density.md`
