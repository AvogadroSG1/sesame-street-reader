# 05: Decide onboarding entry point, MCP tool/UI contract, and host fallback workflow

- **ID**: `05`
- **Type**: `grilling`
- **Status**: `closed`
- **Blocked by**: [01: Research MCP Apps, UI cards, and elicitation across desktop hosts](./01-research-mcp-apps-ui-cards-and-elicitation-across-desktop-hosts.md), [03: Decide calibration evidence model, target derivation math, and reading-posture persistence](./03-decide-calibration-evidence-model-target-math-and-posture-persistence.md)

## Question

Settle the end-to-end onboarding entry point, MCP tool/UI contract, and multi-host fallback workflow based on verified host capabilities: (1) skill packaging and entry points (dedicated onboarding/calibration skill vs extending `setup` and `cognitive-load-writer`, `plugin.json` metadata, MCP Skills extension and `read_workflow`), (2) exact MCP tool(s), UI card resource or form-elicitation contract, and 65,536 / 20,480-byte response budgeting, (3) preview-before-save contract for User Preferences (identifying destination file, distinguishing personal changes from winning Project Config overrides, reporting save failures explicitly, honoring Folder Grants on source Document reads and Sidecar download consent), and (4) parity across UI-card hosts, native-ask hosts, and structured conversational hosts.

## Answer

**Approved via Data Rounds `16`–`18` (`Delivery-Posture: product-production`, `Status: approved`).** The desktop UI card and public calibration schemas remain **provisional** until verified with real-host evidence in Ticket `06`; this decision is not a host compatibility claim.

### 1. Skill Packaging & Entry Points
- **Dedicated bundled `calibrate` skill:** Add `skills/calibrate/SKILL.md` embedded in `skills/embed.go` (`Files`, `Native`, and `Names`) and exposed from the same single source through APM/plugin discovery, the MCP Skills extension (`skills/list`, `skills/get`), and `read_workflow`.
- **Existing entries preserved:** Keep `skills/setup/SKILL.md` as `plugin.json`'s `extensions.com.openai.onboardingSkill` (outside `skills/embed.go`, since machine/CLI/MCP installation precedes MCP runtime), and keep `cognitive-load-writer/SKILL.md` as `read_workflow`'s default entry.
- **Bridges without re-running install:** Add an optional post-verification calibration handoff in `skills/setup/SKILL.md` (Step 5) and concise calibration pointers in `skills/cognitive-load-writer` (`SKILL.md` and `references/targets-and-preferences.md`). Never repeat installation or silently register MCP if the user declined it.

### 2. Stateless Two-Tool Read-Only MCP Contract & Single Write Surface
- **Two bounded, stateless, read-only calibration tools (`ReadOnlyHint: true`, `OpenWorldHint: false`)** governed by `internal/mcpserver/limits.go` (`MaxTextBytes = 20,480`, `MaxResultBytes = 65,536`; public schemas and serialized payload budgets are verified before freezing):
  1. **`start_calibration`** *(UI-linked entry; `_meta.ui.resourceUri = "ui://sesame-street-reader/calibration-card.html"`, `_meta.ui.visibility = ["model", "app"]`)*: returns read-only model/tier availability (`pure_go` | `spacy` | `spacy+gliner`), the optional skippable live-measured Pure-Go-led first-win before/after demonstration, and the tier-filtered `Curated Sample` queue (no pre-rating metric scores or evaluative hints). Full existing preference detail is deferred to `preview_calibration` rather than required to start the first win.
  2. **`preview_calibration`** *(pure data tool; no `_meta.ui.resourceUri` so hosts do not remount the card; `_meta.ui.visibility = ["model", "app"]`)*: accepts stateless `observations[]` (Curated Sample IDs and/or user-supplied Document `path` or validated inline `text` + optional granted `directory`) plus optional granted `context_directory`; runs live measurement under the read-only calibration policy and Ticket `03`'s deterministic 15-leaf derivation engine; returns the grouped 15-leaf proposal/omission breakdown, current personal `User Preferences` values, exact `User Preferences` destination path (`preferences.UserFileIn`), any known winning `Project Config` overrides with context and discovery `boundary_notices`, canonical `display` strings (`FormatFloatTarget` / `strconv.FormatInt`) alongside exact numeric `value`s and a canonical set-only `user_preferences_patch`, and the destination+snapshot `if_match` precondition. **Never** echo user source `Document` prose into tool responses or handoff context.
- **Single write surface (`update_target_values`) with mandatory calibration `if_match`:**
  - Keep `update_target_values(scope="user", set=...)` as the **only** disk-write route.
  - Extend `update_target_values` with an additive `if_match` field: **optional** for existing non-calibration callers (preserving backward compatibility) and **mandatory** for calibration saves.
  - Bind `if_match` to **both** the exact `User Preferences` destination and the exact file snapshot used for preview (including the absent-file sentinel). Validate `if_match` against the snapshot used to compute the edit and at commit, serializing cooperating preference writers around compare-and-commit (noting explicitly that `Server.editMu` alone does not cover separate CLI/MCP processes or arbitrary external editors, and never claiming atomic compare-and-swap against non-cooperating editors).
  - **Never** log `if_match`. An unsupported precondition, stale preview/`if_match` mismatch, or precision loss MUST **never** fall through to an unconditional write; a mismatch requires a fresh `preview_calibration` and a fresh explicit user approval (never rebasing the old patch).
- **Precision preservation:** Render canonical strings (`FormatFloatTarget` / `strconv.FormatInt`), preserve exact numeric values in the patch without rebuilding numbers from display text, and disable saving on any path that cannot preserve exact values.

### 3. Provisional Offline Inline-First MCP App Card (`io.modelcontextprotocol/ui`)
- Register `ui://sesame-street-reader/calibration-card.html` (`mimeType: "text/html;profile=mcp-app"`) embedded via Go `embed.FS` with all HTML/CSS/JS assets inlined, `_meta.ui.csp` omitted (enforcing the default zero-network CSP — no independent network access), `_meta.ui.prefersBorder: true`, and `inline`-first layout (`ResizeObserver` `ui/notifications/size-changed`, host CSS theme variables). Resource exemption from tool byte caps is not permission for a large or networked UI.
- Deliver identical canonical result semantics in both `structuredContent` and `content[0].text` without relying on `CallToolResult._meta`. Treat Markdown strictly as data.
- Feature-detect actual host capabilities (`hostCapabilities.serverTools` and host tool permissions): the card may invoke `preview_calibration` or `update_target_values` directly only when the host exposes the relevant tool and permits the operation. When direct calls are unavailable, the card may hand off minimal rating selections on an explicit user action (never raw Document prose and never acting as save approval), falling back to native ask or structured chat.
- Remains **provisional** until Ticket `06` records observed behavior (host, version, platform) on real desktop hosts.

### 4. Read-Only Measurement Consent & Folder Grant Enforcement
- **Zero Sidecar auto-provisioning during calibration:** Calibration calls the shared measurement pipeline under a strict read-only policy—no setup prompts and no Sidecar downloads under any `SESAME_MCP_AUTO_INSTALL` mode (`never`, `ask`, `always`). Already-installed models run; missing models report `unavailable` with only an informational, separate setup hint.
- **Folder Grants & inline Markdown:** Enforce existing `internal/mcpserver/access.go` Folder Grant checks in code for every filesystem `path` and `directory`/`context_directory`. A denial stops that input and MUST NOT be routed through a shell or transposed into inline `text`. Accept validated inline Markdown supplied directly by the user (`<= 1 MiB`, valid UTF-8, no NUL byte) with zero project discovery unless an explicit directory is granted; when provenance is unclear, ask for a direct paste or an authorized path rather than copying the file.

### 5. Shared Preview-Before-Save Contract, Failure Semantics & 4-Tier Progressive Enhancement
- **Shared preview before every save (all 4 tiers):** Before asking to save, always display:
  1. Exact `User Preferences` destination path, whether the file will be created or updated, and the canonical TOML rewrite effect (comments not preserved).
  2. Proposed leaves (`proposed`) with exact canonical `display` values, evidence labels (`single_anchor` | `anchored` | `bracketed`) + bucket counts, current personal values/changes, and per-leaf selection controls.
  3. Grouped omitted leaves (`unavailable` with exact reason and never `0`, `insufficient_evidence`, `contradictory` distinguishing tie vs conflict vs unrepresentable midpoint) while keeping per-leaf detail and existing `User Preferences` values preserved (set-only additive merge; zero `unset` action).
  4. Known winning `Project Config` overrides (`value`, `display`, `path`), their project context, and any Folder Grant discovery `boundary_notices` (or a concise note when no project folder was inspected).
- **Three explicit dispositions:**
  - **Save selected leaves to `User Preferences`** — enabled **only** with a nonempty selection (`>= 1` proposed leaf); binds explicit user approval to the exact selected set-only patch, displayed destination, and `if_match` precondition.
  - **Use for this session only** — enabled **only** with a nonempty selection (`>= 1` proposed leaf); applies as a live `Reading Load Posture` session override with zero disk write, visibly distinct from configured `Target Value`s.
  - **Cancel** — always available; ends the flow with zero disk writes and zero session override.
- **Definite rejection vs. unknown outcome:**
  - A definite denial or pre-commit rejection (host-disabled tool, declined approval, `if_match` mismatch, `ErrLinked`, permission error, invalid existing TOML, size limit) means **nothing was written**; quote the error, invalidate the old approval on stale state, and offer a fresh preview or **Session-only** / **Cancel**.
  - A disconnect, timeout, or ambiguous transport failure does **not** prove rollback: report the outcome as **unknown** and offer read-only verification of current `User Preferences`. **Never** silently retry the write or switch to the CLI.
- **4-Tier Progressive Enhancement Ladder (same semantics, not identical rendering):**
  1. **Tier 1 — Provisional MCP App Card:** When host advertises `io.modelcontextprotocol/ui` (`text/html;profile=mcp-app`); direct preview/save only when `serverTools` is exposed and permitted, otherwise minimal rating-only handoff on explicit user action.
  2. **Tier 2 — Opt-in Bounded Single-Round MCP Form Elicitation:** Gated strictly on `supportsFormElicitation(req)` and verified host support; always render the Markdown excerpt or full preview table in chat first, then use flat read-only forms (scalar choices, zero multi-select arrays, optional booleans only where verified, single-paragraph plain-text `message`). Form elicitation returns user choice only (never writes directly and never authorizes a changed patch).
  3. **Tier 3 — Host-Native Ask Tool:** Single-choice compatible (`AskUserQuestion`, `request_user_input`, `omp ask`) when higher tiers are unavailable or declined.
  4. **Tier 4 — Structured Conversation:** Universal baseline on Pi, tools-only, headless, or chat-only hosts.
  - Across all tiers: a dismissed/unsupported UI may fall back with observations the client still holds (the stateless server cannot promise recovery of observations a host dropped); an explicit session **Cancel** ends the flow; declining Save never triggers another write route.

### 6. Carried Review Flags & Downstream Ownership of Map Fog Areas
- **Carried Review Flags (verbatim):**
  - **`high [TRAP-DOOR]`**: This extends a public tool schema. Verify backward compatibility and test absent-to-created, stale or retargeted destinations, cooperating concurrent writes, and precision round-trips before release.
  - **`medium [ASSUMPTION]`**: Verify capability discovery, fallback, and explicit save on the specific desktop host, version, and platform before locking protocol details or claiming support.
  - **`medium [ASSUMPTION]`**: Ticket 06 must return observed behavior or a specific evidence gap, not just a proposed checklist. Flag any identified run-blocking operator action as high [MANUAL-PREREQ].
- **Downstream Ownership of the 3 `Not yet specified` Map Areas (no extra standalone decision tickets):**
  - **Real-host desktop verification matrix & checklist** → outputs of **Ticket `06`** (spin out a linked `task-hitl-manual-prereq` ticket only if Ticket `06` identifies a concrete run-blocking operator action; never mark host evidence complete before it exists).
  - **Calibration telemetry** → reuse existing MCP telemetry (`internal/mcpserver/telemetry.go`) under the fixed privacy contract (no Document prose, ratings, paths, or logged `if_match` preconditions), verified in the MCP implementation ticket.
  - **Documentation, plugin metadata, drift checks (`skills/drift_test.go`, `plugin_marketplace_test.go`, `docs_mcp_test.go`), and MCPB release checks** → acceptance criteria of the affected implementation tickets, using only desktop compatibility claims verified by Ticket `06`.

### 7. Approved Graph & Glossary Proposals
- **`new_tickets`**: none (`[]`).
- **`graduated_fog`**: none (`[]`).
- **`out_of_scope`**: none (`[]`).
- **`invalidated_tickets`**: none (`[]`).
- **`glossary_delta`**: none (`[]`; existing staged `Calibration Session`, `Calibration Evidence`, and `Curated Sample` align cleanly).
