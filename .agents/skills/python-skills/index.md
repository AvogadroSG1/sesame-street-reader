---
okf_version: "0.3"
title: "Python Skills Knowledge Bundle"
description: "Progressively disclosed Python engineering guidance: personal defaults, style, core language, testing, performance, reliability, configuration, and packaging."
license: MIT
---

# Baseline

* [Python Guidelines (Personal Defaults)](python.md) — Personal Python style, virtual environments, typing, project layout, testing, and tooling defaults. **Precedence:** project-declared conventions > [Baseline Guide](python.md) (`python.md`) > Topic Guide. `tags: python, baseline, style, naming, conventions`

# Categories

Open **only** the category that matches your current task; ignore the rest.

* [Style, Structure & Anti-Patterns](style-structure/index.md) — Code style, Ruff formatting, docstrings, `src/` project layout, `__all__` public APIs, and code-review anti-patterns. `tags: style-structure, style, ruff, layout, modules, anti-patterns`
* [Core Language & Design](core-language/index.md) — Design principles (KISS, SRP, DI), strict static typing, exception hierarchies, validation, and sync/async context managers. `tags: core-language, design-patterns, typing, errors, exceptions, context-managers`
* [Testing & Performance](testing-performance/index.md) — `pytest` suites, fixtures, mocking, TDD, `cProfile` CPU profiling, and memory optimization. `tags: testing-performance, pytest, fixtures, mocking, profiling, optimization`
* [Reliability & Operations](reliability-operations/index.md) — Retries, backoff, timeouts, circuit breakers, structured logging, metrics, tracing, and background job queues. `tags: reliability-operations, resilience, observability, logging, tracing, background-jobs`
* [Configuration & Packaging](config-packaging/index.md) — `pydantic-settings`, environment variables, secrets, `pyproject.toml`, wheels, CLI entry points, and PyPI publishing. `tags: config-packaging, configuration, pydantic-settings, packaging, pyproject, pypi`
