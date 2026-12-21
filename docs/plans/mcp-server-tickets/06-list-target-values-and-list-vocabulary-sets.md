# 06: list_target_values and list_vocabulary_sets

- Type: feature
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [03](03-folder-grants-and-inline-text-for-measurement.md)
- Decisions: [07](../../wayfinder/mcp-server/issues/07-workflow-tool-list.md#answer), [14](../../wayfinder/mcp-server/issues/14-file-access-boundary.md#answer)

## What to build

A writer checks the destination before drafting. A maintainer sees which file won each setting.

Register both read-only tools with their approved text. `list_target_values` takes a file or directory `path`. `list_vocabulary_sets` takes an explicit `directory`.

## Acceptance

- **Given** a destination file or directory inside a grant.
- **When** a host calls list_target_values and list_vocabulary_sets.
- **Then** it receives the effective Target Values with each winning source and the active Vocabulary Sets, equal to the CLI lists, with boundary_notices for any shortened search.

- [x] Values and sources equal the matching CLI JSON.
- [x] Narrow grants report where discovery stopped.
- [x] Inputs outside the grants are rejected.
- [x] Both results respect the byte limits.

## Progress

- 2026-12-20: Done. `features/33_mcp_list_settings.feature` compares both tools with the CLI lists. A hand replay matched `preferences list --json` and `vocabulary list --json`, and a narrow grant reported where the search stopped. Pull request: [#33](https://github.com/AvogadroSG1/sesame-street-reader/pull/33).
- The Vocabulary Set list sits under `sets`, because structured content must be an object.
