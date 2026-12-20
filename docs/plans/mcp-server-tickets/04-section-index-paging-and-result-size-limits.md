# 04: Section index paging and result size limits

- Type: feature
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [02](02-walking-skeleton.md)
- Decisions: [18](../../wayfinder/mcp-server/issues/18-result-size-limits.md#answer), [07](../../wayfinder/mcp-server/issues/07-workflow-tool-list.md#answer)

## What to build

A long draft returns a compact, ranked index instead of full CLI output.

- Rank the top three Sections per metric across the Document.
- Use absolute differences where a target exists, otherwise raw values.
- Show signed differences and state the rule.
- Page whole index rows from `index_start`.
- Enforce both inclusive byte limits, counting SDK fields and both copies.
- Apply the limits to pre-handler errors too.
- Fail with a bounded hint when no row fits.
- Never truncate JSON.

## Acceptance

- **Given** a Document whose full result exceeds the limits.
- **When** a host calls measure_document with and without index_start.
- **Then** each result stays within 65,536 encoded bytes and 20,480 decoded text bytes, holds only whole index rows.
- **And** returns section_count and next_index_start.

- [x] Results at, just under and just over each limit behave as specified.
- [x] Paging returns whole rows, `section_count` and `next_index_start` when needed.
- [x] Ranking follows the target rule and the result states it.
- [x] Oversized errors are bounded and remain valid JSON.

## Progress

- 2026-12-20: Done. `internal/mcpserver/limits.go` enforces both limits for capped tools. A hand walk of a 401-Section Document returned every row once across three pages, each within both limits. Pull request: [#33](https://github.com/AvogadroSG1/sesame-street-reader/pull/33).
- A Section now ranks whenever it is in a metric's top three, even at zero.
- The decisions give no literal text for the new size and paging errors, so their wording is new and open to review.
