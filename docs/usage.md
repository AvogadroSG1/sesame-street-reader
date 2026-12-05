# Command, Preferences & Vocabulary Reference

[Back to README](../README.md) · [Setup Guide](../SETUP.md)

Use this reference for commands, optional Target Values, Vocabulary Sets, and exit codes. For installation and environment variables, see the [Setup Guide](../SETUP.md).

## cogload `<file>`

Measures a single Markdown file with thirteen **Cognitive Load Metrics**. Stdin is not supported.

```bash
sesame-street-reader cogload doc.md           # Document, Section, and extreme tables
sesame-street-reader cogload --json doc.md    # full JSON report
```

On Windows, the **Sidecar** starts cold on every run. A run takes ~5–8 s. The first takes up to ~11 s. See [Windows Latency](../SETUP.md#windows-latency).

### Flags

| Flag | Purpose | Default |
| --- | --- | --- |
| `--json` | Emits `preferences`, `document`, `vocabulary`, `sections`, and `blocks` as JSON | Off (table output) |
| `--precision <n>` | Sets decimal places for table output | `2` |

### How `cogload` Reads Markdown

`cogload` measures **Prose Blocks**: paragraphs and list items. It excludes headings, fenced code blocks, tables, and front matter from prose word and sentence counts. It still counts tables for Prose Comparison and diagrams for Diagrammable Prose Density.

Its Flesch-Kincaid Grade Level uses Markdown prose and the `cogload` Sentence and Word definitions. It can differ from `analyze -m flesch_kincaid_grade`, which measures raw text.

For definitions and formulas, see the [Cognitive Load Metrics Reference](cognitive-load-metrics-reference.md). For domain terms, see [`CONTEXT.md`](../CONTEXT.md). Detailed specifications:

- [`docs/plans/cognitive-load-metrics.md`](plans/cognitive-load-metrics.md)
- [`docs/plans/cognitive-load-new-metrics.md`](plans/cognitive-load-new-metrics.md)
- [`docs/plans/prose-comparison-density.md`](plans/prose-comparison-density.md)
- [`docs/plans/diagrammable-prose-density.md`](plans/diagrammable-prose-density.md)

### Reading the Output

This sample shows the default Document table for [`docs/example_bad/example_bad.md`](example_bad/example_bad.md). No Target Values are active, and long `BASIS` previews are trimmed:

```text
Document: 2090 words, 47 sentences

METRIC                                         VALUE  BASIS
Mean Sentence Length                           44.47  47 sentences
Flesch-Kincaid Grade Level                     26.25  2090 words, 47 sentences; 4109 syllables in 1979 prose words
Max Sentence Length                               85  line 53: Because each cloud team uses familiar managed brokers…
Paragraph Length                               52.25  40 blocks; longest 130 words, line 53: Option A keeps Azure Service Bus or Event…
MTLD                                          191.37  1979 eligible words
Nominalization Density                          2.25  47 of 2090 words; 12 exempt; top: portability (7), deployment (5), failure (4)…
Mean T-Unit Length                             38.40  35 T-units; 20 fragments left out
Clauses per T-Unit                              2.00  70 clauses in 35 T-units; densest 6 clauses, line 11…
Requirement / Action Density                    2.21  104 action units; densest 8 action units, line 53…
List-as-Prose / Enumeration Density            53.19  25 of 47 sentences (38 enumerations); densest 4 enumerations, line 83…
Entity / Layer Churn                     3.83 / 1.00  6 transitions; mean 3.83 distinct entities (max 10, line 5…)
Prose Comparison & Pseudo-Table Density         2.18  score 45.50 (18 markers, 6 slots, 25 spec tokens); 0 tables; worst block 6.00, line 79…
Diagrammable Prose Density                      1.82  CF: 9, ST: 0, EI: 18; 0 diagrams; 10 diagram-free sections; 14 unbound frames; worst block 9.00, line 11…
```

With no active Target Values, the Document table has three columns: `METRIC`, `VALUE`, and `BASIS`. With any active Target Value, all thirteen rows use these six columns:

| Column | Meaning |
| --- | --- |
| `METRIC` | Metric name. |
| `VALUE` | Measured value. Paragraph Length stays mean-only (its maximum stays in `BASIS`); measurable Entity / Layer Churn shows `<mean> / <rate>`. |
| `TARGET VALUE` | Configured value shown without rounding (compact float notation such as `20.0`, `1.666`, `1e-05`, `1e+21`; integers stay whole), or `-` when unset. Composite metrics show `<left> / <right>`. |
| `DIFF` | Unrounded measured value minus target, formatted with `--precision` (scientific notation at magnitudes ≥ `1e9`). Arithmetic on the rounded display is approximate. Unset or unmeasurable values show `-`. Integer counts remain integers. |
| `SOURCE` | `user preferences` or `project config`; composite sides may differ. |
| `BASIS` | Existing measurement details and hotspot previews. |

The Sections table stays compact. The JSON report also exposes Section, Prose Block, and Sentence comparisons where applicable. If a model is missing, its metrics show `unavailable` with a reason. Other metrics still run.

The following JSON excerpt is illustrative; omitted fields are not shown. `preferences.files` records discovered files in cascade order. Its target leaves include winning paths. Document target leaves include the source; other spans omit it. A missing measurement retains its target but omits `diff`.

```json
{
  "preferences": {
    "files": [{"source": "project", "path": "/repo/docs/cogload-preferences.toml"}],
    "targets": {
      "max_sentence_length": {"value": 28, "source": "project", "path": "/repo/docs/cogload-preferences.toml"},
      "paragraph_length": {"max": {"value": 90, "source": "project", "path": "/repo/docs/cogload-preferences.toml"}}
    }
  },
  "document": {
    "targets": {
      "max_sentence_length": {"target": 28, "diff": 57, "source": "project"},
      "paragraph_length": {"max": {"target": 90, "diff": 40, "source": "project"}}
    }
  },
  "blocks": [{
    "words": 130,
    "targets": {"paragraph_length": {"max": {"target": 90, "diff": 40}}},
    "sentences": [{"line": 53, "words": 85, "targets": {"max_sentence_length": {"target": 28, "diff": 57}}}]
  }]
}
```

`preferences.files` is `[]` and `preferences.targets` is `{}` when no files or targets exist, or when `cogload` ignores an invalid cascade after warning on stderr. Span `.targets` maps are omitted when no configured target applies. Target comparisons are diagnostic: exceeded values do not change a successful `cogload` exit from `0`.

## preferences init, set, unset, and list

Configure optional **Target Values** for Cognitive Load Metrics. The tool ships no built-in targets or pass/fail gates.

```bash
sesame-street-reader preferences init [--user | --dir <path> [--visible]]
sesame-street-reader preferences set [--user | --dir <path> [--visible]] <key=value>...
sesame-street-reader preferences unset [--user | --dir <path>] (<key>... | --all)
sesame-street-reader preferences list [path] [--user] [--json]
```

Writes default to **User Preferences**. Use `--dir` for a folder's **Project Config**; the folder must exist. `init` writes an empty starter and never overwrites an existing entry. `set` validates every pair before reading or creating directories. `unset` accepts leaf keys, composite parents, or `--all`; it never creates directories and is a no-op when absent.

`set` and `unset` refuse leaf symlinks and non-real managed directories (`.sesame-street-reader` or `<config dir>/sesame-street-reader`). They rewrite canonical TOML atomically without preserving comments, and reads cap files at 1 MiB. New User Preferences directories use `0700`; new Project Config directories use `0755` (subject to umask). Existing directory modes stay unchanged. Concurrent writes are single-user, last-writer-wins.

`list` defaults to the current folder. Pass a file or folder to resolve its cascade, or pass `--user` alone for User Preferences only. `--json` returns the same `files` and `targets` object as `cogload`. Human output shows each target's unrounded value, source, and path. `preferences` fails fast on invalid config or collisions. `cogload` warns once on stderr, drops all targets, records the span error, and still prints metrics.

### Discovery and precedence

```mermaid
flowchart TD
    Start["Lexical document folder"] --> Ceiling{"Filesystem root or<br/>Unix writable dir?"}
    Ceiling -->|Yes| Fallback["Keep starting folder only<br/>(if it passed check)"]
    Ceiling -->|No| Git{".git marker here?"}
    Git -->|Yes| RangeGit["Select start through<br/>.git root (inclusive)"]
    Git -->|No| Home{"Non-Git HOME?"}
    Home -->|Yes| RangeHome["Select folders strictly<br/>below HOME"]
    Home -->|No| Parent["Move to parent"] --> Ceiling
    RangeGit --> Inspect
    RangeHome --> Inspect
    Fallback --> Inspect["Inspect selected folders only<br/>(reject hidden+visible collision;<br/>skip User Preferences duplicate)"]
    User["User Preferences"] --> Merge["Merge lowest to highest:<br/>User -> outermost -> document folder"]
    Inspect --> Merge
```

The diagram shows boundary selection before config inspection. Discovery selects eligible folders first without calling config lookups on discarded ancestors. On Unix, group- or other-writable directories (`mode & 0o022 != 0`) and `/` act as excluded ceilings checked before `.git`. Inside Git, inspect the document folder through the nearest `.git` root, inclusive. Outside Git under `$HOME`, inspect only folders strictly below `$HOME`. Outside both, inspect only the starting folder if it passed the boundary check. Discovery uses lexical document paths without resolving their symlinks. Config reads follow symlinks to regular files; dangling symlinks fail.

User Preferences live at `<config dir>/sesame-street-reader/cogload-preferences.toml`. Resolve `<config dir>` in this order:

1. Use `XDG_CONFIG_HOME` when it is absolute.
2. Otherwise use `os.UserConfigDir()`, such as `$HOME/Library/Application Support` on macOS. On Windows, it is `%APPDATA%`.
3. If `os.UserConfigDir()` rejects a relative `XDG_CONFIG_HOME`, use `$HOME/.config` instead.

Project Config may be hidden (`<dir>/.sesame-street-reader/cogload-preferences.toml`) or visible (`<dir>/cogload-preferences.toml`). Both in one folder cause an error naming both paths. New Project Config is hidden unless `init` or `set` uses `--visible`. An existing visible file is used without that flag; `--visible` conflicts with an existing hidden file.

Each higher layer replaces only specified leaves. Empty files add no targets.

There is no per-leaf reset in TOML. Remove a leaf from its own file with `unset` to expose an inherited value.

The User Preferences file is not loaded twice if it also lies on the project walk. Write commands reject `--dir` at the User Preferences folder or at a non-Git `$HOME`; use `--user` instead.

### Target keys and span applicability

Keys are relative to `[targets]`. Float keys accept finite TOML floats or integers. Integer keys require TOML integers. TOML files accept standard numeric bases and underscores (such as `max_sentence_length = 0x1F` and `mtld = 5_0.0`), while `preferences set` accepts signed decimal integers and decimal float syntax with optional exponent only. `D`, `S`, `B`, and `T` mean Document, Section, Prose Block, and Sentence.

| Key | TOML type and bounds | `.targets` levels |
| --- | --- | --- |
| `mean_sentence_length` | Float, ≥ 0 | D, S |
| `flesch_kincaid_grade` | Float, any finite value | D, S |
| `max_sentence_length` | Integer, ≥ 0 | D, T |
| `paragraph_length.mean` | Float, ≥ 0 | D |
| `paragraph_length.max` | Integer, ≥ 0 | D, B |
| `mtld` | Float, ≥ 0 | D, S |
| `nominalization_density` | Float, 0–100 inclusive | D, B |
| `mean_t_unit_length` | Float, ≥ 0 | D, S |
| `clauses_per_t_unit` | Float, ≥ 0 | D, S |
| `requirement_action_density` | Float, ≥ 0 | D, S, B, T |
| `list_as_prose` | Float, 0–100 inclusive | D, S |
| `entity_layer_churn.mean_distinct_entities` | Float, ≥ 0 | D, S, B |
| `entity_layer_churn.transition_rate` | Float, 0–1 inclusive | D, S, B |
| `prose_comparison` | Float, ≥ 0 | D, S, B |
| `diagrammable_prose` | Float, ≥ 0 | D, S, B |

The placeholders below describe types, not usable TOML values. Supply only the leaves you want to configure.

```toml
[targets]
mean_sentence_length = <float>
flesch_kincaid_grade = <float>
max_sentence_length = <int>
mtld = <float>
nominalization_density = <float>
mean_t_unit_length = <float>
clauses_per_t_unit = <float>
requirement_action_density = <float>
list_as_prose = <float>
prose_comparison = <float>
diagrammable_prose = <float>

[targets.paragraph_length]
mean = <float>
max = <int>

[targets.entity_layer_churn]
mean_distinct_entities = <float>
transition_rate = <float>
```

Illustrative commands (the values are examples, not recommendations):

```bash
sesame-street-reader preferences init --user
sesame-street-reader preferences set --dir docs mean_sentence_length=18 paragraph_length.max=90
sesame-street-reader preferences unset --dir docs paragraph_length.max
sesame-street-reader preferences list --json docs
```

## vocabulary init and vocabulary list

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

Before writing, inspect the destination's effective Target Values and Vocabulary Sets. If the destination folder does not exist yet, use its nearest existing ancestor.

```bash
sesame-street-reader preferences list --json <dest-dir-or-existing-ancestor>
```

`vocabulary list` inspects the current working directory. Run it from the destination folder or its nearest existing ancestor:

```bash
sesame-street-reader vocabulary list --json
```

After writing or editing Markdown, run `sesame-street-reader cogload --json <file>` and follow the [`cognitive-load-writer` skill](../skills/cognitive-load-writer/SKILL.md). Refine the hotspots for clean, crisp, visually scannable prose suited to a visual reader with ADHD. Use short sentences and concise Prose Blocks; use tables for comparisons. Avoid packing several thoughts into one bullet.

## sidecar install

Installs the Python **Sidecar** and downloads its pinned models. The Homebrew formula runs it for you. So do the Windows **Install Script** and Scoop.

```bash
sesame-street-reader sidecar install
sesame-street-reader sidecar install --dir /opt/sesame
```

- It needs `uv` on your `PATH` and network access.
- It downloads several GB.
- It is safe to run again.
- It is the only command that downloads. `cogload` stays offline.

| Flag | Meaning | Default |
| --- | --- | --- |
| `--dir <dir>` | Folder to install into. The venv is `<dir>/sidecar/.venv`. | The packaged folder, else `<data dir>/sesame-street-reader` |

On Windows, it works differently:

| Item | Windows behavior |
| --- | --- |
| `uv` | Uses the bundled `uv\uv.exe` beside the executable first, then `uv` on `PATH`. |
| Default folder | `%LOCALAPPDATA%\sesame-street-reader`. Windows has no packaged folder. |
| Interpreter | `<dir>\sidecar\.venv\Scripts\python.exe` |
| `UV_MANAGED_PYTHON` | Always `1`. |
| `UV_CACHE_DIR` | `<dir>\uv-cache` when unset. |
| `SESAME_MODEL_CACHE` | `<dir>\models` when unset. |
| Smart App Control on | A failure adds a hint linking to [Smart App Control](../SETUP.md#smart-app-control). |

See the [Setup Guide](../SETUP.md) for paths and environment variables.

## analyze [file...]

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
| `0` | Success, including exceeded targets, unavailable models, `cogload` running with ignored invalid preferences (after warning on stderr), an existing `init` file, and an `unset` no-op. |
| `1` | Runtime or I/O error; strict `preferences` failure on invalid config, schema, size limit, symlink/non-directory guard, or hidden/visible collision; Vocabulary Set conflict; missing path or non-directory `--dir`. |
| `2` | Invalid usage or flags; unknown metric or preference key; invalid, duplicate, or out-of-bounds preference values; conflicting options. |
