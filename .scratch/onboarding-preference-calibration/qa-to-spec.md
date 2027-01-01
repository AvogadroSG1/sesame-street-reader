<!-- BOUNDARY-START: to-spec -->
### Boundary `to-spec` — ToSpecWorker (Data-Round-IDs 26..28, Data generation 1)

#### Data-Round-ID 26 — Worker Request (`ToSpecWorker` -> `agent://Data`)

```markdown
Data-Round-ID: 26
Caller-ID: ToSpecWorker
Phase: ToSpec
Checkpoint: Checkpoint 1 — Confirm Test Seams and Verification Architecture
Context: Synthesizing the validated Wayfinder chart (`map.md`, `audit.md`, `glossary-delta.md`, closed Tickets `01`–`06`, and `host-verification-matrix.md`) into `.scratch/onboarding-preference-calibration/spec.md` under `Delivery-Posture: product-production`.

Repo test seams verified directly in the workspace:
- Pure-Go domain packages (`internal/preferences/*_test.go`, `internal/vocabulary/`): fast unit/contract tests with no external services, run in `go test -cover ./...` on `ubuntu-latest` (`mise run ci`) and `windows-2025` (`ci.yml`).
- Live MCP Server in-process test harness (`internal/mcpserver/*_test.go`: `update_target_values_test.go`, `grants_test.go`, `setup_test.go`, `limits_test.go`, `telemetry_test.go`, `native_skills_test.go`, `testdata/*.tool*.json`): exercises real JSON-RPC stdio tool discovery, schema fixtures, filesystem snapshot invariants, byte caps (`MaxTextBytes = 20,480`, `MaxResultBytes = 65,536`), consent modes, Folder Grants, and in-memory OTel span/metric assertions (`rig`).
- Real compiled-binary Gherkin BDD suite (`features/*.feature`, `mise run bdd` / `go test -run TestFeatures ./features/`): runs on both `ubuntu-latest` and `windows-2025` with pinned Sidecar models (`en_core_web_trf` + `gliner_small-v2.1`).
- Guardrail & packaging suites: `skills/drift_test.go` (live registered tools vs MCP reference & frontmatter), `docs_mcp_test.go` (5 guides coverage, documented JSON tool examples parsed against live advertised schemas, byte-identical `CONTEXT.md` + both glossary mirrors `skills/cognitive-load-writer/references/glossary.md` & `.agents/skills/cognitive-load-writer/references/glossary.md`, local links), `plugin_marketplace_test.go` (Codex + Claude manifests & skill frontmatter), `skills/mcp_evals_test.go` (manual eval runbook completeness & mirror integrity), and `scripts/mcpb/` (`mcpb` job on `macos-15` and `windows-2025`).
- CI runtimes (`ci.yml`): Go + `uv`/Python (+ `pwsh` on Windows); no pinned Node/Bun toolchain is currently configured in `mise.toml` or `ci.yml`.

Before drafting `spec.md`, please confirm the test seams for this feature.

### Q1
- **Question**: Do you approve this **5-seam automated test architecture** (reusing existing highest repo seams, zero redundant test frameworks) for `spec.md`?
  1. **Seam 1 — Pure-Go Calibration & Curated Corpus Contract Seam (`internal/calibration/...`):** Direct Go unit/contract tests for Ticket 03's 15-leaf derivation engine (per-leaf usability denominators & genuine zeros, `focus_leaves` scoping, strict `med(E) < med(L) < med(H)` tie vs conflict withholding, Anchor-or-Bracket, asymmetric `mtld`, unrounded `float64` + `FormatFloatTarget`, nearest-`int64`-ties-upward, universal post-normalization strict-bound withholding including machine-precision float and integer midpoints, schema validation without clamping, partial-tier 4-state taxonomy, set-only additive merge) AND fast Pure-Go corpus checks (typed manifest, canonical leaf keys, neutral framing lint, `<= 1,200 B` raw cap, serialized MCP result size budget, 8-leaf usability & reference contrast ordering, first-win Pure-Go delta without Sidecar setup) under isolated `XDG_CONFIG_HOME` + bundled `engineering` `Vocabulary Set`.
  2. **Seam 2 — Live MCP Server Contract, Concurrency, Security & Telemetry Seam (`internal/mcpserver`):** Reusing the existing in-process JSON-RPC host harness + `testdata` discovery fixtures + `telemetry_test.go` `rig` to test `start_calibration`, `preview_calibration`, `ui://sesame-street-reader/calibration-card.html` resource read (MIME type, `_meta.ui`, zero-network CSP static audit, zero unsafe DOM sinks, asset byte budget), `update_target_values` backward compatibility + additive `if_match` (absent-to-created, stale/retargeted destination, cooperating concurrent writes, structured stale-precondition code + `"Nothing was written"`, small-nonzero-float & integer-midpoint TOML round-trips), read-only Sidecar no-auto-install across `never`/`ask`/`always`, Folder Grants + inline Markdown validation (`<= 1 MiB`, UTF-8, no NUL, zero shell/inline bypass), `MaxTextBytes`/`MaxResultBytes` enforcement, `calibrate` skill discovery (`skills/list`, `skills/get`, `read_workflow`), and OTel privacy (zero Document prose, ratings, paths, or `if_match` exported).
  3. **Seam 3 — Real-Binary Gherkin BDD Seam (`features/`):** New Gherkin `.feature` scenarios against the compiled `sesame-street-reader` binary covering end-to-end onboarding & calibration journeys (skippable first-win demo, Path 1 granted Document + direct paste + denied path, Path 2 tier-filtered Curated Samples + skip, preview-before-save with winning `Project Config` overrides & `boundary_notices`, atomic set-only merge, no-write live `Reading Load Posture` session-only override, stale `if_match` refresh-and-reapprove, and Sidecar no-auto-install).
  4. **Seam 4 — Required Pinned-Model CI Reference-Fixture Seam (Ubuntu `ci` + Windows `windows`):** Model-backed Go tests running in CI against the pinned `en_core_web_trf` + `gliner_small-v2.1` Sidecar verifying all 15 leaves (`TUnits > 0`, `transition_status == "ok"` on `S2`/`S7`, all 3 `diagrammable_prose` axes on `S8`, strict 15-leaf reference contrast ordering), failing hard in CI when model prerequisites are missing and skipping with an explicit reason on local dev machines without Sidecar models.
  5. **Seam 5 — Docs, Skill Drift, Marketplace & MCPB Guardrail Seam:** Extending existing `skills/drift_test.go`, `docs_mcp_test.go`, `plugin_marketplace_test.go`, and `scripts/mcpb/` checks to cover the 8 registered tools, `calibrate` skill embedding/frontmatter, byte-identical `CONTEXT.md` + both glossary mirrors (`Calibration Session`, `Calibration Evidence`, `Curated Sample`), live schema validation of documented tool examples, and guarding against unverified desktop compatibility claims.
- **Options**: A. **Approve all 5 automated seams as proposed**; B. **Consolidate or adjust seams** (specify which seam to add, merge, or narrow).
- **Recommendation**: **A**. Every seam directly extends an existing repo harness at the highest observable boundary (no implementation-detail mocking), covers every Ticket 03–06 invariant across Ubuntu and Windows CI, and preserves fast Pure-Go local iteration.
- **Consequences**: Clear ownership per implementation slice, zero new test frameworks, and full CI parity on both `ubuntu-latest` and `windows-2025`.

### Q2
- **Question**: How should the spec treat **embedded MCP App card client-side JS verification** (given `ci.yml` has Go + Python/`uv`, with no pinned Node/Bun toolchain) alongside the **two human pre-release gates**?
- **Options**: A. **Three-layer card verification without adding a new CI toolchain**: (1) Mandatory Go tests in Seam 2 asserting embedded `calibration-card.html` static offline CSP/zero-network/zero-unsafe-sink/byte-budget invariants and valid resource metadata on every `go test`; (2) A focused, self-contained JS state-machine/protocol harness covering the production card's DOM-free core (run automatically in CI only if we pin a runner JS check, OR explicitly documented as a local/optional pre-merge check alongside Go static checks—wait: clarify whether CI should run a JS test with preinstalled `node` on GitHub runners or stay strictly Go-only in CI); (3) Mandatory pre-release human gates: operator execution of `host-verification-matrix.md` on real desktop hosts (macOS `arm64` & Windows `x64`, `high [MANUAL-PREREQ]`) + Peter's light/dark visual aesthetics sign-off (`high [ASSUMPTION]`).
  Let's split Option A vs Option B cleanly:
  - **Option A (Go-only CI + pre-release human gates):** Keep CI strictly Go + Python (no new JS runtime dependency in `ci.yml`); enforce embedded HTML static CSP/zero-sink/size/metadata checks in Go Seam 2, and require the operator real-host verification gate (`host-verification-matrix.md`, `high [MANUAL-PREREQ]`) + Peter's light/dark visual review (`high [ASSUMPTION]`) before publishing compatibility claims or locking the provisional wire contract.
  - **Option B (Go CI + standard `node --test` CI check on the embedded card core + pre-release human gates):** Keep Go Seam 2 static checks AND add a zero-dependency Node (`node --test`, available on `ubuntu-latest` and `windows-2025` runners without `npm install`) protocol/state-machine test over the production embedded card's DOM-free `<script>` core (covering `serverTools` feature detection, `_meta`-free `structuredContent`, precision preservation, stale `if_match` invalidation, unknown-outcome `preview_calibration` read-only verification, empty-selection guards, and session-only honesty), PLUS the two pre-release human gates.
- **Recommendation**: **B**. Zero-dependency `node --test` (no `package.json`, no `node_modules`, no network) catches client-side regressions in precision preservation, stale `if_match` invalidation, degraded handoff prose-leakage, and unknown-outcome verification on every PR before a human even opens a desktop app—while keeping the two pre-release human gates mandatory for real iframe CSP, host approval UX, and visual aesthetics. (Choose **A** if you prefer zero Node assumptions in `ci.yml`.)
- **Consequences**: Option B adds ~10 lines to `ci.yml` (or a small Go test invoking `node` when required in CI) and prevents silent JS state-machine regressions between prototype and production; Option A keeps `ci.yml` strictly Go+Python but leaves card JS state transitions unverified by CI until manual host testing.
```

#### Data-Round-ID 26 — Data Reply (`Data` -> `agent://ToSpecWorker`)

```markdown
Data-Round-ID: 26
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: B
- **Answer**: Keep all five seams, but assign each assertion to the boundary that can prove it. Put derivation and raw corpus invariants in Pure Go; put actual serialized MCP caps, discovery, metadata, permissions, telemetry, and write contracts in the live MCP harness. Use focused real-binary Gherkin for user journeys and a real multi-process case against the same isolated User Preferences for cooperating CLI/MCP writes; two calls through one server mutex do not prove that case. Keep the required pinned-model and distribution checks in their existing CI paths.
- **Rationale**: Test each fact once at the appropriate boundary. The binary can verify no disk write and correct refusal/preview behavior, but subsequent chat honoring a session-only override and agents not transposing denied files are client/skill behaviors, not properties of the binary alone. Check actual embedded assets and verify documented compatibility against the recorded host evidence; static checks do not prove either runtime CSP or host support. Retain concrete Given/When/Then acceptance criteria on every implementation ticket.
- **Confidence**: high
- **Reopens if**: The existing harness cannot observe a required contract without mocking that contract or coupling the test to internal implementation.
- **Review Flag**: high [TRAP-DOOR]: Keep the additive write-schema compatibility, destination and freshness binding, cross-process preservation, and exact TOML round-trip tests release-blocking.

### Q2
- **Selection**: B
- **Answer**: Add one required, focused `node --test` check against the production embedded script, using a pinned Node version shared by Ubuntu and Windows CI. Use the standard runner only: no npm dependencies, bundler, runtime product dependency, or silent skip; keep it separate from normal `go test`. Preserve both human gates: real-host execution of `host-verification-matrix.md` for any claimed host/platform and at least one end-to-end interactive desktop route, and Peter’s light/dark visual review.
- **Rationale**: Automate client regressions where they happen: exact patch transport, stale/unknown handling with personal read-only verification, guard states, and degraded or session-only handoff. A simulated host cannot prove iframe/CSP behavior, actual approval UX, or readability. Pinning avoids relying on the runner image’s incidental Node version.
- **Confidence**: high
- **Reopens if**: A concrete CI platform constraint prevents pinning or exercising the embedded production script, or live evidence invalidates the proposed desktop route.
- **Review Flag**: high [MANUAL-PREREQ]: Operator real-host evidence remains a release gate, not something the JS check can replace. Carry the separate high [ASSUMPTION] visual sign-off gate into the Epic.
```

#### Data-Round-ID 27 — Worker Request (`ToSpecWorker` -> `agent://Data`)

```markdown
Data-Round-ID: 27
Caller-ID: ToSpecWorker
Phase: ToSpec
Checkpoint: Checkpoint 2 — Review Complete Draft Spec, Rolled-Up Review Flags, Staged Glossary Terms, and Request Final Approval
Context: Draft specification written to `/Users/poconnor/peter_code/sesame-street-reader/.scratch/onboarding-preference-calibration/spec.md` incorporating all settled decisions from Charting, Tickets `01`–`06`, `host-verification-matrix.md`, and your Checkpoint 1 (`Data-Round-ID: 26`) seam refinements.

Summary of `spec.md` contents:
- **Problem Statement & Solution:** Grounded in canonical `CONTEXT.md` terms (zero `_Avoid_` term violations) plus staged `Calibration Session`, `Calibration Evidence`, and `Curated Sample`; preserves `ADR 0005` (zero built-in targets, single `User Preferences` TOML baseline + live `Reading Load Posture` session override, diagnostic exit `0`) and `ADR 0007`.
- **Rolled-Up `## Review Flags`:** Prominently elevates all 3 release-blocking `high` flags (`[TRAP-DOOR]` public `update_target_values` additive `if_match` + structured error + cross-process preservation + precision round-trip; `[MANUAL-PREREQ]` real-host macOS `arm64` & Windows `x64` operator execution of `host-verification-matrix.md`; `[ASSUMPTION]` Peter's light/dark visual aesthetics sign-off) alongside the 4 tracked `medium` flags from Charting and Tickets `01`, `03`, `04`, `05`.
- **User Stories (32 numbered stories):** Covers first-win orientation & returning-user skip, Path 1 granted `Document`s / direct paste / denied-path integrity, Path 2 tier-filtered `Curated Sample`s (`S1`–`S5` / `S6` / `S7`–`S8`) & pre-rating neutrality & `skip`, all 15-leaf derivation & partial-tier edge cases, normal-day vs alternate-day live `Reading Load Posture` override, preview-before-save / set-only merge / stale `if_match` / unknown-outcome personal verification / precision round-trip, 4-tier host progressive degradation (`serverTools: false` degraded card handoff, Tier 2 flat elicitation, Tier 3 native ask, Tier 4 structured conversation on Pi), read-only `Sidecar` consent, and zero-prose/zero-ratings/zero-paths OTel privacy.
- **Implementation Decisions (8 subsections, zero fragile source file paths; trimmed decision-rich JSON & state-machine shapes adapted from Ticket `06` prototype with all production corrections applied):**
  1. Domain model & single saved baseline + live `Reading Load Posture` override (set-only additive merge, no `unset`, no TOML posture keys).
  2. Deterministic 15-leaf derivation engine (complete per-leaf denominator table preserving genuine `0.0`, strict `med(E) < med(L) < med(H)` distinguishing `tie` vs `conflict`, Anchor-or-Bracket without `confirmed`, asymmetric `mtld`, unrounded `float64` + `FormatFloatTarget`, nearest-`int64`-ties-upward, universal post-normalization strict-bound check withholding integer & machine-precision float midpoints, schema validation without clamping, 4-state taxonomy where missing models never override usable evidence).
  3. Compact 8-sample tiered `Curated Sample` corpus (`S1`–`S8`, `120–160` `Word`s, `<= 1,200 B` each; 10 three-level + 5 `S2`-anchored two-level reference contrasts) + skippable live-measured Pure-Go-led first-win before/after pair (`65–85` `Word`s, `<= 600 B`, excluded from evidence) in one `embed.FS` package with live measurement only (zero static scores, zero measurement cache).
  4. Dedicated bundled `calibrate` skill embedded once (APM/plugin, MCP Skills extension, `read_workflow`), keeping `setup` as `onboardingSkill` and `cognitive-load-writer` as default `read_workflow` entry, with non-intrusive bridges.
  5. Stateless two-tool read-only MCP contract (`start_calibration` UI-linked entry + `preview_calibration` pure data tool returning `current_user_preferences`, exact `destination`, `if_match`, `proposed[]`, `omitted[]`, `project_overrides[]`, `boundary_notices[]`, `user_preferences_patch`, and never echoing user prose) + single write surface `update_target_values(scope="user", set=..., if_match=...)` with provisional `_meta.ui.visibility: ["model", "app"]` (without granting write authority or expanding `list_target_values`), cross-process serialization for cooperating CLI/MCP writers, and structured `if_match_mismatch` refusal (`"Nothing was written"`).
  6. Provisional offline zero-network MCP App card (`ui://sesame-street-reader/calibration-card.html`, data-only DOM, `_meta`-free `structuredContent`, `inline`-first `ResizeObserver`) + Ticket `06` production corrections (personal-snapshot unknown-outcome verification via read-only `preview_calibration` instead of `list_target_values({})`, Path 1 agent-carried inline Markdown vs granted `path` split, session-only delivery honesty if `ui/update-model-context` fails, pre-rating neutrality with re-preview invalidating approval, zero shipped prototype shell/demo fixtures) + full 4-tier progressive enhancement ladder & failure semantics.
  7. Read-only `Sidecar` consent (never downloads under `never`/`ask`/`always`), `Folder Grant` + inline Markdown validation (`<= 1 MiB`, UTF-8, no NUL), and OTel telemetry privacy boundary (zero prose, ratings, paths, or `if_match`).
  8. Docs, metadata, drift & MCPB release wiring folded into implementation slices using only verified host evidence.
- **Testing Decisions & BDD Acceptance Scenarios:** All 6 approved automated seams from Round 26 (Pure-Go domain/corpus, Live MCP harness, Real-Binary Gherkin BDD including real multi-process cooperating CLI+MCP write test, Required Pinned-Model CI on Ubuntu+Windows, Docs/Drift/Marketplace/MCPB guardrails, and Pinned-Node zero-dependency `node --test` over the production embedded card script kept separate from `go test`), explicit separation of binary-verifiable properties vs client/skill behaviors, both mandatory pre-release human gates, and 16 concrete Given/When/Then Gherkin scenarios.
- **Staged Glossary Updates:** Exact verbatim definitions of `Calibration Session`, `Calibration Evidence`, and `Curated Sample` folded into Slice 1, updating `CONTEXT.md` and both byte-identical mirrors together.
- **Out of Scope & Further Notes:** Complete exclusions from `map.md` + provisional compatibility posture + pre-release operator checklist + prototype non-shipping boundary.

### Q1
- **Question**: Does the complete draft specification at `.scratch/onboarding-preference-calibration/spec.md` accurately capture every settled decision, Ticket `06` production correction (including `preview_calibration` returning `current_user_preferences` and supporting empty `observations: []` for read-only personal snapshot inspection after an ambiguous save), and Checkpoint 1 test-seam boundary?
- **Options**: A. **Yes — approve the technical, UX, testing, and BDD specification as drafted**; B. **Request specific revisions before approval** (list exact changes required).
- **Recommendation**: **A**. Every contract, edge case, failure semantic, and test boundary from Tickets `01`–`06` and Round 26 is faithfully represented without speculative scope or overstated binary claims.
- **Consequences**: Locks the specification baseline for `/to-tickets` decomposition while keeping the desktop MCP App wire contract explicitly provisional pending real-host execution of `host-verification-matrix.md`.

### Q2
- **Question**: Do you approve the rolled-up `## Review Flags` (3 `high` release-blocking flags + 4 `medium` tracked flags), the `## Staged Glossary Updates` (`Calibration Session`, `Calibration Evidence`, `Curated Sample` folded into Slice 1 with `CONTEXT.md` and both mirrors updated together), and grant final **ToSpec approval (`Status: approved`)**?
- **Options**: A. **Approve `spec.md`, the rolled-up Review Flags, and the staged glossary updates (`Status: approved`)**; B. **Hold approval and request edits (`Status: continue`)**.
- **Recommendation**: **A**. All carried flags are preserved verbatim with clear release gates, and folding the three staged glossary terms into Slice 1 prevents disconnected documentation follow-ups.
- **Consequences**: Completes Step 4 (`ToSpecWorker`) cleanly in 2 rounds so Main can proceed to Step 5 (`ToTicketsWorker`).
```

#### Data-Round-ID 27 — Data Reply (`Data` -> `agent://ToSpecWorker`)

```markdown
Data-Round-ID: 27
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: B
- **Answer**: Keep the architecture, but correct the snapshot, save-state, and acceptance contracts before approval. Make the already agreed bounds on batch work explicit rather than relying on response caps or the per-Document limit. No design round or scope change is needed.
- **Rationale**: 1. In §5 (lines 201–212), make `observations: []` a supported personal-snapshot-only call, not a MAY or a re-measurement: read and return the exact personal destination/existence and current personal values without Documents, project discovery, Sidecar, or a saveable patch. Clarify that verification reports current values, not which writer produced them. `if_match` is tool data for the eventual call, but must never appear in user-facing chat, handoffs, logs, or telemetry. Specify bounded aggregate request/work limits (observation count and cumulative input) and assert rejection before over-budget measurement.
  2. In §6 (lines 290–332), the `Save enabled` formula currently allows another click after an unknown write outcome. Block Save on that preview after dispatch unless a definitive pre-commit refusal establishes no write; after an unknown result require a successful read-only check, fresh preview, and fresh approval before another save. Unknown or malformed results never prove rollback. Cancel itself makes no write, but cancellation after dispatch must not promise to undo or prevent the already-dispatched write.
  3. Fix the cross-process Gherkin examples (lines 484–498): use the existing user-scope `preferences set key=value` syntax, and assert the actual competing leaf values, not just valid TOML or unspecified “lock invariants.” A stale save must leave the competing write intact; if a fresh save follows, both distinct leaves must survive. Keep card interaction assertions assigned to the client harness and real-host gate, not a pretend binary UI test.
  4. In the neutrality rule (line 185), test for evaluative or prescriptive framing, not a raw word blacklist on neutral technical labels such as “API rate limits.”
- **Confidence**: high
- **Reopens if**: A revision cannot support snapshot-only verification without requiring a project grant, a Document read, or a second write surface.
- **Review Flag**: high [TRAP-DOOR]: The public save contract must prevent stale or ambiguous approvals from becoming unconditional or duplicate writes.

### Q2
- **Selection**: B
- **Answer**: Approve the three staged glossary definitions, the three-way mirror update in Slice 1, and the rolled-up flag set. Hold final ToSpec approval for the corrections above. Clarify that the marketplace note refers to existing distribution channels, not verified MCP App compatibility on those hosts.
- **Rationale**: The terms and gates are already settled. Only the specified contract corrections are blocking handoff; there is no reason to reopen the corpus, posture model, or graph.
- **Confidence**: high
- **Reopens if**: The revised draft changes a settled release gate, host support claim, or glossary meaning.
- **Review Flag**: none
```

#### Data-Round-ID 28 — Worker Request (`ToSpecWorker` -> `agent://Data`)

```markdown
Data-Round-ID: 28
Caller-ID: ToSpecWorker
Phase: ToSpec
Checkpoint: Checkpoint 2 (Round 3/3 — Final Convergence) — Verify Applied Corrections and Grant Final Spec Approval
Context: Applied all five corrections from `Data-Round-ID: 27` directly to `/Users/poconnor/peter_code/sesame-street-reader/.scratch/onboarding-preference-calibration/spec.md`:

1. **§5 `preview_calibration` personal-snapshot-only mode, `if_match` boundary, and aggregate batch bounds:**
   - Made `observations: []` a first-class supported read-only personal-snapshot-only call (zero `Document` reads, zero project discovery, zero `Sidecar` work, empty `proposed: []`, empty `user_preferences_patch: {}`, no `if_match` save token, no saveable patch), returning exact personal `destination` (path & existence) and `current_user_preferences`.
   - Explicitly stated that read-only verification reports **current personal values on disk**, never claiming which writer produced them.
   - Explicitly stated that `if_match` is opaque tool data strictly for the eventual `update_target_values` call and MUST NEVER appear in user-facing chat text, degraded handoffs, logs, or telemetry.
   - Added explicit pre-measurement aggregate request/work bounds: at most **`20` observations** per call, at most **`1 MiB`** per inline Markdown observation, and at most **`4 MiB` cumulative** inline Markdown + `Document` input bytes per call, rejecting over-budget requests before running measurement or `Sidecar` work.
2. **§6 Card `Save enabled` guard, unknown-outcome handling, and post-dispatch `Cancel` honesty:**
   - Updated the state machine guard so Save is enabled only when `!busy && !previewStale && (saveState == "idle" || (saveState == "rejected" && definiteNoWrite)) && selectedLeafCount >= 1 && canCallTool("update_target_values") && exactPrecisionPreserved` — locking Save after dispatch on `"saved"`, `"unknown"`, and stale `"rejected"` outcomes.
   - After `"unknown"`, required read-only personal snapshot inspection via `preview_calibration({ observations: [] })`, followed by a fresh `preview_calibration` with observations and a fresh explicit user approval before any new save; stated explicitly that unknown/malformed results **never prove rollback**.
   - Stated explicitly that **Cancel** itself makes zero disk writes, and cancelling *after* an `update_target_values` call has already been dispatched MUST NOT promise to undo or prevent the already-dispatched write.
3. **BDD Acceptance Scenarios (cross-process syntax, competing leaves, batch bounds, and client-vs-binary separation):**
   - Updated CLI commands to exact `sesame-street-reader preferences set mean_sentence_length=15` (`key=value`) syntax and asserted actual competing leaf values (`mean_sentence_length = 15` preserved when stale `max_sentence_length = 18` is refused with `if_match_mismatch` + `"Nothing was written"`; both leaves survive after fresh preview + save; concurrent CLI + MCP race preserves `nominalization_density = 4.5` and `mean_sentence_length = 15` and deterministically either commits both or rejects MCP cleanly with `if_match_mismatch`).
   - Added explicit scenarios for pre-measurement rejection of over-budget batches (`> 20` observations or `> 4 MiB` cumulative) and read-only `preview_calibration({ observations: [] })` without grants or `Sidecar`.
   - Moved all MCP App card interaction scenarios (post-dispatch Save lock + unknown-outcome snapshot verification, post-dispatch Cancel honesty, degraded `serverTools: false` handoff) into their own clearly labeled `### Client Card Harness (node --test) & Real-Host Verification Scenarios` section separate from real-binary Gherkin tests.
4. **§3 Pre-rating neutrality check:** Clarified that neutrality lint tests for evaluative or prescriptive framing—NOT a raw word blacklist that would falsely reject neutral technical labels or prose terms such as `"API rate limits"`.
5. **Review Flags:** Rolled up the Round 27 `high [TRAP-DOOR]` clause ("prevent stale or ambiguous approvals from becoming unconditional or duplicate writes") and clarified in the `medium [POLICY-TENSION]` row that user-installed local stdio, self-distributed `MCPB Bundle`s, and local Codex marketplaces remain supported **existing distribution channels—not verified MCP App UI compatibility on those hosts**.

### Q1
- **Question**: Do the applied edits in `/Users/poconnor/peter_code/sesame-street-reader/.scratch/onboarding-preference-calibration/spec.md` satisfy every correction from Round 27, and do you grant final **ToSpec approval (`Status: approved`)** so Step 5 (`/to-tickets`) can proceed?
- **Options**: A. **Approve the revised `spec.md` (`Status: approved`)**; B. **Reject / withhold approval** (specify exact remaining blocker).
- **Recommendation**: **A**. All five surgical corrections are applied verbatim without altering settled corpus, posture, glossary, or release-gate decisions.
- **Consequences**: Finalizes `spec.md` cleanly on Round 3/3 and unlocks Step 5 (`ToTicketsWorker`).
```

#### Data-Round-ID 28 — Data Reply (`Data` -> `agent://ToSpecWorker`)

```markdown
Data-Round-ID: 28
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: A
- **Answer**: Approve the revised specification for `/to-tickets`. The personal snapshot is read-only and cannot authorize a save; unknown outcomes lock the dispatched preview until read-only verification, a fresh preview, and new explicit approval; Cancel does not imply rollback. Carry the approved glossary and all release gates forward, with desktop support and wire details still provisional pending real-host evidence.
- **Rationale**: The draft now bounds measurement work, tests preservation of actual competing preference values, separates client interactions from binary assertions, preserves neutral technical labels, and distinguishes existing distribution from verified desktop compatibility.
- **Confidence**: high
- **Reopens if**: Ticket decomposition drops one of these invariants or evidence invalidates a settled host, freshness, or precision contract.
- **Review Flag**: high [TRAP-DOOR]: Keep backward compatibility, exact destination and value binding, cooperating cross-process writes, and ambiguous-outcome protections release-blocking. Retain the separate real-host and visual gates already recorded in the spec.
```

<!-- BOUNDARY-END: to-spec -->
