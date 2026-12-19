# 01: Prefactor: stream-safe measurement builders

- Beads: `ssr-5fa.1`
- Type: task
- Status: ready-for-agent
- Blocked by: None (can start immediately)
- Decisions: 06 (stdout audit)

## What to build

Make the change easy. Handlers must later call libraries directly, so the measurement and settings logic has to work without the process streams.

Extract the CLI payload builders, target differences and lazy Sidecar startup. Pass directories, environment and writers explicitly. Isolate child process streams.

## Acceptance

- **Given** the existing CLI commands.
- **When** the payload builders, target differences and lazy Sidecar startup are extracted into directly callable libraries.
- **Then** every CLI output and exit code stays byte-identical and no extracted path writes to stdout or reads stdin.

- [ ] Measurement and settings values come from builders that take explicit directories, environment and writers.
- [ ] No extracted path reads stdin or writes stdout. Child streams are isolated.
- [ ] CLI output and exit codes are unchanged. The BDD suite and parity corpus pass.
