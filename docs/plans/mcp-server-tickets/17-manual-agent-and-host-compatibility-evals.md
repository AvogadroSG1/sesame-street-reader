# 17: Manual agent and host compatibility evals

- Type: task
- Status: open
- Claimed by: nobody
- Blocked by: [10](10-native-skills-extension.md)
- Decisions: [13](../../wayfinder/mcp-server/issues/13-verification.md#answer) (review agent behaviour), [21](../../wayfinder/mcp-server/issues/21-skill-version-compatibility.md#answer)

## What to build

Proof that a live agent follows the served guidance. These runs stay outside CI and need a human to review the traces.

- Keep the nine CLI writer evals.
- Add the MCP cases: prefer MCP when both surfaces exist, find guidance with instructions hidden, Mermaid approval, partial results and a disabled write.
- Add matching copies and both mismatch directions.
- Check a missing tool, a renamed parameter and a missing result field.
- Check that a native host asks for approval again after the manifest changes.

## Acceptance

- **Given** matching and mismatched skill copies on a native host and a tools-only host.
- **When** the author runs the separate MCP cases.
- **Then** tool traces show one refresh, a stop of only the affected step on a persistent conflict, no bypassed denial or repeated mutation.
- **And** new approval after a manifest change.

- [x] Each case has a written prompt, setup and expected behaviour.
- [ ] Traces for every case are shared for review.
- [ ] An unaffected measurement still works during a persistent conflict.
- [ ] A reconnect after an upgrade uses the new guidance.

## Progress

The cases, setup and expected behaviour are written, with a runbook at docs/plans/mcp-server-evals.md. No case was run. The three open checkboxes need live agents on a native host and a tools-only host, and a human review of the traces.
