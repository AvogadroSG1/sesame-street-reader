# Workflow delivery to clients without the Skills extension

- Type: grilling
- Status: resolved
- Blocked by: none
- Beads: `ssr-7yr.9`

## Question

How does a host without the Skills extension get the writer workflow?

Compare MCP prompts, resources, server instructions and a tool. Decide how much Mermaid guidance to include.

## Answer

The server MUST list `read_workflow` alongside the [five existing tools](07-workflow-tool-list.md) on every host. This sixth tool is read-only.

### Discovery

Keep the Skills extension and its `skill://` resources. Omit MCP prompts. [Client support varies](02-client-skills-support.md), and some hosts expose only tools.

- Server instructions MUST name `read_workflow` in the first 512 characters. Use it only for guidance the agent lacks.
- Tool descriptions MUST point to `read_workflow` without giving orders. The [draft](12-tool-descriptions-draft.md) owns the wording.

### Reading guidance

The optional `file` string MUST match an index key exactly. Each key starts with the skill name. The index lists `SKILL.md` and Markdown references for the writer and all four Mermaid skills.

| Call | Result |
| --- | --- |
| `read_workflow()` | `cognitive-load-writer/SKILL.md` and the full index. |
| `read_workflow(file="mermaid-base/SKILL.md")` | The requested file without the index. |
| Any unlisted key, including `file=""` | `isError: true` with a hint to omit `file` and retry with a listed key. |

The tool MUST NOT open host files, return scripts or run them.

### Result format

Follow the [JSON output rules](05-tool-design-guidance.md). Each success MUST return `structuredContent` matching `outputSchema` and a text copy of the same JSON.

- `file` is the exact key of the returned file.
- `content` is the Markdown string. After JSON decoding, its UTF-8 bytes MUST match `resources/read` for `skill://<file>`.
- `index` is an array of all keys. Include it only when the caller omits `file`.
- `mermaid_guidance` is a string with the rules below, even on direct file reads.

The bundle fixes the maximum result size. The [byte cap](07-workflow-tool-list.md) does not apply. The server MUST NOT truncate the file or index.

### Mermaid validation

`mermaid_guidance` MUST convey both rules even when the host hides server instructions.

- Reading Markdown grants no permissions and activates no skill. If the host lacks `mermaid-diagram-builder`, follow [Path B](../../../../skills/cognitive-load-writer/references/diagram-rewrites.md#4-path-b-mermaid-skills-are-not-available-ask-first-fallback). Ask which format to use unless the user already chose one.
- If no validator is approved, the agent MUST use the Quick Validation Checklist in `mermaid-base/SKILL.md` for Mermaid diagrams. It MUST report the manual check and say it skipped automated validation.

For native hosts that skip `read_workflow`, see [Mermaid validation when a native host denies execution](15-native-mermaid-validation.md).
