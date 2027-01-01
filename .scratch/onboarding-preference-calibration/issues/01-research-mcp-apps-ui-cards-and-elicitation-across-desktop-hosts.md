# 01: Research MCP Apps, UI cards, and elicitation across desktop hosts

- **ID**: `01`
- **Type**: `research`
- **Status**: `closed`
- **Blocked by**: None

## Question

What interactive UI card and form-elicitation protocols are supported in `github.com/modelcontextprotocol/go-sdk v1.9.1` (MCP `2026-07-28`) and on actual target desktop MCP Hosts (prioritizing desktop surfaces the repo already distributes to—Codex / ChatGPT Desktop, Claude Desktop / MCPB hosts, Pi, Oh My Pi—then broader candidates such as VS Code and Cursor for portability)? Investigate MCP Apps (`ext-apps` / interactive HTML UI card resources, sandbox CSP/messaging, host tool-call bridge), MCP form elicitation capabilities and limits, `plugin.json` UI hooks, and exact fallback behavior on hosts lacking UI cards. Record host, version, platform, and primary-source/observed evidence without fabricating compatibility claims.

## Answer

Full cited report: [01-mcp-apps-ui-cards-and-elicitation.md](../research/01-mcp-apps-ui-cards-and-elicitation.md).

### Key Verified Findings

1. **`github.com/modelcontextprotocol/go-sdk v1.9.1` (MCP `2026-07-28`) supports both MCP Apps and dual-protocol form elicitation today with zero new Go dependencies:**
   - **MCP Apps (`io.modelcontextprotocol/ui`, SEP-1865 Stable `2026-01-26`):** No dedicated Go helper package ships in `v1.9.1`, but every required primitive is native (`Tool.Meta`, `Server.AddResource`, `ResourceContents.Meta`, `CallToolResult.StructuredContent`/`Meta`, `ServerCapabilities.AddExtension`, `req.ClientCapabilities()`). Repo `boundResults` (`internal/mcpserver/limits.go`) caps only listed `tools/call` responses, leaving `resources/read` (`ui://` HTML) uncapped.
   - **Form Elicitation (SEP-2322 MRTR + legacy bridge):** Already built into `v1.9.1` and already used in `internal/mcpserver/setup.go`. Returning `CallToolResult{InputRequests, RequestState}` serves `2026-07-28` natively and automatically bridges to legacy `2025-11-25` server-initiated `elicitation/create` via `serverMultiRoundTripMiddleware`.
2. **Zero-network, embedded HTML5 MCP App cards satisfy our local-only privacy invariant:** Serving a single-file HTML/CSS/JS bundle via Go `embed.FS` at `ui://...` (`mimeType: "text/html;profile=mcp-app"`) with `_meta.ui.csp` omitted activates SEP-1865's restrictive default CSP (`default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; connect-src 'none'`), requiring no external CDN, no `connectDomains`, and no `ui.domain` for local stdio servers.
3. **`plugin.json` has NO interactive UI card hooks:** OpenAI's `extensions.com.openai` supplies onboarding/marketplace metadata (`onboardingSkill`, `interface`, `requires_local_executor`, Codex-desktop lifecycle `hooks`); interactive UI cards live strictly on the MCP server.
4. **Host Support & Critical Quirks (verified primary sources + read-only macOS `27.2` arm64 checks):**
   - **Claude Desktop (`19.39161.4` observed):** Local stdio (`claude_desktop_config.json`) & MCPB extensions support inline MCP Apps on `*.claudemcpcontent.com` with in-card `tools/call`; Claude Code-added servers in the Code tab render in a local frame (`19.9903.0+`) where **the widget cannot call tools** (feature-detect `hostCapabilities.serverTools`). Form elicitation is GA (`2026-11-24`) for remote connectors & Claude Code direct servers; local stdio / MCPB Chat elicitation is undocumented and **unverified**. Claude Code provides native `AskUserQuestion`.
   - **ChatGPT Desktop (`26.1218.42203`) & Codex (`codex-cli 0.179.0` observed):** ChatGPT remote connectors support MCP Apps; local stdio Codex Desktop rendering was reported fixed (`#28912`/`#21019`), **but** `codex-cli 0.179.0` `codex features list` still reports `enable_mcp_apps = under development (false)` and `mcp_2026_07_28 = under development (false)` (provisional until live-tested). Form elicitation is `stable (true)`, **but** open bug `#64806` drops multi-select array fields and breaks the entire form, and Desktop collapses newlines in `message` (`#35906`). Native `request_user_input` is single-choice only. Public OpenAI Plugin Directory desktop-only (local stdio) MCP submissions require partner allowlisting.
   - **Oh My Pi (`omp/19.2.1` observed):** No MCP Apps; supports `2026-07-28` form elicitation (interactive TUI only) and native `ask` tool.
   - **Pi (`pi 1.7.0` observed):** Neither MCP Apps nor MCP elicitation (official docs state Pi fails tools that request elicitation); strictly gating on `supportsFormElicitation(req)` keeps Pi safe on structured conversation.
   - **VS Code (`1.151.1` observed) & Cursor (Grok Build docs):** Both support MCP Apps (VS Code: Experimental, `inline`-only, `ui/message` fills input without auto-sending; Cursor: stripped `_meta` from `ui/notifications/tool-result` in `3.1.17` `#158703`, so cards MUST read `structuredContent` only) and form elicitation.
5. **Recommended Progressive Enhancement Stack (for Tickets 05 & 06):**
   - **Tier 1:** Offline single-file MCP App card (`ui://`, `structuredContent` + readable text `content`, feature-detect `hostCapabilities.serverTools`).
   - **Tier 2:** Bounded flat-schema form elicitation gated on `supportsFormElicitation(req)` — **no multi-select arrays** (Codex `#64806`), **no `required` booleans** (Claude caveat), single-paragraph `message` (Codex `#35906` + Claude).
   - **Tier 3:** Host-native ask tool (`AskUserQuestion`, `request_user_input`, `omp` `ask`) via the bundled skill.
   - **Tier 4:** Structured conversation fallback sharing the exact same ratings, preview, and explicit save to `User Preferences`.
6. **Real-host verification still required:** No GUI desktop apps were launched in this AFK ticket; live smoke verification on `Claude.app 19.39161.4`, `ChatGPT.app 26.1218.42203`, and `Visual Studio Code.app 1.151.1` (plus Windows x64) is required before publishing desktop UI compatibility claims.
