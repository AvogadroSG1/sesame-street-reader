<!-- BOUNDARY-START: ticket-06 -->
### Boundary `ticket-06` — Ticket06Worker (Data-Round-ID 21, Data generation 1)

#### Data-Round-ID 21 — Worker Request (`Ticket06Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 21
Caller-ID: Ticket06Worker
Phase: DecisionTicket
Checkpoint: Ticket 06 prototype verdict, wire-contract refinements, real-host verification gap, and closure approval
Context: Resolving HITL `prototype` Decision Ticket 06 (`Prototype the interactive desktop calibration card and preview-before-save flow`) under Delivery Posture `product-production`.

Sandboxed Prototype Artifacts (written strictly inside `.scratch/onboarding-preference-calibration/prototypes/06-desktop-calibration-card/`; zero tracked repo edits; zero desktop GUI apps launched or host configs mutated):
1. `.scratch/onboarding-preference-calibration/prototypes/06-desktop-calibration-card/calibration-card.html` — `54,107 B` (`956` lines; pure DOM-free `<script id="calibration-card-core">` is `23,398 B`; includes standalone double-click demo fixtures that activate only when `window.parent === window`). Offline single-file HTML5+CSS+JS MCP App card implementing SEP-1865 (`io.modelcontextprotocol/ui`, `protocolVersion: "2026-01-26"`) `postMessage` JSON-RPC 2.0 bridge (`ui/initialize` `inline`, `ui/notifications/initialized`, `ui/notifications/tool-result` strictly from `structuredContent` ignoring `_meta`, `ui/notifications/size-changed`, `tools/call`, `ui/update-model-context`, `ui/message`), strict data-only DOM rendering (zero `innerHTML` / unsafe sinks), zero external URLs or network calls (default zero-network CSP). Implements skippable Pure-Go-led First-Win orientation, Path 2 Curated Sample stepper (`hard_to_read` / `like_reading` / `too_easy` / `skip`) + Path 1 Document status summary, and Preview-before-Save (destination path, create/update & canonical TOML rewrite note, selectable canonical values, `if_match` freshness pill, winning Project Config overrides + Folder Grant boundary notices, 5 grouped omitted-leaf buckets with `unavailable` never `0`, stale-preview invalidation, unknown-outcome read-only verify state, and Save / Session-only / Cancel dispositions).
2. `.scratch/onboarding-preference-calibration/prototypes/06-desktop-calibration-card/verify_card.mjs` — Runnable Bun test harness executed EXCLUSIVELY via `run_prototype_sandbox.py` (`--check` exit `0`, Seatbelt write-confined & network-blocked, `bun 1.4.5`, macOS `27.2.0` `arm64`).
3. `.scratch/onboarding-preference-calibration/prototypes/06-desktop-calibration-card/host-verification-matrix.md` — Honest observed-vs-unverified desktop host matrix (`Claude Desktop` Chat/MCPB & Code Tab, `ChatGPT/Codex Desktop`, `VS Code`, `Oh My Pi`, `Pi`, plus `Cursor` portability note across macOS `arm64` and Windows `x64`) and step-by-step operator verification checklist.

Observed Sandboxed Execution Output (`ALL 9/9 CHECKS PASSED`):
- Static audit: PASS (`54,107 B`, `core=23,398 B`, 0 external URLs / `<script src>` / `<link stylesheet>` / `fetch` / `XHR` / `innerHTML` / `eval` patterns).
- Test A (full `serverTools` host): PASS (`ui/initialize` inline -> `_meta`-free `structuredContent` -> skip excluded -> `preview_calibration` -> `update_target_values(scope="user", set=..., if_match="etag-v1")`).
- Test B (degraded `serverTools: false` host): PASS (0 `tools/call`; explicit minimal handoff via `ui/update-model-context` + `ui/message`; `auto_save=false`, `save_approved=false`; injected sentinel prose `"SECRET_DOC_PROSE_NEVER_ECHO"` never leaked; Save hard-blocked).
- Test C (numeric precision round-trip): PASS (`0.00125` float, `18` int64 midpoint, `15.0` canonical float, `-0 -> "0.0"` preserved verbatim without display-text re-parsing).
- Test D (stale `if_match` mismatch): PASS (`if_match_mismatch` sets `previewStale=true`, blocks retry & unconditional fallback, requires fresh `preview_calibration` with `etag-v2`, never leaks `if_match` to chat).
- Test E (timeout / transport disconnect): PASS (`saveState="unknown"`, 0 blind retries, read-only `list_target_values` verification succeeds without writing).
- Test F (empty selection & Cancel): PASS (0 selected leaves disables both Save and Session-only with 0 `tools/call`; Cancel succeeds with 0 writes and 0 session override).
- Test G (grouped omitted taxonomy & overrides): PASS (all 5 omitted groups separated, `unavailable` never `0`, existing `User Preferences` and winning `Project Config` + boundary notices preserved).
- Test H (session-only posture): PASS (0 `update_target_values` calls, non-persistent `ui/update-model-context` with `saved_to_disk: false`, configured targets distinct).

### Q1
- **Question**: Should we adopt the four concrete wire-contract refinements surfaced while building the card prototype into the provisional MCP App specification for `/to-spec`?
  1. Explicitly declare `_meta.ui.visibility: ["model", "app"]` on `update_target_values` and `list_target_values` (so strict hosts permit in-card save and read-only post-timeout verification without relying on implicit defaults, while still enforcing host approval prompts on writes).
  2. Include a structured stale-precondition indicator (e.g., `structuredContent.code = "if_match_mismatch"` / `stale_preview: true`) alongside `"Nothing was written"` error text on `update_target_values` so cards deterministically invalidate stale previews without brittle substring parsing.
  3. Keep Path 1 user-pasted inline Markdown agent-driven into `preview_calibration` (never echoing raw Document prose into `start_calibration` or degraded card handoffs), while Path 1 Folder-Granted `path` Documents may iterate inside the card via `{ kind: "document_path", path, directory?, rating }`.
  4. When the user chooses **Use for this session only** inside the card, make zero disk writes and emit a concise non-persistent `ui/update-model-context` update (`saved_to_disk: false`, selected `targets`) when the host supports it so subsequent chat turns honor the live Reading Load Posture.
- **Options**: A. Adopt all four refinements into the provisional MCP App wire contract; B. Adopt only a subset (specify which to drop or adjust); C. Defer all four to implementation without recording them in `/to-spec`.
- **Recommendation**: Option A — every refinement closes a real state-machine gap exposed directly by coding and testing `calibration-card.html` (unknown-outcome recovery, deterministic stale invalidation, zero-prose-echo statelessness on Path 1 inline docs, and making Session-only actually observable to the chat agent without writing to disk).
- **Consequences**: Slightly tightens the provisional wire contract before `/to-spec` with zero new tools and zero ADR 0005 changes; remains fully reversible until real-host verification locks the contract.

### Q2
- **Question**: Ticket 06's prompt mentions "highlighted cognitive-load areas" and "iterative Target Value narrowing", whereas Ticket 04 explicitly locked neutral pre-rating framing (zero pre-rating scores, intended contrast roles, or evaluative hints). How should the card balance visual cues with neutrality?
- **Options**: A. Keep pre-rating sample excerpts strictly neutral data-only prose (zero metric scores, zero highlighted "good/bad" cues, zero evaluative hints) and surface concrete Target Value narrowing and per-leaf evidence/omission detail only after the reader rates and opens Preview (plus allowing Back-to-samples iteration to refine the preview); B. Add optional non-evaluative structural highlights (e.g., long sentences or list blocks) directly inside pre-rating excerpts.
- **Recommendation**: Option A — preserves Ticket 04's anti-anchoring invariant so readers judge genuine prose comfort rather than chasing highlighted spans, while still supporting iterative Target Value narrowing via Rate -> Preview -> Back-to-samples -> Re-preview.
- **Consequences**: Simpler, safer data-only DOM renderer (zero inline highlight span complexity and zero anchoring bias); easy to revisit after Peter inspects the card visually.

### Q3
- **Question**: Live desktop GUI verification inside real hosts (`Claude Desktop`, `ChatGPT/Codex Desktop`, `VS Code`, `Oh My Pi`, `Pi` on macOS `arm64` and Windows `x64`) cannot run unattended without operator action and requires the real Go MCP server implementation to exist. How should we track this real-host verification gap?
- **Options**: A. Keep the desktop MCP App contract explicitly **provisional**, attach a `high [MANUAL-PREREQ]` Review Flag (naming the exact run-blocking operator verification matrix & checklist in `host-verification-matrix.md`) plus the mandatory `high [ASSUMPTION]` Review Flag (visual aesthetics require Peter's eyes), record zero new Wayfinder decision tickets (`new_tickets: []`, `graduated_fog: []`), and fold the operator checklist into the `/to-spec` pre-release verification gate so compatibility claims stay blocked until observed real-host evidence is logged after the Go server tools are built; B. Spin out a separate `task-hitl-manual-prereq` Wayfinder Decision Ticket now (graduating the `Real-host desktop verification matrix and manual prerequisite checks` fog item) before `/to-spec`.
- **Recommendation**: Option A — the Go calibration tools (`start_calibration`, `preview_calibration`, `update_target_values(if_match)`, `ui://` resource) do not exist in tracked code yet, so an extra Wayfinder planning ticket cannot run real hosts either and would only duplicate the exact checklist and `high [MANUAL-PREREQ]` flag already produced here. Folding the checklist into `/to-spec` as a hard pre-release gate keeps the desktop contract honestly provisional without blocking spec/ticket planning.
- **Consequences**: Unblocks `/to-spec` zero-pause with an explicit working assumption, concrete `Reopens if` trigger, and hard compatibility-claim gate; no premature desktop support claims are permitted.

### Q4
- **Question**: Do you approve closing Ticket `06` with the sandboxed prototype artifacts (`calibration-card.html`, `verify_card.mjs`, `host-verification-matrix.md`), observed 9/9 sandboxed test results, provisional contract posture, mandatory review flags (`high [ASSUMPTION]` visual aesthetics require Peter's eyes; `high [MANUAL-PREREQ]` live real-host verification on macOS `arm64` and Windows `x64` before claiming desktop UI compatibility or freezing provisional wire details), and graph/glossary proposals (`new_tickets: []`, `graduated_fog: []`, `out_of_scope: []`, `invalidated_tickets: []`, `glossary_delta: []`)?
- **Options**: A. Approve and close Ticket `06` (`Status: approved`); B. Request specific revisions in another round (`Status: continue`).
- **Recommendation**: Option A — all sandboxed protocol, precision, security/CSP, degraded-host, stale-`if_match`, unknown-outcome, and empty-selection invariants are verified in code, and unverified real-host GUI and visual-aesthetics gaps are surfaced honestly with mandatory high review flags.
- **Consequences**: Completes the Wayfinder frontier (`Tickets 01–06`) cleanly so Main can advance to `/to-spec` with full provisional-contract guardrails.
```

#### Data-Round-ID 21 — Data Reply (`Data` -> `agent://Ticket06Worker`)

```markdown
Data-Round-ID: 21
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: B
- **Answer**: Carry forward a provisional explicit app visibility declaration for `update_target_values` without granting authority, one structured stale-precondition code alongside the safe error text, the split between agent-carried direct paste and granted file paths, and the no-write session-only handoff. Do not adopt the prototype’s `list_target_values({})` verification call or expand its app exposure for that purpose: verify the exact personal snapshot through the read-only calibration preview, not a project's effective targets. If a host cannot deliver the selected override to the chat, offer an explicit no-write handoff and do not claim it was applied.
- **Rationale**: The mock accepted a request the existing Go handler rejects: `list_target_values` requires a granted path and returns the effective cascade, which can mask personal values. Only an acknowledged write is success; only a definite pre-commit refusal means nothing was written. A missing, malformed, or ambiguous save response stays unknown and permits read-only verification, never a retry or project/CLI fallback.
- **Confidence**: high
- **Reopens if**: A real host cannot expose the permitted user-scoped write, preserve a machine-readable stale refusal, or verify the personal snapshot without widening grants.
- **Review Flag**: high [TRAP-DOOR]: Carry Ticket 05’s public schema flag. Verify the additive precondition and structured error with old callers and real host permissions before release.

### Q2
- **Selection**: A
- **Answer**: Keep pre-rating excerpts neutral: no scores, highlighted load cues, or implied correct rating. Reveal evidence and proposed Target Values only after rating; allow back-to-samples and re-preview without carrying over save approval for a changed patch.
- **Rationale**: Ticket 04 already settles pre-rating neutrality. Iteration belongs after the reader’s judgment, not inside the excerpt they are being asked to judge.
- **Confidence**: high
- **Reopens if**: Human observation shows readers cannot understand the task with neutral labels and plain controls alone.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Carry the matrix and operator checklist into `/to-spec` as a pre-release gate; do not create another Wayfinder decision ticket or block specification on the unbuilt server. With the candidate binary and isolated preferences, verify at least one real desktop interactive flow end to end, and record exact host, version, platform, and behavior for each claimed macOS arm64 or Windows x64 path. Keep any unverified host/tier unclaimed and the wire details provisional. Use a valid fixture, such as `cogload-preferences.toml` with a `[targets]` table, for the Project Config override check.
- **Rationale**: The checklist is actionable once the candidate exists; a separate planning ticket cannot produce real-host evidence now. A sandboxed bridge cannot establish GUI mounting, actual CSP, approval prompts, or TOML persistence.
- **Confidence**: high
- **Reopens if**: No real desktop route completes preview and explicit save, or a required host cannot be tested without an additional concrete operator action.
- **Review Flag**: high [MANUAL-PREREQ]: After implementation, an operator must execute `host-verification-matrix.md` against the candidate in real desktop hosts, using isolated preferences, before desktop compatibility claims or final wire approval.

### Q4
- **Selection**: A
- **Answer**: Close Ticket 06 with the sandbox artifacts as design evidence, the Q1 corrections for production, and all five graph/glossary arrays empty. Record the worker-observed 9/9 as sandbox harness checks only. Carry both the real-host gate and Peter’s visual review into the Epic; do not ship the prototype shell or demo fixtures.
- **Rationale**: The prototype settles enough state transitions to specify implementation. Its mock tool responses cannot verify the real Go server, actual iframe behavior, filesystem writes, or human usability.
- **Confidence**: high
- **Reopens if**: Live host evidence or visual review contradicts the assumed card interaction or fallback.
- **Review Flag**: high [ASSUMPTION]: Visual quality and scannability remain unverified. Peter must inspect the card in a real host in light and dark modes before the visual design is accepted.
```

<!-- BOUNDARY-END: ticket-06 -->
