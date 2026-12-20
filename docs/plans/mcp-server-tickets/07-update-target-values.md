# 07: update_target_values: atomic preference edits

- Type: feature
- Status: claimed
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [06](06-list-target-values-and-list-vocabulary-sets.md)
- Decisions: [07](../../wayfinder/mcp-server/issues/07-workflow-tool-list.md#answer), [14](../../wayfinder/mcp-server/issues/14-file-access-boundary.md#answer), [18](../../wayfinder/mcp-server/issues/18-result-size-limits.md#answer)

## What to build

A user sets or removes a target override. A failed edit preserves the original file.

- Only this tool may edit preferences.
- Require disjoint `set` and `unset` collections with at least one edit.
- Validate the full change and the response size before writing.
- `project` requires one existing writable directory.
- `user` forbids a directory and works with read-only projects.
- Never redirect a failed change.

## Acceptance

- **Given** a writable project folder or the user scope.
- **When** a host calls update_target_values with disjoint set and unset edits.
- **Then** the file changes atomically and the result shows complete effective values and sources.
- **And** an invalid, oversized or denied change leaves the original file untouched.

- [ ] Set and unset work for both scopes and match what the CLI then lists.
- [ ] A read-only or missing project directory is refused with no write.
- [ ] A result that cannot fit fails before any write.
- [ ] Linked write paths and atomic replacement targets pass the boundary checks.

## Progress

Nothing yet. Append dated notes here.
