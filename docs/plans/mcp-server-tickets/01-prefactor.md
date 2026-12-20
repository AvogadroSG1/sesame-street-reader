# 01: Prefactor: stream-safe measurement builders

- Type: task
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: None (can start immediately)
- Decisions: [06](../../wayfinder/mcp-server/issues/06-stdout-audit.md#answer) (stdout audit)

## What to build

Make the change easy. Handlers must later call libraries directly, so the measurement and settings logic has to work without the process streams.

Extract the CLI payload builders, target differences and lazy Sidecar startup. Pass directories, environment and writers explicitly. Isolate child process streams.

## Acceptance

- **Given** the existing CLI commands.
- **When** the payload builders, target differences and lazy Sidecar startup are extracted into directly callable libraries.
- **Then** every CLI output and exit code stays byte-identical and no extracted path writes to stdout or reads stdin.

- [x] Measurement and settings values come from builders that take explicit directories, environment and writers.
- [x] No extracted path reads stdin or writes stdout. Child streams are isolated.
- [x] CLI output and exit codes are unchanged. The BDD suite and parity corpus pass.

## Progress

- 2026-12-20: Done. Builders live in `internal/measure`, `internal/settings` and `internal/syntaxsidecar`. `internal/hostenv` carries the directory and environment. The BDD suite passed. Old and new binaries matched byte for byte on 28 CLI runs. Pull request: [#33](https://github.com/AvogadroSG1/sesame-street-reader/pull/33).
- Left for later Work Items: the `analyze` stdin path, the telemetry finalizer and panic containment from the audit list.
