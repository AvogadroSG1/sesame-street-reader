# sesame-street-reader

`sesame-street-reader` is a Go CLI for English text analysis with two metric families: **Simple Readability Metrics** (`analyze`, with exact Python `textstat` 0.7.13 parity) and **Cognitive Load Metrics** (`cogload`, thirteen Markdown-focused measures of reading and writing load).

## Prerequisites & Getting Started

- **With [`mise`](https://mise.jdx.dev/) (recommended):** `mise` installs Go `1.26.11`, `golangci-lint`, `govulncheck`, `lefthook`, and `uv`.
- **Without `mise`:** Go `1.26.11`, plus `uv` and Python `>=3.11,<3.14` if you want the optional syntax Sidecar.

```bash
mise run setup      # installs tools, Go modules, the repo-local Python Sidecar, and offline-pinned GLiNER (~2.3 GB)
mise run install    # builds and installs sesame-street-reader (~/.local/bin), a standalone Python Sidecar, and offline-pinned GLiNER
```

`mise run setup` prepares a development checkout without installing the `sesame-street-reader` binary. Use `mise run install` to install the CLI and a standalone runtime Sidecar for system-wide use outside the repository; override destinations with `INSTALL_DIR`, `XDG_DATA_HOME`, or `SIDECAR_VENV`.

Build, install, or run the CLI directly with Go:

```bash
go build .                                   # builds ./sesame-street-reader
go install .                                 # installs sesame-street-reader into GOBIN
go run . analyze doc.txt                     # runs directly without installing
```

Verification tasks:

```bash
mise run ci            # format, lint, unit + BDD tests with coverage, vulnerability check
mise run bdd           # Gherkin acceptance contracts in features/
mise run test:sidecar  # pytest suite for the Python Sidecar against en_core_web_trf
```

## Commands

### `analyze [file...]`

Computes Simple Readability Metrics with exact `textstat` 0.7.13 parity. Reads stdin when no file is given or `-` is passed, and accepts multiple files.

```bash
sesame-street-reader analyze doc.txt
cat doc.txt | sesame-street-reader analyze
sesame-street-reader analyze -m flesch_reading_ease,gunning_fog --json doc.txt
```

Flags:

- `--json`: emit JSON instead of a table.
- `-m`, `--metric <names>`: select specific metrics (comma-separated, repeatable).
- `--precision <n>`: decimal places for table output (default `2`).

Selectable metric names (20):

`flesch_reading_ease`, `flesch_kincaid_grade`, `gunning_fog`, `smog_index`, `coleman_liau_index`, `automated_readability_index`, `dale_chall_readability_score`, `spache_readability`, `linsear_write_formula`, `text_standard`, `text_standard_label`, `difficult_words`, `reading_time`, `syllable_count`, `lexicon_count`, `sentence_count`, `char_count`, `letter_count`, `polysyllabcount`, `monosyllabcount`.

### `cogload <file>`

Reads a single Markdown file (stdin is not supported) and reports thirteen Cognitive Load Metrics: **Mean Sentence Length**, **Flesch-Kincaid Grade Level**, **Max Sentence Length**, **Paragraph Length**, **MTLD**, **Nominalization Density**, **Mean T-Unit Length**, **Clauses per T-Unit**, **Requirement / Action Density per Sentence**, **List-as-Prose / Enumeration Density**, **Entity / Layer Churn**, **Prose Comparison & Pseudo-Table Density**, and **Diagrammable Prose Density**. Because `cogload`'s `flesch_kincaid_grade` measures Markdown Prose Blocks using `cogload`'s Sentence/Word definitions and prose-only ASW, it is not the same number as `analyze -m flesch_kincaid_grade` on raw text. Definitions are in [`docs/cognitive-load-metrics-reference.md`](docs/cognitive-load-metrics-reference.md), [`docs/plans/cognitive-load-metrics.md`](docs/plans/cognitive-load-metrics.md), [`docs/plans/cognitive-load-new-metrics.md`](docs/plans/cognitive-load-new-metrics.md), [`docs/plans/prose-comparison-density.md`](docs/plans/prose-comparison-density.md), and [`docs/plans/diagrammable-prose-density.md`](docs/plans/diagrammable-prose-density.md); terms are in [`CONTEXT.md`](CONTEXT.md).

```bash
sesame-street-reader cogload doc.md           # Document, Section, and extreme tables
sesame-street-reader cogload --json doc.md    # full JSON report
```

Flags:

- `--json`: emit JSON with top-level keys `document`, `vocabulary`, `sections`, and `blocks`.
- `--precision <n>`: decimal places for table output (default `2`).

Seven metrics run purely in Go. Four syntax metrics (**Mean T-Unit Length**, **Clauses per T-Unit**, **Requirement / Action Density per Sentence**, and **List-as-Prose / Enumeration Density**) use the Python Sidecar (`en_core_web_trf`). **Entity / Layer Churn** and **Diagrammable Prose Density** additionally use an offline-pinned local GLiNER model (`urchade/gliner_medium-v2.1`, loaded strictly offline with `local_files_only=True`). Under `mise` the repo-local Sidecar is found automatically; outside `mise`, `sesame-street-reader` uses `SESAME_SIDECAR_PYTHON` if set and otherwise auto-discovers the user-level Sidecar installed by `mise run install` (`<data dir>/sesame-street-reader/sidecar/.venv/bin/python`). The Sidecar reports `spacy` and `gliner` availability independently: if a required model is absent, only the metrics that depend on it report `unavailable` with the reason while the remaining metrics still run.

On supported Unix platforms, `cogload` automatically starts and reuses a per-user background Sidecar daemon over a local `0600` Unix socket, avoiding Python and model startup latency on repeated runs. If socket setup is unavailable, it falls back transparently to a direct stdio subprocess. While idle, the daemon keeps the loaded models resident (~2 GB RSS) until the idle timeout expires (10 minutes by default). `SESAME_SIDECAR_IDLE_TIMEOUT` sets the timeout only when a daemon launches; warm connections reuse the already-running daemon with its launch-time timeout. Set `SESAME_SIDECAR_NO_DAEMON=1` to force direct stdio mode. Upgrading the binary or Sidecar script changes the socket key so any previous daemon simply ages out.

To stop a daemon early, run `lsof -nP -a -u "$(id -un)" -U` and find the row whose `NAME` is the daemon's socket path: `/tmp/ssr-$(id -u)/s-*.sock` by default, or `$XDG_RUNTIME_DIR/sesame-street-reader/s-*.sock` when that runtime directory is in use. Match the full path for the socket you intend to stop, then run `kill -TERM PID` with the `PID` from that row. `SIGTERM` lets the daemon exit cleanly and unlink its socket.

### `vocabulary init` and `vocabulary list`

```bash
sesame-street-reader vocabulary init          # write engineering.toml and org.toml templates to user config
sesame-street-reader vocabulary list          # show the Vocabulary Sets that would load
sesame-street-reader vocabulary list --json   # same, as JSON
```

## Vocabulary Sets

Vocabulary Sets are TOML files holding four lists—**Immutable Terms**, **Canonical Preferred Terms**, **Identifiers**, and **Entities**—plus an optional `entity_ignore` suppression list. They load and merge in three layers, lowest first:

1. **Built-in**: the starter `engineering` set compiled into the binary.
2. **User**: `<config dir>/sesame-street-reader/vocabulary/` (honoring an absolute `XDG_CONFIG_HOME`).
3. **Repository**: the nearest ancestor `.sesame-street-reader/vocabulary/` directory, walking up to `.git`.

A higher-layer file with the same name as a lower-layer set defaults to `mode = "append"` (extending the lower set). Setting `mode = "override"` replaces all lower layers of that set name, including the built-in set. If any loaded sets conflict (for example, a term listed as both an Immutable Term and a Canonical Preferred Term or variant), the run fails and names both files.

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

## Environment Variables & Exit Codes

Environment variables:

- `SESAME_SIDECAR_PYTHON`: overrides the Python interpreter used for the syntax Sidecar (set automatically to the repo-local venv by `mise`; when unset outside `mise`, the installed user-level Sidecar is auto-discovered).
- `SESAME_MODEL_CACHE`: optional Sidecar model cache root; when set, setup and runtime use `<path>/hub`, overriding ambient Hugging Face cache variables. Relative paths resolve against each command's working directory, so use an absolute shared path (for example, `$HOME/.cache/sesame-street-reader/models`) for setup and installed use across repositories.
- `SESAME_SIDECAR_NO_DAEMON`: when set to `1`, `true`, or `yes` (case-insensitive), disables the background Sidecar Unix-socket daemon and runs a direct stdio subprocess per invocation.
- `SESAME_SIDECAR_IDLE_TIMEOUT`: sets the background Sidecar daemon's idle timeout at launch (integer seconds or Go duration such as `5m`; defaults to `10m`). Warm connections reuse the existing daemon with its launch-time timeout, regardless of the caller's setting.
- `XDG_CONFIG_HOME`: overrides the user configuration base directory when set to an absolute path.
- `XDG_DATA_HOME`: overrides the user data base directory for the installed Python Sidecar when set to an absolute path (defaults to `~/.local/share`).
- `XDG_RUNTIME_DIR`: when set to an absolute path and the resulting socket path fits within 95 bytes, stores the background Sidecar daemon socket under `<XDG_RUNTIME_DIR>/sesame-street-reader/` instead of `/tmp/ssr-<uid>/`.
- `INSTALL_DIR` / `SIDECAR_VENV`: optional overrides for `mise run install` binary and sidecar venv locations.
- `OTEL_SERVICE_NAME`: OpenTelemetry service name (defaults to the repository slug; under `mise`, set in `mise.local.toml`).
- `OTEL_EXPORTER_OTLP_*`: OpenTelemetry OTLP exporter configuration (see [Observability](#observability)).

Exit codes:

- `0`: success.
- `1`: runtime, I/O, TOML parse, or Vocabulary Set conflict error.
- `2`: usage, flag, or unknown-metric error.

## L2SCA Comparison

`mise run setup:l2sca` and `mise run compare:l2sca` measure Mean T-Unit Length and Clauses per T-Unit against NeoSCA (a fork of L2SCA) on `testdata/l2sca/`; see [`docs/plans/l2sca-comparison.md`](docs/plans/l2sca-comparison.md).

`setup:l2sca` downloads NeoSCA, the Stanford Parser, and Tregex into `.tools/l2sca/`. It requires Java 11+ on `PATH`, or automatically installs Temurin 21 via `mise` when no Java is found.

## Agent Plugin / Skill (APM)

This repository is packaged as a portable Agent Plugins v1 plugin (`plugin.json` + `apm.yml`) and ships the `cognitive-load-writer` skill under `skills/cognitive-load-writer/`.

Install with [Microsoft APM](https://github.com/microsoft/apm):

```bash
# Full plugin from GitHub (discovers all skills under skills/)
apm install AvogadroSG1/sesame-street-reader

# Single skill from GitHub
apm install AvogadroSG1/sesame-street-reader/skills/cognitive-load-writer

# Single skill from a local checkout
apm install /path/to/sesame-street-reader/skills/cognitive-load-writer
```

Pointing APM directly at a local checkout root is not supported when `sidecar/.venv` is present, because APM's local-directory copier rejects symlinks that escape the package root; use the skill subpath for local installs.

The skill expects `sesame-street-reader` on `PATH` (for example via `mise run install` or `go install .`); when the CLI is absent, it falls back to qualitative guidance without fabricating metric scores.

## Development

See [`AGENTS.md`](AGENTS.md) for repository layout, coding patterns, and contributor workflow.

## Observability

OpenTelemetry traces and metrics are wired in from day one. The service name comes from `OTEL_SERVICE_NAME` (default: the repository slug; under `mise` an inherited value is ignored — set it in `mise.local.toml`).

Run `mise run otel` to start the shared system-wide Collector + Aspire Dashboard stack (Docker required). `mise` then sets `OTEL_EXPORTER_OTLP_ENDPOINT` and the per-signal endpoint variables automatically. Open `http://127.0.0.1:18888` and use Aspire's Traces, Metrics, and Structured Logs pages to inspect received telemetry. Viewer data is memory-only and resets when the dashboard container restarts.

Use `mise run otel:status` to check Collector health and viewer reachability separately, `mise run otel:logs` to tail the raw Collector output, and `mise run otel:down` to stop the whole stack. Retained raw data also lands as newline-delimited JSON in the `forge-otel-data` Docker volume (`/data/traces.jsonl`, `metrics.jsonl`, and `logs.jsonl`). The Structured Logs page contains only logs an application exports over OTLP; its presence does not mean this CLI has an application log bridge.

To point at a different collector, set `OTEL_EXPORTER_OTLP_ENDPOINT` (and any per-signal variables you use) under `[env]` in `mise.local.toml`. Under `mise`, `mise.local.toml` wins over `.config/mise/conf.d/otel.toml`, which wins over your shell, so an `export` in the shell is ignored for tasks `mise` runs.

Outside `mise` (for example a bare `go run`, an IDE run configuration, or a CI job that does not shell through `mise`), nothing is exported unless you set `OTEL_EXPORTER_OTLP_ENDPOINT` yourself.

## License & Notices

`sesame-street-reader` is licensed under the MIT License; see [`LICENSE`](LICENSE). Third-party software and data licences for the embedded linguistic data and models are listed in [`NOTICE`](NOTICE).
