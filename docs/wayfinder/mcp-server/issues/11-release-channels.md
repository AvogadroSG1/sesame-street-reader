# Release channels for the MCP server

- Type: grilling
- Status: resolved
- Blocked by: 03
- Beads: `ssr-7yr.11`

## Question

Which channels ship the MCP server? Does the MCPB bundle become a new **Release Artifact** in `release.yml`? Decide how Homebrew, Scoop, and **Install Script** users enable the server, and who owns the MCPB build.

## Answer

Ship the server in the existing CLI and as two MCPB **Release Artifacts**. This repository owns both bundles. Each labeled release MUST ship them with the matching CLI version.

### Enable the installed CLI

Homebrew, Scoop and the Windows **Install Script** keep their existing install and upgrade paths. Installers MUST leave host settings untouched.

- **Manual setup.** Use the installed executable as the stdio command. Start with `["mcp"]` and check the [folder defaults](16-host-registration.md#folder-arguments).
- **Opt-in setup.** Run `sesame-street-reader mcp register --host <name>`. [Host registration](16-host-registration.md) uses the Codex and Pi CLIs. Oh My Pi users get a JSON entry to merge.

Linux users can run the same subcommand from a source build.

### Install a bundle

Download the matching file from GitHub Releases and open it in an MCPB host. Document manual upgrades by installing the newer bundle.

| Platform | Release Artifact |
| --- | --- |
| macOS on Apple silicon | `sesame-street-reader_darwin_arm64.mcpb` |
| Windows x64 | `sesame-street-reader_windows_amd64.mcpb` |

MCPB selects by operating system only. The [locked PyTorch wheels](../../../../sidecar/uv.lock) support Apple silicon on macOS. The [parity workflow](../../../../.github/workflows/parity.yml) tests that architecture and Windows x64.

Each [binary bundle](03-mcpb-packaging.md) MUST launch its own executable with `mcp`. Include the matching pinned `uv` and licences. Keep models outside the archive. Expose the [auto-install setting](10-auto-install-consent.md) to the host.

Bundle builds MUST verify each `uv` archive against its pinned SHA-256 before extraction. Add a macOS arm64 pin for `uv-aarch64-apple-darwin.tar.gz` alongside the [Windows pin](../../../../packaging/windows/uv.env).

On macOS, both setup and manual repair MUST find `server/uv/uv` relative to the bundled executable before searching `PATH`. Preserve the Windows lookup for `server/uv/uv.exe`. GUI hosts may have no shell tools on `PATH`.

### Release checks

Extend [the existing release workflow](../../../../.github/workflows/release.yml). Keep the Windows zip and its consumers unchanged.

1. Build and validate both bundles in the pull request check and again before publication. A failed check MUST block publication.
2. Generate a `.sha256` companion for each bundle. Attest each bundle with GitHub build provenance before publishing.
3. Upload both bundles and checksums with the CLI in the same immutable GitHub Release.

Defer certificate signing. Document that managed hosts can reject unsigned bundles even with GitHub attestations.

Use GitHub Releases for both downloads. [Listing the server in the MCP Registry](17-mcp-registry.md) is deferred until clients can select a compatible bundle.
