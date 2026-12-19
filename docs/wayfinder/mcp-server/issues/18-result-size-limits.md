# Result size limits for measurement and configuration tools

- Type: grilling
- Status: resolved
- Blocked by: 07, 13
- Beads: none

## Question

What byte limit applies to each of the [five capped tools](07-workflow-tool-list.md)? Which serialized bytes count towards it?

Define the result when one whole Section exceeds the budget. Cover an oversized Section index, omission list or configuration result too. Specify how a caller can recover.

Give [verification](13-verification.md) expected results just below, at and above each limit. Keep [`read_workflow`](09-fallback-without-skills-extension.md) outside these caps.

## Answer

Every success and tool error MUST fit **both inclusive limits** on every host. Apply them to `measure_document`, `measure_sections`, `list_target_values`, `list_vocabulary_sets` and `update_target_values`. [`read_workflow`](09-fallback-without-skills-extension.md#result-format) remains exempt.

### Count the bytes

| Limit | Count | Exclude |
| --- | --- | --- |
| **64 KiB** (65,536 bytes) | The final UTF-8 JSON `result` value, including its braces. | The JSON-RPC wrapper, request ID and stream newline. |
| **20 KiB** (20,480 bytes) | The UTF-8 bytes of the single text block’s `text` after decoding the outer JSON once. | The surrounding quotes and escaping added by the outer encoder. |

For success, encode the payload as compact JSON. Use it for `structuredContent` and for the text copy. Count the inner JSON punctuation and escapes in the text budget. On the wire, count both copies and the extra escaping.

Count all notices, setup details, omission data and error fields. Include `resultType` and `_meta` whenever sent. The [Go SDK](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/mcp/server.go#L2330-L2360) can add these after the handler returns. Size the final encoding for the negotiated protocol.

[Pi 1.10.0](https://github.com/earendil-works/pi/blob/v1.10.0/packages/mcp/src/output-limit.ts#L1-L43) cuts the middle out of longer text. Other clients can impose smaller limits. The [1 MiB Document input limit](14-file-access-boundary.md#limit-document-input) is independent.

### Check errors outside the handler

The [SDK can reject arguments](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/mcp/server.go#L418-L457) before the tool handler runs. After dispatch, receiving middleware MUST check both limits on every `isError: true` `CallToolResult` for the five capped tools.

If either limit fails, replace the diagnostic with a fixed short recovery hint. Omit echoed arguments and oversized structured details. Recheck the replacement with all projected SDK fields before [recording telemetry](19-tool-telemetry.md#choose-one-outcome). Preserve the original failure category. This check supplements the pre-write check for preference edits.

### Page the Section index

`measure_document` accepts an optional integer `index_start`. It defaults to zero. Reject positions outside the current index with `isError: true` and a hint to restart at zero.

1. Re-measure the same input on each call. Repeat Document metrics and rank Sections across the whole Document.
2. Starting at `index_start`, return the longest run of complete rows that fits both limits. Include the total Section count as `section_count`.
3. If rows remain, include `next_index_start`, the first unreturned position. Budget for that field before sending the page. Omit it on the last page.

Pass `next_index_start` back as `index_start` with the same source and directory. There is no stored snapshot. Restart at zero if the Document, settings or model availability change.

Never send a page that makes no progress. If the first row cannot fit, return a size error with its position. Suggest a shorter heading or smaller excerpt. If the Document summary alone is too large, suggest a smaller excerpt.

### Return whole Sections

`measure_sections` resolves selectors before packing. Preserve request order and repeated positions. Choose the longest prefix of whole Sections that fits **with** its entire omission report. Never skip a large Section to return a later one.

For a partial result, set `summary` to `showing N of M Sections`. List every omitted position in `omitted_positions` in request order. Count requested occurrences. To continue, resend the same input with the omitted positions as `sections`.

For example, a request for `[4, 1, 7]` may fit only Section 4. Return `showing 1 of 3 Sections` and `omitted_positions: [1, 7]`. Retry with `[1, 7]`.

### Recover from overflow

If no valid success fits, return a short `isError: true` result with the relevant hint. Never cut JSON, drop requested text silently or return an empty partial success.

| What exceeds a limit | Recovery hint |
| --- | --- |
| First Section, even by itself | Name its position. If Sentence text was requested, retry with `include_text: false`. If it still cannot fit, measure a smaller excerpt. |
| Complete omission report prevents a nonempty result | Request fewer selectors at a time. |
| All matching positions for an ambiguous heading | Use a numeric position from the paged index. |
| Other required measurement fields | Identify the oversized component. Shorten the source or settings paths where applicable. |
| Full list of Target Values or Vocabulary Sets | Inspect the settings locally. Reduce the set count or shorten source paths as applicable. |
| Full result after a proposed Target Value edit | Report that nothing changed. Shorten source paths or reduce the resulting settings before retrying. |

An excerpt is a new Document. Its scores and positions may differ. Keep errors within both limits too. If a detailed diagnostic overflows, use a fixed short hint without echoing the oversized input.

### Protect preferences

All three configuration tools MUST return complete results or fail. For `update_target_values`, compute the effective values and winning sources after the proposed change in memory. Include inherited values, notices and protocol metadata in the size check.

Write only when the full result fits. Use the checked payload for the response. On overflow, leave existing files untouched and missing files absent. Never route a failed edit through the CLI or another scope.
