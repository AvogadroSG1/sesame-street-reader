---
name: setup
description: Install, verify, or repair sesame-street-reader, its offline Python Sidecar models, and its Codex MCP server registration. Use during plugin onboarding, when sesame-street-reader is missing from PATH, when local spaCy/GLiNER metrics report unavailable, or when connecting Codex to the MCP server.
---

# Set Up Sesame Street Reader

Guide the user from plugin install to working local measurements inside the chat UI. Confirm choices before changing the machine. Honor every permission denial.

## Step 1: Inspect the Machine

Detect the OS, architecture, and installed tools first.

| Platform | Inspection commands |
| --- | --- |
| macOS or Linux | Run `uname -sm`, then check `command -v` for `sesame-street-reader`, `brew`, `mise`, `go`, and `codex`. |
| Windows | Check `[System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture`, then check `Get-Command` for `sesame-street-reader`, `scoop`, and `codex`. |

GUI apps often inherit a minimal `PATH`. If bare lookup misses `sesame-street-reader`, probe these user-local paths next:

| Platform | Probe paths |
| --- | --- |
| macOS | `/opt/homebrew/bin/sesame-street-reader`, `/usr/local/bin/sesame-street-reader`, `$HOME/.local/bin/sesame-street-reader` |
| Windows | `$env:LOCALAPPDATA\Programs\sesame-street-reader\sesame-street-reader.exe`, `$env:USERPROFILE\scoop\apps\sesame-street-reader\current\sesame-street-reader.exe` |
| Linux | `$HOME/.local/bin/sesame-street-reader`, `$HOME/go/bin/sesame-street-reader` |

When found, run `<binary> --version`.

**Done when:** You know the OS, architecture, binary path and version (if installed), and whether `codex` is available.

## Step 2: Confirm Setup Choices

Tell the user that local setup may trigger approval prompts. Prompts appear for network downloads and writes outside the workspace.

Ask two short questions before modifying the machine:

1. **Metrics profile:**
   - **Full local setup (recommended):** All 13 metrics. Downloads Python dependencies and offline spaCy/GLiNER models (~2.3 GB).
   - **Fast Go-only setup:** The 7 pure-Go metrics only. No Python or model downloads.
2. **Codex MCP connection:**
   - **Register with Codex (recommended):** Connects the six MCP tools with explicit Folder Grants. Ask which absolute folders should be read-only or writable (for `cogload-preferences.toml`).
   - **CLI only:** Skip MCP registration and run the CLI directly.

Wait for the user's answers before downloading files or editing host settings.

**Done when:** The user has confirmed the metrics profile and MCP registration choice.

## Step 3: Install the CLI and Models

Skip to Step 4 if `sesame-street-reader` is already installed and working. To repair missing models on an existing install, run `<binary> sidecar install`.

Choose the verified installer for the detected OS:

| Platform | Condition | Command |
| --- | --- | --- |
| macOS | `brew` available | `brew tap avogadrosg1/sesame-street-reader && brew install sesame-street-reader` |
| macOS | `brew` unavailable or blocked | Clone `https://github.com/AvogadroSG1/sesame-street-reader.git` and run `mise run install`. Or run `go install github.com/AvogadroSG1/sesame-street-reader@latest` plus `sesame-street-reader sidecar install`. |
| Windows x64 | Full setup (no admin) | `irm https://github.com/AvogadroSG1/sesame-street-reader/releases/latest/download/install.ps1 \| iex` |
| Windows x64 | Go-only setup (no admin) | `$installer = [scriptblock]::Create((irm https://github.com/AvogadroSG1/sesame-street-reader/releases/latest/download/install.ps1)); & $installer -NoSidecar` |
| Windows x64 | Scoop available and preferred | `scoop bucket add sesame-street-reader https://github.com/AvogadroSG1/scoop-sesame-street-reader; scoop install sesame-street-reader` |
| Linux | Source checkout or Go | Clone `https://github.com/AvogadroSG1/sesame-street-reader.git` and run `mise run install`. Or use `go install` plus `sesame-street-reader sidecar install`. |

Handle platform quirks cleanly:

- **Windows `PATH` refresh:** A new user `PATH` entry loads only after app restart. Call the binary by its absolute path in Steps 4 and 5.
- **Partial Sidecar failure:** Installers warn if Sidecar setup fails, leaving the 7 pure-Go metrics working. Quote the error and show `<binary> sidecar install`.
- **Denied prompt:** Stop installation if the user declines a prompt. Note that `cognitive-load-writer` still works in qualitative mode.

**Done when:** `<binary> --version` succeeds and prints the installed version.

## Step 4: Register the MCP Server in Codex

Run this step only when the user chose Codex MCP registration in Step 2.

```bash
<binary> mcp register --host codex --auto-install ask --read-only "/path/to/docs"
```

Choose flags from the user's answers:

| Flag | When to use |
| --- | --- |
| `--auto-install ask` | Full setup (default). |
| `--auto-install never` | Fast Go-only setup. |
| `--read-only <folder>...` | Folders the server may read. |
| `--writable <folder>...` | Folders where the agent may edit `cogload-preferences.toml`. |
| `--writable-anywhere` | Only on explicit user request. Never combine with `--read-only` or `--writable`. |
| `--executable <path>` | Required for source builds outside Homebrew, Scoop, or `install.ps1`. |

`mcp register` is cautious:

- Leave an identical existing entry untouched.
- If registration exits nonzero, quote its recovery output verbatim and stop. Never overwrite or delete an existing MCP config entry silently.

**Done when:** Registration succeeds (or matches already), or you have surfaced the exact recovery output.

## Step 5: Verify and Hand Off

Run a quick read-only check with the absolute binary path:

```bash
<binary> preferences list --json
```

If a Markdown file is open in the workspace, also run `<binary> cogload --json <file>`. That confirms whether all 13 metrics or the 7 pure-Go metrics are active.

Report the result in four short bullets:

1. Installed binary path and version.
2. Active metric coverage (all 13 metrics or 7 pure-Go metrics, plus any `unavailable` reason).
3. Codex MCP registration status and granted folders.
4. Next step: restart the ChatGPT desktop app (or start a new Codex session), then ask to measure any Markdown file.
