# Opt-in registration through host CLIs

- Type: grilling
- Status: open
- Blocked by: 11, 14
- Beads: none

## Question

Which host CLIs should [opt-in registration](11-release-channels.md) support at launch? Define the contract for `sesame-street-reader mcp register --host <name>`.

- Choose host names, supported versions and registration scope.
- Decide how to find a stable executable path across package upgrades.
- Specify what happens when the host CLI is missing or an entry already exists.
- Cover duplicate MCPB installs, consent settings, removal and manual recovery.
- Specify how registration passes the [read-only and writable folder lists](14-file-access-boundary.md). Explain the working directory default for each host.
