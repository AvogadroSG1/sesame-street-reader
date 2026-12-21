# 12: Tool call telemetry without private content

- Type: feature
- Status: claimed
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [04](04-section-index-paging-and-result-size-limits.md)
- Decisions: [19](../../wayfinder/mcp-server/issues/19-tool-telemetry.md#answer)

## What to build

An operator diagnoses slow tools without collecting drafts.

- Start an independent server trace per dispatched attempt before validation.
- Finish exactly once when the response is ready.
- Preserve committed outcomes across disconnects.
- Keep export off without endpoints.
- An export failure leaves the service usable with one generic stderr warning.
- Give both providers one five-second shutdown budget.
- Use the shared tracer and meter.

## Acceptance

- **Given** OTLP endpoints are configured.
- **When** tools succeed, fail and disconnect.
- **Then** each attempt exports one independent trace and metrics for active calls, completed calls, duration and both final byte counts with fixed labels.
- **And** no request content, path, setting or raw error appears.

- [ ] A local collector test captures the signals and finds no private markers.
- [ ] Byte counts match the raw stdio result sizes.
- [ ] With no endpoint, the server stays silent.
- [ ] The existing telemetry test still passes.

## Progress

Nothing yet. Append dated notes here.
