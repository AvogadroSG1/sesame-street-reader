---
name: python-skills
description: "Progressively disclosed Python engineering knowledge base (OKF v0.3). Use when writing, reviewing, testing, profiling, packaging, or debugging Python code."
paths:
  - "**/*.py"
  - "**/*.pyi"
  - "pyproject.toml"
  - "setup.py"
  - "setup.cfg"
  - "requirements*.txt"
  - "uv.lock"
  - "poetry.lock"
  - "ruff.toml"
  - ".ruff.toml"
  - "mypy.ini"
  - "pytest.ini"
---

# Python Skills Router

This is a **progressive-disclosure** Python knowledge bundle (OKF v0.3, canonical root at [index.md](index.md)). Do **not** load multiple guides upfront — follow the 3-step funnel:

1. **Check precedence first**: Project-declared conventions > [Baseline Guide](python.md) (personal defaults) > specialized Topic Guide. Load [python.md](python.md) when editing Python code in a repo without explicit style rules.
2. **Pick 1–2 matching categories below** using the tags and descriptions; ignore unrelated categories.
3. **Open that Category Index**, then read **only** the specific `guide.md` (or deep `references/*.md`) needed for the task.

## Categories

* [Style, Structure & Anti-Patterns](style-structure/index.md) — Code style, Ruff formatting, docstrings, `src/` project layout, `__all__` public APIs, and code-review anti-patterns. `tags: style-structure, style, ruff, layout, modules, anti-patterns`
* [Core Language & Design](core-language/index.md) — Design principles (KISS, SRP, DI), strict static typing, exception hierarchies, validation, and sync/async context managers. `tags: core-language, design-patterns, typing, errors, exceptions, context-managers`
* [Testing & Performance](testing-performance/index.md) — `pytest` suites, fixtures, mocking, TDD, `cProfile` CPU profiling, and memory optimization. `tags: testing-performance, pytest, fixtures, mocking, profiling, optimization`
* [Reliability & Operations](reliability-operations/index.md) — Retries, backoff, timeouts, circuit breakers, structured logging, metrics, tracing, and background job queues. `tags: reliability-operations, resilience, observability, logging, tracing, background-jobs`
* [Configuration & Packaging](config-packaging/index.md) — `pydantic-settings`, environment variables, secrets, `pyproject.toml`, wheels, CLI entry points, and PyPI publishing. `tags: config-packaging, configuration, pydantic-settings, packaging, pyproject, pypi`
