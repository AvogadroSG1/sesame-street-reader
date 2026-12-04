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
    C --> D[Review, approve, merge]
    D --> E[release runs]
    E --> F{Formula version is the expected one?}
    F -- no --> G[Job fails. Nothing is released.]
    F -- yes --> H[Build, vet, test]
    H --> I[Tag and GitHub release]
    I --> K[Formula copied to the tap repo]
    I --> J[brew check on macOS]
```

| Step | Workflow | Result |
| --- | --- | --- |
| Before merge | `release-prepare.yml` | A signed bot commit sets `tag:` in `Formula/sesame-street-reader.rb` |
| After merge | `release.yml` | The merge commit gets the tag and a release with generated notes |
| After release | `release.yml` | The formula is copied to `AvogadroSG1/homebrew-sesame-street-reader` |
| After release | `brew.yml` | The released formula installs on macOS |

The formula pins a git tag, so it needs no checksum. Homebrew reads the version from that tag.

## The Tap Repo

`brew tap avogadrosg1/sesame-street-reader` clones `AvogadroSG1/homebrew-sesame-street-reader`. Homebrew adds the `homebrew-` prefix.

| Item | Detail |
| --- | --- |
| Source of truth | `Formula/sesame-street-reader.rb` in this repository |
| Copy | `release.yml` writes it to the tap after each release |
| Secret | `HOMEBREW_TAP_TOKEN`: a token with `contents: write` on the tap repo only |
| No secret | The release still succeeds. The job warns and skips the tap. |

Never edit the tap by hand. The next release overwrites it.

## Good to Know

- **The bot commit does not re-run `ci`.** It changes one line of the formula.
- **Fork pull requests cannot release.** The bot cannot write to a fork. Release from a branch in this repository.
- **Changed your mind?** Swap the label. The bot sets the formula again.
- **`plugin.json` and `apm.yml` keep their own version.** A release does not change them.

## When the Release Job Fails

The usual cause: another release merged first, so your formula names a version that now exists.

The failure is safe. `main` still names a tag that exists, so `brew install` keeps working.

To recover:

1. Open a new pull request from a branch in this repository.
2. Add the release label.
3. Merge it once the bot has set the formula.

## Check a Release by Hand

Run the `brew` workflow from the Actions tab. Tick `head` to install the head of `main` and not the released version.
