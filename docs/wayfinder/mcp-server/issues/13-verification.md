# How we prove the server and its prompts work

- Type: grilling
- Status: open
- Blocked by: 07
- Beads: `ssr-7yr.13`

## Question

What verification does the spec require? Decide among BDD features over stdio, MCP Inspector checks, skill-manifest digest tests, agent evals for the descriptions, and a parity check between CLI and tool output.

**Added on 2026-12-16.** `skills/cognitive-load-writer/evals/evals.json` asserts CLI output today. Decide whether the evals gain MCP-surface cases, and who runs them. Raised by [Does the served writer skill call tools or the CLI](08-served-skill-tools-or-cli.md).
