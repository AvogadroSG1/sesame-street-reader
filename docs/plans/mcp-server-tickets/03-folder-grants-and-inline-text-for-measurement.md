# 03: Folder Grants and inline text for measurement

- Type: feature
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [02](02-walking-skeleton.md)
- Decisions: [14](../../wayfinder/mcp-server/issues/14-file-access-boundary.md#answer), [16](../../wayfinder/mcp-server/issues/16-host-registration.md#answer) (folder arguments)

## What to build

A user chooses which folders to share. The agent can also measure a draft before saving it.

- Parse `--read-only` and `--writable` folder groups with the dedicated argument parser.
- Explicit grants replace defaults and the most specific grant wins.
- A direct launch with no paths reads only under the startup directory.
- Enforce the boundary on every operation, including implicit reads.
- Never use host roots to enlarge access.

Accept exactly one of `path` or `text`. Only text accepts `directory`. Omitting it skips project discovery. Accept regular UTF-8 through 1 MiB and reject NUL bytes.

## Acceptance

- **Given** a server launched with read-only and writable folder groups.
- **When** a tool input points outside the grants, through a link, or carries invalid text.
- **Then** the call is rejected before any setup or mutation.
- **And** a search the grant shortened returns boundary_notices.

- [x] Folder groups parse with spaces, repeats and empty groups. Bad flags exit 2 with no setup.
- [x] Escapes, linked paths and paths outside every grant are rejected.
- [x] A settings search stops at the governing folder and reports `boundary_notices` only when shortened.
- [x] Inline text with and without `directory` matches CLI values for the same content.
- [x] Oversized, non-UTF-8 and NUL inputs fail before setup or mutation.

## Progress

- 2026-12-20: Done. `internal/grants` parses and enforces the folder groups. `features/30_mcp_folder_grants.feature` covers the real command. A hand replay confirmed denials for an outside path, a `..` escape and a link. Pull request: [#33](https://github.com/AvogadroSG1/sesame-street-reader/pull/33).
- A host cannot deliver non-UTF-8 inline text, because JSON decoding replaces invalid bytes. The check applies to files.
- Rejecting a home or root grant belongs to registration in Work Item 13.
