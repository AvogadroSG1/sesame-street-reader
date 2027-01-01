# 06: Prototype the interactive desktop calibration card and preview-before-save flow

- **ID**: `06`
- **Type**: `prototype`
- **Status**: `closed`
- **Blocked by**: [01: Research MCP Apps, UI cards, and elicitation across desktop hosts](./01-research-mcp-apps-ui-cards-and-elicitation-across-desktop-hosts.md), [05: Decide onboarding entry point, MCP tool/UI contract, and host fallback workflow](./05-decide-onboarding-entry-point-mcp-tool-ui-contract-and-fallback.md)

## Question

Build a cheap, runnable sandboxed prototype of the interactive desktop calibration card (rendering a Curated Sample or user Document excerpt with highlighted cognitive-load areas, rating controls, iterative Target Value narrowing, explicit unset/unavailable states, and the preview-before-save confirmation flow) and record an observed real-host rating and preview-before-save flow (not merely a checklist). Keep the desktop UI contract provisional until real-host evidence is recorded; if a required real-host check cannot run without operator action, attach a high `[MANUAL-PREREQ]` flag naming the exact run-blocking action and continue independent work.

## Answer

**Approved via Data Round `21` (`Delivery-Posture: product-production`, `Status: approved`).** The desktop MCP App UI card and wire details remain **provisional** until live real-host verification is recorded against the candidate implementation binary; do **not** publish desktop compatibility claims or ship the throwaway prototype shell/demo fixtures.

### 1. Retained Sandboxed Prototype Artifacts
All prototype files live strictly inside `.scratch/onboarding-preference-calibration/prototypes/06-desktop-calibration-card/` (zero tracked repo edits; zero desktop GUI applications launched; zero host configs mutated):
- [calibration-card.html](../prototypes/06-desktop-calibration-card/calibration-card.html) (`54,107` bytes, `956` lines; isolated DOM-free `<script id="calibration-card-core">` is `23,398` bytes) — offline single-file HTML5+CSS+JS MCP App card speaking SEP-1865 (`io.modelcontextprotocol/ui`, `2026-01-26`) `postMessage` JSON-RPC 2.0 under the default zero-network CSP, using strict data-only DOM construction (zero `innerHTML` or unsafe sinks), skippable Pure-Go-led First-Win orientation, neutral Path 2 Curated Sample rating stepper + Path 1 Document status summary, and Preview-before-Save with exact canonical values, destination/effect notice, `if_match` freshness binding, winning `Project Config` overrides + Folder Grant boundary notices, 5 grouped omitted-leaf buckets (`unavailable` never `0`), stale-preview invalidation, unknown-outcome read-only verification state, and explicit Save / Session-only / Cancel controls.
- [verify_card.mjs](../prototypes/06-desktop-calibration-card/verify_card.mjs) — runnable Bun test harness executed exclusively inside the OS Seatbelt sandbox via `run_prototype_sandbox.py`.
- [host-verification-matrix.md](../prototypes/06-desktop-calibration-card/host-verification-matrix.md) — honest observed-vs-unverified desktop host matrix (`Claude Desktop` Chat/MCPB & Code Tab, `ChatGPT/Codex Desktop`, `VS Code`, `Oh My Pi`, `Pi`, plus `Cursor` portability note on macOS `arm64` & Windows `x64`) and exact step-by-step operator verification checklist.

### 2. Observed Sandboxed Harness Verification (Sandbox Checks Only)
Executed on `2026-12-23` (macOS `27.2.0` `arm64`, `bun 1.4.5`) strictly through `run_prototype_sandbox.py` (`--check` exit `0`, write-confined, network-blocked, secrets stripped). **These `9/9` passing checks validate the sandboxed card engine and mock bridge only — they do NOT verify real Go server handlers, real desktop iframe mounting/CSP, host approval prompts, filesystem TOML writes, Windows `x64` parity, or human visual aesthetics:**
- **Static offline CSP, zero-injection & byte-budget audit:** PASS (`54,107 B < 65,536 B`, `core=23,398 B`, zero `http(s)://`, `<script src>`, `<link stylesheet>`, `@import`, `fetch`, `XHR`, `WebSocket`, `innerHTML`, `outerHTML`, `insertAdjacentHTML`, `document.write`, `eval`, `new Function`).
- **Test A (full `serverTools` host):** PASS (`ui/initialize` `inline`, `ui/notifications/initialized`, `_meta`-free `structuredContent` ingestion for Cursor `#158703` resilience, `skip` excluded from `observations[]`, direct `preview_calibration` + `update_target_values(scope="user", set=..., if_match="etag-v1")`).
- **Test B (degraded `serverTools: false` host):** PASS (zero `tools/call`, minimal rating-only handoff via `ui/update-model-context` + `ui/message` with `auto_save: false` & `save_approved: false`, sentinel raw Document prose never echoed, Save hard-blocked).
- **Test C (numeric precision round-trip):** PASS (`0.00125` small nonzero float, `18` `int64` midpoint, `15.0` canonical float, `-0` -> `"0.0"` preserved verbatim without display-text re-parsing).
- **Test D (stale `if_match` mismatch):** PASS (marks `previewStale: true`, invalidates approval, blocks retry & unconditional write fallback, requires fresh `preview_calibration` with new `if_match`, never leaks `if_match` to chat).
- **Test E (timeout / transport disconnect):** PASS (enters `saveState: "unknown"`, zero blind retries; mock read-only verify checked without write — see Section 3 production correction replacing mock `list_target_values({})` with read-only `preview_calibration`).
- **Test F (empty selection & Cancel invariant):** PASS (0 selected leaves disables both Save and Session-only with 0 `tools/call`; Cancel exits cleanly with 0 writes and 0 session override).
- **Test G (omitted taxonomy & overrides):** PASS (separates `unavailable` never `0`, `contradictory:tie`, `contradictory:conflict`, `contradictory:unrepresentable_midpoint`, `insufficient_evidence`; preserves existing `User Preferences`, winning `Project Config` overrides, and Folder Grant `boundary_notices`).
- **Test H (session-only posture):** PASS (0 `update_target_values` calls; non-persistent `ui/update-model-context` with `saved_to_disk: false`; configured values kept distinct).

### 3. Approved Production Contract & UX Decisions (Data Round 21)
1. **Provisional wire-contract refinements & production corrections (`Q1` — Selection `B`):**
   - Carry forward a provisional explicit `_meta.ui.visibility: ["model", "app"]` declaration for `update_target_values` without granting authority (hosts retain write-approval enforcement).
   - Return one structured stale-precondition code alongside the safe human-readable `"Nothing was written"` error text on `update_target_values`.
   - Keep the Path 1 split between agent-carried direct-paste inline Markdown (never echoed into `start_calibration` or degraded handoffs) and Folder-Granted filesystem `path` Documents.
   - **Correction to prototype mock:** Do **not** adopt `list_target_values({})` for unknown-outcome verification or expand `list_target_values` app exposure — the real Go `list_target_values` handler requires a granted path and returns the effective cascade (which can mask personal `User Preferences` values). Verify the exact personal snapshot through read-only `preview_calibration` instead. Only an acknowledged write is success; only a definite pre-commit refusal means nothing was written; a missing, malformed, or ambiguous save response stays unknown and permits read-only verification, never a retry or project/CLI fallback.
   - **Session-only honesty:** If a host cannot deliver a selected session-only override to chat (`ui/update-model-context` unavailable/failed), offer an explicit no-write handoff and do **not** claim the override was applied.
2. **Pre-rating neutrality & post-rating iteration (`Q2` — Selection `A`):**
   - Keep pre-rating excerpts strictly neutral: no scores, highlighted cognitive-load cues, or implied correct rating.
   - Reveal evidence and proposed `Target Value`s only after rating; allow back-to-samples and re-preview without carrying over save approval for a changed patch.
3. **Real-host verification pre-release gate (`Q3` — Selection `A`):**
   - Carry [host-verification-matrix.md](../prototypes/06-desktop-calibration-card/host-verification-matrix.md) and its operator checklist into `/to-spec` and the implementation Epic as a hard pre-release gate (no extra standalone Wayfinder decision ticket).
   - Against the candidate binary with isolated preferences (`XDG_CONFIG_HOME` / `%APPDATA%`) and a valid `Project Config` fixture (`cogload-preferences.toml` with a `[targets]` table), verify at least one real desktop interactive flow end to end, and record exact host, version, platform, and observed behavior for each claimed macOS `arm64` or Windows `x64` path. Keep any unverified host/tier unclaimed and wire details provisional.
4. **Closure & prototype boundary (`Q4` — Selection `A`):**
   - Close Ticket `06` with sandbox artifacts as design evidence and Q1 production corrections applied in `/to-spec`. Do **not** ship the prototype HTML shell or standalone demo fixtures.

### 4. Carried Review Flags (Verbatim from Data Round 21)
- **`high [TRAP-DOOR]`**: Carry Ticket 05’s public schema flag. Verify the additive precondition and structured error with old callers and real host permissions before release.
- **`high [MANUAL-PREREQ]`**: After implementation, an operator must execute `host-verification-matrix.md` against the candidate in real desktop hosts, using isolated preferences, before desktop compatibility claims or final wire approval.
- **`high [ASSUMPTION]`**: Visual quality and scannability remain unverified. Peter must inspect the card in a real host in light and dark modes before the visual design is accepted.

### 5. Approved Graph & Glossary Proposals
- **`new_tickets`**: none (`[]`).
- **`graduated_fog`**: none (`[]`).
- **`out_of_scope`**: none (`[]`).
- **`invalidated_tickets`**: none (`[]`).
- **`glossary_delta`**: none (`[]`).
