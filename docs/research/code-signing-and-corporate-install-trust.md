# Code Signing, Gatekeeper/SmartScreen, and Corporate No-Admin Install Trust (`ssr-6qm.2`)

**Reader Takeaway:** Corporate laptops without admin rights require native platform code signing on both macOS and Windows. On macOS (`darwin/arm64`), only Apple Developer Program signing ($99/yr) plus notarization passes Gatekeeper and enables MDM/EDR Team-ID allowlisting. On Windows (`windows/amd64`, `windows/arm64`), use Azure Artifact Signing ($9.99/mo Basic SKU) or SignPath Foundation ($0 for established OSI OSS) to satisfy Smart App Control, PowerShell `AllSigned`, and AppLocker/WDAC.

**Research Question:** How should `sesame-street-reader` (a Go CLI + Python sidecar) be distributed to non-engineers on corporate-managed laptops without local administrator rights across `darwin/arm64`, `windows/amd64`, and `windows/arm64`? Specifically:
- What are the exact OS trust mechanics (macOS Gatekeeper/quarantine and Windows SmartScreen/MOTW/AppLocker/WDAC/Smart App Control)?
- What free and low-cost code signing options exist?
- How viable are Homebrew and WinGet on locked-down corporate laptops?

**Bottom Line:**
- **macOS (`darwin/arm64`):** Apple Silicon requires every native `arm64` binary to have at least an ad-hoc signature, which Go's linker emits automatically. Unquarantined binaries downloaded via `curl` or a **Homebrew Formula** run without Gatekeeper prompts. However, any **browser download** or **Homebrew Cask** attaches `com.apple.quarantine` and hits a hard Gatekeeper block. macOS 15 Sequoia removed the Control-click override, and corporate MDM commonly locks out *Open Anyway*. Because Apple is the sole root of trust, **Apple Developer Program ($99/yr) + `codesign` + `notarytool`** is the only path that passes Gatekeeper and enables enterprise MDM/EDR Team-ID allowlisting.
- **Windows (`windows/amd64`, `windows/arm64`):** CLI downloaders (`curl.exe`, `Invoke-WebRequest`) and trusted WinGet sources avoid Mark-of-the-Web (`Zone.Identifier`), bypassing Explorer's MOTW SmartScreen prompt. However, **Windows 11 Smart App Control checks all executables regardless of MOTW**. PowerShell `AllSigned` blocks unsigned `.ps1` installers, and corporate **AppLocker / App Control for Business (WDAC)** blocks unsigned binaries in user-writable folders (`%LOCALAPPDATA%`). **EV certs no longer bypass SmartScreen** (removed in 2024).
  - The practical low-cost Windows signing options are **SignPath Foundation ($0)** (if `sesame-street-reader` is a public, established OSI-licensed OSS project meeting strict governance rules) or **Azure Artifact Signing ($9.99/month Basic SKU)** for immediate, automated OIDC CI signing without OSS reputation prerequisites.
- **Sigstore / GitHub Artifact Attestations:** Free SLSA v1.0 provenance (`gh attestation verify`) helps with IT security review. It provides **zero** Gatekeeper, SmartScreen, Smart App Control, AppLocker, or PowerShell `AllSigned` trust.
- **Package managers without admin rights:** **WinGet (`winget install --scope user`)** is highly viable on corporate Windows when not disabled by MDM. Its `portable` `.exe`/`.zip` manifests install to `%LOCALAPPDATA%` with no UAC and fall back from symlinks to NTFS hardlinks plus user `PATH` when non-admin users lack symlink privilege. **Homebrew** works well *only if IT already provisioned `/opt/homebrew`*. Self-service non-admin Homebrew under `$HOME` exceeds the 13-byte Apple Silicon prefix limit, drops to Tier 3 (unsupported), breaks bottle relocation, and fails behind TLS-inspecting corporate proxies.

---

## 1. macOS (`darwin/arm64`) Gatekeeper, Quarantine, and Corporate MDM

### 1.1 Mandatory Apple Silicon (`arm64`) Code Signing vs. Gatekeeper

macOS enforces **two distinct security layers** on Apple Silicon (`darwin/arm64`) that are frequently conflated. The diagram below traces how both layers evaluate a native `arm64` Go binary at launch.

```mermaid
flowchart TD
    Start["Launch native arm64 Mach-O binary"] --> KernelSig{"Valid code signature attached?"}
    KernelSig -->|No or mutated post-link| Kill["Kernel terminates with SIGKILL"]
    KernelSig -->|Yes: ad-hoc or Developer ID| XProtect["XProtect checks for known malware on first open"]
    XProtect --> QuarCheck{"Has com.apple.quarantine xattr?"}
    QuarCheck -->|No| RunNoQuar["Executes without Gatekeeper prompt"]
    QuarCheck -->|Yes| DevID{"Developer ID signed and Apple notarized?"}
    DevID -->|Yes| RunNotarized["Allowed by Gatekeeper"]
    DevID -->|No| Blocked["Blocked by Gatekeeper: requires Privacy & Security Open Anyway"]
```

**Layer 1 — Kernel execution policy (mandatory `arm64` signature):**
- **Finding:** Starting in macOS 11 Big Sur, Apple Silicon **does not permit native `arm64` Mach-O code to execute unless a valid code signature is attached** ([Apple Platform Security: Rosetta 2 on a Mac with Apple silicon](https://support.apple.com/guide/security/rosetta-2-on-a-mac-with-apple-silicon-secebb113be1/web); [macOS Big Sur 11.0.1 Universal Apps Release Notes](https://developer.apple.com/documentation/macos-release-notes/macos-big-sur-11_0_1-universal-apps-release-notes)).
- **Ad-hoc sufficiency:** An **ad-hoc signature** (`codesign -s -` or linker-generated) satisfies the kernel requirement. It is **not machine-bound**, so a binary ad-hoc-signed in CI verifies on any Apple Silicon Mac.
- **Invalidation failure:** If the signature is missing or invalidated after linking (for example, by `strip`, `upx`, or post-link binary patching without re-signing), the kernel immediately terminates the process with `SIGKILL` (`Code Signature Invalid`).
- **Go toolchain behavior:** Since Go 1.16, Go's internal linker automatically embeds an ad-hoc `LC_CODE_SIGNATURE` (`flags=0x20002`, `adhoc | linker-signed`, SHA-256 page hashes) for `darwin/arm64` binaries—including when cross-compiling from Linux or Intel hosts ([`cmd/internal/codesign/codesign.go`](https://go.dev/src/cmd/internal/codesign/codesign.go); [golang/go#42684](https://github.com/golang/go/issues/42684)). Standard `GOOS=darwin GOARCH=arm64 go build` binaries already pass the kernel execution check unless mutated post-link.

**Layer 2 — Gatekeeper (Developer ID + Apple Notarization):**
- **Finding:** An ad-hoc signature bears no cryptographic identity (`TeamIdentifier=not set`) and **cannot pass Gatekeeper** ([macOS Big Sur 11.0.1 Universal Apps Release Notes](https://developer.apple.com/documentation/macos-release-notes/macos-big-sur-11_0_1-universal-apps-release-notes); [Apple Platform Security: App code signing process in macOS](https://support.apple.com/guide/security/app-code-signing-process-sec3ad8e6e53/web)). Under default macOS Gatekeeper settings (macOS 10.15+), quarantined executables must be signed with an Apple-issued **Developer ID** certificate *and* **notarized by Apple**.
- **Sequoia (macOS 15+) UX hardening:** In August 2024, Apple removed the legacy **Control-click -> Open** Gatekeeper bypass ([Updates to runtime protection in macOS Sequoia](https://developer.apple.com/news/?id=saqachfa)). Users attempting to run an unnotarized quarantined binary now see *"Apple cannot check ... for malicious software"* (Move to Trash / Done). They must navigate to **System Settings -> Privacy & Security -> Open Anyway** ([Safely open apps on your Mac](https://support.apple.com/en-us/102445)).
- **Unquarantined malware scanning:** Even without quarantine, Apple Platform Security notes that *"all software in macOS is checked for known malicious content the first time it's opened, regardless of how it arrived on the Mac"* ([Gatekeeper and runtime protection in macOS](https://support.apple.com/guide/security/gatekeeper-and-runtime-protection-sec5599b66df/web)). This XProtect check blocks known malware, not benign unnotarized ad-hoc binaries.

### 1.2 `com.apple.quarantine` xattr Behavior by Delivery Channel

On macOS, `com.apple.quarantine` is applied by apps that opt into Launch Services File Quarantine (`LSFileQuarantineEnabled` in `Info.plist`; [Apple Developer Docs: `LSFileQuarantineEnabled`](https://developer.apple.com/documentation/bundleresources/information-property-list/lsfilequarantineenabled)) or explicitly call Launch Services quarantine APIs.

| Delivery Channel | Sets `com.apple.quarantine`? | Behavior for Ad-Hoc-Signed Go Binary (`darwin/arm64`) | Behavior for Developer ID + Notarized Binary |
| :--- | :---: | :--- | :--- |
| **Web browser download** (Safari, Chrome, Edge; extracted via Finder Archive Utility) | **Yes** (propagated on extraction) | **Blocked by Gatekeeper.** No Control-click override on macOS 15+. Requires *System Settings -> Privacy & Security -> Open Anyway* (often disabled by MDM). | **Allowed** (Gatekeeper verifies online notary ticket or stapled `.pkg`/`.dmg`/`.app` ticket; prompts once on first GUI launch). |
| **`curl` / `tar` / shell installer script** in Terminal | **No** | **Runs immediately** (Go's linker ad-hoc signature satisfies Apple Silicon kernel; no Gatekeeper quarantine prompt). Still subject to XProtect and enterprise EDR/MDM binary policies. | **Runs immediately**; also passes Team-ID-based enterprise EDR/MDM rules. |
| **Codex Desktop** *(invoking shell `curl`/installer vs. app-managed download)* | **Depends on mechanism** `[INFERENCE]` | If Codex Desktop runs `curl`/shell commands in a child shell, downloaded files do **not** get `com.apple.quarantine` automatically. If Codex Desktop downloads via an Electron/Chromium download handler with `LSFileQuarantineEnabled`, files **are** quarantined and blocked by Gatekeeper unless signed+notarized. | **Runs reliably** regardless of whether Codex Desktop's download path applies quarantine. |
| **Homebrew Tap — Formula** (`brew install <org>/<tap>/pkg`) | **No** (fetches via `curl`; ad-hoc signs bottles on Apple Silicon) | **Runs immediately** without Gatekeeper dialog (assuming Homebrew is already installed and tap is trusted). | **Runs immediately**; preferred when IT audits signing identities. |
| **Homebrew Tap — Cask** (`brew install --cask ...`) | **Yes** (explicitly applied via LaunchServices FFI) | **Blocked by Gatekeeper.** Homebrew explicitly quarantines cask downloads ([`extend/os/mac/cask/quarantine.rb`](https://raw.githubusercontent.com/Homebrew/brew/main/Library/Homebrew/extend/os/mac/cask/quarantine.rb)), **removed `--no-quarantine`** ([Homebrew/brew#20755](https://github.com/Homebrew/brew/issues/20755)), and ended support for casks failing Gatekeeper on Sept 1, 2026. | **Allowed** (passes Gatekeeper). |

### 1.3 Corporate macOS MDM & Security Restrictions

Corporate-managed Macs commonly deploy three layers that break unsigned or ad-hoc-signed binaries, even when delivered via `curl`:

| Corporate Control Layer | Enforcement Mechanism | Impact on Ad-Hoc-Signed Binaries |
| :--- | :--- | :--- |
| **Gatekeeper MDM Payload** (`com.apple.systempolicy.control`) | Locks `EnableAssessment=true`, sets `AllowIdentifiedDevelopers` (`true` for App Store + Developer ID; `false` for App Store only), and disables user overrides in System Settings ([`SystemPolicyControl`](https://developer.apple.com/documentation/devicemanagement/systempolicycontrol); [Apple Business: Gatekeeper configuration](https://support.apple.com/guide/business/gatekeeper-configuration-axmd2430181c/web)). | Non-admin users **cannot** click *Open Anyway* on a quarantined ad-hoc binary when overrides are disabled. |
| **Declarative Binary Execution Policies** (`com.apple.configuration.app.settings`, macOS 27+) | Supervised Macs enforce `AllowedBinaries` and `DeniedBinaries` rules that **require a code directory hash (`cdhash`) or Apple Team ID**; path prefixes alone are insufficient ([Homebrew for Mac Admins](https://docs.brew.sh/Homebrew-for-Mac-Admins)). | Ad-hoc binaries lack a Team ID (`TeamIdentifier=not set`), forcing per-release hash allowlisting. |
| **Enterprise EDR / Binary Authorization** (Santa, Jamf Protect, CrowdStrike) | Corporate security teams typically allowlist third-party CLI tools by **Developer ID Team ID**. | Without Developer ID signing + notarization, every release changes the binary hash and triggers security alerts or execution blocks. |

---

## 2. Windows (`windows/amd64`, `windows/arm64`) SmartScreen, MOTW, and Corporate Policies

### 2.1 Mark-of-the-Web (`Zone.Identifier`) and SmartScreen by Delivery Channel

On Windows NTFS volumes, browsers and Windows Attachment Manager record file provenance in an Alternate Data Stream named `Zone.Identifier` (`ZoneId=3` = Internet Zone; [Microsoft Learn: Per-site configuration by policy](https://learn.microsoft.com/en-us/deployedge/per-site-configuration-by-policy)). When a user launches an executable carrying MOTW, Windows Defender SmartScreen evaluates **publisher reputation** (Authenticode signing certificate) and **file hash reputation** ([SmartScreen reputation for Windows app developers](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation)).

| Delivery Channel | Attaches `Zone.Identifier` (`ZoneId=3`)? | Unsigned `.exe` / `.zip` Behavior | Signed `.exe` (Trusted Root CA) Behavior |
| :--- | :---: | :--- | :--- |
| **Browser download** (Edge, Chrome, Firefox) & Explorer `.zip` extract | **Yes** (propagated to extracted files) | **SmartScreen warning** (*"Windows protected your PC"* -> *More info* -> *Run anyway*). **Hard-blocked** if MDM sets `PreventOverrideForFilesInShell=1`. Reputation resets to zero on every new release. | Initial releases may show warning with **verified publisher name** until publisher/hash reputation accumulates; subsequent releases inherit publisher reputation. |
| **`Invoke-WebRequest`, `Invoke-RestMethod`, `curl.exe`** | **No** ([`about_Execution_Policies`](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies?view=powershell-7.6)) | Bypasses Explorer MOTW SmartScreen prompt—**but does NOT bypass Smart App Control, AppLocker, or WDAC.** | Runs cleanly; satisfies Smart App Control and enables AppLocker/WDAC publisher rules. |
| **WinGet (default `winget` community source)** | **Cleared / Trusted** (source `TrustLevel: Trusted`) | No Explorer MOTW prompt from WinGet itself—**but still subject to Smart App Control, AppLocker, and WDAC.** | Cleanest non-Store UX; satisfies Smart App Control and enterprise publisher rules. |
| **WinGet (private/custom REST source without `TrustLevel: ["Trusted"]`)** | **Yes (`ZoneId=3`)** ([`winget-cli#6362`](https://github.com/microsoft/winget-cli/issues/6362)) | Retains MOTW (enforced deterministically since WinGet `v1.29.280` PR `#6127`, which runs `UpdateInstallerFileMotwIfApplicable` after renaming to the final file extension). | Same as signed MOTW file; corporate IT must configure `TrustLevel: ["Trusted"]` on private REST sources. |

**Key SmartScreen facts from Microsoft's current (2026) documentation:**
- **EV certificates no longer bypass SmartScreen:** Microsoft removed instant SmartScreen reputation bypass for EV certificates in **2024** ([Code signing options for Windows app developers](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options); [SmartScreen reputation](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation)). Paying $400+/yr for EV solely for SmartScreen is no longer justified.
- **Reputation requires consistent signing:** SmartScreen reputation typically takes *"several weeks and hundreds of clean installs from a wide audience"* ([SmartScreen reputation](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation)). Unsigned binaries start from zero on every version. Enterprise IT can accelerate internal trust by submitting signed binaries via the [Microsoft Security Intelligence portal (WDSI)](https://www.microsoft.com/en-us/wdsi/filesubmission).
- **Corporate SmartScreen MDM (`SmartScreen` Policy CSP):** Enterprises commonly enforce `EnableSmartScreenInShell=1`, `PreventOverrideForFilesInShell=1` (removes the *"Run anyway"* bypass completely), and/or `EnableAppInstallControl=1` (blocks non-Store installs; [SmartScreen Policy CSP](https://learn.microsoft.com/en-us/windows/client-management/mdm/policy-csp-smartscreen)).

### 2.2 PowerShell `ExecutionPolicy` (`RemoteSigned` vs. `AllSigned`)

Group Policy and MDM set PowerShell execution policy through `MachinePolicy` and `UserPolicy`. Non-admin users **cannot** override those policies with `-Scope CurrentUser` or `-ExecutionPolicy Bypass` ([`about_Execution_Policies`](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies?view=powershell-7.6)).

| Policy Mode | Local & CLI-Fetched `.ps1` (No MOTW) | Browser/Email `.ps1` (Has `Zone.Identifier`) | Corporate Prevalence |
| :--- | :--- | :--- | :--- |
| **`RemoteSigned`** | Allowed (`Invoke-WebRequest` / `curl.exe` scripts run without signing). | Blocked unless unblocked with `Unblock-File`. | Common baseline |
| **`AllSigned`** | **Blocked** unless signed with a valid Authenticode signature from a trusted publisher. | **Blocked** unless signed with a valid Authenticode signature from a trusted publisher. | Common on hardened corporate laptops |

**Implication for `sesame-street-reader`:** An unsigned `install.ps1` fails immediately under `AllSigned`. If Windows onboarding uses a PowerShell installer script (`install.ps1`), sign it with the same Authenticode pipeline (both Azure Artifact Signing and SignPath Foundation support `.ps1` Authenticode signing). Alternatively, avoid `.ps1` installers entirely by distributing via WinGet `portable` or direct binary invocation.

### 2.3 Corporate AppLocker, App Control for Business (WDAC), and Smart App Control

| Control Mechanism | Trigger Scope | Effect on Unsigned User-Space Binary (`%LOCALAPPDATA%`) | How Authenticode Signing Helps |
| :--- | :--- | :--- | :--- |
| **Smart App Control** (Windows 11 Enforcement Mode) | **All executables**—*not* just MOTW/internet downloads ([SmartScreen reputation](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation); [Smart App Control overview](https://learn.microsoft.com/en-us/windows/apps/develop/smart-app-control/overview)) | **Hard-blocked** unless Microsoft's cloud app intelligence already predicts the exact binary hash is safe. | **Immediate execution allowed** when signed with a CA in the Microsoft Trusted Root Program (even when cloud intelligence has no prediction yet). |
| **App Control for Business** *(formerly WDAC)* | Kernel-enforced security boundary across the whole device ([App Control & AppLocker Overview](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/app-control-for-business/appcontrol-and-applocker-overview)) | **Hard-blocked** unless explicitly hash-allowlisted, allowed via Intelligent Security Graph (ISG), or deployed via an authorized Managed Installer (Intune/SCCM). | Enables corporate IT to create a durable **Signer / Publisher rule** once rather than re-approving file hashes on every release. |
| **AppLocker** | User/group-scoped allowlisting (Publisher, Path, Hash rules) ([App Control & AppLocker Overview](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/app-control-for-business/appcontrol-and-applocker-overview)) | Default rules allow only `%PROGRAMFILES%\*` and `%WINDIR%\*`; **user-writable paths (`%LOCALAPPDATA%`, `%USERPROFILE%`) are blocked** for unsigned `.exe`/`.ps1`. | Enables IT to approve the tool via a **Publisher rule** even when installed in `%LOCALAPPDATA%` without admin rights. |

---

## 3. Free & Low-Cost Code Signing Options

### 3.1 Side-by-Side Comparison

| Option | Direct Cost | Platforms Covered | Eligibility & Friction | CI Integration (GitHub Actions) | Gatekeeper / SmartScreen / Smart App Control |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Apple Developer Program + Notarization** | **$99 USD / year** | macOS (`darwin/arm64`, `darwin/amd64`) | Individual or Organization (Org needs D-U-N-S) in 220+ regions | `macos-latest` runner: temp keychain + `codesign` + `xcrun notarytool submit --wait` (API key `.p8`) | **Passes macOS Gatekeeper** (only viable option); enables MDM/EDR Team-ID allowlisting. |
| **SignPath Foundation (OSS)** | **$0 (Free)** | Windows Authenticode (`.exe`, `.dll`, `.msi`, `.msix`, `.ps1`), NuGet, JAR, etc. (**No Apple Developer ID**) | **Strict:** Public OSI OSS only (no commercial dual-license), already released, **verifiable project reputation**, MFA, published Code Signing Policy, GitHub-hosted runners only, **manual approval per release** | `actions/upload-artifact` + `signpath/github-action-submit-signing-request@v3` | OV-level cert issued to **SignPath Foundation**; passes Smart App Control; publisher identity carries SignPath Foundation's trust (new hashes may still build reputation). |
| **Azure Artifact Signing** *(formerly Trusted Signing)* | **$9.99 / month** (Basic: 5,000 sigs/mo) or **$99.99 / mo** (Premium: 100k sigs/mo); requires paid Azure sub | Windows Authenticode (all `SignTool` types: `.exe`, `.dll`, `.msi`, `.msix`, `.ps1`) (**No Apple Developer ID**) | **Orgs:** US, CA, EU, UK, AU, NZ, JP, KR, SG, CH, NO, IL. **Individuals:** **US & Canada only** (gov ID + Entra Verified ID Face Check; legal name on cert). No OSS or prior-reputation gate. | `azure/login@v3` (OIDC, no long-lived secrets) + `azure/artifact-signing-action@v2` on `windows-2022`/`windows-2025` (can cross-sign `windows/arm64` PE binaries; ARM64 runners not supported yet) | **Passes Smart App Control immediately** (Microsoft Trusted Root CA); SmartScreen warns on initial releases until publisher reputation builds organically across versions. |
| **Traditional OV CA** (DigiCert, Sectigo, etc.) | **$150–$300+ / year** (+ cloud HSM fees) | Windows Authenticode | Worldwide org/individual vetting; mandatory FIPS HSM since June 2023 | Vendor-specific cloud HSM CLI (`signtool` + PKCS#11/KSP) | Functionally equivalent to Azure Artifact Signing for SmartScreen & Smart App Control. |
| **Sigstore / GitHub Artifact Attestations** (`actions/attest-build-provenance`) | **$0 (Free)** | Platform-agnostic (any binary/archive/container) | Any GitHub repository (public uses Sigstore Public Good Instance + Rekor; private uses GitHub's private instance) | Single workflow step (`actions/attest-build-provenance`), verified with `gh attestation verify` | **None.** Does **NOT** satisfy macOS Gatekeeper, Windows SmartScreen, Smart App Control, AppLocker, WDAC, or PowerShell `AllSigned`. |

### 3.2 Detailed Findings per Option

#### Apple Developer Program + Notarization

- **Cost & Enrollment:** Costs **$99 USD/year** ([Membership Details](https://developer.apple.com/programs/whats-included/)). Individual accounts verify personal identity. Organization accounts require a D-U-N-S Number and binding-authority verification ([Program Enrollment](https://developer.apple.com/help/account/membership/program-enrollment/)).
- **Signing & Notarization Steps for a Go CLI binary** ([Notarizing macOS software before distribution](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution); [Creating distribution-signed code for macOS](https://developer.apple.com/documentation/xcode/creating-distribution-signed-code-for-the-mac)):
  1. Sign with a `Developer ID Application: <Team Name> (<Team ID>)` certificate.
  2. Enable Hardened Runtime (`-o runtime`), secure timestamp (`--timestamp`), force replace Go's ad-hoc signature (`-f`), and pass an explicit reverse-DNS code-signing identifier (`-i <bundle-id>`) for non-bundled Mach-O binaries:
     ```sh
     codesign -s "Developer ID Application: <Name> (<TeamID>)" -f --timestamp -o runtime -i "com.example.sesame-street-reader" ./sesame-street-reader
     ```
  3. Package into a `.zip` (`ditto -c -k`), `.dmg`, or signed `.pkg` and submit via `xcrun notarytool submit`. Legacy `altool` was shut down Nov 1, 2023 ([TN3147](https://developer.apple.com/documentation/technotes/tn3147-migrating-to-the-latest-notarization-tool)).
- **CI Authentication:** Use an **App Store Connect API key** (`.p8` + `--issuer <UUID>` + `--key-id <KEY_ID>` + `--key <path>`) instead of a personal Apple ID password ([TN3147](https://developer.apple.com/documentation/technotes/tn3147-migrating-to-the-latest-notarization-tool)). Import the `.p12` certificate into an ephemeral keychain on GitHub's `macos-latest` runner using `security create-keychain`, `security import`, and `security set-key-partition-list -S apple-tool:,apple:` ([GitHub Docs: Installing an Apple certificate on macOS runners](https://docs.github.com/en/actions/how-tos/deploy/deploy-to-third-party-platforms/sign-xcode-applications)).
- **Stapling caveat for standalone CLI binaries:** *"Although tickets are created for standalone binaries, it's not currently possible to staple tickets to them"*—nor to `.zip` archives directly ([Customizing the notarization workflow](https://developer.apple.com/documentation/security/customizing-the-notarization-workflow)). For raw Mach-O binaries inside a `.zip` or `.tar.gz`, Gatekeeper performs an online lookup against Apple's ticket server on first run. Wrap the CLI in a signed, notarized, and stapled `.pkg` or `.dmg` if offline corporate verification is required.
- **Operational limits:** Most notarizations finish in under 5 minutes (98% within 15 minutes). Apple advises keeping submissions under 75/day ([Customizing the notarization workflow](https://developer.apple.com/documentation/security/customizing-the-notarization-workflow)).

#### SignPath Foundation (OSS)

- **Cost & Model:** Free for approved OSS projects. SignPath Foundation holds the HSM-backed OV-level code signing certificate issued to **"SignPath Foundation"** and lets eligible projects sign through SignPath.io ([SignPath Foundation](https://signpath.org/); [Microsoft Learn: Code signing options](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options)).
- **Eligibility & Governance Barriers** ([SignPath Foundation Terms](https://signpath.org/terms)):
  - **Strict OSS-only:** Requires an OSI-approved license, no commercial dual-licensing, and no proprietary components.
  - **Already released & verifiable reputation:** SignPath states: *"we cannot sign binaries based on source code that nobody knows. For executable programs that may be downloaded and executed based on our signature, we require a certain verifiable reputation."* This rules out brand-new, private, or internal-only projects until public adoption exists.
  - **Contributor & policy controls:** Requires MFA for all contributors and a public **Code Signing Policy** page on homepage and release pages naming SignPath.io, SignPath Foundation, Authors/Reviewers/Approvers, and a privacy policy.
  - **Build & approval gates:** Enforces PE version/product metadata attributes (`file metadata restrictions`). Builds must run exclusively on **GitHub-hosted runners**, and **every release requires manual human approval** in SignPath before signing executes.
- **CI Integration:** Upload the unsigned build via `actions/upload-artifact@v4+` and submit via `signpath/github-action-submit-signing-request@v3`. The action verifies GitHub Actions origin metadata and optional GitHub branch rulesets ([SignPath Docs: GitHub](https://docs.signpath.io/trusted-build-systems/github)).
- **Supported Formats:** Supports Windows Authenticode (`.exe`, `.dll`, `.msi`, `.msix`, `.ps1`), NuGet, JAR, and more ([Artifact Configuration Reference](https://docs.signpath.io/artifact-configuration/reference)). It does **not** issue Apple Developer ID certificates.

#### Azure Artifact Signing (formerly Azure Trusted Signing)

**Pricing & Billing** ([Change the account SKU](https://learn.microsoft.com/en-us/azure/artifact-signing/how-to-change-sku); [Pricing](https://azure.microsoft.com/en-us/pricing/details/artifact-signing/); [FAQ](https://learn.microsoft.com/en-us/azure/artifact-signing/faq)):

| SKU | Monthly Price | Included Signatures | Certificate Profiles | Overage |
| :--- | :--- | :--- | :--- | :--- |
| **Basic** | **$9.99/month** | 5,000 / month | 1 of each type | $0.005 / signature |
| **Premium** | **$99.99/month** | 100,000 / month | 10 of each type | $0.005 / signature |

- Billing begins immediately on account creation and is **not pro-rated**.
- Requires a **paid Azure subscription**; free, trial, and sponsored subscriptions are explicitly unsupported.

**Eligibility & Identity Validation** ([Quickstart](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart); [FAQ](https://learn.microsoft.com/en-us/azure/artifact-signing/faq)):
- **Organizations:** Public Trust is available in USA, Canada, EU, UK, Australia, New Zealand, Japan, South Korea, Singapore, Switzerland, Norway, and Israel. Microsoft's overview table in [Code signing options](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options) summarizes the core US/CA/EU/UK markets.
- **Individuals:** Available in **USA and Canada only**. Requires an Azure billing account of type `Individual` matching a government-issued ID plus Microsoft Entra Verified ID Face Check via Microsoft Authenticator. The certificate `CN` must be the individual's legal name; custom `CN` or `O` values are not allowed.

**Technical, CI & OS Trust Details:**
- **Short-lived certs + mandatory timestamping:** Certificates have **3-day validity** and are FIPS 140-3 Level 3 HSM-backed. RFC 3161 timestamping (`http://timestamp.acs.microsoft.com`) is mandatory so signatures remain valid after 3 days ([Signing integrations](https://learn.microsoft.com/en-us/azure/artifact-signing/how-to-signing-integrations); [FAQ](https://learn.microsoft.com/en-us/azure/artifact-signing/faq)).
- **CI Integration:** The official GitHub Action [`azure/artifact-signing-action@v2`](https://github.com/azure/artifact-signing-action) authenticates via OIDC (`azure/login@v3`, zero long-lived secrets) on `windows-2022` and `windows-2025` runners. The action does not yet run on Windows ARM64 runners, but x64 `signtool.exe` on `windows-latest` signs `windows/arm64` PE `.exe` binaries and `.ps1` scripts normally.
- **SmartScreen & Smart App Control:** Does **not** bypass SmartScreen on day 1; publisher reputation accrues across releases signed with the same profile. **Immediately satisfies Smart App Control** because certificates chain to the Microsoft Trusted Root Program (`Microsoft ID Verified Code Signing PCA 2021`, rolled out in the July 2021 Windows CTL update; [FAQ](https://learn.microsoft.com/en-us/azure/artifact-signing/faq)).

#### Sigstore / GitHub Artifact Attestations (`actions/attest-build-provenance`)

- **What it solves:** Generates cryptographically signed SLSA v1.0 Build Level 2 provenance (Level 3 with reusable workflows) via Sigstore ([GitHub Docs: Artifact attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations)). Public repos use the Sigstore Public Good Instance plus the Rekor transparency log; private repos use GitHub's private Sigstore instance. Consumers and corporate AppSec teams can verify exact source repo, commit SHA, and workflow via `gh attestation verify` (including offline verification).
- **What it does NOT solve:** Neither macOS (`syspolicyd`/Gatekeeper) nor Windows (`WinVerifyTrust`/SmartScreen/Smart App Control/AppLocker/WDAC/PowerShell) recognizes Sigstore or in-toto attestations. It is **complementary** to platform code signing, never a substitute.

---

## 4. Corporate No-Admin Viability: Homebrew vs. WinGet

### 4.1 Homebrew on Corporate macOS Apple Silicon (No Admin Rights)

| Scenario | Works Without Admin Rights? | What Works / What Breaks |
| :--- | :---: | :--- |
| **IT pre-provisioned `/opt/homebrew`** via MDM (official `.pkg` + `/var/tmp/.homebrew_pkg_user.plist` or root script) | **Yes (post-provision)** | Standard user owns `/opt/homebrew`; `brew install` of formulae requires **no sudo** ([Homebrew for Mac Admins](https://docs.brew.sh/Homebrew-for-Mac-Admins); [Installation](https://docs.brew.sh/Installation)). Third-party tap **formulae** download via `curl` (no `com.apple.quarantine`). |
| **Self-service default install** (`/opt/homebrew`) by non-admin user | **No** | Creating `/opt/homebrew` and setting ownership requires `sudo`/admin privileges. |
| **Self-service custom user prefix** (`--path "$HOME/..."` + `HOMEBREW_NO_SUDO=1`) | **Partially — Tier 3 (Unsupported)** | Apple Silicon Tier 1 bottle relocation requires the prefix to be **$\le 13$ bytes** (length of `/opt/homebrew`; [Support Tiers](https://docs.brew.sh/Support-Tiers#custom-prefixes)). Any `$HOME/...` path (e.g., `/Users/jsmith/brew`, 18 bytes) exceeds 13 bytes -> drops to **Tier 3 (unsupported)**, emits loud runtime warnings, breaks bottle relocation for many formulae, and falls back to building from source—which requires **Xcode Command Line Tools** (often blocked without admin/MDM). Protected folders (`Desktop`, `Documents`, `Downloads`) are rejected outright ([Installation](https://docs.brew.sh/Installation)). |
| **Behind corporate TLS-inspecting proxy / firewall / central `brew.env`** | **Fragile / Unsupported** | Homebrew marks TLS-intercepting proxies as **Unsupported** (`brew doctor` flags proxy certs; [Support Tiers](https://docs.brew.sh/Support-Tiers)). Requires firewall access to `formulae.brew.sh`, `ghcr.io`, `github.com`, and upstream release URLs ([Homebrew Package Policies](https://docs.brew.sh/Homebrew-Package-Policies)). IT can also block third-party taps via `/etc/homebrew/brew.env` (`HOMEBREW_FORBIDDEN_TAPS`, `HOMEBREW_SYSTEM_ENV_TAKES_PRIORITY=1`). |
| **Homebrew Casks without sudo** | **Restricted** | Casks requiring `.pkg` installers or `/Applications` write access fail when `HOMEBREW_NO_SUDO=1` (drag-and-drop `.app` casks need `--appdir="$HOME/Applications"`). All casks are **forcibly quarantined** and must pass Gatekeeper ([Homebrew/brew#20755](https://github.com/Homebrew/brew/issues/20755)). |

**Verdict for macOS:** Publish a Homebrew tap **Formula** (never a Cask) as a convenience channel for users who *already* have Homebrew provisioned—**do not** require non-engineers on locked-down Macs to install Homebrew as a prerequisite.

### 4.2 WinGet (`winget install --scope user`) on Corporate Windows (No Admin Rights)

WinGet (`Microsoft.DesktopAppInstaller`) ships pre-installed per-user on Windows 11 and modern Windows 10. It natively supports **user-scope portable CLI packages**: `installerType: portable` for standalone `.exe` files, or `installerType: zip` with `nestedInstallerType: portable` for `.zip` archives ([Spec #182](https://github.com/microsoft/winget-cli/blob/master/doc/specs/%23182%20-%20Support%20for%20installation%20of%20portable%20standalone%20apps.md); [Spec #140](https://github.com/microsoft/winget-cli/blob/master/doc/specs/%23140%20-%20ZIP%20Support.md)).

The flowchart below shows WinGet's non-admin portable installation and `PATH` fallback logic, verified against `microsoft/winget-cli` source ([`PortableFlow.cpp`](https://github.com/microsoft/winget-cli/blob/master/src/AppInstallerCLICore/Workflows/PortableFlow.cpp), [`PortableInstaller.cpp`](https://github.com/microsoft/winget-cli/blob/master/src/AppInstallerCLICore/PortableInstaller.cpp)).

```mermaid
flowchart TD
    Start["winget install --scope user"] --> Extract["Extract to Packages dir and write HKCU entry"]
    Extract --> AliasCheck{"Command alias differs from exe name?"}
    AliasCheck -->|Yes| Hardlink["Create same-dir NTFS hardlink or copy_file fallback"]
    AliasCheck -->|No| SymCheck{"CreateSymlink succeeds and not ArchiveBinariesDependOnPath?"}
    Hardlink --> SymCheck
    SymCheck -->|Yes| LinksPath["Create symlink in WinGet Links and add to HKCU PATH"]
    SymCheck -->|No: lacks symlink privilege| DirectPath["Add package install dir directly to HKCU PATH"]
    LinksPath --> NewTerm["Open new terminal or app to observe PATH"]
    DirectPath --> NewTerm
```

**Verified non-admin mechanics (`PortableInstaller.cpp:155-209`, `PortableFlow.cpp:224-231`):**
- **No admin / no UAC required:** Portable manifests default to **User scope** (`--scope user`). WinGet extracts binaries into `%LOCALAPPDATA%\Microsoft\WinGet\Packages\<PackageId>_<Source>\` and writes an `HKCU` Apps & Features entry, enabling clean `winget upgrade` and `winget uninstall` without elevation.
- **Standard symlink path:** Normally, WinGet creates a symlink in `%LOCALAPPDATA%\Microsoft\WinGet\Links\<alias>.exe` pointing to the binary in `Packages\...` and adds `WinGet\Links` to the user's `HKCU` `PATH`.
- **Non-admin symlink fallback:** Standard corporate Windows users without local admin rights or Developer Mode lack `SeCreateSymbolicLinkPrivilege`, so `CreateSymlink` fails. If `PortableCommandAlias` / `Commands` differs from the `.exe` filename, WinGet creates a **same-directory NTFS hardlink** (no admin required; falls back to `copy_file` if hardlinks fail). When `Filesystem::CreateSymlink` fails (or when the manifest sets `ArchiveBinariesDependOnPath: true`), WinGet adds the package's install directory directly to the user's `HKCU` `PATH` (`AddToPathVariable`).
- **Session reload:** Users must open a new terminal or app process to observe the updated `PATH`.
- **ZIP support:** A single `.zip` manifest can declare `InstallerType: zip`, `NestedInstallerType: portable`, and multiple `NestedInstallerFiles` entries (`RelativeFilePath` + `PortableCommandAlias`), with both `x64` and `arm64` entries in the same manifest.

**Corporate WinGet blockers to plan around:**

| Blocker | Cause / Policy | Impact & Mitigation |
| :--- | :--- | :--- |
| **MDM / Group Policy restrictions** (`DesktopAppInstaller` Policy CSP) | IT can disable WinGet (`EnableAppInstaller=0`), disable the public `winget` community source (`EnableDefaultSource=0`), or restrict allowed sources (`EnableAllowedSources`; [DesktopAppInstaller Policy CSP](https://learn.microsoft.com/en-us/windows/client-management/mdm/policy-csp-desktopappinstaller)). | Keep a direct signed binary/archive fallback for locked-down orgs. |
| **Local manifests require admin** | `winget install --manifest <file.yaml>` is disabled by default and requires an administrator to run `winget settings --enable LocalManifestFiles` ([`winget install` docs](https://learn.microsoft.com/en-us/windows/package-manager/winget/install)). | Publish to the public **winget-pkgs** community repository or a corporate private REST source with `TrustLevel: ["Trusted"]`. |
| **OS execution controls still apply** | WinGet verifies SHA-256 hashes, but binaries under `%LOCALAPPDATA%\Microsoft\WinGet\Packages\` remain subject to Smart App Control, AppLocker, and WDAC. | **Authenticode signing remains necessary** for locked-down corporate laptops. |

---

## 5. Practical Recommendation Matrix for `sesame-street-reader`

| Priority | Action | Cost | Solves |
| :---: | :--- | :--- | :--- |
| **1** | **Apple Developer Program + `codesign` + `notarytool` in GitHub Actions** (`macos-latest`, App Store Connect API key) | **$99/yr** | Eliminates macOS Gatekeeper blocks across browser downloads, Codex Desktop, and future `.pkg`/`.dmg`/Cask delivery; enables corporate MDM/EDR Team-ID allowlisting. |
| **2** | **Windows Authenticode signing via Azure Artifact Signing (Basic SKU)** via `azure/artifact-signing-action@v2` (OIDC) — *or* **SignPath Foundation** once `sesame-street-reader` is public OSS with verifiable adoption | **$9.99/mo** (~$120/yr) *(or $0 via SignPath)* | Immediately satisfies Windows 11 **Smart App Control**, enables corporate **AppLocker/WDAC Publisher rules** for `%LOCALAPPDATA%` installs, signs `.ps1` installers for PowerShell `AllSigned`, and builds durable SmartScreen publisher reputation. |
| **3** | **Add `actions/attest-build-provenance`** to release workflows | **$0** | Provides SLSA v1.0 build provenance (`gh attestation verify`) for corporate AppSec review; zero OS-trust substitution, low effort. |
| **4** | **Delivery channels for no-admin corporate users:**<br>• **macOS:** Direct signed+notarized binary/tarball installer (no Homebrew prerequisite) + optional Homebrew tap **Formula** for users with IT-provisioned `/opt/homebrew`.<br>• **Windows:** Publish signed `windows/amd64` + `windows/arm64` `.zip` (portable) to **WinGet (`winget-pkgs`)** + direct signed binary/archive fallback (for orgs with `EnableAppInstaller=0` or `EnableDefaultSource=0`). | **$0** | Covers both managed-package-manager users and locked-down corporate laptops with zero admin elevation. |

---

## 6. Primary Sources

1. **Apple Platform Security — Rosetta 2 & Mandatory Apple Silicon Signing:**
   - [support.apple.com/guide/security/rosetta-2-on-a-mac-with-apple-silicon-secebb113be1/web](https://support.apple.com/guide/security/rosetta-2-on-a-mac-with-apple-silicon-secebb113be1/web)
2. **Apple Developer Documentation — macOS Big Sur 11.0.1 Universal Apps Release Notes (Ad-Hoc Signing):**
   - [developer.apple.com/documentation/macos-release-notes/macos-big-sur-11_0_1-universal-apps-release-notes](https://developer.apple.com/documentation/macos-release-notes/macos-big-sur-11_0_1-universal-apps-release-notes)
3. **Apple Platform Security — App Code Signing Process & Gatekeeper:**
   - [App code signing](https://support.apple.com/guide/security/app-code-signing-process-sec3ad8e6e53/web)
   - [Gatekeeper and runtime protection](https://support.apple.com/guide/security/gatekeeper-and-runtime-protection-sec5599b66df/web)
4. **Apple Developer News — macOS Sequoia Gatekeeper Override Removal (Aug 2024):**
   - [developer.apple.com/news/?id=saqachfa](https://developer.apple.com/news/?id=saqachfa)
   - [Safely open apps on your Mac (102445)](https://support.apple.com/en-us/102445)
5. **Apple Developer Documentation — `LSFileQuarantineEnabled` & MDM `SystemPolicyControl`:**
   - [`LSFileQuarantineEnabled`](https://developer.apple.com/documentation/bundleresources/information-property-list/lsfilequarantineenabled)
   - [`SystemPolicyControl`](https://developer.apple.com/documentation/devicemanagement/systempolicycontrol)
   - [Apple Business Gatekeeper Configuration](https://support.apple.com/guide/business/gatekeeper-configuration-axmd2430181c/web)
6. **Apple Developer Documentation — Signing, Packaging, and Notarizing (`codesign` & `notarytool`):**
   - [Notarizing macOS software](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution)
   - [Customizing the notarization workflow](https://developer.apple.com/documentation/security/customizing-the-notarization-workflow)
   - [Creating distribution-signed code](https://developer.apple.com/documentation/xcode/creating-distribution-signed-code-for-the-mac)
   - [Packaging Mac software](https://developer.apple.com/documentation/xcode/packaging-mac-software-for-distribution)
   - [TN3147: Migrating to `notarytool`](https://developer.apple.com/documentation/technotes/tn3147-migrating-to-the-latest-notarization-tool)
   - [Apple Developer Program Membership Details](https://developer.apple.com/programs/whats-included/)
7. **Go Toolchain Source — `darwin/arm64` Linker Ad-Hoc Code Signing:**
   - [`go.dev/src/cmd/internal/codesign/codesign.go`](https://go.dev/src/cmd/internal/codesign/codesign.go)
   - [golang/go#42684](https://github.com/golang/go/issues/42684)
8. **GitHub Docs — Apple Certs on macOS Runners & Artifact Attestations:**
   - [Installing an Apple certificate on macOS runners](https://docs.github.com/en/actions/how-tos/deploy/deploy-to-third-party-platforms/sign-xcode-applications)
   - [Artifact attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations)
9. **Microsoft Learn — Windows Code Signing, SmartScreen, Smart App Control, App Control/AppLocker, PowerShell:**
   - [Code signing options for Windows app developers](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options)
   - [SmartScreen reputation](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation)
   - [SmartScreen Policy CSP](https://learn.microsoft.com/en-us/windows/client-management/mdm/policy-csp-smartscreen)
   - [Smart App Control overview](https://learn.microsoft.com/en-us/windows/apps/develop/smart-app-control/overview)
   - [App Control and AppLocker Overview](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/app-control-for-business/appcontrol-and-applocker-overview)
   - [`about_Execution_Policies`](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies?view=powershell-7.6)
10. **Microsoft Azure Artifact Signing:**
    - [Pricing](https://azure.microsoft.com/en-us/pricing/details/artifact-signing/)
    - [Change account SKU](https://learn.microsoft.com/en-us/azure/artifact-signing/how-to-change-sku)
    - [Quickstart & Prerequisites](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart)
    - [Signing integrations](https://learn.microsoft.com/en-us/azure/artifact-signing/how-to-signing-integrations)
    - [FAQ](https://learn.microsoft.com/en-us/azure/artifact-signing/faq)
    - [`azure/artifact-signing-action`](https://github.com/azure/artifact-signing-action)
11. **SignPath Foundation:**
    - [Homepage](https://signpath.org/)
    - [Terms & OSS Conditions](https://signpath.org/terms)
    - [GitHub Trusted Build System](https://docs.signpath.io/trusted-build-systems/github)
    - [Artifact Configuration Reference](https://docs.signpath.io/artifact-configuration/reference)
12. **Homebrew Documentation & Source:**
    - [Installation](https://docs.brew.sh/Installation)
    - [Homebrew for Mac Admins](https://docs.brew.sh/Homebrew-for-Mac-Admins)
    - [Support Tiers (Custom Prefixes & Proxies)](https://docs.brew.sh/Support-Tiers)
    - [Homebrew Package Policies](https://docs.brew.sh/Homebrew-Package-Policies)
    - [Cask Quarantine FFI (`quarantine.rb`)](https://raw.githubusercontent.com/Homebrew/brew/main/Library/Homebrew/extend/os/mac/cask/quarantine.rb)
    - [Removal of `--no-quarantine` (`Homebrew/brew#20755`)](https://github.com/Homebrew/brew/issues/20755)
13. **WinGet Documentation, Specs & Source:**
    - [`winget install` Command](https://learn.microsoft.com/en-us/windows/package-manager/winget/install)
    - [WinGet Troubleshooting](https://learn.microsoft.com/en-us/windows/package-manager/winget/troubleshooting)
    - [DesktopAppInstaller Policy CSP](https://learn.microsoft.com/en-us/windows/client-management/mdm/policy-csp-desktopappinstaller)
    - [Portable Spec #182](https://github.com/microsoft/winget-cli/blob/master/doc/specs/%23182%20-%20Support%20for%20installation%20of%20portable%20standalone%20apps.md)
    - [ZIP Support Spec #140](https://github.com/microsoft/winget-cli/blob/master/doc/specs/%23140%20-%20ZIP%20Support.md)
    - [`PortableFlow.cpp`](https://github.com/microsoft/winget-cli/blob/master/src/AppInstallerCLICore/Workflows/PortableFlow.cpp)
    - [`PortableInstaller.cpp`](https://github.com/microsoft/winget-cli/blob/master/src/AppInstallerCLICore/PortableInstaller.cpp)
    - [MOTW behavior (`winget-cli#6362`)](https://github.com/microsoft/winget-cli/issues/6362)
