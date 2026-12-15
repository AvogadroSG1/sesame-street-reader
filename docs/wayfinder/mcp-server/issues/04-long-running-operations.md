# Long-running operations in MCP 2026-07-28

- Type: research
- Status: resolved
- Blocked by: none
- Beads: `ssr-7yr.4`

## Question

What does protocol revision 2026-07-28 offer for a tool call that triggers a multi-minute, multi-GB download? Cover progress, tasks, cancellation, client timeouts, and elicitation for consent.

## Answer

Three designs are viable, and none is picked. Full findings: [long-running operations research](../../../research/mcp-long-running-operations.md).

- **Progress.** Optional. The client opts in with a `progressToken`.
- **Cancellation.** It reaches the Go handler as context cancellation.
- **Timeouts.** The spec sets no value. Claude Code allows about 28 hours with a 30-minute idle limit on stdio. Codex defaults to 60 seconds.
- **Elicitation.** The server returns `InputRequiredResult`, and the client re-calls the tool.
- **Tasks.** They moved to the extension `io.modelcontextprotocol/tasks`. Go SDK v1.9.1 does not support it.
- **Logging.** Deprecated in favour of stderr or OpenTelemetry.
- **Constraint.** A stdio server stops when its host exits. A download tied to it stops too.

| Design | Shape |
| --- | --- |
| A | A blocking call that reports progress. |
| B | A detached install with a fast return. Sidecar metrics stay `unavailable` until it finishes. |
| C | The Tasks extension, with A or B as the fallback. |

Consent by elicitation can be added to any of the three.
