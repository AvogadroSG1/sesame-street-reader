# MCP Long-Running Operations for Sidecar Auto-Install (`ssr-7yr.4`)

**Reader Takeaway:** MCP `2026-07-28` gives a slow tool call three real tools: progress notifications, cancellation, and consent by elicitation. The Tasks extension adds a fourth, but the Go SDK does not implement it and only Claude Code documents host support. Host timeouts differ by three orders of magnitude, from 60 seconds (Codex) to about 28 hours (Claude Code). No single mechanism works on every host.

**Research Question:** What does MCP protocol revision `2026-07-28` offer a stdio tool call that triggers a multi-minute, multi-GB **Sidecar** model download? What does the official Go SDK support? What do common hosts do in practice?

**Bottom Line:**

- **Progress is cheap and works today.** The Go SDK ships `ServerSession.NotifyProgress`. Progress only *may* extend a client timeout. It never has to.
- **Tasks left the core protocol.** They are now the extension `io.modelcontextprotocol/tasks`. Go SDK `v1.9.1` has no Tasks code.
- **Consent uses a retry, not a callback.** Elicitation now travels as an `InputRequiredResult`. The client asks the user, then calls the tool again.
- **MCP logging is deprecated.** The spec says to write to `stderr` on stdio.
- **Codex is the tight host.** Its default tool timeout is 60 seconds. A blocking download fails there unless the user raises it.
- **A stdio server dies with its host.** A download tied to the server process stops when the host exits.

**Evidence date:** 2026-12-15. Local copies of every fetched page sit in the session scratchpad and are not committed.

---

## 1. What Changed in `2026-07-28`

These changes shape every option below. Source: [changelog].

| Change | Effect on a slow tool call |
| --- | --- |
| No `initialize` handshake | Each request carries client capabilities in `_meta`. The server reads them per call. |
| Server-to-client requests removed | Elicitation moves to Multi Round-Trip Requests (MRTR). |
| Tasks moved to an extension | Core spec has no task methods. |
| `logging/setLevel` removed | Log level is per request. Logging is also deprecated. |
| `ping` removed | The client cannot probe a busy server with `ping`. |

Legacy clients still exist. A server that also answers `initialize` serves them on the older revision ([versioning]).

## 2. Mechanism Summary

| Mechanism | Spec status | Go SDK `v1.9.1` | Works on stdio |
| --- | --- | --- | --- |
| Progress | Core, optional | Yes | Yes |
| Cancellation | Core, optional | Yes, by `context` | Yes |
| Client timeouts | Core, `SHOULD` | Client side only | Host decides |
| Elicitation | Core, by MRTR | Yes | Yes |
| Tasks | Official extension | **No** | Yes, but dies with the process |
| Logging | Core, **deprecated** | Yes, deprecated | Yes |

SDK version checked: `github.com/modelcontextprotocol/go-sdk@v1.9.1`. It lists `2026-07-28` first in `supportedProtocolVersions` (`mcp/shared.go:59`). It needs Go `1.25.0`. This repo is on Go `1.26.11`.

## 3. Progress Notifications

**Spec** ([progress]):

- The client opts in. It puts a `progressToken` in the request `_meta`.
- "The server **MAY** then send progress notifications."
- "The `progress` value **MUST** increase with each notification, even if the total is unknown."
- "The `message` field **SHOULD** provide relevant human readable progress information."
- "Progress notifications **MUST** stop after completion."
- "Both parties **SHOULD** implement rate limiting to prevent flooding."

No token means no progress. The server cannot push progress the client did not ask for.

**Go SDK:**

| Need | API | Location |
| --- | --- | --- |
| Read the token | `req.Params.GetProgressToken()` | `mcp/protocol.go:504` |
| Send progress | `req.Session.NotifyProgress(ctx, params)` | `mcp/server.go:1649` |
| Payload | `ProgressNotificationParams{ProgressToken, Progress, Total, Message}` | `mcp/protocol.go:1553` |
| Worked example | `Example_progress` | `docs/protocol.md:826` |

`Total` of zero means unknown. Bytes downloaded map cleanly onto `Progress` and `Total`.

## 4. Cancellation

**Spec** ([cancellation], [stdio]):

- On stdio, "The client **MUST** send a `notifications/cancelled` notification referencing the request ID."
- "Servers **SHOULD** stop work on a cancelled request as soon as practical and **MUST NOT** send any further messages for it."
- Servers **MAY** ignore a cancel when "The request cannot be cancelled."
- A server may no longer send `notifications/cancelled` itself, except to end a subscription stream.

**Go SDK:** Cancellation arrives as `ctx` cancellation in the tool handler (`docs/protocol.md:710`). The SDK sends no response for a cancelled request. A handler that passes `ctx` to the installer process gets cancellation for free.

**Design note:** A cancelled multi-GB download should leave a resumable or clean state. The spec does not cover that.

## 5. Client-Side Timeouts

**Spec** ([cancellation], [tools]):

- "Implementations **SHOULD** establish timeouts for all sent requests."
- On timeout, "the sender **SHOULD** cancel the request and stop waiting for a response."
- "Implementations **MAY** choose to reset the timeout clock when receiving a progress notification."
- "Implementations **SHOULD** always enforce a maximum timeout, regardless of progress notifications."
- Clients **SHOULD** "Implement timeouts for tool calls."

The spec sets no timeout value. Each host picks its own. Section 9 lists them.

**Go SDK:** The server has no timeout knob for incoming calls. The host owns the clock.

## 6. Elicitation for Consent

**Spec** ([elicitation], [mrtr]):

- "Servers **MUST** send server-to-client requests (such as ... `elicitation/create`) using the MRTR pattern."
- "Servers **MAY** send `InputRequiredResult` responses" on `tools/call`.
- "Servers **MUST NOT** send an `inputRequests` that the client has not declared support for in its capabilities."
- "Servers **MUST NOT** assume that clients will fulfill the `inputRequests` or retry the original request."
- Servers "**MUST** handle cases where the user declines or cancels the elicitation."
- The retry is a new request. "The JSON-RPC `id` **MUST** be different."

The user answers `accept`, `decline`, or `cancel`. Form mode fits a yes/no consent question. URL mode is for secrets and sign-in, which this case does not need.

```mermaid
sequenceDiagram
    participant U as User
    participant H as Host
    participant S as MCP server
    H->>S: tools/call (id 1)
    Note over S: Sidecar models missing
    S-->>H: InputRequiredResult (consent form, requestState)
    H->>U: "Download several GB?"
    U-->>H: accept
    H->>S: tools/call (id 2, inputResponses, requestState)
    loop while downloading
        S-->>H: notifications/progress
    end
    S-->>H: CallToolResult
```

`requestState` is "attacker-controlled input" per the spec. For a local consent flag, tampering only skips a prompt the user's own host controls.

**Go SDK:**

| Need | API | Location |
| --- | --- | --- |
| Ask for input | Return `CallToolResult{InputRequests, RequestState}` | `mcp/protocol.go:379` |
| Read the answer | `req.Params.InputResponses`, `req.Params.RequestState` | `mcp/protocol.go:301` |
| Build the question | `ElicitParams`, `ElicitResult` | `mcp/protocol.go` |
| Check client support | `req.ClientCapabilities()` | `mcp/shared.go:837` |
| Legacy clients | `serverMultiRoundTripMiddleware` bridges to the old callback | `mcp/mrtr.go:138` |

The old `ServerSession.Elicit` call fails on `2026-07-28` connections (`mcp/server.go:1870`). One handler written with `InputRequests` serves both eras.

## 7. Tasks Extension

**Spec** ([tasks overview], [SEP-2663]):

- The server answers `tools/call` with a `CreateTaskResult` (`resultType: "task"`). It holds a `taskId`, a status, `ttlMs`, and `pollIntervalMs`.
- The client polls `tasks/get`. The final result rides on the `completed` response.
- `tasks/update` delivers input. `tasks/cancel` asks to stop.
- "A server **MUST NOT** return `CreateTaskResult` to a client that did not include the extension capability on its request."
- "Clients **SHOULD** respect the `pollIntervalMs`."
- "The `notifications/cancelled` notification **MUST NOT** be used for task cancellation."
- Progress notifications "are not supported on tasks in general." `statusMessage` carries progress text instead.
- Consent before task creation **SHOULD** resolve "*synchronously* before responding with a `CreateTaskResult`."
- A tool result with `isError: true` uses status `completed`, not `failed`.

| Status | Meaning |
| --- | --- |
| `working` | In progress. |
| `input_required` | Server needs input. |
| `completed` | Result is ready. |
| `failed` | JSON-RPC error. |
| `cancelled` | Stopped. Not always honoured. |

**Go SDK:** No Tasks support.

- `ROADMAP.md:28` lists Tasks as experimental future work.
- A search of `mcp/*.go` finds no task types or methods.
- `resultType` is an unexported type with two values, `complete` and `input_required` (`mcp/protocol.go:16`).

Building blocks exist for a hand-rolled version:

| Piece | API | Location |
| --- | --- | --- |
| Advertise the extension | `ServerCapabilities.AddExtension` | `mcp/protocol.go:2387` |
| Serve `tasks/get`, `tasks/update`, `tasks/cancel` | `AddReceivingCustomMethod` | `mcp/server.go:2601` |
| Swap the `tools/call` result | `Server.AddReceivingMiddleware` | `mcp/server.go:2113` |

Whether a middleware can emit `resultType: "task"` through this SDK is **unverified**. Nobody compiled it for this research.

## 8. Logging Notifications

**Spec** ([logging], [deprecated]):

- Logging is deprecated in `2026-07-28`. "New implementations **SHOULD NOT** adopt it."
- Migration: "logging to `stderr` for stdio transports, or to OpenTelemetry."
- Earliest removal: the first revision on or after 2027-07-28.
- "The server **MUST NOT** emit `notifications/message` for a request that does not include" `io.modelcontextprotocol/logLevel`.
- On stdio, the server "**MAY** write UTF-8 strings to `stderr`." The client "**MAY** capture, forward, or ignore" them.
- The server "**MUST NOT** write anything to its `stdout` that is not a valid MCP message."

**Go SDK:** `ServerSession.Log` and `NewLoggingHandler` exist and are marked `Deprecated` (`mcp/server.go:2067`, `mcp/logging.go:140`).

**Consequence:** Installer output must go to `stderr`, never `stdout`. This repo already ships OpenTelemetry, which matches the spec's second migration path.

## 9. What Hosts Do

| Host | Default tool timeout | Tasks | Elicitation | Progress |
| --- | --- | --- | --- | --- |
| Claude Code | About 28 hours overall. Idle limit 30 minutes on stdio. | Yes, on `2026-07-28` connections | Form and URL | Resets the idle timer |
| Claude Desktop | **Unverified** | Code sessions only, not config-file servers | **Unverified** for config-file servers | **Unverified** |
| Cursor | **Unverified** | **Unverified** | Supported | **Unverified** |
| VS Code Copilot | **Unverified** | **Unverified** | Form and URL | **Unverified** |
| Codex | 60 seconds | **Unverified** | Off by default under granular approval | **Unverified** |

### 9.1 Claude Code

Source: [Claude Code MCP], [Claude Code env vars].

- `MCP_TOOL_TIMEOUT` defaults to `100000000` ms, "about 28 hours."
- A per-server `timeout` field "caps the whole call, even while the server reports progress."
- "A call with no response or progress fails after 30 minutes on stdio servers."
- A call past two minutes "moves to a background task." Claude keeps working.
- MCP tasks need Claude Code `v2.1.304` or later and a `2026-07-28` connection.
- "A stdio server's process stops when Claude Code exits." Its tasks stop too.
- A one-shot `claude -p "<prompt>"` run "doesn't get MCP tasks."
- Claude Code declares `elicitation: {form: {}, url: {}}` on `2026-07-28` connections.

Whether the UI *displays* progress messages is **unverified**. The docs only say progress resets the idle timer.

### 9.2 Claude Desktop

Source: [Claude Code MCP].

- Local Claude Code sessions in the desktop app can get MCP tasks on `v2.1.331` or later.
- A server from `claude_desktop_config.json` "doesn't get tasks."
- The plain chat surface is not covered by that page.
- No first-party page stating a tool timeout was found. The MCPB manifest reference does not define one ([MCPB manifest]).

### 9.3 Cursor

`cursor.com/docs/mcp` now redirects to [Grok Build MCP]. That page lists **Elicitation** as "Supported." It states no tool timeout.

### 9.4 VS Code Copilot

Source: [VS Code MCP guide].

- "Copilot supports form and URL elicitation during an active turn."
- "Requests are canceled in Autopilot and declined when there is no active turn."
- The fetched pages state no tool timeout.

### 9.5 Codex

Source: [Codex MCP], [Codex config reference].

- `tool_timeout_sec`: "Timeout (seconds) for the server to run a tool. Default: `60`."
- `startup_timeout_sec` defaults to `10`.
- `approval_policy.granular.mcp_elicitations`: "When `true`, MCP elicitation prompts are allowed to surface instead of being auto-rejected."

### 9.6 Extension Support Matrix

The official [extension matrix] shows an empty Tasks column for every host application on the evidence date. That includes Claude Code, which conflicts with Claude Code's own docs. The matrix is community-maintained and may lag.

The older core-feature client matrix at `modelcontextprotocol.io/clients` now redirects to the intro page. It could not be consulted.

## 10. Viable Designs for Auto-Install on First Use

Consent is a separate choice. Any design can add the elicitation step from Section 6 when the client declares `elicitation`.

| | A. Blocking call with progress | B. Detached install, fast return | C. Tasks extension |
| --- | --- | --- | --- |
| **Flow** | The tool call waits for the download. | The call starts the install and returns at once. | The call returns a task handle. The host polls. |
| **First result** | Full result after minutes. | Pure-Go metrics now, Sidecar metrics `unavailable` with a reason. | Full result when the task completes. |
| **Go SDK work** | None beyond `NotifyProgress`. | None in MCP. Needs an install lock and status file. | Hand-rolled extension. Feasibility unverified. |
| **Codex at defaults** | Fails at 60 seconds. | Works. | Unverified. |
| **Claude Code** | Works. Backgrounds after two minutes. | Works. | Works on `v2.1.304`+. |
| **Host exits mid-download** | Download stops with the server. | Download continues if detached. | Download stops with the server. |
| **Who retries** | Nobody. | The model or user calls again. | The host polls. |
| **Cancellation** | `notifications/cancelled` to `ctx`. | Needs its own stop path. | `tasks/cancel`. |

### A. Blocking call with progress

- **For:** Smallest build. One call, one result. Uses only core features.
- **Against:** Depends on every host's timeout. Progress resetting a timer is only a `MAY`.
- **Open risk:** Timeouts for Claude Desktop, Cursor, and VS Code are unverified.

### B. Detached install, fast return

- **For:** No host timeout can break it. It reuses the existing **Sidecar** degradation rule: dependent metrics report `unavailable` with a reason.
- **For:** The download outlives the host, so a restart does not lose progress.
- **Against:** The first answer is partial. The model must know to retry later.
- **Against:** It needs new machinery: a detached process, a lock, and a status check.

### C. Tasks extension, with a fallback

- **For:** This is the protocol's intended answer for long work. Claude Code already follows tasks and shows them in `/tasks`.
- **Against:** The Go SDK has no support, so this means owning extension code.
- **Against:** The server must still handle clients that do not declare Tasks. That fallback is design A or B.
- **Against:** On stdio, the task still dies when the host exits.

## 11. Unverified Points

| Point | Why unverified |
| --- | --- |
| Claude Desktop tool timeout and elicitation for config-file servers | No first-party page found. |
| Cursor and VS Code tool timeouts | Fetched docs state none. |
| Progress display in each host's UI | Docs describe timers, not rendering. |
| Tasks support in Cursor, VS Code, and Codex | Matrix column is empty. Host docs are silent. |
| Hand-rolled Tasks on Go SDK `v1.9.1` | Read the code. Did not compile a prototype. |
| `ext-tasks` normative text | Read [SEP-2663] and the overview, not the repository spec file. |
| Extension matrix accuracy for Claude Code | Matrix and Claude Code docs disagree. |

## Sources

| Topic | Source |
| --- | --- |
| Spec changes | [changelog], [deprecated], [versioning] |
| Patterns | [progress], [cancellation], [mrtr], [stdio] |
| Features | [elicitation], [tools], [logging] |
| Tasks | [tasks overview], [SEP-2663], [extension matrix] |
| Go SDK | Module `github.com/modelcontextprotocol/go-sdk@v1.9.1`, files cited inline |
| Hosts | [Claude Code MCP], [Claude Code env vars], [Codex MCP], [Codex config reference], [VS Code MCP guide], [Grok Build MCP], [MCPB manifest] |

[changelog]: https://modelcontextprotocol.io/specification/2026-07-28/changelog
[deprecated]: https://modelcontextprotocol.io/specification/2026-07-28/deprecated
[versioning]: https://modelcontextprotocol.io/specification/2026-07-28/basic/versioning
[progress]: https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/progress
[cancellation]: https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/cancellation
[mrtr]: https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/mrtr
[stdio]: https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio
[elicitation]: https://modelcontextprotocol.io/specification/2026-07-28/client/elicitation
[tools]: https://modelcontextprotocol.io/specification/2026-07-28/server/tools
[logging]: https://modelcontextprotocol.io/specification/2026-07-28/server/utilities/logging
[tasks overview]: https://modelcontextprotocol.io/extensions/tasks/overview
[SEP-2663]: https://modelcontextprotocol.io/seps/2663-tasks-extension
[extension matrix]: https://modelcontextprotocol.io/extensions/client-matrix
[Claude Code MCP]: https://code.claude.com/docs/en/mcp
[Claude Code env vars]: https://code.claude.com/docs/en/env-vars
[Codex MCP]: https://developers.openai.com/codex/mcp
[Codex config reference]: https://developers.openai.com/codex/config-reference
[VS Code MCP guide]: https://code.visualstudio.com/api/extension-guides/ai/mcp
[Grok Build MCP]: https://docs.grok.com/build/agents-window/mcp
[MCPB manifest]: https://raw.githubusercontent.com/anthropics/mcpb/main/MANIFEST.md
