# 03: Folder Grants and inline text for measurement

- Beads: `ssr-5fa.3`
- Type: feature
- Status: ready-for-agent
- Blocked by: [02](02-walking-skeleton.md)
- Decisions: 14, 16 (folder arguments)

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

- [ ] Folder groups parse with spaces, repeats and empty groups. Bad flags exit 2 with no setup.
- [ ] Escapes, linked paths and paths outside every grant are rejected.
- [ ] A settings search stops at the governing folder and reports `boundary_notices` only when shortened.
- [ ] Inline text with and without `directory` matches CLI values for the same content.
- [ ] Oversized, non-UTF-8 and NUL inputs fail before setup or mutation.
