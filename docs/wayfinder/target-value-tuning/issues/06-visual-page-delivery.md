# Visual page delivery

- Type: grilling
- Status: resolved
- Blocked by: [02](02-visual-ui-on-mcp-hosts.md)

## Question

How does the visual page reach the user? How does it trigger an LLM rewrite round-trip and receive updated text and measured scores? How do confirmed Target Values reach User Preferences? Name the supported MCP Hosts. State what an unsupported host tells the user.

## Answer

Serve one local web page on `127.0.0.1` from the **MCP Server**. Use a wait-and-chat bridge for live rewrites. Write **User Preferences** directly on Confirm.

| Concern | V1 decision |
| --- | --- |
| Delivery surface | Local web page only (`127.0.0.1:0`). Keep one data contract so MCP Apps (`ui://`) can layer on later. |
| Listener host | Ephemeral HTTP + SSE service inside `sesame-street-reader mcp`. Reuses the warm **Sidecar** and needs no shell. |
| Browser launch | Auto-open the default browser with detached stdio. Return the `127.0.0.1` link in the tool result too. |
| Rewrite round-trip | Park the agent on a bounded wait tool (~45s). Fall back to a chat nudge when that wait expires. |
| Saving | Confirm validates and writes **User Preferences** atomically through `internal/preferences`, then retains a receipt in the **MCP Server** for the agent. |

```mermaid
sequenceDiagram
    participant B as Browser (127.0.0.1)
    participant S as MCP Server
    participant A as Host Agent
    A->>S: start_tuning_session
    S-->>A: URL + auto-open browser
    A->>S: await_tuning_action (~45s)
    alt Agent is parked
        B->>S: POST /rewrite
        S-->>A: Wake with dial targets
    else Wait expired
        B->>S: POST /rewrite (queued)
        Note over B,A: Page shows copyable chat nudge
        A->>S: await_tuning_action
        S-->>A: Return queued request
    end
    A->>S: publish_tuning_try (pass 1..3)
    S-->>B: SSE measured try + scores
    A->>S: await_tuning_action (~45s)
    B->>S: POST /confirm
    S->>S: Write User Preferences + retain receipt
    S-->>B: Saved + close listener
    alt Agent is parked
        S-->>A: Return saved receipt
    else Wait expired
        Note over B,A: User nudges chat
        A->>S: await_tuning_action
        S-->>A: Return retained receipt
    end
```

### Rewrite Bridge

- Go has no LLM. The local service serves the page and measures tries.
- The host agent runs each Rewrite from the untouched original.
- A 45-second wait stays under Codex's 60-second timeout.
- SSE shows whether the agent is listening and reports pass progress.
- The **MCP Server** measures every published try in-process with `cogload`.
- Keep the event bus clean for future `io.modelcontextprotocol/events` push.

### Security and Lifecycle

| Control | Rule |
| --- | --- |
| Bind address | Bind `127.0.0.1:0` only. |
| Session token | Require an unguessable per-session token. Never log it to stdout, stderr, or telemetry. |
| Request headers | Reject mismatched `Host` or `Origin` headers with `403`. |
| Stream isolation | Keep all HTTP and browser-launcher logs off MCP stdout. |
| Consent and scope | Confirm is the final consent step. Write **User Preferences** only, never **Project Config**, and never widen a **Folder Grant**. |
| Agent write tool | `update_target_values` stays the sole agent-driven write tool. |
| Concurrency | Run one active session per **MCP Server**. A new start notifies the old tab (`Session replaced`) and closes it. |
| Shutdown and receipt | Stop the HTTP listener on Save, Close, MCP exit, or 30 minutes idle. Retain the final receipt in the **MCP Server** process so a later chat nudge still retrieves it. |

### Host Support

| Surface | MVP target | Notes |
| --- | --- | --- |
| Claude Desktop (stdio or **MCPB Bundle**) | Supported | Local loopback listener needs no shell. |
| Claude Code (terminal and desktop Code tab) | Supported | Auto-opens browser; URL works in Browser pane. |
| Codex (CLI and desktop) | Supported | Bounded wait fits the 60s tool timeout. |
| Pi and Oh My Pi | Supported | Needs no MCP Apps or elicitation support. |
| VS Code with GitHub Copilot | Supported | Uses the same local browser page. |
| Cursor | Supported | Uses the same local browser page. |
| Claude chat (web and mobile) | Unsupported | Cannot run a local stdio **MCP Server**. |
| Claude Code on the web or cloud | Unsupported | Browser cannot reach remote `127.0.0.1`. |
| Unforwarded SSH or headless host | Unsupported | No local browser reaches the loopback port. |

These are intended support targets. Verify each host and platform before claiming support.

### Unsupported Hosts

Refuse cleanly with no text-only fallback. Explain that tuning needs a local browser reaching `127.0.0.1`.

Offer three next steps:

- Forward the local port over SSH when working remotely.
- Run tuning in a supported local **MCP Host**.
- Set known keys directly with `update_target_values` or `preferences set`.

### Architecture decision

[ADR 0008](../../../adr/0008-serve-target-value-tuning-on-loopback.md) records the decision and the alternatives.
