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

### Folder settings for CLI and MCPB launches

Decide the launch syntax for the [read-only and writable folder lists](14-file-access-boundary.md) here. Use the same contract for manual setup and host registration.

- Specify CLI flags, any environment variables and the MCPB manifest’s `user_config` entries.
- Show how the host passes each list separately. [MCPB expands multiple values into separate arguments](../../../research/mcpb-packaging-go-binary.md#7-user_config-env-and-args).
- Give examples with neither list, either list alone and both lists. Include paths with spaces. Explain the working directory default for each host.
