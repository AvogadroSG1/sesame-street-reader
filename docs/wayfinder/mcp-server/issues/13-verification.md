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

### Test Sidecar reuse

Exercise [Sidecar reuse across repeated measurements](20-sidecar-reuse.md) through both measurement tools. Use a controlled clock and fake workers with process IDs, connection counts and recorded batches. Run stdio cases on Windows and Unix. Exercise the shared daemon and forced fallback on Unix.

| Scenario | Expected evidence |
| --- | --- |
| Measure, request another page, then inspect Sections | All three calls measure again. Reuse one private child or open three sockets to one warm daemon. |
| Leave the server running | Private child survives just under 10 idle minutes and retires at expiry. Other tools never reset the timer. The Unix daemon can expire after its last client leaves. |
| Race idle expiry with a new measurement | A stale timer cannot stop a busy or replacement child. The next cold start respects daemon opt-out. |
| Overlap calls across several batches | Go work proceeds concurrently. Sidecar work runs in arrival order with no interleaved batches or crossed replies. |
| Hold the active turn | A waiter admitted before 25 seconds proceeds. A waiter still blocked at expiry gets seven Go metrics and a busy reason. |
| Cancel a waiter, then cancel active I/O | The first cancellation leaves the owner alone. The second discards its client. Another daemon client remains usable. |
| Crash, time out or corrupt a reply | No replay or model download. Verify the available metrics and the reason for each gap. The next call reconnects. |
| Exit with work pending | Verify cleanup and reaping, including the Windows Job Object fallback. A shared daemon and approved installer survive independently. |

Test manual and automatic repair at the same path across two MCP processes and CLI `cogload`.

1. Start with one warm Unix daemon missing GLiNER. Verify all three clients share its socket and PID.
2. Hold setup open. Include a fourth caller with no previous connection. Expect seven Go metrics, zero new socket connections, zero GLiNER load attempts and no stdio fallback. Separately race setup with worker acquisition to verify the handshake finishes before mutation.
3. Separately test private stdio. Allow only an existing idle child proven safe during setup. Otherwise expect Go metrics alone. Never start a new child against changing files.
4. Complete setup. Verify the CLI and both servers select the same new socket and daemon PID. Keep the MCP servers running. Confirm the old daemon expires and another root stays warm.

Check missing GLiNER with working spaCy. Reprobe a degraded unversioned child. Simulate a locked Windows file and a failed revision update. Verify the manual recovery hint, unchanged revision and suppressed automatic retry.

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

### Test tool telemetry

Keep the [existing CLI tests](../../../../cmd/telemetry_test.go). Add Go tests with in-memory sinks and a stdio scenario with a local OTLP/HTTP test collector. Use full sampling and isolate endpoint settings. Check [the five measurements and eight outcomes](19-tool-telemetry.md).

| Scenario | Expected evidence |
| --- | --- |
| Call each tool once successfully, with no paging | Six independent server spans, six completed calls and six duration samples. Both size histograms have six samples. Active calls return to zero. |
| Hold two calls open, then cancel one | Active calls rise to two and fall through one to zero. Only the interrupted attempt reports `cancelled`. Its sibling completes. |
| Disconnect after a committed edit | Record the prepared outcome exactly once. Verify the saved values. |
| Request consent and retry | Two trace IDs. The first attempt reports `input_required`. The retry has its own outcome. |
| Request the first and last index pages, then partial detail | Two `index_page` attempts and one `sections_omitted`. Missing models alone leave span status unset. |
| Trigger a size failure, invalid arguments and an unknown tool | Expect `size_error`, `tool_error` and `protocol_error` respectively. All three spans have Error status. The unknown name maps to `unknown`. |
| Reject a malformed message before dispatch | No tool span or tool measurement. |

Check metric deltas across collection intervals. Exclude runtime metrics and the command span from tool totals.

Isolate one call per size check. Compare the histogram count and sum changes with captured stdio for both protocols. Cover escaping, SDK metadata, a replacement error and an uncapped workflow. Check that absent components produce no sample.

- **Privacy.** Seed distinct markers in text, paths, settings, unknown names, request IDs, errors and cancellation reasons. Check all exported names, attributes, events and status descriptions, including child spans. Verify that incoming trace context and baggage do not cross into the new trace.
- **Export.** With no endpoints, expect no collector traffic or telemetry diagnostics. Test the shared endpoint and each signal alone. Confirm the collector receives only enabled signals.
- **Failure.** Exercise the real Cobra startup and finalizer hooks. Inject setup and shutdown errors with secret markers. Verify continued service, unchanged results and at most one generic stderr warning without either marker. Stall both exporters and check one shared five-second budget with no second flush. In every case, stdout MUST contain only JSON-RPC.

### Test the [result size limits](18-result-size-limits.md)

Run both boundaries independently for each capped tool. Keep the other count within budget. Capture the raw JSON `result` from stdio and decode the text block once. Measure both in UTF-8.

| Count | One byte below | At the limit | One byte above |
| --- | --- | --- | --- |
| Complete result | 65,535 passes | 65,536 passes | 65,537 triggers overflow handling |
| Decoded text | 20,479 passes | 20,480 passes | 20,481 triggers overflow handling |

Below and at the limit, return the full candidate. Above either limit, check the replacement result against both limits.

- **Index.** Move the last row to the next page. Check the continuation position and its absence on the last page. Reassemble the index with no gaps. Compare ranks and Document metrics against the full input. Test an invalid start, an oversized first row and an oversized summary.
- **Section detail.** Return the longest fitting prefix with every omitted position. Include repeated selectors and a large Section before a small one. Test a first Section that fits only without text and one that still overflows.
- **Errors.** Check the recovery hint for each failure. Overflow the omission list, ambiguous heading matches and a diagnostic. Verify that no list or JSON string is cut.
- **SDK validation.** Send invalid arguments that produce an oversized diagnostic before each capped tool’s handler runs. Assert zero handler calls. Vary text and metadata independently to cross each limit. Expect a bounded `isError: true` hint with no input echo. Check `tool_error` for shortened validation and ambiguity errors. Check `size_error` for a valid result that cannot fit.
- **Configuration.** Expect complete lists or a size error. At and below the limit, verify a valid edit and its effective values. Above either limit, check existing files byte for byte and confirm missing files stay absent. Cover both scopes.
- **Exemption.** Return a complete `read_workflow` fixture over both limits, including its index when requested.

Use multibyte text, quotes, backslashes and newlines. Vary the request ID without changing the result size. Use test-only result metadata to vary wire bytes independently. Check modern and legacy responses after SDK annotations.

Compare the five descriptions to independent fixtures including the size sentence. Check `index_start` in the input schema and `next_index_start` in the output schema. Verify that `read_workflow` has no size sentence.

### Test opt-in registration

Test [host registration](16-host-registration.md) with isolated user settings and fake host CLIs. Capture arguments and environment without touching real profiles.

- Exercise the supported versions, missing commands and incompatible flags. Verify manual recovery.
- Check the saved executable across package upgrades. Reject a mismatched override.
- Test all four folder combinations and all three consent modes. Include paths with spaces and a conflicting inherited mode.
- Compare implicit registration grants with direct launches from another folder. Reject implicit home and root grants.
- Check exact matches, disabled entries and conflicts. Simulate concurrent runs, a late edit and a failed readback.
- Verify that Pi inspection starts no servers. For `--host omp`, parse all stdout as one JSON object. Expect exit 0, pending status and instructions on stderr, and no profile writes.

Exercise the [folder parser](16-host-registration.md#folder-arguments) through both Cobra commands.

| Input | Expected behaviour |
| --- | --- |
| Repeated groups with several paths and spaces | Append paths in order. Preserve each argument and deduplicate by folder identity. |
| `mcp --read-only --writable "/Team Drafts"` | Grant only the writable folder. |
| `mcp --read-only --writable` | Grant the startup directory read-only. |
| `mcp register --host pi --read-only` | Exit 2 without invoking Pi or saving a grant. |
| Unknown flag after a marker, empty string or `--flag=value` | Exit 2 with no side effects. |
| `-h` or `--help` | Exit 0 with command help. Do not start a server or register a host. |

Test both MCPB arrays independently with omitted defaults, explicit empty arrays and multiple folders. Repeat in Claude Desktop on macOS arm64 and Windows x64 using isolated test folders. Record the host version and capture the arguments passed to the bundled binary. Each empty array must supply zero paths while retaining its marker. If the host emits an empty string or unresolved placeholder, expect startup rejection and report the incompatibility.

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
- Check [native Mermaid validation](15-native-mermaid-validation.md) without calling `read_workflow`. Test the writer with instructions hidden and `mermaid-base` alone with instructions visible.
  - Decline the script. With no approved validator, verify the checklist and disclosure of skipped automation.
  - Approve a different validator for one diagram. Check that approval does not carry over to the next diagram.
- With partial results, report measured values and explain gaps.
- With `update_target_values` disabled, report the limitation. Never bypass it through the CLI.
