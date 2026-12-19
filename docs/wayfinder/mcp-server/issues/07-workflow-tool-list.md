# Workflow tool list and input shape

- Type: grilling
- Status: resolved
- Blocked by: none
- Beads: `ssr-7yr.7`

## Question

Which workflow tools does the server expose, and what does each take and return? Decide the tool names. Decide whether a document arrives as a file path, inline text, or both. Decide how large cogload JSON is trimmed for an agent's context. Decide whether preferences and vocabulary writes are tools.

## Answer

Peter chose five tools for measurement and configuration on 2026-12-15. [Workflow delivery to clients without the Skills extension](09-fallback-without-skills-extension.md) adds a sixth.

| Tool | Kind | Returns |
| --- | --- | --- |
| `measure_document` | Depends on install mode | Document-level metrics, target diffs, model availability, and a compact Section index. |
| `measure_sections` | Depends on install mode | Every Prose Block in the requested Sections. |
| `list_target_values` | Read | The effective Target Values for a path, with each winning source. |
| `list_vocabulary_sets` | Read | The active Vocabulary Sets for an explicit directory. |
| `update_target_values` | Write | The Target Values after the change. |

```mermaid
flowchart LR
    A[measure_document] -->|Section positions| B[measure_sections]
    C[list_target_values] -.->|before drafting| A
    D[list_vocabulary_sets] -.->|before drafting| A
    B -->|edit, then re-measure| A
```

**Input shape.**

- Both measure tools take exactly one of `path` or `text`. Sending both, or neither, is an `isError` result.
- With `text`, an optional `directory` picks the folder cascade. Without it, only User Preferences and the user's Vocabulary Sets apply.
- Pairing `directory` with `path` MUST return `isError: true` before measurement or model setup.
- The protocol is stateless. Each call re-measures, so `measure_sections` resends the same `path` or `text`.

**Section index.** `measure_document` returns one short row per Section across [index pages](18-result-size-limits.md#page-the-section-index).

- Each row holds the zero-based position, the heading, and the Sentence count.
- A row also carries a metric when the Section ranks in that metric's top three.
- With a Target Value, the rank is by absolute difference, and the row shows the signed difference.
- Without one, the rank is by raw value.
- The result states which rule applied. A Target Value stays diagnostic, with no pass or fail.

**Section detail.** `measure_sections` takes a list of positions, headings, or both.

- A heading that matches several Sections is an `isError` result. List all matching positions if they fit. Otherwise point to numeric positions in the index.
- Prose Blocks carry line numbers and metrics. Sentence text appears only with `include_text: true`.
- Model unavailability is stated once at the top, not once per metric.

**Size caps.** All five tools follow the [result size limits](18-result-size-limits.md). [`read_workflow`](09-fallback-without-skills-extension.md) serves bounded files in full.

- `measure_sections` returns whole Sections in request order until the budget is spent.
- It then lists the positions left out, as "showing N of M Sections".
- A Section is never cut in half.

**Writes.** Only `update_target_values` changes Target Values.

- It takes a required scope: User Preferences, or one Project Config directory.
- It takes a map of Target Values to set and a list of keys to unset.
- The tool MUST return `isError: true` with a correction hint if both collections are empty or a key appears in both.
- Validate the whole request and check the full result size before writing. A size error leaves the file unchanged or absent.

**Left out.**

- No tool serves the Simple Readability Metrics.
- No tool writes a Vocabulary Set. Those stay hand-edited, and `vocabulary init` stays CLI-only.
- No separate tool installs the Sidecar. [Auto-install consent](10-auto-install-consent.md) controls when measurement can write files and use the network.

**Evidence.** Full `cogload --json` output is five to nine times the Document size. `README.md` is 11 KB and yields 95 KB of JSON.
