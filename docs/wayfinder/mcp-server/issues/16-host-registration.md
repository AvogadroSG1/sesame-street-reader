# Opt-in registration through host CLIs

- Type: grilling
- Status: resolved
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

## Answer

Register one **per-user** stdio server named `sesame-street-reader`. Each session using that entry gets the same folder grants, even in other projects. Installers MUST leave host settings alone.

```sh
sesame-street-reader mcp register --host codex
sesame-street-reader mcp register --host pi --auto-install never --read-only "/Team Docs" /notes --writable /project
sesame-street-reader mcp register --host omp --writable "/Team Drafts"
```

### Host support

| `--host` | Supported stable versions | Registration | Default working directory at launch |
| --- | --- | --- | --- |
| [`codex`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/cli/src/mcp_cmd.rs) | 0.179.x | Codex CLI, active user config | Local runtime directory, falling back to the session directory. |
| [`pi`](https://github.com/earendil-works/pi/blob/v1.10.0/packages/coding-agent/docs/mcp.md) | 1.10.0 through 1.x | Pi CLI, native global entry | Session directory. |
| [`omp`](https://github.com/can1357/oh-my-pi/blob/v19.8.2/docs/mcp-config.md) | 19.8.2 through 19.x | Guided JSON for the active user profile | Session project directory. |

Require exactly one host. Reject unknown names. Before automatic registration, check the host version and required commands and flags via help. If a check fails, offer [manual recovery](#removal-and-recovery).

### Folder arguments

Use a dedicated argument parser for `mcp` and `mcp register`. Bypass Cobra’s normal `pflag` parsing for both commands, for example with `DisableFlagParsing`. A string flag consumes one value, while a folder marker can introduce several paths or none.

- Start a group at `--read-only` or `--writable`. End it at the next flag or end of arguments. Repeating a marker appends to that list.
- Pass each absolute path as one argument, preserving spaces. No environment variable sets folder access.
- Accept `--host`, `--auto-install` and `--executable` only on registration. Each takes one separate value and may appear once.
- Reject unknown flags even inside a group. Reject `--flag=value`, stray arguments and missing values with [usage exit code 2](../../../../cmd/exit.go). Perform no setup or writes.
- `--help` or `-h` requests help for the selected command. Print help and exit 0 before starting the server or invoking a host.

| Lists | Example direct launch |
| --- | --- |
| Neither | `sesame-street-reader mcp` |
| Read-only | `sesame-street-reader mcp --read-only "/Team Docs" /notes` |
| Writable | `sesame-street-reader mcp --writable "/Team Drafts"` |
| Both | `sesame-street-reader mcp --read-only "/Team Docs" --writable "/Team Drafts"` |

On direct and MCPB launches, an empty group contributes no paths. Thus `mcp --read-only --writable` uses the same default as `mcp`. On registration, reject any explicitly empty group with exit 2. This catches a missing path before saving an unintended grant.

An empty string is an invalid argument, even for a bundle. Reject unresolved placeholders and relative paths too. Apply the [folder checks](14-file-access-boundary.md#set-project-access-at-launch) before registration and again at startup.

- **Either list populated.** Use only the supplied grants. Writable folders also allow reads.
- **Both markers omitted on registration.** Save `--read-only` and the absolute registration directory. Reject an implicit home or filesystem root, including aliases. Require an explicit path for either.
- **Neither list populated on direct or MCPB launch.** Allow reads only under the server’s startup directory. MCPB leaves that directory to the host. Check it before use.

Folder grants never change the working directory. Relative tool inputs still resolve from the server’s startup directory. Use absolute tool paths when the host starts elsewhere.

### Executable and consent

Save an absolute command. Verify that the candidate is executable and identifies the running binary by file identity. Preserve the stable path spelling when saving it.

| Install | Path to retain |
| --- | --- |
| Homebrew | The linked `bin/sesame-street-reader` under the Homebrew prefix. Avoid versioned Cellar paths. |
| Scoop | The app’s `current\sesame-street-reader.exe` under its Scoop root. |
| Windows Install Script | `sesame-street-reader.exe` in the fixed install directory, including a custom `-InstallDir`. |

An explicit `--executable <absolute-path>` takes precedence and MUST pass the same check. For source builds or ambiguous installs, request this override or show manual setup. Never guess between copies.

`register --auto-install` accepts only `ask`, `always` or `never`. Always save the chosen value as `SESAME_MCP_AUTO_INSTALL`. Save `ask` when omitted, even if the shell sets another value. Registration itself MUST NOT start model setup.

### Automatic registration

Invoke the host directly with separate arguments. The examples use a verified path and one read-only folder. Substitute the selected mode and complete folder groups.

```sh
codex mcp add sesame-street-reader --env SESAME_MCP_AUTO_INSTALL=ask -- /opt/homebrew/bin/sesame-street-reader mcp --read-only "/Team Docs"
pi mcp add sesame-street-reader --env SESAME_MCP_AUTO_INSTALL=ask -- /opt/homebrew/bin/sesame-street-reader mcp --read-only "/Team Docs"
```

Serialize registrar runs for the same user and host. Check the target before adding.

- **Codex.** Inspect the user entry in `$CODEX_HOME/config.toml` (default `~/.codex/config.toml`). Compare with `codex mcp list --json` to detect a conflicting effective entry.
- **Pi.** Read `mcpServers` from `$PI_CODING_AGENT_DIR/mcp.json` (default `~/.pi/agent/mcp.json`). Avoid `pi mcp list` during registration. It connects to enabled servers.

Treat a missing user file as empty. Never log raw configs or host output that may contain secrets. Only the host CLI may write its settings.

1. An enabled user entry with identical stdio command, arguments, environment and defaults succeeds without a write.
2. Stop on a different or disabled entry, unreadable settings or uncertain ownership. Show recovery steps. Never replace or remove an entry automatically.
3. If absent, recheck immediately before adding. Apply the same rules if anything changed.
4. Read back the saved entry. On host failure or mismatch, report the observed state. Never retry or roll back blindly.

**Concurrent edits.** Both host commands can overwrite a name. Neither offers atomic create-only insertion. A separate program can still write between the last check and the add. Avoid editing host settings during registration.

### Guided Oh My Pi setup

`mcp register --host omp` MUST write exactly one mergeable JSON object to stdout. Send the pending status and instructions to stderr. Exit 0 when the fragment is ready. Registration still requires a manual merge. Never write the profile or send slash commands through `omp -p`.

```json
{
  "mcpServers": {
    "sesame-street-reader": {
      "type": "stdio",
      "command": "/opt/homebrew/bin/sesame-street-reader",
      "args": ["mcp", "--writable", "/Team Drafts"],
      "env": { "SESAME_MCP_AUTO_INSTALL": "ask" }
    }
  }
}
```

Generate the fragment with the actual command, arguments and mode. Tell the user to merge only the named entry into the active profile’s `mcp.json`. The user should preserve siblings, leave an exact match alone and stop on a conflict.

The default file is `~/.omp/agent/mcp.json`. Named profiles use `~/.omp/profiles/<name>/agent/mcp.json`. Respect [profile overrides](https://github.com/can1357/oh-my-pi/blob/v19.8.2/docs/mcp-config.md#profiles). Restart that profile and run `/mcp test sesame-street-reader` interactively.

### MCPB settings

Both bundles launch their own binary. Declare these [user settings](../../../research/mcpb-packaging-go-binary.md#7-user_config-env-and-args) with titles and descriptions that explain the default access and download behaviour.

| Key | Type | Multiple | Default |
| --- | --- | --- | --- |
| `read_only` | `directory` | Yes | `[]` |
| `writable` | `directory` | Yes | `[]` |
| `auto_install` | `string` | No | `"ask"` |

Use these fields in `server.mcp_config`. Keep both markers. Each standalone folder placeholder MUST expand to one argument per path. An empty array MUST contribute zero arguments.

The [MCPB reference implementation](https://github.com/modelcontextprotocol/mcpb/blob/d66d732877559cc1bb2f3621803cfa7d04c3af7c/src/shared/config.ts#L43-L71) expands empty arrays this way. Claude Desktop behaviour remains unverified. Check [actual host expansion](13-verification.md#test-opt-in-registration) before claiming compatibility.

```json
{
  "args": ["mcp", "--read-only", "${user_config.read_only}", "--writable", "${user_config.writable}"],
  "env": { "SESAME_MCP_AUTO_INSTALL": "${user_config.auto_install}" }
}
```

List all three consent values in the form. Invalid launch values follow the [consent rules](10-auto-install-consent.md#consent). Warn once and use `never`.

### Removal and recovery

Warn that project overrides, Pi adapters and MCPB installs can mask or duplicate an entry. Native checks cannot see every source. Inspect the active host before enabling a second copy. Keep one active source per host. Disable duplicate bundles in the host’s extension manager.

For a missing or incompatible CLI, report the problem and show manual stdio settings. Include the absolute command when verified, argument array and consent environment. Otherwise explain how to locate the executable. Never install a host or claim success after a failed add.

Inspect the entry before removing it. For a changed path, grant or consent mode, remove the old entry and register again.

| Host | Remove the user entry |
| --- | --- |
| Codex | `codex mcp remove sesame-street-reader` |
| Pi | `pi mcp remove sesame-street-reader` |
| Oh My Pi | Run `/mcp remove sesame-street-reader --scope user` in the same interactive profile. |

Restart the host and verify the effective entry. Removal leaves other sources, models and preferences intact.
