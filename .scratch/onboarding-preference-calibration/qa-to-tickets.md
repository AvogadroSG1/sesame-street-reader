<!-- BOUNDARY-START: to-tickets -->
### Boundary `to-tickets` — ToTicketsWorker (Data-Round-IDs 29..30, Data2 generation 2)

#### Data-Round-ID 29 — Worker Request (`ToTicketsWorker` -> `agent://Data2`)

```markdown
Data-Round-ID: 29
Caller-ID: ToTicketsWorker
Phase: ToTickets
Checkpoint: Round 1 — Epic shape, 6-slice vertical breakdown, minimal DAG blocker edges, and pre-release human gate placement
Context: Turning the approved `spec.md` (`Delivery-Posture: product-production`) for Onboarding and Preference Calibration into an independently executable, acyclic vertical-slice BDD Epic and child ticket plan.

Key constraints from `spec.md`, `map.md`, `glossary-delta.md`, `audit.md`, and repo test seams:
- Three staged glossary terms (`Calibration Session`, `Calibration Evidence`, `Curated Sample`) MUST fold into Slice 1 across `CONTEXT.md` AND both byte-identical mirrors (`skills/cognitive-load-writer/references/glossary.md`, `.agents/skills/cognitive-load-writer/references/glossary.md`) so `TestMCPGlossaryMirrorsStayByteIdentical` stays green.
- `skills/drift_test.go` (`TestRegisteredToolsAreTheFiveMeasurementToolsAndReadWorkflow`, `TestMCPReferenceNamesExactlyTheRegisteredTools`) and `internal/mcpserver/server_test.go` (`testdata/*.tool.json`) enforce exact registered tool parity on every commit.
- Every Epic title MUST be `<= 60` characters.
- Six automated test seams (Pure-Go engine/corpus, live MCP contract/security/OTel/write, real-binary Godog BDD + real multi-process CLI/MCP write test, required Ubuntu/Windows pinned-model CI reference-fixture check, docs/drift/marketplace/MCPB guardrails, required Ubuntu/Windows pinned-Node `node --test` check over the production embedded card script) plus two pre-release human gates (`high [MANUAL-PREREQ]` `host-verification-matrix.md` on macOS arm64 & Windows x64 + `high [ASSUMPTION]` Peter's light/dark visual aesthetics sign-off).
- High-severity `[TRAP-DOOR]` on `update_target_values` additive `if_match`, destination/snapshot binding (including absent-to-created), cooperating cross-process CLI/MCP serialization, structured `if_match_mismatch` refusal (`"Nothing was written"`), and exact TOML precision round-trip.

### Q1
- **Question**: Should we structure this specification as **two chained PR-sized Epics** or **one cohesive Epic**?
- **Options**:
  - A. **Two chained PR-sized Epics** (each title `<= 60` chars):
    - `epic-1`: `Calibration engine, corpus, and safe preference writes` (54 chars; Slices 1–3: glossary + 15-leaf derivation engine, 8-sample tiered corpus + First-Win + pinned-model CI, and additive `if_match` + cross-process CLI/MCP lock).
    - `epic-2` (blocked by `epic-1`): `MCP calibration tools, desktop card, and bundled skill` (54 chars; Slices 4–6: stateless `start_calibration`/`preview_calibration` + OTel/BDD, offline `ui://` MCP App card + pinned-Node CI, and bundled `calibrate` skill + 4-tier fallback + docs/drift/marketplace/MCPB).
  - B. **One cohesive Epic**: `Onboarding and preference calibration` (37 chars) owning all 6 vertical slices under a single parent DAG.
- **Recommendation**: **Option A (Two chained PR-sized Epics)**. The spec spans two genuinely distinct, independently mergeable PR boundaries: PR 1 lands and proves the pure-Go derivation engine, Sidecar-verified 15-leaf corpus CI, and the high-risk `[TRAP-DOOR]` cross-process `if_match` write contract with zero new MCP tool exposure yet; PR 2 layers the two stateless calibration tools, offline MCP App card + pinned-Node CI, bundled `calibrate` skill, and docs/marketplace/MCPB guardrails cleanly on top. (If you prefer a single KanDev execution parent for the whole feature, Option B keeps the exact same 6-slice DAG under one Epic.)
- **Consequences**: Option A gives smaller, safer PR review boundaries and isolates the `[TRAP-DOOR]` write-schema review before UI/skill rollout; Option B simplifies single-epic orchestration at the cost of a larger combined PR. Both preserve identical child slice scope and are trivially reversible before Beads publication.

### Q2
- **Question**: Does this **6-slice vertical tracer-bullet breakdown** have the right granularity, or should any slices be merged or split?
  1. **Slice 1 — Glossary and deterministic 15-leaf derivation engine** (`epic-1/slice-1`, blocked by: none):
     - Folds staged glossary terms (`Calibration Session`, `Calibration Evidence`, `Curated Sample`) into `CONTEXT.md` and both byte-identical mirrors.
     - Implements pure-Go 15-leaf derivation engine: per-leaf usability & structural denominators (preserving genuine `0.0`), `focus_leaves` scoping, raw bucket medians, strict `E < L < H` (`tie` vs `conflict`), Anchor-or-Bracket (`single_anchor`, `anchored`, `bracketed`), asymmetric `mtld` (ignoring `E`, requiring `L`), unrounded `float64` + `FormatFloatTarget`, nearest-`int64`-ties-upward, universal post-normalization strict-bound check (`unrepresentable_midpoint` for integer & machine-precision float midpoints), schema validation without clamping, 4-state taxonomy (`unavailable` never coerced to `0` and never overriding usable observations), and set-only merge patch construction.
     - Automated Seam 1 (engine unit/contract tests) + glossary mirror check.
  2. **Slice 2 — 8-sample tiered Curated Corpus, First-Win demo, and pinned-model CI** (`epic-1/slice-2`, blocked by: Slice 1):
     - Authors and embeds (`embed.FS`) the 8 neutral engineering `Curated Sample`s (`S1`–`S8`, `120–160` `Word`s, `<= 1,200` raw B each), typed manifest, tier-filtered progressive queue (`S1`–`S5` / `S1`–`S6` / `S1`–`S8`), and standalone skippable First-Win before/after pair (`65–85` `Word`s, `<= 600` raw B each, excluded from queue & evidence), measured live with zero static scores or result cache.
     - Automated Seam 1 (corpus neutrality lint, raw byte caps, Pure-Go 8-leaf contrasts & First-Win live delta under isolated `XDG_CONFIG_HOME` + bundled `engineering` `Vocabulary Set`) + Automated Seam 4 (required pinned-model `en_core_web_trf` + `gliner_small-v2.1` reference-fixture tests in both Ubuntu `ci` and Windows `windows` CI workflows verifying all 15 leaves, `TUnits > 0`, `transition_status == "ok"` on `S2`/`S7`, all 3 `diagrammable_prose` axes on `S8`, 10 three-level + 5 `S2`-anchored two-level contrasts, failing hard in CI if models are absent and skipping explicitly locally).
  3. **Slice 3 — Additive `if_match` save precondition and cross-process CLI/MCP write lock** (`epic-1/slice-3`, blocked by: none):
     - Adds destination+snapshot `if_match` token computation (with distinct absent-file sentinel) and a cross-process lock in `internal/preferences` serializing cooperating CLI (`preferences` commands) and `MCP Server` writers around compare-and-commit (documented honestly as cooperating CLI/MCP writers, not non-cooperating external editors).
     - Extends `update_target_values` with optional `if_match` (100% backward-compatible for non-calibration callers), provisional `_meta.ui.visibility = ["model", "app"]` (without expanding `list_target_values` or granting write authority), structured stale refusal (`code: "if_match_mismatch"`, `stale_preview: true`, `"Nothing was written"`, zero `if_match` logging/telemetry, zero unconditional fallback/rebase), and exact TOML precision round-trip for small nonzero floats (`0.00125`) and integer midpoints (`18`). Updates `testdata/update_target_values.tool.json`.
     - Automated Seam 2 (write contract tests) + Automated Seam 3 (real multi-process Godog BDD test racing CLI `preferences set` and MCP `update_target_values` on the same isolated `User Preferences` file, plus absent-to-created sentinel & stale refresh-and-reapprove).
  4. **Slice 4 — Stateless `start_calibration` and `preview_calibration` MCP tools, security, and OTel** (`epic-2/slice-1`, blocked by: Slice 2, Slice 3):
     - Implements `start_calibration` and `preview_calibration` (`ReadOnlyHint: true`, `OpenWorldHint: false`, `_meta.ui.visibility = ["model", "app"]`, `preview_calibration` with NO `_meta.ui.resourceUri`), enforcing `MaxTextBytes = 20,480` / `MaxResultBytes = 65,536`, `observations: []` read-only personal snapshot mode (zero `Document` reads/grants/`Sidecar` work, no `if_match`), pre-measurement aggregate batch bounds (`<= 20` observations, `<= 1 MiB` per inline, `<= 4 MiB` cumulative), `Folder Grant` enforcement & inline UTF-8/NUL validation with zero prose echo, read-only `Sidecar` no-auto-install across `never`/`ask`/`always`, winning `Project Config` overrides & `boundary_notices`, and OTel zero-prose/zero-ratings/zero-paths/zero-`if_match` privacy rig.
     - Updates `testdata/start_calibration.tool.json`, `testdata/preview_calibration.tool.json`, and keeps `skills/drift_test.go` tool-registry assertions green on commit.
     - Automated Seam 2 (live MCP stdio harness + OTel privacy rig) + Automated Seam 3 (real-binary Godog `.feature` journeys covering first-win, Path 1 granted/pasted/denied, Path 2 tier filtering & skip, preview-before-save, session-only/Cancel no-write, Sidecar consent, and zero elicitation on non-eliciting hosts like Pi).
  5. **Slice 5 — Provisional offline MCP App `ui://` card and pinned-Node CI check** (`epic-2/slice-2`, blocked by: Slice 4):
     - Embeds clean production offline `ui://sesame-street-reader/calibration-card.html` (`mimeType: "text/html;profile=mcp-app"`, `_meta.ui.prefersBorder: true`, omitted `_meta.ui.csp`, zero external URLs/network APIs/unsafe DOM sinks, zero Ticket 06 demo fixtures or mock transport shell) and wires `_meta.ui.resourceUri` onto `start_calibration` (updating `testdata/start_calibration.tool.json`).
     - Implements the full Ticket 06 production-corrected card state machine (`first_win` -> `calibrate` -> `preview` -> `saved` / `rejected` / `unknown` / `session_only` / `cancelled` / `handoff_sent`): `_meta`-free `structuredContent`, `ResizeObserver`, light/dark theme vars, exact numeric precision preservation, post-dispatch Save lock, unknown-outcome personal snapshot verification via `preview_calibration({ observations: [] })` (never `list_target_values`), Cancel honesty, degraded `serverTools: false` rating-only handoff (`auto_save: false`, `save_approved: false`, zero raw prose/`if_match`), and session-only delivery honesty.
     - Automated Seam 2 (static CSP/DOM/byte-cap/MIME tests) + Automated Seam 6 (required pinned-Node `node --test` check over the production embedded card script wired into both Ubuntu `ci` and Windows `windows` CI workflows, zero npm deps/bundler, zero silent skip, separate from `go test`).
  6. **Slice 6 — Bundled `calibrate` skill, 4-tier host fallback, bridges, and docs/drift/MCPB guardrails** (`epic-2/slice-3`, blocked by: Slice 5):
     - Authors dedicated `calibrate` skill (`skills/calibrate/SKILL.md` + references), embeds in `skills/embed.go` (`Files`, `Native`, `Names`), exposes via APM/plugin, MCP Skills extension (`skills/list`, `skills/get`), and `read_workflow` (preserving `setup` as `plugin.json` `onboardingSkill` and `cognitive-load-writer` as default `read_workflow` entry).
     - Adds non-intrusive optional post-verification handoff in `skills/setup/SKILL.md` (never re-installing or silently registering MCP) and deliberate pointers in `skills/cognitive-load-writer/SKILL.md` + `references/targets-and-preferences.md`.
     - Codifies the 4-tier progressive enhancement ladder (`Tier 1` provisional card -> `Tier 2` opt-in capability-gated flat single-choice elicitation with zero multi-select arrays -> `Tier 3` host-native ask -> `Tier 4` structured conversation) with identical preview-before-save, failure classification, and Cancel/unknown-outcome honesty.
     - Updates all 5 MCP guides (`README.md`, `SETUP.md`, `docs/usage.md`, `AGENTS.md`, skill MCP/CLI references), `plugin.json` / `apm.yml`, and Automated Seam 5 (`skills/drift_test.go` for 8 tools + `calibrate`, `docs_mcp_test.go`, `plugin_marketplace_test.go`, `skills/mcp_evals_test.go`, `scripts/mcpb/`), recording ONLY verified compatibility claims and explicitly surfacing the provisional desktop contract and pre-release operator gate.
- **Options**:
  - A. **Approve this 6-slice breakdown as proposed**.
  - B. **Merge Slices 1 and 2 into a single slice** (5 slices total: glossary + engine + corpus + pinned-model CI in one ticket).
  - C. **Modify slice boundaries** (specify splits, merges, or reassignments).
- **Recommendation**: **Option A (6 slices)**. Separating pure-Go 15-leaf derivation math + glossary (`Slice 1`, runs in milliseconds) from iterative Sidecar-backed prose authoring + Ubuntu/Windows pinned-model CI tuning (`Slice 2`) keeps every ticket cleanly within a single fresh context window and isolates corpus prose iteration from mathematical edge-case correctness.
- **Consequences**: 6 focused, independently green vertical slices with two parallel roots (`Slice 1` and `Slice 3`). Merging Slices 1+2 (Option B) risks exceeding one context window while tuning 8 samples against live spaCy + GLiNER models.

### Q3
- **Question**: Are the minimal acyclic **DAG blocking edges** and intermediate-green sync rules correct?
  - Proposed child DAG:
    - `Slice 1` (Glossary + 15-leaf derivation): no blockers
    - `Slice 3` (Additive `if_match` + cross-process lock): no blockers (parallel with Slices 1 & 2)
    - `Slice 2` (8-sample corpus + First-Win + pinned-model CI): blocked by `Slice 1`
    - `Slice 4` (Stateless `start_calibration` & `preview_calibration` + security/OTel/BDD): blocked by `Slice 2`, `Slice 3`
    - `Slice 5` (Offline `ui://` MCP App card + pinned-Node CI): blocked by `Slice 4`
    - `Slice 6` (Bundled `calibrate` skill + 4-tier fallback + bridges + docs/drift/marketplace/MCPB): blocked by `Slice 5`
  - (If Option A in Q1 is chosen, `epic-2` is also blocked by `epic-1`.)
- **Options**:
  - A. **Approve the exact DAG and intermediate-green sync rules** (Slice 4 updates `testdata/*.tool.json` and minimal `skills/drift_test.go` tool-list parity so `go test ./...` stays green before Slice 6 lands the full `calibrate` skill & docs).
  - B. **Adjust blocking edges** (specify edge additions or removals).
- **Recommendation**: **Option A**. Every edge is a genuine technical dependency with zero redundant transitive edges (`Slice 4` inherits `Slice 1` via `Slice 2`, `Slice 6` inherits `Slice 4` via `Slice 5`), and keeping `skills/drift_test.go` green in Slice 4 guarantees every commit passes `mise run test`.
- **Consequences**: Maximum safe parallelism on day 1 (`Slice 1` and `Slice 3` start simultaneously), zero stubbed resources (`_meta.ui.resourceUri` is attached only when Slice 5 ships the real embedded card), and clean sequential integration on Slices 4–6.

### Q4
- **Question**: How should the **mandatory pre-release human gates** (`high [MANUAL-PREREQ]` real-host macOS `arm64` & Windows `x64` verification via `host-verification-matrix.md` and `high [ASSUMPTION]` Peter's light/dark visual aesthetics sign-off) be surfaced in the ticket plan?
- **Options**:
  - A. **Embed explicitly as release-blocking gates in the Epic design/acceptance AND in Slice 5 (card) & Slice 6 (docs/compatibility claims — keeping unverified desktop hosts explicitly provisional/unclaimed until recorded)**, without creating a separate automated-work-blocking manual ticket.
  - B. **Add a 7th dedicated manual-verification child ticket** blocked by Slice 6 to track execution of `host-verification-matrix.md` and Peter's visual sign-off in Beads before closing the Epic.
- **Recommendation**: **Option A (or B if you want an explicit Beads checklist item for KanDev/human handoff)**. Specifically, **Option A** guarantees automated implementation agents can finish Slices 1–6 cleanly without hitting an uncompletable manual ticket while still surfacing both `high` release gates visibly in the Epic acceptance criteria and Slice 5/6 bodies and forcing Slice 6's docs/metadata to remain strictly honest about provisional/unverified host support. (If you prefer a dedicated human-owned ticket so the Epic cannot close until an operator checks it off, Option B makes that gate explicit in Beads.)
- **Consequences**: Option A keeps every child ticket agent-grabbable (`ready-for-agent`) while preserving full release-gate visibility; Option B adds one human-only closing ticket blocked by Slice 6 (which must NOT be tagged for automated agent execution).
```

#### Data-Round-ID 29 — Data2 Reply (`Data2` -> `agent://ToTicketsWorker`)

```markdown
Data-Round-ID: 29
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Use the two named, chained Execution Epics. Epic 1 delivers the tested engine/corpus and backward-compatible write precondition; Epic 2 integrates the complete onboarding experience. A merge boundary is not a release boundary: do not publish the provisional desktop contract or ship the calibration release before the Epic 2 gates are met.
- **Rationale**: The workflow profile explicitly favors chaining multi-PR Execution Epics. Separate review of the public write contract is more valuable here than one orchestration parent.
- **Confidence**: high
- **Reopens if**: Epic 1 cannot land green and backward-compatible without Epic 2.
- **Review Flag**: none

### Q2
- **Selection**: A
- **Answer**: Keep six slices, each independently verifiable with Given/When/Then acceptance. Slice 1 updates the glossary and both mirrors together; Slice 3 proves stale, retargeted and absent-to-created refusal, write precision, and real CLI/MCP cooperation against the existing write tool without stubbing `preview_calibration`; Slice 4 owns the real preview → stale refusal → fresh preview → explicit reapproval flow. Land `update_target_values` app visibility with the actual card in Slice 5, without adding authority or changing `list_target_values` visibility. Slice 6 must deliver working, opt-in, capability-gated Tier 2 form elicitation on the approved eight-tool surface, not just skill prose; keep agent/card behaviors in the approved client/real-host seams rather than claiming the binary proves them.
- **Rationale**: Keep engine correctness separate from live corpus tuning and land UI metadata with its actual caller. The approved spec requires functional fallbacks and observable acceptance at the seam that can prove each behavior.
- **Confidence**: high
- **Reopens if**: An approved behavior cannot be delivered and independently verified within its assigned slice.
- **Review Flag**: high [TRAP-DOOR]: Carry into both Epic headers: additive public `if_match` contract, exact destination/snapshot binding, cooperating-writer serialization, structured no-write refusal, exact precision and no unconditional or duplicate write after stale or ambiguous outcomes.

### Q3
- **Selection**: A
- **Answer**: Keep the exact DAG, with Slices 1 and 3 independent: `1→2`, `2→4`, `3→4`, `4→5`, `5→6`, plus Epic 1 blocking Epic 2. Green-on-commit means migrating every affected guard with the public change: Slice 3 updates the write fixture and documents `if_match` in `docs/usage.md`; Slice 4 updates both discovery paths, the exact tool counts/lists in `server_test.go`, `docs_mcp_test.go` and `skills/drift_test.go`, the writer MCP reference tool table, and usage-guide parameters plus one valid JSON example per new tool. Slice 5 links the real resource and updates its fixtures in the same change. Do not defer these items to Slice 6 or loosen the exact checks.
- **Rationale**: `docs_mcp_test.go` requires both live schema parameter coverage and an example per tool; `skills/drift_test.go` compares the real writer reference table against discovery. Fixture and test-list edits alone would not keep Slice 4 green.
- **Confidence**: high
- **Reopens if**: An explicit dependency is disproved or another repository guard must move with a public contract change.
- **Review Flag**: none

### Q4
- **Selection**: A
- **Answer**: Put both unchecked release gates at the top of Epic 2 and cross-link them from Slices 5 and 6. Name the release operator for candidate-binary runs on macOS arm64 and Windows x64, and Peter for the separate light/dark visual sign-off (`high [ASSUMPTION]`). Record at least one observed end-to-end interactive desktop route and evidence for every claimed host/version/platform. Implementation tickets can close with the gates explicitly pending; release, compatibility claims and freezing the provisional wire contract cannot proceed without the required evidence. No seventh automated-work blocker.
- **Rationale**: Keep execution zero-pause without letting simulated checks, a merged PR, or a closed implementation ticket count as human verification.
- **Confidence**: high
- **Reopens if**: The release handoff cannot retain an explicit blocking gate and its evidence without a human-owned work item.
- **Review Flag**: high [MANUAL-PREREQ]: A release operator must execute and record the isolated-preferences real-host matrix on both supported platforms; this does not substitute for Peter’s visual approval.
```

#### Data-Round-ID 30 — Worker Request (`ToTicketsWorker` -> `agent://Data2`)

```markdown
Data-Round-ID: 30
Caller-ID: ToTicketsWorker
Phase: ToTickets
Checkpoint: Round 2 — Final Review & Approval of Complete Two-Epic, Six-Slice Vertical BDD Plan
Context: Incorporating every Round 1 (`Data-Round-ID: 29`) decision under `Delivery-Posture: product-production`:
- Two chained PR-sized Execution Epics (`epic-1` blocks `epic-2`), with the explicit merge-is-not-release rule and `high [TRAP-DOOR]` carried in BOTH Epic headers, and both unchecked pre-release human gates (Release Operator macOS `arm64` & Windows `x64` isolated-preferences matrix + Peter's light/dark visual sign-off) placed at the top of `epic-2` and cross-linked from Slices 5 & 6.
- Six independently executable, green-on-commit vertical slices:
  - `epic-1/slice-1`: Glossary (`CONTEXT.md` + both mirrors) + deterministic 15-leaf derivation engine.
  - `epic-1/slice-2` (blocked by `epic-1/slice-1`): 8-sample tiered `Curated Sample` corpus (`S1`–`S8`), First-Win demo, Pure-Go contract tests & required Ubuntu/Windows pinned-model CI reference-fixture seam.
  - `epic-1/slice-3` (no blockers): Additive `if_match` write precondition, destination/snapshot binding (incl. absent-to-created & retargeted), cross-process cooperating CLI/MCP lock, structured `if_match_mismatch` refusal (`"Nothing was written"`), exact TOML precision round-trip, real multi-process CLI/MCP BDD (no `preview_calibration` stub; no `_meta.ui.visibility` yet), plus `testdata/update_target_values.tool.json` and `docs/usage.md` `if_match` docs.
  - `epic-2/slice-1` (blocked by `epic-1/slice-2`, `epic-1/slice-3`): Stateless `start_calibration` & `preview_calibration` (incl. `observations: []` read-only personal snapshot mode, pre-measurement batch bounds `20` / `1 MiB` / `4 MiB`, Folder Grants, inline UTF-8/NUL validation, zero prose echo, read-only Sidecar no-auto-install across `never`/`ask`/`always`, MCP byte caps, OTel zero-prose/zero-ratings/zero-paths/zero-`if_match` privacy rig, real preview -> stale refusal -> fresh preview -> explicit reapproval flow, real-binary Godog BDD), PLUS same-commit migration of both discovery paths (`testdata/*.tool.json`), exact tool counts/lists in `server_test.go`, `docs_mcp_test.go`, `skills/drift_test.go`, writer MCP reference tool table, and `docs/usage.md` parameters + one valid JSON example per new tool.
  - `epic-2/slice-2` (blocked by `epic-2/slice-1`): Production offline embedded `ui://sesame-street-reader/calibration-card.html` (`mimeType: "text/html;profile=mcp-app"`, `_meta.ui.prefersBorder: true`, omitted `_meta.ui.csp`, zero network/unsafe DOM/prototype fixtures), linking `_meta.ui.resourceUri` on `start_calibration` and provisional `_meta.ui.visibility = ["model", "app"]` on `start_calibration`, `preview_calibration`, and `update_target_values` (without adding write authority or expanding `list_target_values`) with same-commit fixture updates, full production-corrected card state machine (post-dispatch Save lock, unknown-outcome personal snapshot check via `preview_calibration({ observations: [] })`, Cancel honesty, degraded `serverTools: false` rating-only handoff, session-only delivery honesty, exact numeric precision, empty-selection guards), static safety tests, and required pinned-Node `node --test` CI check wired into both Ubuntu `ci` and Windows `windows` workflows.
  - `epic-2/slice-3` (blocked by `epic-2/slice-2`): Dedicated bundled `calibrate` skill (`skills/embed.go`, APM/plugin, MCP Skills extension, `read_workflow`, preserving `setup` as `onboardingSkill` and `cognitive-load-writer` as default `read_workflow`), `setup` & `cognitive-load-writer` bridges, working opt-in capability-gated Tier 2 bounded single-round flat MCP form elicitation on the approved 8-tool surface (strictly gated on `supportsFormElicitation(req)`, zero multi-select arrays, no required booleans, returning selection only and never writing directly or authorizing a changed patch; zero `InputRequests` on non-eliciting hosts like Pi) plus Tier 3 native ask & Tier 4 conversation parity, full Seam 5 docs/metadata/drift/marketplace/evals/MCPB guardrails using ONLY verified support claims, and explicit pre-release operator gate linkage.

- Complete DAG edges (`blocked_plan_key` <- `blocker_plan_key`):
  1. `epic-1/slice-2` blocked by `epic-1/slice-1`
  2. `epic-2` blocked by `epic-1`
  3. `epic-2/slice-1` blocked by `epic-1/slice-2`
  4. `epic-2/slice-1` blocked by `epic-1/slice-3`
  5. `epic-2/slice-2` blocked by `epic-2/slice-1`
  6. `epic-2/slice-3` blocked by `epic-2/slice-2`

- Rolled-up Review Flags preserved verbatim across the plan:
  - `high [TRAP-DOOR]` — additive public `if_match` schema, destination/snapshot binding (incl. absent-to-created & retargeted), cooperating cross-process CLI/MCP serialization, structured no-write refusal, exact TOML precision round-trip, no unconditional or duplicate write after stale or ambiguous outcomes.
  - `high [MANUAL-PREREQ]` — Release Operator executes `host-verification-matrix.md` against the candidate binary with isolated preferences on macOS `arm64` and Windows `x64` (recording >= 1 observed end-to-end interactive desktop route and evidence for every claimed host/version/platform) before publishing compatibility claims or freezing the provisional MCP App wire contract.
  - `high [ASSUMPTION]` — Peter visually inspects the rendered production card inside a real desktop host in both light and dark modes before visual design sign-off.
  - `medium [ASSUMPTION]` — Desktop host support for local stdio MCP Apps (ChatGPT/Codex Desktop where `enable_mcp_apps` / `mcp_2026_07_28` currently report under development / `false`) and local stdio/MCPB form elicitation (Claude Desktop Chat) remains unverified until recorded live.
  - `medium [POLICY-TENSION]` — Public marketplace distribution restrictions for local stdio MCP Apps (OpenAI Plugin Directory partner allowlisting; Anthropic `.mcpb` directory deprecation / remote-only scope); user-installed local stdio, self-distributed `MCPB Bundle`s, and local Codex marketplaces are existing distribution channels, not verified MCP App UI compatibility.
  - `medium [ASSUMPTION]` — Numeric precision parity between preview display, approval payload, and TOML disk round-trip for small nonzero floats and integer midpoints.
  - `medium [ASSUMPTION]` — `Curated Sample` coverage and byte sizing remain hypotheses until live full-tier `spacy+gliner` measurement passes in Slice 2 CI.

### Q1
- **Question**: Do you approve the **two-Epic titles (`<= 60` chars), priorities, and exact Epic-level BDD acceptance criteria** (including the merge-is-not-release rule, `high [TRAP-DOOR]` header notice on both Epics, and both unchecked pre-release human gates at the top of `epic-2`)?
  - `epic-1` (priority `1`): `Calibration engine, corpus, and safe preference writes` (54 chars)
    - Acceptance summary: Given isolated `User Preferences` and `CONTEXT.md` + both mirrors, When all Epic 1 slices run, Then the 3 staged glossary terms stay byte-identical across all 3 files, the 15-leaf derivation engine passes all edge cases (denominators, genuine `0.0`, `focus_leaves`, `tie`/`conflict`/`unrepresentable_midpoint`, asymmetric `mtld`, unrounded `float64`/`FormatFloatTarget`, nearest-`int64`-ties-upward, 4-state taxonomy, set-only merge), the 8-sample corpus + First-Win demo pass Pure-Go and Ubuntu/Windows pinned-model CI reference fixtures, and `update_target_values` enforces backward-compatible additive `if_match`, destination/snapshot binding (incl. absent-to-created & retargeted), cooperating cross-process CLI/MCP serialization, structured `if_match_mismatch` (`"Nothing was written"`), and exact TOML precision round-trips with zero stubs.
  - `epic-2` (priority `1`, blocked by `epic-1`): `MCP calibration tools, desktop card, and bundled skill` (54 chars)
    - Acceptance summary: Given an isolated MCP Server session with Epic 1 landed, When all Epic 2 slices run, Then `start_calibration` and `preview_calibration` complete live Path 1 & Path 2 workflows (including `observations: []` read-only personal snapshot mode, batch bounds, Folder Grants, read-only Sidecar consent across `never`/`ask`/`always`, MCP byte caps, OTel privacy rig, and real preview -> stale `if_match` -> fresh preview -> explicit reapproval), the embedded offline `ui://` card passes static CSP/DOM checks and required Ubuntu/Windows pinned-Node `node --test` checks (post-dispatch Save lock, unknown-outcome snapshot verification, Cancel honesty, degraded `serverTools: false` handoff, session-only delivery honesty), the bundled `calibrate` skill + opt-in capability-gated Tier 2 flat form elicitation + Tier 3/4 parity + bridges + docs/drift/marketplace/evals/MCPB guardrails stay green using only verified claims, AND release/compatibility publication remains explicitly blocked on the two unchecked pre-release human gates (Release Operator macOS `arm64` + Windows `x64` real-host matrix & Peter's light/dark visual sign-off).
- **Options**:
  - A. **Approve both Epics as specified**.
  - B. **Request specific revisions** to Epic titles, boundaries, headers, or acceptance criteria.
- **Recommendation**: **Option A**. Both titles stay under 60 chars, honor every Round 1 correction, keep Epic 1 independently green and backward-compatible, and prevent merge from masquerading as release approval.
- **Consequences**: Locks clean parent Epic definitions ready for Main's Beads publication in Step 6.

### Q2
- **Question**: Do you approve the **6 child tickets' Given/When/Then BDD acceptance criteria, same-commit guard migrations, and concrete verification commands**?
  - `epic-1/slice-1` (P1): Glossary (`CONTEXT.md` + both mirrors) + 15-leaf derivation engine. Verification: `go test -count=1 ./internal/calibration/...` + `go test -count=1 -run TestMCPGlossaryMirrorsStayByteIdentical .`.
  - `epic-1/slice-2` (P1, blocked by `epic-1/slice-1`): Embedded 8-sample corpus (`S1`–`S8`) + First-Win demo + Pure-Go & required Ubuntu/Windows pinned-model CI reference-fixture seam. Verification: Pure-Go `go test -count=1 ./internal/calibration/...`, pinned-model reference-fixture run in Ubuntu `ci` and Windows `windows` CI workflows (`SESAME_SIDECAR_PYTHON=... go test -count=1 ./internal/calibration/...`), hard-failing in CI if models are absent.
  - `epic-1/slice-3` (P1, no blockers): Additive `if_match`, destination/snapshot binding (absent-to-created, stale, retargeted), cooperating cross-process CLI/MCP lock in `internal/preferences`, structured `if_match_mismatch` refusal (`"Nothing was written"`), exact TOML precision round-trip, real multi-process CLI+MCP BDD, `testdata/update_target_values.tool.json`, and `docs/usage.md` `if_match` docs. Verification: `go test -count=1 ./internal/preferences/... ./internal/mcpserver/...` + real multi-process Godog feature run + `go test -count=1 -run TestMCP .`.
  - `epic-2/slice-1` (P1, blocked by `epic-1/slice-2`, `epic-1/slice-3`): Stateless `start_calibration` & `preview_calibration` (`observations: []` snapshot mode, pre-measurement batch bounds `20` / `1 MiB` / `4 MiB`, Folder Grants, inline UTF-8/NUL validation, zero prose echo, read-only Sidecar no-auto-install across `never`/`ask`/`always`, MCP byte caps, OTel privacy rig, real preview -> stale `if_match` -> fresh preview -> reapproval flow, Godog `.feature` journeys) + same-commit updates to `testdata/start_calibration.tool.json`, `testdata/preview_calibration.tool.json`, `server_test.go`, `docs_mcp_test.go`, `skills/drift_test.go`, writer MCP reference tool table, and `docs/usage.md` parameters + 1 valid JSON example per new tool. Verification: `go test -count=1 ./internal/mcpserver/... ./skills/...` + `go test -count=1 -run TestMCP .` + targeted Godog `./features/` run.
  - `epic-2/slice-2` (P1, blocked by `epic-2/slice-1`): Embedded offline `ui://sesame-street-reader/calibration-card.html` + `_meta.ui.resourceUri` on `start_calibration` + provisional `_meta.ui.visibility = ["model", "app"]` on `start_calibration`, `preview_calibration`, and `update_target_values` (never `list_target_values`, no added write authority) + same-commit tool fixture updates + full production-corrected card state machine + static CSP/DOM/byte-cap/MIME tests + required pinned-Node `node --test` check wired into both Ubuntu `ci` and Windows `windows` CI workflows + cross-link to Epic 2 unchecked release gates. Verification: `go test -count=1 ./internal/mcpserver/...` + pinned `node --test <card-test-file>` (verified on Ubuntu & Windows CI).
  - `epic-2/slice-3` (P1, blocked by `epic-2/slice-2`): Bundled `calibrate` skill (`skills/embed.go`, APM/plugin, MCP Skills extension, `read_workflow`, keeping `setup` as `onboardingSkill` and `cognitive-load-writer` as default `read_workflow`), `setup` & `cognitive-load-writer` bridges, working opt-in capability-gated Tier 2 bounded single-round flat MCP form elicitation on the approved 8-tool surface (zero multi-select arrays, no required booleans, selection-only/zero direct writes, zero `InputRequests` when `supportsFormElicitation(req) == false`) + Tier 3/4 parity, full 5-guide docs/metadata/drift/marketplace/evals/MCPB guardrails using ONLY verified claims, and cross-link to Epic 2 unchecked release gates. Verification: `go test -count=1 ./internal/mcpserver/... ./skills/... ./scripts/mcpb/...` + `go test -count=1 -run 'TestMCP|TestCodex|TestClaude' .` + targeted Godog `./features/` + `mise run ci`.
- **Options**:
  - A. **Approve all 6 child slices, acceptance criteria, same-commit guard migrations, and verification seams**.
  - B. **Request specific revisions** to any slice's scope, BDD criteria, or verification commands.
- **Recommendation**: **Option A**. Every spec invariant, all 6 automated test seams, all same-commit repository guards, and both human release gates are explicitly owned with zero gaps and zero overstated binary proofs.
- **Consequences**: Every child ticket is self-contained and executable in an isolated worktree without external context.

### Q3
- **Question**: Do you grant **final ToTickets approval (`Status: approved`)** for this complete handoff plan (2 chained Epics, 6 vertical slices, 6 minimal acyclic DAG edges, and all rolled-up Review Flags) so `ToTicketsWorker` can yield the structured plan for Step 6 Beads handoff?
- **Options**:
  - A. **Approve the complete ToTickets handoff plan (`Status: approved`)**.
  - B. **Hold approval and request one final refinement round (`Status: continue`)**.
- **Recommendation**: **Option A** (provided Q1–Q2 pass without structural changes; choose B if any detail needs one final pass in Round 3/3).
- **Consequences**: Completes Step 5 cleanly in 2 rounds so Main can validate the bilateral audit trail, persist `handoff-plan.json`, and publish the Epics and child Work Items to Beads in Step 6.
```

#### Data-Round-ID 30 — Data2 Reply (`Data2` -> `agent://ToTicketsWorker`)

```markdown
Data-Round-ID: 30
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: A
- **Answer**: Approve both titles, P1 priorities, the Epic split, and the acceptance scope. Keep the public `if_match` contract in both headers and both unchecked human gates at the top of Epic 2. Keep executable Given/When/Then assertions on the child tickets; the Epic summaries roll up that evidence and do not substitute for it.
- **Rationale**: The write contract can be reviewed and merged independently; only the full workflow with recorded gate evidence is eligible for release.
- **Confidence**: high
- **Reopens if**: Epic 1 loses its backward-compatible merge boundary or either human gate stops blocking release.
- **Review Flag**: high [TRAP-DOOR]: Preserve the public save contract and real-host write-approval evidence. Both human gate flags remain separate and unchecked.

### Q2
- **Selection**: A
- **Answer**: Approve all six slices and verification seams, with mandatory command cleanup in the final handoff. Replace the local `mise run ci`, broad `-run TestMCP`/package-wide runs where a narrower selector suffices, and unresolved command placeholders with focused test names, a named pinned-Node test file, and `BDD_FEATURES` or `BDD_TAGS` selectors against `go test -count=1 -run '^TestFeatures$' ./features/`. Name the new tests/selectors in the tickets so their implementers can create them. Keep existing required CI jobs intact. Give the full-tier fixture its own required, focused step after pinned-model setup on Ubuntu and Windows, with the actual platform-specific interpreter in step `env` and a hard failure if either model is missing; do not make the ordinary unit invocation depend on model availability. Migrate any Tier 2 schema, fixtures and parameter docs alongside Tier 2, with no ninth tool.
- **Rationale**: `features/bdd_test.go` otherwise runs every feature; `mise run ci` includes coverage, vulnerability and mutation gates; Windows currently sets `SESAME_SIDECAR_PYTHON` only on the BDD step. A package-wide command with `...` as the interpreter does not describe a runnable cross-platform model gate.
- **Confidence**: high
- **Reopens if**: A required automated seam lacks a targeted runnable check or can report green in CI with missing prerequisites.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Final ToTickets approval for the two Epics, six slices, exact DAG and rolled-up flags, with the Q2 command corrections incorporated in the handoff. No extra decision round is needed. Main may proceed with the authorized Beads handoff; this approval is not `kandev:ready` dispatch approval and is not release sign-off.
- **Rationale**: The remaining changes make execution instructions precise without changing scope, sequencing, or release gates. The repo issue-tracker adapter requires separate user authorization for KanDev dispatch.
- **Confidence**: high
- **Reopens if**: The handoff changes scope, blocking edges, the public save contract, or the ownership or blocking status of either human gate.
- **Review Flag**: none
```

<!-- BOUNDARY-END: to-tickets -->
