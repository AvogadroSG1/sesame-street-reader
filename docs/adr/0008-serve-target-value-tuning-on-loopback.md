# ADR 0008: Serve Target Value tuning in a local browser

- Status: Accepted for the MVP design
- Date: 2027-01-01

## Context and Problem Statement

Readers need a visual page to compare text and choose what to save. MCP Hosts differ in their support for embedded UI. The existing local MCP Server can measure Documents, but the host agent runs the rewrite.

## Considered Options

| Option | Benefit | Cost |
| --- | --- | --- |
| Local browser page | One visual flow across local hosts. | Needs a session bridge between browser and agent. |
| MCP Apps UI | A tighter return path to the agent. | Fewer hosts support it. |
| Chat-only flow | No browser or session bridge. | Loses the visual comparison. |

## Decision Outcome

Serve the tuning page from an ephemeral loopback listener in the existing local MCP Server. Open it in the default browser and return its URL through MCP. Do not require a shell or MCP Apps.

The agent waits for a rewrite request through a bounded MCP call. The page offers a copyable chat nudge if the wait expires. The agent rewrites from the untouched Original and returns the text for local measurement. The page receives progress and results over Server-Sent Events.

Keep request authorization, Folder Grants, and MCP stream isolation in force. Only the final Confirm can authorize an atomic write to User Preferences. Retain the final receipt in the server process so the agent can pick it up after the page closes.

## Consequences

- The browser can work without a host UI extension. It must be able to reach the local listener. Hosts without that path cannot tune.
- Recovery and refinement may require a manual step in chat. The browser does not send messages to the agent.
- An embedded UI can reuse the session contract later. It is not required for the MVP.

## Links

- [Target Value tuning MVP](../plans/target-value-tuning.md)
- [Visual page delivery and session rules](../wayfinder/target-value-tuning/issues/06-visual-page-delivery.md)
- [Local MCP Server](0007-local-mcp-server.md)
- [Layered metric preferences](0005-layered-toml-metric-preferences.md)