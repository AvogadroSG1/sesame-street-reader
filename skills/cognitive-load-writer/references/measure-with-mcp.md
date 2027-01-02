# Measure with the MCP Tools

Use this file when the `measure_document` tool is available. The connected server governs every call. Follow `SKILL.md` for the workflow. This file owns the tool names and results.

## Tools

| Tool | Use it to |
| --- | --- |
| `measure_document` | Measure a Markdown Document. Returns Document metrics, signed differences from Target Values, and a page of the Section index. |
| `measure_sections` | Re-measure selected Sections with Prose Block detail and line numbers. |
| `list_target_values` | List the effective Target Values for a file or directory and the source of each. |
| `list_vocabulary_sets` | List the active Vocabulary Sets for a directory. |
| `update_target_values` | Set or remove Target Values in User Preferences or one Project Config. |
| `read_workflow` | Read bundled guidance by exact key. Needed only when a guidance file is missing. |
| `start_tuning_session` | Open the Maple Library sample in a local browser after the reader opts in. |
| `await_tuning_action` | Wait for a browser rewrite request. Returns the untouched Original and the reader's goals. |
| `publish_tuning_try` | Measure the agent's proposed rewrite. The page shows the full result and its scores. |

## Choose the Input

| Need | Pass |
| --- | --- |
| Measure a file | `path`. |
| Measure a draft in chat | `text`, with `directory` set to the destination folder. |

- Pass exactly one of `path` or `text`.
- `directory` applies to `text` only. It selects the Project Config and Vocabulary Sets of that folder.
- Without `directory`, only User Preferences and the user's Vocabulary Sets apply.
- `text` with `directory` replaces the temporary copy that the CLI needs. Leave no scratch file.
- The server reads only inside its Folder Grants. If a path is denied, the denial stands. Use `text` only for Markdown the user supplies in the conversation themselves. Never read the denied file through another tool, server, or path.

## Run the Workflow

1. **Discover settings.** Call `list_target_values` with the destination file or folder. Call `list_vocabulary_sets` with the destination directory. Do this before drafting in Modes 3 and 4.
2. **Measure the baseline.** Call `measure_document`. Read the Document metrics and the Section index.
3. **Page the index.** When the result has `next_index_start`, pass it as `index_start` with the same source. Restart at zero if the Document, settings, or models change.
4. **Inspect hotspots.** Call `measure_sections` with Section positions or exact headings from the index. Use `include_text` only when you need Sentence text.
5. **Edit, then measure again.** Compare against the baseline. Stop after 2–3 passes.

Read results this way.

| Field | Meaning |
| --- | --- |
| `document` | The same values the CLI prints under `document`. |
| `section_count`, `sections` | The Section index. Each row has `position`, `heading`, `sentences`, and `ranked` metrics. |
| `ranked` | The metrics where a Section is among the top three. `diff` is signed from the Target Value. |
| `omitted_positions`, `summary` | Sections a partial `measure_sections` result left out. Resend them as `sections`. |
| `notices`, `boundary_notices` | Ignored preferences, or a search that a Folder Grant ended early. Quote them. |

- A Target Value is diagnostic. There is no pass or fail.
- A metric with `"status": "unavailable"` keeps its `reason`. Quote it. Never estimate the score.
- A size error names its recovery. Follow its hint, such as a smaller excerpt or `include_text: false`.

## Write Target Values

Call `update_target_values` only on a direct request. Confirm the scope first.

| Scope | Arguments |
| --- | --- |
| User Preferences | `scope: "user"`. |
| One Project Config | `scope: "project"` and `directory`. |

Use `set` for keys and numbers. Use `unset` for keys to remove. Pass at least one key, and never the same key in both.

If the host disables `update_target_values`, report the write as unavailable. Do not route the write through the CLI. A denial stands on every channel.

## Handle CLI-Only Steps

Two steps have no tool. Run each only with a shell and a user request.

| Step | Command |
| --- | --- |
| Simple Readability Metrics | `sesame-street-reader analyze <file>` |
| Create a Vocabulary Set template | `sesame-street-reader vocabulary init` |

Without a shell, say the step is CLI-only. Do not look for another route.

Manual model setup also uses a command. The measurement result supplies its full text, which starts with `sesame-street-reader sidecar install`. Run it only with a shell and a user request.

## Check Compatibility

The connected server governs MCP calls. Check the live tool names, input parameters and result schemas before each step. A matching name alone proves nothing. Apply this check even when the local skill is newer.

| Situation | Use | Upgrade guidance |
| --- | --- | --- |
| Copies agree | The connected server's contract. | No upgrade or extra read needed. |
| Local skill is older | The connected server's guidance. | Refresh the local skill through its original installation channel. |
| Server is older | Only the features it advertises. | Upgrade the registered CLI or replace the bundle for missing features. |
| No MCP surface | The permitted local CLI workflow. | Report missing CLI dependencies. |

On a tools-only host, use `read_workflow` on the same server for missing guidance. Use only exact keys from its index.

### Handle a Mismatch

1. Refresh discovery and the affected guidance once. Never guess parameter names or replay a write.
2. If the conflict persists, stop only the affected step. Explain the mismatch and suggest the relevant upgrade. Continue independent work.
3. After an upgrade, reconnect and rediscover before you try the step again.

An explicit denial always stands. Never switch to a shell, another server, or an alternate file path to bypass it. Keep the Mermaid approval rules in `diagram-rewrites.md`.
