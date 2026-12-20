# 14: MCPB Bundles for macOS arm64 and Windows x64 with pull request validation

- Beads: `ssr-5fa.14`
- Type: feature
- Status: ready-for-agent
- Blocked by: [03](03-folder-grants-and-inline-text-for-measurement.md), [09](09-model-consent-detached-setup-and-manual-repair.md)
- Decisions: 03, 11, 16 (MCPB settings)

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

- [ ] Bundle validation runs in pull request checks for both platforms.
- [ ] Manifest settings expand to one argument per path, with and without each list.
- [ ] Controlled setup and repair succeed without a CLI or `uv` on PATH.
- [ ] Bundled `uv` bumps stay in step with the existing Windows pin files.
