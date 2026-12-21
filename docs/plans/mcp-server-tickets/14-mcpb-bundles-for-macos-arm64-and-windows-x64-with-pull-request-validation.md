# 14: MCPB Bundles for macOS arm64 and Windows x64 with pull request validation

- Type: feature
- Status: done
- Claimed by: Claude Code (session 01UYGTmST5C8jXijar1W58Zh)
- Blocked by: [03](03-folder-grants-and-inline-text-for-measurement.md), [09](09-model-consent-detached-setup-and-manual-repair.md)
- Decisions: [03](../../wayfinder/mcp-server/issues/03-mcpb-packaging.md#answer), [11](../../wayfinder/mcp-server/issues/11-release-channels.md#answer), [16](../../wayfinder/mcp-server/issues/16-host-registration.md#answer) (MCPB settings)

## What to build

A desktop user opens one bundle for their platform. Setup works without shell tools.

- Each bundle carries the executable, the verified platform `uv` and its licences.
- Models stay in the user data root.
- Expose two independent directory lists and the setup mode as user settings.
- Launch the bundled executable and prefer its bundled `uv`.
- An empty list contributes no arguments.

## Acceptance

- **Given** a pull request build.
- **When** both MCPB Bundles are assembled and validated.
- **Then** each has the correct architecture, uv pin, licences and launch arguments, a corrupt archive is rejected.
- **And** controlled setup and repair pass using the bundled uv.

- [x] Bundle validation runs in pull request checks for both platforms.
- [x] Manifest settings expand to one argument per path, with and without each list.
- [x] Controlled setup and repair succeed without a CLI or `uv` on PATH.
- [x] Bundled `uv` bumps stay in step with the existing Windows pin files.

## Progress

Both bundles assembled and verified here against the official uv archives. Not verified: real Claude Desktop expansion of the settings, which only the reference rule covers. For review: manifest_version is 0.4, and the setting titles and descriptions are new wording.
