# MCP Tool-Design Guidance for a Local stdio Server (`ssr-7yr.5`)

**Reader Takeaway:** The `mcp-server-dev` skills and the MCP spec `2026-07-28` agree on one shape for this server. Ship a few one-per-action tools. Give each a manpage-style description, a tight schema, and read/write annotations. Return bounded JSON with a text fallback. Report failures as `isError` results that name a next step. Keep `instructions` short and never repeat tool descriptions there.

**Research Question:** What do `build-mcp-server` and `build-mcpb` prescribe for tool design? Scope: patterns, naming, descriptions, schemas, result size, errors, annotations, and server `instructions`. What does the spec add? Which rules bind a local stdio server?

**Bottom Line:**

- **Pattern:** Use "one tool per action". The skill sets the cut-off at about 15 actions ([SKILL][bms]).
- **Descriptions:** Say what the tool does, what it returns, and what it does not do ([tool-design][td]).
- **Schemas:** Constrain every parameter and describe every parameter ([tool-design][td]).
- **Output:** Declare `outputSchema`, return `structuredContent`, and always add a text copy ([tools spec][tools]).
- **Size:** Cap every unbounded result and say that you truncated it ([local-security][ls]).
- **Errors:** Return `isError: true` with a recovery hint. Never crash the transport ([tool-design][td]).
- **Annotations:** Set `title`, `readOnlyHint`, and `destructiveHint` on every tool ([tool-design][td]).
- **Split:** Keep read tools and write tools separate ([local-security][ls]).
- **Instructions:** Use them for cross-tool hints only. Do not duplicate descriptions ([schema][schema]).
- **Prompts:** They are user-triggered slash commands with no side effects ([resources-and-prompts][rp]).
- **stdio:** Write only MCP messages to `stdout`. Log to `stderr` ([stdio spec][stdio]).

## Source Status

All files below were fetched on 2026-12-15 and returned HTTP 200.

| Source | Status |
| --- | --- |
| [`build-mcp-server/SKILL.md`][bms] | Fetched, read in full. |
| [`references/tool-design.md`][td] | Fetched, read in full. |
| [`references/resources-and-prompts.md`][rp] | Fetched, read in full. |
| [`references/server-capabilities.md`][sc] | Fetched, read in full. |
| [`references/versions.md`][ver] | Fetched, read in full. |
| [`references/elicitation.md`][el], [`remote-http-scaffold.md`][rhs] | Fetched, skimmed for tool rules. |
| `references/auth.md`, `deploy-cloudflare-workers.md` | Fetched. Not relevant to local stdio. |
| [`build-mcpb/SKILL.md`][mcpb] | Fetched, read in full. |
| [`references/local-security.md`][ls], [`manifest-schema.md`][ms] | Fetched, read in full. |
| Spec pages: [tools][tools], [prompts][prompts], [discover][disc], [stdio][stdio], [schema][schema] | Fetched. |
| [Connector pre-submission checklist][rc] | Fetched. Linked from `tool-design.md`. |

Two gaps apply.

- **Directory listing failed.** The GitHub tree page and API returned 403 through the session proxy. File names came from each `SKILL.md` "Reference files" list. An unlisted reference file could exist. That is unverified.
- **The `lifecycle` page is gone.** The `2026-07-28` URL redirects (308) to [Versioning][vers]. `instructions` now lives on [`server/discover`][disc].

## Rules Table

Each quote is exact. "This server" means the planned local stdio MCP server.

| # | Rule | Quote | Source | How it applies to this server |
| --- | --- | --- | --- | --- |
| 1 | One tool per action for small surfaces | "When the action space is small (< ~15 operations), give each a dedicated tool with a tight description and schema." | [SKILL][bms] | A few workflow tools sit far below 15. Skip search + execute. |
| 2 | Tool count is a context cost | "Every tool schema is tokens Claude spends *every turn*." | [tool-design][td] | Keep the tool list short. Merge near-duplicates. |
| 3 | The description is the contract | "Write it like a one-line manpage entry plus disambiguating hints." | [tool-design][td] | One sentence of purpose, then return shape, then limits. |
| 4 | Say what the tool does not do | "Says what it *doesn't* do (prevents wrong-tool calls)" | [tool-design][td] | State that measuring never edits the file. |
| 5 | Disambiguate sibling tools | "When two tools are similar, each description should say when to use the *other* one" | [tool-design][td] | Cross-reference the measure tool and the preferences tools. |
| 6 | No behavioural orders in descriptions | "Tool descriptions **must not** instruct Claude how to behave (e.g. \"always do X\", \"you must call Y first\"...)" | [tool-design][td] | A Directory rule. Adopt it anyway. Put ordering hints in `instructions`. |
| 7 | Tight parameter schemas | "Every constraint you express in the schema is one fewer thing that can go wrong at runtime." | [tool-design][td] | Use enums for metric keys and formats. Bound numbers. Set defaults. |
| 8 | Describe every parameter | "**Describe every parameter.** The `.describe()` text shows up in the schema Claude sees." | [tool-design][td] | Every property needs a `description`. Say what a default resolves to. |
| 9 | Valid input schema | "**MUST** be a valid JSON Schema object (not `null`)" | [tools spec][tools] | No-argument tools use `{ "type": "object", "additionalProperties": false }`. |
| 10 | Name length and characters | "Tool names **SHOULD** be between 1 and 128 characters in length (inclusive)." | [tools spec][tools] | Use `snake_case` verbs. Stay at or under 64 characters for Directory parity. |
| 11 | Parseable returns | "Return JSON for structured data (`JSON.stringify(result, null, 2)`)" | [tool-design][td] | Reuse the CLI JSON shape. |
| 12 | Structured output needs a text copy | "Always include the text fallback — not all hosts read `structuredContent` yet." | [tool-design][td] | Return both on every call. |
| 13 | Output schema is binding | "Servers **MUST** provide structured results that conform to this schema." | [tools spec][tools] | Declare `outputSchema` only for shapes the server can guarantee. |
| 14 | Truncate and say so | "Truncate huge payloads and say so" | [tool-design][td] | Cap Prose Block lists. Report "showing N of M". |
| 15 | Cap everything unbounded | "Claude will happily ask to read a 4GB log file. Cap everything" | [local-security][ls] | Cap input file size and result length. |
| 16 | Errors are results, not crashes | "Return MCP tool errors, not exceptions that crash the transport." | [tool-design][td] | Map CLI exit `1` and `2` to `isError: true` results. |
| 17 | Errors carry a next step | "Include enough detail for Claude to recover or retry differently." | [tool-design][td] | Name the fix, such as running the Sidecar install tool. |
| 18 | Two error channels | "Tool Execution Errors contain actionable feedback that language models can use to self-correct and retry with adjusted parameters" | [tools spec][tools] | Bad path or bad key is an `isError` result. Unknown tool is a JSON-RPC error. |
| 19 | Mark every read tool | "mark every read tool `readOnlyHint: true`" | [tool-design][td] | The measure and list tools are read-only. |
| 20 | Unset hints assume the worst | "All default to unset (host assumes worst case)." | [tool-design][td] | Set all hints explicitly on every tool. |
| 21 | Split read from write | "Split read and write into separate tools. Most workflows only need read." | [local-security][ls] | Listing preferences and setting preferences are separate tools. |
| 22 | Tool inputs are untrusted | "**tool inputs are untrusted**, even though they come from an AI the user trusts" | [local-security][ls] | Validate every path and key in Go. |
| 23 | Check path containment | "If you take a path parameter and join it to a root, **resolve and check containment**." | [local-security][ls] | Resolve file paths against allowed roots before reading. |
| 24 | No shell for spawns | "If you spawn processes, **never pass user input through a shell**." | [local-security][ls] | Sidecar and `uv` launches use argv arrays. |
| 25 | Redact results | "Tool results flow into the chat transcript." | [local-security][ls] | Return no secrets, and no file content beyond the request. |
| 26 | Instructions hold cross-tool hints | "Use it for tool-use hints that don't fit in individual tool descriptions." | [server-capabilities][sc] | Put the measure-then-revise loop here. |
| 27 | Instructions must not duplicate | "should not duplicate information already in tool descriptions" | [schema][schema] | Keep `instructions` to a few sentences. |
| 28 | Clean `stdout` | "The server **MUST NOT** write anything to its `stdout` that is not a valid MCP message." | [stdio spec][stdio] | All logs and OTel diagnostics go to `stderr`. |
| 29 | Exit on end-of-file | "Servers **SHOULD** exit promptly when their standard input is closed or reads return end-of-file." | [stdio spec][stdio] | The subcommand must stop when `stdin` closes. |
| 30 | Stable tool order | "Servers **SHOULD** return tools in a deterministic order" | [tools spec][tools] | Register tools in a fixed order. |
| 31 | Implement discovery | "Servers **MUST** implement it." | [discover spec][disc] | A `2026-07-28` server answers `server/discover`. |
| 32 | No hidden call state | "a server cannot rely on implicit per-connection state to relate one tool call to the next" | [tools spec][tools] | Each call names its file and target. No "current document". |

## Findings

### 1. Discovery questions

The entry skill asks five questions before any code ([SKILL][bms]). It says: "Your first job is **discovery, not code**."

| # | Question | Answer for this server |
| --- | --- | --- |
| 1 | "What does it connect to?" | A local process and the filesystem. The skill routes that to "MCPB or local stdio". |
| 2 | "Who will use it?" | Anyone who installs it. The skill says "MCPB (if it *must* be local)". |
| 3 | "How many distinct actions does it expose?" | A few. "**Under ~15 actions** → one tool per action". |
| 4 | "Does a tool need mid-call user input or rich display?" | Neither. "plain tool returning text/JSON". |
| 5 | "What auth does the upstream service use?" | None. "straightforward". |

The [MCP docs page][bwas] lists the same five topics.

### 2. Deployment model

The skill ranks bare local stdio last. MCPB is its endorsed route for local servers.

| Path | Skill verdict | Quote |
| --- | --- | --- |
| MCPB | Endorsed for local | "The sanctioned way to ship local servers." ([SKILL][bms]) |
| Local stdio | Prototype only | "Recommend this only as a stepping stone." ([SKILL][bms]) |

The server code is the same either way. "From your code's perspective it's identical to a local stdio server — the only difference is packaging." ([build-mcpb][mcpb])

Three MCPB facts matter here.

- `server.type` accepts `binary`. The value is "Informational; the actual launch comes from `mcp_config`" ([build-mcpb][mcpb]).
- The manifest has no sandbox. "the server runs with full user privileges" ([build-mcpb][mcpb]).
- `compatibility.platforms` is a "Subset of `[\"darwin\", \"win32\", \"linux\"]`" ([manifest-schema][ms]).

The skill shows Node and Python build pipelines only. It gives no Go binary pipeline.

### 3. Tools, prompts, or resources

Each primitive has a different trigger.

| Primitive | Who triggers it | Skill's "use when" | Spec term |
| --- | --- | --- | --- |
| Tools | The model | "Let Claude fetch something on demand, with parameters" | "Model-controlled" |
| Resources | The host app | "Expose browsable context (files, docs, schemas)" | "Application-controlled" |
| Prompts | The user | "Give users a one-click workflow" | "User-controlled" |

Skill quotes come from [resources-and-prompts][rp]. Spec terms come from the [server overview][srv].

The skill's default is tools only. "Most servers only need tools." ([resources-and-prompts][rp])

**A tool wins when** ([resources-and-prompts][rp]):

- "The operation has side effects"
- "The result depends on parameters Claude chooses"
- "You want Claude (not the host UI) to decide when to pull it in"

**A resource wins for** "Large reference data (docs, schemas, configs) that Claude should be able to browse". The metrics reference could fit that slot.

**Prompts** carry three constraints ([resources-and-prompts][rp]):

- "Arguments are **string-only**"
- "Returns a `messages[]` array"
- "No side effects — the handler just builds a message, it doesn't *do* anything"

The spec agrees on control. "Prompts are designed to be **user-controlled**" ([prompts spec][prompts]). The model does not call a prompt by itself.

### 4. Descriptions and naming

The skill frames descriptions as prompt engineering. "Most MCP integration bugs trace back to vague descriptions or loose schemas." ([tool-design][td])

| Element | Guidance | Source |
| --- | --- | --- |
| Good example | "Search issues by keyword across title and body. Returns up to `limit` results ranked by recency. Does NOT search comments or PRs" | [tool-design][td] |
| Bad example | "Searches for issues." | [tool-design][td] |
| Spec view | "It can be thought of like a \"hint\" to the model." | [schema][schema] |
| Names in examples | `verb_noun` in `snake_case`, such as `search_issues` | [SKILL][bms] |
| Name characters | Letters, digits, underscore, hyphen, and dot | [tools spec][tools] |
| Directory limit | "Tool names **must** be ≤64 characters." | [tool-design][td] |

The skills give no rule for prefixing names with a server name. The spec assigns that job to clients. They "**SHOULD** implement a disambiguation strategy such as prefixing tool names with a server identifier" ([tools spec][tools]).

### 5. Annotations

The four hints and the spec defaults follow.

| Hint | Meaning (spec) | Spec default | Skill's host behaviour |
| --- | --- | --- | --- |
| `readOnlyHint` | "the tool does not modify its environment" | `false` | "May auto-approve" |
| `destructiveHint` | "may perform destructive updates" | `true` | "Confirmation dialog" |
| `idempotentHint` | Repeat calls "have no additional effect" | `false` | "May retry on transient error" |
| `openWorldHint` | "may interact with an \"open world\" of external entities" | `true` | "May show network indicator" |

Sources: [schema][schema] and [tool-design][td].

Two caveats apply.

- `destructiveHint` and `idempotentHint` are "meaningful only when `readOnlyHint == false`" ([schema][schema]).
- Annotations are hints. Clients "**MUST** consider tool annotations to be untrusted unless they come from trusted servers" ([tools spec][tools]).

The Directory rules add `title`. "Every tool **must** include `readOnlyHint`, `destructiveHint`, and `title` annotations" ([tool-design][td]). The live checklist is narrower. It asks for "a `title` and the applicable hint" ([checklist][rc]). The two texts differ, so setting all three is the safe choice.

### 6. Server `instructions`

| Source | What it says |
| --- | --- |
| [server-capabilities][sc] | "One line of config, lands directly in Claude's system prompt." |
| [server-capabilities][sc] | "This is the highest-leverage one-liner in the spec. If Claude keeps misusing your tools, put the fix here." |
| [discover spec][disc] | "Optional natural-language guidance for LLMs on how to use this server effectively" |
| [schema][schema] | "It should focus on information that helps the model use the server effectively" |

The field moved between protocol eras.

| Era | Carrier |
| --- | --- |
| Modern (`2026-07-28`) | `DiscoverResult.instructions` ([discover spec][disc]) |
| Legacy (`2025-11-25` and earlier) | The `initialize` result ([legacy lifecycle][life25]) |

A server "**MAY** implement both behaviors" ([Versioning][vers]). The skill examples use the legacy-era SDK constructor ([server-capabilities][sc]).

### 7. Tensions inside the guidance

| Tension | Detail | Suggested reading |
| --- | --- | --- |
| Imperatives | Descriptions must not say "you must call Y first" ([tool-design][td]). The `instructions` example says "Always call search_items before get_item" ([server-capabilities][sc]). | Ordering hints belong in `instructions`, not in descriptions. |
| Skill's own example | The scaffold description says "Call this first to discover what's possible." ([scaffold][rhs]) | Treat the scaffold as looser than the rule. |
| Era | The skills predate `2026-07-28`. Their pin is "MCP spec 2025-11-25" and "Last verified 2026-03" ([versions][ver]). | Follow the spec where the two differ. |
| Elicitation | The skill has the server send a request mid-call ([elicitation][el]). The modern spec forbids server requests on `stdout` and uses `InputRequiredResult` ([stdio spec][stdio]). | Avoid mid-call input in the first version. |

### 8. Supplementary guidance

The skills link the [Connector pre-submission checklist][rc]. They do not link Anthropic's engineering post. The post is included here as related official guidance.

| Topic | Quote | Source |
| --- | --- | --- |
| Narrow scope | "Each tool description should state precisely what the tool does and when to invoke it." | [checklist][rc] |
| Truthful | "The description must match the tool's actual behavior." | [checklist][rc] |
| Error detail | "generic errors such as \"Internal Server Error\" or \"Bad Request\" with no detail fail review" | [checklist][rc] |
| Result size | "Keep responses reasonably sized for the task" | [checklist][rc] |
| Voice | "think of how you would describe your tool to a new hire on your team" | [Anthropic post][wt] |
| Response cap | "For Claude Code, we restrict tool responses to 25,000 tokens by default." | [Anthropic post][wt] |
| Truncation | "If you choose to truncate responses, be sure to steer agents with helpful instructions." | [Anthropic post][wt] |
| Namespacing | "Namespacing (grouping related tools under common prefixes) can help delineate boundaries between lots of tools" | [Anthropic post][wt] |

The MCP security guide explains why rule 6 matters locally. Clients treat descriptions as an "injection surface". Users are told to "remove the server" if a description holds unrelated instructions ([Local Server Security][lss]).

## Unverified Points

- Whether either `references/` folder holds files that `SKILL.md` does not list.
- Whether current Go MCP SDKs support `2026-07-28`, `server/discover`, and `outputSchema`. No SDK was checked.
- How Claude Desktop, Claude Code, and Codex each surface `instructions`. The skill claims "always works" ([server-capabilities][sc]). That was not tested.
- Whether hosts read `structuredContent` today. The skill says "not all hosts" do, as of 2026-03.
- The Anthropic post was read from page HTML. Only the quoted sentences were checked.

[bms]: https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcp-server/SKILL.md
[td]: https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcp-server/references/tool-design.md
[rp]: https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcp-server/references/resources-and-prompts.md
[sc]: https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcp-server/references/server-capabilities.md
[ver]: https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcp-server/references/versions.md
[el]: https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcp-server/references/elicitation.md
[rhs]: https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcp-server/references/remote-http-scaffold.md
[mcpb]: https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcpb/SKILL.md
[ls]: https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcpb/references/local-security.md
[ms]: https://raw.githubusercontent.com/anthropics/claude-plugins-official/main/plugins/mcp-server-dev/skills/build-mcpb/references/manifest-schema.md
[bwas]: https://modelcontextprotocol.io/docs/2026-07-28/develop/build-with-agent-skills.md
[tools]: https://modelcontextprotocol.io/specification/2026-07-28/server/tools.md
[prompts]: https://modelcontextprotocol.io/specification/2026-07-28/server/prompts.md
[disc]: https://modelcontextprotocol.io/specification/2026-07-28/server/discover.md
[srv]: https://modelcontextprotocol.io/specification/2026-07-28/server/index.md
[stdio]: https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio.md
[schema]: https://modelcontextprotocol.io/specification/2026-07-28/schema.md
[vers]: https://modelcontextprotocol.io/specification/2026-07-28/basic/versioning.md
[life25]: https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle.md
[lss]: https://modelcontextprotocol.io/docs/2026-07-28/tutorials/security/local-server-security.md
[rc]: https://claude.com/docs/connectors/building/review-criteria.md
[wt]: https://www.anthropic.com/engineering/writing-tools-for-agents
