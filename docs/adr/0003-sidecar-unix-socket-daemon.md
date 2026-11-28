# ADR 0003: Per-user Unix-socket Sidecar daemon and cold-start optimizations

- Status: Accepted
- Date: 2026-11-27

## Context and Problem Statement

`sesame-street-reader cogload` took ~8.7s wallclock on a 20-sentence document (`testdata/l2sca/01-architecture-decision.md`) and ~7.9–11.4s on a 111-sentence document (`docs/cognitive-load-metrics-reference.md`), with ~92% spent on cold Python startup (`torch`/`spacy`/`transformers`/`gliner` imports and redundant Gaussian weight initialization before loading saved checkpoints). Interactive re-scoring workflows require at least a 75% reduction in end-to-end wallclock time while keeping ADR 0001/0002's local offline models (`en_core_web_trf` and pinned `urchade/gliner_medium-v2.1`) and identical metric outputs.

## Decision Drivers

- End-to-end wallclock time on repeated `cogload` runs MUST drop by at least 75% (≤2.08s on `01-architecture-decision.md`).
- Metric outputs MUST remain byte-for-byte identical to direct stdio runs (no heuristic fallback, no model downgrade).
- Zero new CLI subcommands or manual daemon management; daemon lifecycle MUST be transparent to callers.
- Any failure to create, verify, or bind the Unix socket MUST fall back silently to the direct stdio subprocess (`sidecar.Start`).

## Considered Options

- **Cold-start optimizations only (`_skip_weight_init`, `torch.inference_mode`, length-sorted GLiNER batching):** Cuts cold start by ~48–50% (~8.7s → ~4.5s), which is valuable on first run and in `NO_DAEMON` mode, but falls short of the 75% target because Python/PyTorch/Transformers imports still take ~2.5s.
- **Explicit `sidecar start/stop` CLI daemon:** Achieves >90% warm speedup but adds operational friction and breaks transparent single-command UX.
- **Auto-managed per-user Unix-socket Sidecar daemon + cold-start optimizations + parallel pre-start:** Combines ~48–50% faster cold starts with an automatic `Setsid` background daemon listening on a per-user `0600` `AF_UNIX` socket (10-minute idle TTL), plus parallel pre-start overlapping sidecar dial/startup with Go prose analysis.

## Decision Outcome

Chosen option: **Auto-managed per-user Unix-socket Sidecar daemon combined with cold-start and inference optimizations.**

1. **Cold-start & inference optimizations (`internal/sidecar/tunits.py`):**
   - `_skip_weight_init()` lazily imports `torch` and temporarily no-ops seven weight initializers (`torch.nn.init.{normal_,uniform_,kaiming_uniform_,xavier_uniform_,zeros_,ones_}` and `torch.Tensor.normal_`) around `spacy.load` and `GLiNER.from_pretrained`, restoring all seven in `finally`.
   - `_inference_mode()` wraps `nlp.pipe` and GLiNER inference in `torch.inference_mode()` when `torch` is loaded (staying stdlib-only at import time).
   - `_populate_gliner_results()` stably sorts non-empty sentences by length ascending before chunking when `len(nonempty) > step`, writing results back by original index.
2. **Concurrent Unix-socket daemon (`--serve-unix`, `--idle-timeout`):**
   - Binds directly at `<socket_path>` under `umask(0o177)` (mode `0600`), validates `len(os.fsencode(socket_path)) <= 103`, detaches stdio to `/dev/null` after emitting the `ready` JSON line, serves concurrent clients via thread-per-connection with a `threading.Lock` serializing `parse()`, arms the idle timer only when no connections are active, interrupts active clients on `SIGTERM`/`SIGINT`, and unlinks the socket on exit only when `os.lstat` still matches `(st_dev, st_ino)`.
   - Bounds queue wait on `parse_lock` to `25s` (`DEFAULT_QUEUE_TIMEOUT`, returning `"request timed out waiting for parser"` if exceeded) and discards disconnected queued requests before invoking `parse()` via `kqueue` `EVFILT_WRITE` `KQ_EV_EOF` (macOS/BSD) or `select.poll()` `POLLHUP|POLLERR|POLLNVAL` (Linux).
   - When a daemon starts degraded without GLiNER (`gliner_model is None`), subsequent connections retry offline `load_gliner()` under a dedicated `gliner_lock` (skipping retries on shutdown or client disconnect) and upgrade `capabilities.gliner` in place once the cache is repaired.
3. **Transparent Go client & launcher (`internal/sidecar/`):**
   - `sidecar.Connect()` hashes the Python invocation path + symlink target, embedded `tunits.py`, and model-cache env vars (both raw and `filepath.Abs`-resolved) into a 12-hex socket key under `$XDG_RUNTIME_DIR/sesame-street-reader` (when absolute and resulting socket path `<= 95` bytes) or `/tmp/ssr-<uid>` (`0700`, verified non-symlink, UID-owned, no group/other bits).
   - Startup is serialized via `syscall.Flock` (`unix && !aix && !solaris`; other targets fall back to `Start`). Warm dial ready-line reads are capped at `min(StartupTimeout, 15s)` (allowing offline GLiNER recovery without stalling for the full 180s cold timeout). Unsafe directories, socket-bind failures (`socket_error: true`), or post-launch dial failures fall back transparently to direct stdio `Start()`.
   - `cmd/sidecar.go` pre-starts `sidecar.Connect()` in parallel with Go prose analysis, honoring `SESAME_SIDECAR_NO_DAEMON` (`1`/`true`/`yes`). `SESAME_SIDECAR_IDLE_TIMEOUT` (integer seconds or Go duration, default `10m`) applies only at daemon launch. Warm connections reuse the already-running daemon with its launch-time idle timeout.

## Accepted Trade-offs

- **Same-UID directory races & peer-UID syscalls:** The socket directory is `0700`, verified UID-owned, and on default `/tmp/ssr-<uid>` sits under sticky `/tmp`. Any actor able to swap entries inside that directory already owns the user's UID, so we decline staging-path schemes and OS-split `LOCAL_PEERCRED`/`SO_PEERCRED` syscalls.
- **macOS full listen-queue `ECONNREFUSED`:** On macOS, a saturated Unix-socket backlog can return `ECONNREFUSED` indistinguishable from a dead socket without an extra lockfile. Raising `listen(64)` makes saturation negligible for a single-user CLI; we decline adding a third `.run` lockfile per daemon.
- **GLiNER raw confidence score float jitter:** Skipping random weight initialization before checkpoint load can alter an internal raw GLiNER float confidence score in the 5th decimal place on rare spans; detected entity spans and all `cogload --json` metric outputs are verified byte-for-byte identical against pre-change `2f8c7d1`.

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
