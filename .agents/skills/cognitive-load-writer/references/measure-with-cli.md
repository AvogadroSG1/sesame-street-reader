# Measure with the CLI

Use this file when the `measure_document` tool is not available and you may run the `sesame-street-reader` CLI. Follow `SKILL.md` for the workflow. This file owns the commands, payload paths, flags, and warnings.

## Commands

| Command | Use it to |
| --- | --- |
| `sesame-street-reader cogload --json <file>` | Measure a Document as JSON. |
| `sesame-street-reader preferences list --json <path>` | List the effective Target Values for a folder or file. |
| `sesame-street-reader preferences init` | Create a preferences file. |
| `sesame-street-reader preferences set` | Set Target Values in one scope. |
| `sesame-street-reader preferences unset` | Remove Target Values from one scope. |
| `sesame-street-reader vocabulary list --json` | List the active Vocabulary Sets. |
| `sesame-street-reader vocabulary init` | Create a Vocabulary Set template. |
| `sesame-street-reader analyze <file>` | Report Simple Readability Metrics. |

Run `analyze` only when the user asks for `textstat` formulas. Run `vocabulary init` only on a user request.

## Measure the Baseline

For Modes 1 and 2, measure the existing file:

```bash
sesame-street-reader cogload --json path/to/doc.md
```

Read active `user`/`repo` paths from `vocabulary.sets` and targets from `preferences.files` and `preferences.targets` in that JSON. Skip redundant vocabulary and preferences lists.

For Modes 3 and 4, discover settings before drafting. Run `sesame-street-reader preferences list --json <dest-dir-or-existing-ancestor>`, defaulting to `.`. Run `sesame-street-reader vocabulary list --json` with that existing destination directory as the working directory. Read its active `user`/`repo` paths.

## Use a Temporary Copy

`cogload --json` uses the measured file's own folder cascade for `.targets`. Use those diffs directly only when the file sits in the destination cascade.

- For Mode 3 or an external scratch file, measure a temporary copy in the destination folder and delete it afterward.
- Alternatively, compare raw scores against `preferences list --json <dest-dir-or-existing-ancestor>`.
- `cogload` also loads repo Vocabulary Sets from the measured file's directory. A `/tmp` file skips destination Project Config. Compare external scratch scores only when effective Vocabulary Sets match.

## Handle Warnings and Errors

- **`preferences list` exits `1`:** Stop and quote the CLI error and file paths verbatim. Leave broken files untouched until the user asks for a fix.
- **`cogload` warns on stderr (`warning: ignoring metric preferences:`):** Quote the warning and file paths verbatim. Report the available metrics without targets. Never invent a source or diff from an empty `preferences` payload.
- **`sesame-street-reader` is missing from `PATH`:** Tell the user clearly. Mention `brew install`, Windows `install.ps1` or Scoop, `mise run install`, or `go install` if relevant. Offer qualitative editing principles without tool scores.

## Where to Look in the JSON

| Granularity | JSON paths |
| --- | --- |
| **Document extremes** | `document.max_sentence_length`, `document.paragraph_length.max`, `document.clauses_per_t_unit.densest`, `document.nominalization_density.top` and `.densest_block`, `document.requirement_action_density.densest`, `document.list_as_prose.densest`, `document.entity_layer_churn.densest_entities_block` and `.most_transitions_block`, `document.prose_comparison.densest_block` and `.densest_section`, `document.diagrammable_prose.densest_block` and `.densest_section`. |
| **Section level** | `sections[]`: `mean_sentence_length`, `flesch_kincaid_grade`, `mtld`, `mean_t_unit_length`, `clauses_per_t_unit`, `list_as_prose`, `entity_layer_churn`, `prose_comparison`, `tables`, `diagrammable_prose`, `diagrams`. |
| **Prose Block & Sentence** | `blocks[]` and `blocks[].sentences[]`. |

Target diffs sit under `document.targets.<key>.diff`. Section, block, and sentence spans carry their own `targets`. `references/targets-and-preferences.md` lists which spans expose which keys.

## Verify the Revision

Save the revised Markdown and run `sesame-street-reader cogload --json` again. For a chat draft, use the temporary-copy rule above. Measurements and float diffs follow the CLI `--precision` flag.

## Write Target Values

Run a write only on a direct request. Confirm the scope first.

| Scope | Command |
| --- | --- |
| User Preferences | `sesame-street-reader preferences set --user <key=value>...` |
| One Project Config | `sesame-street-reader preferences set --dir <existing-folder> <key=value>...` |

Use `sesame-street-reader preferences unset --user <key>` or `--dir <existing-folder> <key>` to remove a key. Use `sesame-street-reader preferences list --user --json` to read only User Preferences.

The CLI is the origin of this file. If an MCP surface is present, follow `references/measure-with-mcp.md` instead. A denial stands on every channel. Never use the CLI to bypass a disabled MCP write.
