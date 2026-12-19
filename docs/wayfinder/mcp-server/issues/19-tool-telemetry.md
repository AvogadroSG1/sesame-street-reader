# Telemetry for MCP tool calls

- Type: grilling
- Status: resolved
- Blocked by: 18
- Beads: none

## Question

How should a long-lived server use the [shared tracer and meter](../../../../cmd/telemetry.go) for each tool call?

- Define the span boundaries, measurements and allowed attributes for all six tools.
- Distinguish a complete result, an index page, omitted Sections and a [size error](18-result-size-limits.md). Decide which byte counts to record.
- Cover concurrent calls, cancellation and shutdown. Specify how to protect Document text, paths and settings.
- Define checks for disabled export, clean stdio and the signals a test collector should receive.

## Answer

Each dispatched `tools/call` attempt MUST start a new trace with one root `SERVER` span. Use the [shared tracer and meter](../../../../cmd/telemetry.go) for all six tools. Keep the long-lived `mcp` command span separate.

### Start and finish one attempt

1. Start in [receiving middleware](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/mcp/shared.go#L207-L225) before tool lookup and argument validation. Exclude other methods and messages rejected before dispatch.
2. Name the span `tools/call <tool>`. Use the registered tool name or the literal `unknown`. Keep request cancellation and deadlines. Ignore incoming trace parents, links and baggage.
3. Pass the call context to work within the attempt. Each concurrent call, page request and consent retry gets its own root. A [detached installer](10-auto-install-consent.md#background-install) runs independently.
4. Finish once when the result or error is ready, before writing to stdout. Include validation, measurement and result preparation. Exclude delivery time and time waiting for a later retry. Use one cleanup path for normal returns, failures and cancellation.

### Choose one outcome

Use the first matching row. A prepared result wins a race with cancellation. Preserve the actual outcome of a committed edit even if the host disconnects.

| Outcome | When it applies | Span status |
| --- | --- | --- |
| `cancelled` | Cancellation stopped work before a result was ready. | Unset |
| `protocol_error` | Dispatch returned a JSON-RPC error, including an unknown tool. | Error |
| `size_error` | A size limit prevented an otherwise valid success. | Error |
| `tool_error` | Any other `isError: true`, including [schema validation failures](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/mcp/server.go#L418-L457). | Error |
| `input_required` | The server returned `InputRequiredResult` for consent. | Unset |
| `index_page` | A successful index has a continuation or starts above zero. This includes the final continuation page. | Unset |
| `sections_omitted` | A successful detail result lists omitted Sections. | Unset |
| `complete` | Every other success, including an index that fits in one response. | Unset |

Shortening an existing error keeps its original category. An oversized SDK diagnostic or ambiguous-heading list stays `tool_error`. A valid edit rejected for size is `size_error`. Count only the bytes of the final replacement.

Missing models or declined setup alone do not turn a measurement into an error. Classify the result returned to the caller. Use typed outcomes instead of inspecting error messages.

### Record five measurements

Create instruments once per process. Use the [experimental MCP names](https://github.com/open-telemetry/semantic-conventions-genai/blob/161d6ee4c6143479c44f3d96da5eba653089dbf5/model/mcp/metrics.yaml) where applicable. This server measures preparation through the end of the span.

| Instrument | Kind and unit | Record |
| --- | --- | --- |
| `ssr.mcp.calls` | Counter, `{call}` | Add one at finish, including failures and cancellations. |
| `ssr.mcp.calls.active` | UpDownCounter, `{call}` | Add one at dispatch and subtract one at finish. Use the same attributes both times. |
| `mcp.server.operation.duration` | Histogram, `s` | Record elapsed seconds once per finished attempt. |
| `ssr.mcp.result.size` | Histogram, `By` | Record the prepared JSON `result` bytes. |
| `ssr.mcp.text.size` | Histogram, `By` | Record the decoded text copy’s UTF-8 bytes. |

Reuse the [final byte calculation](18-result-size-limits.md#count-the-bytes), including [SDK annotations](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/mcp/server.go#L2330-L2360) for the negotiated protocol. Measure the returned page, partial result or error. Discard counts for rejected candidates. Measure `read_workflow` without applying the caps.

Skip an absent component. A JSON-RPC error has no `result`. A consent response without text contributes only a result size. An empty text block contributes zero bytes. These measurements describe prepared output and cannot confirm delivery.

### Protect request data

Use a strict allowlist for application telemetry. Tool and outcome are the only variable metric labels.

- Set `mcp.method.name=tools/call` and `gen_ai.tool.name=<tool>` on each call span and measurement.
- Set `ssr.mcp.outcome` on the span and all finish measurements. Omit it from the active counter.
- On error spans only, set `error.type` to the fixed outcome. Leave the status description empty.
- Apply the same restrictions to child spans and events. Use fixed operation names. Never add Document text, headings, paths, settings, request IDs or arbitrary metadata.
- Exclude raw errors, exception events, stack traces and cancellation reasons. The [preferences](../../../../cmd/preferences.go) and [Sidecar](../../../../cmd/sidecar.go) CLI helpers can record raw errors. MCP MUST prevent those details from reaching telemetry.

### Export and shut down

Reuse the existing OTLP/HTTP configuration and service name. `OTEL_EXPORTER_OTLP_ENDPOINT` enables both signals. Each signal can also use its own endpoint.

- `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` enables trace export.
- `OTEL_EXPORTER_OTLP_METRICS_ENDPOINT` enables metric export.
- With no endpoint, make no export requests and emit no telemetry diagnostics.

Batch traces and export metrics periodically. Never flush per call. Telemetry setup, recording or export failures MUST leave the server and tool results usable. Allow at most one generic telemetry warning on stderr per process. Reserve stdout for JSON-RPC.

Adapt or bypass the [root Cobra hooks](../../../../cmd/telemetry.go#L55-L87) for the serving command. Preserve ordinary CLI behaviour and the [existing tests](../../../../cmd/telemetry_test.go).

- `PersistentPreRunE` currently returns setup errors. Continue serving with no-op telemetry if setup fails.
- `cobra.OnFinalize` currently passes an unbounded context and prints raw shutdown errors. Give MCP one shutdown owner and share the warning allowance across setup, export and shutdown. Prevent a second flush by the default finalizer.

On shutdown, stop dispatch and cancel pending calls. Let each attempt finish its accounting once. End the command span. Give both providers one shared five-second deadline to flush and shut down. Use a fresh context independent of cancelled calls. Exit when the deadline expires, even if the collector stalls.

The [verification plan](13-verification.md#test-tool-telemetry) covers the collector and stdio checks.
