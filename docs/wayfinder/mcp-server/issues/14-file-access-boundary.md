# File access boundary for path arguments

- Type: grilling
- Status: resolved
- Blocked by: none
- Beads: none

## Question

The measure tools read a `path`, and `update_target_values` writes into a directory. Which paths may the server read and write?

Decide whether it honours client roots, how it treats symlinks and non-Markdown files, and the input size cap.

## Answer

The server MUST use the folders set at launch. It MUST NOT request `roots/list`. [MCP 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28/client/roots) deprecates client roots and treats them as guidance.

### Set project access at launch

Both the CLI and MCPB bundle MUST offer separate lists of read-only and writable folders. Each entry covers its subtree. Writable folders also allow reads.

- With neither list configured, the startup working directory is the sole project folder. It is read-only.
- Supplying either list replaces that default. Tool arguments cannot expand access.
- Check that each entry names an existing, accessible directory. Reject conflicting grants for the same folder.
- On invalid configuration, report the problem on stderr and stop startup. Never fall back to a broader folder.

Choose folders carefully. A host may start in the home directory. Both measure tools can read any qualifying text file there, including files without a Markdown suffix.

### Resolve tool paths

Resolve relative `path` and `directory` arguments from the startup working directory. Apply the same checks to absolute paths. The most specific allowed folder controls both access and settings lookup.

For example, grant writes to `/repo` and mark `/repo/docs` read-only.

| Request | Result | Project settings search stops at |
| --- | --- | --- |
| Measure `/repo/docs/guide` | Read allowed. | `/repo/docs` |
| Update Project Config in `/repo/docs` | Write denied. | No search needed. |
| Update Project Config in `/repo/app` | Write allowed. | `/repo` |
| Measure `/repo-copy/guide.md` | Read denied. | No search needed. |

Check directory boundaries by path component. Enforce containment during the actual file operation, even if a link changes after validation.

- **Reads.** Follow relative symlinks only while every hop stays inside the same allowed tree. Reject absolute links, loops and escapes. A link MUST NOT bypass a nested folder’s rules.
- **Writes.** Reject symlinks anywhere in the destination path, including the file itself. Apply the same checks to temporary files and atomic replacement.
- **Windows.** Apply equivalent containment checks to junctions and other reparse points.

### Limit Document input

Both `measure_document` and `measure_sections` MUST accept regular UTF-8 text files regardless of suffix. Reject directories, devices, pipes and binary content. Treat accepted text as Markdown.

The maximum is **1 MiB (1,048,576 bytes) per Document**, inclusive. Count file bytes or the UTF-8 bytes of decoded inline `text`. Bound the read even if the file grows. Reject oversized input without truncation.

### Load settings and control writes

Apply the boundary to implicit reads too. This includes Project Config and Vocabulary Set files discovered through parent folders.

- Keep the CLI’s existing search rules. Stop at the most specific allowed folder or an earlier CLI stopping point. Never probe above that folder.
- Explain when the boundary limits discovery. In the example above, the CLI may inherit settings from `/repo` that the server cannot use for `guide`.
- For inline `text`, apply the same rules to an optional `directory`. Without one, skip project discovery.
- Read User Preferences and user Vocabulary Sets from their standard locations by default. This grants no general access to their parent folders.

Only `update_target_values` may edit preferences. It MUST validate the full request before creating or replacing a file.

| Scope | Permission | Destination |
| --- | --- | --- |
| `project` | Explicit write access required. | Project Config in the requested existing directory. |
| `user` | Enabled by default, even with read-only projects. | The standard User Preferences file. Omit `directory`. |

Neither scope may edit Documents or Vocabulary Sets. [Sidecar setup](10-auto-install-consent.md) has separate consent rules. [Bundled guidance](09-fallback-without-skills-extension.md) never reads host files.

### Reject unsafe requests

Return `isError: true` with a correction hint before measurement, model setup or file changes.

- For a denied read, suggest an allowed folder or inline text.
- For a denied project edit, explain how to grant access at launch. Never redirect an edit to User Preferences.
