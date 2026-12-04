# ADR 0006: Self-Provisioning Sidecar and Homebrew Formula

- Status: Accepted
- Date: 2026-12-04

## Context and Problem Statement

Installing `sesame-street-reader` needed a source checkout and `mise run install`. There was no package, no release tooling, and no version string.

The Go binary already embeds the **Sidecar** script. The Python environment and its models stay outside it. They take several GB, so they cannot ship inside one executable. ADR 0002 also keeps models out of the Go binary.

Users want one `brew install` that leaves all thirteen metrics working.

## Decision Drivers

- **One install command.** No clone and no `mise` for ordinary use.
- **Same pinned versions.** The package must use the committed `uv.lock` and model revisions.
- **Measurement never downloads.** ADR 0002 keeps `cogload` offline.
- **Pure-Go metrics never depend on Python.** A failed Sidecar install must leave them working.
- **No signing work.** A Formula builds from source, so Gatekeeper does not quarantine it.

## Considered Options

| Option | Result |
| --- | --- |
| Embed Python, wheels, and models in the binary | Rejected. The file would pass 3 GB. |
| Formula builds the venv in Ruby | Rejected. The install logic would work only through Homebrew. |
| Prebuilt frozen Sidecar archive per platform | Rejected. It needs a release matrix and very large assets. |
| Port inference to ONNX Runtime in Go | Rejected. It needs cgo and risks changing metric values. |
| Binary provisions its own Sidecar | Chosen. |

## Decision Outcome

Chosen option: the binary provisions its own Sidecar, and a Homebrew Formula in this repository runs that step.

```mermaid
flowchart LR
    A[brew install] --> B[go build with ldflags]
    B --> C[post_install runs sidecar install]
    C --> D[uv sync --locked]
    D --> E[prefetch pinned models]
    E --> F[all 13 metrics]
```

| Rule | Behavior |
| --- | --- |
| **Embedded project** | `sidecar/embed.go` embeds `pyproject.toml`, `uv.lock`, `.python-version`, and `prefetch_gliner.py`. |
| **Command** | `sesame-street-reader sidecar install [--dir <dir>]` writes those files to `<dir>/sidecar`, runs `uv sync --locked --no-dev`, then runs the prefetch script. It is the only command that downloads. |
| **Requirement** | `uv` MUST be on `PATH`. A missing `uv` exits `1` with a hint. |
| **Install root** | `--dir`, else the packaged root, else `<data dir>/sesame-street-reader`. |
| **Packaged root** | A package sets `cmd.sidecarRoot` with `-ldflags -X`. The Formula uses `$(brew --prefix)/var/sesame-street-reader`. |
| **Interpreter lookup** | `SESAME_SIDECAR_PYTHON`, then the packaged root, then the user-level root. |
| **Model cache** | A packaged Sidecar keeps models in `<root>/models`. The CLI sets `SESAME_MODEL_CACHE` to that path unless it is already set. |
| **Python location** | `UV_PYTHON_INSTALL_DIR` is `<root>/python`, so the venv does not point into a home directory. |
| **Version** | `cmd.version` is set with `-ldflags -X` and shown by `--version`. A plain build reports `dev`. |
| **Formula** | `Formula/sesame-street-reader.rb` builds from source, depends on `uv`, and runs `sidecar install` in `post_install`. |
| **Tap** | `release.yml` copies the Formula to `AvogadroSG1/homebrew-sesame-street-reader`. Homebrew maps `brew tap avogadrosg1/sesame-street-reader` to that repo, so no URL is needed. |

## Consequences

- **Positive:** One command installs the CLI and the Sidecar on macOS and Linux.
- **Positive:** `scripts/install.sh` and the Formula share one provisioning path.
- **Positive:** The venv lives under `var`, so `brew upgrade` re-syncs it and does not download it again.
- **Negative:** `brew install` takes minutes and several GB.
- **Negative:** `brew uninstall` leaves the Sidecar directory behind. The Formula caveats say so.
- **Positive:** The Formula pins a git tag, so a release needs no checksum. `docs/releasing.md` describes the label-driven release flow.
- **Negative:** `SIDECAR_VENV` is gone from `scripts/install.sh`. `SIDECAR_ROOT` replaces it.
- **Negative:** The tap lives in a second repo. Release needs the `HOMEBREW_TAP_TOKEN` secret to update it.
- **Risk:** Homebrew's `post_install` sandbox could block the download. The seven pure-Go metrics still work, and the user can run `sidecar install` by hand.

## Links

- `docs/adr/0001-python-sidecar-for-syntax-metrics.md`
- `docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`
- `docs/research/code-signing-and-corporate-install-trust.md`
- `Formula/sesame-street-reader.rb`
- `docs/releasing.md`
