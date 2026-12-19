# Draft tool descriptions and server instructions

- Type: prototype
- Status: resolved
- Blocked by: 07, 09, 10
- Beads: `ssr-7yr.12`

## Question

What do the tool descriptions, parameter descriptions, and server instructions say, word for word? A consuming agent must pick the right tool and follow the writer workflow. Produce a rough draft to react to.

Describe [model auto-install](10-auto-install-consent.md) for both measure tools. Disclose possible downloads and disk writes in the applicable modes. Explain partial results and manual recovery.

Include the [workflow fallback](09-fallback-without-skills-extension.md). Show how an agent discovers `read_workflow` when the host hides server instructions.

## Answer

### Server instructions

The server MUST return the same `instructions` string on `server/discover` and legacy `initialize` responses.

Use the opening below, then one space and the [approved Mermaid guidance](15-native-mermaid-validation.md#answer).

> Use read_workflow only for guidance you lack. Before drafting, check the destination with list_target_values and list_vocabulary_sets. For existing Markdown, start with measure_document. Use its Section positions with measure_sections to inspect hotspots. After editing, measure again. Treat Target Values as diagnostic. If update_target_values is unavailable, report that limitation instead of writing through the CLI.

### Result limits in descriptions

Append this sentence with one leading space to each complete measurement and configuration description. Exclude `read_workflow`.

> The result limit is 64 KiB, including a text copy of at most 20 KiB.

### Measurement descriptions

For each measurement tool, join its opening, the active mode and the shared ending with one space. The field names below are literal. Each field’s description starts after the dash.

**`measure_document` opening**

> Measure cognitive load across a Markdown Document. Returns Document metrics, signed differences from Target Values and a page of the Section index. next_index_start gives the next page’s index_start when more rows remain. measure_sections provides Prose Block detail. read_workflow explains how to interpret the results.

**`measure_sections` opening**

> Re-measure the supplied Markdown for selected Sections. Returns whole Sections in request order with Prose Block metrics and line numbers. Reports all omitted positions on partial success. Returns an error if the first Section or the omission report cannot fit. measure_document provides the index. read_workflow covers revision techniques.

**Active mode**

- `ask` — Only user approval via a host prompt allows background downloads and disk writes of several GB.
- `always` — Setup automatically downloads and saves several GB of missing models in the background.
- `never` — Offline measurement. Automatic setup is disabled.

**Shared ending**

> Leaves the Document unchanged. Returns available metrics immediately, with setup stage and reasons for gaps. Manual setup or retry uses sesame-street-reader sidecar install. The result supplies the full command when needed.

**Parameters on both tools**

- `path` — Markdown file to measure. Exactly one of path or text is required.
- `text` — Inline Markdown to measure instead of a file. Exactly one of text or path is required.
- `directory` — Optional folder for inline text only. Invalid with path. It selects the project settings and Vocabulary Sets. Omission uses only User Preferences and the user’s Vocabulary Sets.

**Additional parameter on `measure_document`**

- `index_start` — Zero-based Section position where this page begins. Defaults to zero. Rankings cover the full Document on every page.

**Additional parameters on `measure_sections`**

- `sections` — Required list of zero-based positions or heading strings from the current Document. Both can appear together. Ambiguous headings return an error with matching positions when they fit.
- `include_text` — Include Sentence text in each Prose Block. Defaults to false.

### `list_target_values`

> List effective Target Values for a file or directory and the source of each value. Returns the complete list or a size error. Leaves preferences unchanged. update_target_values edits them. read_workflow explains how to interpret targets.

- `path` — Required file or directory whose location determines which Target Values apply.

### `list_vocabulary_sets`

> List the active Vocabulary Sets for a directory. Returns the complete list or a size error. Leaves vocabulary unchanged. read_workflow explains how to preserve Immutable Terms.

- `directory` — Required directory where the Document lives or will be written.

### `update_target_values`

> Set or remove Target Values in one preferences file. Creates the file if missing and returns the resulting Target Values. A size error leaves the file unchanged or absent. At least one key is required. A key cannot appear in both set and unset. list_target_values shows effective values without writing. read_workflow covers preference changes.

- `scope` — Required destination. user selects User Preferences. project selects one Project Config.
- `directory` — Directory containing the Project Config. Required for project and omitted for user.
- `set` — Map of metric keys to numeric Target Values, such as mean_sentence_length set to 15. Defaults to an empty map.
- `unset` — List of metric keys to remove from this scope. Inherited values may become effective again. Defaults to an empty list.

### `read_workflow`

> Read bundled Markdown guidance for cognitive-load writing and Mermaid diagrams. With no arguments, returns the writer skill and the full file index. An exact key returns one file without the index. Both forms include Mermaid guidance. Reads no host files and runs no scripts.

- `file` — Optional exact index key, such as mermaid-base/SKILL.md. Omission returns cognitive-load-writer/SKILL.md and the index. Empty or unlisted keys are invalid.

### Discovery with instructions hidden

A host shows only the tools. An agent reviewing a draft sees `read_workflow` in the description of `measure_document`. If it lacks guidance, `read_workflow()` supplies the writer skill and index. The agent can then request `cognitive-load-writer/references/measure-with-mcp.md` by its exact key.

The [workflow fallback](09-fallback-without-skills-extension.md) still applies. Reading the guidance grants no permission to run scripts.
