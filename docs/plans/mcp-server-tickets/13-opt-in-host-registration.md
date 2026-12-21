# 13: Opt-in host registration: mcp register for Codex, Pi and Oh My Pi

- Type: feature
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [03](03-folder-grants-and-inline-text-for-measurement.md), [09](09-model-consent-detached-setup-and-manual-repair.md)
- Decisions: [16](../../wayfinder/mcp-server/issues/16-host-registration.md#answer), [11](../../wayfinder/mcp-server/issues/11-release-channels.md#answer)

## What to build

A CLI user opts into MCP for one host. Installers never touch host settings.

- Check the host version and required commands before registering.
- Save `ask` when the mode is omitted, even if the shell says otherwise.
- When both folder flags are omitted, save the registration directory as read-only.
- Reject an implicit home or root grant and any empty folder group.
- Serialize runs, recheck before adding and read back afterwards.
- Never replace or remove an entry automatically.
- Provide manual setup and removal steps.

## Acceptance

- **Given** a supported host and an installed CLI.
- **When** the user runs mcp register for that host.
- **Then** one per-user stdio entry is saved with a verified stable executable, folder arguments and an explicit consent mode, an exact match causes no write, a conflict stops with recovery steps.
- **And** Oh My Pi gets one mergeable JSON object on stdout.

- [x] Fake host CLIs cover absent, identical, different and disabled entries for Codex and Pi.
- [x] Unsupported versions and missing hosts fall back to manual instructions without claiming success.
- [x] Homebrew, Scoop and Install Script paths resolve to their stable spelling. `--executable` overrides.
- [x] Oh My Pi output is one JSON object on stdout with status on stderr and exit 0.
- [x] Registration never starts model setup.

## Progress

Fake host CLIs cover absent, identical, different and disabled entries for Codex and Pi. For review: the Codex list JSON shape, the Pi entry shape and the disabled markers are assumptions, since no real host ran here. Fallbacks and conflicts exit 1; usage problems exit 2.
