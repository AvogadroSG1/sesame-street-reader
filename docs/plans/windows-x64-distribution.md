# Windows x64 Distribution Parity

This spec defines macOS-equivalent distribution for `sesame-street-reader` on **Windows x64** (`windows/amd64`).

Every labelled release ships a Windows **Release Artifact** and a PowerShell **Install Script**. A Scoop bucket ships beside the **Install Script**. `cogload` reports all thirteen **Cognitive Load Reading and Writing Metrics** with byte-identical outputs on macOS and Windows.

Capitalized domain terms live in `CONTEXT.md`. ADRs `0003` and `0006` receive dated amendments. No ADR 0007 is planned.

## Scope and Standing Constraints

These platform boundaries govern all code, packaging, workflows, and docs in this effort.

| Constraint | Requirement |
| --- | --- |
| Target OS | Windows 10 1809 (build `17763`) or later, and Windows 11, on `windows/amd64`. |
| Shell requirement | The **Install Script** targets **PowerShell 7+** (`pwsh`) only. |
| Privilege model | Both the **Install Script** and Scoop install per user by default. No elevation is required. |
| macOS unchanged | The Homebrew Formula, tap push, `brew.yml`, and `scripts/install.sh` keep their current behavior. |
| Metric parity | All 13 `cogload` metrics MUST stay available with byte-identical `--json` and table outputs. |
| Latency stance | Windows cold-starts the **Sidecar** (~5–8 s per run, up to ~11 s first run). Document latency; never CI-gate it. |
| Doc quality gate | Every edited Markdown file MUST run through `sesame-street-reader cogload` and `cognitive-load-writer`. |

### Out of Scope

| Excluded Area | Reason and Future Starting Point |
| --- | --- |
| Windows ARM64 (`windows/arm64`) | Out of scope for v1. Keep existing ARM64 research links scoped to ARM64 only. |
| Authenticode code signing | Full Smart App Control support requires signing our exe and every wheel PE file. That requires a prebuilt bundle (rejected for v1). |
| Warm Windows **Sidecar** daemon | Latency is accepted for v1, and `CREATE_BREAKAWAY_FROM_JOB` is unreliable in hosted terminals. Future work starts from a Go relay daemon over `go-winio`. |
| WinGet channel | WinGet lacks a post-install hook and requires moderated `winget-pkgs` PRs per release. |
| Windows `mise` and `lefthook` | Developer tooling stays macOS/Linux-only. Windows CI and local contributors run `go test` and `uv run pytest` directly. |
| Codex Desktop bootstrap flow | Owned by a separate effort (`ssr-6qm`). |
| Backslash-as-diagram-arrow parsing | Input-dependent (`internal/cogload/diagrams.go:759`), not host-OS-specific. |
| Changing macOS distribution | Homebrew source builds and `scripts/install.sh` stay untouched. |

## Sidecar Runtime, Paths, and Environment

### Cross-Platform Script Cache (`tunits.py`)

Go previously invoked `python -c <tunits.py>` (~103 KB). That exceeds Windows's 32,767-character command-line limit.

| Rule | Specification |
| --- | --- |
| Cache path | `<cache>/sesame-street-reader/sidecar-script/tunits-<sha256[:12]>.py`. |
| Cache base | Absolute `$XDG_CACHE_HOME` wins; else `os.UserCacheDir()` (`%LOCALAPPDATA%` on Windows). Never use a shared temp dir. |
| Integrity check | Before every launch, compare cached bytes against embedded `tunits.py`. On mismatch or absence, write a temp file in that dir and rename atomically. |
| Scope | Every OS, for both stdio (`sidecar.Start`) and Unix daemon launches. |
| Pruning | No pruning (~103 KB per release) so concurrent upgrades cannot break another binary. Uninstall handles cleanup. |

### Interpreter Lookup and Directory Layout

A single GOOS-selected helper resolves the venv interpreter path. No runtime fallback probes both layouts.

| Concern | Windows (`windows/amd64`) | macOS / Linux (Unchanged) |
| --- | --- | --- |
| Venv interpreter | `.venv\Scripts\python.exe` | `.venv/bin/python` |
| Override precedence | `SESAME_SIDECAR_PYTHON` first, then user root | `SESAME_SIDECAR_PYTHON`, packaged root, user root |
| Packaged root (`cmd.sidecarRoot`) | Empty (unset on Windows builds) | Set via `-ldflags -X` by Homebrew Formula |
| Default **Sidecar** root | Absolute `$XDG_DATA_HOME\sesame-street-reader`, else `%LOCALAPPDATA%\sesame-street-reader` | Absolute `$XDG_DATA_HOME/sesame-street-reader`, else `~/.local/share/sesame-street-reader` |
| User config (`os.UserConfigDir`) | `%APPDATA%\sesame-street-reader` (Preferences & Vocabulary) | `$XDG_CONFIG_HOME` or platform config dir |
| Script cache | `%LOCALAPPDATA%\sesame-street-reader\sidecar-script` (or `$XDG_CACHE_HOME`) | `os.UserCacheDir()/sesame-street-reader/sidecar-script` |

Both `installedSidecarPython` and `sidecar install`'s missing-interpreter error MUST call the GOOS helper.

### Sidecar Environment Provisioning (Windows)

Windows keeps `uv sync --locked --no-dev` at install time, matching ADR 0006. No prebuilt bundle, frozen exe, or wheel redistribution ships.

| Provisioning Rule | Windows Behavior (`GOOS=windows`) | macOS / Linux |
| --- | --- | --- |
| Bundled `uv` lookup | Check `<dir of filepath.EvalSymlinks(os.Executable())>\uv\uv.exe` first (resolving Scoop shims), then `exec.LookPath("uv")`. | `PATH`-only lookup (unchanged). |
| `UV_MANAGED_PYTHON` | `sidecar install` sets `UV_MANAGED_PYTHON=1` (`uv >= 0.6.8`) so uv-managed CPython under `<root>\python` always wins. | Unchanged. |
| `UV_CACHE_DIR` | `sidecar install` sets `<root>\uv-cache` when unset, keeping ~745 MB of wheels inside the **Sidecar** root with NTFS hardlinks. | Unset (unchanged). |
| `SESAME_MODEL_CACHE` | Both `sidecar install` and user-root `resolveSidecarPython()` set `<root>\models` when unset (superseding `ssr-rx6.5` 3b). Skipped when `SESAME_SIDECAR_PYTHON` is set. | Packaged root only (unchanged). |

### Transport, Process Termination, and OTel Recording

Windows v1 ships stdio-only using `internal/sidecar/daemon_other.go`.

- **Daemon env vars:** Windows silently ignores `SESAME_SIDECAR_NO_DAEMON` and `SESAME_SIDECAR_IDLE_TIMEOUT`.
- **Job Object kill:** After starting the child, Windows assigns it to a Job Object with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`. Promote `golang.org/x/sys` to a direct dependency in `go.mod`.
- **Handle lifecycle:** `sidecar.Client` owns the Job Object handle and closes it in `Close()`.
- **Direct-child fallback:** On Job Object creation or assignment failure, kill the direct child instead. Never fail **Sidecar** metrics.
- **OTel boundary:** Keep `internal/sidecar` free of OpenTelemetry imports by exposing `JobFallbackErr() error` on `Client`. `cmd/sidecar.go` records it on `cogload.syntax.start` without failing the span.

### Smart App Control Stance (Windows 11)

One stance covers the whole tool because Smart App Control (SAC) blocks unsigned binaries and wheels alike.

| SAC State (`VerifiedAndReputablePolicyState`) | Support Level | Behavior |
| --- | --- | --- |
| `0` (Off) | Supported | Normal execution. |
| `2` (Evaluation) | Supported | **Install Script** prints a one-line note that Windows may enable SAC later. |
| `1` (On) | Unsupported limitation | **Install Script** warns without prompting and still runs every step. Documented fix: turn SAC off. |

- **Go reactive hint:** On Windows `sidecar install` failure with SAC state `1`, append a one-line hint. Link `https://github.com/AvogadroSG1/sesame-street-reader/blob/main/SETUP.md#smart-app-control`.
- **No `cogload` change:** Existing unavailable reasons and stderr tails already report blocked executables cleanly.
- **No `python.org` workaround:** Signed system Python leaves unsigned wheel DLLs blocked and breaks pinned environments.

## Release Artifact and Release Pipeline

### Release Artifact Contract

The **Release Artifact** is `sesame-street-reader_windows_amd64.zip`, with no version in the filename.

```text
sesame-street-reader_windows_amd64.zip
├── sesame-street-reader.exe
├── LICENSE
├── NOTICE
└── uv\
    ├── uv.exe
    ├── LICENSE-MIT
    └── LICENSE-APACHE
```

Cross-compile command (default `GOAMD64`, unset `cmd.sidecarRoot`):

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath \
  -ldflags "-s -w -X github.com/AvogadroSG1/sesame-street-reader/cmd.version=${TAG#v}"
```

| Contract Item | Specification |
| --- | --- |
| Exact 6 entries | Omit `uvx.exe`, `uvw.exe`, and `VERSIONINFO`. Keep `uv.exe` under `uv\` so `PATH` never shadows a user's `uv`. |
| Bundled `uv` pin | `packaging/windows/uv.env` pins `UV_VERSION` (`>= 0.6.8`) and `UV_ZIP_SHA256` for `uv-x86_64-pc-windows-msvc.zip`. Vendor `LICENSE-MIT` and `LICENSE-APACHE` beside it. |
| Manual `uv` bumps | Update all three files in a hand-made PR. Release builds fail on hash mismatch and never fetch licences over the network. |
| Companion assets | Upload `sesame-street-reader_windows_amd64.zip.sha256` (`sha256sum` format) and unchanged `scripts/install.ps1` as `install.ps1` (no `.sha256`). |
| Attestations | Run `actions/attest-build-provenance` over the zip and `install.ps1`. Add `id-token: write` and `attestations: write`. |
| Immutability | Enable GitHub immutable releases. Fix broken releases by cutting a new version. |

### Release Pipeline Sequence (`release.yml`)

All Windows packaging runs inside the existing Ubuntu `release` job before `gh release create`. Neither GoReleaser nor a Windows build job is added.

```mermaid
flowchart TD
    A["Build & test (existing Linux step)"] --> B["Cross-compile Windows exe + fetch/verify pinned uv"]
    B --> C["Assemble zip + .sha256 + pre-publish checks<br/>(exact 6 entries, hash match, Scoop render)"]
    C --> D["Attest zip + install.ps1<br/>(actions/attest-build-provenance)"]
    D --> E["Single gh release create<br/>(zip, .sha256, install.ps1)"]
    E --> F["Update Homebrew tap + dispatch brew.yml"]
    F --> G{"SCOOP_BUCKET_TOKEN set?"}
    G -->|Yes| H["Push rendered Scoop manifest<br/>(loud failure on API error)"]
    G -->|No| I["Warn and skip Scoop push"]
    H --> J["Dispatch windows-release.yml (skip_scoop=false)<br/>and parity.yml (with tag)"]
    I --> K["Dispatch windows-release.yml (skip_scoop=true)<br/>and parity.yml (with tag)"]
```

- **Reconciled tail order:** The Scoop push is the last *publishing* step. It runs after `brew.yml` dispatch, so Scoop never blocks macOS checks.
- **Post-publish dispatches:** Fire-and-forget dispatches for `windows-release.yml` and `parity.yml` run right after the Scoop step.
- **Missing token handling:** When `SCOOP_BUCKET_TOKEN` is unset, `release.yml` warns and skips the Scoop push. It passes `skip_scoop=true` to `windows-release.yml` so zip and **Install Script** smoke checks still run.

## Install Script Contract (`scripts/install.ps1`)

Users run the **Install Script** from PowerShell 7+:

```powershell
irm https://github.com/AvogadroSG1/sesame-street-reader/releases/latest/download/install.ps1 | iex
```

- **Parameters:** Pass them through `[scriptblock]::Create(...)` or a saved file. `irm | iex` takes none. No environment-variable overrides exist.
- **Session side effect:** Under `iex`, the param block resets `$Version`, `$InstallDir`, `$NoSidecar`, `$BaseUrl`, `$Uninstall`, and `$KeepSidecar` in the caller's session. The script-block form leaves them alone.
- **No stamping:** `install.ps1` is never stamped per release and never saved inside `-InstallDir`.

### Parameter Sets

| Parameter | Set | Default | Behavior |
| --- | --- | --- | --- |
| `-Version` | Install | `latest` | Accepts `latest`, `vX.Y.Z`, or `X.Y.Z`. Normalized to `vX.Y.Z` for GitHub release URLs. |
| `-InstallDir` | Install, Uninstall | `%LOCALAPPDATA%\Programs\sesame-street-reader` | Target binary directory. Never adds `uv\` to `PATH`. |
| `-NoSidecar` | Install | `$false` | Skips `sidecar install` (~1.5 GB download) for metered links and CI smoke tests. |
| `-BaseUrl` | Install | `https://github.com/AvogadroSG1/sesame-street-reader/releases` | Release origin override for mirrors, proxies, and local `HttpListener` CI tests. |
| `-Uninstall` | Uninstall | `$false` | Mutually exclusive with `-Version`, `-NoSidecar`, and `-BaseUrl`. |
| `-KeepSidecar` | Uninstall | `$false` | Preserves the **Sidecar** root and script cache during uninstall. |

- **Latest tag resolution:** Resolve `<BaseUrl>/latest` once via redirect to `.../tag/vX.Y.Z`, then print `Installing vX.Y.Z`.
- **Single-tag fetch:** Download both `<BaseUrl>/download/<tag>/sesame-street-reader_windows_amd64.zip` and `.sha256` from that resolved tag.
- **Mirror trust boundary:** Under `-BaseUrl`, `.sha256` checks mirror integrity only. Document `gh attestation verify` against `AvogadroSG1/sesame-street-reader` for upstream authenticity.

### Install and Upgrade Lifecycle

```mermaid
flowchart TD
    P["Preflight: PS 7+, AMD64, build >= 17763<br/>(warn on SAC 1/2 and elevation)"] --> D["Resolve tag + download zip & .sha256 to temp dir"]
    D --> H["Verify Get-FileHash matches .sha256"]
    H --> S["Sweep stale *.old, stage extract,<br/>rename existing exes to .old, swap with rollback"]
    S --> PATH["Idempotently append -InstallDir to user PATH + $env:Path"]
    PATH --> V["Verify --version == 'sesame-street-reader version X.Y.Z'<br/>+ warn on shadowing PATH copies"]
    V --> NS{"-NoSidecar set?"}
    NS -->|Yes| Done["Finish cleanly"]
    NS -->|No| SC["Run sidecar install"]
    SC -->|Pass| Done
    SC -->|Fail| W["Write-Warning + SAC URL hint if applicable<br/>+ rerun command (finish cleanly)"]
```

Preflight checks run before any download:

| Preflight Check | Failure / Warning Condition | Action |
| --- | --- | --- |
| PowerShell version | Below `7` (runtime check; `#Requires` fails under `iex`) | `throw` |
| OS architecture | Not AMD64 | `throw` |
| Windows build | Below `17763` (1809) | `throw` |
| Smart App Control | State `1` (On) or `2` (Evaluation) | Warn on `1`, one-line note on `2`; never prompt; continue |
| Elevation | Running elevated | Warn naming resolved user account profile; continue |

Locked executable swap on upgrade (re-running `install.ps1` upgrades in place):

1. Sweep stale `*.old` files in `<InstallDir>` and `<InstallDir>\uv\`.
2. Extract the verified zip into a temporary directory.
3. For each existing exe (`sesame-street-reader.exe`, `uv\uv.exe`), rename it to `<name>.old` (or `<name>.<8hex>.old` if locked).
4. Copy the staged exe into place. Restore `.old` before throwing on copy failure.
5. Overwrite the four licence files normally. Keep `.old` until `--version` passes, then best-effort delete it. A failed check restores `.old`.

Post-install verification and error handling:

| Step | Contract |
| --- | --- |
| `PATH` update | Append `-InstallDir` to user `PATH` (case- and trailing-slash-insensitive) and `$env:Path`. Never add `uv\`. |
| Version check | Assert `--version` equals `sesame-street-reader version <X.Y.Z>` (no `v` prefix). Append the GitHub SAC URL on Application Control errors. |
| Shadow check | Run `Get-Command sesame-street-reader -All`. Warn with both paths and the winner when another copy exists, then continue. |
| Binary errors | Throw only on binary steps (preflight through `--version`). Never call `exit`, which closes an `iex` host. |
| Sidecar failure | Call `Write-Warning`, add the SAC hint when applicable, print the rerun command, note 6 **Sidecar** unavailable / 7 pure-Go working, and finish cleanly. |

### Uninstall Lifecycle (`-Uninstall`)

```mermaid
flowchart TD
    U1["Preflight: PS 7+ (warn on elevation)<br/>Skip network and SAC checks"] --> U2["Delete 6 release files + *.old;<br/>remove uv/ and -InstallDir if empty"]
    U2 --> U3["Strip -InstallDir from user PATH + $env:Path"]
    U3 --> U4{"Another copy on PATH<br/>or -KeepSidecar?"}
    U4 -->|Yes| U5["Warn if another copy found;<br/>keep Sidecar root & script cache"]
    U4 -->|No| U6["Delete Sidecar root & script cache<br/>(never external UV_CACHE_DIR)"]
    U5 --> U7["Preserve %APPDATA%/sesame-street-reader<br/>and print its path"]
    U6 --> U7
```

| Uninstall Aspect | Contract |
| --- | --- |
| Shared-dir safety | Delete only the 6 release files plus `*.old` in `<InstallDir>` and `<InstallDir>\uv\`. Remove folders only when empty. |
| `PATH` cleanup | Strip `-InstallDir` from user `PATH` (case- and trailing-slash-insensitive) and `$env:Path`. Never touch machine `PATH`. |
| Sidecar coexistence | After updating `$env:Path`, check `Get-Command sesame-street-reader -All`. Keep **Sidecar** data if another copy remains or `-KeepSidecar` is set. |
| Go path parity | Validate `XDG_DATA_HOME` and `XDG_CACHE_HOME` with `[System.IO.Path]::IsPathFullyQualified(...)` to match Go `filepath.IsAbs`. Never delete an external `UV_CACHE_DIR`. |
| User config | Always preserve `%APPDATA%\sesame-street-reader` and print its path. |
| Idempotency & locks | Missing files, `PATH` entries, or folders succeed as no-ops. Locked files report the path and `throw`. |

## Scoop Bucket Channel

Scoop is the sole v1 package-manager channel. The **Install Script** leads in `README.md` and `SETUP.md`; Scoop appears second.

| Element | Specification |
| --- | --- |
| Bucket repo | `AvogadroSG1/scoop-sesame-street-reader`, manifest at `bucket/sesame-street-reader.json`. |
| User commands | `scoop bucket add sesame-street-reader https://github.com/AvogadroSG1/scoop-sesame-street-reader` then `scoop install sesame-street-reader`. |
| Source of truth | Committed template at `packaging/windows/scoop/sesame-street-reader.json` with version and SHA-256 placeholders. Never edit the bucket by hand. |
| Publishing | `release.yml` renders the template from the tag (`releases/download/v$version/sesame-street-reader_windows_amd64.zip`) and `.sha256`, then PUTs via `SCOOP_BUCKET_TOKEN` (`contents: write` on bucket repo only). |
| Manifest shape | `architecture.64bit` only (`url`, `hash`). `bin` exposes only `sesame-street-reader.exe` (`uv\` stays in the app folder with no shim). No `persist`. |
| `post_install` | Runs `sesame-street-reader sidecar install` on every install and update. Checks `$LASTEXITCODE`; on failure, warns with retry command and does not throw. Under `--global` (`$global` true), skips `sidecar install` and instructs each user to run it once. |
| Upgrade & uninstall | Accept Scoop's native running-process skip on `scoop update`. `scoop uninstall` leaves `%LOCALAPPDATA%\sesame-street-reader` behind. Manifest `notes` document `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\sesame-street-reader"`. |

## CI, Parity, and Release Verification Gates

### PR and Push CI (`ci.yml`)

Add a required `windows-2025` job alongside `ubuntu-latest`. Use `actions/setup-go` and `astral-sh/setup-uv` directly with uv and model caching. Keep `gofmt`, `golangci-lint`, `govulncheck`, and `gremlins` Ubuntu-only.

| Runner | Added Checks |
| --- | --- |
| `ubuntu-latest` | 1. Fast FMA assembly guard (`go build -gcflags=-S` on `internal/cogload` and `internal/textstat` for `GOARCH=arm64` and `GOARCH=amd64 GOAMD64=v3`; fail on `FMADDD`/`FMSUBD`/`FNMADDD`/`FNMSUBD`/`VFMADD`/`VFMSUB`).<br>2. Unit test for Scoop manifest template rendering. |
| `windows-2025` | 1. **Go unit tests** (`go test -count=1` excluding `features/`): includes `//go:build windows` Job Object grandchild-termination guard (helper-process fake re-running `os.Args[0]`, both PIDs gone after `Close`), direct-child fallback test, `UV_CACHE_DIR` default/override test in `cmd/sidecar_install_test.go`, and Windows preferences/vocabulary discovery.<br>2. **Sidecar pytest** (`uv run --project sidecar pytest sidecar/tests`): skip `test_daemon_contract.py` (module-level `skipif`) and `--serve-unix` tests in `test_tunits.py` on `win32`.<br>3. **BDD** (`go test -count=1 -run TestFeatures ./features/`): all 23 `.feature` files, skipping `TestDiagrammableBenchmarkHardGatesAndCalibration`. Fix `features/bdd_test.go` for `.exe`, GOOS `.venv\Scripts\python.exe`, `USERPROFILE` beside `HOME`, and isolated `XDG_CACHE_HOME`.<br>4. **Fast local `pwsh` tests** (no 1.5 GB download): `install.ps1` against a local `HttpListener` via `-BaseUrl` (preflight, tampered `.sha256`, `-NoSidecar` + `--version`, idempotent `PATH`, failing `sidecar install` warning, locked-exe `.old` swap + sweep, `-Uninstall` including absolute `XDG_DATA_HOME`/`XDG_CACHE_HOME`, shared dir, `-KeepSidecar`, shadowing copy, `%APPDATA%` preservation, idempotency), plus local rendered Scoop manifest checks (`--global` skip and failing `sidecar install` warning). |

Existing Unix-only Go build tags (`features/daemon_contract_test.go`, `features/bdd_daemon_unix_test.go`, `internal/sidecar/daemon*_test.go`, `internal/preferences/{discovery_unix,read_unix,read_fifo}_test.go`) remain unchanged.

### Cross-Platform Parity Gate (`.github/workflows/parity.yml`)

| Gate Property | Specification |
| --- | --- |
| Matrix | `macos-15` (`arm64`) and `windows-2025` (`amd64`). |
| Triggers | Push to `main`, `release.yml` dispatch (with tag), and `workflow_dispatch` (optional `tag`, `full_corpus: false`). Pull requests to `main` run it when they change Go code, `go.mod`, `go.sum`, `sidecar/`, `internal/`, `testdata/parity/`, `scripts/parity/`, or the workflow. |
| ARM64 golden | The `macos-15` leg fails unless `runner.arch` is `ARM64`. It then runs `go test ./internal/textstat` (the `ssr-z9y` golden) before capture. |
| Prerequisites | Bug fixes `ssr-z9y` (FMA float drift) and `ssr-4tq` (`path.Join` for built-in vocabulary) MUST land first. |
| Corpus | Checked-in manifest of ~8–10 docs covering all 13 metrics, diagrammable prose, `.xx5` rounding (such as `SETUP.md`), and a synthetic 2-level folder cascade (**User Preferences**, **Project Config**, all three **Vocabulary Set** layers). On `windows-2025`, also run a CRLF copy against LF. `full_corpus: true` runs the ~91-doc corpus on demand. |
| Strict diff | Every doc MUST report `status == "ok"` for all 13 metrics on both OSes. Both `--json` and human tables MUST be byte-identical after normalizing only host user/project config directory prefixes. Built-in `built-in/<name>.toml` paths, floats, and table digits are never normalized. |

### Post-Release Smoke Verification (`.github/workflows/windows-release.yml`)

`release.yml` or manual `workflow_dispatch` triggers this workflow (`tag` defaults to `latest`; `skip_scoop` defaults to `false`). Three parallel jobs run on clean `windows-2025` runners.

| Job | Verification Steps |
| --- | --- |
| `artifact` | Download published `.zip` and `.sha256`, verify hash, extract, assert `--version` matches `sesame-street-reader version <X.Y.Z>`, assert `uv\uv.exe --version >= 0.6.8`, strip any preinstalled `uv` from `PATH`, run `sidecar install`, assert `cogload --json README.md` reports all 13 metrics `status == "ok"`. |
| `install-script` | Run published `install.ps1` end-to-end without `-NoSidecar`, verify `--version`, verify user `PATH` contains `-InstallDir` and never `uv\`, assert `cogload --json README.md` reports all 13 metrics `status == "ok"`. |
| `scoop` | Skipped only if `skip_scoop == true`. Run `scoop bucket add` and `scoop install sesame-street-reader`, verify `--version` through the shim, verify `post_install` provisioned the **Sidecar**, assert `cogload --json README.md` reports all 13 metrics `status == "ok"`. |

## Documentation, ADRs, Glossary, and Skill Manifest

`CONTEXT.md` and its two tracked glossary mirrors (`skills/` and `.agents/skills/`) update with this spec. `AGENTS.md` adds this spec row too.

The remaining 9-file documentation manifest from `ssr-rx6.14` lands in Slice 6:

| File | Scope of Updates |
| --- | --- |
| `README.md` | Lean symmetric Quick start (macOS Homebrew + Windows PowerShell 7+ `irm \| iex` + `--version`) linking `SETUP.md` for Scoop, pinning, `-Uninstall`, attestation, SAC, paths, and latency. |
| `SETUP.md` | Single home for Windows install (`install.ps1` first with parameters, `-BaseUrl` trust boundary, `gh attestation verify`, `.old` upgrade, `-Uninstall`; Scoop second with `--global` and `Remove-Item` cleanup), Section 4/5/6 Windows updates, Section 7 paths/env vars (`XDG_CACHE_HOME`, `UV_CACHE_DIR`, `UV_MANAGED_PYTHON`, bundled `uv`), Unix-only daemon notes, and `### Smart App Control` (`#smart-app-control`). |
| `docs/usage.md` | Command-reference notes only (`cogload` latency, `preferences` `%APPDATA%` example, `sidecar install` Windows paths/env/bundled `uv`). |
| `docs/releasing.md` | Unified runbook updated in place: Mermaid flowchart, step table, `## The Scoop Bucket`, `## Updating Bundled uv`, immutable release recovery, and manual `windows-release.yml` / `parity.yml` verification. |
| `docs/adr/0003-sidecar-unix-socket-daemon.md` | Dated `## Amendment`: Windows stdio fallback, Unix-only 75% target, ignored daemon env vars, cross-platform hashed `tunits.py` cache file. |
| `docs/adr/0006-self-provisioning-sidecar-and-homebrew-formula.md` | Dated `## Amendment`: Windows per-user root, unset `sidecarRoot`, `.venv\Scripts\python.exe`, bundled `uv\uv.exe`, `SESAME_MODEL_CACHE`, `UV_MANAGED_PYTHON=1`, `UV_CACHE_DIR`, and `install.ps1`/Scoop `post_install`. |
| `AGENTS.md` | Package Map (`packaging/windows/`, `scripts/install.ps1`), Releases pattern, Verification pattern (`windows-2025` CI, `parity.yml`, Unix-only `mise`/`lefthook`). |
| `skills/cognitive-load-writer/SKILL.md` and `.agents/skills/cognitive-load-writer/SKILL.md` | 1-line line-94 update in both tracked copies adding Windows `install.ps1`/Scoop. Keep `plugin.json` and `apm.yml` at `0.1.0`. |

**Explicitly untouched:** ADRs `0001`, `0002`, `0004`, `0005`; no ADR 0007; `docs/documentation-quality.md`.

## Ordered Implementation Slices

Split work into seven ordered slices (Slices 0–6). Complete the external checklist before the first Windows release.

```mermaid
flowchart LR
    S0["Slice 0: Parity bugs<br/>(ssr-z9y, ssr-4tq)"] --> S3["Slice 3: Cross-OS parity<br/>(parity.yml + corpus)"]
    S1["Slice 1: Windows Go runtime<br/>(script cache, Job Object, env, uv, SAC)"] --> S2["Slice 2: Windows CI & BDD<br/>(ci.yml windows-2025)"]
    S1 --> S3
    S1 --> S4["Slice 4: Installer & packaging<br/>(uv.env, Scoop template, install.ps1)"]
    S2 --> S4
    S3 --> S5["Slice 5: Release & smoke<br/>(release.yml, windows-release.yml)"]
    S4 --> S5
    Ext["External setup<br/>(Scoop repo, secret, immutable releases)"] -.-> S5
    S5 --> S6["Slice 6: Docs, ADRs & skill<br/>(9-file manifest + cogload)"]
```

| Slice | Scope | Depends On | Primary Verification |
| --- | --- | --- | --- |
| **0. Parity bugs** | Fix `ssr-z9y` (explicit `float64(...)` against FMA fusion + Ubuntu `-gcflags=-S` guard) and `ssr-4tq` (`path.Join` for built-in vocabulary). | None (parallel) | `go test ./internal/...` + `-gcflags=-S` FMA check |
| **1. Windows Go runtime** | Cross-platform hashed `tunits.py` cache; Windows Job Object + `JobFallbackErr()` OTel recording (`golang.org/x/sys` direct dep) + helper-process guard test; GOOS venv helper; Windows `%LOCALAPPDATA%` root; `SESAME_MODEL_CACHE`; `UV_MANAGED_PYTHON=1`; `UV_CACHE_DIR`; bundled `uv\uv.exe` lookup; Windows `sidecar install` SAC hint. | None | `mise run ci` + `GOOS=windows GOARCH=amd64 go test -c ./...` |
| **2. Windows CI & BDD** | Required `windows-2025` job in `ci.yml`, pytest `win32` daemon skips, `features/bdd_test.go` Windows portability + all 23 `.feature` files (skipping calibration benchmark). | Slice 1 | Green `windows-2025` and `ubuntu-latest` CI runs |
| **3. Cross-OS parity gate** | Checked-in ~8–10 doc parity manifest, synthetic 2-level folder cascade, CRLF check, and `.github/workflows/parity.yml`. | Slices 0, 1 | Green `parity.yml` (`macos-15` vs `windows-2025`, 0 diffs) |
| **4. Installer & packaging** | `packaging/windows/uv.env` + vendored `uv` licences, Scoop manifest template + Ubuntu render unit test, `scripts/install.ps1` (install, `-BaseUrl`, `.old` swap, `-Uninstall`), fast `pwsh` edge-case tests in `ci.yml`. | Slices 1, 2 | Green `windows-2025` `pwsh` suite + Ubuntu template test |
| **5. Release & smoke** | `release.yml` Windows cross-compile/verify/attest/upload/Scoop/dispatch and `.github/workflows/windows-release.yml` (3 parallel jobs). **Hard constraint:** `scripts/install.ps1` (Slice 4) MUST land with or before `release.yml` upload. | Slices 3, 4 | Pre-publish checks + post-release `windows-release.yml` + `parity.yml` |
| **6. Docs, ADRs & skill** | Locked 9-file manifest from `ssr-rx6.14` (`README.md`, `SETUP.md`, `docs/usage.md`, `docs/releasing.md`, ADRs `0003`/`0006`, `AGENTS.md`, both `SKILL.md` copies). | Slice 5 | `sesame-street-reader cogload` + `cognitive-load-writer` on every file |

### External Setup Checklist (Before First Windows Release)

Complete these one-time repository settings before merging the first labelled Windows release PR:

1. Create `AvogadroSG1/scoop-sesame-street-reader` with an initial `bucket/` directory.
2. Create a fine-grained PAT (`contents: write` on `AvogadroSG1/scoop-sesame-street-reader` only) and save it as `SCOOP_BUCKET_TOKEN` in this repository's Actions secrets.
3. Enable **Immutable releases** in this repository's GitHub settings.
4. Add the `windows-2025` CI job to branch protection required status checks once Slice 2 lands.
5. Create a GitHub App with only `Contents: Read and write`, installed on this repository only. Save its Client ID as the `RELEASE_APP_CLIENT_ID` variable and its private key as the `RELEASE_APP_PRIVATE_KEY` secret. See `docs/releasing.md#the-release-app`.

### First Windows Release

`v0.1.0` has no Windows assets, and it stays that way. GitHub would still let us upload to it, but its tag predates the Windows code. A zip added now would not match the tagged source, and `release.yml` could not attest it.

| Decision | Choice |
| --- | --- |
| Version | `release:minor`. The first Windows release is `v0.2.0`. |
| Vehicle | The PR that merges the Windows work carries the label. It never merges to `main` unlabelled, because README's `irm \| iex` would return 404 until a release ships. |
| Failure after release | Cut `v0.2.1`. Never edit `v0.2.0`. |

Gates before the release PR merges:

1. The External Setup Checklist above, including immutable releases.
2. Smart App Control states `1` and `2` on a real Windows x64 machine.
3. The `ci` Install Script job passes on `windows-2025`.
4. The `release.yml` `check` job passes on the release PR after release-prepare's formula commit.
5. The PR's `parity.yml` run passes, macOS against Windows, including the `ssr-z9y` golden on ARM64.

Checks on `v0.2.0` after it publishes:

- `windows-release.yml` passes all three jobs.
- The Scoop shim prints the right `--version`.
