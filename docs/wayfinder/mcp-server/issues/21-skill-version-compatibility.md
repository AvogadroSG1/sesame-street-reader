# Skill version compatibility

- Type: grilling
- Status: resolved
- Blocked by: 08, 09
- Beads: none

## Question

How should a host handle different versions of the same skill from `apm` and MCP?

- Keep the [single source for both channels](08-served-skill-tools-or-cli.md). Cover an older local copy and an older server.
- Decide how the agent detects incompatible guidance and which copy it follows. Include hosts that expose only [`read_workflow`](09-fallback-without-skills-extension.md).
- Specify how to handle missing tools or changed parameters without bypassing access or execution controls.
- Define upgrade guidance and tests for matching and mismatched versions.

## Answer

The connected server governs MCP calls. The local `apm` copy guides CLI use. Keep [one source per release](08-served-skill-tools-or-cli.md#answer). Do not add a workflow version field.

### Choose guidance

The agent MUST check the live tool names, input parameters and result schemas. Apply this rule even when the local skill is newer. A matching name alone proves nothing about compatibility.

| Situation | Use | Upgrade guidance |
| --- | --- | --- |
| Copies agree | The connected server’s contract. | No upgrade or extra read needed. |
| Local skill is older | The connected server’s guidance. | Refresh the local skill through its original installation channel. |
| Server is older | Only the features it advertises. | Upgrade the registered CLI or replace the bundle for missing features. |
| No MCP surface | The permitted local CLI workflow. | Report missing CLI dependencies. |

On native hosts, keep each copy and its references tied to its origin. A changed file set or digest invalidates previous manifest approval.

- **Host.** Follow the [Skills extension](https://modelcontextprotocol.io/extensions/skills/overview) for verification and approval.
- **Server.** Supply the sizes, digests and frontmatter. It cannot enforce host approval.

On tools-only hosts, use [read_workflow](09-fallback-without-skills-extension.md#answer) on that same server for missing guidance. Use only exact keys from its index. Reading Markdown grants no permissions.

### Where agents find the rules

The [single writer source](08-served-skill-tools-or-cli.md#answer) carries the rules. Add no file.

| Home | Carries |
| --- | --- |
| `SKILL.md` | Channel-neutral rules. Keep each copy with its origin. A denial stands on every channel. |
| `references/measure-with-mcp.md` | The schema check, the mismatch steps below and the upgrade guidance. |
| [Server instructions](12-tool-descriptions-draft.md#server-instructions) | No compatibility text. The approved wording stays unchanged. |

A tools-only host reaches both files through `read_workflow`.

### Handle a mismatch

1. Refresh discovery and the affected guidance once. Never guess parameter names or replay a write.
2. If the conflict persists, stop only the affected step. Explain the mismatch and suggest the relevant upgrade. Continue independent work.
3. After an upgrade, reconnect and rediscover before trying the step again.

An explicit denial always stands. Never switch to a shell, another server or an alternate file path to bypass it. Keep the [Mermaid approval rules](15-native-mermaid-validation.md#answer).

### Verify behaviour

Split the checks by who can prove them.

- **Pull request checks.** Go tests cover the server. `skills/list` and `skills/get` MUST return stable byte lengths, SHA-256 digests and intact frontmatter. Changing any served file MUST change its entry. Both writer files MUST carry their rules.
- **Manual cases.** Agent and host behaviour stays outside CI. Extend the [agent review cases](13-verification.md#review-agent-behaviour) with matching copies and both mismatch directions. Run native and tools-only cases.

The manual cases cover these behaviours.

- Check a missing tool, a renamed argument and a changed result schema. Test both successful refresh and persistent conflict.
- Check that denied writes and scripts stay blocked. Verify no repeated mutation, mixed references or stale approval on a native host.
- Check that an unaffected measurement still works. Confirm that reconnecting after an upgrade selects the new guidance.
