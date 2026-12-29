# Visual UI on MCP Hosts: Where a Tuning Page Can Render

**Reader Takeaway:** No single mechanism reaches every **MCP Host**. A local web page reaches the most hosts, because it needs only a browser. MCP Apps gives the best experience, but only four of our hosts document it. Pi and Oh My Pi support neither MCP Apps nor elicitation. Artifacts work in Claude only, and the values return by copy and paste.

**Research Question:** Which MCP Hosts can render an interactive page with sliders and live samples, as of 2026-12-29? How do the chosen values travel back to the agent or to `update_target_values`?

**Bottom Line:**

- **A local page has the widest reach.** Every host that starts our stdio server on the user's machine can use it.
- **MCP Apps is stable but uneven.** Claude chat, VS Code Copilot, and Cursor document it. Codex documents it for plugins. Claude Code in the terminal, Pi, and Oh My Pi do not render it.
- **MCP Apps has the cleanest return path.** The page calls `update_target_values` itself through the host.
- **Artifacts need a paid Claude plan.** The page cannot call a local MCP server. Samples MUST be embedded when the page is built.
- **Form elicitation is not visual.** It gives 15 number fields with no samples. Claude chat withdraws a form after about 90 seconds.
- **Two hosts need the local page.** Pi and Oh My Pi fail any tool call that asks for input.

Sources were fetched on 2026-12-29.

---

## 1. Support Matrix

Status words: `yes` means first-party docs confirm it. `no` means first-party docs rule it out. `unverified` means no primary source answered.

| Host | MCP Apps | Artifact page | Form elicitation | URL elicitation | Local web page |
| --- | --- | --- | --- | --- | --- |
| Claude chat, web and mobile | yes | yes | yes | yes | no: cannot start a stdio server |
| Claude Desktop chat, local server or **MCPB Bundle** | yes for local stdio servers | yes | unverified | unverified | yes |
| Claude Code, terminal | no | yes | yes | yes | yes |
| Claude Code, desktop Code tab | unverified | yes | yes | yes | yes, with a Browser pane |
| Claude Code on the web | unverified | yes | yes | yes | no: the server runs in the cloud |
| Codex CLI | unverified | no such feature | unverified | unverified | yes |
| Codex desktop app | partial | no such feature | unverified | unverified | yes |
| Pi | no | no such feature | no | no | yes |
| Oh My Pi | no | no such feature | no | no | yes |
| VS Code with GitHub Copilot | yes, Experimental | no such feature | yes | yes | yes |
| Cursor | yes | no such feature | yes | unverified | yes |

Evidence for each cell is in section 3. The Claude chat row covers remote connectors only. Our stdio server cannot connect there. The "local web page" column is our inference. It follows from one fact: these hosts launch the server as a local process.

---

## 2. Mechanisms

### 2.1 MCP Apps (SEP-1865)

| Topic | Fact | Source |
| --- | --- | --- |
| SEP status | Final, Extensions Track, created 2025-11-21. | [SEP-1865](https://modelcontextprotocol.io/seps/1865-mcp-apps-interactive-user-interfaces-for-mcp.md) |
| Spec status | "Stable (2026-01-26)". A draft is in development. | [ext-apps spec](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx), [ext-apps README](https://github.com/modelcontextprotocol/ext-apps/blob/main/README.md) |
| Identifier | `io.modelcontextprotocol/ui`. Both sides opt in. | [Extension matrix](https://modelcontextprotocol.io/extensions/client-matrix.md) |
| Shape | A tool names a `ui://` resource in `_meta.ui.resourceUri`. The host renders its HTML in a sandboxed iframe. | [MCP Apps overview](https://modelcontextprotocol.io/extensions/apps/overview.md) |
| Media type | `text/html;profile=mcp-app`. | [SEP-1865](https://modelcontextprotocol.io/seps/1865-mcp-apps-interactive-user-interfaces-for-mcp.md) |
| Transport | JSON-RPC over `postMessage`. It works with a stdio server. Claude Desktop runs the stdio examples. | [Claude MCP Apps guide](https://claude.com/docs/connectors/building/mcp-apps/getting-started.md) |
| Network | The default policy is `connect-src 'none'`. The page reaches data only through the host. | [ext-apps spec](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx) |
| Fallback | A host without support treats the tool as a plain tool. Servers SHOULD return useful text. | Same |

**How values travel back.** The page has three routes, all through the host ([ext-apps spec](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx)).

| Route | Effect | Limits |
| --- | --- | --- |
| `tools/call` | The page calls a server tool, such as `update_target_values`. | The host MAY block the call or ask the user first. |
| `ui/message` | The page sends a chat message for the agent to act on. | Claude asks the user to allow it. VS Code only fills the input box. |
| `ui/update-model-context` | The page stores context for the next turn. | Each update replaces the last. |

A tool marked `visibility: ["app"]` is hidden from the model. Only the page can call it. This suits a "render samples for these values" tool.

**The official matrix lags.** Its MCP Apps column is blank for Claude, VS Code, and Cursor. Their own docs confirm support. Trust first-party docs first.

### 2.2 Claude artifacts

| Topic | Fact | Source |
| --- | --- | --- |
| What it is | A web page that Claude publishes to a private claude.ai URL. | [Claude Code artifacts](https://code.claude.com/docs/en/artifacts) |
| Sliders | A documented pattern: "sliders, toggles, or input fields". | Same, "Tune with interactive controls" |
| Return path in Claude Code | A "Copy as prompt" button. The user pastes the text into the session. | Same, "Bring the result back to your session" |
| Second return path | A comment sent to Claude reaches the session. Needs v2.1.228 or later. | Same, "Let Claude reply to comments on its own" |
| Local MCP servers | "The published page can't call them." They can supply data only at build time. | Same |
| Connectors | A page can call claude.ai connectors with the viewer's account. | Same |
| Network | The policy blocks `fetch`, XHR, and WebSocket calls. A page cannot reach `localhost`. | Same, "Page constraints" |
| Requirements | A paid plan and a claude.ai sign-in. Not available with an API key or on Bedrock. | Same, "Availability" |
| Surfaces | CLI, VS Code extension, desktop app, and cloud sessions. | Same |
| Claude chat | An artifact can call Claude and connectors, and keep stored data, on paid plans. | [Artifacts help article](https://support.claude.com/en/articles/17153992-what-are-artifacts-and-how-do-i-use-them.md) |

**Consequence for tuning.** The page cannot ask our server to measure new text. The agent MUST measure a set of samples first and embed them. The sliders then pick among fixed samples. The agent calls `update_target_values` after the user pastes the result.

**Unverified.** No source says whether a Claude chat artifact can call a local desktop extension. The help article does not describe a general "send data to the chat" API. It mentions only a beta for requests made inside an artifact.

### 2.3 MCP elicitation

The current revision is 2026-07-28. A server asks by returning an `InputRequiredResult`. The host retries the call with the answer ([elicitation spec](https://modelcontextprotocol.io/specification/2026-07-28/client/elicitation.md)).

| Mode | What the host shows | Return path |
| --- | --- | --- |
| Form | A flat form of strings, numbers, booleans, and enums. Numbers take `minimum`, `maximum`, and `default`. | `content` holds the values. The tool call that asked receives them. |
| URL | A consent prompt, then the URL opens in a browser. | `accept` means consent only. The server learns the outcome out of band. |

**Fit for tuning.**

- A form can hold 15 number fields. Claude allows 64 fields ([Claude elicitation guide](https://claude.com/docs/connectors/building/elicitation.md)).
- A form shows no samples. The spec forbids nested objects. No host promises a slider.
- Time is short. Claude chat plans for 90 seconds. Claude Code on the web plans for 60 seconds (same guide).
- A form does not meet the "visual required" decision. It is a last-step confirmation at best.

**URL mode as a launcher.** URL mode could open a local page. Three rules get in the way.

- Servers "SHOULD use HTTPS URLs for non-development environments" (spec).
- Servers MUST NOT send a URL that is "pre-authenticated to access a protected resource" (spec). A session token in the URL conflicts with this rule.
- Claude chat requires `https` for a link (Claude guide).

### 2.4 Local web page on localhost

The CLI or the **MCP Server** serves a page on `127.0.0.1`. The user opens it in a browser. No host feature is needed beyond showing a link.

**How values travel back.** The page posts to the local listener. Two designs follow.

| Design | Flow | Trade-off |
| --- | --- | --- |
| CLI command | The agent runs a command in its shell. The command serves the page, waits, and writes preferences. | Simple. Needs a host with a shell. Claude Desktop chat has none. |
| Server listener | A tool starts the listener and returns the link. A later tool call reads the result. The agent then calls `update_target_values`. | Works without a shell. Adds a listener to a long-lived server. |

**The stdout rule.** The stdio spec says the server "MUST NOT write anything to its `stdout` that is not a valid MCP message" ([stdio transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio.md)). A listener uses its own socket, so it is compatible. Three details need care:

- The HTTP error log MUST NOT reach stdout or stderr from `internal/mcpserver/`.
- A browser launcher child process MUST NOT inherit stdout.
- The link SHOULD travel in a tool result, never in a print statement.

**Security concerns.**

| Risk | Source says | Mitigation to specify |
| --- | --- | --- |
| A website calls the listener | "Binding to 127.0.0.1 is not an authentication boundary." A local port is reachable "through your browser, by websites". | Require an unguessable per-session token on every request. |
| DNS rebinding | Servers "MUST validate the `Origin` header". | Check `Origin` and `Host`. Reject anything else with 403. |
| Exposure on the network | Servers "SHOULD bind only to localhost (127.0.0.1)". | Bind to loopback on a random port. Never bind `0.0.0.0`. |
| Other local users | Loopback is shared by every account on the machine. | The token covers this. Keep the listener short-lived. |
| Bad values | Not covered by the sources. | Validate with the existing strict schema. Write only **User Preferences**. |

Sources: [Local Server Security](https://modelcontextprotocol.io/docs/2026-07-28/tutorials/security/local-server-security.md), [Streamable HTTP security](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http.md).

**Limits.** In a cloud or SSH session, `localhost` is the remote machine. The user's browser cannot reach it without a port forward.

---

## 3. Per-Host Evidence

### 3.1 Claude chat and Claude Desktop

- **MCP Apps.** Interactive connectors are available "on Claude, Cowork, Claude Desktop, and Claude for iOS/Android" ([help article](https://support.claude.com/en/articles/13454812-use-interactive-connectors-in-claude)).
- **Local stdio servers.** The guide connects stdio example servers through `claude_desktop_config.json`. The app then "renders inline in the conversation" ([guide](https://claude.com/docs/connectors/building/mcp-apps/getting-started.md)).
- **Remote-only extras.** App tools, entry points, and embedded websites need a remote server (same guide). `ui.domain` is not available to a local stdio server ([troubleshooting](https://claude.com/docs/connectors/building/mcp-apps/troubleshooting.md)).
- **Messages.** `app.sendMessage` works after the user agrees. The cap is 8,000 characters ([send messages](https://claude.com/docs/connectors/building/mcp-apps/send-messages.md)).
- **Elicitation.** The guide covers remote servers only. It lists chat on web, desktop, and mobile ([guide](https://claude.com/docs/connectors/building/elicitation.md)).
- **Unverified.** An MCPB Bundle is a local stdio server ([MCPB docs](https://claude.com/docs/connectors/building/mcpb.md)). No page states that MCP Apps render from a bundle. No page states that Desktop chat shows elicitation from a local server.

### 3.2 Claude Code

- **MCP Apps.** The docs call `ui://` resources "pages for a host application to render rather than content for Claude to read". They are hidden from resource lists ([MCP docs](https://code.claude.com/docs/en/mcp)). No page says any Claude Code surface renders them.
- **Elicitation.** The terminal shows form and URL dialogs. Stdio servers get both modes on v2.1.287 or later (same page).
- **Other surfaces.** Forms and links also show in the desktop Code tab, the VS Code extension, and cloud sessions ([Claude elicitation guide](https://claude.com/docs/connectors/building/elicitation.md)).
- **Artifacts.** See section 2.2.
- **Local page.** The desktop app has a Browser pane that opens a running dev server ([desktop quickstart](https://code.claude.com/docs/en/desktop-quickstart)).

### 3.3 Codex

- **Documented features.** STDIO, Streamable HTTP, auth, and server instructions. The page lists neither elicitation nor MCP Apps ([Codex MCP docs](https://learn.chatgpt.com/docs/extend/mcp)).
- **MCP Apps.** The plugin docs describe UI served as `text/html;profile=mcp-app` for ChatGPT and Codex. They mention widget origins for servers "configured directly in Codex Desktop" ([Add UI to your MCP server](https://developers.openai.com/plugins/build/chatgpt-ui)).
- **Changelog.** Codex CLI 0.180.0 (2026-12-23) lists "Route MCP widget resource reads to the account that opened the widget" ([changelog](https://learn.chatgpt.com/docs/changelog)).
- **Unverified.** No primary source says the CLI renders widgets. No primary source says a local stdio server gets widgets by default. Secondary notes report an `enable_mcp_apps` flag that was off in 0.174.0.
- **Elicitation.** Secondary notes report form mode since 0.119.0 and URL mode since 0.144.0. We found no first-party page. Our own consent flow already treats "host shows forms" as optional.

### 3.4 Pi and Oh My Pi

- **Pi.** It "fails tool calls that ask for other input (elicitation or sampling), which pi does not support". App resources are "omitted because Pi does not render them" ([Pi MCP docs](https://docs.earendil.com/pi/latest/mcp.md)).
- **Oh My Pi.** Requests declare only `{ roots: {} }`. Any other ask "fails the call, since no other capability is declared" ([Oh My Pi transport docs](https://raw.githubusercontent.com/can1357/oh-my-pi/main/docs/mcp-protocol-transports.md)).
- **Unverified.** The Oh My Pi page does not mention MCP Apps at all. We read "no" from the missing capability.
- **Third-party adapters.** `pi-mcp-adapter` claims forms and interactive UI. It replaces the built-in client. We did not test it.

### 3.5 VS Code with GitHub Copilot

- **MCP Apps.** "This integration is Experimental." Display is inline only. A message from the page fills the chat input and is not sent ([VS Code MCP guide](https://code.visualstudio.com/api/extension-guides/ai/mcp)).
- **Elicitation.** "Copilot supports form and URL elicitation during an active turn" (same page).
- **Since.** MCP Apps arrived in 1.109 ([release notes](https://code.visualstudio.com/updates/v1_109)). We read this from a search summary, not the page itself.
- **Unverified.** The guide does not say whether a page may call server tools.

### 3.6 Cursor

- **Redirect.** `cursor.com/docs/context/mcp` redirects to [docs.grok.com](https://docs.grok.com/build/agents-window/mcp). The page calls the product "Grok Build".
- **Support table.** Elicitation and "Apps (extension)" are both `Supported`. Stdio servers are supported.
- **Unverified.** The page names no elicitation modes. It gives no detail on tool calls from a page.

---

## 4. Trade-Offs

| Mechanism | Hosts reached | Live samples | Return path | Main cost |
| --- | --- | --- | --- | --- |
| Local web page | 9 of 11 rows | Yes, measured by our own binary | Direct to our process | A listener to secure. A browser switch. |
| MCP Apps | 4 documented, 3 unverified | Yes, through `tools/call` | Page calls `update_target_values` | Three key hosts lack it. New extension surface in the server. |
| Artifact | Claude only, paid plans | Only pre-measured samples | Copy and paste, then the agent calls the tool | No call to a local server. Needs a claude.ai sign-in. |
| Form elicitation | 6 rows confirmed | No | Tool call receives values | Not visual. Short time limits. |
| URL elicitation | 5 rows confirmed | Opens the local page | Out of band | HTTPS and token rules. Only a launcher. |

**A layered design fits the evidence.**

1. Build one HTML page with sliders and samples.
2. Serve it on localhost for every host. This is the baseline.
3. Serve the same HTML as a `ui://` resource where the host negotiates MCP Apps.
4. Treat an artifact as an agent-built variant for Claude users, with embedded samples.

The page needs one data contract for all three routes: values in, samples out, and final values to `update_target_values`.

---

## 5. What We Could Not Verify

- Whether Claude Desktop renders MCP Apps from an **MCPB Bundle**. Stdio config servers are confirmed. Bundles are inferred.
- Whether Claude Desktop chat shows elicitation from a local server.
- Whether any Claude Code surface renders MCP Apps. The docs imply the terminal does not.
- Whether Codex renders MCP Apps for a user-configured stdio server, and on which surfaces.
- Codex elicitation versions. Only secondary sources state them.
- Cursor elicitation modes and page-to-tool calls.
- Whether the MCP Go SDK ships MCP Apps helpers. The matrix row is blank.
- Real behavior on any host. This report reads docs. Nothing was run.
