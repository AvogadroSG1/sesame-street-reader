# OMP & Pi Extension

First-class TypeScript extension (`python-skills.ts`) for **OMP** (`@oh-my-pi/pi-coding-agent`) and **Pi** (`@earendil-works/pi-coding-agent` / `@mariozechner/pi-coding-agent`), with zero runtime dependencies beyond Node.js built-ins.

This repository ships a root [`package.json`](../package.json) with both `omp` and `pi` manifests so it can be installed directly as a package or plugin.

## What It Does

1. **Python workspace nudge (`before_agent_start`)** — Detects Python workspaces (`pyproject.toml`, `setup.py`, `setup.cfg`, `requirements.txt`, `uv.lock`, `poetry.lock`, `Pipfile`, or `*.py` in `cwd` or one level down) on session start, compaction, clear, switch, or tree navigation and injects a hidden nudge pointing to `index.md` and `python.md`.
2. **Polyglot repo fallback (`tool_call`)** — Watches `read`, `edit`, `write`, `bash`, `ast_grep`, and `ast_edit` inputs for `*.py`, `*.pyi`, `pyproject.toml`, `requirements*.txt`, or Python tooling (`pytest`, `ruff`, `mypy`, `pyright`, `uv`, `poetry`, `pip`) and injects the same nudge **at most once per context window** (via `additionalContext` on OMP and a hidden `steer` message on Pi).
3. **Silent usage telemetry (`tool_result`)** — Logs bundle reads (`read`, including OMP `skill://python-skills/...` URIs and line selectors, plus explicit `bash` reads via `cat`, `sed`, `head`, `tail`, `nl`, `bat`, `less`, `more`) to `~/.local/state/python-skills/usage.jsonl` with `harness: "omp"` or `"pi"`, compatible with [`scripts/usage_report.py`](../scripts/usage_report.py).

## Setup

### Pi (`pi`)

Install the repository directly as a Pi package (registers both the extension and `SKILL.md`):

```sh
# Global (~/.pi/agent/settings.json)
pi install git:github.com/AvogadroSG1/python-skills

# Project-local (.pi/settings.json)
pi install -l git:github.com/AvogadroSG1/python-skills

# From a local checkout
pi install /PATH/TO/python-skills

# One-shot trial without modifying settings
pi -e /PATH/TO/python-skills
```

### OMP (`omp`)

Install the repository directly as an OMP plugin:

```sh
# Global plugin install from GitHub
omp plugin install git:github.com/AvogadroSG1/python-skills

# Link a local checkout
omp plugin link /PATH/TO/python-skills

# One-shot trial
omp -e /PATH/TO/python-skills
```

> **Optional `skill://python-skills` catalog entry in OMP:** Installing the plugin already gives you the full bundle, automatic nudges, and telemetry. If you also want `skill://python-skills` in OMP's skill catalog, symlink or install the repo into `~/.omp/agent/skills/python-skills` (or `~/.agents/skills/python-skills`).

### Manual Single-File Drop-In

If you prefer to copy `extensions/python-skills.ts` into an auto-discovered extensions directory instead of installing the package:

- **OMP**: copy `extensions/python-skills.ts` into `~/.omp/agent/extensions/` (global) or `.omp/extensions/` (project-local).
- **Pi**: copy `extensions/python-skills.ts` into `~/.pi/agent/extensions/` (global) or `.pi/extensions/` (project-local).

When run standalone outside the repo, the extension automatically discovers the `python-skills` bundle in `.agents/skills/python-skills`, `.claude/skills/python-skills`, `.omp/skills/python-skills`, `.omp/agent/skills/python-skills`, `.pi/skills/python-skills`, or `.pi/agent/skills/python-skills` (project-local or under `~`), or via `PYTHON_SKILLS_ROOT`.

## Environment Overrides

- `PYTHON_SKILLS_ROOT` — Override the resolved bundle root path (defaults to the repo root when installed as a package/plugin, otherwise auto-discovered from skill directories).
- `PYTHON_SKILLS_LOG_DIR` — Override where `usage.jsonl` is stored (defaults to `~/.local/state/python-skills`).

## Viewing the Feedback Report

```sh
python3 /PATH/TO/python-skills/scripts/usage_report.py
```
