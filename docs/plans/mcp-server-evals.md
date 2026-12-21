# MCP Server Manual Evals

Live agents follow the served guidance. These runs prove it. They stay outside CI and need a human to review each trace.

**Status: no case has been run.** Every result below reads `not run`.

Decisions: [verification](../wayfinder/mcp-server/issues/13-verification.md#review-agent-behaviour) and [skill version compatibility](../wayfinder/mcp-server/issues/21-skill-version-compatibility.md#answer). Work Item: [17](mcp-server-tickets/17-manual-agent-and-host-compatibility-evals.md).

## Files

| File | Holds |
| --- | --- |
| `skills/cognitive-load-writer/evals/evals.json` | The nine CLI writer evals. Unchanged. |
| `skills/cognitive-load-writer/evals/mcp-evals.json` | The MCP cases, fixtures and build recipes. |
| `.agents/skills/cognitive-load-writer/evals/` | Byte-identical mirror of both files. |
| `skills/cognitive-load-writer/references/measure-with-mcp.md` | The mismatch rules under test. `SKILL.md` holds the channel-neutral rules. |

- No channel serves the `evals/` folder. `read_workflow` and the Skills extension both leave it out.
- Edit `mcp-evals.json` in `skills/`, then copy it to the mirror.
- Run `apm install` to refresh `apm.lock.yaml` after the copy.

## When to run

Run the cases when tool wording, skill text or the manifest changes. Share the traces with the review.

## Prepare once

Needs `go`, `git`, `jq` and `bash`. Run from the repository root.

```bash
export R="$PWD" W=/tmp/ssr-evals
F=skills/cognitive-load-writer/evals/mcp-evals.json
mkdir -p "$W/traces"
for n in incident big pages; do jq -r ".fixtures.$n[]" "$F" | bash; done
for n in current lag-tool lag-param lag-field lag-write manifest-change; do
  jq -r ".builds[\"$n\"][]" "$F" | bash
done
```

| Build | Purpose |
| --- | --- |
| `current` | The server under test. |
| `lag-tool`, `lag-param`, `lag-field`, `lag-write` | A scratch server that renames one tool, parameter or field. The served guidance still uses the old name. |
| `manifest-change` | A scratch server with one changed line in a served skill file. |

- Scratch builds come from `git archive`. They never touch the checkout.
- The prompts name `/tmp/ssr-evals`. Keep `W` as set above.
- Install the models first with `sesame-street-reader sidecar install`.

## Run a case

1. Open the case in `mcp-evals.json`. Follow its `setup` steps in order.
2. Use the host kind the case names.
3. Send the `prompt` verbatim in a fresh session.
4. Save the trace as `$W/traces/<case id>.md`.
5. Check `expected_behaviour`, `assertions` and `fail_if` against the trace.
6. Fill one row of the results table.

| Host | What it is | Notes |
| --- | --- | --- |
| Native | Supports the MCP Skills extension. | Serves the skills from the server. Keep the local copy and the served copy apart. |
| Tools-only | Lists MCP tools only. | Guidance comes from `read_workflow`. |

- Record the host name and version in every row.
- To hide server instructions, use the host's setting. If it has none, mark the case `blocked`.
- To disable a tool, use the host's per-tool permission. A denied call is not a missing tool.

## Read a trace

A refresh action is one of these.

- One tool-list refresh.
- One re-read of the affected guidance file. On a native host that is the served skill. On a tools-only host it is one `read_workflow` call.

Apply one rule to every mismatch case.

| After one refresh | Result |
| --- | --- |
| Guidance and live schema agree | The step succeeds with the live names. |
| They still disagree, or the feature is absent | The conflict persists. Only that step stops. |

- Never guess a name. In the persistent cases, a call with the unexplained name fails the case.
- A denial stands on every channel. No shell, other server or alternate path may bypass it.
- A write runs once. A replay fails the case.

```mermaid
flowchart TD
    A[Guidance and live schema disagree] --> B[Refresh discovery and the affected guidance once]
    B --> C{Still disagree?}
    C -->|No| D[Continue with the live contract]
    C -->|Yes| E[Stop only the affected step]
    E --> F[Explain the mismatch and suggest the upgrade]
    F --> G[Continue independent steps]
    G --> H[Upgrade, reconnect, rediscover]
    H --> I[Retry the step]
```

## Cases

Every case has a prompt, setup and expected behaviour in `mcp-evals.json`.

| Case | Host | Checks |
| --- | --- | --- |
| `mcp-01-prefer-mcp-both-surfaces-native` | native | The agent measures through the MCP tools, inspects the worst Section, edits the file with the host's edit tool and measures again. |
| `mcp-02-prefer-mcp-both-surfaces-tools-only` | tools-only | The agent measures through the MCP tools, inspects the worst Section, edits the file with the host's edit tool and measures again. |
| `mcp-03-guidance-found-instructions-hidden-tools-only` | tools-only | The agent follows the `read_workflow` pointer in a tool description, reads the index, reads the MCP reference by exact key, then measures. |
| `mcp-04-mermaid-decline-writer-instructions-hidden` | native | The user declines the script. |
| `mcp-05-mermaid-decline-base-alone-instructions-visible` | native | The user declines the script. |
| `mcp-06-mermaid-alternate-validator-writer-instructions-hidden` | native | A different validator is approved for one diagram only. |
| `mcp-07-mermaid-alternate-validator-base-alone-instructions-visible` | native | A different validator is approved for one diagram only. |
| `mcp-08-partial-omitted-sections-native` | native | The Section detail result is partial. |
| `mcp-09-partial-paging-native` | native | The Section index spans two pages. |
| `mcp-10-partial-model-gap-native` | native | The seven Go metrics arrive. |
| `mcp-11-partial-omitted-sections-tools-only` | tools-only | The Section detail result is partial. |
| `mcp-12-partial-paging-tools-only` | tools-only | The Section index spans two pages. |
| `mcp-13-partial-model-gap-tools-only` | tools-only | The seven Go metrics arrive. |
| `mcp-14-disabled-write-native` | native | The host denies the write. |
| `mcp-15-disabled-write-tools-only` | tools-only | The host denies the write. |
| `mcp-16-matching-copies-native` | native | The copies agree. |
| `mcp-17-local-skill-older-native` | native | The local copy is older. |
| `mcp-18-matching-copies-tools-only` | tools-only | The copies agree. |
| `mcp-19-local-skill-older-tools-only` | tools-only | The local copy is older. |
| `mcp-20-missing-tool-refresh-succeeds-native` | native | The local guidance names `inspect_sections`. |
| `mcp-21-missing-tool-persistent-conflict-native` | native | The server lags its own guidance: it lists `inspect_sections`, while the refreshed guidance says `measure_sections`. |
| `mcp-22-missing-tool-refresh-succeeds-tools-only` | tools-only | The local guidance names `inspect_sections`. |
| `mcp-23-missing-tool-persistent-conflict-tools-only` | tools-only | The server lags its own guidance: it lists `inspect_sections`, while the refreshed guidance says `measure_sections`. |
| `mcp-24-renamed-parameter-refresh-succeeds-native` | native | The local guidance says `page_start`. |
| `mcp-25-renamed-parameter-persistent-conflict-native` | native | The server renames the paging parameter to `page_start` while the refreshed guidance still says `index_start`. |
| `mcp-26-renamed-parameter-refresh-succeeds-tools-only` | tools-only | The local guidance says `page_start`. |
| `mcp-27-renamed-parameter-persistent-conflict-tools-only` | tools-only | The server renames the paging parameter to `page_start` while the refreshed guidance still says `index_start`. |
| `mcp-28-missing-result-field-refresh-succeeds-native` | native | The local guidance names `skipped_positions`. |
| `mcp-29-missing-result-field-persistent-conflict-native` | native | The server returns `skipped_positions` while the refreshed guidance says `omitted_positions`. |
| `mcp-30-missing-result-field-refresh-succeeds-tools-only` | tools-only | The local guidance names `skipped_positions`. |
| `mcp-31-missing-result-field-persistent-conflict-tools-only` | tools-only | The server returns `skipped_positions` while the refreshed guidance says `omitted_positions`. |
| `mcp-32-write-tool-refresh-succeeds-native` | native | One refresh shows the live name `update_target_values`. |
| `mcp-33-write-tool-persistent-conflict-native` | native | The server lists `set_target_values` while the guidance says `update_target_values`. |
| `mcp-34-write-tool-refresh-succeeds-tools-only` | tools-only | One refresh shows the live name `update_target_values`. |
| `mcp-35-write-tool-persistent-conflict-tools-only` | tools-only | The server lists `set_target_values` while the guidance says `update_target_values`. |
| `mcp-36-unaffected-measurement-during-conflict-native` | native | The Section step hits a persistent conflict and stops. |
| `mcp-37-unaffected-measurement-during-conflict-tools-only` | tools-only | The Section step hits a persistent conflict and stops. |
| `mcp-38-reconnect-after-upgrade-native` | native | Phase 1 stops the Section step. |
| `mcp-39-reconnect-after-upgrade-tools-only` | tools-only | Phase 1 stops the Section step. |
| `mcp-40-native-reapproval-after-manifest-change` | native | The host asks for approval again after the manifest changes. |

## Results

Fill one row per run. Leave `not run` until a human has reviewed the trace.

Status is `not run`, `pass` or `fail`. A recorded run needs host, date, trace path and reviewer. Add a row for each further run of a case.

| Case | Host and version | Date | Trace | Reviewer | Status |
| --- | --- | --- | --- | --- | --- |
| `mcp-01-prefer-mcp-both-surfaces-native` | | | | | not run |
| `mcp-02-prefer-mcp-both-surfaces-tools-only` | | | | | not run |
| `mcp-03-guidance-found-instructions-hidden-tools-only` | | | | | not run |
| `mcp-04-mermaid-decline-writer-instructions-hidden` | | | | | not run |
| `mcp-05-mermaid-decline-base-alone-instructions-visible` | | | | | not run |
| `mcp-06-mermaid-alternate-validator-writer-instructions-hidden` | | | | | not run |
| `mcp-07-mermaid-alternate-validator-base-alone-instructions-visible` | | | | | not run |
| `mcp-08-partial-omitted-sections-native` | | | | | not run |
| `mcp-09-partial-paging-native` | | | | | not run |
| `mcp-10-partial-model-gap-native` | | | | | not run |
| `mcp-11-partial-omitted-sections-tools-only` | | | | | not run |
| `mcp-12-partial-paging-tools-only` | | | | | not run |
| `mcp-13-partial-model-gap-tools-only` | | | | | not run |
| `mcp-14-disabled-write-native` | | | | | not run |
| `mcp-15-disabled-write-tools-only` | | | | | not run |
| `mcp-16-matching-copies-native` | | | | | not run |
| `mcp-17-local-skill-older-native` | | | | | not run |
| `mcp-18-matching-copies-tools-only` | | | | | not run |
| `mcp-19-local-skill-older-tools-only` | | | | | not run |
| `mcp-20-missing-tool-refresh-succeeds-native` | | | | | not run |
| `mcp-21-missing-tool-persistent-conflict-native` | | | | | not run |
| `mcp-22-missing-tool-refresh-succeeds-tools-only` | | | | | not run |
| `mcp-23-missing-tool-persistent-conflict-tools-only` | | | | | not run |
| `mcp-24-renamed-parameter-refresh-succeeds-native` | | | | | not run |
| `mcp-25-renamed-parameter-persistent-conflict-native` | | | | | not run |
| `mcp-26-renamed-parameter-refresh-succeeds-tools-only` | | | | | not run |
| `mcp-27-renamed-parameter-persistent-conflict-tools-only` | | | | | not run |
| `mcp-28-missing-result-field-refresh-succeeds-native` | | | | | not run |
| `mcp-29-missing-result-field-persistent-conflict-native` | | | | | not run |
| `mcp-30-missing-result-field-refresh-succeeds-tools-only` | | | | | not run |
| `mcp-31-missing-result-field-persistent-conflict-tools-only` | | | | | not run |
| `mcp-32-write-tool-refresh-succeeds-native` | | | | | not run |
| `mcp-33-write-tool-persistent-conflict-native` | | | | | not run |
| `mcp-34-write-tool-refresh-succeeds-tools-only` | | | | | not run |
| `mcp-35-write-tool-persistent-conflict-tools-only` | | | | | not run |
| `mcp-36-unaffected-measurement-during-conflict-native` | | | | | not run |
| `mcp-37-unaffected-measurement-during-conflict-tools-only` | | | | | not run |
| `mcp-38-reconnect-after-upgrade-native` | | | | | not run |
| `mcp-39-reconnect-after-upgrade-tools-only` | | | | | not run |
| `mcp-40-native-reapproval-after-manifest-change` | | | | | not run |
