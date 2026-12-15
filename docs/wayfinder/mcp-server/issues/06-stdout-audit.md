# Stdout writes on the code paths the server will reuse

- Type: research
- Status: resolved
- Blocked by: none
- Beads: `ssr-7yr.6`

## Question

Which code paths behind cogload, preferences, vocabulary, sidecar install, and the OpenTelemetry bootstrap write to stdout? Say whether each is reachable from a library call or only from the Cobra layer.

## Answer

Stdout is clean below the Cobra layer. Full findings: [stdout audit](../../../research/mcp-stdout-audit.md).

- **Library code.** Nothing in `internal/` writes to stdout or stderr.
- **Child processes.** None inherits stdout.
- **Measurement.** `cogload.New(...).Analyze` returns data and is callable as a library.
- **Gap.** The `cogload --json` payload types, target-diff logic, and Sidecar lazy start are unexported in `cmd/`.
- **Hazards.** `analyze` reads process stdin. Eight start-up `panic` sites exist. Telemetry uses one span per process.
- **Refactors.** The audit lists ten spec-level requirements.
