# 09: Model consent, detached setup and manual repair

- Type: feature
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [02](02-walking-skeleton.md)
- Decisions: [10](../../wayfinder/mcp-server/issues/10-auto-install-consent.md#answer), [04](../../wayfinder/mcp-server/issues/04-long-running-operations.md#answer)

## What to build

A first-time user approves the model download. An offline user keeps writing with the available metrics.

- Read `SESAME_MCP_AUTO_INSTALL` at launch.
- Invalid values select `never` and warn once on stderr.
- Under `ask`, a matching retry approves one attempt after form elicitation.
- Decline or cancellation suppresses prompts for the session.
- Only missing managed files can trigger setup.
- Set discovery hints per mode.

- Share one lock and persistent install state per root.
- Detach approved setup.
- After failure or interruption, require manual repair and supply the command for the running executable and effective root.
- For a broken interpreter override, explain the fix instead.
- Later calls detect recovery.

## Acceptance

- **Given** missing managed model files.
- **When** a measurement runs under ask, always or never.
- **Then** setup starts only as that mode allows, the call returns the seven Go metrics promptly with stage and gap reasons, approved setup survives host exit.
- **And** a failed setup yields a shell-quoted repair command.

- [x] Table-driven cases with a controlled installer cover all three modes and hosts without prompts.
- [x] An inference failure or broken override never starts setup.
- [x] Results during setup keep all Go metrics and any working model results, with reasons for gaps.
- [x] Concurrent calls at one root start at most one install.
- [x] A later call after repair returns all thirteen metrics.

## Progress

- 2026-12-20: Done. `internal/sidecarsetup` holds the lock, the state file and the detached launch. `features/36_mcp_model_consent.feature` covers the three modes with a stand-in installer. A hand replay confirmed the prompt, a decline and the repair command. Pull request: [#33](https://github.com/AvogadroSG1/sesame-street-reader/pull/33).
- The decision gives no literal prompt text, so the form message and its one `install` field are new and open to review.
- The Windows detach and lock code compiles but ran on no Windows machine here. The detached-survival test is Unix-only.
- The ready handshake and the rule against dialling a daemon during setup belong to Work Item 11.
