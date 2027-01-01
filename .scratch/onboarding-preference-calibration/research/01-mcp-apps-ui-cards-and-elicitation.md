# MCP Apps UI Cards and Form Elicitation Across Desktop Hosts (`Ticket 01`)

**Reader Takeaway:** `github.com/modelcontextprotocol/go-sdk v1.9.1` (already pinned in `go.mod`) can serve both **MCP Apps (`io.modelcontextprotocol/ui`, SEP-1865)** and **dual-protocol MCP form elicitation (SEP-2322 MRTR + legacy `2025-11-25` bridge)** today with zero new Go dependencies. MCP Apps runs an interactive HTML5 card inside a sandboxed iframe (`ui://` resource, `text/html;profile=mcp-app`) and supports a **100% offline, zero-network single-file HTML bundle** under the default restrictive CSP—preserving our local-only privacy invariant. Host support is uneven across desktop targets, so the onboarding Calibration Session MUST follow a four-tier progressive enhancement stack: **MCP App card → MCP form elicitation (lowest-common-denominator flat schema) → host-native ask tool → structured conversation**, and desktop compatibility claims remain provisional until live GUI verification runs against installed desktop apps.

**Research Question:** What interactive UI card and form-elicitation protocols are supported in `github.com/modelcontextprotocol/go-sdk v1.9.1` (MCP `2026-07-28`) and on actual target desktop MCP Hosts (Codex / ChatGPT Desktop, Claude Desktop / MCPB hosts, Pi, Oh My Pi, plus VS Code and Cursor for portability)? What are the exact wire contracts, sandbox/CSP/postMessage/tool-call bridge rules, form-elicitation constraints, `plugin.json` UI hooks, and fallback behaviors?

**Bottom Line:**

- **`go-sdk v1.9.1` is ready for both protocols.** It ships no dedicated `ext-apps` helper package, yet exposes every required primitive (`Tool.Meta`, `Server.AddResource`, `ResourceContents.Meta`, `CallToolResult.StructuredContent`/`Meta`, `ServerCapabilities.AddExtension`, `req.ClientCapabilities()`). Form elicitation is already built in and already used in `internal/mcpserver/setup.go`, with automatic bridging from `2026-07-28` `InputRequests` to legacy `2025-11-25` `elicitation/create` via `serverMultiRoundTripMiddleware`.
- **Self-contained offline HTML cards fit our local-only posture.** Omitting `_meta.ui.csp` enforces `default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'none'`. Embedding a single-file HTML/CSS/JS bundle via Go `embed.FS` requires zero external network requests, zero CDN origins, and zero `ui.domain` configuration for local stdio servers.
- **`plugin.json` has NO interactive UI card hooks.** OpenAI's `extensions.com.openai` offers `onboardingSkill` (already wired to `./skills/setup/SKILL.md`), marketplace `interface` metadata, `requires_local_executor`, and Codex-desktop lifecycle `hooks`. Interactive cards always live on the MCP server via MCP Apps.
- **Claude Desktop (`19.39161.4` locally observed) confirms local stdio MCP Apps, with two local caveats.** First-party docs confirm local stdio (`claude_desktop_config.json`) and MCPB extension widgets can call their own server's tools, whereas Claude Code-added servers in the Desktop Code tab render in a local frame (`19.9903.0+`) where **the widget cannot call tools**. Form elicitation is GA (`2026-11-24`) for remote connectors and Claude Code direct servers; Desktop Chat support for local stdio / MCPB elicitation is undocumented and unverified.
- **Codex / ChatGPT Desktop (`ChatGPT.app 26.1218.42203`, `codex-cli 0.179.0` locally observed) is feature-gated for local stdio MCP Apps and drops multi-select elicitation.** ChatGPT supports MCP Apps for remote HTTPS connectors; Codex closed `#28912` claiming inline/side-panel/fullscreen MCP Apps support, yet `codex features list` on `codex-cli 0.179.0` still reports `enable_mcp_apps = under development (false)` and `mcp_2026_07_28 = under development (false)`. `tool_call_mcp_elicitation` is `stable (true)`, but open bug `openai/codex#64806` drops multi-select array fields and breaks the whole form.
- **Oh My Pi (`omp/19.2.1`) supports `2026-07-28` form elicitation and native `ask`, not MCP Apps.**
- **Pi (`pi 1.7.0`) supports neither MCP Apps nor MCP elicitation.** Its official docs state that Pi fails tool calls requesting elicitation; gating strictly on `supportsFormElicitation(req)` keeps Pi safe and drops cleanly to structured conversation.
- **VS Code (`1.151.1`) and Cursor (now Grok Build docs) support both MCP Apps and form elicitation**, with verified quirks: VS Code supports `inline` display mode only and `ui/message` fills chat input without auto-sending; Cursor had a verified bug stripping `_meta` from `ui/notifications/tool-result` (so cards MUST read from `structuredContent`, never rely on `CallToolResult._meta`).

---

## 1. Evidence Base

| Label | Source / Location | Verified On |
| --- | --- | --- |
| `GO-SDK` | `$GOMODCACHE/github.com/modelcontextprotocol/go-sdk@v1.9.1/mcp/` (`server.go`, `protocol.go`, `content.go`, `mrtr.go`, `shared.go`, `elicitation_test.go`) | 2026-12-23 |
| `REPO` | `go.mod`, `plugin.json`, `internal/mcpserver/{server.go,setup.go,setup_test.go,limits.go,native_skills.go}`, `docs/adr/0007-local-mcp-server.md`, `docs/research/mcp-*.md` | 2026-12-23 |
| `LOCAL-MAC` | Read-only inspection on macOS `27.2` (`26B123`, `arm64`): `/Applications/Claude.app` (`19.39161.4`), `/Applications/ChatGPT.app` (`26.1218.42203`, build `47485`), `/Applications/Visual Studio Code.app` (`1.151.1`), `codex-cli 0.179.0` (`codex features list`), `omp/19.2.1`, `pi 1.7.0` | 2026-12-23 |
| `SEP-1865` | Official MCP Apps Specification (`2026-01-26`, Stable): <https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx> and <https://modelcontextprotocol.io/extensions/apps/overview> | 2026-12-23 |
| `ELICIT-SPEC` | Official MCP Elicitation Specification (`2026-07-28`): <https://modelcontextprotocol.io/specification/2026-07-28/client/elicitation> | 2026-12-23 |
| `MATRIX` | Official MCP Extension Support Matrix: <https://modelcontextprotocol.io/extensions/client-matrix> | 2026-12-23 |
| `CLAUDE` | Anthropic first-party docs: [MCP Apps Getting Started](https://claude.com/docs/connectors/building/mcp-apps/getting-started), [MCP Apps Quickstart](https://claude.com/docs/connectors/building/mcp-apps/quickstart), [Managed MCP Servers / Desktop](https://claude.com/docs/third-party/claude-desktop/managed-mcp-servers), [MCP Elicitation](https://claude.com/docs/connectors/building/elicitation), [Claude Code MCP](https://code.claude.com/docs/en/mcp), [Claude Code Hooks / `AskUserQuestion`](https://code.claude.com/docs/en/hooks) | 2026-12-23 |
| `OPENAI` | OpenAI first-party docs & Codex source/issues: [ChatGPT UI / MCP Apps](https://developers.openai.com/plugins/build/chatgpt-ui), [Package your plugin](https://developers.openai.com/plugins/build/plugins), [Desktop-only plugins](https://developers.openai.com/plugins/deploy/desktop-only), `openai/codex` issues [`#21019`](https://github.com/openai/codex/issues/21019), [`#28912`](https://github.com/openai/codex/issues/28912), [`#35906`](https://github.com/openai/codex/issues/35906), [`#41797`](https://github.com/openai/codex/issues/41797), [`#64806`](https://github.com/openai/codex/issues/64806), commit [`2055a99a`](https://github.com/openai/codex/commit/2055a99a), `codex-rs/tui/src/bottom_pane/mcp_server_elicitation.rs` | 2026-12-23 |
| `OMP` | Oh My Pi first-party docs & repo: [`mcp-authoring.mdx`](https://github.com/can1357/oh-my-pi/blob/main/site/src/routes/docs/pages/mcp-authoring.mdx), [`elicitation.ts`](https://github.com/can1357/oh-my-pi/blob/main/packages/coding-agent/src/mcp/elicitation.ts), PR [`#23331`](https://github.com/can1357/oh-my-pi/pull/23331), README (`ask` tool) | 2026-12-23 |
| `PI` | Pi first-party docs & repo: [Pi MCP Servers](https://docs.pi.dev/latest/mcp), [RPC Extension UI](https://docs.pi.dev/latest/rpc-extension-ui), [`earendil-works/pi#10274`](https://github.com/earendil-works/pi/issues/10274) | 2026-12-23 |
| `VSCODE` | VS Code first-party docs: [Integrate MCP servers with Copilot](https://code.visualstudio.com/api/extension-guides/ai/mcp.md), [v1.102](https://code.visualstudio.com/updates/v1_102), [v1.107](https://code.visualstudio.com/updates/v1_107), [v1.109](https://code.visualstudio.com/updates/v1_109), [MCP Apps blog](https://code.visualstudio.com/blogs/2026/01/26/mcp-apps-support) | 2026-12-23 |
| `CURSOR` | Cursor / Grok Build docs & bug reports: [Cursor 2.6 Changelog](https://cursor.com/changelog/2-6), [Cursor / Grok Build MCP Docs](https://cursor.com/docs/mcp), [Forum `#158703` (`_meta` stripped)](https://forum.cursor.com/t/mcp-apps-cursor-strips-meta-from-ui-notifications-tool-result-before-forwarding-to-the-widget/158703), [Forum `#165222` (3.9.16 regression)](https://forum.cursor.com/t/mcp-apps-client-stopped-issuing-resources-read-ui-widgets-dont-mount-regression-in-3-9-16/165222) | 2026-12-23 |

---

## 2. `github.com/modelcontextprotocol/go-sdk v1.9.1` Capabilities

This repo pins `github.com/modelcontextprotocol/go-sdk v1.9.1` on Go `1.26.12` (`REPO` `go.mod:3,14`). Direct source inspection of `$GOMODCACHE/.../go-sdk@v1.9.1` establishes the following facts.

### 2.1 MCP Apps (`io.modelcontextprotocol/ui`) in `go-sdk v1.9.1`

`go-sdk v1.9.1` contains **no dedicated `ext-apps` helper package** (grepping the entire module for `ext-apps`, `mcp-app`, `modelcontextprotocol/ui`, and `ui://` returns zero matches). However, **every wire primitive required by SEP-1865 is natively supported**, and OpenAI's official Go MCP Apps example (`OPENAI` `chatgpt-ui`, targeting `go-sdk v1.8.0+`) uses these exact APIs:

| SEP-1865 Requirement | `go-sdk v1.9.1` Support | Exact Source Location |
| --- | --- | --- |
| Tool `_meta.ui.resourceUri` & `_meta.ui.visibility` | `mcp.Tool.Meta` (`mcp.Meta`, JSON `"_meta,omitempty"`) | `GO-SDK` `mcp/protocol.go:2003-2006` |
| Register `ui://` resource with `text/html;profile=mcp-app` | `Server.AddResource(&mcp.Resource{URI, Name, MIMEType, Meta}, handler)` | `GO-SDK` `mcp/protocol.go:1768-1783`, `mcp/server.go:644` |
| Return HTML + `_meta.ui.{csp, permissions, prefersBorder, domain}` from `resources/read` | `mcp.ResourceContents` includes `URI`, `MIMEType`, `Text`, `Blob`, AND `Meta` (`"_meta,omitempty"`) | `GO-SDK` `mcp/content.go:302-327` |
| Return `content`, `structuredContent`, and `_meta` from `tools/call` | `mcp.CallToolResult` has `Meta`, `Content`, `StructuredContent`, `IsError` | `GO-SDK` `mcp/protocol.go:336-362` |
| Declare server `io.modelcontextprotocol/ui` capability | `ServerCapabilities.AddExtension("io.modelcontextprotocol/ui", map[string]any{})` | `GO-SDK` `mcp/protocol.go:2359-2395` |
| Inspect client `io.modelcontextprotocol/ui` capability per call or session | `req.ClientCapabilities().Extensions["io.modelcontextprotocol/ui"]` — reads `2026-07-28` per-request `_meta["io.modelcontextprotocol/clientCapabilities"]` first, falling back to legacy `InitializeParams.Capabilities` | `GO-SDK` `mcp/shared.go:837-849` |
| Interaction with repo `boundResults` size cap | `internal/mcpserver/limits.go:167-193` ONLY caps `tools/call` for tools explicitly listed in `cappedTools` (`MaxResultBytes = 65536`, `MaxTextBytes = 20480`). `resources/read` is **not capped**, so embedded `ui://` HTML bundles are unaffected. | `REPO` `internal/mcpserver/limits.go:15-28,167-193` |

### 2.2 MCP Form Elicitation in `go-sdk v1.9.1` (Already Used in This Repo)

Form elicitation is **fully implemented in `go-sdk v1.9.1`** and **already deployed in production** in this repo for Sidecar model download consent (`REPO` `internal/mcpserver/setup.go:270-442`):

- **Unified dual-protocol pattern (`InputRequests` + `RequestState`):**
  - On MCP `2026-07-28`, direct server-initiated `ServerSession.Elicit()` is **forbidden** (`assertServerInitiatedRequestAllowed` returns an error per SEP-2322 / SEP-2575; `GO-SDK` `mcp/server.go:1870-1878`).
  - Instead, a tool handler returns `&mcp.CallToolResult{InputRequests: mcp.InputRequestMap{key: &mcp.ElicitParams{Mode: "form", Message: ..., RequestedSchema: ...}}, RequestState: token}` with **no `Content`** (mixing `Content` and `InputRequests` fails `validateMultiRoundTripResult` with JSON-RPC internal error; `GO-SDK` `mcp/mrtr.go:62-69`).
  - `go-sdk v1.9.1` stamps `"resultType": "input_required"` on `2026-07-28` (`GO-SDK` `mcp/protocol.go:45-58`).
  - **Automatic legacy bridge (`2025-11-25`):** For legacy clients that negotiated `initialize`, `serverMultiRoundTripMiddleware()` automatically intercepts `InputRequests`, sends server-initiated `elicitation/create` over stdio, collects `ElicitResult`, and re-invokes the handler with `InputResponses` and `RequestState` up to `maxMultiRoundTripRetries = 10` (`GO-SDK` `mcp/mrtr.go:16,131-148`). This repo already verifies that exact legacy stdio flow in `TestLegacyHostAnswersTheElicitationRequestOverStdio` (`REPO` `internal/mcpserver/setup_test.go:421-429`).
- **Capability detection:** `supportsFormElicitation(req)` in `internal/mcpserver/setup.go:335-341` checks `req.ClientCapabilities().Elicitation` and handles both explicit `Form != nil` and backward-compatible empty `{}` (`URL == nil`).
- **Schema validation:** `go-sdk` validates returned form values against `RequestedSchema` using `github.com/google/jsonschema-go` (JSON Schema draft `2020-12`) and applies schema defaults (`GO-SDK` `mcp/server.go:2022-2039`, `mcp/protocol.go:2223-2226`).

---

## 3. Protocol Wire Contracts & Constraints

### 3.1 MCP Apps (`io.modelcontextprotocol/ui`, SEP-1865 Stable `2026-01-26`)

All wire rules below are verified directly against `SEP-1865`:

1. **Capability Negotiation (`SEP-1865` lines 1491–1560):**
   - Client declares `extensions["io.modelcontextprotocol/ui"] = {"mimeTypes": ["text/html;profile=mcp-app"]}` (in `initialize.params.capabilities` on legacy versions, or `_meta["io.modelcontextprotocol/clientCapabilities"]` per request on `2026-07-28`).
   - Server declares `extensions["io.modelcontextprotocol/ui"] = {}` in `ServerCapabilities`, registers `ui://...` resources, and attaches `_meta.ui` on UI-linked tools.
2. **Tool-to-UI Linkage & Visibility (`SEP-1865` lines 319–403):**
   - Tool descriptor sets `_meta.ui.resourceUri` (e.g., `"ui://sesame-street-reader/calibration-card.html"`). Flat `_meta["ui/resourceUri"]` is deprecated; ChatGPT's `_meta["openai/outputTemplate"]` is a legacy alias (`OPENAI` `chatgpt-ui`).
   - `_meta.ui.visibility` defaults to `["model", "app"]`:
     - `"model"`: visible in `tools/list` and callable by the LLM.
     - `"app"`: callable by the iframe View via `tools/call` **on the same server connection only** (cross-server calls blocked).
     - `visibility: ["app"]` hides UI-internal helper tools (e.g., re-scoring sample ratings or fetching a preview diff inside the card) from the LLM's tool list while keeping them callable from the card.
3. **UI Resource Format & Sandbox CSP (`SEP-1865` lines 55–288, 469–487, 1695–1758):**
   - `uri` MUST use the `ui://` scheme; `mimeType` MUST be `"text/html;profile=mcp-app"`; HTML5 payload returned in `text` (or base64 `blob`).
   - Web hosts MUST wrap the View in a cross-origin double-iframe sandbox proxy (`allow-scripts`, `allow-same-origin`); desktop/native hosts render the View in a sandboxed iframe.
   - **Restrictive default CSP when `_meta.ui.csp` is omitted:**
     ```text
     default-src 'none';
     script-src 'self' 'unsafe-inline';
     style-src 'self' 'unsafe-inline';
     img-src 'self' data:;
     media-src 'self' data:;
     connect-src 'none';
     frame-src 'none';
     object-src 'none';
     base-uri 'self';
     ```
   - **Architectural win for this repo:** If we inline all CSS and JS into a single HTML5 file embedded in the Go binary (`embed.FS`) and omit `_meta.ui.csp` (no `connectDomains`, no `resourceDomains`, no external CDN like `unpkg.com`), the card runs **100% offline with zero network egress**, satisfies every host's strictest sandbox/egress policy (including Claude Desktop's `allowedEgressHosts` and enterprise firewalls), and never needs a remote `ui.domain`.
   - Set `_meta.ui.prefersBorder: true` explicitly (`SEP-1865` lines 220–229 recommends always specifying it because host defaults vary).
4. **Iframe ↔ Host `postMessage` JSON-RPC 2.0 Bridge (`SEP-1865` lines 411–1490):**
   - **Zero-dependency option:** Views can either bundle `@modelcontextprotocol/ext-apps`'s `App` class or speak the JSON-RPC 2.0 `postMessage` protocol directly (`SEP-1865` lines 426–465).
   - **Handshake:** View sends `ui/initialize` (advertising `appCapabilities.availableDisplayModes`, e.g., `["inline"]`) → Host replies with `McpUiInitializeResult` (`hostCapabilities`: `serverTools`, `serverResources`, `openLinks`, `logging`, `sandbox`; `hostContext`: `theme`, standardized `--color-*`/`--font-*`/`--border-radius-*` CSS variables, `displayMode`, `availableDisplayModes`, `containerDimensions`, `locale`, `platform`) → View sends `ui/notifications/initialized`.
   - **Host → View pushes:** `ui/notifications/tool-input-partial` (optional), `ui/notifications/tool-input` (required before result), `ui/notifications/tool-result` (carries `content`, `structuredContent`, `_meta`), `ui/notifications/tool-cancelled`, `ui/notifications/host-context-changed`, and `ui/resource-teardown` (request awaiting View ACK before unmount).
   - **View → Host calls:**
     - `tools/call`: invokes a tool on the same MCP server (requires `hostCapabilities.serverTools` and tool `"app"` visibility; host MAY enforce approval).
     - `resources/read`: reads a resource on the same server.
     - `ui/update-model-context`: pushes structured/text context for future model turns (overwrites previous update; host may defer until next user message).
     - `ui/message`: sends a user-role chat message to trigger an agent follow-up (note: VS Code only fills the input box without auto-sending!).
     - `ui/request-display-mode`: requests `inline` / `fullscreen` / `pip` (check `hostContext.availableDisplayModes` first; handle fallback mode).
     - `ui/notifications/size-changed`: reports `{width, height}` via `ResizeObserver` for flexible-height inline cards.
     - `ui/open-link`: opens an external URL (not needed for local calibration).
5. **Decoupled Data vs. Render Pattern (`OPENAI` `chatgpt-ui`):**
   - OpenAI recommends separating **data tools** (no `_meta.ui.resourceUri`) from a **render tool** (`_meta.ui.resourceUri`) so hosts do not remount the iframe on every data step, and letting the rendered card invoke data tools directly for local interactive iterations (rating samples, revising previews, clicking explicit Save).

### 3.2 MCP Form Elicitation Constraints (`ELICIT-SPEC`, `CLAUDE`, `OPENAI`)

Per `ELICIT-SPEC` (`2026-07-28`), form mode (`mode: "form"`) is intentionally restricted to **flat JSON Schema objects**:

- **Allowed property types:** `string` (optional `minLength`/`maxLength`, `format` in `email`/`uri`/`date`/`date-time`), `number`/`integer` (`minimum`/`maximum`), `boolean`, single-select enum (`enum` or `oneOf` with `const`/`title`), multi-select enum (`type: "array"` + `items` enum/`anyOf`, `minItems`/`maxItems`).
- **Disallowed:** nested objects, arrays of arbitrary objects/strings/numbers, secrets/credentials (spec MUST NOT).
- **Outcomes:** `action` is `"accept"` (with `content`), `"decline"`, or `"cancel"`.
- **Cross-host lowest-common-denominator constraints (verified bugs & documented limits):**
  1. **Do NOT use multi-select array enums (`type: "array"`):** Codex TUI drops multi-select fields and collapses the **entire form** into an empty approval prompt (`OPENAI` `#64806`, open Dec 2026); Claude Mobile cloud sessions also fail on multi-select/date fields (`CLAUDE` elicitation docs).
  2. **Do NOT mark `boolean` properties `required`:** Claude explicitly warns *"Don't put a boolean field in `required`, because Claude doesn't treat it the same way everywhere"* (`CLAUDE` elicitation docs). Treat missing boolean as `false`.
  3. **Keep `message` readable as a single plain-text paragraph (≤ 4,000 chars):** Claude renders `message` as one paragraph (`CLAUDE` elicitation docs), and Codex Desktop collapses `\n` into spaces (`OPENAI` `#35906`).
  4. **Stay well inside Claude's chat caps:** ≤ 64 fields/form, ≤ 9 rounds/tool call, ≤ 4 requests/result, ≤ 10 requests/tool call, ≤ 32 KiB per `input_required` result including `requestState`, and expect timeouts as short as 60–90 seconds while keeping `requestState` valid ≥ 4 minutes (`CLAUDE` elicitation docs).
  5. **Always check `supportsFormElicitation(req)` on EVERY call** and degrade gracefully when absent, declined, or canceled — capabilities vary turn-by-turn and headless/Autopilot/Pi sessions omit elicitation.

### 3.3 `plugin.json` UI Hooks (`OPENAI` `plugins`, `REPO` `plugin.json`)

Inspection of `developers.openai.com/plugins/build/plugins` and this repo's `plugin.json` confirms:

- **`plugin.json` has NO interactive UI card or form-widget hooks.** OpenAI's packaging docs state explicitly: *"UI and authentication remain part of the MCP server integration you built in the preceding steps; the plugin manifest connects that integration to the rest of the package."*
- What `plugin.json` (`extensions.com.openai`) **does** provide for onboarding:
  - `onboardingSkill` (already wired in this repo to `"./skills/setup/SKILL.md"`): invoked when the user runs setup after installing the plugin.
  - `interface` (`displayName`, `shortDescription`, `longDescription`, `logo`, `composerIcon`, `defaultPrompt[]`): marketplace and composer presentation only.
  - `requires_local_executor: true`: marks the plugin **Desktop only** (cannot run in cloud-only web threads).
  - `hooks` (`hooks/hooks.json`, e.g., `SessionStart`): manually installed Codex desktop plugins only, **ineligible for the public OpenAI Plugin Directory**, and skipped until explicitly trusted by the user.

---

## 4. Target Desktop MCP Host Support Matrix

Priority targets (surfaces this repo already distributes to) are listed first, followed by broader portability candidates. Status distinguishes **verified first-party docs/source**, **observed local machine evidence**, and **unverified gaps**.

| Host (Platform / Local Version Observed) | MCP Apps (`io.modelcontextprotocol/ui`) | MCP Form Elicitation (`elicitation/create`) | Native Ask Tool | Verified Caveats & Distribution Rules |
| --- | --- | --- | --- | --- |
| **Claude Desktop — Chat & MCPB Extensions** *(macOS `27.2` arm64; `/Applications/Claude.app 19.39161.4`)* | **Supported for local stdio & MCPB** (first-party docs: `claude_desktop_config.json` stdio examples + `managed-mcp-servers` confirms user-added local servers & extensions render inline widgets on `*.claudemcpcontent.com` and **CAN call their own server's tools**). | **GA for remote connectors (`2026-11-24`); UNVERIFIED for local stdio / MCPB in Desktop Chat** (Anthropic elicitation docs explicitly scope chat elicitation to remote servers and `2026-07-28`). | None in Desktop Chat (conversational turns only). | Remote-only MCP Apps features (side panel, fullscreen, Artifacts entry points, app tools, embedded sites) do **not** apply to local stdio. Directory listings for `.mcpb` are deprecated (users install `.mcpb` directly). `disableNonessentialServices: true` disables widgets. **Live macOS verification required.** |
| **Claude Desktop — Code Tab & Claude Code CLI** *(same `Claude.app 19.39161.4`; VS Code ext `2.1.346+`)* | **Partial (`19.9903.0+`):** Local servers added via `Settings > Developer` or MCPB CAN call tools; servers added directly by Claude Code render in a local frame where **the widget CANNOT call tools** (`managed-mcp-servers`). Terminal CLI has no iframe renderer. | **Supported (GA)** in interactive terminal & Desktop Code tab local sessions for servers added directly to Claude Code (`2026-07-28`). Not in `claude -p` or Cowork. | **`AskUserQuestion`** (1–4 questions, options, `multiSelect`, previews). | Widget `serverTools` capability MUST be feature-detected (`hostCapabilities.serverTools`) because Code-tab widgets from Claude Code servers cannot call `tools/call`. |
| **ChatGPT Desktop & Codex Desktop / CLI** *(macOS `27.2` arm64; `/Applications/ChatGPT.app 26.1218.42203`, `codex-cli 0.179.0`)* | **Remote HTTPS ChatGPT connectors: Supported** (first-party docs: `_meta.ui.resourceUri`, `ui/*` bridge, inline/carousel/fullscreen/PiP). **Local stdio in Codex / ChatGPT Desktop: Provisional / Feature-Gated** — `#28912` closed 2026-08-05 claiming end-to-end support & `#21019` noted `26.616.51431+` worked, **BUT** `codex-cli 0.179.0` `codex features list` still shows `enable_mcp_apps = under development (false)` and `mcp_2026_07_28 = under development (false)`. | **Supported (`tool_call_mcp_elicitation = stable / true` in `codex-cli 0.179.0`)**, supporting strings, booleans, single-select enums, and numbers (since `#64023`, Nov 2026). **Multi-select arrays broken** (`#64806` open: drops whole form!). Desktop collapses `\n` in `message` (`#35906`). | **`request_user_input`** (single-choice only, 2–3 mutually exclusive options + note; omitted in `codex exec`). | Public OpenAI Plugin Directory desktop-only (local stdio) MCP submissions require partner allowlisting (`developers.openai.com/plugins/deploy/desktop-only`); local marketplaces work without allowlisting. **Live macOS verification on `ChatGPT.app 26.1218.42203` required.** |
| **Oh My Pi (`omp`)** *(macOS `27.2` arm64; `omp/19.2.1`)* | **Not supported** (terminal TUI / RPC / ACP agent; no `io.modelcontextprotocol/ui` iframe renderer). | **Supported (`2026-07-28` form mode)** via interactive TUI form (strings, numbers, booleans, choices); URL mode unsupported; omitted in `-p` / headless mode (`OMP` `mcp-authoring.mdx`; PR `#23331` adds `2025-06-18` fallback). | **`ask`** (interactive TUI/RPC multi-question single/multi-select + Other free-text). | Speaks `2026-07-28` stateless mode (shares one server process across sessions and stops when idle) — reinforces zero hidden per-connection state. |
| **Pi (`pi`)** *(macOS `27.2` arm64; `pi 1.7.0`)* | **Not supported** (terminal TUI / RPC agent; no `io.modelcontextprotocol/ui` iframe renderer). | **Not supported** (`docs.pi.dev/latest/mcp`: explicitly states Pi does not support elicitation and fails tool calls that ask for it; open feature request `earendil-works/pi#10274`). | No built-in MCP ask; extensions can use `ctx.ui` in TUI/RPC; MCP/skill workflows use structured conversation. | Starts with `initialize` unless `"protocol": "2026-07-28"` is configured; gating elicitation strictly on `supportsFormElicitation(req)` guarantees zero breakage on Pi. |
| **VS Code / GitHub Copilot** *(broader portability; macOS `27.2` arm64; `Visual Studio Code.app 1.151.1`)* | **Supported (Experimental, since `1.109` Jan 2026).** `inline` display mode only (no `fullscreen`/`pip`); `ui/message` fills chat input box without auto-sending; `ui/update-model-context` appears as attachments; `clipboardWrite` supported; camera/mic/geo unsupported. | **Supported** (form mode since `1.102`, `2025-11-25` + URL mode since `1.107`). Active turns only (canceled in Autopilot, declined outside active turn). | Copilot chat input / elicitation dialogs. | First-party docs advise always returning a useful text result alongside MCP Apps and using `resources/read` only for MCP Apps (no resource browser in Copilot sessions). **Live macOS verification recommended.** |
| **Cursor (docs now redirect to Grok Build)** *(broader portability; not installed locally)* | **Supported (since Cursor `2.6`, Mar 2026)**, progressive enhancement. **Verified quirk:** Cursor `3.1.17` stripped `_meta` from `ui/notifications/tool-result` (`#158703`), and `3.9.16` had a `resources/read` mount regression (`#165222`). | **Supported** (listed in protocol table on `cursor.com/docs/mcp`; exact schema/field limits undocumented). | Plan-mode / agent question prompts. | Never put required card data solely in `CallToolResult._meta`; always put card state in `structuredContent` + text `content`. |

---

## 5. Exact Fallback & Progressive Enhancement Design

Because no single interactive UI primitive works on every target host, calibration MUST treat interactive UI as progressive enhancement over one shared server state/proposal engine:

```mermaid
flowchart TD
    A[User starts onboarding / Calibration Session] --> B{Host advertises io.modelcontextprotocol/ui<br/>with text/html;profile=mcp-app?}
    B -- Yes --> C[Tier 1: Render offline single-file MCP App card<br/>ui:// resource + structuredContent + text content]
    C --> C1{hostCapabilities.serverTools available?}
    C1 -- Yes --> C2[In-card rating, live preview, explicit Save via app-callable tools]
    C1 -- No (e.g. Claude Code tab local frame) --> C3[Card displays ratings/preview; hands off via ui/update-model-context / ui/message or chat turn]
    B -- No --> D{Request declares form elicitation?<br/>supportsFormElicitation}
    D -- Yes --> E[Tier 2: Bounded flat-schema form elicitation<br/>no multi-select arrays, no required booleans, single-paragraph message]
    E -- decline / cancel / timeout --> G
    D -- No --> F{Agent has host-native ask tool?<br/>AskUserQuestion / request_user_input / omp ask}
    F -- Yes --> F1[Tier 3: Skill drives native ask tool<br/>single-choice compatible for Codex]
    F -- No --> G[Tier 4: Structured conversation fallback<br/>same ratings, Target Value preview, explicit save approval]
```

**Non-negotiable wire rules for Tickets 05 & 06:**

1. **Same data contract on every tier:** Every calibration tool returns both `structuredContent` (canonical machine payload for the card and agent) and readable `content` text (for text-only hosts and fallback turns). Never rely on `CallToolResult._meta` for card state (Cursor bug `#158703`).
2. **Zero-network, embedded HTML5 card:** Embed the HTML/CSS/JS card in Go via `embed.FS` with **no** `_meta.ui.csp` external domains (uses restrictive default CSP, works offline, respects local-only privacy invariant and enterprise egress rules). Honor host CSS theme variables (`--color-*`, `--font-*`) with safe `light-dark(...)` defaults, stay `inline`-first (works on VS Code as well as Claude/ChatGPT/Cursor), and send `ui/notifications/size-changed` via `ResizeObserver`.
3. **Stateless-safe tool calls:** Because `2026-07-28` hosts (such as `omp`) may restart or share a stdio server across calls, avoid relying on hidden in-memory per-connection state; pass explicit Calibration Evidence / sample ratings into preview and save calls (consistent with `docs/research/mcp-tool-design-guidance.md` Rule 32 and `update_target_values`).
4. **Explicit preview-before-save invariant across all tiers:** Whether the user clicks **Save to User Preferences** inside an MCP App card, confirms via form elicitation, answers a native ask prompt, or approves in chat, the preview MUST display the destination (`User Preferences`), proposed Target Value changes, and any winning `Project Config` overrides before calling the write path (`update_target_values` with `scope: "user"`).
5. **Respect `supportsFormElicitation(req)` and lowest-common-denominator form schemas:** Never send `InputRequests` unless `supportsFormElicitation(req)` is true (prevents breaking Pi and headless modes). Keep schemas flat with strings, numbers, single-select enums, and optional booleans only (never `type: "array"` multi-select, never `required` booleans, single-paragraph `message`).

---

## 6. Unverified Points (Require Real-Host Verification Before Compatibility Claims)

This was an AFK research ticket; **no desktop GUI apps were launched or mutated.** The following points remain unverified until recorded with exact host, version, platform, and observed behavior in the real-host verification matrix:

| Unverified Point | Installed Local Host to Test | What Must Be Observed |
| --- | --- | --- |
| **Claude Desktop local stdio & MCPB MCP App card rendering + in-card `tools/call`** | `/Applications/Claude.app` `19.39161.4` (macOS `27.2` arm64) | Does a `go-sdk v1.9.1` local stdio server declaring `io.modelcontextprotocol/ui` and `ui://...` render inline in Desktop Chat and MCPB, receive `ui/notifications/tool-result` `structuredContent`, and complete an in-card `tools/call`? |
| **Claude Desktop local stdio / MCPB form elicitation in Desktop Chat** | `/Applications/Claude.app` `19.39161.4` (macOS `27.2` arm64) | Does Desktop Chat advertise `elicitation.form` to a local stdio / MCPB server on `2026-07-28` or `2025-11-25`, or is chat elicitation restricted to remote connectors? |
| **ChatGPT Desktop / Codex Desktop local stdio MCP App rendering** | `/Applications/ChatGPT.app` `26.1218.42203` + `codex-cli 0.179.0` (macOS `27.2` arm64) | Does ChatGPT Desktop render an inline `ui://` MCP App from a local stdio server by default, or only when `enable_mcp_apps = true`? Which protocol revision (`2025-11-25` vs `2026-07-28`) does it negotiate by default? |
| **VS Code Copilot local stdio MCP App & form elicitation** | `/Applications/Visual Studio Code.app` `1.151.1` (macOS `27.2` arm64) | Does a local stdio server render an inline `ui://` card in Copilot Chat, proxy in-card `tools/call`, and render form elicitation cleanly? |
| **Cursor / Grok Build current release (`3.9.16+`)** | Not installed on this workstation | Verify whether `resources/read` mount regression (`#165222`) and `_meta` stripping (`#158703`) remain present on current macOS/Windows builds. |
| **Windows x64 desktop host parity** | macOS workstation only | Confirm iframe CSP, sandbox rendering, and form elicitation on Windows x64 builds of Claude Desktop, ChatGPT/Codex Desktop, and VS Code. |
