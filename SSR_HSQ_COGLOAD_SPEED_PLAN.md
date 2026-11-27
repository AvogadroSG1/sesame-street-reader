# Plan: Speed up `cogload` analysis (`ssr-hsq`)

## Context

`sesame-street-reader cogload` currently takes **~8.33s** wallclock on a 20-sentence document (`testdata/l2sca/01-architecture-decision.md`) and **~11.4s** on a 111-sentence document (`docs/cognitive-load-metrics-reference.md`), with **~92%** spent on cold Python startup (`torch`/`spacy`/`transformers`/`gliner` imports: 2.48s; model weight init/loading: 5.26s, of which 3.25s is redundant Gaussian RNG in `GLiNER.from_pretrained`). Goal: reach at least a **75% reduction in end-to-end wallclock time** while keeping ADR 0001/0002 local offline models (`en_core_web_trf` and pinned `urchade/gliner_medium-v2.1`) and identical metric outputs. End state: an auto-managed, fully transparent per-user Unix-socket sidecar daemon (10-minute idle TTL, `SESAME_SIDECAR_NO_DAEMON=1` opt-out, no new CLI subcommands) combined with cold-start weight-init suppression, length-sorted GLiNER batching under `torch.inference_mode()`, and parallel Go/sidecar startup — cutting warm wallclock to **~0.55s (~93% reduction)** and cold wallclock to **~3.7–3.9s (~54% reduction)**.

## Approach

Execute in order; the tree builds and existing tests pass after every step. Steps 1 and 2 are independent of Steps 3–4 until Step 4 wires daemon mode into `cmd/sidecar.go`.

### 1. Cut cold-start weight loading and inference latency in `internal/sidecar/tunits.py`

No equivalent helpers exist in `internal/sidecar/tunits.py`.

1. Add a `_skip_weight_init()` context manager in `internal/sidecar/tunits.py`:
   - Imports `torch` lazily only inside the context manager (preserving fast stdlib-only module import).
   - Saves and temporarily replaces `torch.nn.init.normal_`, `uniform_`, `kaiming_uniform_`, `xavier_uniform_`, `zeros_`, `ones_`, and `torch.Tensor.normal_` with `lambda tensor, *args, **kwargs: tensor`, restoring all seven in `finally`.
   - Wrap `spacy.load(MODEL, exclude=EXCLUDED)` inside `load_pipeline()` (`internal/sidecar/tunits.py:908-912`) and `GLiNER.from_pretrained(...)` inside `load_gliner()` (`internal/sidecar/tunits.py:879-884`) with `_skip_weight_init()`.
2. Add a `_inference_mode()` helper in `internal/sidecar/tunits.py`:
   - If `"torch" in sys.modules`, return `sys.modules["torch"].inference_mode()`; otherwise return `contextlib.nullcontext()` (avoids importing `torch` in unit tests that pass fake models).
   - Wrap `nlp.pipe(...)` consumption in `parse()` (`internal/sidecar/tunits.py:1096-1105`) and GLiNER batch/single calls in `_populate_gliner_results()` (`internal/sidecar/tunits.py:1035-1075`) with `with _inference_mode():`.
3. Add length-sorted batching in `_populate_gliner_results()` (`internal/sidecar/tunits.py:1023-1057`):
   - When `use_batch` is true and `len(nonempty) > step`, stably sort `nonempty` by `len(doc.text)` ascending (`nonempty.sort(key=lambda item: len(item[1].text))`) before chunking into batches of `step` (`GLINER_BATCH_SIZE = 16`).
   - Results are already written back by original `idx` (`results[idx]["entities"] = ...`), so output order and budget-exceeded error assignment remain exact.
   - Note: `sidecar/tests/test_tunits.py:1103` asserts exact call order on 3 sentences of lengths 19, 19, 20; Python's Timsort is stable, so that assertion stays satisfied.

### 2. Add Unix-socket daemon serving mode to `internal/sidecar/tunits.py`

Reuse existing `serve(stdin, stdout, nlp, gliner_model)` (`internal/sidecar/tunits.py:1124-1170`) and the exact same JSON-lines ready/request/reply protocol; no new dependencies (stdlib `socket`, `signal`, `errno` only).

1. Add `--serve-unix <socket_path>` and optional `--idle-timeout <seconds>` (default `600.0`) parsing in `main()` (`internal/sidecar/tunits.py:1173-1215`) via `sys.argv[1:]`.
   - With no args, `main()` runs the existing stdio mode unchanged.
   - Unknown flags or invalid `--idle-timeout` emit `{"ready": false, "error": ...}` to stdout and exit `1`.
2. Implement `_serve_unix_main(socket_path, idle_timeout)` in `internal/sidecar/tunits.py`:
   - Duplicate fd 1 (`ready_fd = os.dup(1)`, `ready_out = os.fdopen(ready_fd, "wb")`) and redirect `sys.stdout = sys.stderr` so library output never corrupts the readiness handshake.
   - Load `nlp = load_pipeline()` and `gliner_model, gliner_reason = load_gliner()` using the exact same capability/error dict construction as stdio `main()`. If `load_pipeline()` fails, write the `ready: false` JSON line to `ready_out`, flush, close, and `sys.exit(1)`.
   - Remove any stale file at `socket_path` if present, bind `socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)` to `socket_path`, `os.chmod(socket_path, 0o600)`, and `listen(16)`. Record `sock_stat = os.stat(socket_path)` (dev/ino) so cleanup never unlinks a replacement socket.
   - Serialize `ready_bytes = (json.dumps(ready) + "\n").encode("utf-8")`, write `ready_bytes` to `ready_out`, flush, and close `ready_out`.
   - Detach stdio from the spawning parent: open `os.devnull` (`O_RDWR`), `os.dup2` onto fds `0`, `1`, `2`, close the extra fd, and rebind `sys.stdin`/`sys.stdout`/`sys.stderr` to `/dev/null` so the parent's stderr pipe reaches EOF immediately.
   - Install `SIGTERM`/`SIGINT` handlers setting a `stopping` flag and closing the listening socket.
   - Loop with `server_sock.settimeout(idle_timeout)`:
     - On `socket.timeout` or `OSError` while `stopping`: break.
     - On accepted `conn`: set `conn.settimeout(None)`, send `ready_bytes`, wrap with `conn.makefile("rb")` and `conn.makefile("wb")`, and call `serve(rfile, wfile, nlp, gliner_model)`. Catch `BrokenPipeError`/`ConnectionResetError`/`OSError` per client and always close `rfile`, `wfile`, and `conn` in `finally` without terminating the daemon.
   - In outer `finally`: close `server_sock` and unlink `socket_path` only if `os.stat(socket_path)` still matches `(sock_stat.st_dev, sock_stat.st_ino)`.

### 3. Add transparent Unix-socket daemon client & launcher in `internal/sidecar/`

Extend `Client` in `internal/sidecar/sidecar.go` to support either a direct subprocess transport (existing) or a Unix-socket `net.Conn` transport (new), sharing `parseBatch`, `ParseWithSpans`, `readLine`, `readStdout`, `write`, `decodeReply`, and `Capabilities`.

1. Update `internal/sidecar/sidecar.go`:
   - Add `DefaultIdleTimeout = 10 * time.Minute`.
   - Add fields to `Config`:
     - `UseDaemon bool` (default `false` so existing `Start` callers and `internal/sidecar/sidecar_test.go` keep direct-subprocess behavior).
     - `IdleTimeout time.Duration` (zero means `DefaultIdleTimeout`).
     - `SocketDir string` (optional override for tests; zero uses the default per-user runtime/tmp dir).
   - Generalize `Client` transport fields: keep `cmd`/`stdin`/`stdoutR`/`stdoutW`/`exited`/`stderr` for subprocess mode, add `conn net.Conn` for daemon mode.
     - In `write`: write to `c.conn` when `c.conn != nil`, else `c.stdin`; on error with `c.conn != nil`, return `fmt.Errorf("send the request to the sidecar: %w", err)` without calling `exitCause`.
     - In `readStdout`: read from `c.conn` when `c.conn != nil`, else `c.stdoutR`.
     - In `exitError`: when `c.conn != nil`, return `errors.New("the sidecar daemon closed the connection")`.
     - In `Close`: when `c.conn != nil`, close `c.quit` and `c.conn.Close()` (do **not** kill the daemon); otherwise keep exact existing subprocess teardown.
   - Export `Connect(ctx context.Context, cfg Config) (*Client, error)`:
     - If `!cfg.UseDaemon` or daemon sockets are unsupported on this OS (`!daemonSupported`), delegate directly to `Start(ctx, cfg)`.
     - Otherwise call `connectDaemon(ctx, withDefaults(cfg))`.
2. Add `internal/sidecar/daemon_unix.go` (`//go:build unix`) and `internal/sidecar/daemon_other.go` (`//go:build !unix`):
   - `daemon_other.go`: `const daemonSupported = false` and stub `connectDaemon` delegating to `Start`.
   - `daemon_unix.go`: `const daemonSupported = true` and:
     - `daemonSocketPaths(cfg Config) (sockPath, lockPath string, err error)`:
       - Computes a 12-hex-char SHA-256 key over: resolved `cfg.Python` path (`filepath.EvalSymlinks` fallback to `cfg.Python`), embedded `script` content, and env vars `SESAME_MODEL_CACHE`, `HF_HOME`, `HF_HUB_CACHE`, `HUGGINGFACE_HUB_CACHE` (null-byte separated).
       - Directory selection (respecting macOS's 104-byte `AF_UNIX` `sun_path` limit):
         1. If `cfg.SocketDir != ""`, use `cfg.SocketDir`.
         2. Else if `XDG_RUNTIME_DIR` is set and absolute, try `filepath.Join(xdgRuntime, "sesame-street-reader")` if resulting `sockPath` length `<= 95`.
         3. Otherwise use `filepath.Join("/tmp", fmt.Sprintf("ssr-%d", os.Getuid()))`.
       - Create directory with `0o700`, `os.Lstat` to verify it is a real directory (not a symlink) owned by `os.Getuid()`. If invalid/unwritable, return an error that causes `connectDaemon` to fall back to `Start(ctx, cfg)`.
       - Paths: `<dir>/s-<key12>.sock` and `<dir>/s-<key12>.lock`.
     - `dialDaemon(ctx context.Context, sockPath string, cfg Config) (*Client, error)`:
       - Dials `unix` socket with `(&net.Dialer{Timeout: 2 * time.Second}).DialContext(ctx, "unix", sockPath)`.
       - Builds a `conn`-backed `*Client`, starts `go c.readStdout()`, reads and validates the initial `readyLine` (same validation as `Start` lines 197–223) with a short timeout (`min(cfg.StartupTimeout, 5*time.Second)`). On error, closes `conn` and returns error.
     - `connectDaemon(ctx context.Context, cfg Config) (*Client, error)`:
       - Fast path (no lock): try `dialDaemon`. If it succeeds, return `*Client`.
       - Slow path (cold start / stale socket):
         - Open `lockPath` (`O_CREATE|O_RDWR`, `0o600`) and acquire exclusive `syscall.Flock(fd, syscall.LOCK_EX)` (releasing via `defer`).
         - Re-try `dialDaemon` under the lock (handles concurrent CLI invocations racing to start the daemon).
         - Remove stale `sockPath` (`_ = os.Remove(sockPath)`).
         - Spawn detached daemon: `exec.Command(cfg.Python, "-c", script, "--serve-unix", sockPath, "--idle-timeout", strconv.Itoa(int(cfg.IdleTimeout.Seconds())))` with `SysProcAttr: &syscall.SysProcAttr{Setsid: true}`, `Stdin: nil`, `Stdout: stdoutW` (`io.Pipe`), `Stderr: &tail{limit: stderrTailLimit}`.
         - If `cmd.Start()` fails, return `fmt.Errorf("start %s: %w", cfg.Python, err)` — **preserving the exact error prefix asserted by `cmd/sidecar_test.go:23,66`**.
         - Wait for the single readiness JSON line from `stdoutR` (bounded by `ctx` and `cfg.StartupTimeout`), also reaping `cmd.Wait()` in a goroutine only if startup fails/exits early.
         - If readiness line has `Ready == false`, kill/wait the child and return `fmt.Errorf("the sidecar is not ready: %s", reason)` (exact existing format).
         - If readiness line has `Ready == true`, close `stdoutR`, call `_ = cmd.Process.Release()`, and dial `sockPath` via `dialDaemon` (retrying briefly up to 200ms if needed). Return the connected `*Client`.
     - Note: avoid spawning a daemon with `configureProcess` (`Setpgid: true` only); detached daemon MUST use `Setsid: true` so closing the parent terminal or process group does not kill the daemon.

### 4. Wire daemon mode and parallel pre-start into `cmd/sidecar.go` and `cmd/cogload.go`

1. Update `cmd/sidecar.go`:
   - Add `const sidecarNoDaemonEnv = "SESAME_SIDECAR_NO_DAEMON"` and `const sidecarIdleTimeoutEnv = "SESAME_SIDECAR_IDLE_TIMEOUT"`.
   - Helper `useSidecarDaemon() bool`: returns `false` when `strings.TrimSpace(os.Getenv(sidecarNoDaemonEnv))` is `"1"`, `"true"`, or `"yes"` (case-insensitive); otherwise `true`.
   - Helper `sidecarIdleTimeout() time.Duration`: parses `SESAME_SIDECAR_IDLE_TIMEOUT` as integer seconds or Go duration when set and `> 0`; otherwise `0` (`sidecar.DefaultIdleTimeout`).
   - Update `startSyntax(ctx context.Context) (cogload.Option, func())` (and update its sole caller in `cmd/cogload.go:93` plus any tests in `cmd/sidecar_test.go` — verify callsites via `grep` for `startSyntax`):
     - When `python != ""`, construct `lazySidecar` with a pre-start goroutine (`startCh chan startResult`, cancellable via a child `startCtx, cancelStart := context.WithCancel(ctx)`) that immediately invokes `sidecar.Connect(startCtx, sidecar.Config{Python: python, UseDaemon: useSidecarDaemon(), IdleTimeout: sidecarIdleTimeout()})`.
     - This overlaps sidecar dial/startup with Go's Markdown parsing, tokenization, POS tagging, and syllable counting (~0.19s).
     - `lazySidecar.start(ctx)` awaits `startCh` (or `ctx.Done()`), caching `p.client` or returning the recorded error.
     - `lazySidecar.stop()` calls `cancelStart()`, waits for `startCh` if still in flight, and closes any acquired `client`.
   - Keep `lazySidecar.ParseWithSpans`, `Capabilities`, `SyntaxCapabilities`, and `failed` behavior identical (including empty-document sidecar probing).

### 5. Tests

1. `sidecar/tests/test_tunits.py`:
   - Add a test verifying `load_pipeline()` and `load_gliner()` produce identical parse/entity outputs with `_skip_weight_init` active, and a test verifying `_populate_gliner_results` with length-sorted batches preserves exact original sentence order when sentence lengths are unsorted (e.g., long, short, medium with `gliner_batch_size=2`).
   - Add a test for `--serve-unix` daemon mode using a temp Unix socket and a short `--idle-timeout 1` (with fake or real models): connects two sequential clients, asserts both receive the `ready` line and valid parse replies, and verifies the daemon exits cleanly and removes its socket after the idle timeout.
2. `internal/sidecar/daemon_test.go` (`//go:build unix`):
   - Using a minimal fake Python sidecar script (or `python3` running a stub that records its PID in `capabilities.spacy.reason` or a temp file), test:
     - First `Connect(..., Config{UseDaemon: true})` spawns daemon; second `Connect` reuses the same daemon PID without spawning a second process.
     - Stale socket file is cleaned up and replaced cleanly.
     - Different `SESAME_MODEL_CACHE` values get distinct sockets.
     - Idle timeout cleanly exits the daemon and removes the socket.
3. `cmd/sidecar_test.go`:
   - Add a test verifying `SESAME_SIDECAR_NO_DAEMON=1` disables daemon mode (`useSidecarDaemon() == false`), and verify existing `TestCogloadJSONReportsASidecarThatFailsToStart` and `TestCogloadEmptyDocumentReportsUnavailableSidecarMetrics` continue to pass unchanged.

## Critical files & anchors

- `internal/sidecar/tunits.py` — `load_gliner` (`:833-890`), `load_pipeline` (`:908-912`), `_populate_gliner_results` (`:1020-1076`), `parse` (`:1078-1116`), `serve` (`:1124-1170`), `main` (`:1173-1219`).
- `internal/sidecar/sidecar.go` — `Config` (`:54-65`), `Client` (`:132-151`), `Start` (`:156-224`), `Close` (`:342-360`), `write`/`readLine`/`readStdout` (`:371-457`).
- `internal/sidecar/sysproc_unix.go` — subprocess `Setpgid: true`; detached daemon in `daemon_unix.go` MUST use `Setsid: true` instead.
- `cmd/sidecar.go` — `startSyntax` (`:32-39`), `lazySidecar` (`:81-206`), error prefix contract (`:209-214`, tested in `cmd/sidecar_test.go:23,66`).
- `cmd/cogload.go` — `runCogload` (`:77-107`), calls `startSyntax()` at line 93.

## Verification

1. **Unit & contract tests**:
   - `go test -race ./internal/sidecar/... ./cmd/...`
   - `mise run test:sidecar`
   - `mise run ci`
   - `mise run bdd`
2. **End-to-end wallclock & output parity proof** (run against a freshly built binary `go build -o /tmp/ssr-bench .`):
   - Output parity: compare `SESAME_SIDECAR_NO_DAEMON=1 /tmp/ssr-bench cogload --json testdata/l2sca/01-architecture-decision.md` vs daemon-mode `/tmp/ssr-bench cogload --json testdata/l2sca/01-architecture-decision.md` — JSON outputs MUST be byte-for-byte identical.
   - Cold-start timing (no daemon running, or `SESAME_SIDECAR_NO_DAEMON=1`): `time /tmp/ssr-bench cogload testdata/l2sca/01-architecture-decision.md` — expect **~3.7–4.0s** (down from 8.33s baseline, ~53% reduction).
   - Warm daemon timing (2nd consecutive run): `time /tmp/ssr-bench cogload testdata/l2sca/01-architecture-decision.md` — expect **≤ 1.0s** (~0.55–0.70s, **>90% reduction**, exceeding the 75% target of ≤2.08s).
   - Clean up `/tmp/ssr-bench` and stop any test daemon if desired (or verify it auto-exits after `--idle-timeout` / `SESAME_SIDECAR_IDLE_TIMEOUT`).

## Assumptions & contingencies

- **User-approved choices**: Auto-managed per-user background daemon with 10-minute idle TTL (`SESAME_SIDECAR_NO_DAEMON=1` opt-out, no new CLI subcommands) combined with cold-start and inference optimizations.
- **If `_skip_weight_init` causes any unexpected uninitialized buffer in a future spaCy/GLiNER/Transformers layer**: narrow `_skip_weight_init` to `torch.nn.init.normal_` and `torch.Tensor.normal_` only (which alone accounts for 3.25s of the 3.83s GLiNER load and 0.34s of spaCy load, verified by `cProfile`).
- **If `AF_UNIX` socket creation fails in a restricted sandbox**: `connectDaemon` logs no noise and falls back transparently to `Start(ctx, cfg)` direct subprocess so `cogload` never fails due to daemon socket unavailability.
