# 10: Native Skills extension: list, get and skill resources

- Type: feature
- Status: claimed
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [08](08-writer-skill-split-and-read-workflow-fallback.md)
- Decisions: [01](../../wayfinder/mcp-server/issues/01-go-sdk-skills-extension.md#answer), [02](../../wayfinder/mcp-server/issues/02-client-skills-support.md#answer), [21](../../wayfinder/mcp-server/issues/21-skill-version-compatibility.md#answer) (server duties)

## What to build

A native host loads the writer and all four Mermaid skills straight from the server.

- Advertise `io.modelcontextprotocol/skills` and base Resources behind the small adapter.
- Bind each skill name to its directory.
- Enforce 512 files and 16 MiB per skill.
- Implement paged `skills/list`, independent `skills/get` and `resources/read`.
- Include `ttlMs` and `cacheScope`, and set `resultType` to `complete`.

The server supplies sizes, digests and frontmatter. Approval stays a host duty.

## Acceptance

- **Given** a host that supports the Skills extension.
- **When** it pages skills/list, calls skills/get and reads a skill:// resource.
- **Then** it receives whole entries for the writer and four Mermaid skills with stable byte lengths, SHA-256 digests and intact frontmatter.
- **And** an unknown URI returns JSON-RPC -32602.

- [ ] Manifest tests show stable byte lengths, digests and frontmatter across runs.
- [ ] Changing any served file changes its manifest entry.
- [ ] Served bytes match the skill sources and the `read_workflow` bytes.
- [ ] Evals are never served. Limits are enforced.

## Progress

Nothing yet. Append dated notes here.
