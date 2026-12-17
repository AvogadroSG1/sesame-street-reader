# MCPB packaging for a Go binary with large models

- Type: research
- Status: resolved
- Blocked by: none
- Beads: `ssr-7yr.3`

## Question

How does an MCPB bundle package a compiled Go stdio server? Report the manifest fields, per-platform bundles, size limits, signing, and update behaviour. State how a bundled uv, the Sidecar project, and a multi-GB model cache fit.

## Answer

A binary-type bundle fits. The models stay outside it. Full findings: [MCPB research](../../../research/mcpb-packaging-go-binary.md).

- **Format.** An `.mcpb` file is a zip with `manifest.json` and `server.type` set to `binary`.
- **Platforms.** Bundles switch on operating system only. macOS arm64 plus x64 needs a universal binary, two bundles, or arm64 only.
- **Size.** No bundle limit is documented. GitHub release assets cap at 2 GiB, so models cannot ship inside.
- **Models.** Bundles use the per-user data root, as does Scoop. [Homebrew](../../../adr/0006-self-provisioning-sidecar-and-homebrew-formula.md) uses its own root under the brew prefix.
- **Gap.** Bundled `uv` lookup is Windows-only today.
- **Signing.** Optional, using PKCS#7.
- **Updates.** Sideloaded updates look manual. This point is inferred, not confirmed.
- **Hosts.** Claude Desktop on macOS and Windows, and Claude Code plugins.
- **Registry.** The MCP Registry lists MCPB as a package type with a release URL and a file hash.
