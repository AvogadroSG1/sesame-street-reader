# 05: measure_sections: inspect whole Sections by position

- Type: feature
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [04](04-section-index-paging-and-result-size-limits.md)
- Decisions: [07](../../wayfinder/mcp-server/issues/07-workflow-tool-list.md#answer), [18](../../wayfinder/mcp-server/issues/18-result-size-limits.md#answer)

## What to build

An editor opens the densest Sections and sees their Prose Blocks. Sentence text stays off unless requested.

- Register `measure_sections` with its approved text.
- Preserve repeated selectors and their order.
- Fit the longest whole prefix and list the rest in `omitted_positions` with the summary `showing N of M Sections`.
- For an ambiguous heading, list the matching positions if they fit, otherwise point to the index.

## Acceptance

- **Given** a measured Document with repeated headings.
- **When** a host calls measure_sections with ordered selectors.
- **Then** it receives whole Sections with line numbers and Prose Block metrics, the longest whole prefix that fits, every omitted position.
- **And** a tool error for an ambiguous heading.

- [x] Section and Prose Block values equal CLI JSON for the same input.
- [x] `include_text` defaults off and adds Sentence text when set.
- [x] Partial results name every omitted position and the summary line.
- [x] Ambiguous and unknown selectors return bounded tool errors.

## Progress

- 2026-12-20: Done. `features/32_mcp_measure_sections.feature` compares Sections and Prose Blocks with `cogload --json`. A hand replay confirmed selector order, the text default and the selector errors. Pull request: [#33](https://github.com/AvogadroSG1/sesame-street-reader/pull/33).
- Each Section still carries its own unavailable reasons, as the CLI does. The single setup summary at the top belongs to Work Item 09.
