# ADR 0003: Per-user Unix-socket Sidecar daemon and cold-start optimizations

- Status: Accepted
- Date: 2026-11-27

## Context and Problem Statement

`sesame-street-reader cogload` took ~8.7s wallclock on a 20-sentence document (`testdata/l2sca/01-architecture-decision.md`) and ~7.9–11.4s on a 111-sentence document (`docs/cognitive-load-metrics-reference.md`).

Cold Python startup accounted for ~92% of that time. Most of it went to `torch`/`spacy`/`transformers`/`gliner` imports and redundant Gaussian weight initialization before loading saved checkpoints.

Interactive re-scoring workflows require at least a 75% reduction in end-to-end wallclock time. Outputs must stay identical while keeping ADR 0001/0002's local offline models (`en_core_web_trf` and pinned `urchade/gliner_medium-v2.1`).

## Decision Drivers

- End-to-end wallclock time on repeated `cogload` runs MUST drop by at least 75% (≤2.08s on `01-architecture-decision.md`).
- Metric outputs MUST remain byte-for-byte identical to direct stdio runs (no heuristic fallback, no model downgrade).
- Zero new CLI subcommands or manual daemon management; daemon lifecycle MUST be transparent to callers.
- Any failure to create, verify, or bind the Unix socket MUST fall back silently to the direct stdio subprocess (`sidecar.Start`).

## Considered Options

Three approaches were compared against the 75% speedup target and single-command UX:

| Option | Speedup | UX / Management | Trade-off |
| --- | --- | --- | --- |
| Cold-start optimizations only (`_skip_weight_init`, `torch.inference_mode`, length-sorted GLiNER batching) | ~48–50% (~8.7s → ~4.5s) | Transparent single command | Valuable on first run and in `NO_DAEMON` mode, but misses the 75% target because Python/PyTorch/Transformers imports still take ~2.5s. |
| Explicit `sidecar start/stop` CLI daemon | >90% warm | Manual start/stop commands | Adds operational friction and breaks transparent single-command UX. |
| Auto-managed per-user Unix-socket Sidecar daemon + cold-start optimizations + parallel pre-start | ~48–50% cold, >90% warm | Automatic `Setsid` background daemon (per-user `0600` `AF_UNIX` socket, 10-minute idle TTL) | Overlaps sidecar dial/startup with Go prose analysis while keeping single-command UX. |

## Decision Outcome

Chosen option: **Auto-managed per-user Unix-socket Sidecar daemon combined with cold-start and inference optimizations.**

The diagram below shows how `cmd/sidecar.go` and `sidecar.Connect()` connect to a warm daemon, spawn one under a lock, retry degraded GLiNER loads, or fall back to direct stdio `Start()`.

```mermaid
flowchart TD
    A["cmd/sidecar.go pre-starts Sidecar"] --> B{"SESAME_SIDECAR_NO_DAEMON<br/>or unsupported OS?"}
    B -->|Yes| F["Fallback: direct stdio Start()"]
    B -->|No| S["Pick socket dir: XDG_RUNTIME_DIR if absolute and<br/>path <= 95 bytes, else /tmp/ssr-uid"]
    S --> C{"Directory verified 0700,<br/>non-symlink, UID-owned?"}
    C -->|No| F
    C -->|Yes| D["Dial AF_UNIX socket<br/>(ready read <= min(StartupTimeout, 15s))"]
    D -->|Warm socket ok| G{"gliner_model is None?"}
    D -->|No daemon or dial fail| E["Acquire Flock and spawn<br/>--serve-unix --idle-timeout"]
    E -->|socket_error or dial fail| F
    E -->|ready JSON emitted| G
    G -->|Yes| H["Retry offline load_gliner()<br/>under gliner_lock"]
    G -->|No| I["Serve parse() under parse_lock<br/>(25s queue timeout)"]
    H --> I
```

1. **Cold-start & inference optimizations (`internal/sidecar/tunits.py`):**
   - `_skip_weight_init()` lazily imports `torch` and temporarily no-ops seven weight initializers (`torch.nn.init.{normal_,uniform_,kaiming_uniform_,xavier_uniform_,zeros_,ones_}` and `torch.Tensor.normal_`) around `spacy.load` and `GLiNER.from_pretrained`. It restores all seven in `finally`.
   - `_inference_mode()` wraps `nlp.pipe` and GLiNER inference in `torch.inference_mode()` when `torch` is loaded, staying stdlib-only at import time.
   - `_populate_gliner_results()` stably sorts non-empty sentences by ascending length before chunking when `len(nonempty) > step`. It writes results back by original index.
2. **Concurrent Unix-socket daemon (`--serve-unix`, `--idle-timeout`):**
   - The daemon binds directly at `<socket_path>` under `umask(0o177)` (mode `0600`) and validates `len(os.fsencode(socket_path)) <= 103`.
   - After emitting the `ready` JSON line, it detaches stdio to `/dev/null` and serves concurrent clients via thread-per-connection with a `threading.Lock` serializing `parse()`.
   - It arms the idle timer only when no connections are active, interrupts active clients on `SIGTERM`/`SIGINT`, and unlinks the socket on exit only when `os.lstat` still matches `(st_dev, st_ino)`.
   - Queue wait on `parse_lock` is bounded to `25s` (`DEFAULT_QUEUE_TIMEOUT`), returning `"request timed out waiting for parser"` if exceeded.
   - Disconnected queued requests are discarded before invoking `parse()` via `kqueue` `EVFILT_WRITE` `KQ_EV_EOF` (macOS/BSD) or `select.poll()` `POLLHUP|POLLERR|POLLNVAL` (Linux).
   - When a daemon starts degraded without GLiNER (`gliner_model is None`), subsequent connections retry offline `load_gliner()` under a dedicated `gliner_lock` (skipping retries on shutdown or client disconnect). Once the cache is repaired, it upgrades `capabilities.gliner` in place.
3. **Transparent Go client & launcher (`internal/sidecar/`):**
   - `sidecar.Connect()` hashes the Python invocation path, symlink target, embedded `tunits.py`, and model-cache env vars (both raw and `filepath.Abs`-resolved) into a 12-hex socket key.
   - The socket lives under `$XDG_RUNTIME_DIR/sesame-street-reader` (when absolute and resulting socket path `<= 95` bytes) or `/tmp/ssr-<uid>` (`0700`, verified non-symlink, UID-owned, no group/other bits).
   - Startup is serialized via `syscall.Flock` (`unix && !aix && !solaris`; other targets fall back to `Start`).
   - Warm dial ready-line reads are capped at `min(StartupTimeout, 15s)`. This allows offline GLiNER recovery without stalling for the full 180s cold timeout.
   - Unsafe directories, socket-bind failures (`socket_error: true`), or post-launch dial failures fall back transparently to direct stdio `Start()`.
   - `cmd/sidecar.go` pre-starts `sidecar.Connect()` in parallel with Go prose analysis, honoring `SESAME_SIDECAR_NO_DAEMON` (`1`/`true`/`yes`).
   - `SESAME_SIDECAR_IDLE_TIMEOUT` (integer seconds or Go duration, default `10m`) applies only at daemon launch. Warm connections reuse the already-running daemon with its launch-time idle timeout.

## Accepted Trade-offs

- **Same-UID directory races & peer-UID syscalls:** The socket directory is `0700`, verified UID-owned, and sits under sticky `/tmp` on the default `/tmp/ssr-<uid>` path. Any actor able to swap entries inside that directory already owns the user's UID. We therefore decline staging-path schemes and OS-split `LOCAL_PEERCRED`/`SO_PEERCRED` syscalls.
- **macOS full listen-queue `ECONNREFUSED`:** On macOS, a saturated Unix-socket backlog can return `ECONNREFUSED`, which looks identical to a dead socket without an extra lockfile. Raising `listen(64)` makes saturation negligible for a single-user CLI. We therefore decline adding a third `.run` lockfile per daemon.
- **GLiNER raw confidence score float jitter:** Skipping random weight initialization before checkpoint load can alter an internal raw GLiNER float confidence score in the 5th decimal place on rare spans. Detected entity spans and all `cogload --json` metric outputs are verified byte-for-byte identical against pre-change `2f8c7d1`.

## Measured Results (vs `2f8c7d1` baseline)

| Document | Baseline (`2f8c7d1`) | After (`NO_DAEMON=1`) | After (Daemon Warm) | Warm Reduction | JSON Parity |
| --- | ---: | ---: | ---: | ---: | --- |
| `testdata/l2sca/01-architecture-decision.md` (20 sentences) | 8.729s | 4.585s (-47.5%) | 0.541s | **93.8%** | Byte-for-byte exact |
| `docs/cognitive-load-metrics-reference.md` (111 sentences) | 7.926s | 3.985s (-49.7%) | 0.307s | **96.1%** | Byte-for-byte exact |

## Links

- `SSR_HSQ_COGLOAD_SPEED_PLAN.md`
- `docs/adr/0001-python-sidecar-for-syntax-metrics.md`
- `docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`
- `CONTEXT.md`

## Amendment (2026-12-05)

Windows x64 support adds a second platform. This amendment records how this decision applies there. See `docs/plans/windows-x64-distribution.md`.

| Topic | Rule |
| --- | --- |
| **Windows transport** | Windows v1 runs the **Sidecar** over stdio only, one process per `cogload` run. It uses the `internal/sidecar/daemon_other.go` fallback. |
| **75% target** | The 75% wallclock target applies to Unix only. Windows cold-starts each run (~5–8 s, up to ~11 s on the first run). CI never gates this latency. |
| **Daemon env vars** | Windows ignores `SESAME_SIDECAR_NO_DAEMON` and `SESAME_SIDECAR_IDLE_TIMEOUT` without a warning. |
| **Process cleanup** | Windows puts the child in a Job Object that kills it when the handle closes. If that fails, the client kills the direct child. **Sidecar** metrics never fail for this reason. |
| **Script cache** | Every OS now runs `tunits.py` from a cached file, not `python -c`. The ~103 KB script is longer than Windows's 32,767-character command-line limit. macOS and Linux fall back to `python -c` when the cache is unusable. |

The script cache works the same way for stdio and daemon launches:

- The path is `<cache>/sesame-street-reader/sidecar-script/tunits-<sha256[:12]>.py`.
- `<cache>` is an absolute `$XDG_CACHE_HOME`, else `os.UserCacheDir()`. It is never a shared temp folder.
- Before each launch, the client compares the file with the embedded script. A missing or different file is replaced by an atomic rename.
- Old files are never pruned, so a running older binary keeps its copy.

A warm Windows daemon stays out of scope. Future work would start from a Go relay daemon over `go-winio`.
