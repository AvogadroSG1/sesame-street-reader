# ADR 0005: Layered TOML Metric Preferences and Top-Down Folder Cascade

- Status: Accepted
- Date: 2026-12-02

## Context and Problem Statement

`sesame-street-reader cogload` measures thirteen **Cognitive Load Reading and Writing Metrics**. Previously, the CLI reported scores only and offered no way to save personal or team **Target Values**.

Teams often want different reading goals across folders. A user may prefer light prose by default, while `docs/guides/` needs tighter limits than `docs/architecture/`. At the same time, **Reading Load Posture** changes by reader and task. Built-in target presets or CI failure gates would break that neutrality.

This repo already uses TOML (`github.com/BurntSushi/toml`) for **Vocabulary Sets**. However, **Vocabulary Sets** load only the single nearest `.sesame-street-reader/vocabulary/` folder up to `.git` and allow `mode = "override"`. Metric preferences need strict TOML 1.0 syntax checks (such as rejecting extensions to closed inline tables) and clear, bounded discovery rules before teams commit preference files to Git repos.

## Decision Drivers

- **Keep unconfigured runs neutral:** Ship zero built-in targets and keep the 3-column Document table unchanged when no targets exist.
- **Stay purely diagnostic:** Exit `0` from `cogload` even when scores exceed configured **Target Values**.
- **Avoid copy-pasting across subfolders:** Let personal defaults (**User Preferences**) and nested folders (**Project Config**) override only the metrics that differ.
- **Prevent silent config surprises:** Bound ancestor discovery to `.git` roots or directories strictly below `$HOME`. Exclude `/` and Unix group- or other-writable directories, and reject duplicate configs in one folder.
- **Keep metrics available on preference errors:** Let `preferences` fail fast for diagnosis. In `cogload`, warn once on stderr, drop all targets, record the span error, and still print metrics.
- **Reuse existing patterns:** Keep `vocabulary.UserDir()` XDG path rules. Use `github.com/pelletier/go-toml/v2` for strict preference TOML while keeping `github.com/BurntSushi/toml` for Vocabulary Sets.

## Considered Options

| Dimension | Rejected Alternative | Chosen Design | Trade-off |
| --- | --- | --- | --- |
| Built-in targets & gating | Ship default presets and a `--check` non-zero exit flag | Ship zero built-in targets; stay diagnostic (exit `0`) | CI gates must read `cogload --json` externally. Interactive runs stay neutral. |
| Ancestor discovery | Nearest-only match (like `vocabulary.RepoLayer`), or unbounded walk to `/` | Select boundary first: `.git` root (inclusive), non-Git `$HOME` (strictly below), or starting directory only outside both; stop before `/` or Unix group-/other-writable directories | Subfolders inherit parent targets cleanly without trusting shared or unrelated outer directories. |
| Folder placement | Hidden `.sesame-street-reader/` only, or silent priority between hidden and visible files | Allow either hidden or visible file; reject same-folder collisions naming both paths | Users pick hidden (CLI default) or visible (`--visible`) with zero silent shadowing. |
| Reset & unset syntax | Allow `mode = "override"` or TOML `unset` markers | Override leaf-by-leaf only (no `mode = "override"`, no TOML `unset`) | Keeps the schema simple and predictable. Subfolders cannot erase inherited targets without editing the ancestor file. |

## Decision Outcome

Chosen design: **Layered TOML `cogload-preferences.toml` with boundary-first top-down leaf inheritance, strict `pelletier/go-toml/v2` parsing with a 1 MiB read cap, dual hidden/visible placement, and zero built-in targets.**

| Rule | Behavior |
| --- | --- |
| **User Preferences path** | `<config dir>/sesame-street-reader/cogload-preferences.toml`, using the same `<config dir>` resolution as `vocabulary.UserDir()`. A missing file loads zero targets. |
| **Project Config placement** | Each folder may hold `.sesame-street-reader/cogload-preferences.toml` (hidden) or `cogload-preferences.toml` (visible). Both in one folder fails with both paths named. |
| **Boundary selection** | Scan upward from lexical `filepath.Abs(filepath.Dir(file))` before inspecting any Project Config files. Exclude `/` and (on Unix) group- or other-writable directories (`mode & 0o022 != 0`) before checking `.git`. |
| **Walk ceiling (inside Git)** | Inspect the document directory through the nearest `.git` root, inclusive. |
| **Walk ceiling (outside Git)** | Under non-Git `$HOME`, inspect only directories strictly below `$HOME`. Outside both `.git` and `$HOME` (or when an excluded ceiling stops the scan first), inspect only the starting directory if it passed the boundary check. Never double-load the User Preferences file. |
| **Merge order & attribution** | Merge **User Preferences** → shallowest **Project Config** → document folder **Project Config**, one leaf key at a time. Track `"user"` or `"project"` plus the winning path. |
| **Validation & exit codes** | Parse with `pelletier/go-toml/v2` (max 1 MiB). `preferences` fails fast (`1` on file/config errors, `2` on CLI args) and rejects managed-parent symlinks on all writes plus leaf symlinks on `set` and `unset` (`init` keeps existing leaf entries). `cogload` warns once on stderr, discards all preferences, records the span error, and exits `0` when analysis succeeds. Always exit `0` when `cogload` exceeds a target. |

## Consequences

- **Positive:** Unconfigured repos stay 100% backwards-compatible and posture-neutral.
- **Positive:** Teams set repo-wide targets once and override one or two leaves per subfolder.
- **Positive:** Fail-fast collision and schema checks prevent silent drift across nested folders.
- **Negative:** Discovery differs from `vocabulary.RepoLayer` (top-down cascade without `mode = "override"` rather than nearest-only). This ADR records that choice so future maintainers do not merge them by mistake.
- **Negative:** A subfolder cannot unset an inherited target inside TOML. An explicit opt-in syntax can be added later if needed.

## Links

- `CONTEXT.md`
- `docs/plans/metric-preferences.md`
- `internal/vocabulary/layers.go`
