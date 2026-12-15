# Go MCP SDK Support for the Skills Extension (`ssr-7yr.1`)

**Reader Takeaway:** The official Go SDK can serve the Skills extension today. Release `v1.9.1` speaks protocol `2026-07-28`, declares extensions, and registers custom methods. It ships no Skills code, so we would hand-write about three handlers. An official `extensions/skills` package sits on `main`, unreleased.

**Research Question:** Can `github.com/modelcontextprotocol/go-sdk` back a `sesame-street-reader mcp` stdio server that serves `io.modelcontextprotocol/skills` (SEP-2640)?

**Bottom Line:**

- **Yes, on `v1.9.1`.** A scratch prototype served every required message over stdio.
- **Latest release:** `v1.9.1` (2026-12-07). It needs Go `1.25.0`. This repo is on Go `1.26.11`.
- **Built in:** protocol `2026-07-28`, `server/discover`, `resources/read`, extension capabilities, custom methods.
- **Not built in (`v1.9.1`):** `skills/list`, `skills/get`, `resources/directory/read`, and any Skill type.
- **One trap:** the SDK does not stamp `resultType` on custom results. We set it ourselves.
- **Official package exists on `main` only:** `extensions/skills`. It needs Go `1.26.0`. No tag carries it yet.
- **No filesystem loader anywhere in the SDK.** We write the walk, digest, and frontmatter code either way.
- **Go reference exists:** `github.com/panyam/mcpkit/ext/skills` (community, own framework).

## Evidence Base

| Label | Source |
| --- | --- |
| `SDK` | Module cache: `$GOMODCACHE/github.com/modelcontextprotocol/go-sdk@v1.9.1/` |
| `MAIN` | Shallow clone of `main` at commit `60f099d3b548` (2026-12-14) |
| `SPEC` | <https://raw.githubusercontent.com/modelcontextprotocol/ext-skills/main/specification/beta/skills.mdx> |
| `IMPL` | <https://raw.githubusercontent.com/modelcontextprotocol/ext-skills/main/docs/implementations.md> |
| `PROTO` | Scratch prototype run against `SDK` (in-memory and stdio transports) |

`$GOMODCACHE` was `/root/go/pkg/mod` in this session.

## SDK Version and Go Floor

| Version | Go floor | `2026-07-28` | Custom methods | `AddExtension` | `extensions/skills` |
| --- | --- | --- | --- | --- | --- |
| `v1.6.1` | `1.25.0` | No | No | Yes | No |
| `v1.7.0` | `1.25.0` | Yes | Yes | Yes | No |
| `v1.9.1` (latest) | `1.25.0` | Yes | Yes | Yes | No |
| `main` pseudo-version | `1.26.0` | Yes | Yes | Yes | **Yes** |

- Latest tag and date come from `go list -m -json github.com/modelcontextprotocol/go-sdk@latest`.
- Go floors come from each version's `go.mod`.
- The `main` pseudo-version is `v1.9.1-0.20261214170414-60f099d3b548`.
- Feature columns come from grepping each version's `mcp/server.go`, `mcp/shared.go`, and `mcp/protocol.go`.

## What `v1.9.1` Gives Us

| Need (from `SPEC`) | SDK support | Where |
| --- | --- | --- |
| Protocol revision `2026-07-28` | Built in. It is `latestProtocolVersion`. | `SDK` `mcp/shared.go:51-65` |
| `server/discover` | Built in. Returns versions, capabilities, instructions. | `SDK` `mcp/server.go:989-1020` |
| Declare `resources` capability | Built in. Set it, or let a registered resource infer it. | `SDK` `mcp/server.go:682-730` |
| Declare the extension | Built in. `ServerCapabilities.AddExtension(name, settings)`. | `SDK` `mcp/protocol.go:2359-2395` |
| `resources/read` | Built in. `Server.AddResource` and `Server.AddResourceTemplate`. | `SDK` `mcp/server.go:644,663` |
| Unknown resource → `-32602` | Built in. `mcp.ResourceNotFoundError(uri)`. | `SDK` `mcp/resource.go:37-54` |
| `ttlMs` and `cacheScope` | Built in type. Embed `mcp.Cacheable`. | `SDK` `mcp/protocol.go:1254-1280` |
| stdio transport | Built in. `mcp.StdioTransport`. | `SDK` `mcp/transport.go:128` |
| `skills/list`, `skills/get` | **Not built in.** Register as custom methods. | `SDK` `mcp/server.go:2568-2616` |
| `resources/directory/read` | **Not built in.** Register as a custom method. | Same |

## Registering Custom Methods

The entry point is `mcp.AddReceivingCustomMethod(server, method, handler)`.

- The handler signature is `func(ctx, *mcp.ServerSession, params P) (R, error)`.
- `P` embeds `mcp.ParamsBase`. `R` embeds `mcp.ResultBase`.
- Custom methods run through the normal middleware chain.
- A standard method name is rejected. `resources/read` returns a "shadows a standard MCP method" error.
- `resources/directory/read` is accepted. It is not a standard method.
- A worked example lives at `SDK` `examples/server/custom-method/main.go`.

Declaring the extension takes three lines:

```go
caps := &mcp.ServerCapabilities{Resources: &mcp.ResourceCapabilities{}}
caps.AddExtension("io.modelcontextprotocol/skills", map[string]any{"directoryRead": true})
server := mcp.NewServer(impl, &mcp.ServerOptions{Capabilities: caps})
```

## Prototype Results

`PROTO` ran against `v1.9.1` with Go toolchain `1.26.12`.

| Check | Result |
| --- | --- |
| Client negotiates `2026-07-28` via `server/discover` | Pass |
| Discover shows `extensions` and `resources` | Pass |
| `skills/list` returns entries with `digest` and `size` | Pass |
| `skills/get` unknown URI returns `-32602` | Pass. We return a `jsonrpc.Error` ourselves. |
| `resources/read` on `skill://x/SKILL.md` | Pass, through a `skill://{+path}` template |
| `resources/read` unknown URI returns `-32602` | Pass |
| Same flow over `mcp.StdioTransport` | Pass |
| `resultType` on a custom result | **Missing** unless we add the field |

The discover response on the wire:

```json
{"resultType":"complete","supportedVersions":["2026-07-28","2025-11-25","..."],
 "capabilities":{"extensions":{"io.modelcontextprotocol/skills":{"directoryRead":true}},"resources":{}}}
```

**Why `resultType` goes missing:** `annotateResultType` only stamps SDK-owned result types. `mcp.ResultBase` carries `_meta` alone. See `SDK` `mcp/protocol.go:30-58` and `mcp/shared.go:953-955`. `SPEC` says `resultType` **MUST** be `"complete"` on all three methods.

**Two smaller observations from `PROTO`:**

- A `skills/list` request with no `_meta` still got an answer. The SDK did not reject it.
- Requests sent just before stdin closed got no reply. Tests should keep stdin open until replies arrive.

## What We Would Hand-Write on `v1.9.1`

| Piece | Notes |
| --- | --- |
| `Skill` and `SkillResource` types | `resources` is an array or the string `"dynamic"`. |
| `skills/list` handler | Add `resultType`, `ttlMs`, `cacheScope`. Handle `cursor`. |
| `skills/get` handler | Same envelope. Unknown URI → `-32602`. |
| `resources/directory/read` handler | Optional. Needed only with `directoryRead: true`. |
| Pagination | The SDK's page helper is unexported (`paginateList`, `SDK` `mcp/server.go:2530`). |
| Catalog loader | Walk the embedded `skills/` tree. One resource per file. |
| Manifest builder | SHA-256 as `sha256:{hex}` plus byte size, per file. |
| Frontmatter to JSON | Render YAML verbatim. `name` and `description` are required. |
| Limit checks | 512 resources and 16 MiB per skill (`SPEC`, Limits). |

## The Unreleased Official Package

`MAIN` contains `extensions/skills` (about 1,550 non-test lines). `v1.9.1` does not.

| It provides | Symbol |
| --- | --- |
| Extension and method constants | `ExtensionID`, `MethodList`, `MethodGet`, `MethodReadDirectory` |
| Static catalog server | `skills.Add(server, entries, options)` |
| Handler-based server | `skills.AddHandlers(server, handlers, options)` |
| Wire types | `Skill`, `Resource`, `Frontmatter`, `StaticResources`, `DynamicResources` |
| Envelope stamping | Supplies `resultType` and default cache hints |
| Limits | `Limits`, `BaselineLimits()` |
| Directory paging | `PaginateDirectoryResources` |
| Client and verification | `AddMethods`, `List`, `Get`, `VerifyResource`, `VerifySkillMD` |

Sources: `MAIN` `extensions/skills/server.go`, `types.go`, `verify.go`, and `docs/server.md` ("Skills extension").

**What it still leaves to us:**

- Skill content. We register files with `AddResource` or `AddResourceTemplate`.
- The extension declaration in `ServerOptions.Capabilities`.
- Any filesystem or `embed.FS` loader. A grep of the package found none.
- Digest and size computation for each manifest entry.

**Its cost:** it uses `mcp.AddReceivingCustomRequestHandler`, which `v1.9.1` lacks. The package cannot be copied onto `v1.9.1` unchanged.

## Three Paths

| Path | Pro | Con |
| --- | --- | --- |
| A. `v1.9.1` plus hand-written handlers | Tagged release. Proven by `PROTO`. | We own envelope rules and validation. |
| B. Pin the `main` pseudo-version | Official types and validation now. | Untagged dependency. API may still move. |
| C. Wait for the tagged release | Least code to own. | Release date is unknown. |

**Suggested default:** plan the internal API to mirror `extensions/skills` names. Path A then becomes a small swap later.

## Go Reference Implementations

| Implementation | Status | Fit for us |
| --- | --- | --- |
| Go SDK `extensions/skills` | On `main`, untagged. `IMPL` still lists it as `in progress` (PR #1238). | Best reference. Same SDK. |
| `github.com/panyam/mcpkit/ext/skills` `v0.8.29` | `IMPL` lists it as `beta`, passing conformance server scenarios. | Reference only. It builds on mcpkit, not the Go SDK. |

- mcpkit facts come from its module cache: `go.mod` needs Go `1.26.11`, licence is Apache 2.0.
- `IMPL` lists no other Go server SDK for the extension.

## Unverified Points

- **PR state.** GitHub API calls for PRs #1238 and #1240 returned `403` here. `IMPL` says "changes requested", yet the package is on `main`. `IMPL` is likely stale.
- **Release notes.** The `v1.9.x` release notes were not readable (same `403`). Version facts come from source instead.
- **Release vehicle.** Which tag will first ship `extensions/skills` is unknown.
- **Filesystem provider.** `IMPL` says PR #1240 adds one. It is not on `main` at `60f099d3b548`.
- **Conformance.** `PROTO` checked wire shape by eye. It did not run the official conformance suite.
- **Host behaviour.** No real host was tested against the prototype.
