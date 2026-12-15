# Which MCP clients load skills today

- Type: research
- Status: resolved
- Blocked by: none
- Beads: `ssr-7yr.2`

## Question

Which hosts load skills over MCP today? Cover Claude Code, Claude Desktop, Codex, Cursor, and VS Code. State what a client without the extension sees from a server that declares it.

## Answer

Support is partial across hosts. Full findings: [client support research](../../../research/mcp-client-skills-support.md).

| Host | Loads skills over MCP |
| --- | --- |
| Claude Code | Yes, public beta since v2.1.331. |
| VS Code / GitHub Copilot | Yes, on by default since 1.147. |
| Claude chat | Yes, for connectors only. |
| Claude Desktop extensions (MCPB) | No. |
| Codex | No. Skill import was rolled back in November 2026. |
| Cursor | No documented support. |

- **Collision.** The MCPB bundle cannot deliver skills through the extension.
- **Without the extension.** A client sees `skill://` files as ordinary resources. It never calls `skills/list`.
- **Fallback channels differ.** Claude Code shows prompts and cuts server instructions at 4,096 characters. Codex reads instructions only. VS Code exposes neither prompts nor a resource browser.
- **Prior art.** Existing servers ship mirror tools that list and read skills.
