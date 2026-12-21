# 16: User documentation, glossary and documentation checks

- Type: task
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [10](10-native-skills-extension.md), [11](11-sidecar-reuse-across-mcp-measurements.md), [13](13-opt-in-host-registration.md), [14](14-mcpb-bundles-for-macos-arm64-and-windows-x64-with-pull-request-validation.md)
- Decisions: [22](../../wayfinder/mcp-server/issues/22-documentation-and-glossary.md#answer)

## What to build

A new user follows a tested example to a first measurement and knows how to recover.

- Update the five documents the spec lists.
- Keep setup steps in one place and link to them.
- Define MCP Host, MCP Server, MCPB Bundle and Folder Grant, and distinguish a private Sidecar from the shared daemon.
- List ADR 0007, the specification and the new packages in the agent instructions.
- Update each canonical source and its mirror together.

## Acceptance

- **Given** the implemented server.
- **When** a pull request changes the guides.
- **Then** README, the setup guide, the usage guide, the glossary and the agent instructions hold their required coverage, documented tool examples parse against the advertised schemas, launch and registration examples run against fake hosts.
- **And** the mirrors stay byte-identical.

- [x] Each document covers its required content from the spec table.
- [x] Tool examples parse against discovery schemas. Tool and flag names match discovery and command help.
- [x] Launch and registration examples run in isolated folders, including spaces, missing models and a rejected grant.
- [x] Reference sync tests and local link checks pass.
- [x] Every edited Markdown file passes `cogload` and `cognitive-load-writer`.

## Progress

docs_mcp_test.go checks coverage, tool examples against discovery schemas, launch and registration examples against fake hosts, mirrors and links. All five guides pass cogload. apm.lock.yaml still needs a local apm install.
