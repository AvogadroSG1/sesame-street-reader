# How we prove the server and its tools work

- Type: grilling
- Status: resolved
- Blocked by: 07, 10, 11, 12
- Beads: `ssr-7yr.13`

## Question

What verification does the spec require? Decide which checks block a merge or release. Cover stdio BDD, MCP Inspector and skill manifest digests. Include agent evals for tool descriptions and parity with CLI output.

Check the [approved wording](12-tool-descriptions-draft.md) in all three install modes. Compare the six descriptions and parameter text.

Check identical instructions on `server/discover` and legacy `initialize`. With instructions hidden, check that each of the other five tools points to `read_workflow`.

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

## Answer

The Go BDD suite and table-driven tests MUST both pass on pull requests. MCP Inspector is optional for debugging.

### Test the running server

Go BDD scenarios MUST launch `sesame-street-reader mcp` over stdio. Exercise all six tools. Fail on any stdout content outside the JSON-RPC stream.

- Test modern discovery and legacy initialization. Run the wording and discovery checks above in each install mode.
- Measure a file and the same inline Markdown in its directory. Inspect selected Sections, edit the Document and measure again.
- List Vocabulary Sets and Target Values. Set and unset values in isolated User Preferences and Project Config files. Verify the winning source after each change.
- Run the `read_workflow` checks above with the Skills extension hidden from the client.

Use a controlled installer for the [consent and failure cases](10-auto-install-consent.md) on both measure tools. Hold setup open to prove that partial results arrive first.

- In `ask`, only a matching, approved retry can start setup. Cover decline, cancellation, absent retries and hosts without prompts. Verify that a decline suppresses further prompts for the session.
- Verify that `always` starts eligible setup without prompting. In `never`, verify that neither prompts nor downloads occur.
- Point `SESAME_SIDECAR_PYTHON` at a broken interpreter. Report the override without prompting, downloading or suggesting a managed install command.
- Simulate an inference failure with all model files present. Even in `always`, expect no download.
- Race two hosts against one Sidecar root. Expect one install. Exit the initiating host and verify that setup continues.
- Interrupt the installer itself. On restart, verify that even `always` waits for manual repair. Check that later calls detect recovery.

### Check every contract

Table-driven Go tests MUST cover all six tools. Include the mode, annotation, invalid input and fallback cases above. Compare discovery text with independent fixtures from the approved wording.

- Check each success against its output schema. Compare the parsed text copy with the structured result.
- Test duplicate headings, optional Sentence text and whole Sections in request order. Check omissions at the [result size limits](18-result-size-limits.md).
- Test missing spaCy and missing GLiNER separately. Preserve all seven Go metrics and every available model result. Check the reason for each gap.
- Enforce the [writer skill’s name checks](08-served-skill-tools-or-cli.md) against registered tools and Cobra commands.

For all five skills, test direct `skills/get` before listing. Page through `skills/list` and compare each complete entry with its direct lookup.

- Check capabilities, `resultType`, cache fields, directory names and frontmatter.
- Compare each manifest with the eligible source files. Check the 512-file and 16 MiB limits per skill.
- Read every file through `resources/read`. Compare its bytes with the source. Recompute its byte count and SHA-256 against the manifest.
- Expect JSON-RPC `-32602` for unknown skill or file URIs. An invalid `read_workflow` key remains a tool error.

### Test the [file access boundary](14-file-access-boundary.md)

- Launch with no lists, explicit lists and invalid entries. Verify that an invalid entry stops startup. Check stderr and keep stdout clean.
- Supply two spellings of the same folder. Expect one grant within a list and a startup error across lists. Include case aliases on case-insensitive filesystems.
- Test absolute and relative paths, nested grants, sibling prefixes and parent traversal. Swap a symlink after validation. Cover Windows junctions too.
- Check reads through contained relative links. Reject absolute links, escaping links and writes through any link.
- Place absolute and escaping relative links at `.sesame-street-reader/cogload-preferences.toml` and `.sesame-street-reader/vocabulary/`. Verify that neither search reads the outside target.
- Accept extensionless text. Reject special files. Test invalid UTF-8 and otherwise valid text containing a NUL byte.
- Exercise both tools with files and inline text at 1 MiB and one byte over. Include multibyte text and a decoded inline NUL.
- Denied calls MUST leave files unchanged and skip model setup. Verify that a denied project edit never changes User Preferences.
- In a read-only project, confirm that an explicit user edit still works. Use an isolated user config directory.

### Check discovery at the allowed folder

Allow only `/repo/docs` below a Git root. Measure `/repo/docs/sub/guide.md` with distinct Target Values in both allowed folders. Verify that both apply.

- With no Vocabulary Set or Git marker inside the tree, expect both `boundary_notices` keys. Repeat with and without settings above the tree. Expect identical notices and no parent probes.
- Add a local Vocabulary Set. Expect only `preferences`. Add a Git marker at the allowed folder and expect no notices.
- Exercise the CLI’s earlier stops at the home directory and Unix group- or other-writable directories. Check each search independently.

### Compare shared values

Use the same machine, input, settings and model state for each pair. Every shared value MUST match the corresponding CLI JSON exactly.

Test a narrower search with empty User Preferences. Allow only [the runbooks folder](../../../../testdata/parity/cascade/runbooks/).

- The CLI inherits `max_sentence_length` from the parent folder.
- MCP MUST omit that target and name the runbooks folder in `boundary_notices.preferences`.
- Both MUST report the local `mean_sentence_length` target of 11.

| Tool | CLI reference | Separate MCP checks |
| --- | --- | --- |
| `measure_document` | `cogload --json` | Top three per metric, ranking rule and signed differences. |
| `measure_sections` | The same Document’s `cogload --json` | Selection, line numbers, text visibility and omissions. |
| `list_target_values` | `preferences list <path> --json` | Effective values and sources for the requested path. |
| `update_target_values` (project) | `preferences list <directory> --json` after the edit | Only the requested Project Config changes. |
| `update_target_values` (user) | `preferences list --user --json` after the edit | Exclude Project Config from the working directory. |
| `list_vocabulary_sets` | `vocabulary list --json` in the requested directory | The server honours the supplied directory. |

Keep the [cross-OS CLI checks](../../../../.github/workflows/parity.yml) unchanged. They still require all 13 metrics and byte-identical output after the existing path normalization.

### Verify each release channel

Run the [bundle checks](11-release-channels.md#release-checks) on macOS arm64 and Windows x64. Each runner MUST launch its own bundle through the manifest command.

| When | Required evidence | Effect of failure |
| --- | --- | --- |
| Pull request | Validate the manifest, version, architecture, pinned `uv` and licences. Reject a bad hash before extraction. Test setup and repair with the controlled installer. | Block merge. |
| Before publication | Repeat bundle checks. Complete real model setup and manual repair on both platforms. Verify all 13 metrics after repair. | Block publication. |
| After publication | Launch the installed CLI through Homebrew on macOS and through both Scoop and the Install Script on Windows. | Fail the channel smoke test and report the affected install path. |

For setup and repair, use the path and environment constraints above. Execute the returned command in the platform shell. Verify recovery in the original Sidecar root.

For each bundle and installed CLI, check the release version. Discover all six tools, read the writer workflow and measure a Document over stdio.

Publish only the tested bundle bytes with their checksums and attestations.

### Review agent behaviour

Keep the nine CLI writer evals. Add separate MCP cases. When wording or workflows change, the change author MUST run the cases and share tool traces for review. Live agent runs stay outside CI.

- With both surfaces present, prefer MCP. Inspect Sections and measure again after editing.
- With instructions hidden, find missing guidance through `read_workflow`.
- With partial results, report measured values and explain gaps.
- With `update_target_values` disabled, report the limitation. Never bypass it through the CLI.
