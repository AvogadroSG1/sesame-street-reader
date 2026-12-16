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

The optional `file` string selects one entry in an index of bundled Markdown. Each key starts with the skill name.

| Call | Result |
| --- | --- |
| `read_workflow()` | The writer’s `SKILL.md` and the full index. |
| `read_workflow(file="mermaid-base/SKILL.md")` | Only the requested file, unchanged. |
| Any unlisted key | `isError: true` with a hint to omit `file` and retry with a listed key. |

The index covers `SKILL.md` and Markdown references for `cognitive-load-writer` and all four Mermaid skills.
The tool MUST return the same bytes as the corresponding resource. It MUST match keys exactly and MUST NOT open host files.

### Mermaid validation

Reading guidance grants no permissions and activates no skill. The tool MUST NOT return or run scripts.

Without an approved validator, the agent MUST use the quick checklist in `mermaid-base/SKILL.md`. It MUST report the manual check and say it skipped automated validation.
