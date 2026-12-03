# Command & Vocabulary Reference

[Back to README](../README.md) · [Setup Guide](../SETUP.md)

Use this reference for CLI syntax, output structure, Vocabulary Sets, classic readability formulas, and exit codes. It also defines the required workflow for agents writing new documentation. For installation and environment variables, see the [Setup Guide](../SETUP.md).

## `cogload <file>`

Measures a single Markdown file with thirteen **Cognitive Load Metrics**. Stdin is not supported.

```bash
sesame-street-reader cogload doc.md           # Document, Section, and extreme tables
sesame-street-reader cogload --json doc.md    # full JSON report
```

### Flags

| Flag | Purpose | Default |
| --- | --- | --- |
| `--json` | Emits JSON with top-level keys `document`, `vocabulary`, `sections`, and `blocks` | Off (table output) |
| `--precision <n>` | Sets decimal places for table output | `2` |

### How `cogload` Reads Markdown

`cogload` measures prose inside **Prose Blocks** (paragraphs and list items). Headings, fenced code blocks, Markdown tables, and front matter are excluded from prose word and sentence counts.

Because `cogload` computes **Flesch-Kincaid Grade Level** from Markdown Prose Blocks using `cogload`'s Sentence/Word definitions and prose-only syllables per word, its value differs from `analyze -m flesch_kincaid_grade` on raw text.

For definitions, formulas, and editing levers for all thirteen metrics, see the [Cognitive Load Metrics Reference](cognitive-load-metrics-reference.md). For domain terms, see [`CONTEXT.md`](../CONTEXT.md). For detailed metric specifications, see:

- [`docs/plans/cognitive-load-metrics.md`](plans/cognitive-load-metrics.md)
- [`docs/plans/cognitive-load-new-metrics.md`](plans/cognitive-load-new-metrics.md)
- [`docs/plans/prose-comparison-density.md`](plans/prose-comparison-density.md)
- [`docs/plans/diagrammable-prose-density.md`](plans/diagrammable-prose-density.md)

### Reading the Output

Default table output presents three layers of diagnostic evidence:

1. **Document summary (`METRIC`, `VALUE`, `BASIS`):** Shows overall word and sentence counts, each of the thirteen metric values, and the exact basis or worst-offender line number.
2. **Extremes and hotspots (inside `BASIS` and `--json`):** Names the exact line number and text preview for the longest sentence, longest Prose Block, densest clause/action/enumeration sentences, top nominalizations, densest entity/transition blocks, and worst comparison or diagrammable blocks and sections.
3. **Sections table (`LINE`, `SECTION`, and per-section columns):** Breaks pacing down per flat heading Section so you can jump directly to dense parts of a long document.

If a required local model is absent, `cogload` still exits `0` and runs the remaining metrics. Only the metrics that depend on the missing model report `unavailable` with the underlying reason.

## `vocabulary init` and `vocabulary list`

Manage TOML **Vocabulary Sets** that protect domain terms from false-positive flags and keep spelling consistent.

```bash
sesame-street-reader vocabulary init          # writes engineering.toml and org.toml templates to user config
sesame-street-reader vocabulary list          # shows the Vocabulary Sets that would load
sesame-street-reader vocabulary list --json   # same, as JSON
```

`vocabulary init` creates starter `engineering.toml` and `org.toml` templates in your user configuration directory without overwriting existing files.

### Vocabulary Set Structure

Each TOML file belongs to one named set and supports five entries:

| Entry | Type | Purpose |
| --- | --- | --- |
| `immutable` | Array of strings | **Immutable Terms** kept as-is and exempted from Nominalization Density |
| `[canonical]` | Table (`canonical = [variants...]`) | **Canonical Preferred Terms** and spelling variants counted as one Word |
| `identifiers` | Array of strings | **Identifiers** counted as one Word and excluded from Nominalization Density and MTLD |
| `[entities]` | Table (`entity = [aliases...]`) | Declared **Entities** and aliases tracked by Entity / Layer Churn |
| `entity_ignore` | Array of strings (optional) | Suppresses false-positive Entity matches |

Example `engineering.toml`:

```toml
# mode = "override"   # omit or use "append" to extend lower layers

immutable = ["latency", "idempotency"]
identifiers = ["us-east-1"]
entity_ignore = []

[canonical]
failover = ["fail over", "fail-over"]

[entities]
"Knowledge Layer" = ["KL"]
```

### Layering, Overrides, and Conflicts

Vocabulary Sets load and merge across three layers, from lowest precedence to highest:

1. **Built-in:** The starter `engineering` set compiled into the binary.
2. **User:** `<config dir>/sesame-street-reader/vocabulary/` (honoring an absolute `XDG_CONFIG_HOME`).
3. **Repository:** The nearest ancestor `.sesame-street-reader/vocabulary/` directory, walking upward until `.git`.

When a higher-layer file uses the same set name as a lower layer:

- `mode = "append"` (the default) extends the lower set.
- `mode = "override"` replaces all lower layers for that set name, including the built-in set.

If loaded sets conflict—for example, placing the same term in both `immutable` and `[canonical]`—the command fails with exit code `1` and names both files.

## Agent Documentation Workflow

Agents using `sesame-street-reader` MUST review every new Markdown document with `sesame-street-reader cogload` and the `cognitive-load-writer` skill when they finish writing it.

Run these commands from the target repository root:

```bash
sesame-street-reader vocabulary list --json
sesame-street-reader cogload --json path/to/new-doc.md
```

Follow the [`cognitive-load-writer` skill](../skills/cognitive-load-writer/SKILL.md) to measure hotspots and refine the document before finishing. That skill defines Vocabulary Set loading and before-and-after delta reporting. It also defines how to report `unavailable` models verbatim.

## `analyze [file...]`

Computes **Simple Readability Metrics** with exact Python `textstat` 0.7.13 parity. It reads stdin when no file is given or when `-` is passed, and accepts multiple files.

```bash
sesame-street-reader analyze doc.txt
cat doc.txt | sesame-street-reader analyze
sesame-street-reader analyze -m flesch_reading_ease,gunning_fog --json doc.txt
```

### Flags

| Flag | Purpose | Default |
| --- | --- | --- |
| `--json` | Emits JSON instead of a table | Off (table output) |
| `-m`, `--metric <names>` | Selects specific metrics (comma-separated, repeatable) | All 20 metrics |
| `--precision <n>` | Sets decimal places for table output | `2` |

### Selectable Metric Names (20)

| Group | Metric IDs |
| --- | --- |
| **Readability grades & indexes** | `flesch_reading_ease`, `flesch_kincaid_grade`, `gunning_fog`, `smog_index`, `coleman_liau_index`, `automated_readability_index`, `dale_chall_readability_score`, `spache_readability`, `linsear_write_formula`, `text_standard`, `text_standard_label` |
| **Counts & reading time** | `difficult_words`, `reading_time`, `syllable_count`, `lexicon_count`, `sentence_count`, `char_count`, `letter_count`, `polysyllabcount`, `monosyllabcount` |

## Exit Codes

| Code | Meaning |
| --- | --- |
| `0` | Success (including `cogload` runs with `unavailable` model-dependent metrics) |
| `1` | Runtime, I/O, TOML parse, or Vocabulary Set conflict error |
| `2` | Usage, flag, or unknown-metric error |
