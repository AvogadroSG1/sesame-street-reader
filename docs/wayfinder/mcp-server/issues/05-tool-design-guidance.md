# Tool-design guidance in the mcp-server-dev skills

- Type: research
- Status: resolved
- Blocked by: none
- Beads: `ssr-7yr.5`

## Question

What do the build-mcp-server and build-mcpb skills prescribe for tool patterns, tool descriptions, error handling, and server instructions? Extract the rules a local stdio server must follow.

## Answer

The rules fit a few workflow tools. Full findings, with 32 quoted rules: [tool-design research](../../../research/mcp-tool-design-guidance.md).

- **Pattern.** One tool per action below about 15 actions.
- **Descriptions.** State what the tool does, what it returns, and what it does not do. Point to sibling tools.
- **No orders.** Descriptions MUST NOT give behavioural orders. Ordering hints belong in server instructions.
- **Output.** Return JSON with `outputSchema` and `structuredContent`, plus a text copy.
- **Size.** Cap unbounded output and say "showing N of M".
- **Errors.** Return `isError: true` with a recovery hint.
- **Annotations.** Set `title`, `readOnlyHint`, and `destructiveHint` on every tool. Split read tools from write tools.
- **Instructions.** In 2026-07-28 they live on the `server/discover` result.
- **Caveat.** The skills are pinned to spec 2025-11-25. They predate the stateless 2026-07-28 model.
