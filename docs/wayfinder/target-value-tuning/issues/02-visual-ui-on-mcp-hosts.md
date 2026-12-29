# Visual UI on MCP Hosts

- Type: research
- Status: resolved
- Blocked by: none

## Question

Which MCP Hosts can render an interactive page that an agent builds? Cover Claude, Claude Code, Codex, Pi, Oh My Pi, and VS Code. State how values from the page travel back to the agent or to a tool. Cover MCP Apps, artifacts, and a local web page.

## Answer

No single mechanism reaches every host. A local web page reaches the most. Full findings: [visual UI research](../../../research/visual-ui-on-mcp-hosts.md).

**Limit.** Every finding comes from documentation fetched on 2026-12-29. Nothing was run on a real host. The research file lists what it could not verify.

| Mechanism | Reach | How values return |
| --- | --- | --- |
| Local page on `127.0.0.1` | Every host that starts the stdio server on the user's machine. This reach is inferred. | The page posts to our own process. |
| MCP Apps (`ui://`) | Claude chat, Claude Desktop, VS Code, and Cursor. Codex is partial. | The page calls `update_target_values` through the host. |
| Claude artifact | Claude only, on a paid plan. | The user pastes values back, then the agent calls the tool. |
| Elicitation form | Several hosts. | A form result. It shows no samples, so it is not a visual answer. |

- **Pi and Oh My Pi.** The local page is their only option. Pi fails elicitation requests and omits `ui://` resources.
- **Local page costs.** It needs a secured listener and a switch to the browser. It does not work for cloud sessions or claude.ai on the web.
- **Stdout rule.** A listener uses its own socket, so the rule holds. Its error log and any browser launcher MUST stay off the process streams.
- **Artifact limit.** A published artifact cannot call a local server. Its samples must be measured first and embedded.
- **MCP Apps gaps.** Claude Code in the terminal does not appear to render it. Rendering from an MCPB Bundle is inferred.
- **Suggested shape.** One HTML page with one data contract. Serve it on localhost as the baseline. Offer it as a `ui://` resource where the host supports MCP Apps.
