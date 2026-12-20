# 04: Section index paging and result size limits

- Beads: `ssr-5fa.4`
- Type: feature
- Status: ready-for-agent
- Blocked by: [02](02-walking-skeleton.md)
- Decisions: 18, 07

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

- [ ] Results at, just under and just over each limit behave as specified.
- [ ] Paging returns whole rows, `section_count` and `next_index_start` when needed.
- [ ] Ranking follows the target rule and the result states it.
- [ ] Oversized errors are bounded and remain valid JSON.
