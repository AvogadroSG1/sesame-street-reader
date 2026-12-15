# MCP Host Support for Skills over MCP, and What Other Hosts See (`ssr-7yr.2`)

**Reader Takeaway:** Two of the five target hosts load skills over MCP today: Claude Code (v2.1.331+) and VS Code with GitHub Copilot (1.147+). ChatGPT and Codex rolled their import back. Cursor documents no support. The Claude Desktop Code tab skips skills from desktop extensions. A host without the extension sees `skill://` files as plain resources. Tools are the only fallback confirmed on all five hosts.

**Research Question:** Which MCP hosts load Agent Skills through `io.modelcontextprotocol/skills` (SEP-2640) today? What does a host without the extension see from a server that declares it? The answer sets the fallback design for our local stdio server.

**Bottom Line:**

- **Two hosts work now.** Claude Code and VS Code Copilot both document the extension in first-party docs.
- **MCPB does not carry skills into the Claude Desktop Code tab.** Claude Code's docs exclude desktop extensions and `claude_desktop_config.json` servers.
- **Codex is `planned`, not shipped.** OpenAI rolled skill import back in November 2026.
- **Cursor is `no (undocumented)`.** Its protocol table lists six features and Skills is not one.
- **The official matrix lags.** It leaves Claude, Claude Code, and VS Code blank, yet their own docs confirm support.
- **Declaring the extension is safe.** Older clients never call `skills/list`. They see ordinary resources.
- **Fallback MUST be tools first.** VS Code Copilot sessions surface neither MCP prompts nor the resource browser.
- **Server `instructions` are the cheapest pointer.** Claude Code and Codex both feed them to the model, with length caps.

---

## 1. Support Table

Status words: `yes` means first-party docs confirm it. `planned` and `no` are quoted from the sources linked in each row.

| Host | Skills extension | Since | Evidence |
| --- | --- | --- | --- |
| Claude Code (terminal, VS Code extension, JetBrains) | **yes**, public beta | v2.1.331 | [Claude Code MCP docs](https://code.claude.com/docs/en/mcp#use-skills-from-mcp-servers) |
| Claude Desktop, Code tab, local sessions | **partial** | Claude Code v2.1.331 | Same page: works for servers Claude Code adds. Excludes desktop extensions and `claude_desktop_config.json` servers. |
| Claude chat (claude.ai, Desktop chat) | **yes for connectors**, public beta | 2026-11-24 | [Anthropic announcement](https://claude.com/resources/articles/skills-over-mcp-tasks-and-more), [ext-skills list](https://github.com/modelcontextprotocol/ext-skills/blob/main/docs/implementations.md) |
| ChatGPT desktop / Codex | **planned** (rolled back) | none | [ext-skills list](https://github.com/modelcontextprotocol/ext-skills/blob/main/docs/implementations.md), [Codex MCP docs](https://learn.chatgpt.com/docs/extend/mcp) |
| Cursor | **no (undocumented)** | none | [Cursor MCP docs](https://cursor.com/docs/context/mcp) |
| VS Code / GitHub Copilot | **yes**, on by default | 1.147 (2026-11-18) | [1.147 release notes](https://code.visualstudio.com/updates/v1_147), [Microsoft post](https://techcommunity.microsoft.com/blog/azuredevcommunityblog/skills-over-mcp-are-now-available-in-vs-code/4574580) |

### Source conflicts

| Source | Says | Verdict |
| --- | --- | --- |
| [Official extension matrix](https://modelcontextprotocol.io/extensions/client-matrix.md) | Skills column blank for Claude, Claude Code, VS Code, Cursor. ChatGPT is `Partial`. | Stale. It is community-maintained. |
| [ext-skills implementations list](https://github.com/modelcontextprotocol/ext-skills/blob/main/docs/implementations.md) | Claude `beta`, Claude Code `beta`, VS Code `beta`, ChatGPT and Codex `planned`. | Matches first-party docs. |
| ChatGPT `Partial` link in the matrix | Points at `#import-skills-from-the-mcp-server`. | That section is gone from the [live page](https://developers.openai.com/plugins/build/mcp-server). |

Trust the first-party docs, then the ext-skills list, then the matrix.

---

## 2. Per-Host Findings

### 2.1 Claude Code

Source for every row: [Claude Code MCP docs](https://code.claude.com/docs/en/mcp#use-skills-from-mcp-servers).

| Topic | Fact |
| --- | --- |
| Version | v2.1.331 or later. Public beta. |
| Invocation | `/<server>:<skill>`, or Claude loads it on its own. |
| Server types | Servers you add, plugin servers, and claude.ai connectors. |
| Approval | Prompt per skill version in Manual mode. `Skill(mcp__<server>__*)` permission rules apply. |
| Plans | On for Pro, Max, Ultra, API key, and Console logins. Off for Team and Enterprise until an admin enables it. |
| Models | A Fable model, Opus 4.8, Sonnet 5, Haiku 5.5, or later. |
| Limits | 100 skills per server. |

**Unsupported setups.** Skills do not load in these cases:

- Cloud sessions, `claude -p`, GitHub Actions, and the Agent SDK.
- A custom `ANTHROPIC_BASE_URL`, `apiKeyHelper`, or `ANTHROPIC_AUTH_TOKEN`.
- Organizations under HIPAA or zero data retention settings.
- Team and Enterprise direct servers while `disableDirectMcpSkills` is unset.

### 2.2 Claude Desktop and claude.ai

- **Code tab.** Skills work for local sessions. The docs exclude three server sources in the Desktop app: connectors, Desktop extensions, and `claude_desktop_config.json` servers ([docs](https://code.claude.com/docs/en/mcp#use-skills-from-mcp-servers)).
- **Design impact.** A desktop extension is an MCPB bundle ([MCPB docs](https://claude.com/docs/connectors/building/mcpb.md)). Our MCPB install path therefore gets tools but no MCP skills in the Code tab.
- **Chat.** Anthropic announced the beta "in Claude and Claude Code" on 2026-11-24 ([announcement](https://claude.com/resources/articles/skills-over-mcp-tasks-and-more)). The ext-skills list scopes it to connectors.
- **Unverified.** No first-party page states whether Desktop chat loads skills from a local stdio extension.

### 2.3 ChatGPT desktop and Codex

- **Status.** `planned`. Skill import at plugin submission was rolled back in November 2026 ([ext-skills list](https://github.com/modelcontextprotocol/ext-skills/blob/main/docs/implementations.md)). The list cites a Discord message that we could not read.
- **Documented MCP features.** STDIO, Streamable HTTP, auth, and server instructions. Skills, prompts, and resources are not listed ([Codex MCP docs](https://learn.chatgpt.com/docs/extend/mcp)).
- **Shared config.** The ChatGPT desktop app, Codex CLI, and IDE extension share one MCP configuration (same page).
- **Existing route.** Codex already discovers filesystem skills. See `docs/research/codex-desktop-skills-and-bootstrap.md`.

### 2.4 Cursor

- **Redirect.** `cursor.com/docs/context/mcp` now redirects to `docs.grok.com/build/agents-window/mcp`. That page calls the product "Grok Build" and still uses `.cursor/mcp.json`.
- **Protocol table.** Tools, Prompts, Resources, Roots, Elicitation, and the Apps extension are `Supported`. Skills over MCP is absent.
- **Trackers.** Cursor has no row in the ext-skills host list. Its matrix cell is blank.
- **Verdict.** No documented support. Absence from docs is not proof of absence.

### 2.5 VS Code and GitHub Copilot

| Topic | Fact | Source |
| --- | --- | --- |
| Version | On by default since 1.147, released 2026-11-18. | [Release notes](https://code.visualstudio.com/updates/v1_147) |
| Setting | `chat.agentHost.mcpSkills.enabled` opts out. | Same |
| Consent | First connection asks to allow the server's skills. | Same |
| UI | Skills show as `/` commands and on the Skills tab. | [Microsoft post](https://techcommunity.microsoft.com/blog/azuredevcommunityblog/skills-over-mcp-are-now-available-in-vs-code/4574580) |
| Tested transport | The Microsoft example uses HTTP in `~/.copilot/mcp-config.json`. | Same |

**Unverified.** No source shows a stdio server delivering skills in VS Code. The config reference supports stdio servers in general ([VS Code MCP guide](https://code.visualstudio.com/api/extension-guides/ai/mcp)).

---

## 3. What a Host Without the Extension Sees

### 3.1 Protocol rules

All rows cite [SEP-2640](https://modelcontextprotocol.io/seps/2640-skills-extension.md).

| Question | Answer | Section |
| --- | --- | --- |
| Do `skill://` files appear as resources? | Yes. Such a client "sees `skill://` resources as ordinary resources, which they are." | Backward Compatibility |
| Does an old client call `skills/list`? | No. A client that predates the extension never issues it. | Backward Compatibility |
| Must the server declare `resources`? | Yes. Declaring the extension requires the `resources` capability. | Capability Declaration |
| Can instructions point at a skill? | Yes. A server MAY name skill URIs in `instructions`. | Pointer from Server Instructions |
| Does a plain read load the skill? | No. `resources/read` returns bytes. It grants no approval. | Reading |
| Is the `skill://` scheme special? | No. A host MUST NOT infer a skill from the scheme alone. | Resource Mapping |

Directory resources need not appear in `resources/list`. Do not rely on older clients to browse a skill tree.

### 3.2 Which hosts surface prompts, resources, and instructions

| Host | Prompts | Resources | Server `instructions` |
| --- | --- | --- | --- |
| Claude Code | Yes, as `/server:prompt` commands | Yes, via `@` mentions plus list and read tools | Yes, cut at 4,096 characters |
| Claude chat and Desktop | Listed as exposable | Listed as exposable | Unverified |
| ChatGPT / Codex | Not documented | Not documented. Source has `list_mcp_resources` and `read_mcp_resource` tools. | Yes. First 512 characters should stand alone. |
| Cursor | `Supported` | `Supported` | Unverified |
| VS Code Copilot sessions | Not exposed | Only for MCP Apps. No resource browser. | Unverified |

Sources per host:

- **Claude Code:** [resources](https://code.claude.com/docs/en/mcp#use-mcp-resources), [prompts](https://code.claude.com/docs/en/mcp#use-mcp-prompts-as-commands), and the "For MCP server authors" limits on the [same page](https://code.claude.com/docs/en/mcp).
- **Claude chat:** [Build an MCP server for Claude](https://claude.com/docs/connectors/building/index.md). It does not describe the UI.
- **Codex:** [Codex MCP docs](https://learn.chatgpt.com/docs/extend/mcp) and [`mcp_resource.rs`](https://github.com/openai/codex/blob/main/codex-rs/core/src/tools/handlers/mcp_resource.rs).
- **Cursor:** [Cursor MCP docs](https://cursor.com/docs/context/mcp).
- **VS Code:** [VS Code MCP guide](https://code.visualstudio.com/api/extension-guides/ai/mcp).

VS Code's guide is blunt. It says to return content in a tool result "rather than relying on resource discovery."

### 3.3 Reach by channel

| Channel | Reaches the model without user action? |
| --- | --- |
| Tools | Yes, on all five hosts. |
| Server `instructions` | Confirmed on Claude Code and Codex. Unverified elsewhere. |
| Resources | Only where the host gives the model a read tool (Claude Code, Codex source). |
| Prompts | No. Prompts are user-invoked where they exist at all. |

---

## 4. Implications for the Fallback Design

```mermaid
flowchart TD
    A[Host connects] --> B{Host supports the Skills extension?}
    B -- yes --> C[skills/list, then verified load with consent]
    B -- no --> D{Model can read resources?}
    D -- yes --> E[instructions name skill:// URIs, model reads them]
    D -- no --> F[Mirror tools return SKILL.md content]
```

- **Declare the extension.** It costs nothing on older clients (Section 3.1).
- **Ship mirror tools.** Several servers already do this for clients without the extension. Examples are Capgo, SkillzBench, Univer Workspace, and FastMCP Skill Drop's `list_skills` and `read_skill` ([ext-skills list](https://github.com/modelcontextprotocol/ext-skills/blob/main/docs/implementations.md)).
- **Keep `instructions` short.** Put the pointer in the first 512 characters for Codex. Stay under 4,096 for Claude Code.
- **Treat prompts as optional.** They help Claude Code and Cursor users. They do nothing in VS Code Copilot sessions.
- **Keep filesystem skills.** Codex and Claude Desktop extensions still need the on-disk install route.
- **Check the Go SDK.** Official Go SDK support is `in progress` ([go-sdk#1238](https://github.com/modelcontextprotocol/go-sdk/pull/1238)). Community `mcpkit` is `beta`. Both statuses come from the ext-skills list.

---

## 5. Unverified Points

| Point | Why it is open |
| --- | --- |
| Claude Desktop chat with a local stdio extension | No first-party page covers it. |
| VS Code skills over a stdio server | The only worked example uses HTTP. |
| Server `instructions` in Claude chat, Cursor, and VS Code | Their docs do not mention the field. |
| Codex prompt support | Docs are silent. We did not audit the source for prompts. |
| OpenAI rollback details | The cited Discord thread is not readable from here. |
| Cursor's lack of support | Inferred from docs and trackers, not from a statement. |
| Why the Cursor docs redirect to `docs.grok.com` | Observed on 2026-12-15. No source explains it. |

All sources were fetched on 2026-12-15.
