# How we prove the server and its tools work

- Type: grilling
- Status: open
- Blocked by: 07, 10, 11, 12
- Beads: `ssr-7yr.13`

## Question

What verification does the spec require? Decide among BDD features over stdio, MCP Inspector checks, skill-manifest digest tests, agent evals for the descriptions, and a parity check between CLI and tool output.

Check the [approved wording](12-tool-descriptions-draft.md) in all three install modes. Compare the six descriptions and parameter text. Check identical instructions on `server/discover` and legacy `initialize`. With instructions hidden, check that each of the other five tools points to `read_workflow`.

Define the [bundle checks](11-release-channels.md) that block publication. Decide how to test the installed CLI and each bundled binary on its target platform.

Cover [model auto-install](10-auto-install-consent.md) on both measure tools. Check annotations and consent on hosts with and without prompts. Test concurrent hosts and host exit. Verify partial results and manual recovery.

The spec MUST also cover these cases.

- **Modes.** Check titles and all four hints. An unset mode selects `ask`. Empty, misspelled or mixed-case values select `never` with a startup warning on stderr.
- **Bundle recovery.** Reject a bad `uv` hash on either platform. Test setup and repair with spaces in the bundle path and no CLI or `uv` on `PATH`. Run the returned command and verify the same Sidecar root recovers.
- **Invalid inputs.** Pair `directory` with `path` on each measure tool. Try empty and overlapping target edits. Expect `isError: true`, a recovery hint and no setup or file changes.

**Added on 2026-12-16.** `skills/cognitive-load-writer/evals/evals.json` asserts CLI output today. Decide whether the evals gain MCP-surface cases, and who runs them. Raised by [Does the served writer skill call tools or the CLI](08-served-skill-tools-or-cli.md).

## Required checks for [`read_workflow`](09-fallback-without-skills-extension.md)

The spec MUST cover these cases.

- **Discovery.** Check that the first 512 characters of server instructions contain `read_workflow`.
- **Default read.** Omit `file`. Check the writer’s `SKILL.md` against its resource. Compare the index with every eligible Markdown key in the five bundled skills.
- **Direct reads.** Request every indexed key. Expect no index. Compare the decoded `content` byte for byte with `resources/read` on the matching `skill://` URI.
- **Both forms.** Validate `structuredContent` against `outputSchema` and compare it with the parsed text copy. Check both rules in `mermaid_guidance` with server instructions hidden.
- **Rejected keys.** Expect `isError: true` and a recovery hint for each case below. Verify that no host file is opened and no script is served or run.
  - An empty string, a case mismatch, `../SKILL.md` and an absolute host path.
  - `mermaid-base/scripts/mermaid_validate.py`.
  - `cognitive-load-writer/evals/evals.json`.
  - `mermaid-diagram-builder/agents/openai.yaml`.
