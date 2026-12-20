# MCP documentation and glossary

- Type: grilling
- Status: resolved
- Blocked by: 20, 21
- Beads: none

## Question

Which terms and user instructions must the server specification require?

- Decide what belongs in [CONTEXT.md](../../../../CONTEXT.md), [README.md](../../../../README.md), [SETUP.md](../../../../SETUP.md) and [usage guidance](../../../usage.md).
- Cover host registration, bundle installation, folder grants, model consent and manual repair.
- Explain [Sidecar reuse](20-sidecar-reuse.md) and [skill version compatibility](21-skill-version-compatibility.md). Identify any synced references that must change together.
- Define checks for the examples and glossary. Keep this decision within the map’s spec and ADR scope.

## Answer

The implementation MUST update five documents. Keep setup steps in one place and link to them from the other guides.

| Document | Reader’s task | Required content |
| --- | --- | --- |
| [README](../../../../README.md) | Choose a channel. | Compare CLI, local `apm` skills and MCP. Link to setup and one short measurement walkthrough. |
| [Setup guide](../../../../SETUP.md) | Connect and recover. | Cover registration, bundles, folder grants, consent, verification, removal and repair. |
| [Usage guide](../../../usage.md) | Review a draft. | Show all six tools, partial results, Sidecar reuse and conflicting skill copies. |
| [Glossary](../../../../CONTEXT.md) | Interpret the workflow. | Define the terms below and update the Sidecar entry. |
| [Agent instructions](../../../../AGENTS.md) | Find the specs and packages. | List [ADR 0007](../../../adr/0007-local-mcp-server.md) and the [specification](../../../plans/mcp-server.md) under Context & Specs. Add the new packages to the Package Map. |

The planning pull request leaves `AGENTS.md` alone. That keeps it within the docs-only CI filter.

### Glossary

| Term | Meaning |
| --- | --- |
| MCP Host | Application that connects to a server and controls which tools and skills the agent may use. |
| MCP Server | Local process that serves the writing tools and bundled skills over stdio. |
| MCPB Bundle | Platform-specific Release Artifact that packages the server, its launch settings and `uv`. Models stay outside it. |
| Folder Grant | Launch-time permission to read or write within a project subtree. The most specific grant controls access. |

Distinguish a shared Unix daemon from a private stdio child. Explain how the CLI and server differ on Windows. Keep the existing terms User Preferences, Project Config and Target Values.

### Setup and recovery

- Show [registration and removal](16-host-registration.md#answer) for Codex, Pi and Oh My Pi. Include the manual merge, stable executable paths and duplicate entries.
- Show how to choose, verify, open and upgrade [each bundle](11-release-channels.md#answer). Explain unsigned bundle restrictions.
- Show both folder lists separately and together. Include spaces in paths. Explain the different defaults for registration and direct launches.
- Explain [model consent](10-auto-install-consent.md#answer), download size and host exit. Cover all three modes and hosts without prompts.
- Use the returned repair command for the same Sidecar root. Explain Windows file locks and broken interpreter overrides. Measure again to confirm recovery.

### Usage

Start with destination settings. Measure a file and inline text. Page the index, inspect selected Sections and measure again after an edit. Show an explicit target change, a denied project edit and a limited search.

Explain [Sidecar reuse](20-sidecar-reuse.md#answer) and the ten-minute private idle timer. Show why a busy worker or missing model can leave some metrics unavailable. Each call measures again.

Explain [skill version compatibility](21-skill-version-compatibility.md#answer). Include native skills and tools-only hosts. Show how to refresh once, stop an incompatible step and reconnect after an upgrade. Never bypass a denial.

### Check the documentation

Pull requests MUST validate the examples and synced references.

- Parse tool examples against discovery schemas. Compare tool names and flags with discovery and command help.
- Exercise launch and registration examples with isolated settings and fake hosts. Include spaces, a rejected grant and missing models.
- Check local links, glossary terms and the [writer reference sync tests](../../../../skills_reference_sync_test.go). Update each canonical source and its mirror together.
- Match the entire glossary byte for byte. For the metrics reference, match from the metrics table header through the end of the file.
