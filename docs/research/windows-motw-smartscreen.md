# Mark-of-the-Web, SmartScreen, and Smart App Control for an Unsigned Windows Build (`ssr-rx6.2`)

**Reader Takeaway: SmartScreen will almost never fire for us, but Smart App Control (SAC) will.**

**Only a browser download plus Explorer "Extract All" leaves a Mark-of-the-Web (MOTW) on the exe. SmartScreen checks a marked file only when the Windows shell launches it. It never checks a launch from a terminal or a child process.**

**SAC ignores the mark and the launcher. It blocks unsigned code that has no cloud reputation: our exe, the uv-managed Python, and most wheel DLLs.**

**Checksums and attestations reassure people, not Windows.**

*Verification date: 2026-12-04. Sources were opened live. Source files were read at the commits linked below. Signature checks parsed the PE security directory of downloaded binaries. No Windows machine was available, so runtime claims without a cited test carry `[INFERENCE]`.*

## Research Question

An unsigned `sesame-street-reader.exe` can reach a Windows x64 machine by four routes:

- (a) `Invoke-WebRequest` or `Invoke-RestMethod` inside an `irm | iex` script on PowerShell 7+.
- (b) Scoop.
- (c) WinGet.
- (d) A browser download of the release `.zip`.

For each route, this note answers four questions:

1. Does the file get a `Zone.Identifier` stream (MOTW)?
2. Do `Expand-Archive` and `tar.exe` carry the mark to extracted files?
3. Do SmartScreen, SAC, or Defender block, warn, or scan on first run? Does the answer change when a terminal, Python, or an agent harness launches the exe?
4. How does the PowerShell 7 execution policy treat `irm | iex`?

It then lists the mitigations that work without Authenticode signing. It also covers the Sidecar's `python.exe` and the wheels that `uv` downloads.

## Bottom Line

1. **The `irm` and Scoop routes write no MOTW.** PowerShell's docs say its web cmdlets may not mark files. Neither the PowerShell source nor the Scoop source has code that writes the mark.
2. **WinGet always marks its download first.** It then rewrites the mark to `ZoneId=2` (Trusted) when the hash matches and the source is trusted. The default `winget` source is trusted.
3. **Only Explorer's "Extract All" carries the mark.** It propagates only `ZoneId` 3 or 4. `Expand-Archive` and `tar.exe` drop the mark.
4. **SmartScreen runs only through `ShellExecute`.**
   - PowerShell, `cmd.exe`, Go, and Python start console exes with `CreateProcess`. That path never consults MOTW.
   - So only the browser route with an Explorer double-click ever shows "Windows protected your PC".
5. **SAC blocks unsigned code that has no reputation.**
   - It does so on every route and for every launcher.
   - Each new release has a new hash, so each release starts with no reputation `[INFERENCE]`.
   - SAC exists only on Windows 11. It is off on enterprise-managed devices.
   - Users can now turn it back on without reinstalling Windows.
6. **The Sidecar hits the same SAC wall.** `uv.exe` is signed, but the uv-managed Python files are not. uv issue #22869 reports SAC blocking them. No Sidecar file gets MOTW.
7. **`irm | iex` bypasses the execution policy.**
   - The policy governs script *files* and config files. `Invoke-Expression` runs a string.
   - AMSI still scans that string.
   - App Control script enforcement would force it into ConstrainedLanguage mode. SAC's shipped policy disables script enforcement.
8. **No unsigned mitigation changes SAC or Defender.** `Unblock-File` only removes MOTW. SHA-256 and `gh attestation verify` prove integrity and provenance to a person, not to Windows.

## 1. Route × Behavior Matrix

Read each row as one delivery path from download to first run. "Terminal launch" also covers a launch by Python, Go, or an agent harness, because all of them call `CreateProcess`.

| Route | `Zone.Identifier` on the download | Mark on the extracted `.exe` | SmartScreen, terminal launch | SmartScreen, Explorer double-click | Smart App Control (Win 11, On) | Defender Antivirus |
| --- | --- | --- | --- | --- | --- | --- |
| (a) `irm` script, `Invoke-WebRequest -OutFile`, then `Expand-Archive` | None | None | No check | No check (no mark) | Blocks unless cloud reputation exists | Scans on write and on run; block at first sight cloud hold is not used `[INFERENCE]` |
| (a′) `irm` script, then `tar.exe -xf` | None | None | No check | No check (no mark) | Blocks unless reputation exists | Same as (a) |
| (b) Scoop (`HttpWebRequest` or aria2), then `Expand-Archive` or 7-Zip | None | None | No check | No check (no mark) | Blocks unless reputation exists. Scoop's `shim.exe` is also unsigned. | Same as (a) |
| (c) WinGet, default `winget` source, hash matched | `ZoneId=3`, then rewritten to `ZoneId=2` after an `IAttachmentExecute` scan | None `[INFERENCE]`: the Shell API propagates only zones 3 and 4 | No check | No check `[INFERENCE]` | Blocks unless reputation exists | Scans the download through `IAttachmentExecute::Save`, then on run |
| (c′) WinGet, a custom untrusted source | `ZoneId=3` through `IAttachmentExecute` | `ZoneId=3` `[INFERENCE]` | No check | Warns if no reputation `[INFERENCE]` | Blocks unless reputation exists | Same as (c) |
| (d) Browser, then Explorer "Extract All" | `ZoneId=3` with `HostUrl` and `ReferrerUrl` | `ZoneId=3`, copied from the zip | No check | Warns ("Windows protected your PC") when no reputation | Blocks unless reputation exists | Scans; block at first sight applies, because the file is from the Internet zone |
| (d′) Browser, then `Expand-Archive` or `tar.exe` | `ZoneId=3` on the zip only | None | No check | No check (no mark) | Blocks unless reputation exists | Scans on write and on run |

Two rows of evidence sit behind every cell:

- MOTW facts come from source code and Microsoft docs (§2).
- Launch checks come from Microsoft docs on SmartScreen, SAC, `ShellExecuteEx`, and Defender (§3).

## 2. Who Writes the Mark, and Who Keeps It

### 2.1 PowerShell 7 web cmdlets (route a)

- Microsoft's `about_Execution_Policies` says other download methods "may not mark the files as coming from the Internet Zone." It names `curl.exe`, `Invoke-RestMethod`, and `Invoke-WebRequest` ([about_Execution_Policies](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies?view=powershell-7.5)).
- A GitHub code search of `PowerShell/PowerShell` for `Zone.Identifier` finds three kinds of hits. They are `ClrFacade.cs`, which reads the zone; `UnblockFile.cs`, which deletes it; and tests. No web cmdlet writes it.
- `ClrFacade.MapSecurityZone` prefers the zone in the stream. With no stream, it uses the path. A local NTFS path maps to `MyComputer` ([`ClrFacade.cs`](https://github.com/PowerShell/PowerShell/blob/a9cd0454d4d8e47d158b36b913dd3b73638ed01c/src/System.Management.Automation/utils/ClrFacade.cs#L149-L235)).
- Eric Lawrence works on Microsoft Defender. He writes that WinINET, WinHTTP, and `System.Net` downloads skip MOTW "by-design" ([Downloads and the Mark-of-the-Web](https://textslashplain.com/2016/04/04/downloads-and-the-mark-of-the-web/)).

### 2.2 Extractors

| Extractor | Carries MOTW to extracted files? | Evidence |
| --- | --- | --- |
| Explorer "Extract All" | Yes, but only for `ZoneId` 3 or 4 | Tested on Windows 11 25H2 ([nmantani comparison](https://github.com/nmantani/archiver-MOTW-support-comparison)); Eric Lawrence's post |
| `Expand-Archive` (`Microsoft.PowerShell.Archive` 1.2.x, bundled with PowerShell 7) | No | Writes each entry with `[System.IO.Compression.ZipFileExtensions]::ExtractToFile` and has no zone code ([`Microsoft.PowerShell.Archive.psm1` L1190](https://github.com/PowerShell/Microsoft.PowerShell.Archive/blob/448033d8f5bb0b8c5dc805306a9dec616275230a/Microsoft.PowerShell.Archive/Microsoft.PowerShell.Archive.psm1#L1190)); tested on PowerShell 7.6.4 (nmantani) |
| `tar.exe` (bsdtar, inbox since Windows 10 1803) | No | Tested on bsdtar 3.8.4 on Windows 11 (nmantani); `libarchive` at [`d8f47bc`](https://github.com/libarchive/libarchive/tree/d8f47bcb67378c00ec2000e5f2fd092dcd52351d) has no `Zone.Identifier` code |
| 7-Zip CLI | Only with `-snz` | nmantani comparison |

PowerShell 7 bundles `Microsoft.PowerShell.Archive` 1.2.7 ([`PSGalleryModules.csproj`](https://github.com/PowerShell/PowerShell/blob/a9cd0454d4d8e47d158b36b913dd3b73638ed01c/src/Modules/PSGalleryModules.csproj)). The `servicing` branch read here is 1.2.6. It uses the same `ExtractToFile` path `[INFERENCE: 1.2.7 did not add zone handling]`.

Eric Lawrence notes that many command-line extractors drop MOTW. He calls this "not generally considered a security issue." A user at a command line is already past most MOTW checks.

### 2.3 Scoop (route b)

- Scoop downloads with .NET `HttpWebRequest` and a plain file stream ([`lib/download.ps1`](https://github.com/ScoopInstaller/Scoop/blob/e6aa3b366bdee8ed138c1e0f7b85192ebdd35d0f/lib/download.ps1#L89-L168)). The aria2 helper, when installed, downloads instead.
- Scoop extracts a zip with `Expand-Archive`, or with 7-Zip when that helper is installed ([`lib/decompress.ps1`](https://github.com/ScoopInstaller/Scoop/blob/e6aa3b366bdee8ed138c1e0f7b85192ebdd35d0f/lib/decompress.ps1#L26-L31)). It never passes the 7-Zip flag that copies the mark (`-snz`).
- A code search of `ScoopInstaller/Scoop` finds no `Zone.Identifier` and no `Unblock-File`.
- Scoop checks the manifest's hash before it installs ([`lib/download.ps1` L30-L43](https://github.com/ScoopInstaller/Scoop/blob/e6aa3b366bdee8ed138c1e0f7b85192ebdd35d0f/lib/download.ps1#L30-L43)).
- Scoop puts a copy of `supporting/shims/kiennq/shim.exe` on `PATH` for each command. That file's PE security directory is empty, so it is unsigned.
- Every Scoop user gets the same shim binary, so it may already have reputation `[INFERENCE]`.

### 2.4 WinGet (route c)

- The downloader creates an empty file and applies `URLZONE_INTERNET`. It then appends the bytes, so the mark survives ([`Downloader.cpp` L589-L597](https://github.com/microsoft/winget-cli/blob/794d29b57265de6508aae1fefb41839b7e7a1006/src/AppInstallerCommonCore/Downloader.cpp#L589-L597)).
- After the hash check, `UpdateInstallerFileMotwIfApplicable` runs ([`DownloadFlow.cpp` L600-L635](https://github.com/microsoft/winget-cli/blob/794d29b57265de6508aae1fefb41839b7e7a1006/src/AppInstallerCLICore/Workflows/DownloadFlow.cpp#L600-L635)):
  - A trusted source with a matching hash gets `URLZONE_TRUSTED`.
  - A matching hash alone goes through `IAttachmentExecute::Save`. The code comment says this call invokes anti-virus. A failed scan stops the install.
- The default community source is `SourceTrustLevel::Trusted | StoreOrigin` ([`SourceList.cpp` L373](https://github.com/microsoft/winget-cli/blob/794d29b57265de6508aae1fefb41839b7e7a1006/src/AppInstallerRepositoryCore/SourceList.cpp#L373)).
- WinGet extracts archives through the Windows Shell by default ([`Archive.cpp`](https://github.com/microsoft/winget-cli/blob/794d29b57265de6508aae1fefb41839b7e7a1006/src/AppInstallerCommonCore/Archive.cpp#L17-L49); [settings](https://github.com/microsoft/winget-cli/blob/794d29b57265de6508aae1fefb41839b7e7a1006/doc/Settings.md#archive-extraction-method)). A setting switches it to `tar.exe`.
- That Shell API should follow Explorer's rule: zones 3 and 4 propagate, zone 2 does not `[INFERENCE]`.

### 2.5 Browser (route d)

- Edge and Chrome mark downloads through `IAttachmentExecute`. Firefox writes the stream directly. Windows 10+ records `HostUrl` and `ReferrerUrl` (Eric Lawrence).
- Edge's SmartScreen also checks the download itself against reputation lists ([Microsoft Defender SmartScreen](https://learn.microsoft.com/en-us/windows/security/operating-system-security/virus-and-threat-protection/microsoft-defender-smartscreen/)). Whether a rare `.zip` alone draws a warning is `[INFERENCE]`.

## 3. Which Check Runs at Launch

| Check | What triggers it | Needs MOTW? | Terminal or child-process launch | Result for our unsigned exe |
| --- | --- | --- | --- | --- |
| SmartScreen app reputation | `ShellExecute` (Explorer, Start, `Start-Process` on a document) | Yes | Skipped | Warning with "Run anyway" when no reputation |
| Attachment Execution Services prompt | `ShellExecute` on a marked file | Yes | Skipped | Prompt |
| Smart App Control | Code Integrity on every exe and DLL load | No | Enforced | Block when unsigned and no reputation |
| Defender real-time protection | File write and process start | No | Enforced | Scan; Go binaries draw false positives |
| Defender block at first sight | Internet-zone executables | Yes | Enforced | Cloud hold while it analyzes |

### 3.1 SmartScreen only sees shell launches

- `SEE_MASK_NOZONECHECKS` "allows ShellExecuteEx to bypass zone checking put into place by IAttachmentExecute" ([SHELLEXECUTEINFOW](https://learn.microsoft.com/en-us/windows/win32/api/shellapi/ns-shellapi-shellexecuteinfow)). The zone check lives in `ShellExecuteEx`.
- Eric Lawrence: "The `CreateProcess` API does not care about the MotW." MOTW files started from `cmd.exe` or PowerShell "do not trigger security checks or prompts."
- PowerShell starts an `.exe` with `UseShellExecute = false`. It uses ShellExecute only for documents ([`NativeCommandProcessor.cs` L1630-L1646](https://github.com/PowerShell/PowerShell/blob/a9cd0454d4d8e47d158b36b913dd3b73638ed01c/src/System.Management.Automation/engine/NativeCommandProcessor.cs#L1630-L1646)).
- Go's `os/exec` calls `CreateProcess` ([`syscall/exec_windows.go`](https://github.com/golang/go/blob/master/src/syscall/exec_windows.go)). So does Python's `subprocess` ([`Lib/subprocess.py`](https://github.com/python/cpython/blob/main/Lib/subprocess.py)).
- On Windows 11, a successful shell AppRep check deletes the `Zone.Identifier` stream (Eric Lawrence, Feb 2023 update). After one approved double-click, later launches are silent.

### 3.2 Smart App Control ignores MOTW and the launcher

- SAC asks the Defender cloud for a verdict. With no confident verdict, it allows signed apps and blocks unsigned ones ([SAC FAQ](https://support.microsoft.com/en-us/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions)).
- Microsoft tells developers to sign "all binaries, such as exe, dll, temp installer files, scripts" ([Smart App Control](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/smart-app-control); [developer overview](https://learn.microsoft.com/en-us/windows/apps/develop/smart-app-control/overview)).
- SAC is the App Control policy `VerifiedAndReputableDesktop`, `{0283AC0F-FFF1-49AE-ADA1-8A933130CAD6}`. Its shipped example policy sets `Enabled:UMCI` and `Disabled:Script Enforcement` (`%windir%\schemas\CodeIntegrity\ExamplePolicies\SmartAppControl.xml`, [mirror](https://github.com/pl4nty/data/blob/36db743c0b3802904779bdea22213a43320f0cfc/uupdump/Client/Windows/schemas/CodeIntegrity/ExamplePolicies/SmartAppControl.xml)). User-mode code integrity gates every image load, whoever starts it.
- SAC turns itself off within 48 hours on enterprise-managed devices ([App Control for Business](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/app-control-for-business/appcontrol)). It also turns off when optional diagnostic data is off.
- The FAQ now says recent updates let users turn SAC back on without a clean install. There is no per-app exception.
- SAC also blocks dangerous file types that carry MOTW, such as `.ps1`, `.bat`, and `.dll`, when opened through `ShellExecute`. `.exe` is not on that list (Eric Lawrence).
- Reputation can arrive after release. One user saw the same unsigned conda-forge `_ctypes.pyd` flip from block to allow in 45–90 minutes ([conda-forge/python-feedstock#945](https://github.com/conda-forge/python-feedstock/issues/945)).
- Microsoft publishes no timing, so treat this as anecdote.

### 3.3 Defender scans every route

- Real-time protection does not need MOTW `[INFERENCE: standard on-access scanning]`.
- The block at first sight cloud check covers only Internet-zone files ([block at first sight](https://learn.microsoft.com/en-us/defender-endpoint/configure-block-at-first-sight-microsoft-defender-antivirus)).
- Routes a and b leave no mark, so they may skip that cloud hold `[INFERENCE]`. We could not verify how Defender judges origin without a mark.
- The Go FAQ says antivirus false positives on Go binaries are "a common occurrence, especially on Windows" ([Go FAQ](https://go.dev/doc/faq#virus)).

## 4. The Sidecar: `uv`, `python.exe`, and Wheels

`sesame-street-reader sidecar install` runs `uv sync --locked` ([`cmd/sidecar_install.go`](../../cmd/sidecar_install.go)). `uv` downloads a managed CPython and every wheel itself.

| Binary | Signed? | Gets MOTW? | SAC outcome |
| --- | --- | --- | --- |
| `uv.exe` 0.13.13 | Yes. Signer `OpenAI OpCo, LLC`, issuer `Microsoft ID Verified CS AOC CA 04` (checked here) | Only if a browser downloaded it | Allowed |
| `python.exe`, `python313.dll`, `DLLs\_ctypes.pyd` from `python-build-standalone` `20261201` (`cpython-3.13.18`) | No (checked here) | No | Blocked when no reputation; reported in [astral-sh/uv#22869](https://github.com/astral-sh/uv/issues/22869) (open) |
| venv `Scripts\python.exe` | No (uv#22869) | No | Blocked; launched by another process in that report |
| `numpy` 2.4.6 `cp313-win_amd64` wheel | 1 of 21 PE files signed (the bundled `msvcp140` DLL) | No | DLL loads blocked when no reputation `[INFERENCE]` |
| `onnxruntime` 1.23.2 `cp313-win_amd64` wheel | 3 of 3 PE files signed | No | Allowed |
| `torch`, `spacy`, `thinc`, other native wheels | Not checked | No | Likely blocked if unsigned and new `[INFERENCE]` |

Notes:

- The `uv` source at [`dfaf065`](https://github.com/astral-sh/uv/tree/dfaf065da328171e8e5ce1d5847572f2fefcc648) has no `Zone.Identifier`, `ZoneTransfer`, or `IAttachmentExecute` code. So SmartScreen never applies to the Sidecar.
- uv#22869's workaround is a signed python.org interpreter with `UV_PYTHON_PREFERENCE=only-system`. A uv maintainer wrote that they "intend to add code signing to our Python executables on Windows".
- That workaround fixes `python.exe`, but unsigned wheel DLLs remain `[INFERENCE]`.
- Defender scans each `.pyd` and `.dll` on load. The cold-start cost estimate is in [windows-arm64-sidecar-and-ci-runners.md §2.3](windows-arm64-sidecar-and-ci-runners.md).

## 5. PowerShell 7 Execution Policy and `irm | iex`

Facts from Microsoft docs:

- PowerShell 7 on Windows defaults to `RemoteSigned`. `RemoteSigned` needs a signature only on scripts and config files "downloaded from the internet", meaning files that carry MOTW ([about_Execution_Policies](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies?view=powershell-7.5)).
- The policy "isn't a security boundary." Users "can easily bypass a policy by typing the script contents at the command line."
- PowerShell 5.1+ "passes all script blocks to AMSI." PowerShell 7.3+ also sends .NET method calls ([PowerShell security features](https://learn.microsoft.com/en-us/powershell/scripting/security/security-features)).
- An App Control policy can enforce scripts. When it does, script blocks passed to `Invoke-Expression` run in ConstrainedLanguage mode ([How App Control works with PowerShell](https://learn.microsoft.com/en-us/powershell/scripting/security/app-control/how-app-control-works?view=powershell-7.5); [script enforcement](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/app-control-for-business/design/script-enforcement)).

| Invocation | Execution policy check? | Other checks |
| --- | --- | --- |
| `irm <url> \| iex` | No: a string, not a file `[INFERENCE: holds even under AllSigned]` | AMSI scans the text. ConstrainedLanguage mode applies only under App Control script enforcement. SAC's example policy disables it. |
| `irm <url> -OutFile install.ps1; ./install.ps1` | Yes, but the file has no MOTW, so `RemoteSigned` runs it | AMSI |
| Browser-saved `install.ps1`, then `./install.ps1` | Yes: `RemoteSigned` refuses it until `Unblock-File` | AMSI; SAC blocks a marked `.ps1` opened through `ShellExecute` |
| A Group Policy "Turn on Script Execution" set to signed-only | Blocks `.ps1` files; `iex` text still runs `[INFERENCE]` | Same |

## 6. Mitigations Without Authenticode Signing

| Mitigation | What it actually changes | What it does not change | Routes where it helps |
| --- | --- | --- | --- |
| `Unblock-File` | Deletes the `Zone.Identifier` stream. That stops SmartScreen and the Attachment Execution Services prompt on a shell launch. It lets `RemoteSigned` run a downloaded `.ps1`. ([Unblock-File](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.utility/unblock-file?view=powershell-7.5)) | SAC, Defender, block at first sight once scanned. It is a no-op when no mark exists. | Browser route only |
| Published SHA-256 checked with `Get-FileHash` | Detects a corrupted or swapped file, if the hash comes from a trusted channel | Windows trust. A hash served next to the file proves little on its own. | All; Scoop and WinGet check manifest hashes already |
| GitHub release asset digest | GitHub computes a SHA-256 for every uploaded asset and shows it in the API ([changelog](https://github.blog/changelog/2025-06-03-releases-now-expose-digests-for-release-assets/)). A script can compare against it without our own `checksums.txt`. | Windows trust. Digests change if assets are replaced, unless releases are immutable. | `irm` script |
| `gh attestation verify <file> -R AvogadroSG1/sesame-street-reader` | Proves, through Sigstore, which repository, workflow, and commit built the file. Generating needs `actions/attest` with `id-token: write` and `attestations: write` ([attestations](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations); [`gh attestation verify`](https://cli.github.com/manual/gh_attestation_verify)) | Windows trust. It is "not a guarantee that an artifact is secure". It needs the `gh` CLI on the user's machine. Authentication may be needed `[INFERENCE]`. | `irm` script (optional step); release QA |
| Immutable releases + `gh release verify-asset` | Locks the tag and assets. Adds a release attestation ([immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases); [verify release integrity](https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/secure-your-dependencies/verify-release-integrity)) | Windows trust | All |
| `UV_PYTHON_PREFERENCE=only-system` with python.org Python | A signed interpreter passes SAC (uv#22869) | Unsigned wheel DLLs; it adds a prerequisite | Sidecar |
| Document SAC: Code Integrity event 3077, the wait-and-retry, the toggle | Gives users a diagnosis path | The block itself | All |

Signing, or reputation built over time, is the only lever that changes a SAC verdict. Signing is out of scope for this map.

## 7. Inputs for `ssr-rx6.7` and `ssr-rx6.8`

- **Install Script contract (`ssr-rx6.8`):**
  - Download with `Invoke-WebRequest` and extract with `Expand-Archive`. That path writes no MOTW, so `Unblock-File` is unnecessary.
  - Check the SHA-256 against the GitHub asset digest or a published checksum.
  - Offer `gh attestation verify` when `gh` is on `PATH`.
  - Print a SAC hint when the first `--version` run fails with "An Application Control policy has blocked this file".
- **Channel decision (`ssr-rx6.7`):** Scoop and WinGet behave the same at first run.
  - Neither triggers SmartScreen, and both carry the same SAC exposure.
  - WinGet adds an anti-virus scan through `IAttachmentExecute`. Scoop adds an unsigned `shim.exe`.
- **Sidecar:** On a Windows 11 machine with SAC on, expect `sidecar install` to succeed.
  - Expect the first Sidecar run to fail.
  - The cause is the unsigned `python-build-standalone` interpreter and wheel DLLs, whatever the channel.

## Primary Sources

- Microsoft Learn: [about_Execution_Policies (7.5)](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies?view=powershell-7.5)
- Microsoft Learn: [Unblock-File (7.5)](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.utility/unblock-file?view=powershell-7.5)
- Microsoft Learn: [PowerShell security features](https://learn.microsoft.com/en-us/powershell/scripting/security/security-features)
- Microsoft Learn: [How App Control works with PowerShell](https://learn.microsoft.com/en-us/powershell/scripting/security/app-control/how-app-control-works?view=powershell-7.5)
- Microsoft Learn: [App Control script enforcement](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/app-control-for-business/design/script-enforcement)
- Microsoft Learn: [Microsoft Defender SmartScreen](https://learn.microsoft.com/en-us/windows/security/operating-system-security/virus-and-threat-protection/microsoft-defender-smartscreen/)
- Microsoft Learn: [Smart App Control](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/smart-app-control)
- Microsoft Learn: [Smart App Control developer overview](https://learn.microsoft.com/en-us/windows/apps/develop/smart-app-control/overview)
- Microsoft Learn: [App Control for Business](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/app-control-for-business/appcontrol)
- Microsoft Support: [Smart App Control FAQ](https://support.microsoft.com/en-us/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions)
- Microsoft Learn: [Configure block at first sight](https://learn.microsoft.com/en-us/defender-endpoint/configure-block-at-first-sight-microsoft-defender-antivirus)
- Microsoft Learn: [SHELLEXECUTEINFOW](https://learn.microsoft.com/en-us/windows/win32/api/shellapi/ns-shellapi-shellexecuteinfow)
- Source: [PowerShell `ClrFacade.cs`](https://github.com/PowerShell/PowerShell/blob/a9cd0454d4d8e47d158b36b913dd3b73638ed01c/src/System.Management.Automation/utils/ClrFacade.cs) and [`NativeCommandProcessor.cs`](https://github.com/PowerShell/PowerShell/blob/a9cd0454d4d8e47d158b36b913dd3b73638ed01c/src/System.Management.Automation/engine/NativeCommandProcessor.cs) at `a9cd045`
- Source: [PowerShell `PSGalleryModules.csproj`](https://github.com/PowerShell/PowerShell/blob/a9cd0454d4d8e47d158b36b913dd3b73638ed01c/src/Modules/PSGalleryModules.csproj)
- Source: [`Microsoft.PowerShell.Archive.psm1`](https://github.com/PowerShell/Microsoft.PowerShell.Archive/blob/448033d8f5bb0b8c5dc805306a9dec616275230a/Microsoft.PowerShell.Archive/Microsoft.PowerShell.Archive.psm1) at `448033d` (`servicing`, 1.2.6)
- Source: winget-cli at `794d29b`: [`Downloader.cpp`](https://github.com/microsoft/winget-cli/blob/794d29b57265de6508aae1fefb41839b7e7a1006/src/AppInstallerCommonCore/Downloader.cpp), [`DownloadFlow.cpp`](https://github.com/microsoft/winget-cli/blob/794d29b57265de6508aae1fefb41839b7e7a1006/src/AppInstallerCLICore/Workflows/DownloadFlow.cpp), [`SourceList.cpp`](https://github.com/microsoft/winget-cli/blob/794d29b57265de6508aae1fefb41839b7e7a1006/src/AppInstallerRepositoryCore/SourceList.cpp), [`Archive.cpp`](https://github.com/microsoft/winget-cli/blob/794d29b57265de6508aae1fefb41839b7e7a1006/src/AppInstallerCommonCore/Archive.cpp), [`doc/Settings.md`](https://github.com/microsoft/winget-cli/blob/794d29b57265de6508aae1fefb41839b7e7a1006/doc/Settings.md)
- Source: Scoop at `e6aa3b3`: [`lib/download.ps1`](https://github.com/ScoopInstaller/Scoop/blob/e6aa3b366bdee8ed138c1e0f7b85192ebdd35d0f/lib/download.ps1), [`lib/decompress.ps1`](https://github.com/ScoopInstaller/Scoop/blob/e6aa3b366bdee8ed138c1e0f7b85192ebdd35d0f/lib/decompress.ps1), [`supporting/shims/kiennq/shim.exe`](https://github.com/ScoopInstaller/Scoop/tree/e6aa3b366bdee8ed138c1e0f7b85192ebdd35d0f/supporting/shims/kiennq)
- Source: [uv at `dfaf065`](https://github.com/astral-sh/uv/tree/dfaf065da328171e8e5ce1d5847572f2fefcc648) (0.13.13); [libarchive at `d8f47bc`](https://github.com/libarchive/libarchive/tree/d8f47bcb67378c00ec2000e5f2fd092dcd52351d)
- Source: [Go `syscall/exec_windows.go`](https://github.com/golang/go/blob/master/src/syscall/exec_windows.go); [CPython `Lib/subprocess.py`](https://github.com/python/cpython/blob/main/Lib/subprocess.py)
- Release binaries checked: [uv 0.13.13 `uv-x86_64-pc-windows-msvc.zip`](https://github.com/astral-sh/uv/releases/tag/0.13.13); [python-build-standalone `20261201`](https://github.com/astral-sh/python-build-standalone/releases/tag/20261201); PyPI [`numpy` 2.4.6](https://pypi.org/project/numpy/2.4.6/) and [`onnxruntime` 1.23.2](https://pypi.org/project/onnxruntime/1.23.2/) `cp313-win_amd64` wheels
- Issue: [astral-sh/uv#22869](https://github.com/astral-sh/uv/issues/22869) (SAC blocks uv-managed CPython)
- Issue: [conda-forge/python-feedstock#945](https://github.com/conda-forge/python-feedstock/issues/945) (SAC verdict changes over time)
- GitHub Docs: [artifact attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations), [using attestations](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations), [immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases), [verify release integrity](https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/secure-your-dependencies/verify-release-integrity)
- GitHub CLI manual: [`gh attestation verify`](https://cli.github.com/manual/gh_attestation_verify)
- GitHub Changelog: [release asset digests](https://github.blog/changelog/2025-06-03-releases-now-expose-digests-for-release-assets/)
- Go: [FAQ, virus scanners](https://go.dev/doc/faq#virus)
- Secondary, cited for tests and context: Eric Lawrence, [Downloads and the Mark-of-the-Web](https://textslashplain.com/2016/04/04/downloads-and-the-mark-of-the-web/) (updated 2026-09-01); [nmantani/archiver-MOTW-support-comparison](https://github.com/nmantani/archiver-MOTW-support-comparison)
- Prior research in this repo: [windows-arm64-sidecar-and-ci-runners.md](windows-arm64-sidecar-and-ci-runners.md)
