# MCPB Packaging for a Compiled Go stdio Server (`ssr-7yr.3`)

**Reader Takeaway:** An MCPB bundle can wrap the Go binary with `server.type = "binary"`. The bundle stays small. The models MUST live outside it, in the per-user data folder the CLI already uses. Three gaps need a decision: no per-architecture switch, no documented update path for sideloaded files, and no documented size limit.

*Verification date: 2026-12-15. Sources were fetched live. Items marked **Unverified** had no primary source.*

**Research Question:** How does an MCPB bundle package a compiled Go stdio server? Where do a bundled `uv`, the **Sidecar** project, and a multi-GB model cache fit? How does MCPB relate to the MCP Registry?

**Bottom Line:**

- **Format:** A `.mcpb` file is a zip with a `manifest.json`. The host spawns `server.mcp_config.command` as a stdio server. [S1] [S5]
- **Go fits:** Use `server.type = "binary"`. No runtime is needed. [S2]
- **Platforms:** Overrides key on OS only (`darwin`, `win32`, `linux`). There is no architecture key. [S2] [S4]
- **macOS:** One bundle needs a universal binary, or we ship one bundle per architecture.
- **Models:** The manifest has no data-folder variable. Write models to `<data dir>/sesame-street-reader`, as `sidecar install` does today. [S2] [R1]
- **Hosts:** Claude Desktop on macOS and Windows installs `.mcpb` files. Claude Code loads them through plugins. [S6] [S9]
- **Directory:** The Claude directory no longer accepts MCPB submissions. It points authors to plugins. [S6]
- **Registry:** The MCP Registry stores metadata only. It links to a `.mcpb` on a GitHub or GitLab release, with a SHA-256. [S10]

## 1. Bundle Shape

MCPB was renamed from DXT. `.dxt` became `.mcpb`. [S1]

```text
sesame-street-reader.mcpb   (zip)
├── manifest.json           # the only required file
├── server/
│   ├── sesame-street-reader        # macOS or Linux executable
│   └── sesame-street-reader.exe    # Windows executable
└── icon.png
```

- Layout follows the README's binary example. [S1]
- Static linking is preferred. Go gives this by default. [S1]
- The upstream binary example is `examples/calculator-rust`. [S3]

## 2. Manifest for a Binary Server

### Required fields

| Field | Rule | Source |
| --- | --- | --- |
| `manifest_version` | Spec version. See the version note below. | [S2] |
| `name` | Machine-readable name. | [S2] |
| `version` | Semver. | [S2] |
| `description` | Short summary. | [S2] |
| `author.name` | Required inside `author`. | [S2] |
| `server.type` | `binary` for us. Others: `node`, `python`, `uv`. | [S2] [S4] |
| `server.entry_point` | Path to the executable. | [S2] [S4] |
| `server.mcp_config.command` | The process to spawn. | [S2] [S4] |

**Version note:** `MANIFEST.md` says the current version is `0.3`. A `0.4` schema also exists and adds the `uv` type. The `build-mcpb` skill says to use `0.4`. [S2] [S4] [S5]

The `0.4` schema rejects unknown keys. [S5]

### Sketch for this repo

```json
{
  "manifest_version": "0.4",
  "name": "sesame-street-reader",
  "version": "1.0.0",
  "description": "Cognitive Load Metrics for Markdown.",
  "author": { "name": "Peter O'Connor" },
  "server": {
    "type": "binary",
    "entry_point": "server/sesame-street-reader",
    "mcp_config": {
      "command": "${__dirname}/server/sesame-street-reader",
      "args": ["mcp"],
      "env": {},
      "platform_overrides": {
        "win32": { "command": "${__dirname}/server/sesame-street-reader.exe" }
      }
    }
  },
  "compatibility": { "platforms": ["darwin", "win32"] }
}
```

This sketch is untested. It mirrors the Rust example and the override example. [S2] [S3]

### Useful optional fields

| Field | Use | Source |
| --- | --- | --- |
| `tools` | Static tool list for display. Not enforced at runtime. | [S2] [S5] |
| `tools_generated` | Flags tools added at runtime. | [S2] |
| `compatibility.platforms` | OS allowlist. | [S2] |
| `compatibility.claude_desktop` | Semver range for the host. | [S2] |
| `icon`, `repository`, `license` | Listing metadata. | [S2] |
| `privacy_policies` | Required when external services process user data. | [S2] |

## 3. Per-Platform Binaries

| Mechanism | What it does | Source |
| --- | --- | --- |
| `compatibility.platforms` | Gates install by OS. | [S2] |
| `mcp_config.platform_overrides` | Swaps `command`, `args`, or `env` per OS. | [S2] |
| `.exe` suffix | Apps append `.exe` on Windows for binaries. | [S2] |

**The gap:** the loader picks an override by `process.platform` alone. The schema allows only `darwin`, `win32`, and `linux` in `platforms`. Neither carries architecture. [S4]

| Target | Option | Trade-off |
| --- | --- | --- |
| macOS arm64 + x64 | One universal binary (`lipo`). | One bundle. About double the binary size. **Unverified** in MCPB docs. |
| macOS arm64 + x64 | One bundle per architecture. | Users must pick the right file. |
| macOS arm64 + x64 | A launcher script that reads the architecture. | Extra moving part. **Unverified.** |
| Windows x64 | `win32` override to the `.exe`. | Matches the existing **Release Artifact**. [R2] |
| Linux | `linux` in `platforms`. | Host support is unclear. See Section 8. |

Intel Mac is already out of scope in earlier research. An arm64-only `darwin` binary may be enough. [R3]

## 4. Size Limits

| Limit | Value | Source |
| --- | --- | --- |
| MCPB spec | None stated. | [S1] [S2] |
| Claude Desktop install | None stated. | **Unverified.** [S6] [S7] |
| GitHub release asset | Under 2 GiB per file. | [S11] |
| `uv`-type bundle | About 100 KB, because the host installs dependencies. | [S2] |

The models are about 2.3 GB by estimate. ADR 0006 already rejected embedding them, because the file would pass 3 GB. [R1] [R4]

A models-in-bundle design would also break the 2 GiB release limit. [S11]

## 5. Signing and Verification

| Step | Detail | Source |
| --- | --- | --- |
| Sign | `mcpb sign --cert cert.pem --key key.pem`. | [S8] |
| Format | PKCS#7 `SignedData`, appended after the zip. | [S8] |
| Certificate | X.509 PEM with Code Signing usage. | [S8] |
| Verify | `mcpb verify` reports signed, self-signed, or unsigned. | [S8] |
| Trust check | The chain is checked against the OS trust store. | [S4] |

An untrusted chain reports as `unsigned`, even with a valid signature. [S4]

| Host control | Effect | Source |
| --- | --- | --- |
| Default | Unsigned extensions are allowed. | [S7] |
| `isDesktopExtensionSignatureRequired = true` | Members cannot install unsigned extensions. | [S7] |
| Allowlist on | Members cannot install any `.mcpb` from a file. | [S7] |

**Unverified:** whether macOS Gatekeeper or Windows SmartScreen also check the inner executable. The MCPB signature covers the archive, not the binary's own OS signature. See the code-signing research. [R5]

**No sandbox:** the server runs with full user privileges. The manifest has no permissions block. [S5]

## 6. Update Behaviour

| Install route | Update path | Source |
| --- | --- | --- |
| Organization directory upload | Upload a higher `version` with the same `name`. Desktop downloads it and asks the user. | [S7] |
| Directory disabled by device key | Directory installs stop getting updates. | [S7] |
| `.mcpb` file (sideload) | None documented. | **Unverified.** |
| Claude Code plugin | Follows the plugin's own update. | [S9] |

The 2025 launch post promised automatic updates. Current docs tie updates to the directory. [S12] [S7]

The public directory no longer accepts MCPB submissions. [S6]

So a public sideloaded bundle likely needs a manual reinstall per release. This is an inference.

## 7. `user_config`, `env`, and `args`

The host builds a settings form from `user_config`. Values flow into `mcp_config` by substitution. [S2] [S6]

| `user_config` key | Meaning | Source |
| --- | --- | --- |
| `type` | `string`, `number`, `boolean`, `directory`, or `file`. | [S2] |
| `title`, `description` | Form label and help text. | [S2] |
| `required` | The server does not start until it is filled. | [S2] [S4] |
| `default` | Supports `${HOME}`, `${DESKTOP}`, `${DOCUMENTS}`. | [S2] |
| `sensitive` | Masks input. Stored in the OS keychain. | [S2] [S5] |
| `multiple` | Arrays expand into separate `args`. | [S2] |
| `min`, `max` | Number bounds. | [S2] |

| Variable | Replaced with | Source |
| --- | --- | --- |
| `${__dirname}` | Absolute path of the unpacked bundle. | [S2] |
| `${user_config.KEY}` | The user's value. | [S2] |
| `${HOME}`, `${DESKTOP}`, `${DOCUMENTS}`, `${DOWNLOADS}` | User folders. | [S2] |
| `${/}` or `${pathSeparator}` | The OS path separator. | [S2] |

**No automatic prefix:** env names are exactly what `mcp_config.env` declares. [S5]

This server needs no secrets. A `user_config` block is optional for us.

## 8. Hosts That Install `.mcpb`

| Host | Support | Source |
| --- | --- | --- |
| Claude Desktop, macOS and Windows | Double-click, drag, or the Extensions page. Per-user install. | [S6] [S13] |
| Claude Code plugins | `mcpServers` accepts a `.mcpb` path or URL. | [S9] |
| Cowork local sessions | Run a plugin's local server. Chat does not. | [S14] |
| Registry-aware clients | Fetch the file and check its hash. | [S10] |
| Windows platform integration | The manifest carries `_meta["com.microsoft.windows"]`. | [S2] |
| Other desktop apps | The format is open for them. No named adopters found. | [S1] **Unverified.** |

**Linux conflict:** the MCPB guide lists only macOS and Windows for Claude Desktop. The MCP tutorial says Desktop also ships for Linux. Linux `.mcpb` install is **Unverified**. [S6] [S15]

Node.js ships inside Claude Desktop. That does not matter for a Go binary. [S1]

## 9. Fitting `uv`, the Sidecar, and the Models

### What goes where

```mermaid
flowchart LR
    B[".mcpb bundle<br/>Go binary + uv"] -->|first use| I["sidecar install"]
    I --> D["Data dir<br/>venv + models"]
    B -->|every call| D
    C["CLI from Homebrew or Scoop"] --> D
```

| Piece | Location | Why | Source |
| --- | --- | --- | --- |
| Go binary | `server/` in the bundle | The entry point. | [S1] |
| **Sidecar** project | Inside the Go binary | `embed.go` already embeds it. | [R1] |
| `uv` | `server/uv/uv.exe` on Windows | Windows looks for `uv\uv.exe` beside the exe. | [R4] |
| `uv` on macOS | Not solved | macOS finds `uv` on `PATH` only. | [R2] |
| Venv, Python, wheels | `<data dir>/sesame-street-reader` | Outside the bundle. | [R4] |
| Models | Same data root | About 2.3 GB, downloaded after install. | [R4] |

### Where a bundle can write

| Place | Persistent? | Note |
| --- | --- | --- |
| `${__dirname}` | Unknown | MCPB defines no data folder. Survival across updates is **Unverified**. [S2] |
| OS user data folder | Yes | The server has full user privileges. [S5] |
| A `user_config` `directory` | Yes | The user picks the folder. [S2] |
| `${CLAUDE_PLUGIN_DATA}` | Yes | Claude Code plugins only. Kept across plugin updates. [S9] |

**Recommended:** keep today's roots. [R4]

| OS | Data root |
| --- | --- |
| Windows | `%LOCALAPPDATA%\sesame-street-reader` |
| macOS and Linux | `${XDG_DATA_HOME:-$HOME/.local/share}/sesame-street-reader` |

Benefits:

- A CLI install and a bundle install share one **Sidecar** and one model cache.
- Removing or updating the bundle keeps the models.
- The CLI already searches this root at runtime. [R4]

### Gaps to design

| Gap | Detail |
| --- | --- |
| macOS `uv` lookup | The bundled-`uv` lookup is Windows-only today. A bundle on macOS needs the same rule. [R2] |
| GUI `PATH` | A GUI-launched host may not inherit the shell `PATH`. **Unverified.** |
| First-use download | Several GB and minutes. Host tool-call timeouts are **Unverified**. |
| stdout | A stdio server MUST keep install progress off stdout. |
| Degradation | Seven pure-Go metrics MUST work before the models land. This matches the **Sidecar** degradation rule. |
| Uninstall | The host will not remove the data root. Document the cleanup. |

### Why not `server.type = "uv"`

The `uv` type has the host manage Python and dependencies. It targets a Python entry point. Our entry point is the Go binary, which drives the **Sidecar** itself. [S2] [S3]

## 10. MCPB and the MCP Registry

| Fact | Source |
| --- | --- |
| The Registry hosts metadata, not artifacts. | [S16] |
| MCPB is one package type: `"registryType": "mcpb"`. | [S10] |
| The artifact MUST sit on a GitHub or GitLab release. | [S10] |
| `identifier` is the download URL. It MUST contain "mcp". | [S10] |
| `fileSha256` is required. | [S10] |
| The Registry does not check the hash. Clients do, before install. | [S10] |
| Transport is `stdio`. | [S10] |

```json
{
  "name": "io.github.avogadrosg1/sesame-street-reader",
  "version": "1.0.0",
  "packages": [
    {
      "registryType": "mcpb",
      "identifier": "https://github.com/AvogadroSG1/sesame-street-reader/releases/download/v1.0.0/sesame-street-reader.mcpb",
      "fileSha256": "<sha256>",
      "transport": { "type": "stdio" }
    }
  ]
}
```

This `server.json` is a sketch from the documented example. [S10]

Release fit:

- Releases are immutable here. A fixed URL plus a hash suits that. [R6]
- `release.yml` would need to pack, hash, and upload the bundle. Publishing `server.json` would follow.
- **Unverified:** how one `server.json` lists several per-platform `.mcpb` files.

## Unverified Points

| # | Point |
| --- | --- |
| 1 | Any size limit in Claude Desktop for `.mcpb` installs. |
| 2 | Update behaviour for sideloaded `.mcpb` files. |
| 3 | Whether a macOS universal binary works as the `darwin` command. Not tested. |
| 4 | Gatekeeper and SmartScreen handling of the inner executable. |
| 5 | Whether `${__dirname}` contents survive an update. |
| 6 | `.mcpb` install on Claude Desktop for Linux. |
| 7 | Hosts beyond Claude Desktop and Claude Code that install `.mcpb`. |
| 8 | Host tool-call timeouts during a first-use model download. |
| 9 | Hash checking when Claude Code fetches a `.mcpb` URL. |
| 10 | Multi-platform MCPB entries in one `server.json`. |

## Sources

| ID | Source |
| --- | --- |
| S1 | <https://raw.githubusercontent.com/modelcontextprotocol/mcpb/main/README.md> |
| S2 | <https://raw.githubusercontent.com/modelcontextprotocol/mcpb/main/MANIFEST.md> |
| S3 | <https://github.com/modelcontextprotocol/mcpb/tree/main/examples> (`calculator-rust`, `hello-world-uv`) |
| S4 | <https://raw.githubusercontent.com/modelcontextprotocol/mcpb/main/schemas/mcpb-manifest-v0.4.schema.json>, <https://raw.githubusercontent.com/modelcontextprotocol/mcpb/main/src/shared/config.ts>, <https://raw.githubusercontent.com/modelcontextprotocol/mcpb/main/src/node/sign.ts> |
| S5 | <https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcpb/SKILL.md> and its `references/manifest-schema.md`, `references/local-security.md` |
| S6 | <https://claude.com/docs/connectors/building/mcpb.md> |
| S7 | <https://claude.com/docs/connectors/custom/desktop-extensions-admin.md> |
| S8 | <https://raw.githubusercontent.com/modelcontextprotocol/mcpb/main/CLI.md> |
| S9 | <https://code.claude.com/docs/en/plugins-reference.md> |
| S10 | <https://modelcontextprotocol.io/registry/package-types.md> |
| S11 | <https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases> |
| S12 | <https://www.anthropic.com/engineering/desktop-extensions> |
| S13 | <https://claude.com/docs/connectors/custom/add-unlisted.md> |
| S14 | <https://claude.com/docs/connectors/building/what-to-build.md> |
| S15 | <https://modelcontextprotocol.io/docs/2026-07-28/develop/connect-local-servers.md> |
| S16 | <https://modelcontextprotocol.io/registry/quickstart.md> |
| S17 | <https://modelcontextprotocol.io/docs/2026-07-28/develop/build-with-agent-skills.md> |

S17 names MCPB as the path for a server that must touch the user's machine. It routes to the `build-mcpb` skill.

| ID | Repository source |
| --- | --- |
| R1 | `docs/adr/0006-self-provisioning-sidecar-and-homebrew-formula.md` |
| R2 | `docs/plans/windows-x64-distribution.md` |
| R3 | `docs/research/windows-arm64-sidecar-and-ci-runners.md` |
| R4 | `SETUP.md` |
| R5 | `docs/research/code-signing-and-corporate-install-trust.md` |
| R6 | `docs/releasing.md` |
