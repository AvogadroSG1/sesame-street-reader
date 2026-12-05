# Parity Gate Overview

This folder is a small, repo-like tree for the parity corpus. Its documents sit
under two levels of Project Config, so every run reads User Preferences, both
Project Config files, and all three Vocabulary Set layers.

## Why the Parity Gate Exists

The Parity Gate proves that the CLI prints the same report on every supported
runner. A Release Artifact built for macOS and a Release Artifact built for
Windows must agree on every metric, every rounded digit, and every table column.
When they drift, readers lose trust in the numbers, and writers chase changes
that were never real.

The gate runs on two runners. The macos-15 runner builds for arm64, and the
windows-2025 runner builds for amd64. Each runner installs the Sidecar, loads
spaCy and GLiNER, and measures the same documents. A final job compares the two
captures byte for byte.

## What the Gate Compares

The gate compares two kinds of output for each document:

- The JSON report, which carries every unrounded value.
- The human table, which carries every rounded digit and every padded column.

Only the host config prefixes are normalized. Built-in paths, floats, and table
digits are compared exactly as printed. A single changed digit fails the gate.

| Output | Normalized | Compared |
| --- | --- | --- |
| JSON report | Config prefixes only | Every byte |
| Human table | Config prefixes only | Every byte |

## How Teams Use the Results

Release managers read the gate before they publish a Release Artifact. If the
gate fails, they open the uploaded captures, find the first differing line, and
file a bug against the metric that moved. Writers do not need to act on a gate
failure, because the gate checks the tool, not the prose.

The Sidecar matters most here. When spaCy or GLiNER is missing, the Sidecar
marks only its own metrics unavailable. The gate treats that as a failure,
because every document must report every metric as ok on both runners.
Maintainers should keep the model cache warm, pin the uv lock, and rebuild the
runner image when the lock changes.

## Where to Go Next

Read the runbooks folder for the release-day checklist and the rollback steps.
Each runbook sets tighter targets than this overview, so the cascade shows its
inner values in every report.
