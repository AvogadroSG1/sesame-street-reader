# Trigger & Usage-Logging Hooks

Optional deterministic hooks for **Claude Code** and **OpenAI Codex** backed by one stdlib-only Python 3 script (`python_skills_hook.py`).

> **Using OMP or Pi?** See [`extensions/README.md`](../extensions/README.md) for the native TypeScript extension and package install (`omp plugin install` / `pi install`).

## What It Does

1. **`SessionStart`** — Detects Python workspaces (`pyproject.toml`, `setup.py`, `setup.cfg`, `requirements.txt`, `uv.lock`, `poetry.lock`, `Pipfile`, or `*.py` in `cwd`) at startup/resume/compaction and injects a one-line `additionalContext` nudge pointing to `index.md` and `python.md`.
2. **`PreToolUse`** *(optional, useful for polyglot/monorepos)* — Watches file/patch/shell inputs for `*.py`, `*.pyi`, `pyproject.toml`, `requirements*.txt`, or Python tooling (`pytest`, `ruff`, `mypy`, `pyright`, `uv`, `poetry`, `pip`) and injects the same nudge **at most once per session**.
3. **`PostToolUse`** *(silent, zero model tokens)* — Logs bundle reads to `~/.local/state/python-skills/usage.jsonl` (`hook_nudged`, `router_loaded`, `index_read`, `baseline_read`, `guide_read`, `reference_read`). On Codex, only explicit file-read commands (`cat`, `sed`, `head`, `tail`, `nl`, `bat`, `less`, `more`) are counted; broad searches (`rg`, `grep`, `find`) are excluded.

## Setup

### Install via APM

Run from the **project where you want to use the skill** (not inside a `python-skills` checkout). Pick one target, or pass `--target claude,codex` deliberately to install for both:

```sh
apm install AvogadroSG1/python-skills --target claude
apm install AvogadroSG1/python-skills --target codex
# Local checkout alternative (select the entire bundle, not SKILL.md):
apm install "/absolute/path/to/python-skills" --target codex
```

- **Consumer vs. producer scope**: Bare `apm install` replays dependencies declared in a consumer project's `apm.yml`; it is not a producer self-install. The publisher's `targets: [codex, claude]` in `python-skills/apm.yml` is a compatibility filter, not consumer target detection. If you add this package to an existing consumer whose `apm.yml` has no `targets:` entry, keep passing `--target` on reruns or declare your desired targets in that consumer manifest.
- **Deployed layout**: Passing an explicit `--target` creates its native directory (including `.codex/`) as needed. Verify that `index.md`, `python.md`, and the category trees are present beside `SKILL.md`.

| Target | Project Router Skill | Native Hook Config |
| --- | --- | --- |
| **Claude Code** (`claude`) | `.claude/skills/python-skills/SKILL.md` | `.claude/settings.json` |
| **OpenAI Codex** (`codex`) | `.agents/skills/python-skills/SKILL.md` | `.codex/hooks.json` |

- **Hook registration**: On a dependency install, APM separately discovers `hooks/hooks.json`, copies `python_skills_hook.py` into `.claude/hooks/python-skills/` or `.codex/hooks/python-skills/`, and rewrites its `./python_skills_hook.py` reference in the native hook config. Do not paste the producer's relative command directly into native settings.
- **Troubleshooting**:
  - *No target detected or incompatible target*: pass `--target claude`, `--target codex`, or `--target claude,codex` explicitly.
  - *Repository inaccessible or not found*: check repository access with your existing credentials and see [APM authentication](https://microsoft.github.io/apm/getting-started/authentication/), or install from an absolute local checkout directory.
  - *Router installed but hook parked*: inspect with `apm approve --pending`, then follow [review and approval](https://microsoft.github.io/apm/consumer/approve-executables/) only if authorized; on Codex, also complete trust review via `/hooks` as applicable.
  - *Codex hooks fail only from a subdirectory*: restart Codex at the consumer project root and inspect its generated hook command; APM's project Codex script references are relative and [Codex runs commands from session cwd](https://developers.openai.com/codex/hooks).

### Manual Setup

Use this as a separate alternative when not installing via APM (do not combine with an APM install). Replace `/PATH/TO/python-skills` with your installed skill path (e.g. `~/.agents/skills/python-skills`, `~/.claude/skills/python-skills`, or your local checkout):

- **Claude Code**: merge [`examples/claude-settings.json`](examples/claude-settings.json) into `~/.claude/settings.json` (or `.claude/settings.json`).
- **Codex**: merge [`examples/codex-hooks.json`](examples/codex-hooks.json) into `~/.codex/hooks.json` (or `.codex/hooks.json`), then review and trust via `/hooks`.

## Environment Overrides

- `PYTHON_SKILLS_ROOT` — Override the resolved bundle root path (defaults to the parent directory of `hooks/`).
- `PYTHON_SKILLS_LOG_DIR` — Override where `usage.jsonl` is stored (defaults to `~/.local/state/python-skills`).

## Viewing the Feedback Report

```sh
python3 /PATH/TO/python-skills/scripts/usage_report.py
```
