# Metric Preferences, Folder Overrides, and Target-Aware Writing

This spec defines layered TOML **User Preferences**, folder-level **Project Config** overrides, `cogload` Target Value output, the `preferences` CLI, and `skills/cognitive-load-writer` integration.

Capitalized domain terms live in `CONTEXT.md`. Architectural rationale for the layered cascade and posture-neutral boundary lives in `docs/adr/0005-layered-toml-metric-preferences.md`.

## Scope and Invariants

These rules apply across all thirteen **Cognitive Load Reading and Writing Metrics** in `cogload`, the `preferences` CLI, and `skills/cognitive-load-writer`.

- **Zero built-in targets:** The tool ships zero default target numbers. Unconfigured runs keep the existing 3-column Document table unchanged.
- **Diagnostic exit `0` only:** Target comparisons never fail a run. `cogload` MUST exit `0` even when scores exceed configured **Target Values**.
- **TOML-only, leaf-level inheritance:** Both **User Preferences** and **Project Config** use strict TOML 1.0 parsing via `github.com/pelletier/go-toml/v2` (while **Vocabulary Sets** retain `github.com/BurntSushi/toml`). Ancestor folders cascade top-down and override one leaf key at a time.
- **Explicit source attribution:** Every resolved **Target Value** records its winning layer (`user` or `project`) and file path.
- **Agent-safe CLI:** Every `preferences` command is non-interactive and flag-driven so AI agents never hang.
- **Document quality gate:** Every Markdown doc written or updated for this effort MUST pass `sesame-street-reader cogload` and `cognitive-load-writer`.

### Out of Scope

| Excluded Area | Reason |
| --- | --- |
| Simple Readability Metrics (`analyze`) | Targets apply only to the 13 Cognitive Load Metrics in `cogload`. |
| CI pass/fail gating (`--check`, non-zero exit) | `cogload` stays diagnostic (exit `0`). External scripts can inspect `--json`. |
| Built-in target presets | Unconfigured runs MUST stay posture-neutral per `CONTEXT.md`. |
| JSON or YAML config files | Preferences use TOML alongside **Vocabulary Sets**. |
| Sections table Target/Diff columns | The 14-column human Sections table stays compact. Section comparisons live in `--json`. |

## File Locations, Discovery, and Cascade

All preference files use one filename: `cogload-preferences.toml`.

### File Paths and Placements

| Layer | File Path | Missing / Collision Rule |
| --- | --- | --- |
| **User Preferences** | `<config dir>/sesame-street-reader/cogload-preferences.toml` | Missing file is normal and loads zero targets. |
| **Project Config (hidden, CLI default)** | `<dir>/.sesame-street-reader/cogload-preferences.toml` | Allowed alone in `<dir>`. |
| **Project Config (visible, `--visible`)** | `<dir>/cogload-preferences.toml` | Allowed alone in `<dir>`. Both hidden and visible in the same `<dir>` fail `preferences` (exit `1`) and warn-and-ignore in `cogload`, naming both files. |

`<config dir>` uses the same XDG base-directory resolution as `vocabulary.UserDir()`:

| Priority | Condition | Resolved `<config dir>` |
| --- | --- | --- |
| 1 | `$XDG_CONFIG_HOME` is an absolute path | `$XDG_CONFIG_HOME` |
| 2 | `os.UserConfigDir()` succeeds | Platform config dir |
| 3 | `os.UserConfigDir()` rejects a relative `$XDG_CONFIG_HOME` | `$HOME/.config` |

### Top-Down Discovery and Walk Ceiling

Discovery starts at lexical `filepath.Abs(filepath.Dir(file))` without resolving symlinks on the document path (matching `vocabulary.RepoLayer`). Config reads follow symlinks to regular files (dangling symlinks fail), capped at 1 MiB.

```mermaid
flowchart TD
    Start["Start at lexical document directory"] --> Excluded{"Filesystem root or<br/>Unix group/other-writable dir?"}
    Excluded -->|Yes| Fallback["Select starting directory only<br/>(if it passed boundary check)"]
    Excluded -->|No| Git{"Contains .git<br/>file or directory?"}
    Git -->|Yes| GitRange["Select document dir through<br/>.git root (inclusive)"]
    Git -->|No| Home{"Matches non-Git $HOME?"}
    Home -->|Yes| HomeRange["Select directories strictly<br/>below $HOME"]
    Home -->|No| Parent["Move to parent directory"] --> Excluded
    GitRange --> Inspect
    HomeRange --> Inspect
    Fallback --> Inspect["Inspect selected directories only:<br/>reject hidden+visible collision;<br/>skip User Preferences duplicate"]
    User["User Preferences"] --> Merge["Merge lowest to highest:<br/>User Preferences -> outermost Project Config -> document folder"]
    Inspect --> Merge
```

Discovery selects its Project Config trust boundary before inspecting any Project Config files, enforcing five rules:

1. **Excluded ceilings (checked before `.git`):** Stop before `/` and, on Unix, before any group- or other-writable directory (`mode & 0o022 != 0`). Non-Unix platforms skip the Unix permission-bit check rather than claiming Windows ACL inspection.
2. **Inside a Git repo:** Inspect the document directory through the nearest `.git` root (file or directory, supporting worktrees), inclusive. Never walk above the `.git` root.
3. **Outside Git, under `$HOME`:** Inspect only directories strictly below `$HOME`. Never inspect `~/cogload-preferences.toml` or `~/.sesame-street-reader/cogload-preferences.toml`.
4. **Outside Git and outside `$HOME` (or blocked by an excluded ceiling):** Inspect only the starting directory, and only if it passed the boundary check. Never inspect discarded ancestors.
5. **No double-loading:** Never load `<config dir>/sesame-street-reader/cogload-preferences.toml` a second time as a **Project Config** if a doc lives under that folder.

### Merge Order, No-Reset Rule, and Provenance

- **Merge order:** Lowest to highest precedence: **User Preferences** → shallowest **Project Config** → … → document folder **Project Config**.
- **Leaf-level overrides:** Unspecified leaf keys inherit from lower layers.
- **No reset or unset syntax:** Neither `mode = "override"` nor TOML per-metric unset exists. Subfolders only add or replace targets.
- **Empty files:** An empty or all-commented `cogload-preferences.toml` is valid and adds zero overrides.
- **Strict `preferences` vs. best-effort `cogload`:** Any unreadable, oversized (> 1 MiB), colliding, or invalid file fails `preferences` with exit `1` and names the file(s). In `cogload`, any `LoadForPath` error discards the entire preferences payload and warns once on stderr (`warning: ignoring metric preferences: ...`). `cogload` records the error on `cogload.analyze` and exits `0` when measurement succeeds.
- **Provenance:** Each resolved **Target Value** tracks its source layer (`"user"` or `"project"`) and winning file path.

## TOML Schema, Validation, and Diff Math

All targets live under an optional `[targets]` table. Keys use strict lowercase `snake_case` matching `cogload --json` Document fields.

### Canonical 15 Leaf Keys

Eleven metrics map 1:1 under `[targets]`. Two composite metrics (`paragraph_length` and `entity_layer_churn`) expose two independent leaf keys each.

| # | Metric | TOML Leaf Key (under `[targets]`) | TOML Type | Valid Domain | Document JSON Field |
| --- | --- | --- | --- | --- | --- |
| 1 | Mean Sentence Length | `mean_sentence_length` | `float64` | `>= 0` | `document.mean_sentence_length` |
| 2 | Flesch-Kincaid Grade Level | `flesch_kincaid_grade` | `float64` | Any finite float (unclamped) | `document.flesch_kincaid_grade` |
| 3 | Max Sentence Length | `max_sentence_length` | Strict TOML int | `>= 0` | `document.max_sentence_length.words` |
| 4 | Paragraph Length (mean) | `paragraph_length.mean` | `float64` | `>= 0` | `document.paragraph_length.mean` |
| 5 | Paragraph Length (max) | `paragraph_length.max` | Strict TOML int | `>= 0` | `document.paragraph_length.max.words` |
| 6 | MTLD | `mtld` | `float64` | `>= 0` (single scalar) | `document.mtld.value` |
| 7 | Nominalization Density | `nominalization_density` | `float64` | `[0, 100]` | `document.nominalization_density.value` |
| 8 | Mean T-Unit Length | `mean_t_unit_length` | `float64` | `>= 0` | `document.mean_t_unit_length.value` |
| 9 | Clauses per T-Unit | `clauses_per_t_unit` | `float64` | `>= 0` | `document.clauses_per_t_unit.value` |
| 10 | Requirement / Action Density | `requirement_action_density` | `float64` | `>= 0` | `document.requirement_action_density.value` |
| 11 | List-as-Prose / Enumeration Density | `list_as_prose` | `float64` | `[0, 100]` | `document.list_as_prose.value` |
| 12 | Entity / Layer Churn (mean entities) | `entity_layer_churn.mean_distinct_entities` | `float64` | `>= 0` | `document.entity_layer_churn.mean_distinct_entities` |
| 13 | Entity / Layer Churn (transition rate) | `entity_layer_churn.transition_rate` | `float64` | `[0, 1]` | `document.entity_layer_churn.transition_rate` |
| 14 | Prose Comparison & Pseudo-Table Density | `prose_comparison` | `float64` | `>= 0` | `document.prose_comparison.value` |
| 15 | Diagrammable Prose Density | `diagrammable_prose` | `float64` | `>= 0` | `document.diagrammable_prose.value` |

### Composite Keys and Strict TOML Parsing

- **Equivalent forms:** `[targets.paragraph_length]` sub-tables and `paragraph_length.mean = ...` dotted keys are identical. Each leaf inherits and tracks provenance on its own.
- **Empty tables allowed:** An empty file, empty `[targets]`, or empty composite sub-table is valid and sets zero targets.
- **Strict TOML 1.0 decoding:** Use `github.com/pelletier/go-toml/v2` to reject extensions of closed inline tables and dotted/header table conflicts. Accept one optional leading UTF-8 BOM, reject invalid UTF-8, and walk decoded `map[string]any` keys in sorted order to enforce exact lowercase `snake_case`. Cap reads at 1 MiB (`1048576` bytes) via one bounded descriptor open (`O_NONBLOCK` on Unix).
- **Strict integer keys:** Verify `max_sentence_length` and `paragraph_length.max` decode as raw TOML `int64`. Reject floats such as `28.0` or `28.5`.
- **Float keys:** The other 13 keys accept TOML `int64` or finite `float64` within valid bounds.
- **File vs. CLI numeric syntax:** TOML files accept standard bases and digit separators (such as `max_sentence_length = 0x1F` and `mtld = 5_0.0`), while `preferences set` accepts signed decimal integers and decimal float syntax with optional exponent only.
- **Rejected values:** Reject `NaN`, `±Inf`, non-numeric values, out-of-bounds numbers, literal dotted leaf keys (`"paragraph_length.mean"`), or scalars assigned to composite parents (such as `paragraph_length = 60`).

### Diff Formula, Formatting, and Unmeasurable States

Every leaf key uses `Diff = Measured - Target` on unrounded values (`float64` for float keys, `int` for integer keys). `--precision` controls measured floats and float diffs, not target strings; arithmetic on the rounded display is approximate. This includes single-scalar `mtld`: negative diffs mean tighter repetition, and positive diffs mean higher synonym variety.

| Metric or Span State | Table Formatting (`TARGET VALUE` / `DIFF`) | `--json` Format |
| --- | --- | --- |
| **Float metric (measured)** | Format `TARGET VALUE` without rounding (`strconv.FormatFloat(v, 'g', -1, 64)`, appending `.0` if neither `.` nor `e` appears, normalizing `-0`). Format `DIFF` with `--precision` (`f` for `abs(diff) < 1e9`, `e` for `abs(diff) >= 1e9`). Prefix non-zero diffs with `+` or `-` (`+15.75`, `-1.00e+21`). Normalize `-0.00` / `+0.00` to unsigned `0.00` (`0` at `--precision 0`). | Full-precision float `diff`. Normalize IEEE `-0.0` to `0`. |
| **Integer count metric (measured)** | Always whole integers (`28`, `+14`, `-3`, `0`), ignoring `--precision`. | JSON integer `target` and `diff`. |
| **Unmeasurable** (`unavailable`, `n/a`, `too_short`, `undefined`) | Keep `TARGET VALUE` and `SOURCE`. Render `-` for `DIFF`. Never coerce missing values to `0`. | Keep `"target"`. Omit `"diff"`. |
| **Partially measured composite** | Compute `DIFF` for the measured side only. Show `-` on the unmeasurable side (for example `+0.83 / -`). | Emit `"diff"` on the measured leaf only. |
| **Numeric-zero span** (such as 0-sentence `mean_sentence_length: 0`) | Follow existing measurability rules and compute `0 - Target`. | Emit `"diff": 0 - target`. |

## `cogload` Output Contract

Interactive HTML prototype: branch `prototype/ssr-m3l-3` (`9632c8a`, `scripts/prototype_ssr_m3l_3_cogload_output.html`).

### Document Summary Table

The Document table switches layout when at least one leaf target is active. The 14-column human Sections table never adds Target or Diff columns.

- **Zero effective targets (including empty or commented files):** Keep the existing 3-column table (`METRIC`, `VALUE`, `BASIS`). Paragraph Length `VALUE` stays mean-only (`52.25`).
- **One or more active leaf targets:** Render 6 aligned columns across all 13 rows (two-space separator):

| # | Column | Alignment | Content Rule |
| --- | --- | --- | --- |
| 1 | `METRIC` | Left | Existing 13 metric display names. |
| 2 | `VALUE` | Right | Existing value unchanged (Paragraph Length stays mean-only; its maximum remains in `BASIS`; Entity / Layer Churn shows `<mean> / <rate>`). |
| 3 | `TARGET VALUE` | Right | Single value, `<left> / <right>` on composites (using `-` for an unset side), or `-` when unset. |
| 4 | `DIFF` | Right | Signed diff, `<left> / <right>` on composites, or `-` when unset/unmeasurable. Collapse `- / -` to `-`. |
| 5 | `SOURCE` | Left | `user preferences`, `project config`, `<left> / <right>` only when composite halves differ, or `-` when unset. |
| 6 | `BASIS` | Left (unpadded) | Existing basis details unchanged. |

#### Reference 6-Column Document Table Mockup

Measured on `docs/example_bad/example_bad.md` with mixed layers, unset `mtld`, and unavailable GLiNER:

```text
Document: 2090 words, 47 sentences

METRIC                                         VALUE  TARGET VALUE           DIFF  SOURCE                             BASIS
Mean Sentence Length                           44.47          18.0         +26.47  project config                     47 sentences
Flesch-Kincaid Grade Level                     26.25          12.0         +14.25  user preferences                   2090 words, 47 sentences; 4109 syllables in 1979 prose words
Max Sentence Length                               85            28            +57  project config                     line 53: Because each cloud team uses familiar managed brokers…
Paragraph Length                               52.25     65.0 / 90   -12.75 / +40  user preferences / project config  40 blocks; longest 130 words, line 53: Option A keeps Azure Service Bus or Event…
MTLD                                          191.37             -              -  -                                  1979 eligible words
Nominalization Density                          2.25           3.0          -0.75  user preferences                   47 of 2090 words; 12 exempt; top: portability (7), deployment (5), failure (4), persistence (3), reliability (3); densest block line 46 (15.00)
Mean T-Unit Length                             38.40          18.0         +20.40  user preferences                   35 T-units; 20 fragments left out
Clauses per T-Unit                              2.00           1.6          +0.40  user preferences                   70 clauses in 35 T-units; densest 6 clauses, line 11: Because some C# services write to SQL Server…
Requirement / Action Density                    2.21           1.5          +0.71  user preferences                   104 action units; densest 8 action units, line 53: Because each cloud team uses familiar managed brokers…
List-as-Prose / Enumeration Density            53.19          10.0         +43.19  project config                     25 of 47 sentences (38 enumerations); densest 4 enumerations (max 4 items), line 83: Infrastructure, Observability & Walking Skeleton Rollout: Provision the Kafka-compatible…
Entity / Layer Churn                     3.83 / 1.00    3.0 / 0.35  +0.83 / +0.65  user preferences / project config  6 transitions; mean 3.83 distinct entities (max 10, line 5: Our C# microservices currently emit domain mutations and…); most transitions 1 (rate 1.00), line 5: Our C# microservices currently emit domain mutations and…
Prose Comparison & Pseudo-Table Density         2.18           1.0          +1.18  user preferences                   score 45.50 (18 markers, 6 slots, 25 spec tokens); 0 tables; worst block 6.00, line 79: C# Domain & Transactional Outbox Layer: Each C# service…
Diagrammable Prose Density               unavailable           0.5              -  project config                     GLiNER model weights missing from local cache
```

### Multi-Level `--json` Contract

Existing JSON fields keep their current names and types. Three additive changes support provenance and span diffs:

1. **Top-level `"preferences"` (always emitted):**
   - `preferences.files`: Non-null array (`[]` when none exist) of discovered files in cascade order, including valid empty files. Entry: `{"source": "user" | "project", "path": "<path>"}`.
   - `preferences.targets`: Non-null nested object (`{}` when empty) omitting unset keys and empty sub-objects. Leaf: `{"value": <number>, "source": "user" | "project", "path": "<winning path>"}`.
2. **Sentence word count:** Add `"words": int` (`len(sentence.Words)`) to every `blocks[].sentences[]` item.
3. **Sibling `.targets` maps (`omitempty`):**
   - `document.targets` leaves include `"source"`: `{"target": <number>, "diff"?: <number>, "source": "user" | "project"}`.
   - `sections[i].targets`, `blocks[i].targets`, and `blocks[i].sentences[j].targets` stay lean: `{"target": <number>, "diff"?: <number>}`.
   - Omit `.targets` (and empty composite sub-objects) when zero configured targets apply to that span.

#### Multi-Level `.targets` Applicability Matrix

| # | Leaf Target Key | `document.targets` (15) | `sections[i].targets` (11) | `blocks[i].targets` (7) | `sentences[j].targets` (2) |
| --- | --- | --- | --- | --- | --- |
| 1 | `mean_sentence_length` | `doc.mean_sentence_length` | `sec.mean_sentence_length` | — | — |
| 2 | `flesch_kincaid_grade` | `doc.flesch_kincaid_grade` (omit `diff` on `n/a`) | `sec.flesch_kincaid_grade` (omit `diff` on `n/a`) | — | — |
| 3 | `max_sentence_length` | `doc.max_sentence_length.words` (`int`) | — | — | `sent.words` (`int`) |
| 4 | `paragraph_length.mean` | `doc.paragraph_length.mean` | — | — | — |
| 5 | `paragraph_length.max` | `doc.paragraph_length.max.words` (`int`) | — | `blk.words` (`int`) | — |
| 6 | `mtld` | `doc.mtld.value` (`status == "ok"`) | `sec.mtld.value` (`status == "ok"`) | — | — |
| 7 | `nominalization_density` | `doc.nominalization_density.value` | — | `blk.nominalization_density.value` (`status == "ok"`) | — |
| 8 | `mean_t_unit_length` | `doc.mean_t_unit_length.value` (`status == "ok"`) | `sec.mean_t_unit_length.value` (`status == "ok"`) | — | — |
| 9 | `clauses_per_t_unit` | `doc.clauses_per_t_unit.value` (`status == "ok"`) | `sec.clauses_per_t_unit.value` (`status == "ok"`) | — | — |
| 10 | `requirement_action_density` | `doc.requirement_action_density.value` (`status == "ok"`) | `sec.requirement_action_density.value` (`status == "ok"`) | `blk.requirement_action_density.mean` (`status == "ok"`) | `float64(*sent.action_units)` (omit `diff` if `spacy` unavailable) |
| 11 | `list_as_prose` | `doc.list_as_prose.value` (`status == "ok"`) | `sec.list_as_prose.value` (`status == "ok"`) | — (counts only, no `%`) | — |
| 12 | `entity_layer_churn.mean_distinct_entities` | `doc.entity_layer_churn.mean_distinct_entities` (`status == "ok"`) | `sec.entity_layer_churn.mean_distinct_entities` (`status == "ok"`) | `float64(*blk.entity_layer_churn.distinct_entities)` (`status == "ok"`) | — |
| 13 | `entity_layer_churn.transition_rate` | `doc.entity_layer_churn.transition_rate` (`transition_status == "ok"`) | `sec.entity_layer_churn.transition_rate` (`transition_status == "ok"`) | `blk.entity_layer_churn.transition_rate` (`transition_status == "ok"`) | — |
| 14 | `prose_comparison` | `doc.prose_comparison.value` | `sec.prose_comparison.value` | `blk.prose_comparison.value` | — |
| 15 | `diagrammable_prose` | `doc.diagrammable_prose.value` (`status == "ok"`) | `sec.diagrammable_prose.value` (`status == "ok"`) | `blk.diagrammable_prose.value` (`status == "ok"`) | — |

#### Illustrative `--json` Excerpt

```json
{
  "preferences": {
    "files": [
      { "source": "user", "path": "/Users/alice/.config/sesame-street-reader/cogload-preferences.toml" },
      { "source": "project", "path": "/repo/docs/cogload-preferences.toml" }
    ],
    "targets": {
      "mean_sentence_length": { "value": 18, "source": "project", "path": "/repo/docs/cogload-preferences.toml" },
      "paragraph_length": {
        "mean": { "value": 65, "source": "user", "path": "/Users/alice/.config/sesame-street-reader/cogload-preferences.toml" },
        "max": { "value": 90, "source": "project", "path": "/repo/docs/cogload-preferences.toml" }
      }
    }
  },
  "document": {
    "targets": {
      "mean_sentence_length": { "target": 18, "diff": 26.46808510638298, "source": "project" },
      "paragraph_length": {
        "mean": { "target": 65, "diff": -12.75, "source": "user" },
        "max": { "target": 90, "diff": 40, "source": "project" }
      }
    }
  },
  "blocks": [
    {
      "words": 130,
      "targets": { "paragraph_length": { "max": { "target": 90, "diff": 40 } } },
      "sentences": [
        { "line": 53, "words": 85, "targets": { "max_sentence_length": { "target": 28, "diff": 57 } } }
      ]
    }
  ]
}
```

## CLI Specification: `preferences`

Mirroring `vocabulary`, one noun group (`sesame-street-reader preferences`) provides four subcommands with zero top-level aliases. Each subcommand runs inside an OpenTelemetry span (`preferences.init`, `preferences.set`, `preferences.unset`, `preferences.list`).

```bash
sesame-street-reader preferences init [--user | --dir <path> [--visible]]
sesame-street-reader preferences set [--user | --dir <path> [--visible]] <key=value>...
sesame-street-reader preferences unset [--user | --dir <path>] (<key>... | --all)
sesame-street-reader preferences list [path] [--user] [--json]
```

### Target Scope, Placement, and `--dir` Reachability Guard

Write commands (`init`, `set`, `unset`) default to **User Preferences**. Explicit `--user` is accepted for script clarity. Passing `--dir <path>` targets an existing folder's **Project Config** (missing or non-directory paths fail with exit `1`).

| Existing Files in `--dir` | Default (no `--visible`) | With `--visible` |
| --- | --- | --- |
| **Neither exists** | `init` / `set` create `.sesame-street-reader/cogload-preferences.toml`. `unset` is a no-op. | `init` / `set` create `cogload-preferences.toml`. |
| **Hidden exists only** | `set` / `unset` edit hidden file. `init` keeps it (stderr, exit `0`). | `init` / `set` fail fast (exit `1`) naming the hidden file. |
| **Visible exists only** | `set` / `unset` edit visible file. `init` keeps it (stderr, exit `0`). | `set` edits visible file. `init` keeps it (stderr, exit `0`). |
| **Both exist** | Fail fast (exit `1`) naming both files. | Fail fast (exit `1`) naming both files. |

**`--dir` reachability guard (exit `2`):** `init`, `set`, and `unset` reject `--dir` (guiding the caller to `--user`) when lexical `filepath.Abs(--dir)` resolves to:

- `$HOME` itself, unless `$HOME` contains `.git`.
- `<config dir>/sesame-street-reader` (the **User Preferences** folder itself).
- Other existing folders (such as a non-Git `~/work` holding nested repos) remain valid.

### Subcommand Behavior

| Subcommand | Core Behavior | Stdout / Stderr Contract |
| --- | --- | --- |
| `preferences init` | Creates a valid empty starter TOML via `O_EXCL` (never overwrites files, symlinks, or non-regular entries). Verifies managed parent dir is real, creates new User Preferences dirs at `0700` and Project Config dirs at `0755` (subject to umask), and never chmods existing dirs. Header explains cascade, zero built-in targets, and comment loss on `set`/`unset`. | Created: `wrote <path>` (stdout, exit `0`). Exists: `kept <path>: ...` (stderr, exit `0`). |
| `preferences set` | Validates all positional `<key=value>` pairs upfront (all-or-nothing) across the 15 leaf keys, signed decimal/exponent syntax, bounds, and duplicates. Rejects leaf symlinks and non-real managed parent dirs, reads the existing target via one bounded no-follow descriptor open (`<= 1 MiB`), creates missing parent dirs (`0700` user / `0755` project) only after validation succeeds, and writes canonical TOML atomically (temp file + rename) using `FormatFloatTarget` / `FormatIntTarget`. Comments are not preserved. | `updated <path>` (stdout, exit `0`). No `--json` flag. |
| `preferences unset` | Accepts any of the 15 leaf keys, composite parents (`paragraph_length`, `entity_layer_churn`), or `--all` (mutually exclusive with keys). Rejects leaf symlinks and non-real managed parent dirs, never creates directories, and keeps the file as valid empty TOML when removing the last target. | Changed: `updated <path>` (stdout, exit `0`). Missing file or unset keys: idempotent no-op `unchanged ...` (stdout, exit `0`). |
| `preferences list` | Defaults `[path]` to `.` (max 1 arg; `--user` + `[path]` exits `2`). `--user` inspects User Preferences only. Otherwise `os.Stat` checks `[path]` exists (exit `1` if missing) and runs bounded discovery identically to `cogload`. Fails fast on invalid cascade. | Table columns: `METRIC` (`snake_case` leaf), `TARGET VALUE` (unrounded `FormatFloatTarget`/`FormatIntTarget`), `SOURCE` (`user preferences` / `project config`), `PATH`. Empty: `No targets configured.` (listing empty discovered files if any). `--json` emits exact `cogload --json` `preferences` object (`{"files", "targets"}`). |

**Concurrency, symlinks, and telemetry:** `preferences` is a single-user local CLI with last-writer-wins concurrency (no cross-process advisory locking). Managed parent directories (`.sesame-street-reader` and `<config dir>/sesame-street-reader`) must be real directories when present, while explicit `--dir` and platform/XDG base aliases remain allowed. Leaf symlinks are refused on `set`/`unset`. All four `preferences.*` spans record returned errors via `RecordError` + `SetStatus(codes.Error, ...)`.

### Exit-Code Contract


| Exit Code | Meaning | Trigger Conditions |
| --- | --- | --- |
| `0` | Success | Normal `cogload` run (including exceeded targets, unavailable models, or ignored invalid preferences after warning on stderr); `init` keeping an existing file; `unset` no-op; `list` with zero active targets. |
| `1` | Runtime, I/O, or strict `preferences` config error | Malformed, schema-invalid, or oversized (> 1 MiB) `cogload-preferences.toml` in `preferences`; same-folder hidden + visible collision in `preferences`; `--visible` when hidden file exists; leaf or managed-parent symlink/non-dir rejection on write; missing/non-directory `--dir`; missing `list <path>`; filesystem errors. |
| `2` | Usage or input error (`usageError`) | Unknown or conflicting flags (`--user` + `--dir`, `--visible` without `--dir`, `unset --all` + keys, `list --user` + `[path]`, `--dir ""`); `--dir` at non-Git `$HOME` or User Preferences dir; bad arg count; malformed `key=value`; duplicate keys; unknown/wrong-case key; composite parent on `set`; non-numeric/base/underscore/`NaN`/`Inf` value on `set`; float on integer key (`28.0`); out-of-bounds value. |

## `skills/cognitive-load-writer` Integration

Keep `SKILL.md` lean with step-level rules. Store detailed tables and edge cases in `references/targets-and-preferences.md`.

### Step 1: Precedence (Live Intent vs. Configured Targets)

| User Prompt Signal | Behavior |
| --- | --- |
| **Explicit live posture or persona** (for example *"make this ultra-scannable"* or *"turn this into a CPTO brief"*) | Honor the live prompt right away without pausing to confirm. Keep configured targets visible in Step 4 and add a one-line override note. |
| **Silent on posture** (for example *"clean this up"*) with active targets | Adopt configured **Target Values** as the posture goal. Ask one clarifying question only if Mode 2 vs. Mode 3 is unclear. |
| **Silent on posture** with zero active targets | Follow existing posture-clarification rules unchanged. |

### Step 2: Destination-Aware Discovery and Config Errors

| Workflow Mode | Target Discovery Source |
| --- | --- |
| **Modes 1 & 2** (Diagnose / in-place Fact-preserving rewrite) | Read `preferences: {files, targets}` directly from `cogload --json <file>`. Skip redundant `preferences list --json`. |
| **Modes 3 & 4** (Persona adaptation to new folder / Draft from scratch) | Run `preferences list --json <dest-dir-or-existing-ancestor>` (defaulting to `.`) so Draft 1 matches the destination cascade. |

- **Scratch-file rule:** Measuring a file in `/tmp` skips repo **Project Config**. Measure a temporary file inside the target folder (deleting it afterward), or compare scores against `preferences list --json <dest-dir>`.
- **Invalid config handling:** When `preferences list --json` exits `1` or `cogload --json` warns on stderr (`warning: ignoring metric preferences:`) about bad TOML or a folder collision, quote the CLI message and file paths verbatim. Leave broken files untouched until the user asks to fix them, and never invent targets or diffs from an empty `preferences` payload.

### Step 3: Hotspot Priority and Positive-Framed Guardrails

- **Document first, then span spikes:** Rank metrics with `document.targets.<key>.diff > 0` across the 14 lower-is-lighter keys. Drill down into `sections[].targets`, `blocks[].targets`, and `blocks[].sentences[].targets`. Fix clear local span spikes even when the Document average already passes.
- **Asymmetric `mtld`:** Treat `diff > 0` (excess synonym drift) as a primary hotspot to consolidate onto **Canonical Preferred Terms**. Treat `diff < 0` as informational only; keep terms consistent unless prose reads artificially repetitive.
- **Partial targets:** Steer targeted metrics toward their **Target Values** while guarding untargeted metrics with active **Reading Load Posture** levers.
- **Unavailable / unmeasurable targets:** Show `Target Value`, `-` for `Diff`, `Source`, and the verbatim status. Apply qualitative advice and state plainly that quantitative attainment could not be verified.

Enforce five positive-framed anti-gaming guardrails:

1. Keep every technical requirement, invariant, constraint, and edge case intact in Mode 2.
2. Earn every Markdown table via the 3×3 rule and every diagram via compounding non-linear structure. Report `raw_score`, attenuated `score`, `diagrams`, and validation status.
3. Keep prose cohesive with one clear obligation per sentence or bullet ending in a period.
4. Keep every **Immutable Term** verbatim and reuse each **Canonical Preferred Term** consistently.
5. Stop after 2–3 passes even when targets remain unmet. Report each remaining signed `Diff` with its clarity or fidelity trade-off.

### Step 4: Reporting Tables and Mutation Boundary

| Active Targets & Mode | Step 4 Report Table |
| --- | --- |
| **Zero active targets (all modes)** | Existing posture-neutral table unchanged. |
| **Active targets — Modes 2 & 3** | 6 columns: `Metric \| Before \| After \| Target Value \| After Diff \| Source`. |
| **Active targets — Modes 1 & 4** | 5 columns: `Metric \| Value \| Target Value \| Diff \| Source`. |

- **Formatting parity:** Match `cogload` output conventions verbatim: unrounded float targets, Paragraph Length mean-only `Value`, paired Entity / Layer Churn `Value`, `-` for unset or unmeasurable cells, `user preferences` or `project config` for `Source`, and `<left> / <right>` on composite targets/diffs (splitting `Source` only when composite halves differ). Include verbatim `unavailable` or `too short` statuses, plus a one-line note whenever a live prompt overrode configured targets.

Preference file mutations follow a strict boundary:

| Situation | Skill Action |
| --- | --- |
| **Standard writing workflow** | Keep `cogload-preferences.toml` read-only. Never edit config files unless asked. |
| **Repeated target clash** | Optionally suggest an exact `preferences set` command in Step 4. |
| **Direct setup request** | Run `preferences init`, `set`, `unset`, or `list` directly. Confirm `--user` vs. `--dir` if unclear. |
| **Plain-language setup request** | State that zero built-in defaults exist. Propose candidate keys and numbers (optionally from a sample doc), confirm numbers and scope, then run `preferences set`. |

### Skill File Architecture (`skills/cognitive-load-writer/`)

| File | Update Scope |
| --- | --- |
| `SKILL.md` | Add Target Value / `cogload-preferences.toml` / `preferences` triggers to frontmatter; add concise step-level rules in Steps 1–4; link `references/targets-and-preferences.md` in `## Reference Files`. |
| `references/targets-and-preferences.md` | New single source of truth for precedence, destination discovery, `/tmp` caveat, 15-key `.targets` paths, asymmetric `mtld`, 5 guardrails, 5/6-column Step 4 templates, and conversational setup. |
| `references/glossary.md` | Sync **User Preferences**, **Project Config**, **Target Value**, and updated **Reading Load Posture** from `CONTEXT.md`. |
| `references/reader-profiles.md` | Link **Reading Load Posture** to optional **Target Values**. |
| `references/diagram-rewrites.md` | Link `diagrammable_prose` target diffs to the `0.5` structural-justification rule. |
| `evals/evals.json` | Add 4 evals: target-guided rewrite, live-prompt override of Project Config, 2–3 pass unmet-target honesty, and plain-language confirmed `preferences set`. |

## Documentation and Reference Updates

Keep the repo root free of any committed `cogload-preferences.toml`. A fresh checkout running `sesame-street-reader cogload README.md` continues to demonstrate the posture-neutral 3-column default.

| Document | Planned Updates |
| --- | --- |
| `docs/cognitive-load-metrics-reference.md` | Keep purely definitional. Update line 14 to note zero active built-in targets and zero pass/fail gates, linking to `docs/usage.md` for optional targets. |
| `README.md` | Keep the 3-column `example_bad.md` hero unchanged. Add one bullet to `## Why use it?` for optional targets. Sync nav link text to *Command, Preferences & Vocabulary Reference* and mention `preferences` in usage sections. *Amended 2026-12-03:* The README now leads with the before/after sample. The 3-column default sample moved to `## Quick start`, and the full table lives in `docs/usage.md`. |
| `docs/usage.md` | Retitle to `# Command, Preferences & Vocabulary Reference` (keep filename and `#agent-documentation-workflow` anchor). Order sections: `cogload` → `preferences` → `vocabulary` → `Agent Documentation Workflow` → `analyze` → `Exit Codes`. Add compact Mermaid cascade diagram, 15-row key/bounds/`.targets` table, `<float>`/`<int>` TOML snippet, labeled illustrative `preferences set` example, concise 6-column rules (no wide ASCII block), trimmed JSON excerpt, updated exit codes, and lean post-write + upfront `preferences list --json` agent workflow with the visual/ADHD-friendly dogfooding bar. |
| `SETUP.md` | Update `XDG_CONFIG_HOME` to cover both user Vocabulary Sets and User Preferences. Sync exit-code summary and nav link text. Leave historical `docs/documentation-quality.md` untouched. |
| `AGENTS.md` | Working Agreement dogfooding bar and Context & Specs links already updated. Update Package Map (`cmd/` + `internal/preferences/`) when Go code lands. |

## Implementation Plan, Package Layout, and Verification

### Go Package Layout

Add `internal/preferences/` mirroring `internal/vocabulary/`. This keeps discovery, validation, atomic writes, and diff math separate from Cobra CLI formatting.

| Package / File | Responsibility |
| --- | --- |
| `internal/preferences/schema.go` | Canonical 15 leaf-key metadata, composite parent map, domain bounds, deterministic ordering. |
| `internal/preferences/parse.go`, `read.go`, `read_*.go` | Strict `pelletier/go-toml/v2` decoder, bounded 1 MiB descriptor reader (`O_NONBLOCK` / `O_NOFOLLOW` on Unix), UTF-8 BOM handling, and `int64` vs. `float64` validation. |
| `internal/preferences/layers.go`, `boundary_*.go` | Shared/matching `<config dir>` resolution (with `vocabulary.UserDir()`), boundary-first discovery (Git/`$HOME`/local fallback, `/` and Unix writable-dir exclusion), hidden/visible collision check, double-load guard, top-down cascade with provenance. |
| `internal/preferences/write.go` | `O_EXCL` template writer (`init`), atomic temp-file + rename canonical writer (`set`/`unset`), `--dir` reachability guard, managed-dir and leaf-symlink rejection, `0700`/`0755` dir creation. |
| `internal/preferences/diff.go` | Unrounded `Measured - Target` math, `-0.0` normalization, compact unrounded `FormatFloatTarget`, `--precision` `FormatFloatDiff` (with scientific notation at `>= 1e9`), composite collapse rules. |
| `cmd/preferences.go` | Cobra `preferences` command group (`init`, `set`, `unset`, `list`), OTel spans (`preferences.*`) with error recording, exit codes. |
| `cmd/cogload.go` | Best-effort preference loading (stderr warning + span error recording + empty fallback), paired 3/6-column Document table, top-level `preferences` JSON block, `sentences[].words`, and multi-level `.targets` maps. |

### Recommended PR Slice Breakdown

Implement in four vertical slices to keep PRs focused and reviewable:

| Slice | Scope | Primary Verification |
| --- | --- | --- |
| **1. Core package** | `internal/preferences/` schema, parser, cascade loader, atomic writer, diff helpers, unit tests | `go test -cover ./internal/preferences` + `mise run gremlins ./internal/preferences` |
| **2. Preferences CLI** | `cmd/preferences.go` (`init`, `set`, `unset`, `list`), OTel spans (`preferences.*`), exit-code tests | `go test -cover ./cmd` |
| **3. `cogload` output & BDD** | `cmd/cogload.go` 3/6-column table, `preferences` + `.targets` + `sentences[].words` JSON, Godog features | `mise run ci` + `mise run bdd` |
| **4. Skill & docs** | `skills/cognitive-load-writer` + evals, `docs/usage.md`, `docs/cognitive-load-metrics-reference.md`, `README.md`, `SETUP.md`, `AGENTS.md` Package Map | `sesame-street-reader cogload` + `cognitive-load-writer` on every updated doc |

### Verification Gates

- Run `mise run ci` for formatting, linting, unit tests, coverage, vulnerability checks, and default mutation testing.
- Run `mise run gremlins ./internal/preferences` (`>= 80%` mutation efficacy).
- Run `mise run bdd` to cover:
  - Posture neutrality on unconfigured runs.
  - Top-down folder cascade and hidden/visible collisions.
  - Strict TOML validation and `preferences` CLI subcommands.
  - 6-column Document tables and multi-level `--json` output.
- Run `sesame-street-reader cogload` and `cognitive-load-writer` on every authored or edited Markdown file.

### Cross-Map Handoff Note

Conversational plain-language preference setup inside `skills/cognitive-load-writer` is fully specified above. Whether non-engineer Codex Desktop onboarding prompts invoke that skill flow belongs to **Decide Codex Desktop bootstrap flow and zero-APM skill deployment** (`ssr-6qm.5`). That question does not block implementing this spec.
