# Sidecar reuse across repeated measurements

- Type: grilling
- Status: resolved
- Blocked by: 10, 18
- Beads: none

## Question

Each [index page and Section request](18-result-size-limits.md) measures the Document again. How should one server manage the Sidecar between calls?

- On Windows, decide when to start, reuse and stop a stdio subprocess. Cover Unix stdio fallback too.
- On Unix, decide when to release the socket so the [daemon’s idle timer](../../../adr/0003-sidecar-unix-socket-daemon.md) can run.
- Cover overlapping calls, cancellation, crashes and host exit. Keep [background model setup](10-auto-install-consent.md) separate.
- Specify how the next call sees newly installed or repaired models. Define tests for both transports.

## Answer

Reuse loaded models. **Measure the Document again on every call.** Never cache a Document, a parse result or an index page between requests.

Only valid `measure_document` and `measure_sections` calls can start or reuse the Sidecar. Discovery, configuration and `read_workflow` leave it idle. Keep the ordinary `cogload` command’s lifetime unchanged.

### Choose the transport

Track the transport that [Connect](../../../../internal/sidecar/sidecar.go) actually returned. A request for the Unix daemon can fall back to stdio.

| Transport | When work starts | When Sidecar work ends |
| --- | --- | --- |
| Unix daemon | Outside [active setup](#refresh-models-after-setup), open a fresh socket for this measurement. | Close the socket on every exit path. Leave the shared daemon running. |
| Windows stdio | Lazily start one private Python child per MCP server. | Keep a healthy child for up to 10 idle minutes. |
| Unix stdio | Use the same private-child policy on fallback or explicit daemon opt-out. | Reuse the child until retirement. On the next cold start, try the daemon if enabled. |

The [Unix daemon](../../../adr/0003-sidecar-unix-socket-daemon.md) starts its idle timer after the last client disconnects. Preserve its 10-minute default and `SESAME_SIDECAR_IDLE_TIMEOUT` override. Respect `SESAME_SIDECAR_NO_DAEMON` on Unix. Windows continues to ignore both variables.

The private child belongs to the server. Its **fixed 10-minute timer** starts when Sidecar work ends. Disarm it before reuse. A stale timer MUST NOT close a busy or replacement child. Discard a child that exited while idle. Close and reap a retired child before starting another.

### Handle overlapping calls

Go analysis can run concurrently. Each server MUST grant one measurement at a time exclusive use of the Sidecar. Keep that turn through startup, capability checks and every batch for the Document.

1. Queue calls in order of arrival at the Sidecar. Start a **25-second** wait limit when a call joins the local queue.
2. If the wait expires, return the seven Go metrics. Mark dependent metrics unavailable with a busy reason. Leave the active call alone.
3. On admission, recheck cancellation and the current installation before using a client. Release the turn on every exit path.

An earlier client deadline or cancellation wins. The local wait is separate from the daemon’s own queue. Preserve the [transport limits](../../../../internal/sidecar/sidecar.go). Startup allows 180 seconds. Each batch send and reply has its own 120-second limit.

### Refresh models after setup

Keep [consent and background setup](10-auto-install-consent.md) separate from inference. Manual and automatic installers MUST share the lock and state for the effective Sidecar root.

- **Before each use**, resolve the interpreter, model cache and managed install revision again. Preserve the [interpreter precedence](../../../adr/0006-self-provisioning-sidecar-and-homebrew-formula.md) and explicit overrides. Keep resolution local to the call so concurrent calls cannot change each other’s environment.
- **During setup**, skip the local queue and never wait for downloads. Apply the transport rules below.
- **On success**, atomically publish a new revision for that root, even for a same-path repair. Publish before reporting success. Failure to publish the revision counts as setup failure.
- **On the next measurement**, retire the private child if the interpreter, cache or revision changed. Existing calls may finish on the old revision. Let the old daemon expire normally.

Both CLI `cogload` and `mcp` MUST pass the same managed revision into [daemonSocketPaths](../../../../internal/sidecar/daemon_unix.go). Use the same empty revision for a legacy installation without a marker. With matching interpreter, script and cache settings, both clients share one daemon per revision.

Coordinate worker acquisition with the installer across processes. Check the root before queueing and again on admission. Exclude installer mutation through the worker’s ready handshake. If setup owns the root, neither CLI nor MCP may start Python there.

- **Unix daemon.** During setup, never dial the socket, even to probe an existing daemon. [The handshake](../../../../internal/sidecar/tunits.py#L2930-L2960) can call `load_gliner()` before reporting capabilities. Return the seven Go metrics without starting a fallback process.
- **Private stdio.** Only reuse an already running, healthy, idle child whose loaded models need no reads from changing files. This includes a previously started Unix fallback child. If safe reuse is uncertain, return the seven Go metrics.

Report the setup stage and reasons for unavailable metrics in MCP results. Apply the restriction only to the affected root.

Read capabilities for each measurement. Keep spaCy metrics when only GLiNER is missing. A degraded private child may lack a managed revision. In that case, retire it and probe afresh on the next call. Report a repaired model as available only after the worker confirms it.

If Windows file locks block repair, report the failure. Explain how to close affected servers and retry the supplied manual install command. A failed install MUST NOT advance the revision or trigger automatic retries.

### Cancellation, failure and exit

| Event | Action |
| --- | --- |
| Queued call cancelled | Remove only that waiter. Never acquire or close the active client. |
| Active startup or I/O cancelled | Abort that operation and discard its client. Close only its daemon socket or stop and reap its private child. |
| Crash, timeout or malformed reply | Discard the broken client and incomplete batch results. Return available metrics with a reason. Reconnect on the next call. |
| Host exits | Stop admission, cancel queued and active work, disarm timers and close owned resources. |

Never replay a failed measurement or start a download solely because inference failed. The shared daemon may finish inference after the socket closes. Never kill that daemon to cancel one call.

Use the [existing close policy](../../../../internal/sidecar/sidecar.go) for a running private child. Close stdin and allow five seconds for exit before forceful cleanup. Preserve Unix process groups and Windows Job Objects. If Job Object attachment failed, target only the direct child.

Keep approved installers independent of worker cleanup. Preserve [completed outcomes and telemetry shutdown](19-tool-telemetry.md). The [verification plan](13-verification.md#test-sidecar-reuse) covers both transports.
