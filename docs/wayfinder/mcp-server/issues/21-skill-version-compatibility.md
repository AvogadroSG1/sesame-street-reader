# Skill version compatibility

- Type: grilling
- Status: open
- Blocked by: 08, 09
- Beads: none

## Question

How should a host handle different versions of the same skill from `apm` and MCP?

- Keep the [single source for both channels](08-served-skill-tools-or-cli.md). Cover an older local copy and an older server.
- Decide how the agent detects incompatible guidance and which copy it follows. Include hosts that expose only [`read_workflow`](09-fallback-without-skills-extension.md).
- Specify how to handle missing tools or changed parameters without bypassing access or execution controls.
- Define upgrade guidance and tests for matching and mismatched versions.
