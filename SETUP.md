# Setup Guide

[Back to README](README.md) · [Command, Preferences & Vocabulary Reference](docs/usage.md)

Use this guide to install `sesame-street-reader`, verify your local models, add the AI writing skill, connect an MCP Host, or prepare a development checkout.

## 1. Choose Your Setup

Pick the option that matches how you plan to use the CLI. Ordinary use does not require Docker.

| Setup path | Metrics available | Disk & downloads | Best for |
| --- | --- | --- | --- |
| **Homebrew** | All 13 `cogload` metrics + all 20 `analyze` metrics | Several GB (Python dependencies plus ~2.3 GB estimated model footprint) | The fastest full install on macOS (CI-checked); Linux is untested |
| **Windows Install Script or Scoop** | All 13 `cogload` metrics + all 20 `analyze` metrics | Several GB (same Sidecar as Homebrew) | Windows 10 1809+ and Windows 11 on x64, per user, no admin rights |
| **Per-user CLI + local models** | All 13 `cogload` metrics + all 20 `analyze` metrics | Several GB (Python dependencies plus ~2.3 GB estimated model footprint) | Full local document analysis from any directory |
| **Go-only CLI** | 7 pure-Go `cogload` metrics + all 20 `analyze` metrics | Go toolchain only (no Python or model download) | Fast local install without Python or large models |
| **MCP Host connection** | Same as the CLI it runs on | Same models. Bundles add a small download | An agent app that calls the tools directly. See [Connect an MCP Host](#9-connect-an-mcp-host-optional) |
| **Development checkout** | All 13 `cogload` metrics + tests and linters | Same model estimate plus dev tools | Contributing code, tests, or sidecar changes |

The ~2.3 GB model figure is an approximate estimate from prior setup runs, not a fixed download size.

## 2. Install the CLI and Local Models

### With Homebrew

```bash
brew tap avogadrosg1/sesame-street-reader
brew install sesame-street-reader
```

The formula builds the CLI from source. It then runs `sesame-street-reader sidecar install` for you.

| Item | Location |
| --- | --- |
| Binary | `$(brew --prefix)/bin/sesame-street-reader` |
| Sidecar and models | `$(brew --prefix)/var/sesame-street-reader` |

| Task | Command |
| --- | --- |
| Check the version | `sesame-street-reader --version` |
| Upgrade | `brew update && brew upgrade sesame-street-reader` |
| Build `main`, not a release | `brew install --HEAD sesame-street-reader` |
| Retry the Sidecar step | `sesame-street-reader sidecar install` |
| Free the model space | `rm -rf "$(brew --prefix)/var/sesame-street-reader"` |

- A failed Sidecar step leaves the seven pure-Go metrics working.
- An upgrade reuses the downloaded models.
- `brew uninstall` keeps the Sidecar folder. Delete it to free several GB.
- On a work laptop, IT can block third-party taps. See [corporate install notes](docs/research/code-signing-and-corporate-install-trust.md#4-corporate-no-admin-viability-homebrew-vs-winget).

### On Windows x64 With the Install Script

Use the **Install Script** first. It needs PowerShell 7+ (`pwsh`), an x64 CPU, and Windows build `17763` (1809) or later. It installs for your user only.

```powershell
irm https://github.com/AvogadroSG1/sesame-street-reader/releases/latest/download/install.ps1 | iex
```

The script does this in order:

1. Downloads the **Release Artifact** (`sesame-street-reader_windows_amd64.zip`) and its `.sha256`.
2. Checks the hash, then unpacks the zip into the install folder.
3. Adds the install folder to your user `PATH`.
4. Checks `sesame-street-reader --version`.
5. Runs `sesame-street-reader sidecar install` (about 1.5 GB of downloads).

Open a new terminal afterwards. A failed Sidecar step only warns. The seven pure-Go metrics still work.

Pass parameters through a script block. `irm | iex` cannot take them. It also resets `$Version`, `$InstallDir`, `$NoSidecar`, `$BaseUrl`, `$Uninstall`, and `$KeepSidecar` in your session.

```powershell
$installer = [scriptblock]::Create((irm https://github.com/AvogadroSG1/sesame-street-reader/releases/latest/download/install.ps1))
& $installer -Version v1.2.3 -NoSidecar
& $installer -Uninstall
```

| Parameter | Default | Effect |
| --- | --- | --- |
| `-Version` | `latest` | Installs `latest`, `vX.Y.Z`, or `X.Y.Z`. Windows builds start at `v0.2.0`. |
| `-InstallDir` | `%LOCALAPPDATA%\Programs\sesame-street-reader` | Sets the binary folder. Only this folder goes on `PATH`. |
| `-NoSidecar` | Off | Skips `sidecar install`. Use it on metered links. |
| `-BaseUrl` | `https://github.com/AvogadroSG1/sesame-street-reader/releases` | Downloads from a mirror or proxy. |
| `-Uninstall` | Off | Removes the install. It cannot combine with `-Version`, `-NoSidecar`, or `-BaseUrl`. |
| `-KeepSidecar` | Off | With `-Uninstall`, keeps the Sidecar and its script cache. |

| Item | Location |
| --- | --- |
| Binary | `<InstallDir>\sesame-street-reader.exe` |
| Bundled `uv` | `<InstallDir>\uv\uv.exe` (never on `PATH`) |
| Sidecar, models, and script cache | `%LOCALAPPDATA%\sesame-street-reader` |
| Preferences and Vocabulary Sets | `%APPDATA%\sesame-street-reader` |

#### Upgrade

Run the same command again. The script replaces the files in place.

A running `sesame-street-reader.exe` or `uv\uv.exe` cannot be overwritten. The script renames it to a `.old` file first. The next run deletes leftover `.old` files. If the new version fails its `--version` check, the script restores the previous files.

#### Verify Where the Zip Came From

The `.sha256` check proves the download is intact. Under `-BaseUrl`, it only proves the zip matches the mirror's copy.

To check that a zip came from this repository's release build, run:

```powershell
gh attestation verify sesame-street-reader_windows_amd64.zip --repo AvogadroSG1/sesame-street-reader
```

Each release also attests `install.ps1`.

#### Uninstall

Run the script with `-Uninstall`. It removes these items:

- The six release files and any `.old` files.
- The install folder, if it is now empty.
- The install folder's entry in your user `PATH`.
- The Sidecar and script cache under `%LOCALAPPDATA%\sesame-street-reader`.

It keeps the Sidecar when you pass `-KeepSidecar`. It also keeps it when another `sesame-street-reader` is still on `PATH`.

It never deletes `%APPDATA%\sesame-street-reader`. It prints that path so you can remove it yourself.

### On Windows x64 With Scoop

Scoop is the second Windows option:

```powershell
scoop bucket add sesame-street-reader https://github.com/AvogadroSG1/scoop-sesame-street-reader
scoop install sesame-street-reader
```

| Task | Behavior |
| --- | --- |
| Install or update | `post_install` runs `sesame-street-reader sidecar install`. A failure only warns and prints the retry command. |
| `scoop install --global` | Skips the Sidecar step. Each user runs `sesame-street-reader sidecar install` once. |
| `scoop update` | Scoop skips the update while `sesame-street-reader` is running. Close it and retry. |
| `scoop uninstall` | Leaves the Sidecar in `%LOCALAPPDATA%\sesame-street-reader`. |

To free that space after `scoop uninstall`, run:

```powershell
Remove-Item -Recurse -Force "$env:LOCALAPPDATA\sesame-street-reader"
```

### From a Source Checkout

These commands install the CLI binary and a standalone Python Sidecar for your user account, not system-wide. They run on macOS and Linux. On Windows, use the Install Script or Scoop.

1. Clone the repository and enter the checkout:

```bash
git clone https://github.com/AvogadroSG1/sesame-street-reader.git
cd sesame-street-reader
```

2. Install [`mise`](https://mise.jdx.dev/) if you do not already have it. `mise` manages Go `1.26.12`, `uv`, and the repository's helper tools.

3. Build and install the per-user binary, standalone Sidecar, and offline-pinned local models:

```bash
mise run install
```

By default, `mise run install` places the files in two per-user locations:

- **Binary:** `$HOME/.local/bin/sesame-street-reader`
- **Standalone Sidecar:** `${XDG_DATA_HOME:-$HOME/.local/share}/sesame-street-reader/sidecar/.venv`

The script builds the binary, then calls `sesame-street-reader sidecar install`. That command needs only `uv` on your `PATH`, so you can also run it yourself after a Go-only install.

`XDG_DATA_HOME` applies only when set to an absolute path. You can override either destination with `INSTALL_DIR` or `SIDECAR_ROOT` (see [Configure and Troubleshoot Local Analysis](#7-configure-and-troubleshoot-local-analysis)).

If `$HOME/.local/bin` is not already on your `PATH`, add it in your shell session or profile:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

The installer prints a warning instead of editing your shell profile automatically.

## 3. Use the Go-Only CLI

If you already have Go `1.26.12` and do not want Python or local models, build or run the CLI directly from the checkout:

```bash
go build .                  # builds ./sesame-street-reader
go install .                # installs sesame-street-reader into GOBIN
go run . analyze doc.txt    # runs directly without installing
```

These Go commands do not install Python, spaCy, or GLiNER. With a Go-only install:

- **7 `cogload` metrics** run purely in Go and always produce values.
- **4 syntax metrics** require spaCy (`en_core_web_trf`) and report `unavailable`.
- **2 entity and diagram metrics** require both spaCy and GLiNER (`urchade/gliner_medium-v2.1`) and report `unavailable`.

All 20 `analyze` metrics run purely in Go.

## 4. Confirm Your Installation

Run these three commands to verify your binary, vocabulary loader, and `cogload` output. Swap `README.md` for any Markdown file:

```bash
sesame-street-reader --version
sesame-street-reader vocabulary list --json
sesame-street-reader cogload README.md
```

A source build reports version `dev`. A release reports `sesame-street-reader version X.Y.Z`. Homebrew users can also run `brew test sesame-street-reader`.

On Windows, the first `cogload` run can take ~11 s. Later runs take ~5–8 s. See [Windows Latency](#windows-latency).

Check the output carefully:

- **`unavailable` metric rows are not a command failure.** When a model is absent, `cogload` exits `0`, runs every available metric, and prints the exact reason for each unavailable metric.
- **Nonzero exit codes indicate an error.** Exit `1` covers runtime, I/O, config or preferences collisions, schema errors, and Vocabulary Set conflicts. Exit `2` covers invalid flags, keys, values, an unreachable `--dir`, and other usage errors.

See the [Command, Preferences & Vocabulary Reference](docs/usage.md) to interpret the Document summary, Section pacing, extreme tables, and JSON output.

## 5. Add the Writing Skill (Optional)

This repository ships plugin manifests for three ecosystems:

| Ecosystem | Manifest files |
| --- | --- |
| Portable Agent Plugins v1 & Microsoft APM | `plugin.json`, `apm.yml` |
| ChatGPT & Codex Plugin Marketplace | `.agents/plugins/marketplace.json`, `plugin.json` |
| Claude & Copilot CLI Plugin Marketplace | `.claude-plugin/marketplace.json`, `.claude-plugin/plugin.json` |

All paths share the `cognitive-load-writer` and Mermaid skills under `skills/`.

Install the plugin or skill with [Microsoft APM](https://github.com/microsoft/apm):

```bash
# Full plugin from GitHub (discovers all skills under skills/)
apm install AvogadroSG1/sesame-street-reader

# Single skill from GitHub
apm install AvogadroSG1/sesame-street-reader/skills/cognitive-load-writer

# Single skill from a local checkout
apm install /path/to/sesame-street-reader/skills/cognitive-load-writer
```

The full plugin also installs four Mermaid skills for diagram rewrites: `mermaid-diagram-builder`, `mermaid-base`, `mermaid-preview-refinement`, and `mermaid-publishing`. A single-skill install omits them. The writing skill then asks how to handle diagrams: best-effort Mermaid, ASCII art, or prose-only edits.

For local installs, always point APM at the `skills/cognitive-load-writer` subpath rather than the checkout root. When `sidecar/.venv` exists in the checkout, APM's local-directory copier rejects symlinks that escape the package root.

The skill expects `sesame-street-reader` on your `PATH` to run quantitative measurements. Any install method above puts it there. When the CLI is absent, the skill applies qualitative guidance and never invents metric scores.

### Install Through the ChatGPT and Codex Plugin Marketplace

This repository includes `.agents/plugins/marketplace.json`, OpenAI UI metadata in `plugin.json`, and an onboarding skill (`skills/setup/SKILL.md`).

| Audience | Add the marketplace | Finish setup |
| --- | --- | --- |
| **Individual (Codex CLI / ChatGPT desktop)** | Run `codex plugin marketplace add AvogadroSG1/sesame-street-reader`. Then install **Sesame Street Reader** from **Plugins** (or `/plugins`). | Click **Set up** in the plugin UI. The onboarding skill installs the CLI, optional Sidecar, and Codex MCP server. |
| **Workspace admin (ChatGPT Enterprise / Team)** | Open **Admin → Plugins → Add → Import marketplace**. Enter `https://github.com/AvogadroSG1/sesame-street-reader`. | Members install **Sesame Street Reader** from **Plugins** and click **Set up** in chat. |

Local repo installs copy the checkout root into Codex's plugin cache. Prefer the GitHub marketplace (`AvogadroSG1/sesame-street-reader`) for everyday use. That keeps untracked folders like `sidecar/.venv` out of the cache.

During **Set up**, the onboarding skill asks two questions before changing your machine:

- **Metrics profile:** all 13 metrics (~2.3 GB offline models) or 7 pure-Go metrics (no Python download).
- **Folder Grants:** which folders Codex may read or write for `cogload-preferences.toml`.

Approve the download and write prompts to enable local scoring. Declining stops setup cleanly. The skill still works in qualitative UDL mode.

### Install as a Claude Plugin

This repository includes `.claude-plugin/marketplace.json` and `.claude-plugin/plugin.json`.

| Surface | Install the plugin | Local measurements |
| --- | --- | --- |
| **Claude UI** (Claude Desktop & claude.ai) | **Desktop local tools:** open the `.mcpb` [MCPB Bundle](#install-an-mcpb-bundle) (macOS arm64 or Windows x64) in Claude Desktop. **Plugin skills (Desktop & claude.ai):** open **Plugins → Add → Add marketplace**, enter `AvogadroSG1/sesame-street-reader`, and add **Sesame Street Reader**. | `.mcpb` supplies the six local MCP tools (including `read_workflow`). The marketplace adds `/sesame-street-reader:*` skills without a local binary. Pair both on Desktop for slash commands plus local scores. |
| **Claude CLI** (Claude Code) | Run `claude plugin marketplace add AvogadroSG1/sesame-street-reader`, then `claude plugin install sesame-street-reader@sesame-street-reader`. | Install the CLI above, or connect the MCP Server under [Register in Claude Code](#register-in-claude-code). |

Managed Claude organizations may block third-party marketplaces or unsigned `.mcpb` bundles. Ask your workspace admin to allow them. If your host blocks the unsigned bundle, install the CLI instead. Connect it over stdio under [Choose a connection](#choose-a-connection).

Inside a Claude Code session, run these slash commands instead:

```text
/plugin marketplace add AvogadroSG1/sesame-street-reader
/plugin install sesame-street-reader@sesame-street-reader
```

Restart the session or run `/reload-plugins`. Then invoke the writing skill by name.

The bundled `setup` skill targets Codex onboarding. Claude users should follow the CLI steps above and [Register in Claude Code](#register-in-claude-code) instead.

## 6. Prepare a Development Checkout

Contributors working inside the repository use `mise run setup` instead of `mise run install`:

```bash
mise run setup
```

`mise run setup` prepares a local checkout without installing the `sesame-street-reader` binary into `$HOME/.local/bin`:

- Installs `mise`-managed tools (`go` `1.26.12`, `golangci-lint`, `govulncheck`, `lefthook`, `gremlins`, and `uv`).
- Downloads Go modules.
- Creates the repo-local Python Sidecar at `sidecar/.venv`.
- Pre-fetches the offline-pinned GLiNER model (~2.3 GB estimate).

If you set up without `mise`, install Go `1.26.12`, `uv`, and Python `>=3.11,<3.14` for the optional Sidecar. To refresh only the pre-fetched GLiNER cache inside a checkout, run `mise run setup:gliner`.

Contributor verification tasks:

| Command | Purpose |
| --- | --- |
| `mise run ci` | Runs formatting, `golangci-lint`, unit and BDD tests with coverage, `govulncheck`, and `gremlins` |
| `mise run bdd` | Runs the Gherkin acceptance contracts in `features/` |
| `mise run test:sidecar` | Runs the Python Sidecar pytest suite against `en_core_web_trf` |

Optional NeoSCA/L2SCA reference comparison (`mise run setup:l2sca` and `mise run compare:l2sca`) downloads NeoSCA, the Stanford Parser, and Tregex into `.tools/l2sca/`. It requires Java 11+ on `PATH`, or installs Temurin 21 via `mise` when no Java is found. See [`docs/plans/l2sca-comparison.md`](docs/plans/l2sca-comparison.md) for details.

`mise` and `lefthook` support macOS and Linux only. On Windows, call the tools directly:

```powershell
uv sync --locked --project sidecar
uv run --locked --project sidecar python sidecar/prefetch_gliner.py
go test -count=1 (go list ./... | Where-Object { $_ -notmatch '/features' })
uv run --project sidecar pytest sidecar/tests
```

The Unix daemon tests skip themselves on Windows. The `windows-2025` CI job runs the same steps plus the BDD suite.

For repository layout, coding conventions, and contributor rules, see [`AGENTS.md`](AGENTS.md).

## 7. Configure and Troubleshoot Local Analysis

### Model Downloads vs. Offline Inference

Setup commands (`sesame-street-reader sidecar install`, `mise run install`, `mise run setup`, and `mise run setup:gliner`) download Python packages and model weights from the network. At runtime, `cogload` loads the local spaCy pipeline (`en_core_web_trf`) and loads the pinned GLiNER model (`urchade/gliner_medium-v2.1`) strictly offline with `local_files_only=True`.

For platform notes on Windows ARM64 sidecar wheels and CI runners, see the dated research in [`docs/research/windows-arm64-sidecar-and-ci-runners.md`](docs/research/windows-arm64-sidecar-and-ci-runners.md) rather than assuming full-model installs work identically on every architecture.

### Sidecar Discovery and Model Cache

Under `mise`, `SESAME_SIDECAR_PYTHON` points automatically to the repo-local `sidecar/.venv/bin/python`. Outside `mise`, the CLI checks three places in order:

1. `SESAME_SIDECAR_PYTHON`.
2. The packaged Sidecar, such as the Homebrew one. Its models sit beside it, so `SESAME_MODEL_CACHE` defaults to its `models` folder. Windows skips this step.
3. `<data dir>/sesame-street-reader/sidecar/.venv`. On Windows, its models sit beside it.

Venv layouts differ by OS:

| OS | Interpreter inside the venv |
| --- | --- |
| macOS and Linux | `.venv/bin/python` |
| Windows | `.venv\Scripts\python.exe` |

| Variable | Purpose | Default / condition |
| --- | --- | --- |
| `SESAME_SIDECAR_PYTHON` | Overrides the Python interpreter for the Sidecar | Repo-local venv under `mise`; user-level venv outside `mise` |
| `SESAME_MODEL_CACHE` | Sets the Sidecar model cache root (`<path>/hub`), overriding ambient Hugging Face cache variables | `<root>/models` for a packaged Sidecar such as Homebrew, and for the Windows user Sidecar; else the default Hugging Face cache. No default applies when `SESAME_SIDECAR_PYTHON` is set. Use an absolute shared path such as `$HOME/.cache/sesame-street-reader/models` because relative paths resolve against each command's working directory |
| `INSTALL_DIR` | Overrides the binary install directory for `mise run install` | `$HOME/.local/bin` |
| `SIDECAR_ROOT` | Overrides the standalone Sidecar folder for `mise run install`; the venv is `<SIDECAR_ROOT>/sidecar/.venv` | `<data dir>/sesame-street-reader` |

#### Installing With `--dir`

`sidecar install --dir <path>` builds the venv in `<path>/sidecar/.venv`. Where the models go depends on the OS:

| OS | Models from `sidecar install --dir <path>` |
| --- | --- |
| Windows | `<path>\models`, unless `SESAME_MODEL_CACHE` is set |
| macOS and Linux | `SESAME_MODEL_CACHE` if set; else the default Hugging Face cache. A `--dir` equal to the packaged root uses `<path>/models`. |

`--dir` changes only where the install writes. At runtime, the CLI still searches the places listed above. For a Sidecar in another folder, set both variables yourself:

- `SESAME_SIDECAR_PYTHON` to the venv interpreter.
- `SESAME_MODEL_CACHE` to the folder that holds the models.

### Windows Sidecar Provisioning

On Windows, `sidecar install` adds these rules:

| Rule | Behavior |
| --- | --- |
| `<root>` | `--dir`, else `<data dir>\sesame-street-reader`. The data dir is an absolute `XDG_DATA_HOME`, else `%LOCALAPPDATA%`. |
| `uv` lookup | Uses the bundled `uv\uv.exe` beside `sesame-street-reader.exe` first. Falls back to `uv` on `PATH`. |
| `UV_MANAGED_PYTHON` | Always `1`. uv installs its own CPython under `<root>\python`. |
| `UV_CACHE_DIR` | `<root>\uv-cache` when unset. Wheels stay inside the Sidecar root. |
| `SESAME_MODEL_CACHE` | `<root>\models` when unset. |

GLiNER loads from a staging folder of linked model files. Windows can refuse those links. The CLI then copies the files and prints `copying them instead (slower)`. The `<model cache>\sesame-street-reader-staging` folder stays on purpose.

### Windows Latency

Windows has no background Sidecar daemon. Each `cogload` run starts Python and loads the models again.

| Run | Typical time |
| --- | --- |
| First run after install | Up to ~11 s |
| Later runs | ~5–8 s |

The seven pure-Go metrics do not wait for the models.

### Smart App Control

Smart App Control (SAC) on Windows 11 blocks unsigned programs. The CLI, `uv`, and the Sidecar's Python wheels are all unsigned.

| SAC state | Support | What you see |
| --- | --- | --- |
| Off | Supported | Normal runs. |
| Evaluation | Supported | The Install Script notes that Windows may turn SAC on later. |
| On | Not supported | The Install Script warns and still runs every step. `sidecar install` adds a hint that links here when it fails. |

To fix a block, turn Smart App Control off in Windows Security under **App & browser control**. Then run `sesame-street-reader sidecar install` again.

Installing python.org's signed Python does not help. The wheels stay unsigned and blocked.

When SAC blocks only the Sidecar, `cogload` still runs. Six metrics report `unavailable` with the reason, and the seven pure-Go metrics keep working.

### Background Sidecar Daemon

This section applies to macOS and Linux only. Windows ignores `SESAME_SIDECAR_NO_DAEMON` and `SESAME_SIDECAR_IDLE_TIMEOUT` without a warning.

On supported Unix platforms, `cogload` automatically launches and reuses a per-user background Sidecar daemon over a local `0600` Unix socket. Reuse avoids Python and model startup latency across repeated commands. If socket setup is unavailable, `cogload` falls back transparently to a direct stdio subprocess.

While idle, the daemon keeps the loaded models resident (~2 GB RSS) until its idle timeout expires. Upgrading the CLI binary or embedded Sidecar script changes the socket key so any previous daemon ages out naturally.

| Variable | Purpose | Default / condition |
| --- | --- | --- |
| `SESAME_SIDECAR_NO_DAEMON` | Forces direct stdio subprocess mode per invocation | Disabled; set to `1`, `true`, or `yes` (case-insensitive) to disable the daemon |
| `SESAME_SIDECAR_IDLE_TIMEOUT` | Sets the daemon idle timeout at launch (integer seconds or Go duration such as `5m`) | `10m`; warm connections reuse an already-running daemon with its launch-time timeout |

### XDG Directory Overrides

Each XDG variable takes effect only when set to an absolute path.

| Variable | Purpose | Default / condition |
| --- | --- | --- |
| `XDG_CONFIG_HOME` | Base directory for user Vocabulary Sets (`<dir>/sesame-street-reader/vocabulary/`) and User Preferences (`<dir>/sesame-street-reader/cogload-preferences.toml`) | OS user config directory (`%APPDATA%` on Windows) |
| `XDG_DATA_HOME` | Base directory for the installed standalone Sidecar (`<dir>/sesame-street-reader/sidecar/.venv`) | `$HOME/.local/share`; `%LOCALAPPDATA%` on Windows |
| `XDG_CACHE_HOME` | Base directory for the Sidecar script cache (`<dir>/sesame-street-reader/sidecar-script/tunits-<hash>.py`) | OS user cache directory (`%LOCALAPPDATA%` on Windows) |
| `XDG_RUNTIME_DIR` | Base directory for the Sidecar daemon socket (`<dir>/sesame-street-reader/s-*.sock`); Unix only | `/tmp/ssr-<uid>/s-*.sock` unless `XDG_RUNTIME_DIR` is absolute and the resulting socket path fits within 95 bytes |

The CLI keeps one script cache file per Sidecar script version and never prunes old ones. Each is about 100 KB. On Windows, `install.ps1 -Uninstall` removes the folder.

### Stopping a Running Sidecar Daemon Early

1. List open Unix sockets owned by your user:

```bash
lsof -nP -a -u "$(id -un)" -U
```

2. Find the row whose `NAME` matches the exact socket path you want to stop:
   - Default path: `/tmp/ssr-$(id -u)/s-*.sock`
   - Runtime-directory path: `$XDG_RUNTIME_DIR/sesame-street-reader/s-*.sock`

3. Send `SIGTERM` to that row's `PID`:

```bash
kill -TERM PID
```

`SIGTERM` lets the daemon shut down cleanly and unlink its socket file.

## 8. Observability (Optional, Contributors)

The CLI includes OpenTelemetry traces and metrics instrumentation. Outside `mise` (such as a bare `go run`, installed CLI run, IDE run configuration, or CI job without `mise`), nothing is exported unless `OTEL_EXPORTER_OTLP_ENDPOINT` is set explicitly. When an OTLP endpoint is configured in your environment, the CLI exports telemetry to that collector.

| Variable | Purpose | Default / condition |
| --- | --- | --- |
| `OTEL_SERVICE_NAME` | Service name attached to exported telemetry | Repository slug; under `mise`, inherited shell values are ignored—set it under `[env]` in `mise.local.toml` |
| `OTEL_EXPORTER_OTLP_*` | OTLP collector endpoint, headers, and per-signal protocol settings | Unset outside `mise`; under `mise`, precedence is `mise.local.toml` > `.config/mise/conf.d/otel.toml` > shell env |

To run the optional shared OpenTelemetry Collector and Aspire Dashboard locally (Docker required):

| Command | Action |
| --- | --- |
| `mise run otel` | Starts the shared Collector + Aspire Dashboard stack and configures `mise` OTLP endpoints |
| `mise run otel:status` | Checks Collector health and viewer reachability separately |
| `mise run otel:logs` | Tails raw Collector output |
| `mise run otel:down` | Stops the Collector + Aspire Dashboard stack |

Open `http://127.0.0.1:18888` to inspect Traces, Metrics, and Structured Logs. Aspire viewer data is memory-only and resets when the dashboard container restarts. Raw retained telemetry also writes as newline-delimited JSON to the `forge-otel-data` Docker volume (`/data/traces.jsonl`, `metrics.jsonl`, and `logs.jsonl`). The Structured Logs page shows only logs exported over OTLP; its presence does not mean this CLI bridges application logs.

## 9. Connect an MCP Host (Optional)

An **MCP Host** is an app such as Codex, Pi, Oh My Pi, or one that opens an **MCPB Bundle**. This section connects it to the **MCP Server**. The server serves six writing tools and the bundled skills over stdio.

```mermaid
flowchart LR
    Host["MCP Host"] -->|"JSON-RPC over stdio"| Server["MCP Server<br/>sesame-street-reader mcp"]
    Server -->|"Folder Grants"| Files["Your Markdown folders"]
    Server -->|"private Sidecar or shared daemon"| Models["Local models"]
```

Installers never edit host settings. You opt in with one of the paths below.

### Choose a connection

| Path | Pick it when | Next step |
| --- | --- | --- |
| **MCPB Bundle** | Your host opens `.mcpb` files and you want no terminal. | [Install an MCPB Bundle](#install-an-mcpb-bundle) |
| **Registration** | You use Codex, Pi, or Oh My Pi, and the CLI is installed. | [Register in a host](#register-in-a-host) |
| **Manual stdio entry** | Your host is not listed, or registration stopped. | Use the CLI path as the command and `["mcp"]` as the arguments. |

Linux users can register from a source build. The bundles cover macOS arm64 and Windows x64.

### Install an MCPB Bundle

Each release that includes the MCP Server attaches one bundle per platform. Releases cut before that carry no bundles.

| Your machine | Release Artifact |
| --- | --- |
| macOS on Apple silicon | `sesame-street-reader_darwin_arm64.mcpb` |
| Windows x64 | `sesame-street-reader_windows_amd64.mcpb` |

1. Download the matching file and its `.sha256` from the GitHub Release.
2. Check the hash. For provenance, run `gh attestation verify <file> --repo AvogadroSG1/sesame-street-reader`.
3. Open the file in your MCPB host, or use its extension installer.
4. Choose folders in the bundle form. See [Choose Folder Grants](#choose-folder-grants).
5. Check the connection. See [Verify the connection](#verify-the-connection).

| Form field | Meaning | Default |
| --- | --- | --- |
| `read_only` | Folders the server may read. | None. The host picks the start folder. |
| `writable` | Folders the server may read and write. | None. |
| `writable_anywhere` | Allow reading Markdown and editing Project Config in any folder. Cannot be combined with `read_only` or `writable`. | `false` |
| `auto_install` | `ask`, `always`, or `never`. | `ask` |

- The bundle holds the server, the matching `uv`, and licences. Models stay outside it.
- To upgrade, install the newer bundle. Nothing updates itself.
- Bundles are unsigned. A managed host can reject them even with GitHub attestations. Use registration instead.
- An empty folder field should add no arguments. Claude Desktop's handling of empty fields is unverified. Pick at least one folder to be safe.
- Keep one active source per host. Disable a duplicate bundle in the host's extension manager.

### Register in a host

Registration saves one per-user stdio entry named `sesame-street-reader`. Every session that uses it gets the same folders, in any project.

```bash
sesame-street-reader mcp register --host codex
sesame-street-reader mcp register --host pi --auto-install never --read-only "/Team Docs" /notes --writable /project
sesame-street-reader mcp register --host omp --writable "/Team Drafts"
sesame-street-reader mcp register --host omp --writable-anywhere
```

| `--host` | Supported versions | What the command does |
| --- | --- | --- |
| `codex` | Codex 0.179.x | Runs `codex mcp add`. |
| `pi` | Pi 1.10.0 through 1.x | Runs `pi mcp add`. |
| `omp` | Oh My Pi 19.8.2 through 19.x | Prints one JSON object. You merge it by hand. |

| Flag | Meaning |
| --- | --- |
| `--auto-install <mode>` | Saved as `SESAME_MCP_AUTO_INSTALL`. Default `ask`. Your shell's own value is ignored. |
| `--executable <path>` | Absolute path of this binary. Source builds need it. |
| `--read-only <folder>...` | Folders to read. |
| `--writable <folder>...` | Folders to read and write. |
| `--writable-anywhere` | Read and write access to any folder. Cannot be combined with `--read-only` or `--writable`. Your shell's own `SESAME_MCP_WRITABLE_ANYWHERE` is ignored. |

The saved entry holds a verified absolute path. Use the stable one:

| Install | Path saved |
| --- | --- |
| Homebrew | The linked `bin/sesame-street-reader`, not a versioned Cellar path. |
| Scoop | The app's `current\sesame-street-reader.exe`. |
| Install Script | `sesame-street-reader.exe` in the install folder, including a custom `-InstallDir`. |

Registration is cautious:

- It never replaces or removes an entry.
- It stops on a different or disabled entry and prints recovery steps.
- It never starts model setup.
- If the host is missing or unsupported, it prints manual steps and exits `1`.

Restart the host afterwards.

#### Merge the Oh My Pi entry

`--host omp` writes the JSON to stdout and the steps to stderr. The fragment looks like this:

```json
{
  "mcpServers": {
    "sesame-street-reader": {
      "type": "stdio",
      "command": "/opt/homebrew/bin/sesame-street-reader",
      "args": ["mcp", "--writable", "/Team Drafts"],
      "env": { "SESAME_MCP_AUTO_INSTALL": "ask" }
    }
  }
}
```

1. Open the active profile's `mcp.json`. The default is `~/.omp/agent/mcp.json`. A named profile uses `~/.omp/profiles/<name>/agent/mcp.json`.
2. Merge only the `sesame-street-reader` entry. Keep its siblings.
3. Leave an identical entry alone. Stop on a different one.
4. Restart the profile. Run `/mcp test sesame-street-reader` interactively.

#### Register in Claude Code

After installing the CLI, add the MCP Server over stdio:

```bash
claude mcp add --transport stdio sesame-street-reader -- /path/to/sesame-street-reader mcp --read-only "/path/to/docs"
```

Replace `/path/to/sesame-street-reader` with your installed binary path. Claude Code v2.1.331+ also loads the bundled skills natively over MCP.

#### Avoid duplicates

Project overrides, Pi adapters, and bundles can mask or duplicate the entry. A host check cannot see every source. Inspect the active host before you enable a second copy.

### Choose Folder Grants

A **Folder Grant** decides which folders the server may read or write. Both lists take absolute paths.

```bash
sesame-street-reader mcp # start folder, read-only
sesame-street-reader mcp --read-only "/Team Docs" /notes # two read-only folders
sesame-street-reader mcp --writable "/Team Drafts" # one writable folder
sesame-street-reader mcp --read-only "/Team Docs" --writable "/Team Drafts" # both lists
sesame-street-reader mcp --writable-anywhere # read and write any folder
```

A host starts these commands. Run one yourself only to see an error. It waits on stdin otherwise.

- A marker starts a group of paths. The group ends at the next flag. Repeat a marker to add paths.
- Quote a path with spaces. Keep it as one argument.
- A writable folder also allows reads. A folder in both lists stops startup.
- `--writable-anywhere` grants read and Project Config write access to any folder. It cannot be combined with `--read-only` or `--writable`.
- `SESAME_MCP_WRITABLE_ANYWHERE` accepts `true` or `false` (default `false`). When `true`, it enables `--writable-anywhere` and cannot be combined with folders in `--read-only` or `--writable`. An explicit `--writable-anywhere` flag takes precedence over `SESAME_MCP_WRITABLE_ANYWHERE=false`. Any other value stops startup.
- Tool arguments and host roots never widen a grant.
- A grant does not change the working directory. Pass absolute paths in tool calls.

On Windows, quote with double quotes:

```powershell
sesame-street-reader.exe mcp --read-only "C:\Team Docs" --writable "C:\Team Drafts"
```

The defaults differ by entry point:

| Entry point | With no folder flag |
| --- | --- |
| `mcp register` | Saves the current folder as read-only. A home or root folder is refused. Name a folder. |
| Direct launch or bundle | Reads only under the start folder. An empty group adds no paths. |
| `mcp register` with an empty group | Refused with exit `2`. |

A bad grant stops startup with exit `2`. A relative path prints:

```text
mcp: invalid folder grant: "relative" is not an absolute path
```

### Choose model consent

The host sets `SESAME_MCP_AUTO_INSTALL`. It applies to both measurement tools. Tool arguments cannot grant consent.

| Mode | Host shows forms | Host does not prompt |
| --- | --- | --- |
| `ask` (default) | Asks once for one install. | Skips setup. Explains how to choose `always`. |
| `always` | Starts setup. | Starts setup. |
| `never` | Skips setup. | Skips setup. |

Any other value selects `never` and warns once on stderr.

```mermaid
flowchart TD
    A["Measurement needs missing models"] --> B{"Mode"}
    B -->|never| C["Skip setup.<br/>Return available metrics<br/>and repair_command"]
    B -->|always| D["Start detached<br/>sidecar install"]
    B -->|ask| E{"Host shows forms?"}
    E -->|no| C
    E -->|yes| F["Ask once"]
    F -->|approve| D
    F -->|decline| C
    D --> G["Return available metrics now.<br/>Measure again later."]
```

- Setup downloads several GB and writes local files.
- It runs detached and continues after the host exits.
- A declined prompt stays quiet for the rest of that server session.
- A failed or interrupted setup blocks automatic retries, even in `always`. Repair it by hand.
- The seven Go metrics always run. A missing model marks only its metrics `unavailable`.

### Verify the connection

1. Restart the host.
2. Check that the host lists six tools: `measure_document`, `measure_sections`, `list_target_values`, `list_vocabulary_sets`, `update_target_values`, and `read_workflow`.
3. Measure a small text. A missing model is not an error:

```json
{
  "name": "measure_document",
  "arguments": { "text": "A short check. It has two sentences." }
}
```

4. Read the `setup` block in the result. Stage `ready` with both models available means all 13 metrics run.

To check the command alone, run `sesame-street-reader mcp --help`. The command waits for a host on stdin, so use the help output instead of a bare launch.

### Remove a registration

Inspect the entry first. If the path, grant, or consent mode changed, remove the entry and register again. Models and preferences stay in place.

| Host | Remove the user entry |
| --- | --- |
| Codex | `codex mcp remove sesame-street-reader` |
| Pi | `pi mcp remove sesame-street-reader` |
| Oh My Pi | `/mcp remove sesame-street-reader --scope user` in the same interactive profile. |

Restart the host. Then verify the effective entry.

### Repair the models

When setup was skipped, failed, or was interrupted, the result holds a `repair_command`. It names the running executable and the same Sidecar root as the server:

```text
'/opt/homebrew/bin/sesame-street-reader' sidecar install --dir '/Users/you/.local/share/sesame-street-reader'
```

On Windows, the command starts with the PowerShell call operator `&`. Setup reports the stage `not_installed` and gives the reason:

```text
Automatic setup is disabled because SESAME_MCP_AUTO_INSTALL selects never.
```

1. Run the `repair_command` in a terminal. It needs network access and several GB.
2. Measure again. A repaired model shows as available only after the worker confirms it.
3. Check that `setup.stage` is `ready`.

| Problem | Fix |
| --- | --- |
| Windows reports a file lock | Close every host that runs the server. Run the command again. |
| Stage `override` | `SESAME_SIDECAR_PYTHON` names a broken interpreter. Fix or unset it. Setup never replaces an override. |
| Stage `failed` or `interrupted` | Run the `repair_command`. Automatic retries stay off. |

For paths, variables, and daemon controls, see [Configure and Troubleshoot Local Analysis](#7-configure-and-troubleshoot-local-analysis). For usage, see the [MCP tools reference](docs/usage.md#mcp).
