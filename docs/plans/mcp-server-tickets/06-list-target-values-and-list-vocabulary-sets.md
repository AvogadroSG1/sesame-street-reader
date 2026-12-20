# 06: list_target_values and list_vocabulary_sets

- Beads: `ssr-5fa.6`
- Type: feature
- Status: ready-for-agent
- Blocked by: [03](03-folder-grants-and-inline-text-for-measurement.md)
- Decisions: 07, 14

## What to build

A writer checks the destination before drafting. A maintainer sees which file won each setting.

Register both read-only tools with their approved text. `list_target_values` takes a file or directory `path`. `list_vocabulary_sets` takes an explicit `directory`.

## Acceptance

- **Given** a destination file or directory inside a grant.
- **When** a host calls list_target_values and list_vocabulary_sets.
- **Then** it receives the effective Target Values with each winning source and the active Vocabulary Sets, equal to the CLI lists, with boundary_notices for any shortened search.

- [ ] Values and sources equal the matching CLI JSON.
- [ ] Narrow grants report where discovery stopped.
- [ ] Inputs outside the grants are rejected.
- [ ] Both results respect the byte limits.
