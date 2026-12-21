# 15: Release publication and post-release smoke checks for the MCP Server

- Type: feature
- Status: claimed
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [13](13-opt-in-host-registration.md), [14](14-mcpb-bundles-for-macos-arm64-and-windows-x64-with-pull-request-validation.md)
- Decisions: [11](../../wayfinder/mcp-server/issues/11-release-channels.md#answer), [13](../../wayfinder/mcp-server/issues/13-verification.md#answer)

## What to build

A team member verifies the download. Users receive the same bundles that were tested.

- Extend the label-driven release flow.
- Before publication, run real setup and repair from each bundle and require all thirteen metrics after repair.
- After publication, smoke-test Homebrew, Scoop and the Windows Install Script.
- Document manual upgrades and unsigned bundle restrictions in the release notes.
- Do not create tags or edit the Formula tag by hand.

## Acceptance

- **Given** a labelled release.
- **When** the release workflows run.
- **Then** both bundles pass real setup and repair on their target OS before publication, only tested bytes publish with checksums and provenance.
- **And** smoke checks report tool discovery, a workflow read and a measurement per install channel.

- [ ] A failed pre-publication gate blocks publication.
- [ ] Published bundles carry checksums and attestations for the tested bytes.
- [ ] Smoke results name any failing channel.
- [ ] The existing macOS and Windows release paths still pass.

## Progress

Nothing yet. Append dated notes here.
