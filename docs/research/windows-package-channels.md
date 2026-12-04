# Windows package channels: Scoop bucket vs. WinGet

**Reader Takeaway: A Scoop bucket we own is the closest match to our Homebrew tap.**

**We own the bucket repo. A pushed JSON manifest goes live at once. Its `post_install` can run `sidecar install`.**

**WinGet has no post-install hook. Each update is a reviewed PR to `microsoft/winget-pkgs`. WinGet users must run `sidecar install` by hand.**

## Bottom Line

- Pick **Scoop** to mirror the tap and `post_install` pattern.
- Add **WinGet** later for reach. It needs a manual or first-run `sidecar install`.
- Neither channel requires code signing. Both still face antivirus and SmartScreen checks.

## Comparison

| Question | Scoop (own bucket) | WinGet (winget-pkgs) |
|---|---|---|
| 1. Manifest format | One JSON file per app. Required: `version`, `description`, `homepage`, `license`. Add `architecture.64bit` with `url`, `hash`, and `bin`. Zips extract automatically. A bare `.exe` also works. [App Manifests][scoop-manifest] | Three YAML files: version, defaultLocale, installer. [Manifest][winget-manifest] For a zip, set `InstallerType: zip` and `NestedInstallerType: portable`. Then list the exe in `NestedInstallerFiles` with an optional `PortableCommandAlias`. A bare exe uses `InstallerType: portable`. Zip needs WinGet 1.5+. [Installer schema][winget-installer] |
| 2. Post-install hook | Yes. `post_install` holds PowerShell lines with `$dir`, `$persist_dir`, and `$version`. [Hooks][scoop-hooks] Scoop runs it in the user's console via `Invoke-Command`. It also runs on every `scoop update`. [install.ps1][scoop-install] A thrown error aborts the install. A native non-zero exit does not throw by default, so the script must check `$LASTEXITCODE`. [INFERENCE] from PowerShell semantics. | No. The installer schema has no script or hook field. [Installer schema][winget-installer] Portable installs only copy files and add a link. [Portable spec][winget-portable] Policy 1.2.1 also bars downloading code beyond the described function. [Policies][winget-policies] [INFERENCE] A documented sidecar download should still pass. |
| 3. Data and PATH | Apps live in `~\scoop\apps\<app>\<version>` behind a `current` link. `persist` links listed paths to `~\scoop\persist\<app>`. They survive updates. [Persistent data][scoop-persist], [Hooks][scoop-hooks] `bin` creates shims in `~\scoop\shims`. `--global` installs use `C:\ProgramData\scoop`. | User installs go to `%LOCALAPPDATA%\Microsoft\WinGet\Packages\<id>`. Machine installs go to `Program Files\WinGet\Packages`. A symlink goes in the matching `WinGet\Links` dir, which is added to PATH. [Portable spec][winget-portable] A new shell may be needed before the command works. [Installer schema][winget-installer] No persist feature exists. |
| 4. Auto publishing | Our `release.yml` pushes the manifest with a PAT, as with the tap. Or use `checkver` and `autoupdate`. [Autoupdate][scoop-autoupdate] BucketTemplate Actions run them every 4 hours. [Buckets][scoop-buckets] There is no review. Users get it on next `scoop update`. | A tool opens a PR from our fork of `winget-pkgs`. Options: `wingetcreate update --submit` [wingetcreate][wingetcreate], `komac update` [Komac][komac], or the `winget-releaser` action. [winget-releaser][releaser] All need a classic PAT: `repo` for wingetcreate, `public_repo` for Komac, `public_repo` plus `workflow` for winget-releaser. winget-releaser needs one version already in the repo. A first-time PR needs the CLA. [CONTRIBUTING][winget-contrib] |
| 5. Review latency | None. | 10 automated validation steps run first. A community moderator then reviews. Approved PRs auto-merge. Changes appear within about one hour of merge. [Validation][winget-validation] Moderator wait time is not published. [INFERENCE] Often hours to days. |
| 6. Upgrade and uninstall | `scoop update` installs a new version dir. If a process runs from the app dir, it prints "Running process detected, skip updating". [scoop-update.ps1][scoop-update], [install.ps1][scoop-install] `scoop uninstall` keeps persist data. `-p` purges it. [Persistent data][scoop-persist] | `winget upgrade` overwrites in place. A running exe gives "Package in use". `--force` closes it. `winget uninstall` removes the exe, link, and ARP entry. Files the app made in its dir stay unless `--purge`. [Portable spec][winget-portable] |
| 7. Unsigned binaries | No signing rule. Scoop checks only the SHA-256 `hash`. [App Manifests][scoop-manifest] | Signing is required only for MSIX. [Installer schema][winget-installer] Validation runs multiple antivirus engines and PUA checks. It installs the package, then runs a Defender scan. It rejects URLs with poor SmartScreen reputation. [Validation][winget-validation] Signing details are in the trust ticket. |

## Sidecar data note

`sidecar install` writes about 2 GB of wheels and models. Store it in `%LOCALAPPDATA%`, not the package dir. Then upgrades on both channels keep it. Uninstall leaves it behind on both channels. Ship a cleanup command, or document the path.

Windows sidecar facts, such as `uv` and wheel support, are in [windows-arm64-sidecar-and-ci-runners.md](windows-arm64-sidecar-and-ci-runners.md).

## Which mirrors Homebrew best

Scoop does. Each Homebrew part has a Scoop match.

| Homebrew | Scoop | WinGet |
|---|---|---|
| Tap repo | Bucket repo | Shared `winget-pkgs` |
| Formula | JSON manifest | 3 YAML files |
| `post_install` | `post_install` | None |
| PAT push, no review | PAT push, no review | Fork PR, moderator review |

## Primary Sources

- [Scoop App Manifests](https://github.com/ScoopInstaller/Scoop/wiki/App-Manifests)
- [Scoop Pre/Post install scripts](https://github.com/ScoopInstaller/Scoop/wiki/Pre-Post-(un)install-scripts)
- [Scoop Persistent data](https://github.com/ScoopInstaller/Scoop/wiki/Persistent-data)
- [Scoop App Manifest Autoupdate](https://github.com/ScoopInstaller/Scoop/wiki/App-Manifest-Autoupdate)
- [Scoop Buckets](https://github.com/ScoopInstaller/Scoop/wiki/Buckets)
- [Scoop lib/install.ps1](https://github.com/ScoopInstaller/Scoop/blob/master/lib/install.ps1)
- [Scoop libexec/scoop-update.ps1](https://github.com/ScoopInstaller/Scoop/blob/master/libexec/scoop-update.ps1)
- [WinGet: Create your package manifest](https://learn.microsoft.com/en-us/windows/package-manager/package/manifest)
- [WinGet installer schema 1.12.0](https://github.com/microsoft/winget-pkgs/blob/master/doc/manifest/schema/1.12.0/installer.md)
- [WinGet portable apps spec #182](https://github.com/microsoft/winget-cli/blob/master/doc/specs/%23182%20-%20Support%20for%20installation%20of%20portable%20standalone%20apps.md)
- [WinGet repository policies](https://learn.microsoft.com/en-us/windows/package-manager/package/windows-package-manager-policies)
- [winget-pkgs Validation](https://github.com/microsoft/winget-pkgs/blob/master/doc/Validation.md)
- [winget-pkgs CONTRIBUTING](https://github.com/microsoft/winget-pkgs/blob/master/CONTRIBUTING.md)
- [wingetcreate README](https://github.com/microsoft/winget-create)
- [Komac README](https://github.com/russellbanks/Komac)
- [winget-releaser README](https://github.com/vedantmgoyal9/winget-releaser)

[scoop-manifest]: https://github.com/ScoopInstaller/Scoop/wiki/App-Manifests
[scoop-hooks]: https://github.com/ScoopInstaller/Scoop/wiki/Pre-Post-(un)install-scripts
[scoop-persist]: https://github.com/ScoopInstaller/Scoop/wiki/Persistent-data
[scoop-autoupdate]: https://github.com/ScoopInstaller/Scoop/wiki/App-Manifest-Autoupdate
[scoop-buckets]: https://github.com/ScoopInstaller/Scoop/wiki/Buckets
[scoop-install]: https://github.com/ScoopInstaller/Scoop/blob/master/lib/install.ps1
[scoop-update]: https://github.com/ScoopInstaller/Scoop/blob/master/libexec/scoop-update.ps1
[winget-manifest]: https://learn.microsoft.com/en-us/windows/package-manager/package/manifest
[winget-installer]: https://github.com/microsoft/winget-pkgs/blob/master/doc/manifest/schema/1.12.0/installer.md
[winget-portable]: https://github.com/microsoft/winget-cli/blob/master/doc/specs/%23182%20-%20Support%20for%20installation%20of%20portable%20standalone%20apps.md
[winget-policies]: https://learn.microsoft.com/en-us/windows/package-manager/package/windows-package-manager-policies
[winget-validation]: https://github.com/microsoft/winget-pkgs/blob/master/doc/Validation.md
[winget-contrib]: https://github.com/microsoft/winget-pkgs/blob/master/CONTRIBUTING.md
[wingetcreate]: https://github.com/microsoft/winget-create
[komac]: https://github.com/russellbanks/Komac
[releaser]: https://github.com/vedantmgoyal9/winget-releaser
