# 02: Walking skeleton: mcp serves measure_document over stdio

- Type: feature
- Status: claimed
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [01](01-prefactor.md)
- Decisions: [01](../../wayfinder/mcp-server/issues/01-go-sdk-skills-extension.md#answer), [05](../../wayfinder/mcp-server/issues/05-tool-design-guidance.md#answer), [06](../../wayfinder/mcp-server/issues/06-stdout-audit.md#answer), [07](../../wayfinder/mcp-server/issues/07-workflow-tool-list.md#answer), [12](../../wayfinder/mcp-server/issues/12-tool-descriptions-draft.md#answer)

## What to build

A host starts `sesame-street-reader mcp` and measures one Document end to end. This is the tracer bullet for every later tool.

- Serve MCP 2026-07-28 and legacy initialization through the pinned Go SDK.
- Return the same approved instructions on both paths.
- Register `measure_document` with its approved description, schema and annotations.
- Return `structuredContent` plus the same compact JSON in one text block.
- Tool errors carry `isError: true` and a recovery hint.
- Contain panics at the call boundary.
- Re-measure on every call.

This slice may return the whole Section index. Paging and byte limits land in slice 4. Access defaults to the startup directory. Grants land in slice 3.

## Acceptance

- **Given** a host that launches sesame-street-reader mcp over stdio.
- **When** it discovers tools on either discovery path and calls measure_document with a file path.
- **Then** it receives the approved instructions and a schema-valid result whose shared values equal CLI JSON, with only JSON-RPC on stdout.

- [ ] A Go BDD scenario launches the real command over stdio and covers both discovery paths.
- [ ] Discovery fixtures match the approved instructions and tool text.
- [ ] Shared values equal CLI JSON for identical input, settings and model state.
- [ ] Raw stdout holds only JSON-RPC on success, failure and a handler panic.
- [ ] Ordinary CLI output and exit codes are unchanged.

## Progress

Nothing yet. Append dated notes here.
