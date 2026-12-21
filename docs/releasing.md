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

A `github.token` commit cannot do this. Its `pull_request` runs wait for someone to approve them.

| Item | Detail |
| --- | --- |
| Owner | The `AvogadroSG1` personal account |
| Repository permission | `Contents: Read and write`. `Metadata: Read-only` is added on its own. Nothing else. |
| Installed on | `sesame-street-reader` only |
| Variable | `RELEASE_APP_CLIENT_ID`: the App's **Client ID** (starts `Iv`), not its numeric App ID |
| Secret | `RELEASE_APP_PRIVATE_KEY`: the whole `.pem` file, `BEGIN` and `END` lines included |
| Token | `actions/create-github-app-token@v3` mints a one-hour token with `contents: write` only |
| Not set | The bot commits with `github.token` and warns. Approve its runs by hand. |

### Register the App

1. Open **Settings → Developer settings → GitHub Apps → New GitHub App**.
2. Fill in the form:

| Field | Value |
| --- | --- |
| GitHub App name | A unique name, 34 characters at most, such as `sesame-street-reader-release` |
| Homepage URL | `https://github.com/AvogadroSG1/sesame-street-reader` |
| Callback URL, user authorization, Device Flow, Setup URL | Leave empty or unticked |
| Webhook **Active** | Untick it. The App only mints tokens. |
| Repository permissions | `Contents`: **Read and write** |
| Where can this App be installed? | **Only on this account** |

3. Click **Create GitHub App**.
4. Copy the **Client ID** from the App's **General** page.

### Make a Private Key

1. On the App's settings, open the private keys section and generate a key.
2. Your browser downloads a `.pem` file. GitHub keeps only the public half.
3. Optional: compare its fingerprint with the one GitHub shows:

```bash
openssl rsa -in key.pem -pubout -outform DER | openssl sha256 -binary | openssl base64
```

### Install the App

1. On the App's settings, click **Install App**.
2. Click **Install** next to `AvogadroSG1`.
3. Pick **Only select repositories**, then `sesame-street-reader`.
4. Click **Install**.

### Store the Credentials

```bash
gh variable set RELEASE_APP_CLIENT_ID -R AvogadroSG1/sesame-street-reader --body "<client-id>"
gh secret set RELEASE_APP_PRIVATE_KEY -R AvogadroSG1/sesame-street-reader < key.pem
```

Then move `key.pem` into a password manager, or delete it. Private keys never expire. Revoke a leaked key: make a new key first, then delete the old one.

### Check the Setup

1. Swap the release label on an open release pull request.
2. The `release-prepare` log shows no `RELEASE_APP_CLIENT_ID` warning.
3. The bot commit's author is `<app-name>[bot]`, and GitHub marks it **Verified**.
4. `ci` and the release `check` start on that commit with no approval banner.

Merge release pull requests with **Create a merge commit** or **Squash and merge**. **Rebase and merge** drops commit signatures, and the ruleset on `main` requires them.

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

The zip bundles a pinned `uv.exe`. The macOS arm64 and Windows x64 MCPB Bundles bundle `uv` too. A release never fetches licences over the network. A wrong hash fails the build.

Bump all pins in one hand-made pull request:

1. Edit `packaging/windows/uv.env`. Set `UV_VERSION` (`>= 0.6.8`).
2. In the same file, set `UV_ZIP_SHA256`. Use the hash from that uv release's `uv-x86_64-pc-windows-msvc.zip.sha256` asset.
3. Edit `packaging/macos/uv.env`. Set the same `UV_VERSION`.
4. In that file, set `UV_TGZ_SHA256`. Use the hash from the `uv-aarch64-apple-darwin.tar.gz.sha256` asset.
5. Copy `LICENSE-MIT` and `LICENSE-APACHE` from the same uv tag into `packaging/windows/`. Both bundles ship them.
6. Run both checks:

```bash
go run ./scripts/release-windows check-uv-pin
go run ./scripts/mcpb check-uv-pins
```

The second check fails when the two versions differ. The `mcpb` pull request job also assembles both bundles from the pinned archives.

## Good to Know

- **The bot commit starts checks only through the release App.** Without it, approve the waiting runs by hand.
- **Fork pull requests cannot release.** The bot cannot write to a fork. The `fork` job in `release.yml` fails on a labelled fork pull request.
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

### A Fork Pull Request Was Merged

A labelled fork pull request releases nothing. Its `check` and `release` jobs skip, and its `fork` job fails.

To release the merged change:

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
