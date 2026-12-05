# Trigger & Usage-Logging Hooks

Optional deterministic hooks for **Claude Code** and **OpenAI Codex** backed by one stdlib-only Python 3 script (`python_skills_hook.py`).

> **Using OMP or Pi?** See [`extensions/README.md`](../extensions/README.md) for the native TypeScript extension and package install (`omp plugin install` / `pi install`).

## What It Does

1. **`SessionStart`** — Detects Python workspaces (`pyproject.toml`, `setup.py`, `setup.cfg`, `requirements.txt`, `uv.lock`, `poetry.lock`, `Pipfile`, or `*.py` in `cwd`) at startup/resume/compaction and injects a one-line `additionalContext` nudge pointing to `index.md` and `python.md`.
2. **`PreToolUse`** *(optional, useful for polyglot/monorepos)* — Watches file/patch/shell inputs for `*.py`, `*.pyi`, `pyproject.toml`, `requirements*.txt`, or Python tooling (`pytest`, `ruff`, `mypy`, `pyright`, `uv`, `poetry`, `pip`) and injects the same nudge **at most once per session**.
3. **`PostToolUse`** *(silent, zero model tokens)* — Logs bundle reads to `~/.local/state/python-skills/usage.jsonl` (`hook_nudged`, `router_loaded`, `index_read`, `baseline_read`, `guide_read`, `reference_read`). On Codex, only explicit file-read commands (`cat`, `sed`, `head`, `tail`, `nl`, `bat`, `less`, `more`) are counted; broad searches (`rg`, `grep`, `find`) are excluded.

## Setup

### Automatic via APM (Recommended)

`hooks/hooks.json` is discovered automatically by `apm install`:

- **Claude Code** (`target: claude`): merged into `.claude/settings.json` with script copied to `.claude/hooks/python-skills/python_skills_hook.py`.
- **Codex** (`target: codex`): merged into `.codex/hooks.json` (when `.codex/` exists) with script copied to `.codex/hooks/python-skills/python_skills_hook.py`.

### Manual Setup

Replace `/PATH/TO/python-skills` with your installed skill path (e.g. `~/.agents/skills/python-skills`, `~/.claude/skills/python-skills`, or your local checkout):

- **Claude Code**: merge [`examples/claude-settings.json`](examples/claude-settings.json) into `~/.claude/settings.json` (or `.claude/settings.json`).
- **Codex**: merge [`examples/codex-hooks.json`](examples/codex-hooks.json) into `~/.codex/hooks.json` (or `.codex/hooks.json`), then review and trust via `/hooks`.

## Environment Overrides

- `PYTHON_SKILLS_ROOT` — Override the resolved bundle root path (defaults to the parent directory of `hooks/`).
- `PYTHON_SKILLS_LOG_DIR` — Override where `usage.jsonl` is stored (defaults to `~/.local/state/python-skills`).

## Viewing the Feedback Report

```sh
python3 /PATH/TO/python-skills/scripts/usage_report.py
```
