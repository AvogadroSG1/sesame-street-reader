# Sidecar Daemon Discovery and Identity for Stale-Daemon Replacement (`sesame-street-reader-kdw.1`)

**Reader Takeaway:** Today a daemon can be *found* only by recomputing its socket key and dialing it. Nothing records a daemon's pid, launch TTL, or start time, and there is no `sidecar stop`, pidfile, or shutdown RPC. Listing every daemon means scanning both socket directories for `s-*.sock` and dialing each one. The safest stop primitive on macOS is a kernel-reported peer pid (`LOCAL_PEERPID`) obtained from a live dial, followed by `SIGTERM`; a shutdown RPC is the cleanest long-term option but needs a protocol change.

*Verification date: 2026-12-28. Method: read of `docs/adr/0003-sidecar-unix-socket-daemon.md`, `internal/sidecar/daemon_unix.go`, `internal/sidecar/sidecar.go`, `internal/sidecar/tunits.py` (`--serve-unix`), `internal/syntaxsidecar/syntaxsidecar.go`, `cmd/sidecar*.go`, and the local macOS SDK man pages / headers (`flock.2`, `kill.2`, `unix.4`, `sys/un.h`). No code was changed. Line numbers are at HEAD `f9f1a2f`.*

**Research Question:** How can the CLI list every Sidecar daemon this user runs, across socket keys in `$XDG_RUNTIME_DIR/sesame-street-reader` and `/tmp/ssr-<uid>`? How can it learn each daemon's identity (socket key, launch TTL, pid), and stop one safely without killing an unrelated process?

**Settled context (map `sesame-street-reader-kdw`):** `SESAME_SIDECAR_IDLE_TIMEOUT=0|never` enables a forever daemon; one forever daemon per user; stale daemons (another socket key or TTL) get replaced; a minimal `sidecar stop` stops every daemon for the user; macOS first, KISS.

## Bottom Line

- **Discovery is enumeration + dial, not a registry.** There is no registry, pidfile, or index. The only durable artifacts per daemon are `s-<key>.sock` and `s-<key>.lock` in one of two directories (`internal/sidecar/daemon_unix.go:78-95`). A listing must scan both directories, filter `s-*.sock`, `lstat` each, and dial it; a dial that succeeds proves a live daemon, a dial error (`ENOENT`/`ECONNREFUSED`/`ENOTSOCK`) proves only that this socket is not currently serving (`internal/sidecar/daemon_unix.go:166-168`).
- **Identity today is the socket path plus the ready line.** The socket key is a hash of the interpreter, resolved symlink, embedded script, model-cache env vars, and optional revision (`internal/sidecar/daemon_unix.go:44-76`). The ready line carries `ready`, `model`, and `capabilities` (`internal/sidecar/tunits.py:2826-2835`; parsed at `internal/sidecar/sidecar.go:712-718`, `382-401`). It carries **no pid, no launch TTL, no start time, and no echo of the socket key**.
- **The launch TTL is unobservable after launch.** `SESAME_SIDECAR_IDLE_TIMEOUT` is passed once as `--idle-timeout <seconds>` at spawn (`internal/sidecar/daemon_unix.go:269,272`) and "applies only at daemon launch" (ADR 0003:72). A warm dial cannot learn it. Distinguishing a forever daemon from a TTL daemon therefore requires a new ready-line field or a launch-time record.
- **Forever mode does not exist yet in code.** `idleTimeout()` returns `0` for `"0"`, `"-1"`, `"invalid"`, and any non-positive duration (`internal/syntaxsidecar/syntaxsidecar_test.go:46-72`), and `withDefaults` maps `IdleTimeout <= 0` to the 10-minute default (`internal/sidecar/sidecar.go:417-419`). On the Python side, `--idle-timeout` must be a positive finite number (`internal/sidecar/tunits.py:2867-2868`). `0|never` currently collapses to the default TTL; the sentinel must be threaded through both layers (that is `kdw.2`'s scope, flagged here because discovery depends on it).
- **No stop mechanism exists.** There is no `sidecar stop` subcommand (`cmd/sidecar.go` holds only env constants; the only `sidecar` command is `install` in `cmd/sidecar_install.go:41`), no pidfile in production code, and no shutdown request in the socket protocol (`serve()` at `internal/sidecar/tunits.py:2730` only parses `sentences`/`id`). The only pidfile in the tree is a test fake (`features/daemon_contract_test.go:183-205`).
- **The daemon already shuts down gracefully on `SIGTERM`/`SIGINT`.** The handler sets `stop_event` and closes the listening socket; the `finally` block shuts down and joins active connections, then unlinks the socket only if `(st_dev, st_ino)` still matches the bound socket (`internal/sidecar/tunits.py:2925-2930`, `2988-2992`, `3038-3048`). So stopping is "deliver a signal to the right pid" — the whole problem is learning that pid safely.
- **Recommendation:** dial each discovered socket, read the peer pid with `getsockopt(SOL_LOCAL, LOCAL_PEERPID)`, send `SIGTERM` to that pid, and verify by re-dialing. Keep a pidfile only as a cache, never as sole authority. A shutdown RPC is preferable if a protocol change is acceptable; it removes the pid problem entirely.

## 1. Where daemons live

`daemonSocketPaths` (`internal/sidecar/daemon_unix.go:31-111`) picks exactly one directory:

| Condition | Directory | Citation |
|---|---|---|
| `Config.SocketDir` set | that directory (absolute-ified) | `daemon_unix.go:78-81` |
| else, `XDG_RUNTIME_DIR` absolute and `len(<dir>/s-<key>.sock) <= 95` | `$XDG_RUNTIME_DIR/sesame-street-reader` | `daemon_unix.go:82-87` |
| else | `/tmp/ssr-<uid>` | `daemon_unix.go:88-90` |

The directory is then created with `MkdirAll(dir, 0o700)` and verified: real directory, UID-owned, no group/other permission bits, write+search access (`daemon_unix.go:96-110`). The socket is `<dir>/s-<key>.sock` (byte length ≤ 103, Darwin's `sun_path` limit) and the lock is `<dir>/s-<key>.lock` (`daemon_unix.go:91-95,111`).

Consequences for listing:

1. **Always scan both candidate directories.** A daemon started when `XDG_RUNTIME_DIR` was set (or short enough) lives in the XDG dir; one started without it lives in `/tmp/ssr-<uid>`. The 95-byte rule means the *same* key can live in either directory depending on the environment at launch, so scanning only one misses daemons. This is exactly the "across socket keys in `$XDG_RUNTIME_DIR/sesame-street-reader` and `/tmp/ssr-<uid>`" case in the ticket.
2. **A listing must not create directories.** `daemonSocketPaths` calls `MkdirAll` as a side effect (`daemon_unix.go:96`). A read-only `sidecar stop`/`list` should compute the two candidate paths itself and skip missing directories, rather than calling `daemonSocketPaths` for a key it does not have.
3. **`Config.SocketDir` overrides are a blind spot.** Nothing in production code sets `SocketDir` outside tests (`grep` over `internal/` and `cmd/` finds only the field definition, `internal/sidecar/sidecar.go:76-77`, and test uses). A daemon launched with an override is invisible to a default-path scan. Acceptable for v1 if overrides stay test-only; document it.
4. **The `.lock` file is not liveness evidence.** The launcher opens `<key>.lock` with `O_CREATE|O_RDWR|O_NOFOLLOW|O_NONBLOCK` and holds an exclusive `flock` only during dial-or-start (`daemon_unix.go:177-248`). The daemon itself never flocks. The file persists after the daemon exits, and lock acquisition success says nothing about whether a daemon is listening. Use `.lock` files only as a hint that a key was once used.

## 2. Identity: what a daemon is, and what can be learned

### Socket key

The key is the first 6 bytes (12 hex chars) of a SHA-256 over, in order: the Python invocation path, its `EvalSymlinks` resolution, the embedded `tunits.py` script, the four model-cache variables (`SESAME_MODEL_CACHE`, `HF_HOME`, `HF_HUB_CACHE`, `HUGGINGFACE_HUB_CACHE`) both raw and `filepath.Abs`-resolved, and — only when set — `Revision` (`daemon_unix.go:44-76`). A changed interpreter, cache location, script, or revision therefore selects a *different* socket file, and the old daemon keeps serving under its old key. That is the "stale daemon (another socket key)" case: staleness is visible purely as an extra `s-*.sock` whose key does not match the current `daemonSocketPaths` result.

### Ready line

Every connection gets a ready line before any request is served (`tunits.py:2951-2958`). Its shape:

```json
{"ready": true, "model": "<spacy model>", "capabilities": {
  "spacy": {"available": true, "model": "<spacy model>"},
  "gliner": {"available": <bool>, "model": "<gliner model>", "revision": "<rev>", "reason": "<optional>"}}}
```

(`tunits.py:2826-2835`; Go struct at `sidecar.go:712-718`.) The GLiNER capability can be upgraded in place after a degraded start retries `load_gliner()` (`tunits.py:2937-2948`), so a fresh dial reports current state — good for a listing, but it means the ready line is a snapshot, not a launch record.

**Missing identity fields, and why each matters:**

| Field | Today | Needed for |
|---|---|---|
| pid | absent | any signal-based stop |
| launch TTL (`--idle-timeout` value) | absent; launch-only (`daemon_unix.go:269`) | forever-vs-TTL replacement decision ("switching on while a TTL daemon is warm replaces it") |
| start time / boot epoch | absent | tie-breaking, stale detection |
| socket key echo | absent (recoverable from filename) | confirming a dial hit the intended daemon |

A dial is bounded: 2-second dial timeout, ready-line read capped at `min(StartupTimeout, 15s)` (`daemon_unix.go:122-143`). A listing that dials many sockets sequentially must budget this; a busy daemon can look slow, and "dial succeeded but ready line timed out" must not be treated as dead — `dialOrStartDaemon` already encodes this: only `ENOENT`/`ECONNREFUSED`/`ENOTSOCK` count as stale, other errors mean "unavailable, do not touch" (`daemon_unix.go:164-168,170-224`).

## 3. Safe stop options

The daemon's shutdown path is already correct: `SIGTERM`/`SIGINT` → `stop_event` → accept loop exits → active connections are shut down and joined → socket unlinked only if the inode still matches (`tunits.py:2925-2930`, `3038-3048`). The question is only how to get a trustworthy pid (or an equivalent) for a specific socket.

### 3.1 Signal by pid from a pidfile — simple, but pid reuse is the hazard

Write `<dir>/s-<key>.pid` (mode `0600`) from `startDaemon`, which already knows `cmd.Process.Pid` (`daemon_unix.go:250-357`); read it at stop time and `kill(pid, SIGTERM)`.

- **Pid reuse:** a pid is just a number the kernel recycles after the process exits. `kill(pid, 0)` only proves *some* process now owns that pid — `kill.2` (macOS SDK): `ESRCH` means no such process, `EPERM` means a process exists but is not signalable; neither proves identity. A pidfile left behind by a crashed daemon (the daemon never cleans up its own pidfile — it only unlinks its socket, `tunits.py:3043-3048`) can point at an unrelated process.
- **Mitigations:** verify before signalling — re-dial the socket and compare `LOCAL_PEERPID` (below), or inspect `ps -p <pid> -o command=` for `--serve-unix <sockpath>` and the expected interpreter. Both add a moving part; the `ps` check is fragile (command-line parsing, truncation).
- **Cleanup:** the pidfile must be removed on stop, and a stale one must be detected (pid dead, or pid alive but not the daemon). The launcher cannot clean it after exit; the daemon would have to unlink it itself, which requires passing the pidfile path to Python.

### 3.2 Signal by `LOCAL_PEERPID` from a live dial — kernel truth, tiny TOCTOU window

Dial the socket, then `getsockopt(fd, SOL_LOCAL, LOCAL_PEERPID)` returns the *server's* pid as reported by the kernel at connect time. Constants: `SOL_LOCAL 0`, `LOCAL_PEERPID 0x002` (`sys/un.h:88-89`, macOS SDK). `golang.org/x/sys` is already a dependency (`go.mod:29`) and already exposes `LOCAL_PEERPID = 0x2` for darwin (`unix/zerrors_darwin_arm64.go:938`) plus `GetsockoptInt` (`unix/syscall_unix.go:276`), so this needs no new dependency and no cgo.

- **Strengths:** no file to go stale, no pid reuse ambiguity at dial time — the pid belongs to the process that accepted *this* connection. It also works for daemons started by older binaries that wrote no pidfile.
- **Weaknesses:** (a) `unix.4` documents only `LOCAL_PEERCRED`; `LOCAL_PEERPID` appears in the SDK header with no man page found — treat it as header-defined and spike it before relying on it. (b) TOCTOU: between `getsockopt` and `kill`, the daemon could exit and the pid be recycled. The window is milliseconds and the pid would have to be reused *and* the stopper must not re-check; mitigate by re-dialing after `SIGTERM` to confirm the socket went away, and by only ever sending `SIGTERM` (never `SIGKILL`) first. (c) Go-only: Python's `socket` module has no `LOCAL_PEERPID` constant (verified: `hasattr(socket, 'LOCAL_PEERPID')` is `False`), so the stopper must be Go — fine, `sidecar stop` is a Go subcommand.
- **Precedent:** ADR 0003:76 declined `LOCAL_PEERCRED`/`SO_PEERCRED` for *authentication* in the same-UID directory (any same-UID actor already owns the directory). `LOCAL_PEERPID` here is not authentication — it is identity for signalling, and the socket is already `0600` in a `0700` UID-owned directory. The declination does not block this use, but it is worth recording why it differs.

### 3.3 Shutdown RPC — no pid at all, but a protocol change

Add a request such as `{"id": <n>, "shutdown": true}` handled in `serve()` before the `sentences` validation (`tunits.py:2730-2800`), setting the same `stop_event` the signal handler sets, and replying with an acknowledgement before the daemon exits.

- **Strengths:** no pid, no reuse hazard, no TOCTOU; the daemon stops itself through its existing graceful path (in-flight `parse_lock` holders finish or hit the 25s queue timeout, `tunits.py:2766-2780`); the caller gets an explicit ack instead of inferring death from a failed dial. Works for every daemon regardless of how it was started.
- **Weaknesses:** protocol change in the hot path — the request must be distinguished from a parse request, the Go client's `decodeReply` validation (`sidecar.go:735-796`) must not choke on the ack, and a malformed shutdown request must not kill a healthy daemon. Trust boundary is unchanged: the socket is `0600` in a `0700` UID-owned directory, so any same-UID process can already dial and parse; an RPC adds no new privilege. Cost is code, not security.
- **Drain semantics** (in-flight parses, two CLIs racing) are `kdw.3`'s decision; this survey only notes the RPC makes them *askable* — a signal cannot report "busy, draining".

### 3.4 Things that are not stop mechanisms

- **Taking the `.lock` flock.** Serializes start decisions only (`daemon_unix.go:226-248`); the daemon never holds it. A stopper holding the flock stops nothing.
- **Unlinking the socket file.** The daemon keeps serving on the unlinked inode; the next dial gets `ENOENT` and spawns a duplicate. `dialOrStartDaemon` unlinks only after a stale-dial error, under the flock (`daemon_unix.go:190-192`). Never unlink a live socket to "stop" it.
- **Process-group kill.** Daemons are started with `Setsid: true` (`daemon_unix.go:272`), so pgid == pid and `kill(-pid, ...)` reaches the daemon and any grandchildren — but only as safely as the pid itself. The existing `killGroupMembers` (`internal/sidecar/sysproc_unix.go:27-32`) is for private stdio children, not daemons. Prefer signalling the pid directly with `SIGTERM`; escalate to the group only after a verified `SIGTERM` failure.
- **Scanning `ps` for `--serve-unix`.** Works on macOS but parses human-oriented output, can match a daemon's own children, and cannot distinguish a live listener from a starting process. Last resort only.

## 4. Trade-offs on macOS

| Mechanism | Identity source | Stale/reuse risk | Protocol change | Graceful drain | Works on old daemons |
|---|---|---|---|---|---|
| Pidfile + `SIGTERM` | file written at launch | **High** — stale file + pid reuse; needs verification | No | Yes (existing handler) | No |
| `LOCAL_PEERPID` + `SIGTERM` | kernel, at dial time | Low — TOCTOU window only | No | Yes | Yes |
| Shutdown RPC | the socket itself | None | **Yes** | Yes, with ack | No (old daemons ignore it) |
| `ps` scan | command line | Medium — parsing, false matches | No | Yes | Yes |
| Flock / unlink | — | — | — | No | — (not stop mechanisms) |

macOS-specific notes: `flock` is advisory and released on descriptor close (`flock.2`), which is why the launcher's lock protects only the start race. `kill(pid, 0)` existence-checking has the `ESRCH`/`EPERM` semantics above (`kill.2`). There is no `/proc` on macOS, so pid-identity verification must use `LOCAL_PEERPID`, `ps`, or a handshake — not `/proc/<pid>/cmdline`. `kern.maxprocperuid` bounds pid churn, but reuse is still possible within a session; the risk is small, not zero.

## 5. Recommendation (for `kdw.3` to settle)

1. **List** by scanning both candidate directories for `s-*.sock`, `lstat`-filtering to sockets, and dialing each with the existing stale/non-stale error distinction (`daemon_unix.go:166-168`). Report socket path, key (from filename), ready-line capabilities, and liveness. Do not create directories.
2. **Stop** by dialing, reading `LOCAL_PEERPID`, sending `SIGTERM`, then re-dialing to confirm the socket is gone. Never `SIGKILL` first; never trust a pidfile alone. This needs no Python change and works against every daemon the current code can start.
3. **Add a pidfile only if a second consumer needs it** (e.g. diagnostics), and treat it as a hint to be verified by `LOCAL_PEERPID` or a successful dial.
4. **Consider the shutdown RPC** when the protocol is next touched — it is the only option that reports drain state and needs no pid at all. If adopted, the ready line should also gain the launch TTL (and ideally pid/start time) so forever-vs-TTL replacement can be decided from a dial alone.
5. **`sidecar stop` = stop-all:** enumerate as in (1), stop each live daemon as in (2), exit 0 when nothing was running (no daemons found is not an error). No status command in v1, per the settled scope.

## Open questions for `kdw.3`

- Does `LOCAL_PEERPID` return a plain `int32` pid via `GetsockoptInt` on macOS arm64 (header-only documentation — needs a spike)?
- If a shutdown RPC is chosen, what is the ack shape, and how does a client distinguish "shutting down" from "dead"?
- When replacing a stale daemon, is it stop-then-start (gap in service) or start-then-stop (two daemons briefly)? The per-key flock (`daemon_unix.go:170-224`) serializes starts for one key only, not across keys.
- Should the ready line gain `idle_timeout`/`pid`/`started_at` fields, and does that break `parseReadyLine`'s strictness for older daemons (`sidecar.go:382-401`)?

## Sources

- `docs/adr/0003-sidecar-unix-socket-daemon.md` — decision, socket-dir rules, flock, ready line, peer-credential declination (lines 58-77).
- `internal/sidecar/daemon_unix.go` — socket key, directory selection, dial, stale detection, flock, launch (`--serve-unix --idle-timeout`, `Setsid`).
- `internal/sidecar/tunits.py` — `_load_models` ready dict, `_parse_daemon_args`, `_publish_unix_socket`, `_serve_unix_main` (signal handler, idle loop, inode-checked unlink), `serve()`.
- `internal/sidecar/sidecar.go` — `Config`, `Connect`, `parseReadyLine`, `readyLine`, `withDefaults`.
- `internal/syntaxsidecar/syntaxsidecar.go` — `ConfigFor`, `idleTimeout` parsing; `syntaxsidecar_test.go` — `0`/`never` collapse to default.
- `internal/sidecar/sysproc_unix.go` — process-group kill for private children.
- `cmd/sidecar.go`, `cmd/sidecar_install.go` — no `stop` subcommand exists.
- macOS SDK: `man2/flock.2` (advisory locks, released on close), `man2/kill.2` (`kill(pid, 0)` semantics, `ESRCH`/`EPERM`), `man4/unix.4` (`LOCAL_PEERCRED` only), `sys/un.h:88-89` (`SOL_LOCAL`, `LOCAL_PEERPID 0x002`).
- `golang.org/x/sys` v0.50.0 (`go.mod:29`): `unix/zerrors_darwin_arm64.go:938` (`LOCAL_PEERPID = 0x2`), `unix/syscall_unix.go:276` (`GetsockoptInt`).
