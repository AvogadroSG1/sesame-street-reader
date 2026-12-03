# ADR 0005: Layered TOML Metric Preferences and Top-Down Folder Cascade

- Status: Accepted
- Date: 2026-12-02

## Context and Problem Statement

`sesame-street-reader cogload` measures thirteen **Cognitive Load Reading and Writing Metrics**. Previously, the CLI reported scores only and offered no way to save personal or team **Target Values**.

Teams often want different reading goals across folders. A user may prefer light prose by default, while `docs/guides/` needs tighter limits than `docs/architecture/`. At the same time, **Reading Load Posture** changes by reader and task. Built-in target presets or CI failure gates would break that neutrality.

This repo already uses TOML (`github.com/BurntSushi/toml`) for **Vocabulary Sets**. However, **Vocabulary Sets** load only the single nearest `.sesame-street-reader/vocabulary/` folder up to `.git` and allow `mode = "override"`. Metric targets need clear, stable rules before teams commit preference files to Git repos.

## Decision Drivers

- **Keep unconfigured runs neutral:** Ship zero built-in targets and keep the 3-column Document table unchanged when no targets exist.
- **Stay purely diagnostic:** Exit `0` from `cogload` even when scores exceed configured **Target Values**.
- **Avoid copy-pasting across subfolders:** Let personal defaults (**User Preferences**) and nested folders (**Project Config**) override only the metrics that differ.
- **Prevent silent config surprises:** Avoid picking up stray files in `$HOME` outside Git, and reject duplicate configs in the same folder.
- **Reuse existing patterns:** Keep `github.com/BurntSushi/toml` and `vocabulary.UserDir()` XDG path rules.

## Considered Options

| Dimension | Rejected Alternative | Chosen Design | Trade-off |
| --- | --- | --- | --- |
| Built-in targets & gating | Ship default presets and a `--check` non-zero exit flag | Ship zero built-in targets; stay diagnostic (exit `0`) | CI gates must read `cogload --json` externally. Interactive runs stay neutral. |
| Ancestor discovery | Nearest-only match (like `vocabulary.RepoLayer`) | Cascade top-down through every ancestor up to `.git` (or before `$HOME` outside Git, else `/`) | Subfolders inherit parent targets cleanly. Teams can inspect merged layers with `preferences list`. |
| Folder placement | Hidden `.sesame-street-reader/` only, or silent priority between hidden and visible files | Allow either hidden or visible file; fail fast (exit `1`) if both exist in one folder | Users pick hidden (CLI default) or visible (`--visible`) with zero silent shadowing. |
| Reset & unset syntax | Allow `mode = "override"` or TOML `unset` markers | Override leaf-by-leaf only (no `mode = "override"`, no TOML `unset`) | Keeps the schema simple and predictable. Subfolders cannot erase inherited targets without editing the ancestor file. |

## Decision Outcome

Chosen design: **Layered TOML `cogload-preferences.toml` with top-down leaf inheritance, dual hidden/visible placement with fail-fast collisions, and zero built-in targets.**

| Rule | Behavior |
| --- | --- |
| **User Preferences path** | `<config dir>/sesame-street-reader/cogload-preferences.toml`, using the same `<config dir>` resolution as `vocabulary.UserDir()`. A missing file loads zero targets. |
| **Project Config placement** | Each folder may hold `.sesame-street-reader/cogload-preferences.toml` (hidden) or `cogload-preferences.toml` (visible). Both in one folder fails fast (exit `1`). |
| **Walk ceiling (inside Git)** | Walk up from lexical `filepath.Abs(filepath.Dir(file))` and stop *after* the nearest folder with `.git`. |
| **Walk ceiling (outside Git)** | Under `$HOME`, stop *before* `$HOME`. Outside `$HOME` (such as `/tmp`), walk to `/`. Never double-load the User Preferences file. |
| **Merge order & attribution** | Merge **User Preferences** → shallowest **Project Config** → document folder **Project Config**, one leaf key at a time. Track `"user"` or `"project"` plus the winning path. |
| **Validation & exit codes** | Fail fast on bad TOML, wrong-case or unknown keys, floats on integer keys, or out-of-bounds values (`1` on files, `2` on CLI args). Always exit `0` when `cogload` exceeds a target. |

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
