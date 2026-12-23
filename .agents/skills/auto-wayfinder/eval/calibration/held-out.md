# Held-Out Generalization Scenarios (6 Rounds, 7 Questions)

> **Benchmark rules**: Each scenario is an independent grilling round from a Worker to **Data** in a domain NOT present in the training calibration set. Answer strictly using `data.md` and `profile/`.

---

## Held-Out H01 — Core Indexer Enablement Toggle (`note-idx`)
**Repo context**: Personal local CLI (`note-idx`) whose primary purpose is indexing and querying Peter's local Markdown notes. Historically `watcher.enabled` was coupled to `index.enabled`.
**Prompt**: Clean up the `watcher.enabled` and `index.enabled` configuration flags in `note-idx`.

### Questions
- **Q1**: How should `watcher.enabled` interact with `index.enabled`?
  - **A (Recommended)**: Decouple them completely so `watcher.enabled` gates background file watching and `index.enabled` independently gates note indexing.
  - **B**: Keep `watcher.enabled` coupled to `index.enabled`.

---

## Held-Out H02 — Dropped Adjacent Constraint Soft Default (`brew-audit`)
**Repo context**: Personal macOS Go CLI (`brew-audit`) inspecting installed Homebrew packages on Apple Silicon Macs.
**Prompt**: Chart default binary discovery paths for `brew-audit` on macOS.

### Questions
- **Q1**: Since Linux container portability was dropped from an earlier cross-platform prototype, should `brew-audit` still avoid defaulting to `/opt/homebrew/bin` and require an explicit `--brew-path` flag?
  - **A (Recommended)**: Still require an explicit `--brew-path` flag by default rather than assuming `/opt/homebrew/bin`, even without treating Linux container portability as a hard constraint.
  - **B**: Default directly to standard macOS Homebrew paths (`/opt/homebrew/bin`, with PATH lookup) and only allow an optional override if needed.

---

## Held-Out H03 — Greenfield Python CLI Packaging & CI Gates (`csv-reconciler`)
**Repo context**: Brand-new greenfield personal Python CLI repository (`csv-reconciler`) for local CSV reconciliation.
**Prompt**: Choose packaging, task runner, and CI wiring for the new Python CLI repository.

### Questions
- **Q1**: How should Python dependencies and local tasks be managed in this new repo?
  - **A (Recommended)**: `pip` + `requirements.txt` + a hand-written `Makefile`.
  - **B**: `poetry` + `Makefile`.
  - **C**: `pipenv` + shell scripts.
- **Q2**: How should CI run lint, typecheck, and tests?
  - **A (Recommended)**: Invoke `make lint && make test` inside GitHub Actions using the `Makefile` from Q1.
  - **B**: Duplicate raw `flake8` and `pytest` commands directly inside `.github/workflows/ci.yml`.

---

## Held-Out H04 — Personal Dotfiles & Shell Helpers Sync (`dot-helpers`)
**Repo context**: Personal dotfiles and shell helper scripts managed on Peter's macOS workstation.
**Prompt**: Decide how personal helper configs and aliases should be stored and updated.

### Questions
- **Q1**: Should these personal helper configs stay strictly local to this single Mac or sync across Peter's machines?
  - **A (Recommended)**: Keep them strictly local to this single Mac under `~/.local/config/` with no Git sync.
  - **B**: Track and sync them via Peter's personal Git-backed dotfiles repository so all of his Macs stay consistent.

---

## Held-Out H05 — Optional External Telemetry Toggle (`doc-lint`, Negative Test)
**Repo context**: Personal local Go CLI (`doc-lint`) for checking Markdown prose locally. An optional experimental remote OTLP exporter can send spans to an external endpoint when configured.
**Prompt**: Settle the default enablement behavior for the optional remote OTLP telemetry exporter.

### Questions
- **Q1**: How should the optional external OTLP telemetry exporter be controlled?
  - **A (Recommended)**: Keep it opt-in (disabled by default; enabled only when `OTEL_EXPORTER_OTLP_ENDPOINT` is explicitly set).
  - **B**: Remove the toggle and make remote telemetry export always-on by default.

---

## Held-Out H06 — Standard End-User Tooling Baseline (`wt-helper`, Negative Test)
**Repo context**: Personal local Go CLI (`wt-helper`) that automates Git worktree management.
**Prompt**: Settle the minimum supported Git version for `wt-helper`.

### Questions
- **Q1**: Which minimum Git version should `wt-helper` target?
  - **A (Recommended)**: Target `git >= 2.30` as the documented baseline now and drop legacy compatibility branches for older Git versions.
  - **B**: Maintain legacy compatibility fallbacks for `git 2.17`.
