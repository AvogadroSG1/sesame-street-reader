# Listing the server in the MCP Registry

- Type: grilling
- Status: resolved
- Blocked by: 11
- Beads: none

## Question

Should the [two MCPB Release Artifacts](11-release-channels.md) appear in the MCP Registry at launch?

Check how the Registry distinguishes platform packages. The [packaging research](../../../research/mcpb-packaging-go-binary.md) leaves that point open.

If we list the server, decide who publishes `server.json` and when. Cover namespace ownership, authentication, versioned URLs, SHA-256 hashes and recovery if publication fails.

## Answer

**Defer the MCP Registry listing.** Ship both verified MCPB bundles through [GitHub Releases](11-release-channels.md#release-checks). Label each download with its OS and CPU architecture. Keep both checksums and attestations.

The launch workflow MUST omit `server.json`, Registry credentials and Registry publishing jobs. A Registry outage cannot block a release.

### Why defer

The [Registry schema](https://github.com/modelcontextprotocol/registry/blob/27ee0429826fa1e6d4940aaa20836bff29f7cce8/internal/validators/schemas/2025-12-11.json#L207-L301) allows multiple packages. Each MCPB package has its own download URL and SHA-256 hash. The schema lacks fields for operating system and CPU architecture.

- **One listing.** A Mac client could pick the Windows file. Its checksum would still pass.
- **Two listings.** The [Registry moderation policy](https://github.com/modelcontextprotocol/registry/blob/27ee0429826fa1e6d4940aaa20836bff29f7cce8/docs/modelcontextprotocol-io/moderation-policy.mdx#what-we-remove) treats the same server under different names as spam.

### When to revisit

Revisit this in a separate effort when clients can reliably choose the right bundle from one listing. Before publishing, verify all three outcomes.

- On macOS arm64, select and launch the Apple silicon bundle.
- On Windows x64, select and launch the Windows bundle.
- On unsupported platforms, reject installation before running any binary.
