# Releasing

[Back to README](../README.md) · [Setup Guide](../SETUP.md)

A release is a merged pull request that carries one release label. No one tags by hand.

## Pick a Label

| Label | Use for | `v0.1.4` becomes |
| --- | --- | --- |
| `release:patch` | Fixes | `v0.1.5` |
| `release:minor` | New features | `v0.2.0` |
| `release:major` | Breaking changes | `v1.0.0` |

- Add exactly one label. Two labels fail the job.
- No label means no release.
- The base is the highest `v*` tag. With no tags it is `v0.0.0`.

## What Happens

```mermaid
flowchart TD
    A[Add a release label] --> B[release-prepare runs]
    B --> C[Bot sets the formula tag on your branch]
    C --> CK[release check builds and tests]
    CK --> D[Review, approve, merge]
    D --> E[release runs]
    E --> F{Formula version is the expected one?}
    F -- no --> G[Job fails. Nothing is released.]
    F -- yes --> H[Build, vet, test]
    H --> W[Build and check the Windows zip]
    W --> AT[Attest the zip and install.ps1]
    AT --> I[Tag and GitHub release]
    I --> K[Formula copied to the tap repo]
    K --> J[Dispatch brew check on macOS]
    J --> S{SCOOP_BUCKET_TOKEN set?}
    S -- yes --> SP[Push the Scoop manifest]
    S -- no --> SK[Warn and skip Scoop]
    SP --> SM[Dispatch windows-release and parity]
    SK --> SM
```

| Step | Workflow | Result |
| --- | --- | --- |
| Before merge | `release-prepare.yml` | A signed bot commit sets `tag:` in `Formula/sesame-street-reader.rb` |
| Before merge | `release.yml` (`check`) | Builds, tests, and checks the Windows **Release Artifact**. Publishes nothing. |
| Before merge | `parity.yml` | Compares all 13 metrics on macOS and Windows when the pull request changes code |
| After merge | `release.yml` | Builds the Windows **Release Artifact** and checks it before anything is published |
| After merge | `release.yml` | Attests the zip and `install.ps1` with `actions/attest-build-provenance` |
| After merge | `release.yml` | The merge commit gets the tag and a release with generated notes |
| After release | `release.yml` | The formula is copied to `AvogadroSG1/homebrew-sesame-street-reader` |
| After release | `brew.yml` | The released formula installs on macOS |
| After release | `release.yml` | The rendered Scoop manifest is pushed to the bucket repo |
| After release | `windows-release.yml` | Smoke-tests the zip, the **Install Script**, and Scoop on Windows |
| After release | `parity.yml` | Compares all 13 metrics on macOS and Windows for the new tag |

The formula pins a git tag, so it needs no checksum. Homebrew reads the version from that tag.

### Release Assets

Each release uploads three assets:

| Asset | Purpose |
| --- | --- |
| `sesame-street-reader_windows_amd64.zip` | The Windows **Release Artifact**: the exe, `LICENSE`, `NOTICE`, and `uv\` with `uv.exe` and its two licences |
| `sesame-street-reader_windows_amd64.zip.sha256` | The zip's hash in `sha256sum` format |
| `install.ps1` | The **Install Script**, copied unchanged from `scripts/install.ps1` |

The pre-publish checks fail the job before upload. They check these things:

- The bundled `uv` zip matches its pinned hash.
- The zip holds exactly six entries.
- The `.sha256` matches the zip.
- The Scoop manifest renders.

## The Release App

`release-prepare.yml` commits the formula with a GitHub App token. That commit starts `ci` and the release check.

| Item | Detail |
| --- | --- |
| App permission | `Contents: read and write` on this repository only |
| Variable | `RELEASE_APP_ID`: the App ID |
| Secret | `RELEASE_APP_PRIVATE_KEY`: the App's private key |
| Not set | The bot commits with `github.token` and warns. Its `ci` and release check runs wait for approval in the Actions tab. |

## The Tap Repo

`brew tap avogadrosg1/sesame-street-reader` clones `AvogadroSG1/homebrew-sesame-street-reader`. Homebrew adds the `homebrew-` prefix.

| Item | Detail |
| --- | --- |
| Source of truth | `Formula/sesame-street-reader.rb` in this repository |
| Copy | `release.yml` writes it to the tap after each release |
| Secret | `HOMEBREW_TAP_TOKEN`: a token with `contents: write` on the tap repo only |
| No secret | The release still succeeds. The job warns and skips the tap. |

Never edit the tap by hand. The next release overwrites it.

## The Scoop Bucket

`scoop bucket add sesame-street-reader https://github.com/AvogadroSG1/scoop-sesame-street-reader` adds the bucket repo.

| Item | Detail |
| --- | --- |
| Source of truth | `packaging/windows/scoop/sesame-street-reader.json` in this repository |
| Copy | `release.yml` fills in the version and hash, then writes `bucket/sesame-street-reader.json` |
| Secret | `SCOOP_BUCKET_TOKEN`: a fine-grained token with `contents: write` on `AvogadroSG1/scoop-sesame-street-reader` only |
| No secret | The release still succeeds. The job warns, skips the bucket, and skips the Scoop smoke job. |
| API error | The job fails loudly. The Windows smoke and parity checks still run. |

The Scoop push is the last publishing step. It runs after the `brew.yml` dispatch, so Scoop never blocks the macOS check.

Never edit the bucket by hand. The next release overwrites it.

## Updating Bundled uv

The zip bundles a pinned `uv.exe`. A release never fetches licences over the network. A wrong hash fails the build.

Bump it in one hand-made pull request:

1. Edit `packaging/windows/uv.env`. Set `UV_VERSION` (`>= 0.6.8`).
2. In the same file, set `UV_ZIP_SHA256`. Use the hash from that uv release's `uv-x86_64-pc-windows-msvc.zip.sha256` asset.
3. Copy `LICENSE-MIT` and `LICENSE-APACHE` from the same uv tag into `packaging/windows/`.
4. Run the check:

```bash
go run ./scripts/release-windows check-uv-pin
```

## Good to Know

- **The bot commit starts checks only through the release App.** Without it, approve the waiting runs by hand.
- **Fork pull requests cannot release.** The bot cannot write to a fork. Release from a branch in this repository.
- **Changed your mind?** Swap the label. The bot sets the formula again.
- **`plugin.json` and `apm.yml` keep their own version.** A release does not change them.
- **Releases are immutable.** You cannot replace an asset after publishing.

## When the Release Job Fails

The usual cause: another release merged first, so your formula names a version that now exists.

The failure is safe. `main` still names a tag that exists, so `brew install` keeps working.

To recover:

1. Open a new pull request from a branch in this repository.
2. Add the release label.
3. Merge it once the bot has set the formula.

### A Published Release Is Broken

You cannot edit an immutable release. Fix the problem on `main`. Then cut a new version with a new labelled pull request.

## Check a Release by Hand

Run these workflows from the Actions tab:

| Workflow | Inputs | Checks |
| --- | --- | --- |
| `brew` | Tick `head` to install the head of `main` | The formula installs on macOS |
| `windows-release` | `tag` (default `latest`); `skip_scoop` (default off) | The zip, `install.ps1`, and Scoop each install on a clean `windows-2025` runner and report all 13 metrics `ok` |
| `parity` | `tag` (empty uses the chosen ref); `full_corpus` (default off) | macOS and Windows give byte-identical `cogload` output |

Each `windows-release` job downloads several GB. A `full_corpus` parity run takes much longer.
