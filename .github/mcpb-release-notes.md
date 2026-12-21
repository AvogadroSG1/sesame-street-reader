## MCP Server bundles

Each release ships the MCP Server as two MCPB bundles. Open the matching file in an MCPB host.

| Platform | File |
| --- | --- |
| macOS on Apple silicon | `sesame-street-reader_darwin_arm64.mcpb` |
| Windows x64 | `sesame-street-reader_windows_amd64.mcpb` |

Both bundles passed real model setup and manual repair on their own OS before this release was published. The bytes you download are the bytes that were tested.

### Upgrade

Install the newer bundle. There is no automatic upgrade.

Homebrew, Scoop and the Windows install script keep their own upgrade paths. They never change host settings.

### Unsigned bundles

These bundles carry no certificate signature. Managed hosts can reject unsigned bundles even with GitHub attestations.

### Verify a download

Each bundle has a `.sha256` file and a GitHub build provenance attestation.

```bash
shasum -a 256 -c sesame-street-reader_darwin_arm64.mcpb.sha256
gh attestation verify sesame-street-reader_darwin_arm64.mcpb --repo AvogadroSG1/sesame-street-reader
```

On Windows, compare `Get-FileHash -Algorithm SHA256` with the `.sha256` file, then run the same `gh attestation verify` on the `.mcpb` file.
