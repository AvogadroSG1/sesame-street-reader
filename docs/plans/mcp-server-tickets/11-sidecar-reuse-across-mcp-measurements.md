# 11: Sidecar reuse across MCP measurements

- Type: feature
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [09](09-model-consent-detached-setup-and-manual-repair.md)
- Decisions: [20](../../wayfinder/mcp-server/issues/20-sidecar-reuse.md#answer)

## What to build

A frequent reviewer gets fast successive checks. A busy worker never blocks the Go metrics.

- On Unix, open a fresh daemon socket per measurement.
- On Windows or Unix private stdio, reuse one healthy child per server for ten idle minutes.
- Coordinate installer mutation with worker startup through the ready handshake.
- Publish a new revision atomically after each install or repair, shared by CLI and MCP in the daemon key.
- Retire stale workers.
- Cancel only the affected waiter.
- Discard failed batches without replay.
- On exit, reap owned children and leave shared daemons and installers alone.

## Acceptance

- **Given** successive and concurrent measurements.
- **When** the Sidecar is warm, busy or mid-install.
- **Then** calls reuse loaded models without caching any Document, queue one exclusive turn in arrival order, return Go metrics with a busy reason after 25 seconds.
- **And** never dial a daemon during setup at that root.

- [x] Controlled clocks and workers cover queueing, the 25-second wait and the idle timer on both transports.
- [x] A repair replaces a warm worker even when its path stays the same.
- [x] Cancelling one call leaves other waiters intact.
- [x] No Document, parse or index survives a call.

## Progress

Controlled clocks and workers prove queueing, the 25-second wait and the idle timer on both transports. CLI change required by decision 20: cogload does not start a Sidecar while an installer owns the managed root. The BDD scenarios are Unix-only; Windows relies on the Go tests. The busy reason wording is new.
