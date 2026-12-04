# Windows package channels: Scoop bucket vs. WinGet

**Reader Takeaway: A Scoop bucket we own is the closest match to our Homebrew tap. We control the repo, a token-pushed JSON manifest updates instantly, and `post_install` can run `sidecar install`. WinGet has no post-install hook. Its updates go through a reviewed PR to `microsoft/winget-pkgs`. A WinGet user must run `sidecar install` by hand, or the CLI must self-provision on first use.**

## Bottom Line

- Pick **Scoop** to mirror the tap plus `post_install` pattern.
- Add **WinGet** later for reach. It needs a first-run or manual `sidecar install` step.
- Neither channel needs code signing. Unsigned binaries still trigger SmartScreen and Defender checks.

## Comparison

| Question | Scoop (own bucket) | WinGet (winget-pkgs) |
|---|---|---|
| 1. Manifest | One JSON file, e.g. `bucket/sesame-street-reader.json`. Fields: `version`, `architecture.64bit.url`, `hash`, `bin`. A zip or bare exe both work. [App Manifests][scoop-manifest] | Three YAML files: version, defaultLocale, installer. Use `InstallerType: zip` with `NestedInstallerType: portable` and `NestedInstallerFiles`. Or use `portable` for a bare exe. [Manifest schema][winget-schema], [portable support][winget-portable] |
| 2. Post-install hook | Yes. `post_install` runs PowerShell lines after extraction. It can call `sidecar install`. It runs in the user's console, so progress shows live. A thrown error fails the install. [INFERENCE] Exit codes of native commands need an explicit check to fail. [App Manifests][scoop-manifest] | No. The manifest has no script hook. Portable packages only copy files and add a link. The user must run `sidecar install` themselves, or the CLI must provision on first run. [Manifest schema][winget-schema] |
| 3. Data and PATH | Apps live in `~\scoop\apps\<app>\<version>`, with a `current` junction. `persist` keeps listed dirs in `~\scoop\persist\<app>` across upgrades. Scoop puts shims in `~\scoop\shims`, which is on the user PATH. [App Manifests][scoop-manifest] | Portable files go under `%LOCALAPPDATA%\Microsoft\WinGet\Packages\<id>`. A symlink lands in `%LOCALAPPDATA%\Microsoft\WinGet\Links`, which goes on PATH. A machine-scope install uses Program Files paths. It has no persist feature. Data must live outside the package dir. [Portable support][winget-portable] |
| 4. Automated publishing | Push the manifest to our bucket with a PAT or deploy key, like the tap. Or let `checkver` plus `autoupdate` and Scoop's Excavator action bump it on a schedule. No review. Live as soon as pushed. [Autoupdate][scoop-autoupdate], [Excavator][scoop-excavator] | A bot opens a PR on `microsoft/winget-pkgs`. Tools: `wingetcreate update --submit`, Komac, or the `vedantmgoyal9/winget-releaser` action. Each needs a classic PAT with `public_repo` and a fork. The first submission needs a manual PR. Validation pipeline plus moderator review take hours to days. [INFERENCE] Updates from verified publishers often merge within a day. [wingetcreate][wingetcreate], [Komac][komac], [winget-releaser][releaser] |
| 5. Upgrade and uninstall | `scoop update` extracts a new version dir and moves `current`. A running exe blocks the update. Scoop warns and asks you to close it. `scoop uninstall` removes the app. `persist` data stays unless you pass `--purge`. [Scoop CLI][scoop-cli] | `winget upgrade` replaces the portable files. A locked running exe makes it fail. `winget uninstall` removes package files and the link. Data elsewhere stays. [INFERENCE] Files the app created inside the package dir may survive. [Portable support][winget-portable] |
| 6. Unsigned binaries | Allowed. Scoop checks only the SHA-256 `hash`. Downloads via Scoop get no Mark-of-the-Web. [INFERENCE] So SmartScreen usually stays quiet. [App Manifests][scoop-manifest] | Allowed. Every PR runs a validation pipeline. It checks hashes, installs the package, and scans it with Defender. Unsigned binaries pass if clean. SmartScreen reputation still builds slowly. [Policies][winget-policies], [Submit][winget-submit] |

## Sidecar data note

`sidecar install` writes about 2 GB of wheels and models. Keep it in a user data dir such as `%LOCALAPPDATA%`. Do not keep it in the package dir. Then both channels keep it across upgrades. Uninstall then leaves it behind. The CLI should offer a cleanup command, or docs should name the path.

The Windows sidecar facts, such as the `uv` and wheel availability, are in [windows-arm64-sidecar-and-ci-runners.md](windows-arm64-sidecar-and-ci-runners.md).

## Which mirrors Homebrew best

Scoop does.

- Bucket repo ↔ tap repo.
- JSON manifest ↔ Formula.
- `post_install` ↔ `post_install`.
- PAT push from `release.yml` ↔ the same flow.

WinGet is a shared catalog with review and no hooks.

## Primary Sources

- [scoop-manifest]: https://github.com/ScoopInstaller/Scoop/wiki/App-Manifests
- [scoop-autoupdate]: https://github.com/ScoopInstaller/Scoop/wiki/App-Manifest-Autoupdate
- [scoop-excavator]: https://github.com/ScoopInstaller/Excavator
- [scoop-cli]: https://github.com/ScoopInstaller/Scoop/wiki/Commands
- [winget-schema]: https://github.com/microsoft/winget-pkgs/tree/master/doc/manifest/schema
- [winget-portable]: https://github.com/microsoft/winget-cli/blob/master/doc/specs/%23182%20-%20Support%20for%20installation%20of%20portable%20standalone%20apps.md
- [winget-policies]: https://learn.microsoft.com/en-us/windows/package-manager/package/windows-package-manager-policies
- [winget-submit]: https://learn.microsoft.com/en-us/windows/package-manager/package/repository
- [wingetcreate]: https://github.com/microsoft/winget-create
- [komac]: https://github.com/russellbanks/Komac
- [releaser]: https://github.com/vedantmgoyal9/winget-releaser

[scoop-manifest]: https://github.com/ScoopInstaller/Scoop/wiki/App-Manifests
[scoop-autoupdate]: https://github.com/ScoopInstaller/Scoop/wiki/App-Manifest-Autoupdate
[scoop-excavator]: https://github.com/ScoopInstaller/Excavator
[scoop-cli]: https://github.com/ScoopInstaller/Scoop/wiki/Commands
[winget-schema]: https://github.com/microsoft/winget-pkgs/tree/master/doc/manifest/schema
[winget-portable]: https://github.com/microsoft/winget-cli/blob/master/doc/specs/%23182%20-%20Support%20for%20installation%20of%20portable%20standalone%20apps.md
[winget-policies]: https://learn.microsoft.com/en-us/windows/package-manager/package/windows-package-manager-policies
[winget-submit]: https://learn.microsoft.com/en-us/windows/package-manager/package/repository
[wingetcreate]: https://github.com/microsoft/winget-create
[komac]: https://github.com/russellbanks/Komac
[releaser]: https://github.com/vedantmgoyal9/winget-releaser
