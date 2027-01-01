<!-- BOUNDARY-START: ticket-05 -->
### Boundary `ticket-05` — Ticket05Worker (Data-Round-IDs 16..18, Data generation 1)

#### Data-Round-ID 16 — Worker Request (`Ticket05Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 16
Caller-ID: Ticket05Worker
Phase: DecisionTicket
Checkpoint: Ticket 05 Round 1 — Skill entry points, MCP tool surface, provisional MCP App UI contract, and consent/grant boundaries
Context: Resolving Ticket 05 (onboarding entry point, MCP tool/UI contract, preview-before-save security, and 4-tier host fallback) under Delivery Posture `product-production`. Grounded in Tickets 01–04 and codebase inspection (`internal/mcpserver/`, `skills/embed.go`, `skills/setup/SKILL.md`, `plugin.json`, `internal/preferences/`, `skills/drift_test.go`, `plugin_marketplace_test.go`). Key verified facts: (1) `plugin.json` wires `extensions.com.openai.onboardingSkill` to `./skills/setup/SKILL.md` (`setup` installs the CLI, Sidecar, and Codex MCP before MCP exists, so `setup` is excluded from `skills/embed.go`); (2) `skills/embed.go` embeds `cognitive-load-writer` + 4 Mermaid skills for `skills/list`, `skills/get`, and `read_workflow`; (3) `go-sdk v1.9.1` natively supports SEP-1865 MCP Apps (`ui://`, `text/html;profile=mcp-app`, default zero-network CSP when `_meta.ui.csp` is omitted) and dual-protocol form elicitation, while `resources/read` is exempt from `limits.go`'s `MaxTextBytes=20,480` / `MaxResultBytes=65,536` tool caps; (4) `update_target_values(scope="user")` already provides atomic, `editMu`-serialized, symlink-safe writes to `User Preferences`; (5) `measure_document` currently calls `settleSetup`, which can auto-download or prompt for Sidecar installation, whereas Tickets 04 & Map forbid triggering Sidecar downloads during calibration.

### Q1
- **Question**: How should the guided onboarding and preference-calibration workflow be packaged across bundled skills, `plugin.json`, `skills/embed.go`, the MCP Skills extension (`skills/list`/`skills/get`), and `read_workflow`?
- **Options**: A. Add a dedicated bundled skill `skills/calibrate/SKILL.md` embedded in `skills/embed.go` (`Files`, `Native`, and `Names`, served via `skills/list`, `skills/get`, `read_workflow`, and `apm`), keep `plugin.json` `extensions.com.openai.onboardingSkill` pointing to `./skills/setup/SKILL.md`, add an explicit Step 5 post-install handoff from `skills/setup/SKILL.md` into calibration, and add concise pointers from `skills/cognitive-load-writer` (`SKILL.md` + `targets-and-preferences.md`) when users ask to calibrate preferences; B. Fold calibration into `skills/cognitive-load-writer/references/calibrate-preferences.md` with no new top-level skill, keeping `skills/embed.go` at 5 skills and handing off from `skills/setup` to `cognitive-load-writer`; C. Replace `plugin.json` `onboardingSkill` with a single merged `skills/onboarding/SKILL.md` covering both CLI/MCP installation and interactive calibration.
- **Recommendation**: **A.** `setup` runs before the CLI or MCP server exists and must remain outside `skills/embed.go` as `plugin.json`'s `onboardingSkill`; once installed, a dedicated bundled `calibrate` skill keeps `cognitive-load-writer/SKILL.md` (already 19.1 KB) focused on writing, makes calibration directly discoverable as a first-class skill across MCP Skills extension, `read_workflow`, and `apm`/plugin channels, and cleanly bridges from `setup` Step 5 and `cognitive-load-writer`.
- **Consequences**: Adds a 6th skill entry to `skills/embed.go` (`Names`, `Files`, `Native`), requiring updates to `skills/drift_test.go`, `internal/mcpserver/native_skills_test.go`, and `read_workflow` index expectations (keeping `read_workflow`'s default entry unchanged on `cognitive-load-writer/SKILL.md`). Easily reversible before implementation.

### Q2
- **Question**: What MCP tool surface and write-authority split should power the stateless Calibration Session within `MaxTextBytes=20,480` and `MaxResultBytes=65,536`?
- **Options**: A. Add **two stateless, read-only calibration tools** (`start_calibration` as the UI-linked entry/render tool with `_meta.ui.resourceUri`, returning read-only setup/tier status, optional live-measured first-win before/after demo, tier-filtered `Curated Sample` queue without pre-rating scores, `User Preferences` destination path + current values, and optional granted-folder `Project Config` overrides; and `preview_calibration` as a pure data tool with no `_meta.ui.resourceUri` so hosts do not remount the iframe, taking stateless `observations[]` and returning Ticket 03's 15-leaf preview, exact canonical numbers + `FormatFloatTarget` display strings, and a ready-to-submit `user_preferences_patch`), and **reuse existing `update_target_values(scope: "user", set: ...)`** as the sole disk-write surface (`8` total tools); B. Add **one monolithic tool** (`calibrate_preferences`) handling session start, preview, and User Preferences writes (`7` total tools); C. Add **three calibration tools** (`start_calibration`, `preview_calibration`, and a separate `save_calibration` write wrapper that re-derives targets from raw observations before writing, `9` total tools).
- **Recommendation**: **A.** Decoupling render (`start_calibration`) from data (`preview_calibration`) follows OpenAI/SEP-1865 guidance so hosts do not remount the card on every rating/preview step, stays 100% stateless for `2026-07-28` shared/restarting servers like `omp`, keeps every calibration tool `ReadOnlyHint: true` and comfortably under `20,480 B` text / `65,536 B` result limits (`~14 KB` worst-case JSON for all 8 samples + first-win pair), and preserves `update_target_values` as the single audited, host-disableable write authority (inheriting `editMu`, `PlanUser`, symlink refusal, and atomic writes).
- **Consequences**: Adds 2 read-only tools to `cappedTools`, `toolNames`, and `measure-with-mcp.md`. In Tiers 2/3/4, the host/agent passes the exact `user_preferences_patch` numbers from `preview_calibration` into `update_target_values(scope="user")` (mitigating float drift in Round 2). If a host disables `update_target_values`, calibration still works read-only for preview and session-only posture overrides and explicitly reports that saving is disabled.

### Q3
- **Question**: Should we lock the provisional MCP App (`io.modelcontextprotocol/ui`) wire contract around a single-file offline `ui://` resource with `structuredContent` + readable `text` dual payloads and explicit `hostCapabilities.serverTools` degradation, explicitly marked provisional until Ticket `06` records real-host evidence?
- **Options**: A. Yes — declare server extension `io.modelcontextprotocol/ui: {}`; register `ui://sesame-street-reader/calibration-card.html` (`mimeType: "text/html;profile=mcp-app"`) embedded via Go `embed.FS` with `_meta.ui.csp` omitted (enforcing default zero-network CSP) and `_meta.ui.prefersBorder: true`; attach `_meta.ui.resourceUri` and `_meta.ui.visibility: ["model", "app"]` on `start_calibration` (and `visibility: ["model", "app"]` with no `resourceUri` on `preview_calibration`); deliver identical canonical data in `structuredContent` and `content[0].text` (never relying on `CallToolResult._meta`, avoiding Cursor `#158703`), stay `inline`-first with `ResizeObserver` `ui/notifications/size-changed` and host theme CSS variables; feature-detect `hostCapabilities.serverTools` at `ui/initialize` (when `true`, the card calls `preview_calibration` and on explicit Save click `update_target_values`; when `false`, e.g. Claude Code Desktop Code tab local frame, the card remains interactive for rating selection and hands off structured selections via `ui/update-model-context` + `ui/message` / chat turn instructions); mark the entire desktop UI contract **provisional until Ticket `06` records real-host evidence**; B. Bundle an external CDN / `@modelcontextprotocol/ext-apps` remote script with custom `_meta.ui.csp` `resourceDomains` and require `fullscreen` display mode; C. Use MCP Apps strictly as a read-only display card on all hosts (never calling `tools/call` from the iframe even when `hostCapabilities.serverTools` is true).
- **Recommendation**: **A.** Zero-network inline HTML5 preserves the local-only privacy invariant and enterprise egress rules, works on `inline`-only hosts (VS Code), avoids Cursor's `_meta`-stripping bug, handles Claude Desktop's Code-tab `serverTools=false` caveat gracefully, and keeps desktop compatibility claims honestly provisional until Ticket `06` tests real hosts.
- **Consequences**: Requires maintaining a compact self-contained HTML/CSS/JS bundle inside Go `embed.FS` speaking the standard SEP-1865 `postMessage` JSON-RPC 2.0 handshake directly (or compiling a zero-external-dep single file). Reversible during Ticket `06` if real-host testing uncovers quirks.

### Q4
- **Question**: How must calibration enforce Sidecar download consent and Folder Grant boundaries across Path 1 (user Documents) and Path 2 (Curated Samples)?
- **Options**: A. Strictly read-only runtime and strict Folder Grants: (1) Both `start_calibration` and `preview_calibration` measure live via `s.cfg.Measure(...)` and inspect read-only setup status **without ever calling `settleSetup` / `sidecarsetup.TryStart` or triggering a Sidecar download prompt**, even when `SESAME_MCP_AUTO_INSTALL=always` or `ask` (reporting missing models as `unavailable` with the existing factual `repair_command` note); (2) Every local `path` and optional `context_directory` / `directory` MUST pass `resolveInside` / `readDocument` / `readDirectory` under active Folder Grants, returning a structured denial naming granted folders on refusal and NEVER reading denied files via another channel; (3) User-pasted inline `text` is permitted ONLY for Markdown supplied directly by the user in the conversation (subject to `checkText`: `<= 1 MiB`, valid UTF-8, no NUL byte), uses only User Preferences + user Vocabulary Sets unless paired with a granted `directory`, and skills MUST instruct agents never to copy a Folder-Grant-denied file into `text` to bypass a denial; B. Allow `start_calibration` / `preview_calibration` to trigger `settleSetup` under `SESAME_MCP_AUTO_INSTALL=ask|always` just like `measure_document`; C. Allow Path 1 user Documents only by local file `path` (disallow pasted inline `text` during calibration).
- **Recommendation**: **A.** Directly honors Ticket 04 ("never start or trigger Sidecar installation from the queue") and Map invariants ("never bypass Folder Grants or Sidecar download consent"), while supporting users on hosts without granted project folders (or drafting in chat) via safe inline `text` matching `measure_document`'s exact `access.go` rules.
- **Consequences**: Calibration stays fast, predictable, and offline-first on Pure-Go installs without surprise 2.3 GB downloads or mid-calibration consent interruptions; users who later install models via `setup` or `sidecar install` can rerun calibration and merge new leaves cleanly via Ticket 03's set-only merge.
```

#### Data-Round-ID 16 — Data Reply (`Data` -> `agent://Ticket05Worker`)

```markdown
Data-Round-ID: 16
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Add one dedicated bundled `calibrate` skill and expose the same source through APM/plugin discovery, MCP Skills, and `read_workflow`. Keep `setup` as the plugin’s install entry and the writer as the default `read_workflow` entry. Add an optional calibration handoff after verification and short writer pointers; do not repeat installation or silently register MCP if the user declined it.
- **Rationale**: One discoverable post-install workflow even over embedding another journey in the writer or merging work that runs before and after MCP exists. Keep package metadata and drift checks aligned with the new inventory.
- **Confidence**: high
- **Reopens if**: Verified distribution discovery cannot load the dedicated skill or its tool-only fallback from a supported channel.
- **Review Flag**: none

### Q2
- **Selection**: A
- **Answer**: Use two bounded, stateless read-only tools: a UI-linked entry for availability, the optional demo, and eligible samples; and a plain preview that derives the proposal, shows the current personal values, exact destination and known project overrides, and returns the canonical set-only patch. Defer preference detail to preview rather than requiring it to start the first win. Keep `update_target_values(scope="user", set=...)` as the only write route. No write until the user approves that exact selected patch and destination; denial or inability to preserve that approval leaves preview and session-only available.
- **Rationale**: Separate mount from calculation and reuse a single audited writer. The existing write lock and atomic commit are not proof of user approval or preview freshness. Round 2 must settle how each path binds approval to the exact reviewed change and handles stale or changed destinations; do not freeze public schemas or claim payload sizes before verification.
- **Confidence**: high
- **Reopens if**: The prototype cannot preserve exact consent and update on a real host with this split, or a complete result cannot fit the actual caps.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Use the provisional standards-based, offline, inline-first card. Bundle all assets, allow no independent network access, and carry the same canonical result semantics in structured and text tool content without depending on result `_meta`. Detect actual host capabilities: the card may preview or save directly only when the host exposes the relevant tool and permits the operation; loss of direct calls may hand off minimal rating selections on an explicit user action, never act as approval to save. Fall back to native ask or structured chat when card or handoff capabilities are absent.
- **Rationale**: Rich desktop interaction where verified, without remount churn, external assets, or requiring a capability hosts do not uniformly expose. Treat Markdown as data and do not echo source Documents into tool responses or handoff context. Resource exemption from tool caps is not permission for a large or networked UI.
- **Confidence**: medium
- **Reopens if**: Ticket 06 cannot complete rating, preview, and explicit save on a real desktop host within those constraints, or the proposed handshake/handoff is not supported on the claimed surface.
- **Review Flag**: medium [ASSUMPTION]: Verify capability discovery, fallback, and explicit save on the specific desktop host, version, and platform before locking protocol details or claiming support.

### Q4
- **Selection**: A
- **Answer**: Use the shared measurement pipeline under read-only calibration policy: no setup prompts or installation under any auto-install mode; already installed models may run, and missing ones remain unavailable. All filesystem sources and project contexts use the existing Folder Grant checks; a denial stops that input and cannot be routed through a shell or converted to inline text. Accept validated Markdown supplied directly by the user, with no project discovery unless an explicit directory is granted. If provenance is unclear, request a direct paste or an authorized path rather than copying the file.
- **Rationale**: A text argument is content, not filesystem authority, and the server cannot prove who pasted it from the string alone. Enforce grant checks in code and the no-transposition policy across skills and UI; keep a setup hint informational and separate from the flow.
- **Confidence**: high
- **Reopens if**: The shared measurement implementation cannot avoid provisioning or enforce the existing grant boundary for a calibration input.
- **Review Flag**: none
```

#### Data-Round-ID 17 — Worker Request (`Ticket05Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 17
Caller-ID: Ticket05Worker
Phase: DecisionTicket
Checkpoint: Ticket 05 Round 2 — Preview-before-save approval/freshness/precision binding, 4-tier progressive enhancement parity, and Fog graduation proposals
Context: Round 1 (Data-Round-ID 16) settled: (Q1) dedicated bundled `calibrate` skill in `skills/embed.go` + APM/plugin/MCP Skills/`read_workflow`, keeping `setup` as `plugin.json` `onboardingSkill` and `cognitive-load-writer` as default `read_workflow` entry; (Q2) two stateless read-only calibration tools (`start_calibration` UI-linked entry deferring preference details to preview; `preview_calibration` plain data preview returning canonical set-only patch) + `update_target_values(scope="user", set=...)` as the sole write surface; (Q3) provisional offline inline-first MCP App card (`ui://sesame-street-reader/calibration-card.html`) without result `_meta` dependency, zero echoed user Document prose, and `serverTools` capability detection with minimal rating-only handoff (never acting as save approval); (Q4) read-only calibration measurement (never triggering Sidecar setup/download), strict Folder Grants with no shell/inline-text bypass, and validated direct-paste inline Markdown with no project discovery unless a granted `directory` is supplied. Remaining decisions for Ticket 05: (1) binding approval to exact reviewed values/destination and handling stale or changed `User Preferences` between preview and save; (2) complete preview-before-save contract and failure recovery; (3) exact 4-tier progressive enhancement parity including lowest-common-denominator Tier 2 form elicitation; (4) whether the 3 `Not yet specified` Fog items in `map.md` should graduate into tickets now (6 ticket slots remain under the 12-ticket cap).

### Q1
- **Question**: How should preview -> explicit approval -> `update_target_values(scope="user")` bind user consent to the exact reviewed Target Values and destination while protecting against stale/changed `User Preferences` on disk and host float-precision loss?
- **Options**: A. Add an **optional `if_match` precondition** to `update_target_values` (100% backward-compatible for existing callers) paired with exact dual numeric/canonical-display payloads from `preview_calibration`: (1) `preview_calibration` hashes the live on-disk `User Preferences` state (`"absent"` if missing, or `sha256:<hex>` of the file bytes — opaque, zero prose/paths/ratings) and returns `user_preferences_state_digest`, exact `destination` path (`preferences.UserFileIn`), and for each proposed leaf BOTH the exact JSON number (`value: float64|int64`) and canonical `display` string (`preferences.FormatFloatTarget` / `strconv.FormatInt`) plus a ready-to-submit `user_preferences_patch`; (2) All 4 tiers render `display` verbatim (never rounding e.g. `.toFixed()`) and bind explicit save approval strictly to the user-selected subset of `user_preferences_patch` + `destination` + `if_match`; (3) Inside `update_target_values` under `s.editMu.Lock()`, when `if_match` is supplied and differs from the live `User Preferences` file state, refuse the write atomically (`Nothing was written. User Preferences changed since this preview was generated; refresh the preview before saving.`); B. Keep `update_target_values` schema completely unchanged (no `if_match`) and rely on skill/card instructions to re-read or overwrite `User Preferences` directly; C. Add a server-minted stateful approval token stored in memory on `Server` to authorize calibration writes.
- **Recommendation**: **A.** Closes the TOCTOU gap deterministically under `s.editMu` with ~15 lines of backward-compatible Go, stays 100% stateless across server restarts (`omp` `2026-07-28`), keeps `update_target_values` as the sole write tool, preserves exact IEEE-754 float / `int64` fidelity from `preview_calibration` through `update_target_values` into TOML `FormatFloatTarget`, and never silently overwrites concurrent edits.
- **Consequences**: Adds one optional string field (`if_match`) to `update_target_values`'s input schema (additive and backward-compatible; existing callers omit it). Requires updating `update_target_values.tool.json` golden test and adding stale-digest / precision round-trip tests.

### Q2
- **Question**: What must the shared preview-before-save contract display and guarantee across all four tiers before any save, and how must save failures and alternative dispositions behave?
- **Options**: A. Lock one strict preview-before-save contract across all 4 tiers:
  1. **Destination & rewrite notice:** Display the exact `User Preferences` file path (`preferences.UserFileIn`), whether it will be created or updated, and a concise notice that saving rewrites canonical TOML without preserving comments.
  2. **Proposed leaves (`proposed`):** Show each leaf's canonical `display` value, evidence label (`single_anchor` | `anchored` | `bracketed`) + bucket counts `{like, hard, easy}`, current personal `User Preferences` value (or unset) and change, and allow toggling individual proposed leaves before approval.
  3. **Project Config override visibility:** When a granted `context_directory` or Path 1 Document folder was inspected, show any known winning `Project Config` override (`value`, `display`, `path`) clearly distinguished from the personal `User Preferences` change, plus any `boundary_notices` verbatim if a Folder Grant stopped ancestor discovery early. When no project folder was inspected (e.g., Path 2 without `context_directory` or pasted `text` without `directory`), include a one-line factual note that project-level `Project Config` files in repos edited later still override `User Preferences` for leaves they set.
  4. **Omitted leaves & existing preservation:** Group omitted leaves by reason (`unavailable` with exact reason and never `0`, `insufficient_evidence`, `contradictory` distinguishing tie vs conflict vs unrepresentable strict-bound midpoint) with per-leaf detail and existing `User Preferences` values accessible; guarantee set-only additive merge (no `unset` action in calibration).
  5. **Three explicit dispositions:** **Save selected leaves to `User Preferences`** (enabled only when `>= 1` proposed leaf is selected), **Use for this session only** (enabled only when `>= 1` proposed leaf is selected; applies as live `Reading Load Posture` session override with zero disk write, clearly marked distinct from configured targets), and **Cancel** (always available; zero disk writes, zero session override).
  6. **Explicit save-failure recovery:** On any `update_target_values` failure (host-disabled tool, declined approval, stale `if_match`, symlink `ErrLinked`, permissions, invalid existing TOML, or size cap), quote the exact error, confirm **nothing was written**, keep the preview intact, and offer refreshing preview (on stale digest) or choosing **Use for this session only** / **Cancel** — never silently retrying or falling back to the CLI.
  B. Show only a compact list of proposed key=value pairs and destination path in the preview, omitting grouped `unavailable`/`insufficient_evidence`/`contradictory` details and Project Config override notes until after save.
- **Recommendation**: **A.** Directly satisfies Ticket 03's 4-state preview taxonomy and set-only semantics, ADR 0005 transparency, Folder Grant `boundary_notices`, and Map invariants on every host tier.
- **Consequences**: Requires keeping `preview_calibration`'s JSON + text response compact enough to fit `MaxTextBytes=20,480` / `MaxResultBytes=65,536` (15 leaves + metadata easily fits ~3–5 KB, well below 20,480 B) and ensuring the skill and UI card render all 6 elements without omitting overrides or failure reasons.

### Q3
- **Question**: How should the 4-tier progressive enhancement stack (`Tier 1: MCP App card` -> `Tier 2: MCP Form Elicitation` -> `Tier 3: Host-Native Ask` -> `Tier 4: Structured Conversation`) operate and degrade so every host delivers identical ratings, preview, and explicit save consent without tripping host bugs (Codex `#64806` multi-select, Codex `#35906` collapsed `\n`, Claude required-boolean & 60–90s timeout, Pi elicitation crash)?
- **Options**: A. Lock the 4-tier ladder with explicit opt-in, single-round, lowest-common-denominator Tier 2 elicitation inside the existing 2-tool surface:
  - **Tier 1 (Provisional MCP App card):** Used when host advertises `io.modelcontextprotocol/ui` (`text/html;profile=mcp-app`). Renders optional skippable first-win demo, Path 1/Path 2 selector, progressive sample queue, live `preview_calibration` (when `hostCapabilities.serverTools` is available), per-leaf toggles, and explicit **Save** (`update_target_values(scope="user", set, if_match)`), **Session-only**, or **Cancel**. When `serverTools` is absent or blocked, the card collects ratings and hands off **minimal rating selections only** (never raw prose, never save approval) on explicit user action, continuing preview + approval on Tier 2/3/4.
  - **Tier 2 (Bounded MCP Form Elicitation):** Used when Tier 1 cannot render or complete an interactive step AND `supportsFormElicitation(req)` is true (checked per call — never sent on Pi or headless hosts). Because hosts collapse `\n` in `message` and time out at 60–90s, the agent **always** renders the formatted Markdown excerpt or full preview table in the chat turn first, then optionally requests a **single-round** flat form elicitation (e.g., opt-in `elicit` parameter on `preview_calibration` for explicit preview disposition + optional per-leaf booleans, or single-sample rating) strictly obeying LCD rules: flat object only, single-select `enum`/`oneOf`, **optional** `boolean` fields only (never `required`, missing = `false`), **zero `type: "array"` multi-selects**, and a single plain-text paragraph `message` (`<= 4,000` chars). Tier 2 elicitation returns the user's structured choice without writing to disk; explicit save still calls `update_target_values(scope="user", set, if_match)`. Any `decline`, `cancel`, timeout, or `unsupported` drops seamlessly to Tier 3/4 with zero lost observations.
  - **Tier 3 (Host-Native Ask Tool):** Used when Tiers 1–2 are unavailable, declined, or bypassed on hosts offering native ask (`AskUserQuestion`, `request_user_input`, `omp ask`), keeping prompts single-choice compatible (for Codex) with the exact same ratings, preview, and 3 dispositions.
  - **Tier 4 (Structured Conversation):** Universal baseline on Pi, tools-only, headless, or chat-only hosts (and fallback from any earlier tier): clean numbered Markdown turns delivering the exact same optional first-win demo, Path 1/Path 2 queue, full `preview_calibration` table, and explicit confirmation before calling `update_target_values(scope="user", set, if_match)`.
  B. Skip Tier 2 MCP Form Elicitation completely for calibration (use only Tier 1 MCP App -> Tier 3 native ask -> Tier 4 structured conversation), keeping form elicitation exclusively for Sidecar download consent in `setup.go`.
  C. Drive the entire multi-sample Path 2 rating loop inside a single multi-round `InputRequests` loop in `start_calibration` (putting sample Markdown inside elicitation `message`).
- **Recommendation**: **A.** Preserves true 4-tier progressive enhancement across Claude Code/Desktop, ChatGPT/Codex, `omp`, VS Code, and Pi; avoids Codex `#64806` (no multi-select arrays), Codex `#35906` (Markdown rendered in chat, single-paragraph `message`), Claude required-boolean & 60–90s timeout bugs (single-round per prompt), and Pi crashes (`supportsFormElicitation(req)` gate); and guarantees zero-write safety because elicitation only returns user intent while `update_target_values` executes the verified write.
- **Consequences**: `preview_calibration` (and optionally `start_calibration` for single-sample rating) supports an opt-in single-round elicitation flag that is off by default (never interfering with Tier 1 card `tools/call` or non-eliciting callers). Needs BDD tests covering `supportsFormElicitation=false`, `decline`/`cancel`, and LCD schema validation (no array multi-selects, no required booleans).

### Q4
- **Question**: Now that Ticket 05 settles skill packaging and the MCP tool/UI wire contract, which of the 3 `Not yet specified` Fog items in `map.md` should graduate into explicit tickets now (6 ticket slots remain under the 12-ticket cap; 2 fog-graduation waves remain)?
- **Options**: A. Graduate **all 3** Fog items now (bringing total tickets to `9/12`, Wave `1/2`, clearing `Not yet specified` completely before `/to-spec`):
  1. `tmp-real-host-matrix` (`task-hitl-manual-prereq`, blocked by `["06"]`): graduate *"Real-host desktop verification matrix and manual prerequisite checks: exact host, version, platform, and observed-behavior test steps required before committing to desktop compatibility claims once the wire contract is settled."*
  2. `tmp-calibration-telemetry` (`grilling`, blocked by `[]`): graduate *"Calibration telemetry implementation details: exact OpenTelemetry span/metric names and instrumentation wiring within the fixed privacy boundary (calibration telemetry MUST NOT export Document prose, ratings, or paths)."*
  3. `tmp-docs-drift-release` (`grilling`, blocked by `["06"]`): graduate *"Documentation, plugin metadata, drift tests, and release-check wiring: exact updates to README.md, SETUP.md, docs/usage.md, plugin.json, plugin_marketplace_test.go, skills/drift_test.go, and MCPB release checks once skill packaging and MCP tools settle."*
  B. Graduate only `tmp-real-host-matrix` (`task-hitl-manual-prereq`, blocked by `["06"]`) and `tmp-docs-drift-release` (`grilling`, blocked by `["06"]`), leaving telemetry in `Not yet specified` for `/to-spec`.
  C. Graduate none now; wait until Ticket `06` completes before graduating any of the 3 Fog items.
- **Recommendation**: **A.** All 3 Fog items explicitly stated their trigger as settling the wire contract / skill packaging / MCP tools (which Ticket `05` just settled). Graduating `tmp-calibration-telemetry` unblocked now (so it can run alongside/before `06`) and blocking `tmp-real-host-matrix` + `tmp-docs-drift-release` on `06` ensures Ticket `06`'s real-host prototype evidence flows directly into the verification matrix and docs/release claims, uses 9/12 tickets (Wave 1/2), and leaves zero unresolved fog entering `/to-spec`.
- **Consequences**: Adds 3 clean, scoped tickets to the frontier/graph (no invalidations, no new glossary terms needed — `Calibration Session`, `Calibration Evidence`, and `Curated Sample` already cover the domain). Easily reversible in Round 3 confirmation if any split should change.
```

#### Data-Round-ID 17 — Data Reply (`Data` -> `agent://Ticket05Worker`)

```markdown
Data-Round-ID: 17
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Use an additive `if_match`, optional for existing callers and mandatory for calibration saves. Bind it to the exact User Preferences destination and the snapshot used for preview, including the absent-file case. Validate it against the snapshot used for the edit and at commit; serialize cooperating preference writers around compare-and-commit. The current server mutex alone does not cover separate CLI/MCP processes or arbitrary external editors. A mismatch requires a new preview and approval, not rebasing the old patch.
- **Rationale**: The precondition binds freshness and destination, not user authority. Consent separately covers the exact selected set-only patch and displayed path. Render canonical strings, preserve the numeric patch without rebuilding it from display values, and disable save on paths that cannot preserve exact values. Do not log the precondition or claim atomic compare-and-swap against non-cooperating editors.
- **Confidence**: high
- **Reopens if**: Cross-process tests expose a lost update among supported writers, a different destination can satisfy the same precondition, or a host changes an approved number in transit.
- **Review Flag**: high [TRAP-DOOR]: This extends a public tool schema. Verify backward compatibility and test absent-to-created, stale or retargeted destinations, cooperating concurrent writes, and precision round-trips before release.

### Q2
- **Selection**: A
- **Answer**: Keep the shared preview and three dispositions. Show the exact path and create/update or rewrite effect, canonical selected values and personal changes, omitted-leaf reasons, and known Project Config overrides with their context and any discovery boundary. A definite denial or pre-commit rejection means nothing was written; a disconnect, timeout, or ambiguous failure does not. For an unknown outcome, report it as unknown and offer read-only verification of current User Preferences. Never retry the write or switch to the CLI silently.
- **Rationale**: Unequivocal consent requires the user to see what changes and what stays effective. A lost response is not evidence that the transport rolled back a successful commit. Keeping the preview intact does not keep an old approval valid after a stale result.
- **Confidence**: high
- **Reopens if**: A target host cannot show the exact selected change or cannot distinguish an explicit rejection from a lost response.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Use capability-checked, opt-in card, single-round form, native ask, then structured conversation, with the same semantics rather than identical rendering. Show the excerpt before asking for a rating and the exact selected patch and destination before asking to save. Forms stay flat and read-only, with scalar choices, no arrays, and optional booleans only where verified. A dismissed or unsupported UI may fall back with observations the client still holds; an explicit session Cancel ends the flow, and declining Save never triggers another write route. A form choice or handoff does not authorize a changed patch.
- **Rationale**: Rich interaction where it actually works even over forcing one long elicitation loop. Capability advertisement is not proof that a host implementation supports the path, and a stateless server cannot promise recovery of observations the host lost.
- **Confidence**: high
- **Reopens if**: Real-host testing shows form elicitation cannot preserve scope, observation continuity, or an unambiguous cancel/save distinction; skip that tier on the affected surface.
- **Review Flag**: none

### Q4
- **Selection**: Custom
- **Answer**: Do not create three standalone decision tickets. Make the observed host/version/platform matrix and exact verification checklist outputs of Ticket 06; spin out a linked manual-prerequisite ticket only if that work identifies a concrete run-blocking operator action. Reuse existing MCP telemetry with the fixed privacy contract and test it in the MCP implementation ticket. Put docs, metadata, drift checks, and release wiring into acceptance criteria for the affected implementation tickets, using only support claims verified by 06. Record these destinations in the map; do not mark host evidence complete before it exists.
- **Rationale**: One owner per deliverable even over graduating routine implementation detail into three deliberation sessions. This preserves the real-host gate and the documentation/telemetry obligations without inventing a manual blocker or a second host review.
- **Confidence**: high
- **Reopens if**: Ticket 06 identifies a specific required action only an operator can perform, or the existing release or telemetry contract presents a genuinely unresolved design tradeoff.
- **Review Flag**: medium [ASSUMPTION]: Ticket 06 must return observed behavior or a specific evidence gap, not just a proposed checklist. Flag any identified run-blocking operator action as high [MANUAL-PREREQ].
```

#### Data-Round-ID 18 — Worker Request (`Ticket05Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 18
Caller-ID: Ticket05Worker
Phase: DecisionTicket
Checkpoint: Ticket 05 Round 3 (Final Approval) — Confirm complete Ticket 05 resolution, carried Review Flags, and graph/glossary mutations
Context: Synthesizing all settled decisions from Rounds 16 and 17 for Ticket 05 (`Decide onboarding entry point, MCP tool/UI contract, and host fallback workflow`) under Delivery Posture `product-production`. Please verify the consolidated decision summary, carried Review Flags, and explicit graph/glossary proposals below and grant final approval (`Status: approved`) if complete.

### Q1
- **Question**: Do you approve the following consolidated Ticket `05` resolution as complete and ready to record in `## Answer` and hand off to Ticket `06` and `/to-spec`?
  1. **Skill Packaging & Entry Points:**
     - Add one dedicated bundled `calibrate` skill (`skills/calibrate/SKILL.md`), embedded in `skills/embed.go` (`Files`, `Native`, `Names`) and exposed from the same single source through APM/plugin discovery, MCP Skills (`skills/list`, `skills/get`), and `read_workflow`.
     - Keep `skills/setup/SKILL.md` as `plugin.json`'s `extensions.com.openai.onboardingSkill` (outside `skills/embed.go`, since machine install precedes MCP) and keep `cognitive-load-writer/SKILL.md` as `read_workflow`'s default entry.
     - Add an optional calibration handoff after Step 5 verification in `skills/setup/SKILL.md` and short pointers in `skills/cognitive-load-writer` (`SKILL.md` + `targets-and-preferences.md`); do not repeat installation or silently register MCP if the user declined it.
  2. **Stateless Two-Tool Read-Only MCP Contract & Single Write Surface:**
     - Add two bounded, stateless, read-only (`ReadOnlyHint: true`, `OpenWorldHint: false`) calibration tools governed by `limits.go` (`MaxTextBytes=20,480`, `MaxResultBytes=65,536` — public schemas and final serialized payload sizes verified in implementation/CI before freezing):
       - `start_calibration`: UI-linked entry (`_meta.ui.resourceUri = "ui://sesame-street-reader/calibration-card.html"`, `_meta.ui.visibility = ["model", "app"]`) returning read-only model/tier availability, optional skippable live-measured first-win demo, and the tier-filtered `Curated Sample` queue (deferring full existing preference detail to preview).
       - `preview_calibration`: plain data tool (no `_meta.ui.resourceUri`, `_meta.ui.visibility = ["model", "app"]`) accepting stateless `observations[]` and optional granted `context_directory`, running live measurement + Ticket 03 derivation, and returning the 15-leaf proposal/omission breakdown, current personal values, exact `User Preferences` destination path, known winning `Project Config` overrides + any discovery `boundary_notices`, canonical `display` strings + exact numeric `user_preferences_patch`, and the destination+snapshot `if_match` precondition. Never echo user source Document prose into tool responses or handoff context.
     - Keep `update_target_values(scope="user", set=...)` as the **only** write surface, adding an additive `if_match` field (optional for existing callers, mandatory for calibration saves) bound to the exact `User Preferences` destination and preview snapshot (including the absent-file state). Validate `if_match` against the edit snapshot and at commit, serialize cooperating preference writers around compare-and-commit (explicitly noting that the server mutex alone does not cover separate CLI/MCP processes or arbitrary external editors, and never claiming atomic CAS against non-cooperating editors), and never log `if_match`. A mismatch requires a fresh preview and new approval (never rebasing the old patch).
     - Render canonical strings (`FormatFloatTarget` / `strconv.FormatInt`), preserve the exact numeric patch without rebuilding it from display text, and disable save on any path that cannot preserve exact values.
  3. **Provisional Offline Inline-First MCP App Card (`io.modelcontextprotocol/ui`):**
     - Embed `ui://sesame-street-reader/calibration-card.html` (`mimeType: "text/html;profile=mcp-app"`) via Go `embed.FS` with all assets inlined, `_meta.ui.csp` omitted (zero-network default CSP), `_meta.ui.prefersBorder: true`, and `inline`-first layout (`ResizeObserver` `ui/notifications/size-changed`, host CSS theme variables).
     - Carry identical canonical semantics in `structuredContent` and `content[0].text` without depending on `CallToolResult._meta`.
     - Feature-detect actual host capabilities (`hostCapabilities.serverTools` + host tool permission): preview or save directly from the card only when exposed and permitted; when direct tool calls are unavailable, the card may hand off minimal rating selections on explicit user action (never raw Document prose and never acting as save approval), falling back to native ask / structured chat.
     - Keep the entire desktop UI contract **provisional** until Ticket `06` records real-host evidence (host, version, platform, observed behavior).
  4. **Read-Only Measurement Consent & Folder Grant Enforcement:**
     - Calibration runs through the shared measurement pipeline under a strict read-only policy: zero setup prompts or Sidecar downloads under any `SESAME_MCP_AUTO_INSTALL` mode (`never`/`ask`/`always`); already-installed models run, missing models report `unavailable` with only an informational, non-triggering setup hint.
     - Enforce existing Folder Grant checks in code for every filesystem `path` and `context_directory`/`directory`; a denial stops that input and cannot be bypassed via shell or transposed into inline `text`. Accept validated inline Markdown supplied directly by the user (`<= 1 MiB`, UTF-8, no NUL) with zero project discovery unless an explicit directory is granted; if provenance is unclear, ask for a direct paste or authorized path rather than copying the file.
  5. **Shared Preview-Before-Save Contract, Failure Semantics & 4-Tier Progressive Enhancement:**
     - Across all 4 tiers (**Tier 1**: provisional MCP App card -> **Tier 2**: single-round flat read-only form elicitation gated by `supportsFormElicitation(req)`, scalar choices, no arrays, optional booleans only where verified -> **Tier 3**: host-native ask -> **Tier 4**: structured conversation), preserve identical semantics: always display the excerpt before asking for a rating, and always display the exact destination path, create/update/canonical-TOML-rewrite effect, canonical selected values & personal changes, grouped omitted-leaf reasons (`unavailable`/`insufficient_evidence`/`contradictory`), and known `Project Config` overrides + discovery `boundary_notices` before asking to save.
     - Offer the 3 explicit dispositions (**Save selected leaves to `User Preferences`**, **Use for this session only**, **Cancel**). A dismissed/unsupported UI may degrade with client-held observations; explicit **Cancel** ends the flow; declining Save never triggers another write route; no form choice or handoff authorizes a changed patch.
     - Distinguish definite pre-commit rejections/denials (**nothing was written**; old approval invalid after stale result) from disconnects, timeouts, or ambiguous transport failures (**outcome unknown** — report as unknown and offer read-only verification of current `User Preferences`; never silently retry the write or switch to the CLI).
  6. **Carried Review Flags (verbatim from Rounds 16–17):**
     - `high [TRAP-DOOR]`: This extends a public tool schema. Verify backward compatibility and test absent-to-created, stale or retargeted destinations, cooperating concurrent writes, and precision round-trips before release.
     - `medium [ASSUMPTION]`: Verify capability discovery, fallback, and explicit save on the specific desktop host, version, and platform before locking protocol details or claiming support.
     - `medium [ASSUMPTION]`: Ticket 06 must return observed behavior or a specific evidence gap, not just a proposed checklist. Flag any identified run-blocking operator action as high [MANUAL-PREREQ].
  7. **Downstream Ownership of the 3 Map Fog Areas (No Extra Standalone Decision Tickets):**
     - Real-host host/version/platform matrix & exact verification checklist -> outputs of **Ticket `06`** (spinning out a linked `task-hitl-manual-prereq` ticket only if Ticket `06` identifies a concrete run-blocking operator action; do not mark host evidence complete before it exists).
     - Calibration telemetry -> reuse existing MCP telemetry (`internal/mcpserver/telemetry.go`) under the fixed privacy boundary (zero Document prose, ratings, paths, or logged `if_match` preconditions), verified in the MCP implementation ticket.
     - Docs, plugin metadata, drift checks (`skills/drift_test.go`, `plugin_marketplace_test.go`, `docs_mcp_test.go`), and MCPB release-check wiring -> acceptance criteria of the affected implementation tickets, citing only desktop compatibility claims verified by Ticket `06`.
- **Options**: A. Approve this consolidated Ticket `05` resolution (`Status: approved`); B. Request specific revisions before approval (`Status: continue`).
- **Recommendation**: **A.** Every requirement of Ticket `05` and every constraint from Rounds `16` and `17` is faithfully captured and ready to unblock Ticket `06`.
- **Consequences**: Closes Ticket `05`, unblocks Ticket `06`, and locks the handoff contract into `/to-spec`.

### Q2
- **Question**: Do you approve the exact graph and glossary mutation payload for Ticket `05`: `new_tickets: []`, `graduated_fog: []`, `out_of_scope: []`, `invalidated_tickets: []`, and `glossary_delta: []`?
- **Options**: A. Approve all five empty mutation arrays (`Status: approved`), keeping the 3 Fog areas assigned to their single owners (`Ticket 06` and implementation ticket acceptance criteria) without adding standalone decision tickets, scope cuts, invalidations, or duplicate glossary entries; B. Propose a specific ticket, fog graduation, scope cut, invalidation, or glossary term before closing Ticket `05` (`Status: continue`).
- **Recommendation**: **A.** Matches Round 17 Q4 exactly and keeps the existing staged glossary terms (`Calibration Session`, `Calibration Evidence`, `Curated Sample`) and `CONTEXT.md` vocabulary clean.
- **Consequences**: Ticket graph stays at 6 tickets (`01`–`06`), with `06` immediately unblocked as the next frontier ticket.
```

#### Data-Round-ID 18 — Data Reply (`Data` -> `agent://Ticket05Worker`)

```markdown
Data-Round-ID: 18
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: A
- **Answer**: Approve Ticket 05 for handoff to Ticket 06 and `/to-spec`. Carry forward the opt-in, verified-host requirement for form elicitation, and enable Save or Session-only only with a nonempty selection. A calibration save must send and enforce `if_match`; an unsupported precondition, stale preview, or precision loss must never fall through to an unconditional write. The card and public calibration schemas remain provisional until verified; this approval is not a compatibility claim.
- **Rationale**: The resolution preserves one write authority, exact preview and consent, truthful unknown-outcome handling, and existing Folder Grants and setup boundaries. Retain the medium [ASSUMPTION] flag to verify discovery, fallback, and explicit save on the actual host/version/platform before locking protocol details.
- **Confidence**: high
- **Reopens if**: Ticket 06 cannot demonstrate at least one end-to-end interactive desktop flow, or implementation tests cannot preserve consent, precision, or freshness across supported cooperating writers.
- **Review Flag**: high [TRAP-DOOR]: This extends a public tool schema. Verify backward compatibility and test absent-to-created, stale or retargeted destinations, cooperating concurrent writes, and precision round-trips before release.

### Q2
- **Selection**: A
- **Answer**: Approve all five empty mutation arrays. Keep the observed host matrix and checklist with Ticket 06, and telemetry, documentation, drift, and release obligations with the affected implementation tickets. Record those owners without marking unverified host evidence complete.
- **Rationale**: No separate deliberation tickets or vocabulary changes are needed. Add a linked manual-prerequisite ticket only for a concrete operator action that blocks the run.
- **Confidence**: high
- **Reopens if**: Ticket 06 identifies a specific operator-only blocker, or the release or telemetry work uncovers a genuinely unresolved design decision.
- **Review Flag**: medium [ASSUMPTION]: Ticket 06 must return observed behavior or a specific evidence gap, not just a proposed checklist. Flag any identified run-blocking operator action as high [MANUAL-PREREQ].
```

<!-- BOUNDARY-END: ticket-05 -->
