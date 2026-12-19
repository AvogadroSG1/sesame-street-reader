# Consent and failure behaviour for model auto-install

- Type: grilling
- Status: resolved
- Blocked by: none
- Beads: `ssr-7yr.10`

## Question

When a tool call first needs the Sidecar models, what exactly happens? Decide whether the download needs user consent. Decide what the triggering call returns while it runs, and how progress is shown. Decide how this squares with the rule that a missing model marks its metrics `unavailable` with a reason.

## Answer

Both `measure_document` and `measure_sections` MUST return available metrics without waiting for a download. An approved install runs in the background and survives host exit.

### Consent

Setup MAY start only when a valid measurement needs missing files from a managed Sidecar. An inference error alone MUST NOT trigger a download. If `SESAME_SIDECAR_PYTHON` selects a broken interpreter, report the override so the user can fix it.

The host sets `SESAME_MCP_AUTO_INSTALL`. The value applies to both tools. Tool arguments cannot grant consent.

An unset variable selects `ask`. Accept only the exact values below. Any other value, including an empty string, MUST select `never` for both behaviour and discovery. Warn once on stderr at startup and list the valid values.

| Mode | Host supports form elicitation | Host lacks form elicitation |
| --- | --- | --- |
| `ask` (default) | Ask for one install attempt. | Skip setup. Explain how to set `always` or install manually. |
| `always` | Start automatically. | Start automatically. |
| `never` | Skip setup. | Skip setup. |

In `ask` mode, follow the [MCP consent exchange](../../../research/mcp-long-running-operations.md#6-elicitation-for-consent).

1. Return `InputRequiredResult`. Warn that setup downloads several GB, writes local files and continues after the host exits.
2. Start only on a matching retry with explicit approval. Without a retry, nothing starts.
3. On decline or cancellation, skip setup and suppress further prompts for this server session. Return available metrics if the request remains active.

### Background install

Before prompting, check for an active install or a prior failure. Recheck under a lock before launch. Hosts MUST share one installer per effective Sidecar root.

- Reuse `sidecar install` in a detached process. Keep its streams separate from MCP stdio. Request cancellation after launch MUST NOT stop it.
- Persist the current stage and outcome across server restarts. A later call MUST distinguish an interrupted install from a live one.
- Keep CLI measurement offline. Add no MCP install, retry or status tool.

Follow [Sidecar reuse across repeated measurements](20-sidecar-reuse.md#refresh-models-after-setup) for safe reads during setup. Manual and automatic repairs publish the same kind of install revision.

### Measurement results

Both tools MUST report the install stage and each model's availability once at the top level. Later measurements refresh that snapshot. Send no progress notifications after a call ends.

| State | What the caller sees | Next step |
| --- | --- | --- |
| Setup skipped | Reason and available metrics. | Enable setup or install manually. |
| Installing | Current stage and available metrics. | Measure again later. |
| Failed or interrupted | Cause and available metrics. | Run the manual recovery command from the result. |
| Ready | Metrics from the models now available. | Resume normal measurement. |

For skipped, failed or interrupted setup of a managed Sidecar, both tools MUST return a copyable `sesame-street-reader sidecar install` command. Use the absolute path of the running executable, including inside MCPB. A shell may lack that binary or find another installation.

Quote the executable for the platform shell. On Windows, include the PowerShell call operator `&`. The command MUST target the same Sidecar root as the server. Include `--dir` with the quoted root when shell defaults could differ.

Failure or interruption MUST block automatic retries, even in `always` mode. Recheck the models on later calls so a successful manual repair clears the failure.

Missing models alone MUST NOT produce `isError`. Mark only dependent metrics `unavailable` and give the reason. Keep all seven Go metrics. If only GLiNER is missing, keep the spaCy metrics too.

### Tool annotations

Set `title` to “Measure Document” for `measure_document` and “Measure Sections” for `measure_sections`. Both tools MUST set `destructiveHint: false` in every mode. Neither edits the Document.

Both tools MUST use the effective mode for the remaining hints.

- `ask` and `always` require `readOnlyHint: false`, `openWorldHint: true` and `idempotentHint: false`. Calls may prompt or start setup.
- `never` requires `readOnlyHint: true`, `openWorldHint: false` and `idempotentHint: true`.
