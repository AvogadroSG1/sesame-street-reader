# Windows Sidecar cold start and metric parity (ssr-rx6.4)

Measured on 2026-12-04 in [run 47404897165](https://github.com/AvogadroSG1/sesame-street-reader/actions/runs/47404897165). The runners were `windows-2025` (amd64, 4 CPU) and `macos-15` (arm64, 3 CPU). Both used uv 0.13.13 and the locked `sidecar/uv.lock`.

The raw report is in [`windows-sidecar-measure-report.md`](windows-sidecar-measure-report.md).

## Verdict

- All 13 metrics are available on Windows, and spaCy and GLiNER both load.
- Two workarounds were needed, and no others.
- Line endings change nothing.
- Two output differences remain. Neither one comes from the Sidecar.

## Workarounds needed

| # | Workaround | Why |
|---|---|---|
| 1 | Write `tunits.py` to a temp file named by its content hash, then run `python <file>` instead of `python -c`. | The 103 KB script exceeds the 32,767-character command line. |
| 2 | Look up `.venv\Scripts\python.exe` on Windows. | uv venvs on Windows have no `bin/`. |

Not needed:

- `PYTHONUTF8`: no console encoding errors appeared.
- A line-ending fix.
- A model-cache override: the default Hugging Face cache worked.

## Timings (seconds)

"Cold start" spans from process launch to the ready line with both models loaded.

| Measure | windows-2025 | macos-15 |
|---|---|---|
| Cold start p50 (n = 7) | 4.35 | 13.52 |
| Cold start p90 (first run, cold disk cache) | 11.13 | 33.76 |
| Warm start, steady state | 4.2 to 4.4 | 12.0 to 13.9 |
| Warm time per document, p50 (91 docs) | 0.48 | 1.07 |
| Warm time per document, p90 | 15.83 | 28.96 |
| Warm seconds per KB of Markdown | 0.67 | 1.24 |
| Slowest document (53 KB) | 55.9 | 97.7 |
| `cogload --json` end to end, 2 KB doc, stdio | 7.4 to 7.8 | 13.8 to 21.9 |
| `cogload --json`, same doc, warm daemon | n/a (no daemon) | 4.2 to 6.9 |
| `sidecar install` (sync + model prefetch) | 63 | 18 |
| Size of the Sidecar venv dir | 2.0 GB | 1.0 GB |

Each stdio run on Windows pays about 4 to 7 s before the first document. The macOS runner is slower than a developer Mac, so compare the hosts by ratio, not by absolute time.

## Output parity

The comparison covers 91 documents:

- Repo docs, ADRs, plans, research, and legacy examples.
- `testdata/l2sca`.
- The 54 diagrammable benchmark cases and the action-unit sentences.

A user Vocabulary Set and a preferences file were installed in each OS's default config dir (`%AppData%` on Windows).

| Check | Result |
|---|---|
| Metric values other than Flesch-Kincaid Grade | Identical on all 91 docs |
| Flesch-Kincaid Grade | Differs in the last bits (max 7.1e-15) in 41 sections and 8 documents |
| Byte-identical tables | 88 of 91. Three tables flip one FKGL digit at a `.xx5` boundary (for example 4.22 vs 4.21) |
| `vocabulary.sets[].path` for the built-in set | `built-in\engineering.toml` on Windows, `built-in/engineering.toml` on macOS |
| User-layer preferences and vocabulary | Found and applied the same way; paths are OS-native |
| CRLF checkout vs LF checkout on Windows | Identical on all 91 docs (JSON and tables) |

### Finding 1: FKGL drift is an arm64 FMA issue, not a Windows issue

Go may fuse `x*y + z` into one FMA instruction on arm64, but not on amd64. FKGL computes `(0.39 * sentenceLength) + (11.8 * syllables) - 15.59` (`internal/textstat/metrics.go:59`).

On one Mac, the two builds disagree on the `SETUP.md` section whose table flipped:

| Build | FKGL |
|---|---|
| amd64 (Rosetta) | `4.215` |
| arm64 | `4.215000000000003` |

Windows x64 therefore matches amd64 everywhere. Apple Silicon macOS is the build that drifts.

The Go spec gives the fix: an explicit `float64(...)` conversion around each product stops fusion. A check that compares arm64 and amd64 output would catch a regression.

### Finding 2: the built-in vocabulary path uses the OS separator

`internal/vocabulary/parse.go:69` builds the display path with `filepath.Join(layer.Display, name)`. For the built-in layer, the path is virtual, so `path.Join` gives `built-in/engineering.toml` on every OS. User-layer paths stay OS-native.

## Not covered

- The folder cascade for preferences and vocabulary: no `.sesame-street-reader/` or `cogload-preferences.toml` exists between the docs and the volume root. Only the user layer was exercised.
- Windows on Arm and Smart App Control: the runner has Smart App Control off.
- Install Script and package-manager flows: `sidecar install` ran into the default `~/.local/share` root.
