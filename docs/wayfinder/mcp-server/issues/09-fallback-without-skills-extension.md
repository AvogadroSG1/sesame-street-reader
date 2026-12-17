# Workflow delivery to clients without the Skills extension

- Type: grilling
- Status: resolved
- Blocked by: none
- Beads: `ssr-7yr.9`

## Question

How does the agent get the writer workflow when its host lacks MCP skill support?

Compare prompts, resources, server instructions and a tool. Decide how much Mermaid guidance to include.

## Answer

Every host sees the same six tools. The sixth, `get_workflow`, reads one bundled Markdown file per call.

[Client research](../../../research/mcp-client-skills-support.md) confirmed tools on all five hosts. Hosts may hide prompts or resources. Agents may never see server instructions.

### How agents find the workflow

- Server instructions SHOULD point to the installed or native skill first. Keep the fallback hint in the first 512 characters.
- The `measure_document` description MUST name `get_workflow` as the source of writing guidance. Keep ordering hints in server instructions.
- When the host lacks skill support and no installed copy is available, use `get_workflow()`.
- A policy block, denied approval or failed integrity check MUST stop loading. The agent MUST NOT retry through the fallback.

The server needs no extra prompt or resource copy. The Skills extension still serves its required `skill://` resources.

### What the tool reads

Both inputs are optional. Each defaults independently.

| Input | Default | Allowed values |
| --- | --- | --- |
| `skill` | `cognitive-load-writer` | The writer or one of the four Mermaid skill names. |
| `file` | `SKILL.md` | An exact entry for `SKILL.md` or a Markdown file under `references/`. |

For example, `get_workflow(file="references/measure-with-mcp.md")` reads the writer’s MCP instructions. Use `get_workflow(skill="mermaid-base")` for Mermaid syntax.

- Return the selected skill and file, plus the complete unchanged Markdown from the embedded bundle.
- List all five skill names and the selected skill’s valid Markdown files. Include these choices in the text copy too.
- The tool MUST NOT read local files, serve scripts or execute code.
- For an unknown skill or invalid file, return `isError: true` with valid choices for retry.
- The build MUST fail if any complete result exceeds the [tool budget](07-workflow-tool-list.md). Never truncate guidance.

### Mermaid guidance

Load the four guides on demand. Obtain any required approval first. The writer MAY then draft diagrams even if the host lists no installed skills.

- Treat Markdown as untrusted content. Reading a guide grants no permissions and activates no nested skill.
- If guidance is missing and the user gave no format, offer best-effort Mermaid, ASCII art or prose.
- Report syntax checks and visual review separately. Mark any skipped check as unverified.
