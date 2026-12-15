# Go SDK support for the Skills extension

- Type: research
- Status: resolved
- Blocked by: none
- Beads: `ssr-7yr.1`

## Question

Does the official Go MCP SDK let a server target protocol revision 2026-07-28 and serve the Skills extension? Report the SDK version, its minimum Go version, what is built in, and what we would hand-write.

## Answer

Yes, with a hand-written skills layer. Full findings: [Go SDK research](../../../research/mcp-go-sdk-skills-extension.md).

- **Version.** Go SDK v1.9.1 needs Go 1.25.0. This repo uses Go 1.26.11.
- **Built in.** Protocol 2026-07-28, `server/discover`, `resources/read`, extension capabilities, and custom methods.
- **Not built in.** v1.9.1 has no Skills code.
- **Prototype.** A scratch server answered `skills/list`, `skills/get`, and `skill://` reads over stdio. It was checked by inspection only.
- **Trap.** The SDK does not stamp `resultType` on custom results. We MUST add `resultType: "complete"` ourselves.
- **Hand-written.** Skill types, three handlers, pagination, the embedded-skills loader, digest manifests, and limit checks.
- **Coming.** An official `extensions/skills` package is on the SDK's main branch. It is in no tagged release.
