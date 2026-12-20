# 08: Writer skill split and read_workflow fallback

- Type: feature
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [05](05-measure-sections.md), [07](07-update-target-values.md)
- Decisions: [08](../../wayfinder/mcp-server/issues/08-served-skill-tools-or-cli.md#answer), [09](../../wayfinder/mcp-server/issues/09-fallback-without-skills-extension.md#answer), [15](../../wayfinder/mcp-server/issues/15-native-mermaid-validation.md#answer), [21](../../wayfinder/mcp-server/issues/21-skill-version-compatibility.md#answer) (where agents find the rules)

## What to build

An agent without a shell or skill support still gets the writer workflow.

- Split the writer skill into a neutral entry plus one MCP reference and one CLI reference.
- Keep one source for both channels.
- Prefer MCP when `measure_document` is available.
- Keep `analyze` and `vocabulary init` CLI-only.
- Add the compatibility rules to their two assigned homes and leave the server instructions without compatibility text.
- Add the approved Mermaid rule to the diagram guidance and server instructions.

Embed eligible files at build time and exclude evals. Register `read_workflow`, defaulting to the writer entry and serving only indexed Markdown.

## Acceptance

- **Given** a host that exposes only tools.
- **When** the agent calls read_workflow with no key and then with an exact indexed key.
- **Then** it receives the writer entry with the full index and the exact Markdown bytes the apm channel ships.
- **And** no script or host file is ever served.

- [x] A drift test fails when the MCP reference names an unregistered tool or omits one, or the CLI reference names an unregistered command.
- [x] The front matter names the five measurement and configuration tools and omits `read_workflow`.
- [x] Both writer files carry their compatibility rules. The instructions fixture still matches the approved text.
- [x] Indexed reads return bytes identical to the skill source. Unknown keys return a bounded error.
- [x] The synced glossary and metrics mirrors still pass the reference sync tests.

## Progress

- 2026-12-20: Done. `skills/embed.go` embeds each skill's `SKILL.md` and `references/*.md`. In a hand replay all 19 indexed keys returned bytes identical to the skill source. Scripts, evals and outside paths were refused. Pull request: [#33](https://github.com/AvogadroSG1/sesame-street-reader/pull/33).
- `apm.lock.yaml` has the new per-file hashes, but its `content_hash` for the writer skill is stale. The lock could not be regenerated in this session. Run `apm install` locally to refresh it.
