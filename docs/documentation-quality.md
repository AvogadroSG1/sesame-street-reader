# Documentation Quality Proof

[Back to README](../README.md) · [Setup Guide](../SETUP.md) · [Command & Vocabulary Reference](usage.md)

This report records the corpus audit, measurement conditions, baseline-to-revised metrics, and measurement caveats for `sesame-street-reader`'s maintained documentation.

## 1. What Changed

We applied the `cognitive-load-writer` workflow across all maintained project documentation using two distinct modes:

- **Audience adaptation (`README.md`) and destination extraction (`SETUP.md`, `docs/usage.md`).** `README.md` shifted from a setup-first reference into a low-bandwidth landing page for new users. Every installation, environment, daemon, observability, command, and vocabulary fact moved intact to `SETUP.md` or `docs/usage.md`.

- **Fact-preserving low-bandwidth rewrites (technical corpus).** Specifications, ADRs, research reports, canonical definitions, portable skill mirrors, the historical handoff, and author-owned `AGENTS.md` prose kept every requirement, formula, constant, citation, date, status, and code block while splitting runaway sentences, walls of text, and stacked enumerations.

- **Metrics reference restructuring (`docs/cognitive-load-metrics-reference.md` and `skills/cognitive-load-writer/references/metrics-reference.md`).** Replaced the nine-column reference table with a two-column index and thirteen structured metric sections while preserving byte-identical sync from the literal table header through end of file.

- **Immutable generated blocks in `AGENTS.md`.** Only author-owned sections of `AGENTS.md` changed. Its generated `FORGE CONVENTIONS`, `BEADS INTEGRATION`, and `BEADS CODEX SETUP` blocks remained byte-identical and continue to contribute to the whole-file measurement. The `CLAUDE.md` symlink to `AGENTS.md` stayed untouched.

## 2. Coverage

All 28 existing maintained Markdown documents were baselined and reviewed, and 3 new maintained documents (`SETUP.md`, `docs/usage.md`, and this report) were added for a final measured corpus of 31 files.

| Document | Work group | Outcome |
| --- | --- | --- |
| `README.md` | Landing page & onboarding | changed |
| `SETUP.md` | Landing page & onboarding | new |
| `docs/usage.md` | Landing page & onboarding | new |
| `docs/documentation-quality.md` | Landing page & onboarding | new |
| `CONTEXT.md` | Canonical language & metric definitions | changed |
| `docs/cognitive-load-metrics-reference.md` | Canonical language & metric definitions | changed |
| `docs/adr/0000-template.md` | Architectural decision records | unchanged |
| `docs/adr/0001-python-sidecar-for-syntax-metrics.md` | Architectural decision records | changed |
| `docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md` | Architectural decision records | changed |
| `docs/adr/0003-sidecar-unix-socket-daemon.md` | Architectural decision records | changed |
| `docs/adr/0004-bundle-mermaid-skills-in-package.md` | Architectural decision records | changed |
| `docs/plans/cognitive-load-metrics.md` | Engineering specifications & reports | changed |
| `docs/plans/cognitive-load-new-metrics.md` | Engineering specifications & reports | changed |
| `docs/plans/diagrammable-prose-density.md` | Engineering specifications & reports | changed |
| `docs/plans/prose-comparison-density.md` | Engineering specifications & reports | changed |
| `docs/plans/l2sca-comparison.md` | Engineering specifications & reports | unchanged |
| `docs/plans/textstat-go-cli.md` | Engineering specifications & reports | changed |
| `docs/research/code-signing-and-corporate-install-trust.md` | Evidence research | changed |
| `docs/research/codex-desktop-skills-and-bootstrap.md` | Evidence research | changed |
| `docs/research/linguistic-nlp-signals-diagrammable-prose.md` | Evidence research | changed |
| `docs/research/prior-art-diagram-readiness-detection.md` | Evidence research | changed |
| `docs/research/udl-cogload-prose-vs-diagram.md` | Evidence research | changed |
| `docs/research/windows-arm64-sidecar-and-ci-runners.md` | Evidence research | changed |
| `skills/cognitive-load-writer/SKILL.md` | Project-owned agent skill | changed |
| `skills/cognitive-load-writer/references/metrics-reference.md` | Project-owned agent skill | changed |
| `skills/cognitive-load-writer/references/glossary.md` | Project-owned agent skill | changed |
| `skills/cognitive-load-writer/references/reader-profiles.md` | Project-owned agent skill | changed |
| `skills/cognitive-load-writer/references/diagram-rewrites.md` | Project-owned agent skill | changed |
| `skills/cognitive-load-writer/references/examples.md` | Project-owned agent skill | changed |
| `docs/HANDOFFS/handoff-cognitive-load-writer-skill.md` | Maintainer handoff & instructions | changed |
| `AGENTS.md` | Maintainer handoff & instructions | changed |

### Deliberate Exclusions

The following files stayed strictly immutable (verified by SHA-256 and symlink-target manifest) because they are intentional test/example inputs, upstream-originated skills, generated copies, or legal notices:

- Deliberate examples and fixtures: `docs/example_bad/`, `docs/legacy_examples/`, `testdata/`, and `docs/plans/cognitive-load-beads.jsonl`.

- Upstream-originated Mermaid skills (see ADR 0004): `skills/mermaid-base/`, `skills/mermaid-diagram-builder/`, `skills/mermaid-preview-refinement/`, and `skills/mermaid-publishing/`.

- APM-managed copies and manifests: `.agents/skills/`, `apm_modules/`, `apm.yml`, and `apm.lock.yaml`.

- Legal and generated content: `LICENSE`, `NOTICE`, the `CLAUDE.md` symlink, and the generated FORGE/BEADS blocks inside `AGENTS.md`.

## 3. How Measured

| Condition | Value |
| --- | --- |
| Measurement timestamp (UTC) | `2026-12-02T13:00:40Z` |
| CLI executable SHA-256 | `607334d93ddba9eca83352d5d29fb272e6ef2fc8172f3e306aadccf2f74a8a59` |
| Working directory | Repository root |
| Active Vocabulary Sets | `engineering` (built-in, mode `append`) |
| Environment isolation | Clean no-OTEL environment (all `OTEL_*` variables stripped) with pinned interpreter and cache paths |
| Model availability | spaCy (`en_core_web_trf`): `ok`; GLiNER (`urchade/gliner_medium-v2.1`): `ok` |
| Measurement pass bound | At most 2–3 passes per existing document (baseline, primary rewrite, and at most one targeted corrective pass on changed files) |

Baseline and final runs used the exact same binary, working directory, vocabulary layer, and no-OTEL environment.

## 4. Results

Each work group below starts with a five-column headline table, followed by collapsible per-document details containing word/sentence/block counts and all remaining metrics. For new documents, no baseline exists (`new`).

### Landing page & onboarding

| Document | Category | Mean Sentence Length | Max Sentence Length | Longest Prose Block |
| --- | --- | --- | --- | --- |
| `README.md` | README extraction | 15.81 → 12.76 | 54 → 30 | 107 → 75 |
| `SETUP.md` | new | new: 11.94 | new: 27 | new: 58 |
| `docs/usage.md` | new | new: 12.17 | new: 38 | new: 38 |
| `docs/documentation-quality.md` | new | new: 13.91 | new: 37 | new: 43 |

<details>
<summary><code>README.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 1312w / 83s / 54b → 625w / 49s / 28b |
| Flesch-Kincaid Grade Level | 11.85 → 11.64 |
| Paragraph Length (mean) | 24.30 → 22.32 |
| MTLD | 84.85 → 171.12 |
| Nominalization Density | 2.13% → 4.16% |
| Mean T-Unit Length | 15.46 → 11.43 |
| Clauses per T-Unit | 1.44 → 1.27 |
| Requirement / Action Density | 1.16 → 1.37 |
| List-as-Prose | 12.05% → 8.16% |
| Entity / Layer Churn | mean 0.63 ent, max 4, 4 trans (rate 0.70) → mean 0.57 ent, max 7, 2 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 7.13, score 93.50 (raw 93.50; 4 markers, 1 slots, 173 spec; 0 tables) → density 1.80, score 11.25 (raw 13.00; 3 markers, 0 slots, 17 spec; 2 tables) |
| Diagrammable Prose Density | density 0.84, raw 11.00, attenuated 11.00 (CF:11, ST:0, EI:0; 0 diagrams) → density 0.48, raw 3.00, attenuated 3.00 (CF:3, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>SETUP.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | new: 931w / 78s / 54b |
| Flesch-Kincaid Grade Level | new: 10.23 |
| Paragraph Length (mean) | new: 17.24 |
| MTLD | new: 90.09 |
| Nominalization Density | new: 1.29% |
| Mean T-Unit Length | new: 12.91 |
| Clauses per T-Unit | new: 1.31 |
| Requirement / Action Density | new: 1.32 |
| List-as-Prose | new: 19.23% |
| Entity / Layer Churn | new: mean 0.65 ent, max 3, 2 trans (rate 0.67) |
| Prose Comparison & Pseudo-Table Density | new: density 4.73, score 44.00 (raw 56.50; 5 markers, 2 slots, 94 spec; 7 tables) |
| Diagrammable Prose Density | new: density 0.21, raw 2.00, attenuated 2.00 (CF:2, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/usage.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | new: 426w / 35s / 28b |
| Flesch-Kincaid Grade Level | new: 9.68 |
| Paragraph Length (mean) | new: 15.21 |
| MTLD | new: 81.25 |
| Nominalization Density | new: 2.58% |
| Mean T-Unit Length | new: 13.86 |
| Clauses per T-Unit | new: 1.29 |
| Requirement / Action Density | new: 0.97 |
| List-as-Prose | new: 8.57% |
| Entity / Layer Churn | new: mean 0.11 ent, max 2, 1 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | new: density 4.05, score 17.25 (raw 17.50; 0 markers, 0 slots, 35 spec; 5 tables) |
| Diagrammable Prose Density | new: density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/documentation-quality.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | new: 612w / 44s / 26b |
| Flesch-Kincaid Grade Level | new: 13.48 |
| Paragraph Length (mean) | new: 23.54 |
| MTLD | new: 131.36 |
| Nominalization Density | new: 4.25% |
| Mean T-Unit Length | new: 13.85 |
| Clauses per T-Unit | new: 1.03 |
| Requirement / Action Density | new: 0.70 |
| List-as-Prose | new: 27.27% |
| Entity / Layer Churn | new: mean 0.50 ent, max 5, 1 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | new: density 5.68, score 34.75 (raw 35.50; 5 markers, 0 slots, 56 spec; 41 tables) |
| Diagrammable Prose Density | new: density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) |

</details>

### Canonical language & metric definitions

| Document | Category | Mean Sentence Length | Max Sentence Length | Longest Prose Block |
| --- | --- | --- | --- | --- |
| `CONTEXT.md` | same-purpose rewrite | 17.73 → 11.57 | 57 → 31 | 113 → 57 |
| `docs/cognitive-load-metrics-reference.md` | table-to-prose expansion | 17 → 13.22 | 47 → 37 | 47 → 99 |

<details>
<summary><code>CONTEXT.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 1188w / 67s / 31b → 1215w / 105s / 65b |
| Flesch-Kincaid Grade Level | 11.71 → 9.32 |
| Paragraph Length (mean) | 38.32 → 18.69 |
| MTLD | 68.59 → 69.97 |
| Nominalization Density | 3.45% → 3.46% |
| Mean T-Unit Length | 12.28 → 11.42 |
| Clauses per T-Unit | 1.20 → 1.19 |
| Requirement / Action Density | 0.79 → 0.60 |
| List-as-Prose | 23.88% → 18.10% |
| Entity / Layer Churn | mean 0.84 ent, max 5, 3 trans (rate 0.75) → mean 0.40 ent, max 4, 1 trans (rate 0.50) |
| Prose Comparison & Pseudo-Table Density | density 2.53, score 30.00 (raw 30.00; 13 markers, 0 slots, 21 spec; 0 tables) → density 2.59, score 31.50 (raw 31.50; 14 markers, 0 slots, 21 spec; 0 tables) |
| Diagrammable Prose Density | density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) → density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/cognitive-load-metrics-reference.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 85w / 5s / 3b → 3317w / 251s / 216b |
| Flesch-Kincaid Grade Level | 11.38 → 12.48 |
| Paragraph Length (mean) | 28.33 → 15.36 |
| MTLD | `too_short` → 97.40 |
| Nominalization Density | 3.53% → 5.00% |
| Mean T-Unit Length | 9.50 → 14.76 |
| Clauses per T-Unit | 1 → 1.31 |
| Requirement / Action Density | 0.80 → 0.67 |
| List-as-Prose | 20% → 18.73% |
| Entity / Layer Churn | mean 0.00 ent, max 0, 0 trans (rate `too short`) → mean 0.21 ent, max 7, 1 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 2.35, score 2.00 (raw 4.00; 0 markers, 0 slots, 8 spec; 1 tables) → density 2.08, score 69.00 (raw 71.00; 11 markers, 1 slots, 107 spec; 1 tables) |
| Diagrammable Prose Density | density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) → density 0.44, raw 14.50, attenuated 14.50 (CF:13, ST:0, EI:0; 0 diagrams) |

</details>

### Architectural decision records

| Document | Category | Mean Sentence Length | Max Sentence Length | Longest Prose Block |
| --- | --- | --- | --- | --- |
| `docs/adr/0000-template.md` | same-purpose rewrite | 2.85 → 2.85 | 10 → 10 | 10 → 10 |
| `docs/adr/0001-python-sidecar-for-syntax-metrics.md` | same-purpose rewrite | 12.17 → 10.18 | 42 → 23 | 53 → 38 |
| `docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md` | same-purpose rewrite | 18.53 → 11.87 | 60 → 22 | 60 → 45 |
| `docs/adr/0003-sidecar-unix-socket-daemon.md` | same-purpose rewrite | 18.92 → 13.38 | 58 → 30 | 66 → 46 |
| `docs/adr/0004-bundle-mermaid-skills-in-package.md` | same-purpose rewrite | 17.84 → 12.27 | 35 → 28 | 72 → 37 |

<details>
<summary><code>docs/adr/0000-template.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 37w / 13s / 13b → 37w / 13s / 13b |
| Flesch-Kincaid Grade Level | 11.78 → 11.78 |
| Paragraph Length (mean) | 2.85 → 2.85 |
| MTLD | `too_short` → `too_short` |
| Nominalization Density | 8.11% → 8.11% |
| Mean T-Unit Length | 10 → 10 |
| Clauses per T-Unit | 2 → 2 |
| Requirement / Action Density | 0.15 → 0.15 |
| List-as-Prose | 7.69% → 7.69% |
| Entity / Layer Churn | mean 0.00 ent, max 0, 0 trans (rate `too short`) → mean 0.00 ent, max 0, 0 trans (rate `too short`) |
| Prose Comparison & Pseudo-Table Density | density 8.11, score 3.00 (raw 3.00; 0 markers, 3 slots, 0 spec; 0 tables) → density 8.11, score 3.00 (raw 3.00; 0 markers, 3 slots, 0 spec; 0 tables) |
| Diagrammable Prose Density | density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) → density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/adr/0001-python-sidecar-for-syntax-metrics.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 353w / 29s / 23b → 336w / 33s / 24b |
| Flesch-Kincaid Grade Level | 8.81 → 8.17 |
| Paragraph Length (mean) | 15.35 → 14 |
| MTLD | 74.15 → 79.75 |
| Nominalization Density | 1.13% → 1.19% |
| Mean T-Unit Length | 13.29 → 11.64 |
| Clauses per T-Unit | 1.19 → 1.14 |
| Requirement / Action Density | 0.76 → 0.73 |
| List-as-Prose | 6.90% → 3.03% |
| Entity / Layer Churn | mean 0.39 ent, max 3, 1 trans (rate 1.00) → mean 0.42 ent, max 4, 1 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 1.70, score 6.00 (raw 6.00; 0 markers, 2 slots, 8 spec; 0 tables) → density 1.12, score 3.75 (raw 4.00; 0 markers, 0 slots, 8 spec; 1 tables) |
| Diagrammable Prose Density | density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) → density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 704w / 38s / 33b → 617w / 52s / 34b |
| Flesch-Kincaid Grade Level | 15.54 → 12.21 |
| Paragraph Length (mean) | 21.33 → 18.15 |
| MTLD | 106.04 → 142.06 |
| Nominalization Density | 5.54% → 5.19% |
| Mean T-Unit Length | 16.84 → 12.67 |
| Clauses per T-Unit | 1.23 → 1.18 |
| Requirement / Action Density | 1.26 → 0.85 |
| List-as-Prose | 21.05% → 9.62% |
| Entity / Layer Churn | mean 0.70 ent, max 4, 1 trans (rate 1.00) → mean 0.68 ent, max 5, 1 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 5.89, score 41.50 (raw 41.50; 5 markers, 0 slots, 68 spec; 0 tables) → density 5.27, score 32.50 (raw 32.50; 2 markers, 0 slots, 59 spec; 1 tables) |
| Diagrammable Prose Density | density 0.28, raw 2.00, attenuated 2.00 (CF:2, ST:0, EI:0; 0 diagrams) → density 0.32, raw 2.00, attenuated 2.00 (CF:2, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/adr/0003-sidecar-unix-socket-daemon.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 700w / 37s / 30b → 669w / 50s / 38b |
| Flesch-Kincaid Grade Level | 14.15 → 11.22 |
| Paragraph Length (mean) | 23.33 → 17.61 |
| MTLD | 115.19 → 130.80 |
| Nominalization Density | 2.43% → 2.24% |
| Mean T-Unit Length | 20.73 → 15.66 |
| Clauses per T-Unit | 1.31 → 1.21 |
| Requirement / Action Density | 1.30 → 1.04 |
| List-as-Prose | 18.92% → 12% |
| Entity / Layer Churn | mean 0.53 ent, max 3, 1 trans (rate 1.00) → mean 0.47 ent, max 3, 2 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 8.21, score 57.50 (raw 57.50; 1 markers, 0 slots, 112 spec; 1 tables) → density 7.81, score 52.25 (raw 52.50; 1 markers, 0 slots, 102 spec; 2 tables) |
| Diagrammable Prose Density | density 1.00, raw 7.00, attenuated 7.00 (CF:6, ST:0, EI:0; 0 diagrams) → density 0.71, raw 9.50, attenuated 4.75 (CF:8, ST:0, EI:0; 1 diagrams) |

</details>

<details>
<summary><code>docs/adr/0004-bundle-mermaid-skills-in-package.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 446w / 25s / 23b → 368w / 30s / 22b |
| Flesch-Kincaid Grade Level | 13.04 → 11.27 |
| Paragraph Length (mean) | 19.39 → 16.73 |
| MTLD | 97.58 → 115.73 |
| Nominalization Density | 0.90% → 1.36% |
| Mean T-Unit Length | 18.38 → 14.32 |
| Clauses per T-Unit | 1.44 → 1.18 |
| Requirement / Action Density | 1.12 → 0.80 |
| List-as-Prose | 12% → 3.33% |
| Entity / Layer Churn | mean 0.39 ent, max 5, 0 trans (rate `too short`) → mean 0.27 ent, max 5, 0 trans (rate `too short`) |
| Prose Comparison & Pseudo-Table Density | density 7.74, score 34.50 (raw 34.50; 2 markers, 0 slots, 63 spec; 0 tables) → density 7.40, score 27.25 (raw 27.50; 2 markers, 0 slots, 49 spec; 1 tables) |
| Diagrammable Prose Density | density 0.45, raw 2.00, attenuated 2.00 (CF:2, ST:0, EI:0; 0 diagrams) → density 0.54, raw 2.00, attenuated 2.00 (CF:2, ST:0, EI:0; 0 diagrams) |

</details>

### Engineering specifications & reports

| Document | Category | Mean Sentence Length | Max Sentence Length | Longest Prose Block |
| --- | --- | --- | --- | --- |
| `docs/plans/cognitive-load-metrics.md` | same-purpose rewrite | 14.78 → 10.27 | 89 → 35 | 159 → 66 |
| `docs/plans/cognitive-load-new-metrics.md` | same-purpose rewrite | 14.57 → 11.73 | 68 → 32 | 95 → 79 |
| `docs/plans/diagrammable-prose-density.md` | same-purpose rewrite | 20.25 → 12.70 | 61 → 34 | 109 → 70 |
| `docs/plans/prose-comparison-density.md` | same-purpose rewrite | 12.58 → 10.42 | 51 → 34 | 51 → 44 |
| `docs/plans/l2sca-comparison.md` | same-purpose rewrite | 8.33 → 8.33 | 23 → 23 | 49 → 49 |
| `docs/plans/textstat-go-cli.md` | same-purpose rewrite | 11.39 → 9.13 | 40 → 25 | 42 → 38 |

<details>
<summary><code>docs/plans/cognitive-load-metrics.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 1315w / 89s / 56b → 1160w / 113s / 82b |
| Flesch-Kincaid Grade Level | 9.22 → 7.52 |
| Paragraph Length (mean) | 23.48 → 14.15 |
| MTLD | 65.17 → 57.78 |
| Nominalization Density | 1.29% → 1.12% |
| Mean T-Unit Length | 13.72 → 11.14 |
| Clauses per T-Unit | 1.40 → 1.24 |
| Requirement / Action Density | 0.96 → 0.68 |
| List-as-Prose | 10.11% → 8.85% |
| Entity / Layer Churn | mean 0.20 ent, max 3, 1 trans (rate 0.50) → mean 0.06 ent, max 2, 0 trans (rate `too short`) |
| Prose Comparison & Pseudo-Table Density | density 3.73, score 49.00 (raw 49.00; 1 markers, 3 slots, 89 spec; 1 tables) → density 3.38, score 39.25 (raw 48.00; 2 markers, 4 slots, 82 spec; 3 tables) |
| Diagrammable Prose Density | density 0.15, raw 2.00, attenuated 2.00 (CF:2, ST:0, EI:0; 0 diagrams) → density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/plans/cognitive-load-new-metrics.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 1690w / 116s / 97b → 1537w / 131s / 106b |
| Flesch-Kincaid Grade Level | 12.07 → 10.90 |
| Paragraph Length (mean) | 17.42 → 14.50 |
| MTLD | 83.94 → 87.81 |
| Nominalization Density | 3.91% → 3.77% |
| Mean T-Unit Length | 16.65 → 13.76 |
| Clauses per T-Unit | 1.33 → 1.23 |
| Requirement / Action Density | 0.72 → 0.72 |
| List-as-Prose | 8.62% → 9.92% |
| Entity / Layer Churn | mean 0.13 ent, max 5, 1 trans (rate 1.00) → mean 0.18 ent, max 5, 1 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 7.96, score 134.50 (raw 134.50; 4 markers, 4 slots, 249 spec; 0 tables) → density 5.97, score 91.75 (raw 118.50; 5 markers, 3 slots, 216 spec; 4 tables) |
| Diagrammable Prose Density | density 0.21, raw 3.50, attenuated 3.50 (CF:3, ST:0, EI:0; 0 diagrams) → density 0.26, raw 4.00, attenuated 4.00 (CF:4, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/plans/diagrammable-prose-density.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 3078w / 152s / 129b → 1981w / 156s / 118b |
| Flesch-Kincaid Grade Level | 16.04 → 12.56 |
| Paragraph Length (mean) | 23.86 → 16.79 |
| MTLD | 109.44 → 112.08 |
| Nominalization Density | 3.61% → 3.69% |
| Mean T-Unit Length | 18.68 → 14.51 |
| Clauses per T-Unit | 1.33 → 1.12 |
| Requirement / Action Density | 0.66 → 0.61 |
| List-as-Prose | 10.53% → 10.90% |
| Entity / Layer Churn | mean 0.42 ent, max 5, 1 trans (rate 1.00) → mean 0.36 ent, max 6, 1 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 9.91, score 305.00 (raw 305.00; 14 markers, 13 slots, 542 spec; 0 tables) → density 5.49, score 108.75 (raw 151.00; 6 markers, 4 slots, 276 spec; 11 tables) |
| Diagrammable Prose Density | density 0.78, raw 24.00, attenuated 24.00 (CF:17, ST:0, EI:1; 0 diagrams) → density 0.29, raw 8.50, attenuated 5.75 (CF:5, ST:0, EI:1; 1 diagrams) |

</details>

<details>
<summary><code>docs/plans/prose-comparison-density.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 453w / 36s / 36b → 448w / 43s / 36b |
| Flesch-Kincaid Grade Level | 10.55 → 9.60 |
| Paragraph Length (mean) | 12.58 → 12.44 |
| MTLD | 55.86 → 67.84 |
| Nominalization Density | 1.10% → 1.34% |
| Mean T-Unit Length | 19.67 → 12.45 |
| Clauses per T-Unit | 1.33 → 1.27 |
| Requirement / Action Density | 0.56 → 0.49 |
| List-as-Prose | 11.11% → 9.30% |
| Entity / Layer Churn | mean 0.00 ent, max 0, 0 trans (rate `too short`) → mean 0.00 ent, max 0, 0 trans (rate `too short`) |
| Prose Comparison & Pseudo-Table Density | density 12.47, score 56.50 (raw 56.50; 1 markers, 4 slots, 102 spec; 0 tables) → density 6.31, score 28.25 (raw 55.50; 1 markers, 4 slots, 100 spec; 2 tables) |
| Diagrammable Prose Density | density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) → density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/plans/l2sca-comparison.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 150w / 18s / 14b → 150w / 18s / 14b |
| Flesch-Kincaid Grade Level | 5.93 → 5.93 |
| Paragraph Length (mean) | 10.71 → 10.71 |
| MTLD | 37.79 → 37.79 |
| Nominalization Density | 2.67% → 2.67% |
| Mean T-Unit Length | 13.38 → 13.38 |
| Clauses per T-Unit | 1.75 → 1.75 |
| Requirement / Action Density | 0.28 → 0.28 |
| List-as-Prose | 0% → 0% |
| Entity / Layer Churn | mean 0.86 ent, max 4, 1 trans (rate 1.00) → mean 0.86 ent, max 4, 1 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 1.67, score 2.50 (raw 2.50; 0 markers, 1 slots, 3 spec; 7 tables) → density 1.67, score 2.50 (raw 2.50; 0 markers, 1 slots, 3 spec; 7 tables) |
| Diagrammable Prose Density | density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) → density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/plans/textstat-go-cli.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 934w / 82s / 55b → 931w / 102s / 79b |
| Flesch-Kincaid Grade Level | 8.22 → 7.34 |
| Paragraph Length (mean) | 16.98 → 11.78 |
| MTLD | 97.49 → 110.67 |
| Nominalization Density | 2.25% → 2.36% |
| Mean T-Unit Length | 13 → 10.98 |
| Clauses per T-Unit | 1.32 → 1.24 |
| Requirement / Action Density | 0.55 → 0.48 |
| List-as-Prose | 4.88% → 6.86% |
| Entity / Layer Churn | mean 0.31 ent, max 2, 0 trans (rate `too short`) → mean 0.16 ent, max 2, 1 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 8.24, score 77.00 (raw 77.00; 1 markers, 1 slots, 149 spec; 0 tables) → density 8.54, score 79.50 (raw 79.50; 3 markers, 2 slots, 146 spec; 1 tables) |
| Diagrammable Prose Density | density 0.21, raw 2.00, attenuated 2.00 (CF:2, ST:0, EI:0; 0 diagrams) → density 0.21, raw 2.00, attenuated 2.00 (CF:2, ST:0, EI:0; 0 diagrams) |

</details>

### Evidence research

| Document | Category | Mean Sentence Length | Max Sentence Length | Longest Prose Block |
| --- | --- | --- | --- | --- |
| `docs/research/code-signing-and-corporate-install-trust.md` | same-purpose rewrite | 21.66 → 12.63 | 66 → 44 | 101 → 91 |
| `docs/research/codex-desktop-skills-and-bootstrap.md` | same-purpose rewrite | 18.56 → 15.61 | 58 → 39 | 93 → 95 |
| `docs/research/linguistic-nlp-signals-diagrammable-prose.md` | same-purpose rewrite | 14.27 → 10.13 | 73 → 43 | 101 → 74 |
| `docs/research/prior-art-diagram-readiness-detection.md` | same-purpose rewrite | 13.18 → 9.31 | 69 → 41 | 170 → 72 |
| `docs/research/udl-cogload-prose-vs-diagram.md` | same-purpose rewrite | 10.41 → 8.44 | 83 → 58 | 116 → 102 |
| `docs/research/windows-arm64-sidecar-and-ci-runners.md` | same-purpose rewrite | 20.32 → 13.56 | 84 → 42 | 140 → 75 |

<details>
<summary><code>docs/research/code-signing-and-corporate-install-trust.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 2534w / 117s / 85b → 2337w / 185s / 130b |
| Flesch-Kincaid Grade Level | 17.13 → 13.39 |
| Paragraph Length (mean) | 29.81 → 17.98 |
| MTLD | 108.24 → 103.70 |
| Nominalization Density | 3.47% → 3.68% |
| Mean T-Unit Length | 19.43 → 16.15 |
| Clauses per T-Unit | 1.46 → 1.34 |
| Requirement / Action Density | 1.37 → 0.87 |
| List-as-Prose | 10.26% → 11.89% |
| Entity / Layer Churn | mean 1.74 ent, max 9, 16 trans (rate 0.88) → mean 1.32 ent, max 8, 23 trans (rate 0.83) |
| Prose Comparison & Pseudo-Table Density | density 4.48, score 113.50 (raw 116.00; 2 markers, 7 slots, 212 spec; 6 tables) → density 3.46, score 80.75 (raw 102.00; 2 markers, 7 slots, 184 spec; 10 tables) |
| Diagrammable Prose Density | density 0.83, raw 21.00, attenuated 21.00 (CF:15, ST:1, EI:3; 0 diagrams) → density 0.34, raw 13.00, attenuated 8.00 (CF:13, ST:0, EI:0; 2 diagrams) |

</details>

<details>
<summary><code>docs/research/codex-desktop-skills-and-bootstrap.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 2339w / 126s / 96b → 1983w / 127s / 86b |
| Flesch-Kincaid Grade Level | 13.66 → 12.47 |
| Paragraph Length (mean) | 24.36 → 23.06 |
| MTLD | 104.27 → 104.87 |
| Nominalization Density | 2.01% → 2.47% |
| Mean T-Unit Length | 18.48 → 16.55 |
| Clauses per T-Unit | 1.46 → 1.35 |
| Requirement / Action Density | 1.25 → 1.04 |
| List-as-Prose | 13.49% → 13.39% |
| Entity / Layer Churn | mean 1.00 ent, max 5, 8 trans (rate 0.83) → mean 0.97 ent, max 5, 9 trans (rate 0.83) |
| Prose Comparison & Pseudo-Table Density | density 7.63, score 178.50 (raw 181.50; 12 markers, 4 slots, 319 spec; 4 tables) → density 6.90, score 136.75 (raw 147.00; 12 markers, 1 slots, 256 spec; 7 tables) |
| Diagrammable Prose Density | density 0.53, raw 12.50, attenuated 12.50 (CF:11, ST:1, EI:0; 0 diagrams) → density 0.58, raw 11.50, attenuated 11.50 (CF:10, ST:1, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/research/linguistic-nlp-signals-diagrammable-prose.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 3453w / 242s / 139b → 2512w / 248s / 133b |
| Flesch-Kincaid Grade Level | 14.27 → 13.07 |
| Paragraph Length (mean) | 24.84 → 18.89 |
| MTLD | 168.86 → 175.01 |
| Nominalization Density | 4.05% → 4.22% |
| Mean T-Unit Length | 20.29 → 15.16 |
| Clauses per T-Unit | 1.35 → 1.13 |
| Requirement / Action Density | 0.53 → 0.50 |
| List-as-Prose | 7.44% → 10.48% |
| Entity / Layer Churn | mean 0.45 ent, max 8, 1 trans (rate 1.00) → mean 0.56 ent, max 9, 4 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 8.64, score 298.50 (raw 310.00; 13 markers, 3 slots, 575 spec; 5 tables) → density 4.37, score 109.75 (raw 162.50; 10 markers, 1 slots, 293 spec; 13 tables) |
| Diagrammable Prose Density | density 0.32, raw 11.00, attenuated 11.00 (CF:9, ST:0, EI:0; 0 diagrams) → density 0.18, raw 4.50, attenuated 4.50 (CF:2, ST:0, EI:1; 0 diagrams) |

</details>

<details>
<summary><code>docs/research/prior-art-diagram-readiness-detection.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 3901w / 296s / 121b → 2477w / 266s / 101b |
| Flesch-Kincaid Grade Level | 15.21 → 12.90 |
| Paragraph Length (mean) | 32.24 → 24.52 |
| MTLD | 189.70 → 154.56 |
| Nominalization Density | 5.72% → 5.29% |
| Mean T-Unit Length | 21.63 → 15.36 |
| Clauses per T-Unit | 1.52 → 1.21 |
| Requirement / Action Density | 0.52 → 0.45 |
| List-as-Prose | 14.53% → 13.91% |
| Entity / Layer Churn | mean 0.78 ent, max 8, 6 trans (rate 1.00) → mean 0.79 ent, max 7, 5 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 3.40, score 132.50 (raw 138.50; 29 markers, 9 slots, 172 spec; 4 tables) → density 1.40, score 34.75 (raw 58.50; 15 markers, 3 slots, 66 spec; 11 tables) |
| Diagrammable Prose Density | density 0.05, raw 2.00, attenuated 2.00 (CF:2, ST:0, EI:0; 0 diagrams) → density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/research/udl-cogload-prose-vs-diagram.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 5341w / 513s / 161b → 4627w / 548s / 164b |
| Flesch-Kincaid Grade Level | 14.28 → 13.23 |
| Paragraph Length (mean) | 33.17 → 28.21 |
| MTLD | 139.94 → 141.40 |
| Nominalization Density | 4.98% → 5.34% |
| Mean T-Unit Length | 26.10 → 16.93 |
| Clauses per T-Unit | 1.77 → 1.39 |
| Requirement / Action Density | 0.45 → 0.40 |
| List-as-Prose | 8.58% → 8.58% |
| Entity / Layer Churn | mean 0.45 ent, max 6, 8 trans (rate 1.00) → mean 0.46 ent, max 8, 8 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 1.62, score 86.50 (raw 87.50; 30 markers, 22 slots, 41 spec; 3 tables) → density 1.28, score 59.00 (raw 64.00; 21 markers, 15 slots, 35 spec; 6 tables) |
| Diagrammable Prose Density | density 0.25, raw 13.50, attenuated 13.50 (CF:11, ST:0, EI:0; 0 diagrams) → density 0.16, raw 7.50, attenuated 7.50 (CF:6, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>docs/research/windows-arm64-sidecar-and-ci-runners.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 2641w / 130s / 100b → 2536w / 187s / 137b |
| Flesch-Kincaid Grade Level | 13.27 → 10.51 |
| Paragraph Length (mean) | 26.41 → 18.51 |
| MTLD | 95.71 → 87.80 |
| Nominalization Density | 1.44% → 1.58% |
| Mean T-Unit Length | 16.78 → 14.17 |
| Clauses per T-Unit | 1.43 → 1.24 |
| Requirement / Action Density | 1.29 → 0.89 |
| List-as-Prose | 15.38% → 10.70% |
| Entity / Layer Churn | mean 0.87 ent, max 5, 10 trans (rate 0.73) → mean 0.66 ent, max 5, 9 trans (rate 0.64) |
| Prose Comparison & Pseudo-Table Density | density 11.46, score 302.75 (raw 343.00; 10 markers, 13 slots, 630 spec; 6 tables) → density 9.38, score 238.00 (raw 315.00; 8 markers, 13 slots, 580 spec; 9 tables) |
| Diagrammable Prose Density | density 0.19, raw 5.00, attenuated 5.00 (CF:4, ST:0, EI:0; 0 diagrams) → density 0.34, raw 8.50, attenuated 8.50 (CF:6, ST:0, EI:1; 0 diagrams) |

</details>

### Project-owned agent skill

| Document | Category | Mean Sentence Length | Max Sentence Length | Longest Prose Block |
| --- | --- | --- | --- | --- |
| `skills/cognitive-load-writer/SKILL.md` | same-purpose rewrite | 20.56 → 13.38 | 61 → 38 | 61 → 55 |
| `skills/cognitive-load-writer/references/metrics-reference.md` | table-to-prose expansion | 17.50 → 13.54 | 47 → 37 | 47 → 99 |
| `skills/cognitive-load-writer/references/glossary.md` | same-purpose rewrite | 17.73 → 11.57 | 57 → 31 | 113 → 57 |
| `skills/cognitive-load-writer/references/reader-profiles.md` | same-purpose rewrite | 20.13 → 14.60 | 37 → 32 | 56 → 48 |
| `skills/cognitive-load-writer/references/diagram-rewrites.md` | same-purpose rewrite | 17.88 → 11.92 | 44 → 29 | 49 → 45 |
| `skills/cognitive-load-writer/references/examples.md` | same-purpose rewrite | 18.02 → 16.08 | 40 → 40 | 113 → 113 |

<details>
<summary><code>skills/cognitive-load-writer/SKILL.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 1624w / 79s / 61b → 1338w / 100s / 65b |
| Flesch-Kincaid Grade Level | 14.58 → 11.85 |
| Paragraph Length (mean) | 26.62 → 20.58 |
| MTLD | 135.86 → 153.16 |
| Nominalization Density | 3.39% → 3.29% |
| Mean T-Unit Length | 19.38 → 13.54 |
| Clauses per T-Unit | 1.49 → 1.31 |
| Requirement / Action Density | 1.56 → 1.26 |
| List-as-Prose | 17.72% → 13% |
| Entity / Layer Churn | mean 0.38 ent, max 3, 1 trans (rate 1.00) → mean 0.40 ent, max 3, 2 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 6.10, score 99.00 (raw 99.00; 18 markers, 1 slots, 142 spec; 0 tables) → density 4.07, score 54.50 (raw 60.00; 14 markers, 0 slots, 78 spec; 3 tables) |
| Diagrammable Prose Density | density 0.68, raw 11.00, attenuated 11.00 (CF:11, ST:0, EI:0; 0 diagrams) → density 0.60, raw 8.00, attenuated 8.00 (CF:8, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>skills/cognitive-load-writer/references/metrics-reference.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 70w / 4s / 3b → 3304w / 244s / 210b |
| Flesch-Kincaid Grade Level | 11.31 → 12.61 |
| Paragraph Length (mean) | 23.33 → 15.73 |
| MTLD | `too_short` → 97.14 |
| Nominalization Density | 2.86% → 4.99% |
| Mean T-Unit Length | 7.67 → 14.84 |
| Clauses per T-Unit | 1 → 1.31 |
| Requirement / Action Density | 1 → 0.68 |
| List-as-Prose | 0% → 19.26% |
| Entity / Layer Churn | mean 0.00 ent, max 0, 0 trans (rate `too short`) → mean 0.21 ent, max 7, 1 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 0.71, score 0.50 (raw 1.00; 0 markers, 0 slots, 2 spec; 1 tables) → density 2.04, score 67.50 (raw 68.00; 11 markers, 1 slots, 101 spec; 1 tables) |
| Diagrammable Prose Density | density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) → density 0.44, raw 14.50, attenuated 14.50 (CF:13, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>skills/cognitive-load-writer/references/glossary.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 1188w / 67s / 31b → 1215w / 105s / 65b |
| Flesch-Kincaid Grade Level | 11.71 → 9.32 |
| Paragraph Length (mean) | 38.32 → 18.69 |
| MTLD | 68.59 → 69.97 |
| Nominalization Density | 3.45% → 3.46% |
| Mean T-Unit Length | 12.28 → 11.42 |
| Clauses per T-Unit | 1.20 → 1.19 |
| Requirement / Action Density | 0.79 → 0.60 |
| List-as-Prose | 23.88% → 18.10% |
| Entity / Layer Churn | mean 0.84 ent, max 5, 3 trans (rate 0.75) → mean 0.40 ent, max 4, 1 trans (rate 0.50) |
| Prose Comparison & Pseudo-Table Density | density 2.53, score 30.00 (raw 30.00; 13 markers, 0 slots, 21 spec; 0 tables) → density 2.59, score 31.50 (raw 31.50; 14 markers, 0 slots, 21 spec; 0 tables) |
| Diagrammable Prose Density | density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) → density 0.00, raw 0.00, attenuated 0.00 (CF:0, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>skills/cognitive-load-writer/references/reader-profiles.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 302w / 15s / 10b → 292w / 20s / 12b |
| Flesch-Kincaid Grade Level | 12.97 → 11.00 |
| Paragraph Length (mean) | 30.20 → 24.33 |
| MTLD | 134.00 → 128.50 |
| Nominalization Density | 3.64% → 3.77% |
| Mean T-Unit Length | 18.80 → 13.89 |
| Clauses per T-Unit | 2 → 1.53 |
| Requirement / Action Density | 1.67 → 1.15 |
| List-as-Prose | 6.67% → 5% |
| Entity / Layer Churn | mean 1.00 ent, max 3, 1 trans (rate 0.50) → mean 0.75 ent, max 3, 1 trans (rate 0.50) |
| Prose Comparison & Pseudo-Table Density | density 0.75, score 2.25 (raw 4.00; 2 markers, 0 slots, 2 spec; 2 tables) → density 0.77, score 2.25 (raw 4.00; 2 markers, 0 slots, 2 spec; 2 tables) |
| Diagrammable Prose Density | density 1.66, raw 5.00, attenuated 5.00 (CF:5, ST:0, EI:0; 0 diagrams) → density 1.71, raw 5.00, attenuated 5.00 (CF:5, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>skills/cognitive-load-writer/references/diagram-rewrites.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 1162w / 65s / 60b → 1061w / 89s / 66b |
| Flesch-Kincaid Grade Level | 12.75 → 10.07 |
| Paragraph Length (mean) | 19.37 → 16.08 |
| MTLD | 125.52 → 126.43 |
| Nominalization Density | 2.93% → 2.83% |
| Mean T-Unit Length | 19.42 → 12.90 |
| Clauses per T-Unit | 1.93 → 1.64 |
| Requirement / Action Density | 1.29 → 1.03 |
| List-as-Prose | 18.46% → 14.61% |
| Entity / Layer Churn | mean 0.20 ent, max 3, 0 trans (rate `too short`) → mean 0.23 ent, max 3, 0 trans (rate `too short`) |
| Prose Comparison & Pseudo-Table Density | density 4.97, score 57.75 (raw 59.50; 3 markers, 2 slots, 106 spec; 1 tables) → density 4.92, score 52.25 (raw 54.00; 1 markers, 1 slots, 103 spec; 2 tables) |
| Diagrammable Prose Density | density 0.52, raw 6.00, attenuated 6.00 (CF:6, ST:0, EI:0; 0 diagrams) → density 0.85, raw 9.00, attenuated 9.00 (CF:9, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>skills/cognitive-load-writer/references/examples.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 1171w / 65s / 44b → 1029w / 64s / 41b |
| Flesch-Kincaid Grade Level | 13.96 → 12.92 |
| Paragraph Length (mean) | 26.61 → 25.10 |
| MTLD | 119.25 → 126.54 |
| Nominalization Density | 4.10% → 3.60% |
| Mean T-Unit Length | 15.94 → 14.82 |
| Clauses per T-Unit | 1.49 → 1.45 |
| Requirement / Action Density | 1.40 → 1.28 |
| List-as-Prose | 13.85% → 14.06% |
| Entity / Layer Churn | mean 0.98 ent, max 10, 8 trans (rate 0.75) → mean 1.00 ent, max 10, 8 trans (rate 0.75) |
| Prose Comparison & Pseudo-Table Density | density 2.22, score 26.00 (raw 33.50; 5 markers, 0 slots, 52 spec; 5 tables) → density 1.85, score 19.00 (raw 26.50; 4 markers, 0 slots, 41 spec; 6 tables) |
| Diagrammable Prose Density | density 1.00, raw 13.00, attenuated 11.75 (CF:12, ST:0, EI:0; 1 diagrams) → density 1.14, raw 13.00, attenuated 11.75 (CF:12, ST:0, EI:0; 1 diagrams) |

</details>

### Maintainer handoff & instructions

| Document | Category | Mean Sentence Length | Max Sentence Length | Longest Prose Block |
| --- | --- | --- | --- | --- |
| `docs/HANDOFFS/handoff-cognitive-load-writer-skill.md` | same-purpose rewrite | 11.88 → 9.39 | 41 → 36 | 41 → 36 |
| `AGENTS.md` | same-purpose rewrite | 14.60 → 11.99 | 33 → 28 | 80 → 40 |

<details>
<summary><code>docs/HANDOFFS/handoff-cognitive-load-writer-skill.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 570w / 48s / 44b → 648w / 69s / 60b |
| Flesch-Kincaid Grade Level | 10.63 → 10.14 |
| Paragraph Length (mean) | 12.95 → 10.80 |
| MTLD | 129.39 → 138.10 |
| Nominalization Density | 4.04% → 4.78% |
| Mean T-Unit Length | 15.38 → 11.81 |
| Clauses per T-Unit | 1.46 → 1.35 |
| Requirement / Action Density | 1.02 → 0.72 |
| List-as-Prose | 6.25% → 7.25% |
| Entity / Layer Churn | mean 0.32 ent, max 3, 0 trans (rate `too short`) → mean 0.17 ent, max 2, 0 trans (rate `too short`) |
| Prose Comparison & Pseudo-Table Density | density 9.56, score 54.50 (raw 54.50; 3 markers, 0 slots, 100 spec; 0 tables) → density 9.65, score 62.50 (raw 62.50; 5 markers, 0 slots, 110 spec; 0 tables) |
| Diagrammable Prose Density | density 0.70, raw 4.00, attenuated 4.00 (CF:4, ST:0, EI:0; 0 diagrams) → density 0.31, raw 2.00, attenuated 2.00 (CF:2, ST:0, EI:0; 0 diagrams) |

</details>

<details>
<summary><code>AGENTS.md</code> — full 13-metric breakdown</summary>

| Metric | Measurement |
| --- | --- |
| Words / Sentences / Blocks | 1095w / 75s / 55b → 911w / 76s / 56b |
| Flesch-Kincaid Grade Level | 10.74 → 9.42 |
| Paragraph Length (mean) | 19.91 → 16.27 |
| MTLD | 95.49 → 99.86 |
| Nominalization Density | 2.83% → 2.41% |
| Mean T-Unit Length | 12.01 → 11.14 |
| Clauses per T-Unit | 1.28 → 1.18 |
| Requirement / Action Density | 1.36 → 1.21 |
| List-as-Prose | 14.67% → 11.84% |
| Entity / Layer Churn | mean 0.80 ent, max 7, 3 trans (rate 1.00) → mean 0.66 ent, max 4, 2 trans (rate 1.00) |
| Prose Comparison & Pseudo-Table Density | density 5.21, score 57.00 (raw 57.00; 0 markers, 1 slots, 112 spec; 0 tables) → density 4.99, score 45.50 (raw 45.50; 0 markers, 1 slots, 89 spec; 2 tables) |
| Diagrammable Prose Density | density 0.55, raw 6.00, attenuated 6.00 (CF:6, ST:0, EI:0; 0 diagrams) → density 0.44, raw 4.00, attenuated 4.00 (CF:4, ST:0, EI:0; 0 diagrams) |

</details>

### Illustrative Project Sample (Immutable Demo Pair)

These two files under `docs/example_bad/` were measured with the same CLI binary for illustration only. Neither file was edited during this audit.

| Metric | `docs/example_bad/example_bad.md` | `docs/example_bad/example_bad-Revised.md` |
| --- | --- | --- |
| Words / Sentences / Blocks | 2090 / 47 / 40 | 934 / 110 / 102 |
| Mean Sentence Length | 44.47 | 8.49 |
| Flesch-Kincaid Grade Level | 26.25 | 9.45 |
| Max Sentence Length | 85 | 24 |
| Longest Prose Block | 130 | 35 |
| List-as-Prose | 53.19% | 5.45% |
| Diagrammable Prose (`raw` / `attenuated`) | 38.00 / 38.00 | 7.50 / 7.50 |

## 5. What the Numbers Do Not Prove

Read these deltas alongside their structural mechanics rather than treating any metric as an absolute grade:

- **Markdown tables, fenced code blocks, headings, and front matter are excluded from prose.** Moving dense reference lists or comparisons into tables—including in `skills/cognitive-load-writer/SKILL.md`, `AGENTS.md`, ADRs, plans, and research reports—lowers measured prose word counts and block averages mechanically.

- **Tables and diagrams apply mechanical section attenuation.** Adding a table halves a section's `prose_comparison` score (`0.5` factor), and adding a Mermaid diagram halves its `diagrammable_prose` score (`0.5` factor). Inspect `raw_score`, axis counts, and prose clarity separately.

- **Splitting paragraphs lowers block averages mechanically.** Dividing a wall of text into shorter paragraphs or bullets changes block averages even if sentence complexity stays high.

- **Reference-table-to-prose conversion expands measured coverage.** In `docs/cognitive-load-metrics-reference.md` and `skills/cognitive-load-writer/references/metrics-reference.md`, moving content out of the nine-column table into prose sections dramatically increases measured word count (baseline ~70–85 words vs. full metric definitions afterward). Those rows are marked `table-to-prose expansion` rather than same-scope prose rewrites.

- **README content was relocated, not deleted.** Setup, daemon, observability, and command reference material moved to `SETUP.md` and `docs/usage.md` (`README extraction`).

- **Historical sample reports are not fresh runs.** Pre-existing JSON snapshots or historical tables inside `docs/example_bad/`, `docs/plans/l2sca-comparison.md`, and `skills/cognitive-load-writer/references/examples.md` represent their original measurement dates.

- **Metrics do not prove comprehension or universal accessibility.** Lower syntactic load and cleaner structure support scanning, but they do not replace human review or user testing.

## 6. Reproduce It

Run these commands from the repository root with OpenTelemetry exporter variables unset (no `OTEL_*` environment variables):

```bash
# Inspect active Vocabulary Sets
sesame-street-reader vocabulary list --json

# Measure any maintained document
sesame-street-reader cogload --json README.md
sesame-street-reader cogload --json SETUP.md
sesame-street-reader cogload --json docs/usage.md
sesame-street-reader cogload --json docs/documentation-quality.md

# Reproduce the illustrative sample CLI output
sesame-street-reader cogload docs/example_bad/example_bad.md
sesame-street-reader cogload --json docs/example_bad/example_bad.md
sesame-street-reader cogload --json docs/example_bad/example_bad-Revised.md
```

To reproduce all 31 files in the corpus, run `sesame-street-reader cogload --json <path>` on each path listed in [Coverage](#2-coverage).
