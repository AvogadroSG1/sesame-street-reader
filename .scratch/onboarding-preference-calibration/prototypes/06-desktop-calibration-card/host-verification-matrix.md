# Desktop MCP Host Verification Matrix & Operator Checklist (`Ticket 06`)

**Status:** Provisional MCP App contract — **sandboxed logic/protocol checks passed; live desktop GUI host verification and visual aesthetics review remain unverified `[MANUAL-PREREQ]` / `[ASSUMPTION]` gates.** Do **not** publish desktop MCP App compatibility claims or freeze provisional wire schemas until observed real-host evidence is recorded below.

---

## 1. Observed Sandboxed Verification (Complete)

- **Date:** `2026-12-23`
- **Workstation / Runtime:** macOS `27.2.0` (`arm64`), `bun 1.4.5`, Seatbelt OS sandbox via `run_prototype_sandbox.py` (`--check` exited `0`; writes confined to prototype run dir, network blocked, host secrets stripped).
- **Artifacts Verified:**
  - `calibration-card.html`: `54,107` bytes (`956` lines; includes standalone browser demo fixtures; pure `<script id="calibration-card-core">` is `23,398` bytes).
  - `verify_card.mjs`: `9/9` assertions **PASS** inside Seatbelt sandbox.

| Check | Scope | Observed Result |
| --- | --- | --- |
| Static offline CSP & security audit | Zero `http(s)://`, `<script src>`, `<link stylesheet>`, `@import`, `fetch`, `XHR`, `WebSocket`, `innerHTML`, `outerHTML`, `insertAdjacentHTML`, `document.write`, `eval`, `new Function`; `< 65,536` B | **PASS** (`54,107 B`, 0 forbidden patterns) |
| Test A — Full `serverTools` host | `ui/initialize` (`inline`), `ui/notifications/initialized`, `_meta`-free `ui/notifications/tool-result` (Cursor `#158703`), skip exclusion, direct `preview_calibration` + `update_target_values(if_match)` | **PASS** |
| Test B — Degraded host (`serverTools: false`) | Zero `tools/call`; explicit rating handoff via `ui/update-model-context` + `ui/message`; `auto_save: false`, `save_approved: false`; zero raw Document prose leakage; Save hard-blocked | **PASS** |
| Test C — Numeric precision round-trip | Small nonzero float `0.00125`, `int64` midpoint `18`, whole float `15` (`"15.0"`), `-0` -> `"0.0"`; exact numeric values preserved without re-parsing display strings | **PASS** |
| Test D — Stale `if_match` mismatch | Server rejects stale `if_match`; approval invalidated (`previewStale: true`); Save blocked with zero unconditional fallback; requires fresh `preview_calibration` + new `if_match`; token never leaked to chat messages | **PASS** |
| Test E — Timeout / ambiguous save outcome | Transport timeout enters `saveState: "unknown"`; zero blind retry; read-only `list_target_values` verification succeeds without writing | **PASS** |
| Test F — Empty selection & Cancel invariant | Deselecting all leaves disables both Save and Session-only (0 `tools/call`); Cancel remains enabled and exits with 0 disk writes and 0 session override | **PASS** |
| Test G — Omitted taxonomy & overrides | Separates `unavailable` (never `0`), `contradictory` (`tie`, `conflict`, `unrepresentable_midpoint`), `insufficient_evidence`; preserves existing `User Preferences` values, winning `Project Config` overrides, and Folder Grant `boundary_notices` | **PASS** |
| Test H — Session-only posture | Zero `update_target_values` calls; syncs `saved_to_disk: false` via `ui/update-model-context`; keeps configured targets distinct | **PASS** |

**Explicitly NOT verified in sandbox:** Real desktop GUI iframe mounting, real host CSP/sandbox headers, real `postMessage` host framing, real host approval dialogs on destructive `update_target_values`, Windows x64 rendering/IPC, and human visual aesthetics sign-off by Peter.

---

## 2. Observed vs. Unverified Desktop Host Matrix

No desktop GUI applications were launched or host config files mutated during Ticket `06`. Local app versions below were read-only inspected in Ticket `01`.

| Desktop Host | Platform | Version Observed / Target | Expected Progressive Tier | Sandboxed Protocol Evidence | Live Real-Host GUI Status | Specific Unverified Gap |
| --- | --- | --- | --- | --- | --- | --- |
| **Claude Desktop — Chat & MCPB Extensions** | macOS `arm64` | `19.39161.4` (installed locally) | Tier 1 (MCP App card + `serverTools`) | Tests A, C–H | **UNVERIFIED (manual prereq)** | Local stdio/MCPB inline iframe mount under zero-network CSP, `structuredContent` delivery, in-card `preview_calibration` + `update_target_values` approval UX, and whether Desktop Chat advertises `elicitation.form` for local stdio. |
| **Claude Desktop — Code Tab** | macOS `arm64` | `19.39161.4` (installed locally) | Tier 1 degraded (`serverTools: false` on Claude-Code-added servers) -> Tier 2/3 | Test B | **UNVERIFIED (manual prereq)** | Confirm `hostCapabilities.serverTools` accurately reflects disabled tool calls in local frame and verify clean `ui/update-model-context` / `ui/message` rating handoff. |
| **Claude Desktop (Chat/MCPB & Code)** | Windows `x64` | Latest stable Windows x64 build | Tier 1 / Tier 1 degraded | None (macOS workstation) | **UNVERIFIED (manual prereq)** | Windows WebView2/Electron iframe CSP, path display (`%APPDATA%` `User Preferences`), and `if_match` write behavior on NTFS. |
| **ChatGPT / Codex Desktop** | macOS `arm64` | `ChatGPT.app 26.1218.42203`, `codex-cli 0.179.0` (installed locally) | Tier 1 (when `enable_mcp_apps` enabled) else Tier 2 (flat elicitation, zero multi-select arrays) / Tier 3 | Tests A–H | **UNVERIFIED (manual prereq)** | Confirm whether local stdio MCP App mounts by default vs. behind `enable_mcp_apps = true`, negotiated MCP revision (`2025-11-25` vs `2026-07-28`), and flat-schema form elicitation rendering without `#64806` breakage. |
| **ChatGPT / Codex Desktop** | Windows `x64` | Latest stable Windows x64 build | Tier 1 (if enabled) / Tier 2 / Tier 3 | None (macOS workstation) | **UNVERIFIED (manual prereq)** | Windows x64 local stdio MCP App rendering and flat form elicitation parity. |
| **VS Code (GitHub Copilot Chat)** | macOS `arm64` | `1.151.1` (installed locally) | Tier 1 (`inline` only) / Tier 2 fallback | Tests A–H | **UNVERIFIED (manual prereq)** | Inline `ResizeObserver` sizing, in-card `tools/call` proxy, and degraded `ui/message` prefill-without-auto-send UX. |
| **VS Code (GitHub Copilot Chat)** | Windows `x64` | Latest stable Windows x64 build | Tier 1 (`inline` only) / Tier 2 fallback | None (macOS workstation) | **UNVERIFIED (manual prereq)** | Windows x64 Copilot Chat iframe CSP, `serverTools` proxying, and form elicitation. |
| **Oh My Pi (`omp`)** | macOS `arm64` & Windows `x64` | `omp/19.2.1` (macOS installed) | Tier 2 (`2026-07-28` form elicitation) -> Tier 3 (`ask`) | Protocol contract reviewed | **UNVERIFIED (manual prereq)** | Live stateless stdio `start_calibration` -> flat form elicitation / `ask` -> `preview_calibration` -> `update_target_values(if_match)` end-to-end run. |
| **Pi (`pi`)** | macOS `arm64` & Windows `x64` | `pi 1.7.0` (macOS installed) | Tier 4 (structured conversation; zero elicitation) | Protocol contract reviewed | **UNVERIFIED (manual prereq)** | Confirm `supportsFormElicitation(req) == false` prevents any `InputRequests` failure and full preview-before-save works cleanly in chat. |
| **Cursor / Grok Build** *(broader portability)* | macOS `arm64` & Windows `x64` | Not installed locally | Tier 1 (`structuredContent` only, ignoring `_meta`) | Test A (`_meta`-free) | **UNVERIFIED (optional portability)** | Confirm current release mounts `resources/read` (`#165222`) and passes `structuredContent` cleanly (`#158703`). |

---

## 3. Approved Provisional Wire-Contract & UX Refinements (Data Round 21)

Building and testing `calibration-card.html` surfaced concrete refinements adjudicated by Data (`Data-Round-ID: 21`, `Status: approved`) for `/to-spec`:

1. **Provisional explicit `_meta.ui.visibility: ["model", "app"]` on `update_target_values` (without expanding `list_target_values`):** Carry forward a provisional explicit app visibility declaration on `update_target_values` without granting write authority (hosts still enforce approval). **Production correction vs. prototype mock:** Do **not** adopt the prototype's mock `list_target_values({})` call or expand `list_target_values` app exposure — the real Go `list_target_values` handler requires a granted path and returns the effective cascade (which can mask personal `User Preferences` values under a winning `Project Config`). After an ambiguous/timeout save outcome, verify the exact personal snapshot through read-only `preview_calibration` (never retry, never fall back to project/CLI).
2. **Structured stale-precondition code on `update_target_values`:** Alongside the safe human-readable `"Nothing was written"` error text, return one structured stale-precondition code (`if_match_mismatch` / `stale_preview`) so cards deterministically invalidate approval and require a fresh preview without brittle substring matching alone.
3. **Path 1 direct paste vs. granted file paths:** Keep user-pasted inline Markdown agent-carried into `preview_calibration` (never echoing raw Document prose into `start_calibration` or degraded chat handoffs), while Folder-Granted `path` Documents may iterate inside the card via `{ kind: "document_path", path, directory?, rating }`.
4. **No-write session-only handoff honesty:** Choosing **Use for this session only** MUST make zero disk writes and MAY deliver selected overrides to the chat via `ui/update-model-context` (`saved_to_disk: false`) where supported; if a host cannot deliver the selected override to the chat, offer an explicit no-write handoff and **do not claim it was applied**.
5. **Pre-rating neutrality preserved over inline highlights:** Keep pre-rating excerpts strictly neutral (no scores, highlighted load cues, or implied correct rating). Reveal evidence and proposed Target Values only after rating; allow back-to-samples and re-preview without carrying over save approval for a changed patch.

---

## 4. Exact Step-by-Step Operator Verification Checklist (`[MANUAL-PREREQ]`)

**Run-blocking pre-release gate before publishing desktop compatibility claims or freezing the provisional MCP App contract:** Execute this checklist against the candidate binary in real desktop hosts using isolated preferences, verify at least one real desktop interactive flow end to end, and record exact host, version, platform, and behavior for each claimed **macOS `arm64`** or **Windows `x64`** path (leaving any unverified host/tier unclaimed).

### Pre-Flight Setup (Do Not Mutate Real User Preferences)
1. Build or install the candidate `sesame-street-reader` binary containing `start_calibration`, `preview_calibration`, `update_target_values(if_match)`, and `ui://sesame-street-reader/calibration-card.html` (production asset only — do **not** ship the prototype shell or standalone demo fixtures).
2. Create an isolated scratch config root and isolated project fixture directory:
   - macOS: `export XDG_CONFIG_HOME="$(mktemp -d)"` and create a test project folder containing a valid `cogload-preferences.toml` with a `[targets]` table (`[targets]\nmean_sentence_length = 14.0`) so a winning `Project Config` override is exercised.
   - Windows x64 (PowerShell): set an isolated `%APPDATA%` / config path for the test MCP launch and create the equivalent test project folder containing `cogload-preferences.toml` with `[targets]\nmean_sentence_length = 14.0`.
3. Configure the local stdio MCP server (or install the test MCPB bundle) pointing at the isolated config root with a read-only `--read-only` Folder Grant for the test project folder.
### Per-Host Live Verification Steps (Record Pass/Fail for Each Host)
1. **Launch & Capability Negotiation:** Start a fresh chat and invoke the `calibrate` workflow (`start_calibration`). Record negotiated MCP protocol version, whether `io.modelcontextprotocol/ui` was advertised, and which progressive tier activated (Tier 1 / 2 / 3 / 4).
2. **Offline Card Mount & Zero-Network CSP (Tier 1 hosts):** Confirm `calibration-card.html` mounts inline with zero network requests and zero CSP errors in host DevTools/logs, honors light & dark host themes, and resizes cleanly via `ResizeObserver` without clipping controls.
3. **First-Win Orientation & Tier Transparency:** Confirm the First-Win before/after pair renders Pure-Go-led live deltas, shows absent Sidecar metrics as `unavailable` (never `0`), never triggers Sidecar model download, and can be skipped cleanly.
4. **Path 2 Curated Sample Stepper & Neutrality:** Rate at least 3 samples (`too_easy`, `like_reading`, `hard_to_read`) and skip 1 (`skip`). Confirm neutral titles with zero pre-rating scores/hints and zero `skip` contribution.
5. **Path 1 Folder Grant Check:** Supply one file inside the granted folder (succeeds) and one path outside grants (denied without shell workaround or inline copy).
6. **Preview-Before-Save Fidelity:** Click **Preview Target Values** (or observe degraded chat handoff on `serverTools: false` hosts like Claude Desktop Code tab). Confirm:
   - Exact isolated `User Preferences` destination path and **Create new file** badge.
   - Exact canonical `display` values (`FormatFloatTarget` / `int64`), including a small nonzero float and an integer leaf.
   - Winning `Project Config` override (`mean_sentence_length = 14.0`) and Folder Grant boundary notice.
   - Grouped omitted leaves (`unavailable`, `tie`, `conflict`, `insufficient_evidence`).
   - Deselecting all leaves disables both **Save** and **Use for this session only** while **Cancel** stays enabled.
7. **Explicit Save + Precision TOML Round-Trip:** Re-select leaves, click **Save selected leaves to User Preferences**, approve any host tool-call prompt, and inspect the written `cogload-preferences.toml` directly on disk to confirm exact numeric round-trip and set-only preservation.
8. **Stale `if_match` Rejection:** Open a fresh preview, externally edit `cogload-preferences.toml` (e.g., append a comment or change one unrelated leaf), then click **Save** on the stale card. Confirm the server rejects with `if_match` mismatch ("Nothing was written"), the card invalidates approval and disables Save (zero unconditional fallback), and clicking **Refresh preview** + re-approving succeeds cleanly.
9. **Degraded Host & Fallback Verification:**
   - On Claude Desktop Code tab (Claude-Code-added server) or a `serverTools: false` host: confirm the card emits minimal rating-only handoff without raw Document prose and **never** auto-saves.
   - On `Oh My Pi` (`omp`): confirm Tier 2 flat form elicitation / Tier 3 `ask` completes rating -> preview -> explicit save with `if_match`.
   - On `Pi` (`pi`): confirm zero elicitation calls are sent and Tier 4 structured conversation completes preview -> explicit save with `if_match`.
10. **Visual Aesthetics Sign-Off (Peter):** Inspect `calibration-card.html` visually in both light and dark modes (inside at least one real desktop host plus standalone double-click if helpful) for typography, spacing, contrast, and ADHD-friendly scannability.

### Operator Evidence Record Template

| Host | Exact Version | OS / Arch | MCP Protocol | Tier Observed | `serverTools` | Preview & Precision | Save + Stale `if_match` | Degraded / Fallback | Visual Sign-Off (Peter) | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Claude Desktop (Chat / MCPB) | | macOS arm64 | | | | | | | | |
| Claude Desktop (Code Tab) | | macOS arm64 | | | | | | | | |
| Claude Desktop | | Windows x64 | | | | | | | | |
| ChatGPT / Codex Desktop | | macOS arm64 | | | | | | | | |
| ChatGPT / Codex Desktop | | Windows x64 | | | | | | | | |
| VS Code Copilot Chat | | macOS arm64 | | | | | | | | |
| VS Code Copilot Chat | | Windows x64 | | | | | | | | |
| Oh My Pi (`omp`) | | macOS arm64 | | | N/A | | | | N/A | |
| Pi (`pi`) | | macOS arm64 | | | N/A | | | | N/A | |
