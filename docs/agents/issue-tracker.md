# Issue tracker: Beads via mise

## Conventions

Run commands from the repository root. Beads is the work tracker of record.

- Create: `mise exec -- bd create "<title>" --type task --acceptance "Given ... When ... Then ..."`. Write acceptance criteria in Given/When/Then form. Use `--parent <id>` for children.
- Read: `mise exec -- bd show <id>` or `mise exec -- bd list`. Update: `mise exec -- bd update <id>`. Delete when appropriate: `mise exec -- bd delete <id>`.
- Find unblocked work: `mise exec -- bd ready`. Claim: `mise exec -- bd update <id> --claim`. Close: `mise exec -- bd close <id> --reason "<reason>"`.
- Add a blocking dependency: `mise exec -- bd dep add <blocked-id> <blocker-id>`. Sync authorized changes: `mise exec -- bd dolt push`.

## When a skill says "publish to the issue tracker"

Create an issue with `mise exec -- bd create "<title>" --body-file -`, passing Markdown on stdin and setting its type, labels, parent, and acceptance as appropriate.

## When a skill says "fetch the relevant ticket"

Use `mise exec -- bd show <id>` or `mise exec -- bd list` to find the issue by title.

## Pull requests

Beads tracks issues; GitHub hosts code and pull requests. A PR is not a separate triage item.

## Wayfinding operations

- Create a map epic: `mise exec -- bd create "<map title>" --type epic --labels wayfinder:map --body-file -`.
- Create each child: `mise exec -- bd create "<ticket title>" --parent <map-id> --no-inherit-labels --type decision --labels wayfinder:<type> --body-file -`, where type is `research`, `prototype`, `grilling`, or `task`.
- Wire blockers: `mise exec -- bd dep add <blocked-id> <blocker-id>`. Query the frontier: `mise exec -- bd ready --parent <map-id> --unassigned --json`. Claim with `mise exec -- bd update <ticket-id> --claim` before work.
- Resolve: record the answer with `mise exec -- bd comments add <ticket-id> "<resolution>"`, close with `mise exec -- bd close <ticket-id> --reason "<gist>"`, and add the decision to the map's Decisions so far section using `mise exec -- bd update <map-id> --body-file -`.
- Out of scope: close with `mise exec -- bd close <ticket-id> --reason "Out of scope: <why>"` and record it in the map's Out of scope section, not Decisions so far.

## Execution Handoff

When a map reaches its destination, offer `/to-spec` → `/to-tickets`. Once an Execution Epic and its child Work Items are published, explicitly ask the user before adding `kandev:ready` to the epic. A standalone parentless Work Item with Given/When/Then `--acceptance` may also be dispatched after asking the user. `ready-for-agent` is automatic and distinct; it does not authorize KanDev dispatch.

## Markdown trackers

Some efforts keep their tracker in Markdown. An agent without Beads access can then do the work.

- The [MCP server Work Items](../plans/mcp-server-tickets/README.md) are one such tracker. Follow the operations in that file.
- For such an effort, the Markdown folder is the record. Do not mirror it into Beads.
