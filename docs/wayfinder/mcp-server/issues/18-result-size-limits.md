# Result size limits for measurement and configuration tools

- Type: grilling
- Status: open
- Blocked by: 07, 13
- Beads: none

## Question

What byte limit applies to each of the [five capped tools](07-workflow-tool-list.md)? Which serialized bytes count towards it?

Define the result when one whole Section exceeds the budget. Cover an oversized Section index, omission list or configuration result too. Specify how a caller can recover.

Give [verification](13-verification.md) expected results just below, at and above each limit. Keep [`read_workflow`](09-fallback-without-skills-extension.md) outside these caps.
