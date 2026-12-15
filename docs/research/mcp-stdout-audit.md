# MCP stdio Stdout Audit of the Existing Commands (`ssr-7yr.6`)

**Reader Takeaway:** The codebase is already stdout-clean below the Cobra layer. No file in `internal/` writes to stdout or stderr. Every stdout write sits in `cmd/` and goes through `cmd.OutOrStdout()`. No child process inherits the parent's stdout.

An `mcp` stdio subcommand is safe on two conditions. It never calls a `run*` command function. It never shares the root command's output writer.

*Verification date: 2026-12-15. Method: `grep` over `main.go`, `cmd/`, `internal/`, `sidecar/`, and the linked third-party packages, then a read of each hit. Test files are excluded. Nothing was executed against a live MCP client.*

**Research Question:** Which code paths write to stdout, to stderr, or to an unparameterised writer? The scope is `cogload`, `analyze`, `preferences`, `vocabulary`, `sidecar install`, the Sidecar daemon, and the OpenTelemetry bootstrap. Which of those sites can a library-level call reach?

**Bottom Line:**

- **No direct `os.Stdout` reference exists** in `main.go`, `cmd/`, or `internal/`. There is no bare `fmt.Print*`, no `println`, and no `log` or `slog` call.
- **The measurement logic is a library.** `cogload.Analyzer.Analyze` and `textstat.Analyze` return plain structs and write nothing.
- **The `cogload --json` shape is not a library.** Its payload types and target-diff logic are unexported in `cmd/cogload.go` and end in a writer.
- **No child inherits stdout.** The Sidecar's stdout is a pipe. Provisioning tools send both streams to a stderr writer.
- **Three stderr writes bypass a caller-chosen writer.** Two use the global `rootCmd`. One is `main.go`.
- **OpenTelemetry prints nothing in normal use.** Its failure paths print to stderr only.
- **One stdin hazard exists.** `analyze` with no arguments reads the process stdin, which is the MCP request stream.

## Write Sites

"Library?" answers one question: can a call into `internal/...` reach this write?

### Stdout

| Site | Content | Library? |
| --- | --- | --- |
| `cmd/cogload.go:111` | `cogload --json` report, through `writeCogloadJSON` (`:1476`, write at `:1613`) | No. `cmd` only. |
| `cmd/cogload.go:113` | `cogload` tables, through `writeCogloadTableWithPreferences` (`:141`) | No. `cmd` only. |
| `cmd/analyze.go:112` | `analyze --json` array, through `writeJSONResults` (`:239`, write at `:253`) | No. `cmd` only. |
| `cmd/analyze.go:114` | `analyze` tables, through `writeTableResults` (`:178`) | No. `cmd` only. |
| `cmd/preferences.go:83` | `wrote <path>` | No. `cmd` only. |
| `cmd/preferences.go:111` | `updated <path>` | No. `cmd` only. |
| `cmd/preferences.go:141` | `updated <path>` or `unchanged <path>` | No. `cmd` only. |
| `cmd/preferences.go:184` | `preferences list --json` payload | No. `cmd` only. |
| `cmd/preferences.go:191` | `preferences list` table (`:200`) | No. `cmd` only. |
| `cmd/preferences.go:31` | Help text, from `cmd.Help()` on bare `preferences` | No. `cmd` only. |
| `cmd/vocabulary.go:97`, `:107` | `wrote <path>` per template | No. `cmd` only. |
| `cmd/vocabulary.go:187` | `vocabulary list --json` (`:243`, write at `:262`) | No. `cmd` only. |
| `cmd/vocabulary.go:189` | `vocabulary list` table (`:194`) | No. `cmd` only. |
| `cmd/sidecar_install.go:126` | `Installed sidecar: <python>` | No. `cmd` only. |
| Cobra built-ins | `--help`, `--version`, `completion` output | No. Cobra only. |

Every site above writes to `cmd.OutOrStdout()` or to an `io.Writer` parameter. None names `os.Stdout`.

### Stderr

| Site | Content | Writer | Library? |
| --- | --- | --- | --- |
| `main.go:12` | The final error line | `os.Stderr`, direct | No. `main` only. |
| `cmd/cogload.go:97` | `warning: ignoring metric preferences: …` | `cmd.PrintErrf` | No. `cmd` only. |
| `cmd/sidecar.go:377` | `warning: stop the Python sidecar: …` | `rootCmd.PrintErrln`, global | No. `cmd` only. |
| `cmd/telemetry.go:83` | `telemetry shutdown: …` | `rootCmd.PrintErrln`, global | No. `cmd` only. |
| `cmd/preferences.go:85` | `kept <path>: existing entry was not overwritten` | `cmd.ErrOrStderr()` | No. `cmd` only. |
| `cmd/vocabulary.go:98`, `:109`, `:111` | `kept <path>: …` | `cmd.ErrOrStderr()` | No. `cmd` only. |
| `cmd/sidecar_install.go:116` | All `uv sync` output | `stderr` parameter | No. `cmd` only. |
| `cmd/sidecar_install.go:123` | All `prefetch_gliner.py` output | `stderr` parameter | No. `cmd` only. |
| OpenTelemetry SDK | Export and SDK errors | Go `log` default, `os.Stderr` | No. Wired in `cmd/telemetry.go`. |
| Go runtime | Panic traces | Process stderr | Yes. See Finding 3. |

### Writes That Never Reach a Parent Stream

| Site | What happens |
| --- | --- |
| `internal/sidecar/sidecar.go:277` | Sidecar stdout goes to an `io.Pipe`. The client reads it as JSON lines. |
| `internal/sidecar/sidecar.go:278` | Sidecar stderr goes to an in-memory `tail` buffer. Its text appears only inside returned errors. |
| `internal/sidecar/daemon_unix.go:264` | Daemon stdout goes to an `os.Pipe`. The parent reads one ready line. |
| `internal/sidecar/daemon_unix.go:265` | Daemon stderr goes to an `os.Pipe`, copied into a `tail` buffer. |
| `internal/sidecar/tunits.py:2396` | One GLiNER copy notice, printed to the Sidecar's own stderr. |

## Findings

### 1. Measurement Logic Is Callable as a Library

| Need | Function | Returns |
| --- | --- | --- |
| Cognitive Load Metrics | `cogload.New(opts...).Analyze(ctx, source []byte)` in `internal/cogload/cogload.go:262`, `:274` | `cogload.Report`, `error` |
| Readability metrics | `textstat.Analyze(text string)` in `internal/textstat/report.go:31` | `textstat.Report` (JSON-tagged) |
| Effective targets | `preferences.LoadForPath`, `LoadUser` in `internal/preferences/layers.go:167`, `:147` | `PreferencesPayload` (JSON-tagged) |
| Target edits | `preferences.Init`, `Set`, `Unset` in `internal/preferences/write.go:242`, `:353`, `:383` | Path, flags, `error` |
| Vocabulary Sets | `vocabulary.Load(layers...)` in `internal/vocabulary/vocabulary.go:122` | `*vocabulary.Vocabulary` |
| Sidecar client | `sidecar.Connect(ctx, cfg)` in `internal/sidecar/sidecar.go:240` | `*sidecar.Client`, `error` |

None of these takes a writer. None prints.

Four pieces sit in `cmd/` and are **not** exported:

| Piece | Location | Entangled with |
| --- | --- | --- |
| `cogload` JSON payload and target diffs | `cmd/cogload.go:785` onward, `:1476`, `:1719`–`:1791` | An `io.Writer` argument. `cogload.Report` has no JSON tags. |
| Sidecar discovery and lazy start | `cmd/sidecar.go:38` (`startSyntax`), `:124`, `:144` | The global `rootCmd` at `:377`, and `os.Setenv` at `:125`. |
| Vocabulary layer assembly | `cmd/vocabulary.go:272` (`loadVocabularyFor`) | Nothing. It is pure. |
| `analyze` metric selection | `cmd/analyze.go:119` (`selectMetrics`) | Nothing. It returns a `usageError`. |

`runCogload` and `runAnalyze` take a `*cobra.Command`. They are the entangled part.

An `mcp` subcommand in package `cmd` can still call the unexported helpers directly. It MUST pass its own buffer wherever a helper takes a writer.

### 2. No Child Process Inherits Stdout

| Child | Stdin | Stdout | Stderr |
| --- | --- | --- | --- |
| Sidecar over stdio (`sidecar.go:266`) | Pipe from the client | `io.Pipe` | `tail` buffer |
| Sidecar daemon (`daemon_unix.go:262`) | Null device (unset) | `os.Pipe` | `os.Pipe` |
| `uv sync` (`sidecar_install.go:183`) | Null device (unset) | The `stderr` writer | The `stderr` writer |
| `prefetch_gliner.py` (`sidecar_install.go:183`) | Null device (unset) | The `stderr` writer | The `stderr` writer |

- `uv` and the model download write to the parent's **stderr** file descriptor when the writer is `os.Stderr`.
- The daemon starts in its own session (`Setsid`). After its ready line, `_detach_stdio` (`tunits.py:2876`) points descriptors 0, 1 and 2 at the null device.
- The Sidecar also guards its own stdout. It keeps the real stdout for protocol lines and rebinds `sys.stdout` to stderr (`tunits.py:3065`–`3066`, `:2971`–`2974`). GLiNER loading runs under `redirect_stdout(sys.stderr)` (`:2451`).
- No child inherits the parent's stdin either. The MCP request stream stays private.

### 3. No Direct Stdout Reference, No Default Logger

| Pattern | Hits in `main.go`, `cmd/`, `internal/` |
| --- | --- |
| `os.Stdout` | 0 |
| `fmt.Print`, `fmt.Printf`, `fmt.Println` | 0 |
| `print(`, `println(` | 0 |
| `log.*`, `slog.*` | 0 |
| `os.Stderr` | 1 (`main.go:12`) |
| `panic(` | 8, all at start-up over embedded data or flag set-up |

- The panic sites are `cmd/analyze.go:70`, `internal/cogload/lemma.go:56`, `tagger.go:55`, `baseword.go:150` and `:154`, and three in `internal/textstat/syllable/`. A panic writes to stderr and kills the server.
- `goldmark` contains `fmt.Printf` calls, but only inside its `Dump` debug methods. The repository never calls `Dump`.
- `scripts/` tools reference `os.Stdout`. They are separate binaries and are out of scope.

### 4. What the OpenTelemetry Bootstrap Prints

| When | Output | Stream |
| --- | --- | --- |
| No `OTEL_EXPORTER_OTLP_*` endpoint set | Nothing. No exporter is attached (`cmd/telemetry.go:134`, `:149`). | — |
| Set-up fails | Nothing printed. `PersistentPreRunE` returns the error (`:58`–`:60`). | Via `main.go:12` |
| Shutdown fails | `telemetry shutdown: <err>` (`:83`) | stderr, through `rootCmd` |
| Export fails while running | The SDK's default error handler calls `log.Print`. | stderr |
| SDK internal errors | The SDK's default logger is `stdr` over `log.New(os.Stderr, …)`. It shows errors only. | stderr |

- No `stdouttrace` or `stdoutmetric` exporter is linked. Only OTLP over HTTP is.
- `otel.SetErrorHandler` and `otel.SetLogger` are never called, so the SDK defaults apply.
- The bootstrap hangs on the root command. `PersistentPreRunE` (`:56`) starts one span per process. `cobra.OnFinalize` (`:72`) flushes at exit.
- For a long-lived server, that span lasts the whole session. Batched spans leave only on the batcher's timer or at exit.

### 5. How `sidecar install` Reports Progress

- `runSidecarInstall(ctx, stdout, stderr io.Writer, dir)` (`cmd/sidecar_install.go:96`) already takes both writers.
- Progress is the raw `uv` and Hugging Face output. It all goes to the `stderr` writer (`:185`–`:186`).
- The only stdout line is the final `Installed sidecar: <python>` (`:126`).
- **Redirection works today.** A caller can pass `io.Discard`, a buffer, or a line-splitting writer for both arguments.
- When the writer is not an `*os.File`, `os/exec` copies through a pipe. Progress bars then arrive as plain text with carriage returns.
- There is no structured progress. The function reports no phase, no percentage and no byte count.
- The exec seam is a package variable, `runSidecarTool` (`:29`). The install root, the `uv` lookup and the environment all read process globals.

### 6. Other Hazards for a stdio Server

| Hazard | Site | Why it matters |
| --- | --- | --- |
| Reads process stdin | `cmd/analyze.go:97`, `:142` | `analyze` with no arguments, or with `-`, would consume MCP requests. |
| Mutates the process environment | `cmd/sidecar.go:125`, `cmd/sidecar_platform.go:121` | `resolveSidecarPython` may set `SESAME_MODEL_CACHE` for the whole process. |
| Shared output writer | `cmd/root.go:9` | `rootCmd.SetOut` would redirect every command, including `mcp`. |
| Working-directory default | `cmd/vocabulary.go:182`, `cmd/preferences.go:174` | `vocabulary list` and `preferences list` resolve from `.`, which an MCP host chooses. |
| Stderr text is unescaped | `cmd/sidecar.go:377`, `cmd/telemetry.go:83` | Harmless to JSON-RPC. Hosts usually log stderr. |

## Refactors a Spec Would Need to Require

1. **Tool handlers MUST call library functions, never `runCogload`, `runAnalyze` or another `run*` command function.** No handler may receive the real stdout.
2. **The `cogload` JSON payload builder MUST be split from its writer**, so a handler gets the payload as a value. The same split applies to `analyze`, `vocabulary list` and `preferences list`.
3. **The `mcp` command MUST own stdout exclusively.** The JSON-RPC transport is the only holder of the real stdout. Any helper that needs a writer gets a buffer or stderr.
4. **`lazySidecar.stop` and the telemetry finalizer MUST stop writing through the global `rootCmd`.** They need an injected writer, or they return the error.
5. **The server MUST install an OpenTelemetry error handler and logger** that cannot reach stdout, and decide a span and flush policy per tool call instead of per process.
6. **`sidecar install` behind MCP MUST pass explicit writers** and never the process stdout. The spec should say whether progress is discarded, logged to stderr, or surfaced as MCP progress notifications.
7. **Text input MUST arrive as tool arguments.** No handler may read the process stdin.
8. **Path-relative lookups MUST take an explicit directory** instead of the working directory.
9. **A regression test MUST assert stdout purity.** It runs each tool over a real stdio pipe and fails on any byte that is not a JSON-RPC frame. It should cover the Sidecar-missing, Sidecar-failing and bad-preferences paths.
10. **Panics MUST be contained per tool call**, so a start-up or handler panic becomes a JSON-RPC error instead of a dead server.
