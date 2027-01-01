# Audit Trail — onboarding-preference-calibration

- **Effort**: `onboarding-preference-calibration`
- **Primary Repo Root**: `/Users/poconnor/peter_code/sesame-street-reader`
- **Active Delivery Posture**: `product-production`
- **Active Data Agent ID**: `Data2` (generation 2)
- **Dispatch Mode**: normal (`draft: false`)

## Original Prompt

```text
Idea:  Feedback from first users:  I'm glad I installed it.  But what do I do with it now?  How does it help me?  Can it show me what to do?  How does it reduce my cognitive load?  How do I know what score values I should even try to optimize and tune for me when I'm reading on a normal day or not normal?

The through line I read: I don't know how tune the system for me using all of these different numbers.

Therefore I want us to have an onboarding skill or tooling which guides the user through either:

1. Asking to provide example documents which are "hard to read", "too easy to read", "I like reading this" -> These then allow us to tune 'bad', 'good', 'better'
2. Providing examples of different documents which high different core areas of cognitive load.  The person rates them using native question ask tooling or an MCP card (for ui this would be AMAZING to do, the more UI we can be on those desktop apps is ABSOLUTELY a MUST) which allows us to iterate through where we want to curate their output values for their user settings.
```

## Rolled-Up Review Flags

- **high** `[TRAP-DOOR]`: Adding `if_match` and a structured stale-precondition error extends the public `update_target_values` tool schema. Keep backward compatibility for non-calibration callers, exact destination and snapshot freshness binding (including absent-to-created and retargeted destinations), cooperating cross-process CLI/MCP write serialization, structured no-write refusal (`code: "if_match_mismatch"`, `stale_preview: true`, `"Nothing was written"`), real host write-approval evidence, exact TOML precision round-trips, and zero unconditional or duplicate writes after stale or ambiguous outcomes release-blocking.
- **high** `[MANUAL-PREREQ]`: Neither static asset checks nor the pinned-Node `node --test` check can prove real desktop iframe CSP, host approval UX, or live protocol negotiation. Before publishing desktop compatibility claims or freezing the provisional MCP App wire contract, a release operator must execute `host-verification-matrix.md` against the candidate binary in real desktop hosts on macOS `arm64` and Windows `x64` using isolated preferences, recording at least one observed end-to-end interactive desktop route and evidence for every claimed host/version/platform. This does not substitute for Peter's visual approval.
- **high** `[ASSUMPTION]`: Visual quality, contrast, typography, and ADHD-friendly scannability of the rendered production card remain unverified. Peter must visually inspect the rendered production card inside a real desktop host in both light and dark modes before the visual design is accepted.
- **medium** `[ASSUMPTION]`: Desktop host support for local stdio MCP Apps (ChatGPT/Codex Desktop where `enable_mcp_apps` and `mcp_2026_07_28` currently report under development / `false`) and local stdio/MCPB form elicitation (Claude Desktop Chat) is unverified in live GUI sessions. Record exact host, version, platform, and observed behavior before locking protocol details or claiming compatibility.
- **medium** `[POLICY-TENSION]`: Public marketplace distribution of local stdio MCP Apps faces host policy restrictions (OpenAI Plugin Directory partner allowlisting for desktop-only local stdio servers; Anthropic deprecation of `.mcpb` directory listings and remote-only scope for some MCP Apps extensions). User-installed local stdio, self-distributed `MCPB Bundle`s, and local Codex marketplaces remain supported existing distribution channels—not verified MCP App UI compatibility on those hosts.
- **medium** `[ASSUMPTION]`: Host UI rendering may not preserve numeric precision; verify that preview display, approval payload, and TOML disk round-trip agree exactly for small nonzero floats and integer midpoint cases.
- **medium** `[ASSUMPTION]`: `Curated Sample` metric coverage and byte sizing remain authoring hypotheses until the finished corpus is measured live across all three availability tiers, including the full `spacy+gliner` model tier in Slice 2 CI.

## Chronological Log & Verified Data Exchanges

<!-- BOUNDARY-START: charting -->
### Boundary `charting` — ChartingWorker (Data-Round-IDs 1..2, Data generation 1)

#### Data-Round-ID 1 — Worker Request (`ChartingWorker` -> `agent://Data`)

```markdown
Data-Round-ID: 1
Caller-ID: ChartingWorker
Phase: Charting
Checkpoint: Destination, Delivery Posture, and Core Scope & Domain Forks
Context: Original user idea: First users of `sesame-street-reader` report "I'm glad I installed it, but what do I do with it now? How does it help me? How does it reduce my cognitive load? How do I know what score values to optimize and tune for me on a normal day or not normal?" The user wants an onboarding skill or tooling guiding users through: (1) providing their own example docs ("hard to read", "too easy to read", "I like reading this") to tune 'bad', 'good', 'better'; and/or (2) rating curated example docs hitting distinct core areas of cognitive load via native question-ask tooling or an MCP UI card ("the more UI we can be on those desktop apps is ABSOLUTELY a MUST") to iteratively curate their user settings.

Codebase facts verified:
- `internal/preferences/schema.go` & ADR 0005: 15 Target Value leaves across 13 Cognitive Load Metrics (8 pure-Go leaves, 4 spaCy leaves, 3 spaCy+GLiNER leaves). Layered TOML (`cogload-preferences.toml`) with User Preferences base + top-down Project Config cascade. Zero built-in Target Values, purely diagnostic (exit 0), signed `Measured - Target` diffs. No `'bad'/'good'/'better'` bands and no named reading-state profiles exist in TOML today (`Reading Load Posture` is currently a qualitative skill concept only).
- `CONTEXT.md` `_Avoid_` list: `Target Value` avoids "threshold, limit, gate, rule, budget"; `User Preferences` avoids "default targets, global profile"; `Reading Load Posture` avoids "difficulty level, reading level".
- `internal/mcpserver/` & `go.mod`: Go SDK `v1.9.1` (MCP `2026-07-28`), 6 tools (`measure_document`, `measure_sections`, `list_target_values`, `list_vocabulary_sets`, `update_target_values`, `read_workflow`), Folder Grants, MCP Skills extension + `read_workflow` fallback, MCP form elicitation already used for `model_setup`, MCPB bundles for macOS arm64 & Windows x64, `mcp register` for Codex / Pi / Oh My Pi, `plugin.json` (`com.openai.onboardingSkill: "./skills/setup/SKILL.md"`).
- `skills/setup/SKILL.md` covers install/repair/Codex MCP registration only, ending with "ask to measure any Markdown file." Existing sample docs live in `docs/legacy_examples/` and `docs/example_bad/`.

### Q1
- **Question**: What should the **Delivery Posture** be for this effort?
- **Options**: A. `product-production` — shippable external-user feature meeting repo release, schema, privacy, telemetry, cross-host fallback, and BDD test standards; B. `local-production` — personal/internal workflow quality without full external release packaging/compatibility hardening; C. `poc` — exploratory prototype only.
- **Recommendation**: **A (`product-production`)**. `sesame-street-reader` is already distributed to external first users via Homebrew, Scoop, `install.ps1`, `plugin.json`, and signed/checksummed MCPB bundles, and this effort directly addresses first-user onboarding feedback.
- **Consequences**: Requires real BDD acceptance scenarios (`features/`), strict Folder Grant and schema compatibility, graceful fallback across MCP hosts without UI cards, and alignment with existing release/docs standards. Easy to narrow scope via out-of-scope rules without dropping quality bar.

### Q2
- **Question**: What is the **Destination** of this Wayfinder map?
- **Options**: A. An implementation-ready specification (and executable ticket plan) for a **guided post-install onboarding & preference-calibration experience** combining: (i) MCP server tooling + rich desktop UI cards (with native-ask/conversational fallback), (ii) bundled onboarding/calibration skill workflow(s) served via both `apm`/plugin and MCP, and (iii) preference persistence into `User Preferences` (plus any agreed TOML/profile evolution); B. Skill-only onboarding and calibration workflow using only the 6 existing MCP tools and CLI (no new MCP tools or UI cards); C. A standalone external web/desktop GUI app separate from the MCP server and skills.
- **Recommendation**: **A**. The user explicitly called out desktop MCP UI cards as "ABSOLUTELY a MUST", and the codebase already ships a single Go binary serving MCP tools + embedded skills (`ADR 0007`). Putting the calibration backend, UI resource/cards, and skill guidance inside the existing repo/MCP server preserves single-binary distribution and schema parity.
- **Consequences**: Touches MCP server capabilities/protocol research (MCP Apps / UI cards / elicitation across desktop hosts), calibration workflow & math design, bundled sample corpus, and skill/plugin onboarding wiring. Reversible before implementation; avoids building a separate installer or browser-only side app.

### Q3
- **Question**: How should the codebase resolve the domain tension between today's single flat `Target Value` per metric (`ADR 0005`) and the prompt's mention of **(1) tuning `'bad'`, `'good'`, `'better'`** and **(2) "normal day or not normal"** reading states?
- **Options**: A. **Keep `cogload-preferences.toml` as single Target Values per metric, PLUS explore named Reading Load Posture profiles** (e.g., default/normal-day vs low-bandwidth/not-normal-day) while treating `"hard to read" / "too easy to read" / "I like reading this"` (and `'bad' / 'good' / 'better'`) strictly as **calibration input ratings** that mathematically derive the user's Target Values (keeping `ADR 0005`'s zero-built-in-defaults & purely-diagnostic `Measured - Target` model intact); B. **Add 3-tier diagnostic bands (`bad` / `good` / `better`) per metric** directly into `cogload-preferences.toml` and `cogload` output (major schema + ADR 0005 revision), in addition to or instead of named reading-state profiles; C. **Strict existing schema only**: keep only the single flat `cogload-preferences.toml` target layer with no named reading-state profiles and no bands; handle "normal vs not normal day" purely via live prompt overrides as `cognitive-load-writer` does today.
- **Recommendation**: **A (with the exact profile schema & calibration math settled in a dedicated Decision Ticket)**. In `CONTEXT.md`, `Target Value` explicitly avoids pass/fail bands/thresholds/gates, while "normal day vs not normal day" maps directly to situational **Reading Load Posture** (e.g., a user calibrating a default/normal posture and optionally a low-bandwidth/tired-day posture). Treating user ratings ("too hard", "just right", "too simple") as *calibration inputs* rather than polluting TOML with judgmental `'bad'` labels honors both the user's mental model and UDL neutrality.
- **Consequences**: Option A preserves backward compatibility with existing `cogload-preferences.toml` and all 15 leaf keys, while still letting us decide cleanly in a `grilling` ticket whether named user posture profiles belong in TOML v2 or stay as saved named target sets. Option B would break/expand all preference CLI/MCP schemas and report tables; Option C leaves the user's explicit "normal day or not normal" pain point unaddressed in saved settings.

### Q4
- **Question**: Should **both** calibration paths from the prompt AND the initial **"what do I do now?" post-install orientation** be in scope together?
- **Options**: A. **All three integrated into one guided flow**: (1) brief interactive "what this does & how it helps you" orientation + quick demo/first-win, (2) Path 1 — calibrate from user-provided example documents ("hard to read", "too easy", "I like reading this"), and (3) Path 2 — calibrate interactively by rating curated built-in example snippets/documents targeting core cognitive-load dimensions; B. **Path 2 (curated built-in examples + UI rating) only** for v1, deferring user-provided document calibration to Out of Scope; C. **Calibration only** (Paths 1 + 2), leaving the "what do I do now?" orientation out of scope for `skills/setup`.
- **Recommendation**: **A**. The two calibration paths serve different users naturally (users with existing docs on disk vs first-time users with nothing ready to feed in), and can share the exact same underlying calibration engine and preference-writing step. Adding a short orientation bridge from `skills/setup` directly answers the first half of the user feedback ("what do I do with it now? How does it help me?").
- **Consequences**: Slightly broader UX surface, so we should keep the curated corpus compact and focused on the highest-signal cognitive-load dimensions (and handle Go-only vs full 13-metric installs gracefully). Both paths feed one unified calibration model rather than two disconnected tools.

### Q5
- **Question**: Which **desktop MCP hosts and UI mechanisms** should we prioritize for the interactive UI card / rating experience, and how should we handle hosts without rich UI support?
- **Options**: A. **Standards-first MCP UI + graceful degradation**: research and target **MCP Apps (`ext-apps` / interactive HTML UI resources)** + **MCP Form Elicitation** across primary desktop hosts (ChatGPT Desktop / Codex, Claude Desktop, VS Code / Cursor) with clean fallback to host-native ask/question tooling and structured conversational rating on text/CLI hosts (Pi, Oh My Pi, Codex CLI, Claude Code); B. **ChatGPT Desktop / OpenAI Apps SDK only** (tailored to `plugin.json` `com.openai` surface), ignoring Claude Desktop and generic MCP Apps; C. **MCP Form Elicitation + native agent ask tools only** (skip HTML/card UI resources entirely).
- **Recommendation**: **A**. The repo already invests in cross-host MCP standards (`go-sdk v1.9.1`, MCP `2026-07-28`, MCPB bundles, Codex/Pi/Oh My Pi registration, `plugin.json`). Researching current MCP Apps / UI card support across desktop hosts in an AFK `research` ticket first will tell us the exact wire protocol and host matrix before committing to UI architecture, while guaranteeing every user gets a working experience even on non-UI hosts.
- **Consequences**: Adds one focused AFK `research` ticket on MCP Apps / UI cards / elicitation support in Go SDK v1.9.1 and target desktop hosts (Claude Desktop, ChatGPT Desktop / Codex, VS Code, Cursor, etc.), followed by a `prototype` or `grilling` ticket once real host capabilities are verified. Avoids designing blind against non-existent host APIs.
```

#### Data-Round-ID 1 — Data Reply (`Data` -> `agent://ChartingWorker`)

```markdown
Data-Round-ID: 1
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Use `product-production`: this is a shippable onboarding feature for external users. Require real Given/When/Then acceptance criteria on implementation tickets and use the repo’s release and compatibility gates. Keep the runtime local; this does not introduce cloud, multi-tenant, or hosted-service scope.
- **Rationale**: Baseline §3 keys posture to the audience and delivery commitment, not the MCP transport. The prompt and existing release channels establish an external audience.
- **Confidence**: high
- **Reopens if**: The user explicitly recasts the effort as a throwaway discovery spike or a private workflow.
- **Review Flag**: none

### Q2
- **Selection**: A
- **Answer**: Map an implementation-ready spec and ticket plan for one guided workflow, delivered through the existing bundled skill and local MCP surfaces, with a verified interactive desktop path and a usable fallback. Preview proposed Target Values and the destination before an explicit User Preferences save; no card or skill may bypass existing consent or Folder Grants.
- **Rationale**: A native desktop experience in the existing product even over a separate app or a text-only design. ADR 0007 already supplies the distribution, MCP authority, and tool-only fallback boundaries; Q5 determines the actual desktop mechanism.
- **Confidence**: high
- **Reopens if**: A real-host check shows that no candidate desktop mechanism can complete the flow within those boundaries.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Treat examples and ratings as calibration evidence, not persisted `bad`/`good`/`better` bands. Require a way to use the calibration for different Reading Load Postures, including a live override; explicitly decide whether named User Preferences sets earn their keep. Do not commit to a schema change: preserve one effective, optional, diagnostic Target Value per metric leaf, the Project Config cascade, and zero built-in targets. Leave a leaf unset in the proposal when the evidence cannot support a change.
- **Rationale**: ADR 0005 and `CONTEXT.md` distinguish measured values, personal targets, and a live posture. A user who wants lighter prose today must not silently replace their usual preferences or have their preference presented as a universal quality judgment.
- **Confidence**: high
- **Reopens if**: A concrete return visit shows that users need to reapply a calibrated posture and live overrides do not do it; review the smallest persistence change and its compatibility before accepting a public schema contract.
- **Review Flag**: none

### Q4
- **Selection**: A
- **Answer**: Start with a short first win that shows what to do with the output, then let the user choose either their own Documents or a compact curated set. Both paths share one proposal and save flow. Respect Folder Grants for local source Documents and show missing model-dependent metrics as unavailable, never as zero.
- **Rationale**: One guided flow answers the post-install question without making readers bring examples or learn thirteen metrics first. Shared measurement and explicit degradation preserve the existing repo contracts.
- **Confidence**: high
- **Reopens if**: User testing shows that the orientation delays the first useful result; shorten or merge the demo, rather than dropping either calibration path.
- **Review Flag**: none

### Q5
- **Selection**: A
- **Answer**: Research standards-based MCP Apps and form elicitation on the actual desktop surfaces first. Prioritize desktop surfaces the repo already distributes to, then use broader candidates to test portability; support claims require real-host evidence. Require at least one verified interactive desktop flow, preferring a card where supported, then native ask and structured conversation where richer interaction is unavailable. Keep the same ratings, preview, and explicit save across surfaces.
- **Rationale**: Verified desktop interaction even over a speculative host matrix. Q2 sets the product outcome; this round does not pick a wire contract or promise every named host.
- **Confidence**: medium
- **Reopens if**: No tested desktop host completes rating and explicit save interactively, or the preferred mechanism requires weakening the local consent or grant boundary.
- **Review Flag**: medium [ASSUMPTION]: Desktop support for the chosen interaction is not yet established. Record host, version, platform, and observed behavior before committing to compatibility claims.
```

#### Data-Round-ID 2 — Worker Request (`ChartingWorker` -> `agent://Data`)

```markdown
Data-Round-ID: 2
Caller-ID: ChartingWorker
Phase: Charting
Checkpoint: Remaining Scope Boundaries, Initial Decision Ticket DAG, Fog, Out-of-Scope, Glossary Delta, and Chart Approval
Context: Building on Round 1 (`Delivery-Posture: product-production`):
- Destination: An implementation-ready specification and executable ticket plan for one guided post-install onboarding and preference-calibration workflow delivered through the existing bundled skill and local MCP surfaces, with a verified interactive desktop path (preferring an MCP UI card where supported, degrading to native ask and structured conversation elsewhere) and a shared preview-before-save flow into User Preferences that respects existing consent and Folder Grants.
- Domain invariants confirmed: Examples and ratings are Calibration Evidence (not persisted `bad`/`good`/`better` bands); preserve one effective, optional, diagnostic Target Value per metric leaf, zero built-in targets, Project Config cascade, and unset leaves when evidence is insufficient; explicitly decide whether named User Preferences sets for different Reading Load Postures earn their keep; show unavailable model-dependent metrics as unavailable (never zero); require real-host evidence before claiming desktop UI compatibility.

Two small scope boundaries remain before locking the chart (Q1–Q2), followed by full review and approval of the proposed Map (Q3–Q5).

### Q1
- **Question**: How should the **CLI** relate to this onboarding and preference-calibration workflow?
- **Options**: A. **MCP + bundled skill surfaces only for interactive calibration; keep CLI strictly non-interactive and agent-safe** (per `docs/plans/metric-preferences.md`), allowing CLI users to use the bundled skill through their agent or inspect/edit resulting TOML via existing `preferences` commands (shared pure-Go calibration logic may still live in `internal/` for reuse/testability); B. **Also build an interactive terminal wizard (`sesame-street-reader preferences calibrate` TUI)** in the Go CLI alongside MCP/skills; C. **Add a non-interactive batch CLI command (`preferences calibrate --hard ... --good ...`)** in v1 alongside MCP/skills.
- **Recommendation**: **A**. Existing spec explicitly keeps `preferences` CLI commands non-interactive so agents never hang, and the prompt's focus is desktop chat/MCP onboarding ("the more UI we can be on those desktop apps is ABSOLUTELY a MUST"). Keeping core calibration math in `internal/` preserves easy future CLI exposure without bloating v1 scope.
- **Consequences**: Keeps v1 tightly focused on desktop MCP + skill users while maintaining shared Go library architecture and existing CLI compatibility. Adding a non-interactive CLI wrapper later is cheap and non-breaking.

### Q2
- **Question**: Should v1 calibration write **only to `User Preferences`**, or also allow writing folder-level `Project Config` during the same flow?
- **Options**: A. **Target `User Preferences` as the default and primary destination in v1; allow explicit opt-in to one writable `Project Config` folder only if the user asks and a writable Folder Grant permits it** (reusing existing `update_target_values` scope rules, always previewing scope + file path before saving); B. **Strictly `User Preferences` only in v1** (defer `Project Config` calibration to Out of Scope / follow-up); C. **Require choosing between `User Preferences` and `Project Config` on every run**.
- **Recommendation**: **B** (or A if you prefer zero artificial restriction since `update_target_values` already supports both scopes safely). Actually, **B (`User Preferences` only for the guided onboarding calibration flow in v1)** keeps the first-user onboarding experience radically simpler—zero extra scope-picker friction—while `update_target_values` remains available for explicit `Project Config` edits outside onboarding.
- **Consequences**: B eliminates a confusing choice for first-time users who just installed the tool ("personal settings" is what the prompt asks for: "curate their output values for their user settings"), and avoids Folder Grant write-permission errors during onboarding since User Preferences are always writable even with read-only Project Grants. Reversible in a later iteration.

### Q3
- **Question**: Do you approve this **6-ticket initial Decision Ticket DAG** (leaving 6 slots under the 12-ticket cap for fog graduation)?
  1. `tmp-mcp-ui-research` (`research`, AFK, no blockers) — *Research MCP Apps, UI cards, and elicitation across desktop hosts*: Investigate `go-sdk v1.9.1` (MCP `2026-07-28`) and actual desktop hosts (prioritizing Codex / ChatGPT Desktop, Claude Desktop / MCPB hosts, then VS Code, Cursor, Pi, Oh My Pi) for MCP Apps (`ext-apps` / interactive UI cards), form elicitation, `plugin.json` UI surfaces, and exact fallback behavior, recording host/version/platform evidence.
  2. `tmp-corpus-audit` (`task-afk-local`, AFK, no blockers) — *Audit existing example documents and Go-only vs full metric coverage*: Read-only measurement and inventory of existing repo examples (`docs/legacy_examples/`, `docs/example_bad/`, `skills/cognitive-load-writer/references/examples.md`), 15 Target Value leaves across pure-Go (8) / spaCy (+4) / GLiNER (+3), response-size fit (`20,480` / `65,536` bytes), and metric coverage gaps.
  3. `tmp-calibration-model` (`grilling`, HITL, blocked by `tmp-corpus-audit`) — *Decide calibration evidence model, target derivation math, and reading-posture persistence*: Settle rating semantics ("hard to read", "I like reading this", "too easy"), deterministic math per leaf, minimum evidence / unset-leaf rules, partial-metric (Go-only) degradation, incremental re-calibration merge with existing `User Preferences`, and whether named User Preferences sets for different Reading Load Postures earn their keep (plus TOML compatibility / ADR impact if so).
  4. `tmp-curated-corpus-design` (`grilling`, HITL, blocked by `tmp-corpus-audit`, `tmp-calibration-model`) — *Design the compact curated sample corpus and cognitive-load coverage*: Settle size, genres, cognitive-load axis isolation (including Go-only usefulness vs full 13-metric richness), first-win onboarding excerpt, embedding/storage location, and zero-built-in-defaults neutrality.
  5. `tmp-onboarding-ux-and-mcp-contract` (`grilling`, HITL, blocked by `tmp-mcp-ui-research`, `tmp-calibration-model`) — *Decide onboarding entry point, MCP tool/UI contract, and host fallback workflow*: Settle skill packaging (dedicated onboarding/calibration skill vs extending `setup` & `cognitive-load-writer`, `plugin.json`, MCP Skills extension & `read_workflow`), MCP tool/resource/card contract, response-size budgeting, Folder Grant & Sidecar consent rules, preview-before-save flow, and UI-card → native-ask → conversational parity.
  6. `tmp-desktop-ui-prototype` (`prototype`, HITL, blocked by `tmp-mcp-ui-research`, `tmp-onboarding-ux-and-mcp-contract`) — *Prototype the interactive desktop calibration card and preview-before-save flow*: Build a cheap, runnable sandboxed prototype of the calibration card + rating iteration + explicit preview-before-save UI (and document host-verification checklist) to validate interaction clarity and low cognitive load before locking the spec.
- **Options**: A. **Approve all 6 initial tickets and their blocking DAG as proposed**; B. **Modify the ticket list or dependencies** (specify additions, merges, removals, or edge changes).
- **Recommendation**: **A**. Two independent AFK tickets (`tmp-mcp-ui-research`, `tmp-corpus-audit`) run immediately in parallel wave 1, feeding three focused HITL design tickets and one targeted UI prototype while keeping ample headroom under the 12-ticket cap.
- **Consequences**: Establishes real technical and corpus facts before any HITL design choices are locked, ensures desktop UI claims are grounded before prototyping, and keeps every ticket sized to one focused session.

### Q4
- **Question**: Do you approve the proposed **`Not yet specified` (Fog of War)** and **`Out of scope`** boundaries?
  - **Not yet specified (in-scope fog awaiting frontier answers)**:
    1. *Real-host desktop verification matrix & manual prereq checks* — exact host/version/platform test steps for verified interactive desktop support once `tmp-mcp-ui-research` and `tmp-onboarding-ux-and-mcp-contract` select the wire contract.
    2. *Calibration telemetry and privacy contract* — exact OTel span/metric names and redaction rules (zero document prose, ratings, or paths exported) once the MCP tool/resource surface is defined.
    3. *Re-calibration nudges during everyday writing* — whether/when `cognitive-load-writer` suggests re-calibrating after repeated overrides or target clashes, once posture persistence is settled.
    4. *Documentation, plugin metadata, drift tests, and release-check wiring* — exact updates to `README.md`, `SETUP.md`, `docs/usage.md`, `plugin.json`, `skills/drift_test.go`, and MCPB checks once skill packaging and MCP tools settle.
  - **Out of scope (ruled beyond Destination)**:
    1. Cloud services, hosted calibration backends, user accounts, or remote telemetry of document text/ratings.
    2. Built-in universal default Target Values, persisted `'bad'/'good'/'better'` scoring bands in TOML, or pass/fail CI gating (`ADR 0005` neutrality stays intact).
    3. Standalone external web/desktop GUI apps outside MCP hosts and bundled skills.
    4. Calibration of Simple Readability Metrics (`analyze`).
    5. Interactive CLI TUI wizard (assuming Q1=A) and silent/automatic preference writes or bypassing Folder Grants / Sidecar install consent.
    6. Automatic authoring or mutation of Vocabulary Sets during calibration.
    7. Guided `Project Config` calibration in v1 onboarding (assuming Q2=B; `update_target_values` remains available for explicit project edits).
- **Options**: A. **Approve both lists as proposed** (adjusting Out of Scope items 5/7 automatically to match your Q1/Q2 answers); B. **Move or add items** between Fog, Initial Tickets, and Out of Scope.
- **Recommendation**: **A**. Clearly separates genuine downstream unknowns (Fog) from deliberate scope walls (Out of Scope), keeping the route to Destination sharp.
- **Consequences**: Prevents scope creep into cloud/TUI/Vocabulary/CI-gating while keeping real-host verification, telemetry, and docs cleanly tracked in Fog so they aren't forgotten.

### Q5
- **Question**: Do you approve the initial staged **`glossary_delta`** (not yet written to `CONTEXT.md`) AND grant final **Charting approval (`Status: approved`)** for this complete Map (Destination, `Delivery-Posture: product-production`, Settled Decisions, Initial Tickets, Fog, Out of Scope, and Glossary Delta)?
  - Staged `glossary_delta` candidates:
    - **Calibration Session**: A bounded, interactive onboarding or tuning flow in which a user supplies Documents or rates Curated Samples, reviews proposed Target Values derived from that evidence, and explicitly chooses whether to save them to User Preferences.
    - **Calibration Evidence**: Measured Cognitive Load Metrics paired with a user's subjective reading-fit rating (such as hard to read, comfortable/preferred, or too simple) for a Document or Curated Sample. Calibration Evidence informs proposed Target Values and is not persisted as universal quality bands.
    - **Curated Sample**: A compact, bundled Markdown excerpt crafted to highlight specific Cognitive Load Reading and Writing Metrics so a user can calibrate Target Values without supplying their own Documents.
  - `no_fog`: `false` (real open research, design, and prototype tickets + fog remain).
- **Options**: A. **Approve the staged glossary delta and the complete Chart (`Status: approved`)**; B. **Request revisions to the glossary delta or chart before approval (`Status: continue`)**.
- **Recommendation**: **A** (assuming Q1–Q4 settle cleanly without structural changes; choose B if you want another pass to inspect any modified ticket or boundary).
- **Consequences**: Approving completes Step 2 (Charting) cleanly in 2 rounds so Main can publish `map.md`, create the 6 initial tickets, and launch the parallel AFK wave (`tmp-mcp-ui-research` + `tmp-corpus-audit`).
```

#### Data-Round-ID 2 — Data Reply (`Data` -> `agent://ChartingWorker`)

```markdown
Data-Round-ID: 2
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: A
- **Answer**: Keep interactive calibration in MCP and the bundled skill. Keep the existing CLI non-interactive and add neither a TUI nor a batch calibration command to this map. Existing CLI inspection and editing stay available.
- **Rationale**: The metric-preferences spec makes the CLI agent-safe. One onboarding flow even over a second interaction surface the user did not request.
- **Confidence**: high
- **Reopens if**: A documented onboarding journey needs calibration without an MCP host or a skill-capable agent.
- **Review Flag**: none

### Q2
- **Selection**: B
- **Answer**: Guided calibration writes only to User Preferences after preview and explicit approval. Identify the destination and distinguish a proposed personal change from any Project Config override that still wins. Existing explicit project edits stay unchanged, and Folder Grants still apply to source Document reads. Report a failed save as a failure.
- **Rationale**: The prompt asks for personal settings. ADR 0005 already specifies how project targets override them; onboarding should explain that precedence rather than add a scope picker or change it.
- **Confidence**: high
- **Reopens if**: The user asks to calibrate a shared project rather than their own reading experience.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Approve all six tickets and their dependencies as proposed. Run host research and the corpus audit in parallel. The prototype must record an observed real-host rating and preview-before-save flow, not just produce a checklist; keep the desktop contract provisional until that evidence exists.
- **Rationale**: The DAG puts evidence ahead of design and keeps host validation ahead of a public contract. Research can report an unverified host without blocking the local audit or claiming compatibility.
- **Confidence**: high
- **Reopens if**: Research finds no usable desktop route, or a required real-host check cannot be performed without operator action. For the latter, flag the exact run-blocking action as high [MANUAL-PREREQ] and continue the independent work.
- **Review Flag**: none

### Q4
- **Selection**: B
- **Answer**: Keep host verification, privacy/telemetry details, and docs/release/drift wiring in Fog. Move proactive recalibration nudges and tracking repeated overrides to Out of Scope; users may return to the same flow deliberately. Add batch calibration CLI to Out of Scope and retain the guided Project Config exclusion from Q2. Calibration telemetry MUST NOT export Document prose, ratings, or paths.
- **Rationale**: A repeatable flow answers the stated need; proactive nudges add unrequested behavior and do not belong on the path to this destination. Privacy is a fixed boundary, not a choice left to Fog.
- **Confidence**: high
- **Reopens if**: User evidence shows that deliberate re-entry does not meet an actual recalibration need.
- **Review Flag**: none

### Q5
- **Selection**: A
- **Answer**: Approve the complete Chart with the scope edits above; keep `no_fog: false`. Approve the glossary delta for staging: a Calibration Session accepts either input route and offers an explicit save; Calibration Evidence pairs available measurements with the reader’s stated fit for the current Reading Load Posture; a Curated Sample highlights relevant load characteristics without prescribing a Target Value.
- **Rationale**: These terms add to `CONTEXT.md` without redefining Document, Reading Load Posture, or Target Value. The remaining uncertainty is represented by named tickets and Fog, not hidden in the approved destination.
- **Confidence**: high
- **Reopens if**: Frontier evidence invalidates the verified desktop requirement or reveals a need to revise ADR 0005 rather than preserve it.
- **Review Flag**: none
```

<!-- BOUNDARY-END: charting -->

<!-- BOUNDARY: ticket-02 (AFK, no Data Q&A) -->
- **[AFK COMPLETE]** Ticket `02` (`task-afk-local`): Audit report written to `research/02-corpus-and-metric-coverage-audit.md`; zero tracked mutations.

<!-- BOUNDARY: ticket-01 (AFK, no Data Q&A) -->
- **[AFK COMPLETE]** Ticket `01` (`research`): Research report written to `research/01-mcp-apps-ui-cards-and-elicitation.md`; zero tracked mutations.

<!-- BOUNDARY-START: ticket-03 -->
### Boundary `ticket-03` — Ticket03Worker (Data-Round-IDs 6..8, Data generation 1)

#### Data-Round-ID 6 — Worker Request (`Ticket03Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 6
Caller-ID: Ticket03Worker
Phase: DecisionTicket
Checkpoint: Ticket 03 Round 1 — Rating granularity, minimum evidence rules, Reading Load Posture persistence, and incremental merge semantics
Context: Resolving HITL grilling Decision Ticket 03 (Calibration Evidence domain model, deterministic Target Value derivation math across all 15 leaves, and Reading Load Posture persistence). Prior grounded facts:
- Ticket 02 verified 15 canonical Target Value leaves across 3 availability tiers: 8 Pure-Go (`mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length` [int64], `paragraph_length.mean`, `paragraph_length.max` [int64], `mtld` [asymmetric, requires >=100 eligible Words], `nominalization_density` [0..100], `prose_comparison`), +4 `spacy` (`mean_t_unit_length`, `clauses_per_t_unit`, `requirement_action_density`, `list_as_prose` [0..100]), +3 `spacy+gliner` (`entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate` [0..1], `diagrammable_prose`).
- Ticket 02 also showed real full user Documents confound dimensions (e.g., `example_bad.md` has MSL=44.47 and FKG=26.25 but very low `nominalization_density=2.25%`) and `cogload` emits `0` on `TUnits == 0` fragment inputs.
- Ticket 01 verified Codex form elicitation drops multi-select array fields (`openai/codex#64806`), favoring flat single-value enum fields for cross-host portability.
- `internal/preferences/parse.go:57-60` strictly rejects any top-level TOML key other than `"targets"` (`unknown key %q`), causing older CLI/MCP binaries to warn and drop all targets under ADR 0005.
- `internal/preferences/edit.go` (`NewEdit` + `PlanUser`) already supports atomic leaf-level `set` and `unset` preserving untouched leaves.
- Standing invariants: `product-production`, zero built-in targets, diagnostic exit 0, unavailable metrics reported as `unavailable` (never 0), guided calibration writes only to `User Preferences` after preview and explicit approval.
Round 1 settles the foundational domain & persistence architecture; Round 2 will lock the exact closed-form per-leaf math, `mtld` asymmetry, contradiction/outlier rules, and worked numeric examples.

### Q1
- **Question**: What rating scale and granularity should a `Calibration Session` collect for each evaluated `Document` or `Curated Sample`?
- **Options**: A. Whole-sample 3-point rating (`hard_to_read`, `like_reading`, `too_easy`) plus `skip`, one single-choice enum per sample with no required per-metric breakdown (Curated Samples isolate dimensions; multi-Document confounding is handled by deterministic per-leaf inversion filtering); B. Whole-sample 3-point rating plus optional multi-select focus-area tags (e.g. "long sentences", "walls of text", "term scatter", "buried tables/flows") that restrict which leaves a `hard_to_read` rating applies to; C. Required per-cognitive-load-area rating on every sample.
- **Recommendation**: Option A. It matches the prompt's plain-language reader judgments ("hard to read", "I like reading this", "too easy to read"), avoids forcing novices to self-diagnose linguistic metrics during onboarding, stays 100% portable across MCP App cards, MCP form elicitation (avoiding Codex's multi-select array bug `openai/codex#64806`), native ask, and structured chat, and lets deterministic per-leaf inversion filtering handle confounded user Documents.
- **Consequences**: Simple, fast UX and identical wire schema across all four interaction tiers; requires Round 2's derivation math to filter out non-driver leaves on confounded `hard_to_read` / `too_easy` Documents. Reversible later by adding optional tags without breaking whole-sample evidence.

### Q2
- **Question**: After excluding unusable leaf measurements (`unavailable`, `too_short`, `too short`, `undefined`, `n/a`, and degenerate zero-structure outputs where `Sentences == 0`, `Blocks == 0`, or `TUnits == 0` for T-Unit leaves), what is the minimum `Calibration Evidence` required to propose a `Target Value` for a leaf rather than leaving that leaf unset?
- **Options**: A. Anchor-or-Bracket rule: propose a leaf only when it has (i) at least 1 usable `like_reading` measurement OR (ii) a valid non-inverted bracket (`>= 1` usable `too_easy` AND `>= 1` usable `hard_to_read` with `median(hard_to_read) > median(too_easy)`). One-sided evidence (`hard_to_read`-only or `too_easy`-only with no `like_reading` anchor) leaves the leaf unset (`insufficient_evidence`) rather than inventing an offset; single-anchor proposals are flagged as `single_anchor` in preview; B. Strict `>= 2` usable observations per leaf (at least two `like_reading`, or `like_reading` + a bounding sample, or a valid bracket), leaving 1-sample `like_reading` leaves unset; C. Allow `hard_to_read`-only proposals via a fixed conservative step-down (e.g. `0.85 * min(hard_to_read)`) labeled low-confidence.
- **Recommendation**: Option A. It strictly preserves the zero-built-in-defaults invariant (never inventing magic step sizes from a one-sided bound) while still supporting the natural user flow of calibrating from 1–2 favorite `like_reading` Documents (marking 1-sample proposals transparently as `single_anchor` in preview).
- **Consequences**: Leaves with only `hard_to_read` or `too_easy` evidence stay honestly unset with a clear prompt ("rate one Document you like reading, or a lighter/heavier contrast, to anchor this leaf"). Low risk and easy to tune before release.

### Q3
- **Question**: How should calibrated "normal day vs not normal day" `Reading Load Posture` persistence work across `User Preferences`, TOML compatibility, `Project Config` cascade, and `ADR 0005`?
- **Options**: A. Live session override only — keep `User Preferences` as one canonical `[targets]` TOML file (`cogload-preferences.toml`) representing the user's baseline ("normal day") posture, and handle "not normal day" via the existing live `Reading Load Posture` override in conversation (`CONTEXT.md` + `targets-and-preferences.md:9-13`), keeping `ADR 0005` unchanged; B. Named personal posture sets stored in separate sibling TOML files (`<config dir>/sesame-street-reader/postures/<name>.toml`, leaving `cogload-preferences.toml` strictly backward-compatible) selected via a new explicit `--posture <name>` CLI flag / MCP parameter that substitutes only the `User Preferences` base layer beneath `Project Config`, documented via an `ADR 0005` addendum; C. Named posture tables (`[postures.<name>.targets]`) inside `cogload-preferences.toml`, requiring a breaking `ADR 0005` revision because `internal/preferences/parse.go:57-60` rejects any top-level key besides `"targets"`.
- **Recommendation**: Option A. `CONTEXT.md` and `targets-and-preferences.md` already define `Reading Load Posture` as a live request that immediately overrides configured targets with a one-line override note. Option A keeps zero TOML schema churn, zero `Project Config` cascade ambiguity, zero new CLI/MCP flags, and leaves Option B (sibling `postures/<name>.toml` files) cleanly available as a non-breaking future addition if real users request persisted posture switching.
- **Consequences**: Narrow, clean v1 scope with 100% backward compatibility with all existing CLI/MCP versions and `ADR 0005`. Users who want a lighter/denser day simply say so in chat (live override) rather than switching named saved files; reversible later via sibling files without breaking `cogload-preferences.toml`.

### Q4
- **Question**: What incremental re-calibration merge semantics should govern previewing and saving calibrated `Target Values` into an existing `User Preferences` file?
- **Options**: A. Additive leaf-level merge with explicit per-leaf disposition: automatically preserve all untouched existing `User Preferences` leaves (including leaves that are `unavailable` or `insufficient_evidence` in this session); show per-leaf `(existing_user_value, proposed_value, delta, evidence_status, winning_project_override_if_any)` in preview; allow per-leaf **accept proposed**, **keep existing**, or **explicitly unset** before atomic save via `update_target_values(scope="user")`; B. Replace-all on save (overwrite `User Preferences` with only leaves proposed in the current session, dropping previously calibrated leaves); C. Additive `set`-only merge (preserve untouched leaves and allow accept/keep, but disallow explicit `unset` inside calibration preview).
- **Recommendation**: Option A. It matches `internal/preferences/edit.go` (`NewEdit(set, unset)` + `PlanUser`), cleanly supports progressive calibration (e.g., calibrating 8 Pure-Go leaves first and adding +7 Sidecar leaves later without re-doing Pure-Go), prevents silent data loss, and surfaces winning `Project Config` overrides clearly alongside personal `User Preferences` changes.
- **Consequences**: Preview payload carries per-leaf before/after/project-override metadata (compact, 15 leaves max, well under the 20 KiB MCP text limit); safe, atomic, and directly reuses existing `preferences.Pending` commit mechanics.
```

#### Data-Round-ID 6 — Data Reply (`Data` -> `agent://Ticket03Worker`)

```markdown
Data-Round-ID: 6
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Collect one whole-sample choice: `hard_to_read`, `like_reading`, `too_easy`, or `skip`. Interpret it for the reader’s current Reading Load Posture; a skip contributes no evidence. Curated Samples supply evidence for their intended leaves, and a whole-Document rating must not be presented as diagnosing which metric caused the reader’s reaction.
- **Rationale**: Plain judgments even over asking readers to diagnose their own metrics. A scalar choice also avoids the observed Codex array limitation. Inversion filtering can reject contradictory evidence; it cannot identify causes.
- **Confidence**: high
- **Reopens if**: Representative Documents show that the coarse rating repeatedly yields misleading proposals even with the Round 2 evidence filters.
- **Review Flag**: none

### Q2
- **Selection**: A
- **Answer**: Use Anchor-or-Bracket as a minimum eligibility rule, not a promise that a leaf will produce a proposal. A usable preferred sample can anchor a provisional suggestion; label lone anchors `single_anchor`. Without a preferred anchor, require a valid bracket only for a leaf where the directional comparison is justified; one-sided, inverted, unsupported, or unusable evidence does not create a Target Value. Settle MTLD’s asymmetric handling and contradiction rules in Round 2, and distinguish a genuine measured zero from a missing denominator or structure.
- **Rationale**: A reviewable suggestion from the reader’s own preferred sample even over arbitrary offsets or obligatory extra examples. ADR 0005 keeps the result diagnostic; neither an anchor nor a bracket proves quality.
- **Confidence**: high
- **Reopens if**: Worked examples reveal that the minimum rule routinely proposes values for unmeasurable or unrelated leaves, or that no meaningful anchor/bracket distinction remains.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Keep one saved User Preferences baseline and use the existing live Reading Load Posture override. Let the reader calibrate or use proposed values for a different posture in the current session without saving; clearly distinguish them from configured Target Values and keep configured sources visible. No named files, selector flags, or TOML changes.
- **Rationale**: A lighter-day session must not replace the baseline by default. ADR 0005 and the writer’s precedence rules already separate saved targets from live intent; the strict parser makes in-file expansion incompatible with older readers.
- **Confidence**: high
- **Reopens if**: A real return visit shows that users need to recall a previously calibrated alternate posture and re-stating or recalibrating it is a material barrier.
- **Review Flag**: none

### Q4
- **Selection**: C
- **Answer**: Apply only accepted, proposed leaf sets in one atomic User Preferences edit. Preserve every untouched leaf, including unavailable and insufficient-evidence leaves; allow keeping any existing value, show the personal before/proposed values and any known winning Project Config override, and confirm the exact changes and path before saving. Do not add an unset action to calibration; the existing explicit unset workflow stays available.
- **Rationale**: Incremental calibration even over replacement or adding a preference-management control to onboarding. The existing editor supports a set-only patch without a new storage path; absence of evidence is not consent to remove a value.
- **Confidence**: high
- **Reopens if**: A concrete recalibration journey requires withdrawing an existing value, and the explicit preference-edit workflow cannot serve it.
- **Review Flag**: none
```

#### Data-Round-ID 7 — Worker Request (`Ticket03Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 7
Caller-ID: Ticket03Worker
Phase: DecisionTicket
Checkpoint: Ticket 03 Round 2 — Curated Sample leaf scoping, exact 15-leaf derivation math, asymmetric MTLD, contradiction/outlier rules, rounding, and preview status taxonomy
Context: Building on Round 1 (Data-Round-ID: 6) decisions:
- Q1=A: Whole-sample enum (`hard_to_read`, `like_reading`, `too_easy`, `skip`), with Curated Samples supplying evidence for their intended leaves and whole-Document ratings never claiming causal metric diagnosis.
- Q2=A: Anchor-or-Bracket minimum eligibility (`single_anchor` for lone preferred anchor; genuine measured `0` distinguished from missing denominators/structures).
- Q3=A: Single `User Preferences` baseline (`cogload-preferences.toml` and ADR 0005 unchanged) + existing live `Reading Load Posture` override (supporting "use for this session only" without saving, keeping configured targets/sources visible).
- Q4=C: Set-only atomic additive merge preserving untouched leaves (no `unset` action inside calibration preview; show existing personal value, proposed value, delta, and any winning `Project Config` override before explicit save).
Round 2 locks the exact deterministic per-leaf math and edge cases. Round 3 will present the consolidated Ticket 03 specification, glossary/graph proposals, and request final approval.

### Q1
- **Question**: How should `Curated Sample` evidence scope to metric leaves versus user-supplied `Document` evidence?
- **Options**: A. Each `Curated Sample` declares an explicit `focus_leaves` list (the leaves it was engineered to isolate, e.g., `["nominalization_density"]` or `["mean_sentence_length", "flesch_kincaid_grade", "max_sentence_length"]`), and contributes evidence ONLY to its declared `focus_leaves` (so incidental zeros/values on unrelated metrics never contaminate or invert other leaves); user-supplied `Document`s have no declared `focus_leaves` and contribute all usable leaves, relying on Q2's per-leaf inversion gate to filter out non-driver leaves; B. Both `Curated Sample`s and user `Document`s contribute all 15 measurable leaves equally (no `focus_leaves` scoping); C. `Curated Sample`s contribute to `focus_leaves` only when rated `hard_to_read`/`too_easy`, and to all 15 leaves when rated `like_reading`.
- **Recommendation**: Option A. It matches Round 1 Q1 ("Curated Samples supply evidence for their intended leaves") and prevents a Curated Sample crafted for `prose_comparison` (which naturally has `diagrammable_prose = 0` and low `nominalization_density`) from creating false contradictions or spurious `0.0` proposals on unrelated leaves. Ticket 04 (Curated Sample Corpus) will explicitly declare `focus_leaves` per sample and verify coverage across all 15 leaves.
- **Consequences**: Clean separation between engineered Curated Samples and confounded real user Documents; Ticket 04 must assign `focus_leaves` to every Curated Sample so all 15 leaves have explicit coverage.

### Q2
- **Question**: For the 14 lower-is-lighter leaves (all leaves except `mtld`), what exact deterministic formula and contradiction/outlier policy should derive a proposed `Target Value` from usable bucket values `L` (`like_reading`), `H` (`hard_to_read`), and `E` (`too_easy`)?
- **Options**: A. **Median Anchor-First + Strict Median Inversion Gate**: aggregate each non-empty bucket with its **median** (`med(S)`, naturally resistant to single outliers).
  - Contradiction gate: if (`|L|>0, |H|>0` and `med(H) <= med(L)`) OR (`|L|>0, |E|>0` and `med(E) >= med(L)`) OR (`|H|>0, |E|>0` and `med(H) <= med(E)`), mark the leaf `contradictory` and propose nothing (leave unset / preserve existing).
  - Otherwise:
    - If `|L| >= 1`: propose `v = med(L)` (exact preferred comfort level; extreme `hard_to_read` outliers never drag the comfortable target upward). Confidence tier: `confirmed` if `|H|+|E| >= 1`, `anchored` if `|L| >= 2` with no bounds, `single_anchor` if `|L| == 1` with no bounds.
    - Else if `|E| >= 1` and `|H| >= 1` (with `med(E) < med(H)`): propose `v = (med(E) + med(H)) / 2` (confidence tier: `bracketed`).
    - Else (one-sided `H`-only or `E`-only, or empty): `insufficient_evidence` (leave unset).
  - *Worked Ticket 02 check*: Rating `good.md` (`like_reading`) + `example_bad.md` (`hard_to_read`) passes directional ordering on 13 of 14 lower-is-lighter leaves (proposing `good.md`'s comfortable values, e.g., `MSL=12.22`, `FKG=13.06`, `MaxS=32`, `DP=0.7`) and catches the one confounded inversion (`nominalization_density`: `good=8.19%` vs `example_bad=2.25%`) as `contradictory` → unset.
- B. **Blended Anchor-and-Bound**: when both `L` and `H` exist, blend `med(L)` partway toward `med(H)` (e.g., `0.75*med(L) + 0.25*med(H)`), with the same contradiction gate.
- C. **Per-sample Drop-Inverted-Only**: instead of rejecting the leaf as `contradictory` when `med(H) <= med(L)`, silently discard inverted `H`/`E` samples and still propose `med(L)`.
- **Recommendation**: Option A. Medians give outlier resistance without magic weights; anchor-first prevents an extreme `hard_to_read` document (`MSL=44.47`) from pulling a reader's comfortable target upward; strict median inversion rejection honestly leaves confounded/conflicting leaves unset rather than silently hiding a contradiction or guessing a blend weight.
- **Consequences**: 100% deterministic, zero magic constants, transparent explanation in preview (`med(L)`, `med(E)`, `med(H)`), and safe against confounded Documents. If two docs share identical `0.0` in both `L` and `H` (e.g., `diagrammable_prose=0.0` in both), `med(H) <= med(L)` rightly treats that leaf as uncontrasted/contradictory and leaves it unset.

### Q3
- **Question**: How should asymmetric `mtld` (where higher = synonym drift / lexical scatter, and `Measured < Target` is informational unless artificially repetitive) be derived from `L`, `H`, and `E`?
- **Options**: A. **Upper-Bounded Preferred Anchor Only**: require `|L| >= 1` usable `mtld` observation (`status == "ok"`, i.e., `>= 100` eligible Words and non-zero factors). Propose `v = med(L)` unless `|H| >= 1` and `med(H) <= med(L)` (in which case mark `contradictory` and leave unset). Treat `too_easy` (`E`) as **non-constraining** for `mtld` (neither forming a standalone `E`/`H` bracket without `L`, nor triggering a contradiction when `med(E) >= med(L)`).
- B. **Symmetric with the other 14 leaves**: apply Option A of Q2 identically to `mtld` (allowing `E`/`H` bracketing without `L` and rejecting `L` if `med(E) >= med(L)`).
- **Recommendation**: Option A. A concise, tight-terminology technical doc rated `like_reading` can legitimately have lower `mtld` (e.g., `58`) than a breezy casual excerpt rated `too_easy` (`mtld = 85` using varied everyday words), so `too_easy` does not monotonically bound `mtld` from below and cannot justify an `E`/`H` bracket without a preferred anchor. Checking `med(H) > med(L)` still guards against synonym-drift inversions.
- **Consequences**: Keeps `mtld`'s asymmetry faithful to `targets-and-preferences.md:58`; requires at least one `>= 100`-eligible-Word `like_reading` Document or `mtld`-focused Curated Sample to propose an `mtld` Target Value.

### Q4
- **Question**: What exact unusable-denominator exclusions, rounding precision, and `schema.go` clamping rules should normalize proposed values before preview and TOML save?
- **Options**: A. **Explicit Denominator Exclusions + Uniform 2-Decimal Float / Nearest-Int64 Normalization**:
  - Exclude any observation where `status != "ok"` (`unavailable`, `too_short`, `too short`, `undefined`, `n/a`) OR structural denominator is zero:
    - `Sentences == 0` → exclude `mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length`, `requirement_action_density`, `list_as_prose`, `prose_comparison`, `diagrammable_prose`
    - `ProseWords == 0` → exclude `flesch_kincaid_grade`
    - `Blocks == 0` → exclude `paragraph_length.mean`, `paragraph_length.max`, `entity_layer_churn.mean_distinct_entities`, `prose_comparison`, `diagrammable_prose`
    - `Words == 0` → exclude `nominalization_density`
    - `TUnits == 0` → exclude `mean_t_unit_length`, `clauses_per_t_unit` (prevents Ticket 02's `part1_intermediate` fragment-zero bug)
    - `transition_status != "ok"` → exclude `entity_layer_churn.transition_rate`
    - Genuine measured `0.0` with non-zero structural denominator (e.g., `nominalization_density = 0.0` with `Words > 0`, `prose_comparison = 0.0` with `Sentences > 0 && Blocks > 0`) IS usable.
  - Rounding & clamping:
    - Integer leaves (`max_sentence_length`, `paragraph_length.max`): `int64(math.Round(v))` (half away from zero), clamped to `[0, +∞)`.
    - All 13 float leaves: round to 2 decimal places (`math.Round(v*100)/100`, matching `cogload` display precision; `-0.0` normalized to `0.0`; `FormatFloatTarget` naturally strips trailing zeros on TOML write, e.g., `14.50` → `14.5`), clamped to `schema.go` `[Min, Max]` (`[0, 100]` for `nominalization_density` & `list_as_prose`, `[0, 1]` for `entity_layer_churn.transition_rate`, `[0, +∞)` for non-negative floats, finite `(-∞, +∞)` for `flesch_kincaid_grade`).
- B. **Per-metric mixed rounding** (whole integers for `mtld`/`MSL`, 1 decimal for `FKG`/`Nom%`/`List%`, 2 decimals for ratios) with the same denominator exclusions.
- **Recommendation**: Option A. Uniform 2-decimal rounding matches `cogload`'s existing precision everywhere, avoids per-leaf rounding exceptions across Go and MCP UI code, and `FormatFloatTarget` already writes clean canonical TOML (`14.5`, `12.0`, `0.45`).
- **Consequences**: Every proposed value is guaranteed valid under `preferences.NewEdit` and `parse.go` before preview is even rendered; zero risk of precision mismatch between preview and saved TOML.

### Q5
- **Question**: Across the 3 availability tiers (8 Pure-Go / 12 `spacy` / 15 `spacy+gliner`), what exact per-leaf preview status taxonomy and session-end disposition choices should the shared preview contract expose?
- **Options**: A. **4-State Leaf Status Taxonomy + Dual Save/Session-Only Disposition**:
  Every canonical leaf in preview carries its `status`:
  1. `proposed` (with `evidence_tier`: `confirmed` | `anchored` | `single_anchor` | `bracketed`, `proposed_value`, `existing_user_value?`, `delta?`, `winning_project_override?` `{value, path}`, and summary counts `{like, hard, easy}`)
  2. `unavailable` (Sidecar/model missing; value omitted/shown as `unavailable`, never `0`; preserves `existing_user_value?`; includes exact model reason)
  3. `insufficient_evidence` (measurable in current tier, but failed minimum eligibility or all samples `too_short`; preserves `existing_user_value?`; short actionable note)
  4. `contradictory` (measurable in current tier, but bucket medians inverted; preserves `existing_user_value?`; shows conflicting bucket medians so user understands why no value was proposed)
  And the user explicitly chooses one of three final dispositions (never silent):
  - **Save selected leaves to `User Preferences`** (atomic set-only edit via `update_target_values(scope="user")`, naming exact destination path and warning where a winning `Project Config` still overrides a leaf in the current workspace),
  - **Use for this session only** (applies selected proposals as a live `Reading Load Posture` override without writing disk, keeping configured targets and sources visible), or
  - **Cancel / discard** (no writes, no override).
- B. **Proposed-only preview** (hide `unavailable`, `insufficient_evidence`, and `contradictory` leaves from preview and show only leaves with proposed numbers).
- **Recommendation**: Option A. Showing all 15 leaves explicitly with honest statuses (`unavailable` never zero, `insufficient_evidence`, `contradictory`) directly satisfies the Charting invariants, explains partial-tier coverage transparently to Pure-Go users without pressuring a Sidecar download, and cleanly unifies the baseline save and "not normal day" live-session override paths.
- **Consequences**: Complete, self-explaining preview payload (~3–5 KB JSON for all 15 leaves, well under MCP's 20 KiB text cap) shared identically across MCP App card, form elicitation, native ask, and structured chat.
```

#### Data-Round-ID 7 — Data Reply (`Data` -> `agent://Ticket03Worker`)

```markdown
Data-Round-ID: 7
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Curated Samples contribute only to their declared canonical `focus_leaves`, regardless of rating. User Documents contribute their usable leaves. Validate corpus coverage across all 15 leaves when models are available, without requiring Sidecar setup for the Go-only path.
- **Rationale**: This implements Round 6 Q1. A sample focused on prose comparisons must not calibrate diagram density from an incidental zero. Usable Document measurements are associations with the rating, not causal diagnoses.
- **Confidence**: high
- **Reopens if**: The corpus audit cannot demonstrate the claimed focus or a usable contrast for an assigned leaf.
- **Review Flag**: none

### Q2
- **Selection**: A
- **Answer**: Use the median of each nonempty usable bucket. Require `E < L < H` for every pair that exists; equal medians are a tie with no directional contrast, and reversed medians are a conflict. Withhold either case and explain which occurred. Otherwise use `med(L)` when present, the midpoint of ordered `E` and `H` when both are present without `L`, and no proposal for one-sided or empty evidence. Keep `single_anchor` for one preferred observation, `anchored` for two or more, and `bracketed` for the midpoint; counts show whether other ratings supported the order. Do not label a proposal `confirmed` or silently discard conflicting observations.
- **Rationale**: Preferred evidence even over blending in harder samples. Medians limit the influence of extremes in larger buckets; they do not validate small samples or establish why a Document felt lighter. This is an eligibility rule, not a quality judgment.
- **Confidence**: high
- **Reopens if**: Worked examples or corpus measurements show that the gate routinely withholds useful values or suggests misleading ones for representative reading journeys.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: For MTLD, require a usable preferred anchor and use `med(L)`, unless a usable hard bucket has `med(H) <= med(L)`. Ignore `E` for ordering and derivation; it cannot create a bracket or veto an anchor. Keep below-target MTLD informational and do not equate high lexical diversity with synonym drift by itself.
- **Rationale**: The writer’s preference rules use MTLD asymmetrically, and the metric reference requires at least 100 eligible Words and a defined value. A varied but breezy excerpt is not a lower bound on acceptable diversity.
- **Confidence**: high
- **Reopens if**: Measured MTLD-focused samples show the hard-side check is systematically uninformative for the intended reading posture.
- **Review Flag**: none

### Q4
- **Selection**: Custom
- **Answer**: Use raw numeric measurements, actual per-leaf availability/status, and actual denominators; do not require a literal `ok` field on plain numeric leaves. Use Sentence counts for sentence leaves, also `ProseWords > 0` for grade level; Block counts for paragraph and mean distinct Entities leaves; Word counts for nominalization, prose comparison, and diagrammable prose densities; T-Unit counts for the two T-Unit leaves; and the metric’s own usable status for MTLD and churn transition rate. Preserve genuine zeros. Compare raw medians, keep float proposals unrounded, and use canonical Target Value formatting for the exact reviewed and saved value. Round nonnegative count leaves to nearest `int64`, ties upward. If the normalized value touches or crosses an applicable strict bound, withhold it with a reason—for example, no integer fits between 10 and 11. Validate against the existing preference schema and report invalid values; do not clamp them into apparently valid evidence.
- **Rationale**: Neither rounding preset matches `FormatFloatTarget` or the writer’s unrounded Target Value contract. A two-decimal display convention is not a storage rule; it can turn a small genuine value into zero. The reference also defines comparison and diagram densities per Word, not per Sentence.
- **Confidence**: high
- **Reopens if**: A verified host cannot preview the exact canonical value, or a worked edge case exposes a mismatch with the real measurement denominator or preference validator.
- **Review Flag**: medium [ASSUMPTION]: Do not assume host rendering preserves numeric precision. Verify that preview, approved value, and TOML round-trip agree for small nonzero floats and integer midpoints.

### Q5
- **Selection**: A
- **Answer**: Keep the four semantic leaf states and three dispositions, using the Q2 evidence labels and distinguishing equality, inversion, and insufficient evidence in the reasons. A missing model on one observation does not override usable evidence from another. Group omitted proposals by reason in the first view while keeping individual details accessible. Offer save and session-only only when at least one proposal is selected; cancel always works and changes nothing. Save the exact approved set-only patch to the displayed path, or apply it only to the live session with configured targets and sources still visible.
- **Rationale**: Explain partial results without making readers scan 15 entries before they can act. Consistent semantics across hosts do not require identical rendering or decide the public MCP schema in this ticket.
- **Confidence**: high
- **Reopens if**: Real host evidence shows a surface cannot expose exact changes, omitted-leaf reasons, or an unambiguous consent action within its response limits.
- **Review Flag**: none
```

#### Data-Round-ID 8 — Worker Request (`Ticket03Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 8
Caller-ID: Ticket03Worker
Phase: DecisionTicket
Checkpoint: Ticket 03 Round 3 (Final Approval) — Consolidated Calibration Evidence model, 15-leaf deterministic derivation math, posture persistence, and graph/glossary proposals
Context: Consolidating verified decisions from Rounds 1–2 (Data-Round-IDs 6–7) and code-verified denominators in `internal/cogload/` (`diagrammable.go:1295`, `prose_comparison.go:307`, `entities.go:583`, `internal/measure/payload.go`, `internal/preferences/schema.go`, `diff.go`, `parse.go`, `edit.go`). Requesting explicit final approval (`Status: approved`) to close Ticket 03 and write its `## Answer` section.

### Consolidated Decision Summary for Approval
1. **Rating Scale & Evidence Scoping**:
   - Whole-sample scalar enum per evaluated item: `hard_to_read`, `like_reading`, `too_easy`, or `skip` (no evidence contributed on `skip`). Ratings reflect the reader's current `Reading Load Posture`; whole-`Document` ratings are associations, never presented as causal metric diagnoses.
   - `Curated Sample`s declare canonical `focus_leaves` and contribute evidence ONLY to those leaves regardless of rating. User-supplied `Document`s contribute all usable leaves. Corpus coverage validates all 15 leaves when models are present, without requiring Sidecar setup for the 8-leaf Pure-Go path.
2. **Code-Verified Leaf Usability & Denominators (Genuine Zeros Preserved)**:
   - Use actual numeric measurements, actual per-leaf status/availability, and non-zero denominators (never requiring a literal `ok` field on plain numeric Go leaves):
     - `Sentences > 0`: `mean_sentence_length`, `max_sentence_length`, `requirement_action_density` (with `status=="ok"`), `list_as_prose` (with `status=="ok"`).
     - `Sentences > 0 && ProseWords > 0` (non-nil): `flesch_kincaid_grade`.
     - `Blocks > 0`: `paragraph_length.mean`, `paragraph_length.max`, `entity_layer_churn.mean_distinct_entities` (with `status=="ok"`).
     - `Words > 0`: `nominalization_density`, `prose_comparison`, `diagrammable_prose` (with `status=="ok"`).
     - `status == "ok" && TUnits > 0`: `mean_t_unit_length`, `clauses_per_t_unit`.
     - Metric-specific status: `mtld` (`status=="ok"`, >=100 eligible Words & defined), `entity_layer_churn.transition_rate` (`status=="ok" && transition_status=="ok"`).
   - Genuine measured `0.0` on a valid denominator is preserved as usable evidence.
3. **Deterministic Derivation Math (14 Lower-Is-Lighter Leaves + Asymmetric `mtld`)**:
   - Compute exact raw medians `med(E)`, `med(L)`, `med(H)` over each non-empty usable bucket (naturally resisting extremes in larger buckets without magic weights or silent sample dropping).
   - **14 lower-is-lighter leaves**: Require strict `E < L < H` across every pair of non-empty buckets. Equal medians = tie (no directional contrast); reversed medians = conflict. Withhold both and explain which occurred. Otherwise:
     - If `|L| >= 1`: propose `v = med(L)` (label `single_anchor` if `|L|==1`, `anchored` if `|L|>=2`; show bucket counts `{like, hard, easy}` without a `confirmed` label).
     - Else if `|E| >= 1 && |H| >= 1` (`med(E) < med(H)`): propose `v = (med(E) + med(H)) / 2` (label `bracketed`).
     - Else: withhold (`insufficient_evidence`).
   - **Asymmetric `mtld`**: Require `|L| >= 1` usable `mtld` anchor (`med(L)`); ignore `E` for ordering and derivation (cannot bracket or veto); withhold as tie/conflict if `|H| >= 1` and `med(H) <= med(L)`. Below-target `mtld` remains informational; high lexical diversity is not equated with synonym drift by itself.
   - **Normalization, Strict-Bound Check & Schema Validation**:
     - Compare raw medians; keep float proposals **unrounded** and render/save via canonical Target Value formatting (`FormatFloatTarget`, normalizing `-0.0` to `0.0`).
     - Round non-negative integer count leaves (`max_sentence_length`, `paragraph_length.max`) to nearest `int64`, ties upward (`floor(v + 0.5)`). If the rounded integer touches or crosses an applicable strict bound (e.g., `E=10, H=11` → midpoint `10.5` rounds to `11 == H`), withhold with an explicit reason.
     - Validate against `internal/preferences/schema.go` bounds and report invalid values; NEVER clamp invalid values into apparently valid evidence.
4. **Partial-Metric Tiers, Preview Taxonomy & Merge Semantics**:
   - 4 semantic leaf states across 8 Pure-Go / 12 `spacy` / 15 `spacy+gliner` tiers: `proposed` (`single_anchor` | `anchored` | `bracketed`), `unavailable` (only when zero usable observations exist and at least one was unavailable — a missing model on one observation never overrides usable evidence from another; never coerced to `0`), `insufficient_evidence`, and `contradictory` (distinguishing tie vs conflict vs integer strict-bound collision in reasons).
   - Group omitted proposals by reason in the first preview view while keeping individual leaf details accessible. Show existing personal `User Preferences` value, proposed value, delta, and any known winning `Project Config` override (`value`, `path`).
   - 3 explicit dispositions: (1) **Save selected leaves to `User Preferences`** (atomic set-only patch via `update_target_values(scope="user")`, preserving every untouched leaf, naming exact path; disabled when 0 proposals selected), (2) **Use for this session only** (live `Reading Load Posture` override without disk write, keeping configured targets/sources visible; disabled when 0 proposals selected), (3) **Cancel** (always works, changes nothing). No `unset` action inside calibration preview (existing explicit unset workflow stays available).
5. **Reading Load Posture Persistence & ADR 0005**:
   - Keep one saved `User Preferences` baseline (`cogload-preferences.toml`) and zero TOML/flag/ADR 0005 changes; "not normal day" uses the live `Reading Load Posture` session-only override.
6. **Proposed Graph & Glossary Mutations**:
   - `new_tickets`: `[]`
   - `graduated_fog`: `[]`
   - `invalidated_tickets`: `[]`
   - `glossary_delta`: `[]` (existing staged `Calibration Session`, `Calibration Evidence`, `Curated Sample` and `CONTEXT.md`'s `Reading Load Posture` already align with zero implementation details)
   - `out_of_scope`:
     - `Named User Preferences posture files, TOML posture tables, and CLI/MCP --posture selector flags in v1 (keep one saved User Preferences baseline and live Reading Load Posture session overrides; ADR 0005 unchanged).`
     - `Unsetting existing User Preferences leaves inside the Calibration Session preview (calibration applies set-only additive patches; existing explicit unset workflows remain available).`
   - **Carried Review Flag**: `medium [ASSUMPTION]: Do not assume host rendering preserves numeric precision. Verify that preview, approved value, and TOML round-trip agree for small nonzero floats and integer midpoints.`

### Q1
- **Question**: Do you approve the consolidated Ticket 03 specification above—including the 15-leaf usability/denominator rules, deterministic median derivation math, unrounded float + ties-upward int64 strict-bound handling, 4-state partial-tier preview, set-only merge, live-only Reading Load Posture persistence (ADR 0005 unchanged), and the proposed graph/glossary mutations (`out_of_scope` additions, empty `new_tickets`/`graduated_fog`/`invalidated_tickets`/`glossary_delta`)—and grant final `Status: approved` to close Ticket 03?
- **Options**: A. Approve consolidated Ticket 03 specification and all listed graph/glossary mutations (`Status: approved`); B. Request specific revisions before approval (`Status: continue`).
- **Recommendation**: Option A. Every requirement in Ticket 03 is settled against codebase truth with zero unresolved ambiguities and full preservation of ADR 0005 and Round 1–2 decisions.
- **Consequences**: Closes HITL Ticket 03 and unblocks downstream Ticket 04 (Curated Sample Corpus) and Ticket 05 (MCP tool & interactive UI contract) with an exact, testable evidence and derivation contract.
```

#### Data-Round-ID 8 — Data Reply (`Data` -> `agent://Ticket03Worker`)

```markdown
Data-Round-ID: 8
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: A
- **Answer**: Approve Ticket 03 and its listed graph and glossary mutations. In the Answer, state that the final strict-bound check applies to every stored type: reject a float midpoint that lands on an endpoint at machine precision just as you would an integer midpoint that rounds onto a bound. Specify integer rounding by its behavior (nearest, ties upward, reject overflow before conversion), not by requiring the literal `floor(v + 0.5)` expression. Keep ADR 0005 unchanged, one saved User Preferences baseline, and an atomic set-only save or a no-write live override.
- **Rationale**: This closes the evidence and derivation decisions without fixing a public MCP wire contract. It preserves exact preview-to-save consent, keeps model absence distinct from a measured zero, and unblocks the corpus and interaction tickets. Carry the precision flag into real Given/When/Then acceptance coverage, including equal and inverted buckets, an unrepresentable midpoint, and a small nonzero value that round-trips.
- **Confidence**: high
- **Reopens if**: Corpus measurements expose a material flaw in the derivation rule, or real host verification cannot establish agreement between the displayed, approved, and saved values.
- **Review Flag**: medium [ASSUMPTION]: Host rendering may not preserve precision; verify that preview, approval, and TOML round-trip agree for small nonzero floats and integer midpoint cases.
```

<!-- BOUNDARY-END: ticket-03 -->

<!-- BOUNDARY-START: ticket-04 -->
### Boundary `ticket-04` — Ticket04Worker (Data-Round-IDs 11..12, Data generation 1)

#### Data-Round-ID 11 — Worker Request (`Ticket04Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 11
Caller-ID: Ticket04Worker
Phase: DecisionTicket
Checkpoint: Ticket 04 Round 1 — Curated Sample corpus topology, tiering, genres/neutrality, first-win demo, and packaging
Context: Resolving HITL Decision Ticket 04 ("Design the compact curated sample corpus and cognitive-load coverage") under Delivery Posture `product-production`.
Prior settled facts:
- Ticket 02 empirically audited all 15 Target Value leaves across 3 model-availability tiers (8 Pure-Go, +4 `spacy`, +3 `spacy+gliner`), measured all 9 repo examples + 7 embedded excerpts, and found 6 concrete gaps: (1) zero standalone docs below FKG 9.45 ("too easy" anchor), (2) `prose_comparison` <= 2.18 everywhere (`examples.md#part3_before` = 0.00), (3) `diagrammable_prose` <= 1.82 on full docs with zero `State Transition` (`ST`) units across the entire repo, (4) `entity_layer_churn.transition_rate` pinned at 0.81–1.00 or `too short` (zero 0.00–0.74 full docs), (5) 5/7 short excerpts `too_short` for `mtld`'s 100-eligible-Word floor and no low-MTLD full doc, (6) no isolated high-nominalization (14–20%+) vs low (< 3%) contrast.
- Ticket 02 also proved MCP `MaxTextBytes = 20,480` is the binding response cap (double-copy JSON in `limits.go`); 5–8 excerpts of ~120–160 Words (~850–1,200 B Markdown each) fit comfortably in a single capped MCP response (~9–15 KB text / ~19–31 KB result).
- Ticket 03 settled that Curated Samples declare canonical `focus_leaves` and contribute Calibration Evidence ONLY to those declared leaves, with strict directional ordering `med(E) < med(L) < med(H)` (equal medians are ties and withhold the proposal), Anchor-or-Bracket eligibility (`|L| >= 1`, or `|E| >= 1 && |H| >= 1` for the 14 lower-is-lighter leaves), and asymmetric `mtld` (requires `|L| >= 1`, ignores `E`). Crucially, if multiple samples declare the same leaf and share an identical `0.0` score (e.g., `E = 0.0` and `L = 0.0`), strict ordering triggers a tie and withholds the proposal—so any multi-sample leaf coverage needs strict monotonic separation across its low/mid/high anchors.

### Q1
- **Question**: How many Curated Samples should the bundled corpus contain, and how should `focus_leaves` be distributed across them to close all 6 Ticket 02 gaps and give genuine directional contrast across all 15 leaves without creating zero-value ties or reading fatigue?
- **Options**:
  A. **8-sample tiered corpus (5 Pure-Go-active + 1 `spacy` + 2 `spacy+gliner`)**:
     - Core load spectrum (3 samples, Pure-Go + `spacy` syntax weight): `S1` Ultra-scannable/plain (`FKG ~6–8`, `MSL ~7–9`, `MaxS < 18`, short paragraphs, simple clauses), `S2` Balanced technical guide (mid-range sentence/paragraph/clause anchor + clean active/low-scatter baseline: `Nom% < 3%`, `MTLD ~50–65`, moderate `transition_rate ~0.25–0.45`), `S3` Dense wall-of-text spec (high `MSL`, `FKG`, `MaxS`, `Para Mean/Max`, `MLTU`, `Cl/TU`).
     - Pure-Go specialized hotspots (2 samples): `S4` Abstract nominalizations & synonym drift (`Nom% ~15–20%`, `MTLD ~140–185`, moderate sentence/paragraph length so phrasing—not wall length—drives reaction), `S5` Prose comparison & pseudo-table hotspot (`PC ~10–16` using explicit `comparisonPhrases` + Repeated Attribute Slots + Spec Tokens, moderate length).
     - `spacy` specialized hotspot (1 sample): `S6` Stacked obligations & inline enumerations (`requirement_action_density ~3.0–4.0`, `list_as_prose ~45–65%`).
     - `spacy+gliner` specialized hotspots (2 samples): `S7` High entity/layer churn (`ELC mean ~5–7`, `transition_rate ~0.85–1.00`), `S8` Non-linear diagrammable flow (`diagrammable_prose ~8–14` exercising all three axes including `State Transitions`, `CF`, and `EI`).
     - Each specialized leaf is declared on its hotspot plus a clean contrasting low/moderate baseline (strictly separated, avoiding duplicate `0.0` ties between `S1` and `S2`).
  B. **7-sample tiered corpus (5 Pure-Go-active + 1 `spacy` + 1 combined `spacy+gliner`)**: Same as A, except `S7` and `S8` merge into one combined entity-churn + diagrammable-prose sample.
  C. **6-sample compact corpus (3 load spectrum + 3 combined hotspots)**: Merges Pure-Go specialized hotspots (`nominalization` + `mtld` + `prose_comparison` in one sample) and merges `entity_layer_churn` + `diagrammable_prose` in one sample.
  D. **10–12 explicit low/high paired samples**: Separate dedicated low and high contrast samples for every metric group, requiring pagination across MCP calls and ~1,500–1,800 words of reading.
- **Recommendation**: Option A (**8-sample tiered corpus**). Pure-Go users only read 5 samples (~650–750 words, ~2–3 min) while calibrating all 8 Pure-Go leaves with zero confounding between abstract wording (`S4`) and pseudo-tables (`S5`); full installs read 8 samples (~1,050–1,200 words, ~4–5 min) with `entity_layer_churn` (`S7`) cleanly separated from `diagrammable_prose` (`S8`) so a reader who dislikes tangled state-transition prose but tolerates multi-component narrative isn't confounded; and all 8 samples still fit comfortably inside a single `MaxTextBytes = 20,480` MCP response (~14–15 KB text).
- **Consequences**: Slightly longer full-install run than 6–7 samples (+1–2 ~130-word excerpts), but avoids confounded specialized hotspots while staying well under the 20 KiB MCP budget and avoiding pagination fatigue. Reversible before release, though corpus IDs/structure anchor downstream BDD tests and Ticket 05/06 UI flows.

### Q2
- **Question**: How should the corpus be ordered and presented across the 3 model-availability tiers (Pure-Go 8 leaves, `spacy`-only 12 leaves, `spacy+gliner` 15 leaves) so Pure-Go users get a crisp experience without feeling broken or pressured into downloading Sidecar models?
- **Options**:
  A. **Tier-filtered progressive queue**: Order samples Pure-Go core spectrum first (`S1`→`S2`→`S3`), then Pure-Go hotspots (`S4`→`S5`), then `spacy` (`S6`), then `spacy+gliner` (`S7`→`S8`). Automatically include a sample in the rating queue ONLY when at least one of its declared `focus_leaves` is available in the active runtime tier. On Pure-Go or `spacy`-only installs, omit unavailable-only samples silently from the rating queue and display one brief factual note naming the unavailable leaves (never coercing them to zero and never forcing or auto-starting Sidecar setup).
  B. **Always show all 8 samples regardless of tier**: Ask Pure-Go users to rate `S6`–`S8` too, even though 100% of their declared `focus_leaves` are `unavailable` and contribute zero Calibration Evidence.
  C. **Require every sample to declare Pure-Go fallback `focus_leaves`**: Keep all 8 samples active on Pure-Go by attaching sentence/paragraph leaves to `S6`–`S8` even though those samples target Sidecar-only dimensions.
- **Recommendation**: Option A (**Tier-filtered progressive queue**). Pure-Go users never waste effort rating a sample that produces zero evidence (eliminating Option B's broken feel), and Sidecar-focused samples never pollute Pure-Go leaves with incidental sentence-length reactions (eliminating Option C's confounding). Full installs seamlessly unlock `S6`–`S8` in the same progressive order.
- **Consequences**: Pure-Go sessions complete in 5 ratings (all 8 Pure-Go leaves calibrated), `spacy`-only in 6 ratings (12 leaves), full installs in 8 ratings (15 leaves). If a user later installs the Sidecar and re-runs calibration, the newly unlocked samples calibrate the remaining 7 leaves cleanly via Ticket 03's set-only merge. Highly reversible.

### Q3
- **Question**: What excerpt sizing, technical genre palette, and reader-facing labeling rules should govern all Curated Samples so they stay readable, technically realistic, measurable on every leaf, and completely free of prescribed numeric targets or value judgments?
- **Options**:
  A. **Domain-general engineering genres + strict measurability & neutral-label contract**:
     - **Genres**: Realistic, domain-general software/platform technical prose (e.g., deployment/rollout checklist, API rate-limiting/caching guide, architecture spec, engineering governance/policy memo, service/storage tier comparison, release/retry obligation spec, multi-service incident narrative, job/order state-machine workflow) — zero repo-internal Microsoft/Teams/Stack Internal jargon.
     - **Sizing & structural invariants**: `~120–160` Words (`<= 1,200` B raw Markdown each), `>= 100` MTLD-eligible Words on every `mtld`-focused sample (and ideally all samples so none surprises users with `too_short`), complete finite Sentences ending in periods (`TUnits > 0`), and multi-sentence Prose Blocks with `>= 2` Entity-bearing Sentences on `entity_layer_churn.transition_rate` samples (`transition_status == "ok"`).
     - **Neutral presentation**: Show neutral, structural titles and brief focus hints (e.g., *"Sample 1: Rollout checklist (short sentences & blocks)"*, *"Sample 5: Storage options (inline prose comparison)"*). Strictly forbid evaluative or prescriptive terms (`good`, `bad`, `better`, `ideal`, `recommended`, `target`, `threshold`, `limit`, `grade level`, `difficulty`) and hide raw numeric scores until after rating (or in preview) so numbers don't anchor/bias the reader's gut judgment.
  B. **Show live numeric metric scores alongside each sample before the user rates it**: Same genres and sizing as A, but display measured values next to the excerpt before rating.
  C. **Reuse trimmed excerpts from `docs/legacy_examples/` and `docs/example_bad/`**: Keep existing repo prose to save authoring effort.
- **Recommendation**: Option A (**Domain-general genres + strict measurability & neutral-label contract, keeping raw numbers off the rating prompt until preview/after rating**). Ticket 02 already proved Option C fails on length, domain specificity, and all 6 coverage gaps. Keeping raw metric scores out of the pre-rating prompt prevents numerical anchoring ("oh FKG is 16 so I should click hard") so the reader rates genuine reading comfort for their current Reading Load Posture, while still surfacing exact measured numbers and derivations in the post-rating preview.
- **Consequences**: Requires authoring 8 crisp, technically credible Markdown excerpts and verifying them against the real `cogload` binary/Sidecar, but guarantees clean signal, zero ADR 0005 neutrality drift, and low reader fatigue. Easily tunable per sample.

### Q4
- **Question**: How should the short first-win onboarding demonstration ("what do I do with it now?") be structured relative to the Curated Sample corpus?
- **Options**:
  A. **Dedicated tiny standalone before/after demo pair (excluded from Calibration Evidence, skippable)**: One compact ~65–85 Word realistic engineering excerpt plus its fact-preserving lighter rewrite, measured **live** against the user's active install tier and Vocabulary Sets. In < 60 seconds it demonstrates the exact loop: *measure prose → spot top available hotspot(s) → inspect concrete rewrite → observe measurable metric deltas* (showing unavailable Sidecar metrics as `unavailable`, never zero). Explicitly framed as *"one example of shifting toward a lighter Reading Load Posture—not a prescribed Target Value"*. Excluded from Calibration Evidence so it never biases or contaminates ratings, and immediately skippable (`Skip to calibration`) for returning users.
  B. **Reuse one Curated Sample as the first-win demo**: Measure and rewrite `S3` or `S5` first, then ask the user to rate the remaining samples.
  C. **Static pre-written walkthrough text with hardcoded example numbers**: Show fixed numbers in Markdown without running live measurement.
- **Recommendation**: Option A (**Dedicated tiny standalone before/after demo pair, measured live, excluded from Calibration Evidence, skippable**). Reusing a Curated Sample (Option B) either removes a needed calibration anchor or primes the user to label it "bad" before rating; hardcoded numbers (Option C) break trust on Pure-Go installs (showing Sidecar scores the user can't run) and drift when formulas or Vocabulary Sets change. Option A gives an instant live "aha!" under 60 seconds on both Pure-Go and full installs while keeping Calibration Evidence 100% uncontaminated.
- **Consequences**: Adds ~1.2 KB of embedded Markdown (two ~75-word snippets) and one lightweight live measurement pair at onboarding start; zero contamination of Path 1 or Path 2 evidence; trivially skippable on repeat calibration.

### Q5
- **Question**: Where should the Curated Samples and first-win demo live in the repo/binary, should samples be measured live at runtime or precomputed, and what CI invariant tests should lock corpus quality?
- **Options**:
  A. **Dedicated embedded Go package (`internal/calibration/corpus`) + live runtime measurement + two-tier CI invariant tests**:
     - **Packaging (`embed.FS`)**: Store the 8 Curated Samples, the standalone first-win demo pair, and a typed manifest (`id`, `title`, `genre`, `tier`, `focus_leaves`) inside a dedicated Go package (e.g., `internal/calibration/corpus` via `//go:embed`, mirroring `internal/vocabulary/builtin.go`) as the single source of truth for the MCP server and tests. Skill references describe the workflow and invoke MCP tools rather than duplicating sample text into `skills/embed.go`.
     - **Live runtime measurement**: Measure Curated Samples and the first-win demo live through `internal/measure` / `cogload` using the user's active Vocabulary Sets and exact local Sidecar state (with optional in-process caching keyed by `(sample_id, active_vocab_fingerprint, sidecar_tier)` so repeated reads in one session stay instant). Never ship hardcoded static scores.
     - **CI invariant tests**:
       1. Fast Pure-Go `go test` (always runs): validates manifest schema, canonical `focus_leaves` against `internal/preferences/schema.go`, neutral-label lint (forbids evaluative/prescriptive words), byte-size & 20 KiB MCP-bundle caps, `>= 100` MTLD-eligible Words on `mtld` samples, and strict directional separation / non-tie contrast across all 8 Pure-Go leaves.
       2. Full-Sidecar CI/BDD test (runs in existing `ubuntu-latest` and `windows-2025` CI where `spacy` + `gliner` are pre-provisioned, skipping cleanly with reason if Sidecar is absent locally): verifies `TUnits > 0` on all samples, `transition_status == "ok"` on `entity_layer_churn.transition_rate` samples, `StateTransitionUnits > 0` (plus `CF > 0`, `EI > 0`) on `S8`, and strict directional separation / non-tie contrast across all 15 leaves.
  B. **Store samples inside `skills/cognitive-load-writer/references/` (`skills/embed.go`) with precomputed JSON scores**: Serve samples as skill Markdown and ship static precomputed measurements.
  C. **Dedicated embedded Go package (`internal/calibration/corpus`) with precomputed static scores**: Avoid runtime Sidecar calls by checking in static measurement snapshots.
- **Recommendation**: Option A (**Dedicated `internal/calibration/corpus` `embed.FS` package + live runtime measurement + two-tier CI invariant tests**). Live measurement respects active user/repo Vocabulary Sets (which directly alter `nominalization_density`, `mtld`, `entity_layer_churn`, and `prose_comparison`), matches local Sidecar availability honestly, and stays fast (< 10 ms Pure-Go; ~0.5–1.5 s warm Sidecar for 8 ~130-word excerpts, cached in-process per session). Putting the corpus in `internal/calibration/corpus` follows `internal/vocabulary/builtin.go` cleanly and eliminates dual-copy drift with `skills/`.
- **Consequences**: Full-tier session start spends ~1 s measuring the 8 short excerpts once (cached afterward); CI runs both Pure-Go and full-Sidecar invariant checks automatically on every PR touching code (`.github/workflows/ci.yml` already provisions `spacy` + `gliner` on Ubuntu and Windows). Cleanly separates corpus assets from skill prose.
```

#### Data-Round-ID 11 — Data Reply (`Data` -> `agent://Ticket04Worker`)

```markdown
Data-Round-ID: 11
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Use the eight-sample design: five usable without models, one additional spaCy sample, and two additional spaCy+GLiNER samples. Keep comparison separate from abstract wording, and entity churn separate from diagrammable flow. Make the core contrast as comparable in subject and purpose as practical. Test strictly ordered intended contrasts per focused leaf across all 15 leaves, including a usable preferred-anchor candidate for MTLD; authoring bands and expected order are internal checks, not shipped targets or expected reader ratings.
- **Rationale**: Cleaner contrasts even over saving one or two short reads. The user’s actual ratings may still tie, contradict, or supply too little evidence; Ticket 03 remains authoritative in those cases.
- **Confidence**: high
- **Reopens if**: Measured samples fail their declared contrasts, serialized results exceed the actual transport cap, or usability evidence shows the full queue is too long.
- **Review Flag**: medium [ASSUMPTION]: The proposed coverage and sizing are authoring hypotheses until the real corpus is measured, including the full-model tier.

### Q2
- **Selection**: A
- **Answer**: Present core samples first, then the eligible focused samples in the proposed order. Only queue a sample if at least one focused leaf is available, and let the reader skip any sample. Give one factual note about missing dimensions; never start an installation from the queue. Describe each tier as the leaves it can cover, not the number of Target Values it guarantees.
- **Rationale**: No wasted ratings and no artificial Pure-Go focus labels. A skipped or unavailable sample provides no evidence, and a later recalibration preserves untouched settings under Ticket 03.
- **Confidence**: high
- **Reopens if**: Real model availability cannot be determined without triggering setup or a host cannot present an eligible queue without implying missing metrics are zero.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Use neutral domain-general engineering excerpts, targeting 120–160 Words and at most 1,200 raw bytes per sample. Enforce actual Ticket 03 usability for declared leaves, including at least 100 eligible Words for MTLD, a usable transition denominator for churn rate, and nonzero T-Units for T-Unit leaves. Use neutral titles; keep metric scores, intended contrast roles, and evaluative hints out of the rating prompt. Neutrality governs framing, not a blanket ban on ordinary technical language inside an excerpt, such as an API rate limit.
- **Rationale**: Readers should judge the prose, not a score or the author’s intended answer. Leaf-specific invariants preserve genre realism without requiring every sample to satisfy every metric.
- **Confidence**: high
- **Reopens if**: A focused metric cannot be measured reliably within the size cap, or user observation shows the sample framing biases ratings.
- **Review Flag**: none

### Q4
- **Selection**: A
- **Answer**: Ship a separate, skippable before/after pair excluded from Calibration Evidence. Measure both texts live in the same permitted vocabulary context; show one or two concrete edits with their available measured differences, led by Pure-Go results so the first win never waits for model setup. Frame it as one fact-preserving rewrite toward lighter prose, not a recommended Target Value.
- **Rationale**: Real visible benefit without priming the calibration samples, showing stale numbers, or ranking unrelated metrics on incompatible scales.
- **Confidence**: high
- **Reopens if**: A real host cannot show a live first win promptly without provisioning a model, or the pair fails to preserve the original requirements.
- **Review Flag**: none

### Q5
- **Selection**: A
- **Answer**: Embed one corpus and typed manifest in an internal Go package, using the existing vocabulary embed as precedent. Use the shared measurement path with active, permitted Vocabulary Sets and existing Sidecar consent rules; do not add a result cache or static scores. Require focused Pure-Go checks and real pinned-model coverage on the supported Ubuntu and Windows CI paths: validate manifest focus, usable and strictly ordered measurements in a controlled reference context, all three diagram axes on S8, and the actual serialized MCP payload against its cap. Required model-backed CI must fail when prerequisites are missing; a local skip names its reason.
- **Rationale**: One asset source and live measurement keep skill and MCP behavior consistent. ADR 0007 already permits warm model reuse without retaining results. Controlled fixture ordering should be reproducible in CI but is not a promise about every Vocabulary Set or user rating.
- **Confidence**: high
- **Reopens if**: Focused measurements show a real latency problem, current CI wiring cannot make pinned models available to the required check, or the actual transport envelope exceeds its cap.
- **Review Flag**: none
```

#### Data-Round-ID 12 — Worker Request (`Ticket04Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 12
Caller-ID: Ticket04Worker
Phase: DecisionTicket
Checkpoint: Ticket 04 Round 2 (Final Confirmation) — Exact 8-sample focus_leaves matrix, first-win & CI invariant contracts, and approval
Context: Incorporating all Round 11 decisions and refinements for Ticket 04 (`product-production`):
- 8-sample tiered corpus (`S1`–`S5` Pure-Go-active, `S6` `spacy`, `S7`–`S8` `spacy+gliner`), comparable subject/purpose across core `S1`/`S2`/`S3`, tier-filtered progressive queue with skip support and factual unavailable notice (describing tiers by leaves covered, never guaranteed Target Values), neutral framing/titles with scores hidden until post-rating preview, separate skippable live-measured before/after first-win demo led by Pure-Go results, dedicated `internal/calibration/corpus` `embed.FS` package measured live via the shared pipeline (no result cache, no static scores), and two-tier CI invariants (Pure-Go + required pinned-model Ubuntu/Windows CI failing on missing prerequisites).
- Remaining detail to lock before closing Ticket 04: exact `focus_leaves` assignment for the 5 specialized structural/entity leaves (`prose_comparison`, `list_as_prose`, `entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate`, `diagrammable_prose`) under Ticket 03's strict `med(E) < med(L) < med(H)` tie rule, plus final confirmation of all contracts and graph/glossary proposals.

### Q1
- **Question**: Should we lock the exact 8-sample × 15-leaf `focus_leaves` assignment matrix below—specifically using `S2` (not `S1`) as the clean baseline for the 5 specialized structural/entity leaves (`prose_comparison`, `list_as_prose`, `entity_layer_churn.*`, `diagrammable_prose`) while giving the 10 sentence/paragraph/clause/lexical/action leaves a 3-level monotonic contrast (`S1 < S2 < S3/S4/S6`)?
  Proposed matrix:
  - `S1` (Core compact, Pure-Go + `spacy`): `mean_sentence_length`, `flesch_kincaid_grade` (`< 9.45`), `max_sentence_length`, `paragraph_length.mean`, `paragraph_length.max`, `mean_t_unit_length`, `clauses_per_t_unit`, `nominalization_density`, `mtld` (`>= 100` eligible Words), `requirement_action_density`.
  - `S2` (Core balanced, same core subject/purpose as `S1`/`S3`, clean active prose with single-entity paragraphs): all 15 canonical leaves (mid-level anchor on the 10 3-level leaves; clean low baseline on `prose_comparison`, `list_as_prose`, `entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate` [`transition_status == "ok"`, low `0.00–0.45`], and `diagrammable_prose`).
  - `S3` (Core dense wall-of-text, same core subject/purpose as `S1`/`S2`): the 7 core weight leaves (`mean_sentence_length`, `flesch_kincaid_grade`, `max_sentence_length`, `paragraph_length.mean`, `paragraph_length.max`, `mean_t_unit_length`, `clauses_per_t_unit`).
  - `S4` (Pure-Go hotspot — abstract nominalizations & synonym drift, moderate length): `nominalization_density`, `mtld` (`>= 100` eligible Words).
  - `S5` (Pure-Go hotspot — inline prose comparisons & pseudo-table, moderate length): `prose_comparison`.
  - `S6` (`spacy` hotspot — stacked obligations & inline enumerations): `requirement_action_density`, `list_as_prose`.
  - `S7` (`spacy+gliner` hotspot — multi-service entity/layer churn): `entity_layer_churn.mean_distinct_entities`, `entity_layer_churn.transition_rate` (`transition_status == "ok"`).
  - `S8` (`spacy+gliner` hotspot — non-linear diagrammable flow exercising all 3 axes `CF`, `ST`, `EI`): `diagrammable_prose`.
- **Options**:
  A. **Lock the matrix above (`S2`-anchored 2-level contrast for the 5 structural/entity leaves; 3-level strict monotonic contrast for the 10 core/lexical/action leaves)**: Keeps `S1` and `S2` completely natural (no forced structural clutter in `S2`), prevents `S1 == S2` `0.0`-ties under Ticket 03 when `S1 = too_easy` and `S2 = like_reading`, and avoids inflated `E(0)+H(12) -> 6.0` bracket midpoints. Tradeoff: an ultra-scannable reader who rates `S1 = like_reading` and BOTH `S2` and `S5`–`S8` `hard_to_read` gets clean proposals on 10 leaves while those 5 structural/entity leaves honestly withhold as `insufficient_evidence` (since they gave only `hard_to_read` ratings on those leaves).
  B. **Also attach the 5 structural/entity leaves to `S1` and inject mild synthetic comparisons/lists/compound-flows into `S2`**: Gives 3-level `S1 < S2 < Hotspot` on all 15 leaves, at the cost of turning `S2` into a contrived kitchen-sink excerpt (e.g., forcing a 2-branch compound diagrammable flow inside the balanced core sample just to keep `S2 > S1 = 0.0`).
  C. **Attach the 5 structural/entity leaves to `S1` (omitting `S2`)**: Keeps `S2` clean and gives ultra-scannable readers `L = 0.0` anchors, at the cost of giving balanced readers (`S1 = too_easy`, `S2 = like_reading`, `Hotspot = hard_to_read`) inflated `bracketed` midpoints like `(0 + 12)/2 = 6.0` on `prose_comparison` and `(0 + 10)/2 = 5.0` on `diagrammable_prose`.
- **Recommendation**: Option A (**Lock the `S2`-anchored matrix above**). It preserves natural comparable core prose across `S1`/`S2`/`S3`, guarantees strict non-tie separation across all 15 leaves in CI, avoids inflated `bracketed` midpoints for the common balanced-reader profile, and honors Ticket 03's honest withholding whenever a reader supplies only one-sided `hard_to_read` evidence on a dimension.
- **Consequences**: `S1`–`S5` cover all 8 Pure-Go leaves, `S1`–`S6` cover all 12 `spacy` leaves, and `S1`–`S8` cover all 15 `spacy+gliner` leaves. Reversible during corpus authoring if real measurements reveal a cleaner separation (already tracked under the Round 11 `medium [ASSUMPTION]` flag).

### Q2
- **Question**: Should we lock the exact first-win demonstration and two-tier CI reference-fixture contracts as follows?
  - **First-win demo contract**: One standalone before/after pair (~65–85 Words each, <= 600 B Markdown each) embedded alongside the corpus in `internal/calibration/corpus`, strictly excluded from `Calibration Evidence` and the rating queue, skippable on entry, measured live via the shared measurement pipeline in the same permitted Vocabulary Set context, displaying 1–2 concrete fact-preserving edits with available measured deltas led by Pure-Go leaves (unavailable Sidecar leaves shown as `unavailable`, never zero, never triggering model download), and framed neutrally as one directional rewrite toward lighter prose rather than a Target Value.
  - **CI corpus invariant contract**: Controlled reference context uses clean isolated `XDG_CONFIG_HOME` + built-in `engineering` Vocabulary Set only (no user/project overrides).
    1. Fast Pure-Go `go test` (always runs): validates typed manifest schema, every `focus_leaves` key against `internal/preferences/schema.go`, neutral framing lint on manifest titles/descriptions (never banning ordinary technical nouns inside excerpt prose), per-sample raw byte cap (`<= 1,200 B`), actual serialized MCP tool envelope against `MaxTextBytes = 20,480` / `MaxResultBytes = 65,536`, Ticket 03 usability on all 8 Pure-Go leaves (`>= 100` eligible Words for `mtld`-focused samples), and strict monotonic separation across the intended contrasts on all 8 Pure-Go leaves (plus non-zero Pure-Go reduction on the first-win before/after pair).
    2. Required pinned-model CI test on Ubuntu (`ci`) and Windows (`windows`) workflows (fails if Sidecar prerequisites are missing in CI; local developer runs without a Sidecar skip with an explicit reason): validates Ticket 03 usability across all 15 leaves (`TUnits > 0` on T-Unit-focused samples, `transition_status == "ok"` on `S2` and `S7`), all 3 `diagrammable_prose` axes (`ControlFlowUnits > 0`, `StateTransitionUnits > 0`, `EntityInteractionUnits > 0`) on `S8`, and strict monotonic separation across all 15 leaves.
- **Options**:
  A. **Approve both contracts as stated**.
  B. **Modify any invariant, size bound, or CI requirement** (specify changes).
- **Recommendation**: Option A (**Approve both contracts as stated**). Matches Round 11 decisions verbatim, enforces real pinned-model CI guarantees on both supported CI OS paths, and makes corpus regressions impossible to ship silently.
- **Consequences**: Gives implementation tickets crisp, testable Given/When/Then acceptance criteria and guarantees that the real authored Markdown excerpts actually satisfy every Ticket 02 gap and Ticket 03 usability invariant before merge.

### Q3
- **Question**: Do you approve closing Ticket 04 (`04: Design the compact curated sample corpus and cognitive-load coverage`) with the settled Round 11–12 decisions, carrying the single `medium [ASSUMPTION]` Review Flag from Round 11 (*"The proposed coverage and sizing are authoring hypotheses until the real corpus is measured, including the full-model tier"*), and proposing zero graph or glossary mutations (`new_tickets: []`, `graduated_fog: []`, `out_of_scope: []`, `invalidated_tickets: []`, `glossary_delta: []`)?
- **Options**:
  A. **Approve Ticket 04 resolution and empty graph/glossary delta** (`Status: approved`).
  B. **Continue for another round** to adjust corpus details, flags, or graph/glossary proposals (`Status: continue`).
- **Recommendation**: Option A (**Approve Ticket 04 resolution**). Every part of Ticket 04 is settled cleanly; existing staged glossary terms (`Calibration Session`, `Calibration Evidence`, `Curated Sample`) align without modification; downstream Tickets 05 and 06 remain valid and unblocked once 04 closes; and all remaining `Not yet specified` fog items properly wait on Ticket 05/06.
- **Consequences**: Closes Ticket 04 and allows Main to advance the frontier cleanly to Ticket 05 (`entry point, MCP tool/UI contract, fallback`) and Ticket 06 (`desktop prototype`).
```

#### Data-Round-ID 12 — Data Reply (`Data` -> `agent://Ticket04Worker`)

```markdown
Data-Round-ID: 12
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: A
- **Answer**: Approve the matrix as the authoring and verification plan. Use S2 alone as the clean baseline for the five specialized leaves; keep the other ten on the proposed three-level contrasts. For S2’s low churn-rate anchor, require at least one Prose Block with two Entity-bearing Sentences, so a genuine zero is usable rather than `too short`. Treat all intended orders as reference-fixture checks, not predictions about reader ratings or guaranteed proposals.
- **Rationale**: Natural comparable prose even over adding artificial structure to force three levels on every leaf. Ticket 03 still withholds one-sided or contradictory evidence, and the matrix does not add an easy-side bound to MTLD.
- **Confidence**: high
- **Reopens if**: Real measurements show that a declared contrast ties, reverses, or lacks a usable denominator in the controlled context.
- **Review Flag**: none

### Q2
- **Selection**: A
- **Answer**: Approve the separate, skippable live demo and the two-tier CI contract. Verify a real Pure-Go reduction on a named metric while preserving the demo facts, without requiring or triggering model setup. Isolate the reference config and project context, use the bundled engineering Vocabulary Set, and require pinned-model success on Ubuntu and Windows. Test the actual serialized tool result and decoded text against both caps without losing required content; this does not choose Ticket 05’s payload grouping or wire schema.
- **Rationale**: The demo earns trust with observable changes. The CI checks verify usability and contrast under controlled inputs rather than hard-coding scores or promising the same order under every user Vocabulary Set.
- **Confidence**: high
- **Reopens if**: The finished demo cannot preserve facts within its cap, required model runs cannot establish the reference contrast, or the shipped response exceeds either cap.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Close Ticket 04 with the approved corpus, demo, and verification contracts, no graph or glossary changes, and the existing coverage and sizing flag. Pass this as input to Tickets 05 and 06 without adding dependencies or freezing their interaction choices.
- **Rationale**: The remaining uncertainty concerns measured fixture performance, not the scope or terminology. Implementation acceptance criteria must exercise the real corpus, measurement paths, tier filtering, and response sizing.
- **Confidence**: high
- **Reopens if**: Measured fixture or real-host evidence invalidates a settled contract above.
- **Review Flag**: medium [ASSUMPTION]: Coverage and sizing remain authoring hypotheses until the finished corpus is measured, including the full-model tier.
```

<!-- BOUNDARY-END: ticket-04 -->

<!-- BOUNDARY-START: ticket-05 -->
### Boundary `ticket-05` — Ticket05Worker (Data-Round-IDs 16..18, Data generation 1)

#### Data-Round-ID 16 — Worker Request (`Ticket05Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 16
Caller-ID: Ticket05Worker
Phase: DecisionTicket
Checkpoint: Ticket 05 Round 1 — Skill entry points, MCP tool surface, provisional MCP App UI contract, and consent/grant boundaries
Context: Resolving Ticket 05 (onboarding entry point, MCP tool/UI contract, preview-before-save security, and 4-tier host fallback) under Delivery Posture `product-production`. Grounded in Tickets 01–04 and codebase inspection (`internal/mcpserver/`, `skills/embed.go`, `skills/setup/SKILL.md`, `plugin.json`, `internal/preferences/`, `skills/drift_test.go`, `plugin_marketplace_test.go`). Key verified facts: (1) `plugin.json` wires `extensions.com.openai.onboardingSkill` to `./skills/setup/SKILL.md` (`setup` installs the CLI, Sidecar, and Codex MCP before MCP exists, so `setup` is excluded from `skills/embed.go`); (2) `skills/embed.go` embeds `cognitive-load-writer` + 4 Mermaid skills for `skills/list`, `skills/get`, and `read_workflow`; (3) `go-sdk v1.9.1` natively supports SEP-1865 MCP Apps (`ui://`, `text/html;profile=mcp-app`, default zero-network CSP when `_meta.ui.csp` is omitted) and dual-protocol form elicitation, while `resources/read` is exempt from `limits.go`'s `MaxTextBytes=20,480` / `MaxResultBytes=65,536` tool caps; (4) `update_target_values(scope="user")` already provides atomic, `editMu`-serialized, symlink-safe writes to `User Preferences`; (5) `measure_document` currently calls `settleSetup`, which can auto-download or prompt for Sidecar installation, whereas Tickets 04 & Map forbid triggering Sidecar downloads during calibration.

### Q1
- **Question**: How should the guided onboarding and preference-calibration workflow be packaged across bundled skills, `plugin.json`, `skills/embed.go`, the MCP Skills extension (`skills/list`/`skills/get`), and `read_workflow`?
- **Options**: A. Add a dedicated bundled skill `skills/calibrate/SKILL.md` embedded in `skills/embed.go` (`Files`, `Native`, and `Names`, served via `skills/list`, `skills/get`, `read_workflow`, and `apm`), keep `plugin.json` `extensions.com.openai.onboardingSkill` pointing to `./skills/setup/SKILL.md`, add an explicit Step 5 post-install handoff from `skills/setup/SKILL.md` into calibration, and add concise pointers from `skills/cognitive-load-writer` (`SKILL.md` + `targets-and-preferences.md`) when users ask to calibrate preferences; B. Fold calibration into `skills/cognitive-load-writer/references/calibrate-preferences.md` with no new top-level skill, keeping `skills/embed.go` at 5 skills and handing off from `skills/setup` to `cognitive-load-writer`; C. Replace `plugin.json` `onboardingSkill` with a single merged `skills/onboarding/SKILL.md` covering both CLI/MCP installation and interactive calibration.
- **Recommendation**: **A.** `setup` runs before the CLI or MCP server exists and must remain outside `skills/embed.go` as `plugin.json`'s `onboardingSkill`; once installed, a dedicated bundled `calibrate` skill keeps `cognitive-load-writer/SKILL.md` (already 19.1 KB) focused on writing, makes calibration directly discoverable as a first-class skill across MCP Skills extension, `read_workflow`, and `apm`/plugin channels, and cleanly bridges from `setup` Step 5 and `cognitive-load-writer`.
- **Consequences**: Adds a 6th skill entry to `skills/embed.go` (`Names`, `Files`, `Native`), requiring updates to `skills/drift_test.go`, `internal/mcpserver/native_skills_test.go`, and `read_workflow` index expectations (keeping `read_workflow`'s default entry unchanged on `cognitive-load-writer/SKILL.md`). Easily reversible before implementation.

### Q2
- **Question**: What MCP tool surface and write-authority split should power the stateless Calibration Session within `MaxTextBytes=20,480` and `MaxResultBytes=65,536`?
- **Options**: A. Add **two stateless, read-only calibration tools** (`start_calibration` as the UI-linked entry/render tool with `_meta.ui.resourceUri`, returning read-only setup/tier status, optional live-measured first-win before/after demo, tier-filtered `Curated Sample` queue without pre-rating scores, `User Preferences` destination path + current values, and optional granted-folder `Project Config` overrides; and `preview_calibration` as a pure data tool with no `_meta.ui.resourceUri` so hosts do not remount the iframe, taking stateless `observations[]` and returning Ticket 03's 15-leaf preview, exact canonical numbers + `FormatFloatTarget` display strings, and a ready-to-submit `user_preferences_patch`), and **reuse existing `update_target_values(scope: "user", set: ...)`** as the sole disk-write surface (`8` total tools); B. Add **one monolithic tool** (`calibrate_preferences`) handling session start, preview, and User Preferences writes (`7` total tools); C. Add **three calibration tools** (`start_calibration`, `preview_calibration`, and a separate `save_calibration` write wrapper that re-derives targets from raw observations before writing, `9` total tools).
- **Recommendation**: **A.** Decoupling render (`start_calibration`) from data (`preview_calibration`) follows OpenAI/SEP-1865 guidance so hosts do not remount the card on every rating/preview step, stays 100% stateless for `2026-07-28` shared/restarting servers like `omp`, keeps every calibration tool `ReadOnlyHint: true` and comfortably under `20,480 B` text / `65,536 B` result limits (`~14 KB` worst-case JSON for all 8 samples + first-win pair), and preserves `update_target_values` as the single audited, host-disableable write authority (inheriting `editMu`, `PlanUser`, symlink refusal, and atomic writes).
- **Consequences**: Adds 2 read-only tools to `cappedTools`, `toolNames`, and `measure-with-mcp.md`. In Tiers 2/3/4, the host/agent passes the exact `user_preferences_patch` numbers from `preview_calibration` into `update_target_values(scope="user")` (mitigating float drift in Round 2). If a host disables `update_target_values`, calibration still works read-only for preview and session-only posture overrides and explicitly reports that saving is disabled.

### Q3
- **Question**: Should we lock the provisional MCP App (`io.modelcontextprotocol/ui`) wire contract around a single-file offline `ui://` resource with `structuredContent` + readable `text` dual payloads and explicit `hostCapabilities.serverTools` degradation, explicitly marked provisional until Ticket `06` records real-host evidence?
- **Options**: A. Yes — declare server extension `io.modelcontextprotocol/ui: {}`; register `ui://sesame-street-reader/calibration-card.html` (`mimeType: "text/html;profile=mcp-app"`) embedded via Go `embed.FS` with `_meta.ui.csp` omitted (enforcing default zero-network CSP) and `_meta.ui.prefersBorder: true`; attach `_meta.ui.resourceUri` and `_meta.ui.visibility: ["model", "app"]` on `start_calibration` (and `visibility: ["model", "app"]` with no `resourceUri` on `preview_calibration`); deliver identical canonical data in `structuredContent` and `content[0].text` (never relying on `CallToolResult._meta`, avoiding Cursor `#158703`), stay `inline`-first with `ResizeObserver` `ui/notifications/size-changed` and host theme CSS variables; feature-detect `hostCapabilities.serverTools` at `ui/initialize` (when `true`, the card calls `preview_calibration` and on explicit Save click `update_target_values`; when `false`, e.g. Claude Code Desktop Code tab local frame, the card remains interactive for rating selection and hands off structured selections via `ui/update-model-context` + `ui/message` / chat turn instructions); mark the entire desktop UI contract **provisional until Ticket `06` records real-host evidence**; B. Bundle an external CDN / `@modelcontextprotocol/ext-apps` remote script with custom `_meta.ui.csp` `resourceDomains` and require `fullscreen` display mode; C. Use MCP Apps strictly as a read-only display card on all hosts (never calling `tools/call` from the iframe even when `hostCapabilities.serverTools` is true).
- **Recommendation**: **A.** Zero-network inline HTML5 preserves the local-only privacy invariant and enterprise egress rules, works on `inline`-only hosts (VS Code), avoids Cursor's `_meta`-stripping bug, handles Claude Desktop's Code-tab `serverTools=false` caveat gracefully, and keeps desktop compatibility claims honestly provisional until Ticket `06` tests real hosts.
- **Consequences**: Requires maintaining a compact self-contained HTML/CSS/JS bundle inside Go `embed.FS` speaking the standard SEP-1865 `postMessage` JSON-RPC 2.0 handshake directly (or compiling a zero-external-dep single file). Reversible during Ticket `06` if real-host testing uncovers quirks.

### Q4
- **Question**: How must calibration enforce Sidecar download consent and Folder Grant boundaries across Path 1 (user Documents) and Path 2 (Curated Samples)?
- **Options**: A. Strictly read-only runtime and strict Folder Grants: (1) Both `start_calibration` and `preview_calibration` measure live via `s.cfg.Measure(...)` and inspect read-only setup status **without ever calling `settleSetup` / `sidecarsetup.TryStart` or triggering a Sidecar download prompt**, even when `SESAME_MCP_AUTO_INSTALL=always` or `ask` (reporting missing models as `unavailable` with the existing factual `repair_command` note); (2) Every local `path` and optional `context_directory` / `directory` MUST pass `resolveInside` / `readDocument` / `readDirectory` under active Folder Grants, returning a structured denial naming granted folders on refusal and NEVER reading denied files via another channel; (3) User-pasted inline `text` is permitted ONLY for Markdown supplied directly by the user in the conversation (subject to `checkText`: `<= 1 MiB`, valid UTF-8, no NUL byte), uses only User Preferences + user Vocabulary Sets unless paired with a granted `directory`, and skills MUST instruct agents never to copy a Folder-Grant-denied file into `text` to bypass a denial; B. Allow `start_calibration` / `preview_calibration` to trigger `settleSetup` under `SESAME_MCP_AUTO_INSTALL=ask|always` just like `measure_document`; C. Allow Path 1 user Documents only by local file `path` (disallow pasted inline `text` during calibration).
- **Recommendation**: **A.** Directly honors Ticket 04 ("never start or trigger Sidecar installation from the queue") and Map invariants ("never bypass Folder Grants or Sidecar download consent"), while supporting users on hosts without granted project folders (or drafting in chat) via safe inline `text` matching `measure_document`'s exact `access.go` rules.
- **Consequences**: Calibration stays fast, predictable, and offline-first on Pure-Go installs without surprise 2.3 GB downloads or mid-calibration consent interruptions; users who later install models via `setup` or `sidecar install` can rerun calibration and merge new leaves cleanly via Ticket 03's set-only merge.
```

#### Data-Round-ID 16 — Data Reply (`Data` -> `agent://Ticket05Worker`)

```markdown
Data-Round-ID: 16
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Add one dedicated bundled `calibrate` skill and expose the same source through APM/plugin discovery, MCP Skills, and `read_workflow`. Keep `setup` as the plugin’s install entry and the writer as the default `read_workflow` entry. Add an optional calibration handoff after verification and short writer pointers; do not repeat installation or silently register MCP if the user declined it.
- **Rationale**: One discoverable post-install workflow even over embedding another journey in the writer or merging work that runs before and after MCP exists. Keep package metadata and drift checks aligned with the new inventory.
- **Confidence**: high
- **Reopens if**: Verified distribution discovery cannot load the dedicated skill or its tool-only fallback from a supported channel.
- **Review Flag**: none

### Q2
- **Selection**: A
- **Answer**: Use two bounded, stateless read-only tools: a UI-linked entry for availability, the optional demo, and eligible samples; and a plain preview that derives the proposal, shows the current personal values, exact destination and known project overrides, and returns the canonical set-only patch. Defer preference detail to preview rather than requiring it to start the first win. Keep `update_target_values(scope="user", set=...)` as the only write route. No write until the user approves that exact selected patch and destination; denial or inability to preserve that approval leaves preview and session-only available.
- **Rationale**: Separate mount from calculation and reuse a single audited writer. The existing write lock and atomic commit are not proof of user approval or preview freshness. Round 2 must settle how each path binds approval to the exact reviewed change and handles stale or changed destinations; do not freeze public schemas or claim payload sizes before verification.
- **Confidence**: high
- **Reopens if**: The prototype cannot preserve exact consent and update on a real host with this split, or a complete result cannot fit the actual caps.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Use the provisional standards-based, offline, inline-first card. Bundle all assets, allow no independent network access, and carry the same canonical result semantics in structured and text tool content without depending on result `_meta`. Detect actual host capabilities: the card may preview or save directly only when the host exposes the relevant tool and permits the operation; loss of direct calls may hand off minimal rating selections on an explicit user action, never act as approval to save. Fall back to native ask or structured chat when card or handoff capabilities are absent.
- **Rationale**: Rich desktop interaction where verified, without remount churn, external assets, or requiring a capability hosts do not uniformly expose. Treat Markdown as data and do not echo source Documents into tool responses or handoff context. Resource exemption from tool caps is not permission for a large or networked UI.
- **Confidence**: medium
- **Reopens if**: Ticket 06 cannot complete rating, preview, and explicit save on a real desktop host within those constraints, or the proposed handshake/handoff is not supported on the claimed surface.
- **Review Flag**: medium [ASSUMPTION]: Verify capability discovery, fallback, and explicit save on the specific desktop host, version, and platform before locking protocol details or claiming support.

### Q4
- **Selection**: A
- **Answer**: Use the shared measurement pipeline under read-only calibration policy: no setup prompts or installation under any auto-install mode; already installed models may run, and missing ones remain unavailable. All filesystem sources and project contexts use the existing Folder Grant checks; a denial stops that input and cannot be routed through a shell or converted to inline text. Accept validated Markdown supplied directly by the user, with no project discovery unless an explicit directory is granted. If provenance is unclear, request a direct paste or an authorized path rather than copying the file.
- **Rationale**: A text argument is content, not filesystem authority, and the server cannot prove who pasted it from the string alone. Enforce grant checks in code and the no-transposition policy across skills and UI; keep a setup hint informational and separate from the flow.
- **Confidence**: high
- **Reopens if**: The shared measurement implementation cannot avoid provisioning or enforce the existing grant boundary for a calibration input.
- **Review Flag**: none
```

#### Data-Round-ID 17 — Worker Request (`Ticket05Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 17
Caller-ID: Ticket05Worker
Phase: DecisionTicket
Checkpoint: Ticket 05 Round 2 — Preview-before-save approval/freshness/precision binding, 4-tier progressive enhancement parity, and Fog graduation proposals
Context: Round 1 (Data-Round-ID 16) settled: (Q1) dedicated bundled `calibrate` skill in `skills/embed.go` + APM/plugin/MCP Skills/`read_workflow`, keeping `setup` as `plugin.json` `onboardingSkill` and `cognitive-load-writer` as default `read_workflow` entry; (Q2) two stateless read-only calibration tools (`start_calibration` UI-linked entry deferring preference details to preview; `preview_calibration` plain data preview returning canonical set-only patch) + `update_target_values(scope="user", set=...)` as the sole write surface; (Q3) provisional offline inline-first MCP App card (`ui://sesame-street-reader/calibration-card.html`) without result `_meta` dependency, zero echoed user Document prose, and `serverTools` capability detection with minimal rating-only handoff (never acting as save approval); (Q4) read-only calibration measurement (never triggering Sidecar setup/download), strict Folder Grants with no shell/inline-text bypass, and validated direct-paste inline Markdown with no project discovery unless a granted `directory` is supplied. Remaining decisions for Ticket 05: (1) binding approval to exact reviewed values/destination and handling stale or changed `User Preferences` between preview and save; (2) complete preview-before-save contract and failure recovery; (3) exact 4-tier progressive enhancement parity including lowest-common-denominator Tier 2 form elicitation; (4) whether the 3 `Not yet specified` Fog items in `map.md` should graduate into tickets now (6 ticket slots remain under the 12-ticket cap).

### Q1
- **Question**: How should preview -> explicit approval -> `update_target_values(scope="user")` bind user consent to the exact reviewed Target Values and destination while protecting against stale/changed `User Preferences` on disk and host float-precision loss?
- **Options**: A. Add an **optional `if_match` precondition** to `update_target_values` (100% backward-compatible for existing callers) paired with exact dual numeric/canonical-display payloads from `preview_calibration`: (1) `preview_calibration` hashes the live on-disk `User Preferences` state (`"absent"` if missing, or `sha256:<hex>` of the file bytes — opaque, zero prose/paths/ratings) and returns `user_preferences_state_digest`, exact `destination` path (`preferences.UserFileIn`), and for each proposed leaf BOTH the exact JSON number (`value: float64|int64`) and canonical `display` string (`preferences.FormatFloatTarget` / `strconv.FormatInt`) plus a ready-to-submit `user_preferences_patch`; (2) All 4 tiers render `display` verbatim (never rounding e.g. `.toFixed()`) and bind explicit save approval strictly to the user-selected subset of `user_preferences_patch` + `destination` + `if_match`; (3) Inside `update_target_values` under `s.editMu.Lock()`, when `if_match` is supplied and differs from the live `User Preferences` file state, refuse the write atomically (`Nothing was written. User Preferences changed since this preview was generated; refresh the preview before saving.`); B. Keep `update_target_values` schema completely unchanged (no `if_match`) and rely on skill/card instructions to re-read or overwrite `User Preferences` directly; C. Add a server-minted stateful approval token stored in memory on `Server` to authorize calibration writes.
- **Recommendation**: **A.** Closes the TOCTOU gap deterministically under `s.editMu` with ~15 lines of backward-compatible Go, stays 100% stateless across server restarts (`omp` `2026-07-28`), keeps `update_target_values` as the sole write tool, preserves exact IEEE-754 float / `int64` fidelity from `preview_calibration` through `update_target_values` into TOML `FormatFloatTarget`, and never silently overwrites concurrent edits.
- **Consequences**: Adds one optional string field (`if_match`) to `update_target_values`'s input schema (additive and backward-compatible; existing callers omit it). Requires updating `update_target_values.tool.json` golden test and adding stale-digest / precision round-trip tests.

### Q2
- **Question**: What must the shared preview-before-save contract display and guarantee across all four tiers before any save, and how must save failures and alternative dispositions behave?
- **Options**: A. Lock one strict preview-before-save contract across all 4 tiers:
  1. **Destination & rewrite notice:** Display the exact `User Preferences` file path (`preferences.UserFileIn`), whether it will be created or updated, and a concise notice that saving rewrites canonical TOML without preserving comments.
  2. **Proposed leaves (`proposed`):** Show each leaf's canonical `display` value, evidence label (`single_anchor` | `anchored` | `bracketed`) + bucket counts `{like, hard, easy}`, current personal `User Preferences` value (or unset) and change, and allow toggling individual proposed leaves before approval.
  3. **Project Config override visibility:** When a granted `context_directory` or Path 1 Document folder was inspected, show any known winning `Project Config` override (`value`, `display`, `path`) clearly distinguished from the personal `User Preferences` change, plus any `boundary_notices` verbatim if a Folder Grant stopped ancestor discovery early. When no project folder was inspected (e.g., Path 2 without `context_directory` or pasted `text` without `directory`), include a one-line factual note that project-level `Project Config` files in repos edited later still override `User Preferences` for leaves they set.
  4. **Omitted leaves & existing preservation:** Group omitted leaves by reason (`unavailable` with exact reason and never `0`, `insufficient_evidence`, `contradictory` distinguishing tie vs conflict vs unrepresentable strict-bound midpoint) with per-leaf detail and existing `User Preferences` values accessible; guarantee set-only additive merge (no `unset` action in calibration).
  5. **Three explicit dispositions:** **Save selected leaves to `User Preferences`** (enabled only when `>= 1` proposed leaf is selected), **Use for this session only** (enabled only when `>= 1` proposed leaf is selected; applies as live `Reading Load Posture` session override with zero disk write, clearly marked distinct from configured targets), and **Cancel** (always available; zero disk writes, zero session override).
  6. **Explicit save-failure recovery:** On any `update_target_values` failure (host-disabled tool, declined approval, stale `if_match`, symlink `ErrLinked`, permissions, invalid existing TOML, or size cap), quote the exact error, confirm **nothing was written**, keep the preview intact, and offer refreshing preview (on stale digest) or choosing **Use for this session only** / **Cancel** — never silently retrying or falling back to the CLI.
  B. Show only a compact list of proposed key=value pairs and destination path in the preview, omitting grouped `unavailable`/`insufficient_evidence`/`contradictory` details and Project Config override notes until after save.
- **Recommendation**: **A.** Directly satisfies Ticket 03's 4-state preview taxonomy and set-only semantics, ADR 0005 transparency, Folder Grant `boundary_notices`, and Map invariants on every host tier.
- **Consequences**: Requires keeping `preview_calibration`'s JSON + text response compact enough to fit `MaxTextBytes=20,480` / `MaxResultBytes=65,536` (15 leaves + metadata easily fits ~3–5 KB, well below 20,480 B) and ensuring the skill and UI card render all 6 elements without omitting overrides or failure reasons.

### Q3
- **Question**: How should the 4-tier progressive enhancement stack (`Tier 1: MCP App card` -> `Tier 2: MCP Form Elicitation` -> `Tier 3: Host-Native Ask` -> `Tier 4: Structured Conversation`) operate and degrade so every host delivers identical ratings, preview, and explicit save consent without tripping host bugs (Codex `#64806` multi-select, Codex `#35906` collapsed `\n`, Claude required-boolean & 60–90s timeout, Pi elicitation crash)?
- **Options**: A. Lock the 4-tier ladder with explicit opt-in, single-round, lowest-common-denominator Tier 2 elicitation inside the existing 2-tool surface:
  - **Tier 1 (Provisional MCP App card):** Used when host advertises `io.modelcontextprotocol/ui` (`text/html;profile=mcp-app`). Renders optional skippable first-win demo, Path 1/Path 2 selector, progressive sample queue, live `preview_calibration` (when `hostCapabilities.serverTools` is available), per-leaf toggles, and explicit **Save** (`update_target_values(scope="user", set, if_match)`), **Session-only**, or **Cancel**. When `serverTools` is absent or blocked, the card collects ratings and hands off **minimal rating selections only** (never raw prose, never save approval) on explicit user action, continuing preview + approval on Tier 2/3/4.
  - **Tier 2 (Bounded MCP Form Elicitation):** Used when Tier 1 cannot render or complete an interactive step AND `supportsFormElicitation(req)` is true (checked per call — never sent on Pi or headless hosts). Because hosts collapse `\n` in `message` and time out at 60–90s, the agent **always** renders the formatted Markdown excerpt or full preview table in the chat turn first, then optionally requests a **single-round** flat form elicitation (e.g., opt-in `elicit` parameter on `preview_calibration` for explicit preview disposition + optional per-leaf booleans, or single-sample rating) strictly obeying LCD rules: flat object only, single-select `enum`/`oneOf`, **optional** `boolean` fields only (never `required`, missing = `false`), **zero `type: "array"` multi-selects**, and a single plain-text paragraph `message` (`<= 4,000` chars). Tier 2 elicitation returns the user's structured choice without writing to disk; explicit save still calls `update_target_values(scope="user", set, if_match)`. Any `decline`, `cancel`, timeout, or `unsupported` drops seamlessly to Tier 3/4 with zero lost observations.
  - **Tier 3 (Host-Native Ask Tool):** Used when Tiers 1–2 are unavailable, declined, or bypassed on hosts offering native ask (`AskUserQuestion`, `request_user_input`, `omp ask`), keeping prompts single-choice compatible (for Codex) with the exact same ratings, preview, and 3 dispositions.
  - **Tier 4 (Structured Conversation):** Universal baseline on Pi, tools-only, headless, or chat-only hosts (and fallback from any earlier tier): clean numbered Markdown turns delivering the exact same optional first-win demo, Path 1/Path 2 queue, full `preview_calibration` table, and explicit confirmation before calling `update_target_values(scope="user", set, if_match)`.
  B. Skip Tier 2 MCP Form Elicitation completely for calibration (use only Tier 1 MCP App -> Tier 3 native ask -> Tier 4 structured conversation), keeping form elicitation exclusively for Sidecar download consent in `setup.go`.
  C. Drive the entire multi-sample Path 2 rating loop inside a single multi-round `InputRequests` loop in `start_calibration` (putting sample Markdown inside elicitation `message`).
- **Recommendation**: **A.** Preserves true 4-tier progressive enhancement across Claude Code/Desktop, ChatGPT/Codex, `omp`, VS Code, and Pi; avoids Codex `#64806` (no multi-select arrays), Codex `#35906` (Markdown rendered in chat, single-paragraph `message`), Claude required-boolean & 60–90s timeout bugs (single-round per prompt), and Pi crashes (`supportsFormElicitation(req)` gate); and guarantees zero-write safety because elicitation only returns user intent while `update_target_values` executes the verified write.
- **Consequences**: `preview_calibration` (and optionally `start_calibration` for single-sample rating) supports an opt-in single-round elicitation flag that is off by default (never interfering with Tier 1 card `tools/call` or non-eliciting callers). Needs BDD tests covering `supportsFormElicitation=false`, `decline`/`cancel`, and LCD schema validation (no array multi-selects, no required booleans).

### Q4
- **Question**: Now that Ticket 05 settles skill packaging and the MCP tool/UI wire contract, which of the 3 `Not yet specified` Fog items in `map.md` should graduate into explicit tickets now (6 ticket slots remain under the 12-ticket cap; 2 fog-graduation waves remain)?
- **Options**: A. Graduate **all 3** Fog items now (bringing total tickets to `9/12`, Wave `1/2`, clearing `Not yet specified` completely before `/to-spec`):
  1. `tmp-real-host-matrix` (`task-hitl-manual-prereq`, blocked by `["06"]`): graduate *"Real-host desktop verification matrix and manual prerequisite checks: exact host, version, platform, and observed-behavior test steps required before committing to desktop compatibility claims once the wire contract is settled."*
  2. `tmp-calibration-telemetry` (`grilling`, blocked by `[]`): graduate *"Calibration telemetry implementation details: exact OpenTelemetry span/metric names and instrumentation wiring within the fixed privacy boundary (calibration telemetry MUST NOT export Document prose, ratings, or paths)."*
  3. `tmp-docs-drift-release` (`grilling`, blocked by `["06"]`): graduate *"Documentation, plugin metadata, drift tests, and release-check wiring: exact updates to README.md, SETUP.md, docs/usage.md, plugin.json, plugin_marketplace_test.go, skills/drift_test.go, and MCPB release checks once skill packaging and MCP tools settle."*
  B. Graduate only `tmp-real-host-matrix` (`task-hitl-manual-prereq`, blocked by `["06"]`) and `tmp-docs-drift-release` (`grilling`, blocked by `["06"]`), leaving telemetry in `Not yet specified` for `/to-spec`.
  C. Graduate none now; wait until Ticket `06` completes before graduating any of the 3 Fog items.
- **Recommendation**: **A.** All 3 Fog items explicitly stated their trigger as settling the wire contract / skill packaging / MCP tools (which Ticket `05` just settled). Graduating `tmp-calibration-telemetry` unblocked now (so it can run alongside/before `06`) and blocking `tmp-real-host-matrix` + `tmp-docs-drift-release` on `06` ensures Ticket `06`'s real-host prototype evidence flows directly into the verification matrix and docs/release claims, uses 9/12 tickets (Wave 1/2), and leaves zero unresolved fog entering `/to-spec`.
- **Consequences**: Adds 3 clean, scoped tickets to the frontier/graph (no invalidations, no new glossary terms needed — `Calibration Session`, `Calibration Evidence`, and `Curated Sample` already cover the domain). Easily reversible in Round 3 confirmation if any split should change.
```

#### Data-Round-ID 17 — Data Reply (`Data` -> `agent://Ticket05Worker`)

```markdown
Data-Round-ID: 17
Delivery-Posture: product-production
Status: continue

### Q1
- **Selection**: A
- **Answer**: Use an additive `if_match`, optional for existing callers and mandatory for calibration saves. Bind it to the exact User Preferences destination and the snapshot used for preview, including the absent-file case. Validate it against the snapshot used for the edit and at commit; serialize cooperating preference writers around compare-and-commit. The current server mutex alone does not cover separate CLI/MCP processes or arbitrary external editors. A mismatch requires a new preview and approval, not rebasing the old patch.
- **Rationale**: The precondition binds freshness and destination, not user authority. Consent separately covers the exact selected set-only patch and displayed path. Render canonical strings, preserve the numeric patch without rebuilding it from display values, and disable save on paths that cannot preserve exact values. Do not log the precondition or claim atomic compare-and-swap against non-cooperating editors.
- **Confidence**: high
- **Reopens if**: Cross-process tests expose a lost update among supported writers, a different destination can satisfy the same precondition, or a host changes an approved number in transit.
- **Review Flag**: high [TRAP-DOOR]: This extends a public tool schema. Verify backward compatibility and test absent-to-created, stale or retargeted destinations, cooperating concurrent writes, and precision round-trips before release.

### Q2
- **Selection**: A
- **Answer**: Keep the shared preview and three dispositions. Show the exact path and create/update or rewrite effect, canonical selected values and personal changes, omitted-leaf reasons, and known Project Config overrides with their context and any discovery boundary. A definite denial or pre-commit rejection means nothing was written; a disconnect, timeout, or ambiguous failure does not. For an unknown outcome, report it as unknown and offer read-only verification of current User Preferences. Never retry the write or switch to the CLI silently.
- **Rationale**: Unequivocal consent requires the user to see what changes and what stays effective. A lost response is not evidence that the transport rolled back a successful commit. Keeping the preview intact does not keep an old approval valid after a stale result.
- **Confidence**: high
- **Reopens if**: A target host cannot show the exact selected change or cannot distinguish an explicit rejection from a lost response.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Use capability-checked, opt-in card, single-round form, native ask, then structured conversation, with the same semantics rather than identical rendering. Show the excerpt before asking for a rating and the exact selected patch and destination before asking to save. Forms stay flat and read-only, with scalar choices, no arrays, and optional booleans only where verified. A dismissed or unsupported UI may fall back with observations the client still holds; an explicit session Cancel ends the flow, and declining Save never triggers another write route. A form choice or handoff does not authorize a changed patch.
- **Rationale**: Rich interaction where it actually works even over forcing one long elicitation loop. Capability advertisement is not proof that a host implementation supports the path, and a stateless server cannot promise recovery of observations the host lost.
- **Confidence**: high
- **Reopens if**: Real-host testing shows form elicitation cannot preserve scope, observation continuity, or an unambiguous cancel/save distinction; skip that tier on the affected surface.
- **Review Flag**: none

### Q4
- **Selection**: Custom
- **Answer**: Do not create three standalone decision tickets. Make the observed host/version/platform matrix and exact verification checklist outputs of Ticket 06; spin out a linked manual-prerequisite ticket only if that work identifies a concrete run-blocking operator action. Reuse existing MCP telemetry with the fixed privacy contract and test it in the MCP implementation ticket. Put docs, metadata, drift checks, and release wiring into acceptance criteria for the affected implementation tickets, using only support claims verified by 06. Record these destinations in the map; do not mark host evidence complete before it exists.
- **Rationale**: One owner per deliverable even over graduating routine implementation detail into three deliberation sessions. This preserves the real-host gate and the documentation/telemetry obligations without inventing a manual blocker or a second host review.
- **Confidence**: high
- **Reopens if**: Ticket 06 identifies a specific required action only an operator can perform, or the existing release or telemetry contract presents a genuinely unresolved design tradeoff.
- **Review Flag**: medium [ASSUMPTION]: Ticket 06 must return observed behavior or a specific evidence gap, not just a proposed checklist. Flag any identified run-blocking operator action as high [MANUAL-PREREQ].
```

#### Data-Round-ID 18 — Worker Request (`Ticket05Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 18
Caller-ID: Ticket05Worker
Phase: DecisionTicket
Checkpoint: Ticket 05 Round 3 (Final Approval) — Confirm complete Ticket 05 resolution, carried Review Flags, and graph/glossary mutations
Context: Synthesizing all settled decisions from Rounds 16 and 17 for Ticket 05 (`Decide onboarding entry point, MCP tool/UI contract, and host fallback workflow`) under Delivery Posture `product-production`. Please verify the consolidated decision summary, carried Review Flags, and explicit graph/glossary proposals below and grant final approval (`Status: approved`) if complete.

### Q1
- **Question**: Do you approve the following consolidated Ticket `05` resolution as complete and ready to record in `## Answer` and hand off to Ticket `06` and `/to-spec`?
  1. **Skill Packaging & Entry Points:**
     - Add one dedicated bundled `calibrate` skill (`skills/calibrate/SKILL.md`), embedded in `skills/embed.go` (`Files`, `Native`, `Names`) and exposed from the same single source through APM/plugin discovery, MCP Skills (`skills/list`, `skills/get`), and `read_workflow`.
     - Keep `skills/setup/SKILL.md` as `plugin.json`'s `extensions.com.openai.onboardingSkill` (outside `skills/embed.go`, since machine install precedes MCP) and keep `cognitive-load-writer/SKILL.md` as `read_workflow`'s default entry.
     - Add an optional calibration handoff after Step 5 verification in `skills/setup/SKILL.md` and short pointers in `skills/cognitive-load-writer` (`SKILL.md` + `targets-and-preferences.md`); do not repeat installation or silently register MCP if the user declined it.
  2. **Stateless Two-Tool Read-Only MCP Contract & Single Write Surface:**
     - Add two bounded, stateless, read-only (`ReadOnlyHint: true`, `OpenWorldHint: false`) calibration tools governed by `limits.go` (`MaxTextBytes=20,480`, `MaxResultBytes=65,536` — public schemas and final serialized payload sizes verified in implementation/CI before freezing):
       - `start_calibration`: UI-linked entry (`_meta.ui.resourceUri = "ui://sesame-street-reader/calibration-card.html"`, `_meta.ui.visibility = ["model", "app"]`) returning read-only model/tier availability, optional skippable live-measured first-win demo, and the tier-filtered `Curated Sample` queue (deferring full existing preference detail to preview).
       - `preview_calibration`: plain data tool (no `_meta.ui.resourceUri`, `_meta.ui.visibility = ["model", "app"]`) accepting stateless `observations[]` and optional granted `context_directory`, running live measurement + Ticket 03 derivation, and returning the 15-leaf proposal/omission breakdown, current personal values, exact `User Preferences` destination path, known winning `Project Config` overrides + any discovery `boundary_notices`, canonical `display` strings + exact numeric `user_preferences_patch`, and the destination+snapshot `if_match` precondition. Never echo user source Document prose into tool responses or handoff context.
     - Keep `update_target_values(scope="user", set=...)` as the **only** write surface, adding an additive `if_match` field (optional for existing callers, mandatory for calibration saves) bound to the exact `User Preferences` destination and preview snapshot (including the absent-file state). Validate `if_match` against the edit snapshot and at commit, serialize cooperating preference writers around compare-and-commit (explicitly noting that the server mutex alone does not cover separate CLI/MCP processes or arbitrary external editors, and never claiming atomic CAS against non-cooperating editors), and never log `if_match`. A mismatch requires a fresh preview and new approval (never rebasing the old patch).
     - Render canonical strings (`FormatFloatTarget` / `strconv.FormatInt`), preserve the exact numeric patch without rebuilding it from display text, and disable save on any path that cannot preserve exact values.
  3. **Provisional Offline Inline-First MCP App Card (`io.modelcontextprotocol/ui`):**
     - Embed `ui://sesame-street-reader/calibration-card.html` (`mimeType: "text/html;profile=mcp-app"`) via Go `embed.FS` with all assets inlined, `_meta.ui.csp` omitted (zero-network default CSP), `_meta.ui.prefersBorder: true`, and `inline`-first layout (`ResizeObserver` `ui/notifications/size-changed`, host CSS theme variables).
     - Carry identical canonical semantics in `structuredContent` and `content[0].text` without depending on `CallToolResult._meta`.
     - Feature-detect actual host capabilities (`hostCapabilities.serverTools` + host tool permission): preview or save directly from the card only when exposed and permitted; when direct tool calls are unavailable, the card may hand off minimal rating selections on explicit user action (never raw Document prose and never acting as save approval), falling back to native ask / structured chat.
     - Keep the entire desktop UI contract **provisional** until Ticket `06` records real-host evidence (host, version, platform, observed behavior).
  4. **Read-Only Measurement Consent & Folder Grant Enforcement:**
     - Calibration runs through the shared measurement pipeline under a strict read-only policy: zero setup prompts or Sidecar downloads under any `SESAME_MCP_AUTO_INSTALL` mode (`never`/`ask`/`always`); already-installed models run, missing models report `unavailable` with only an informational, non-triggering setup hint.
     - Enforce existing Folder Grant checks in code for every filesystem `path` and `context_directory`/`directory`; a denial stops that input and cannot be bypassed via shell or transposed into inline `text`. Accept validated inline Markdown supplied directly by the user (`<= 1 MiB`, UTF-8, no NUL) with zero project discovery unless an explicit directory is granted; if provenance is unclear, ask for a direct paste or authorized path rather than copying the file.
  5. **Shared Preview-Before-Save Contract, Failure Semantics & 4-Tier Progressive Enhancement:**
     - Across all 4 tiers (**Tier 1**: provisional MCP App card -> **Tier 2**: single-round flat read-only form elicitation gated by `supportsFormElicitation(req)`, scalar choices, no arrays, optional booleans only where verified -> **Tier 3**: host-native ask -> **Tier 4**: structured conversation), preserve identical semantics: always display the excerpt before asking for a rating, and always display the exact destination path, create/update/canonical-TOML-rewrite effect, canonical selected values & personal changes, grouped omitted-leaf reasons (`unavailable`/`insufficient_evidence`/`contradictory`), and known `Project Config` overrides + discovery `boundary_notices` before asking to save.
     - Offer the 3 explicit dispositions (**Save selected leaves to `User Preferences`**, **Use for this session only**, **Cancel**). A dismissed/unsupported UI may degrade with client-held observations; explicit **Cancel** ends the flow; declining Save never triggers another write route; no form choice or handoff authorizes a changed patch.
     - Distinguish definite pre-commit rejections/denials (**nothing was written**; old approval invalid after stale result) from disconnects, timeouts, or ambiguous transport failures (**outcome unknown** — report as unknown and offer read-only verification of current `User Preferences`; never silently retry the write or switch to the CLI).
  6. **Carried Review Flags (verbatim from Rounds 16–17):**
     - `high [TRAP-DOOR]`: This extends a public tool schema. Verify backward compatibility and test absent-to-created, stale or retargeted destinations, cooperating concurrent writes, and precision round-trips before release.
     - `medium [ASSUMPTION]`: Verify capability discovery, fallback, and explicit save on the specific desktop host, version, and platform before locking protocol details or claiming support.
     - `medium [ASSUMPTION]`: Ticket 06 must return observed behavior or a specific evidence gap, not just a proposed checklist. Flag any identified run-blocking operator action as high [MANUAL-PREREQ].
  7. **Downstream Ownership of the 3 Map Fog Areas (No Extra Standalone Decision Tickets):**
     - Real-host host/version/platform matrix & exact verification checklist -> outputs of **Ticket `06`** (spinning out a linked `task-hitl-manual-prereq` ticket only if Ticket `06` identifies a concrete run-blocking operator action; do not mark host evidence complete before it exists).
     - Calibration telemetry -> reuse existing MCP telemetry (`internal/mcpserver/telemetry.go`) under the fixed privacy boundary (zero Document prose, ratings, paths, or logged `if_match` preconditions), verified in the MCP implementation ticket.
     - Docs, plugin metadata, drift checks (`skills/drift_test.go`, `plugin_marketplace_test.go`, `docs_mcp_test.go`), and MCPB release-check wiring -> acceptance criteria of the affected implementation tickets, citing only desktop compatibility claims verified by Ticket `06`.
- **Options**: A. Approve this consolidated Ticket `05` resolution (`Status: approved`); B. Request specific revisions before approval (`Status: continue`).
- **Recommendation**: **A.** Every requirement of Ticket `05` and every constraint from Rounds `16` and `17` is faithfully captured and ready to unblock Ticket `06`.
- **Consequences**: Closes Ticket `05`, unblocks Ticket `06`, and locks the handoff contract into `/to-spec`.

### Q2
- **Question**: Do you approve the exact graph and glossary mutation payload for Ticket `05`: `new_tickets: []`, `graduated_fog: []`, `out_of_scope: []`, `invalidated_tickets: []`, and `glossary_delta: []`?
- **Options**: A. Approve all five empty mutation arrays (`Status: approved`), keeping the 3 Fog areas assigned to their single owners (`Ticket 06` and implementation ticket acceptance criteria) without adding standalone decision tickets, scope cuts, invalidations, or duplicate glossary entries; B. Propose a specific ticket, fog graduation, scope cut, invalidation, or glossary term before closing Ticket `05` (`Status: continue`).
- **Recommendation**: **A.** Matches Round 17 Q4 exactly and keeps the existing staged glossary terms (`Calibration Session`, `Calibration Evidence`, `Curated Sample`) and `CONTEXT.md` vocabulary clean.
- **Consequences**: Ticket graph stays at 6 tickets (`01`–`06`), with `06` immediately unblocked as the next frontier ticket.
```

#### Data-Round-ID 18 — Data Reply (`Data` -> `agent://Ticket05Worker`)

```markdown
Data-Round-ID: 18
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: A
- **Answer**: Approve Ticket 05 for handoff to Ticket 06 and `/to-spec`. Carry forward the opt-in, verified-host requirement for form elicitation, and enable Save or Session-only only with a nonempty selection. A calibration save must send and enforce `if_match`; an unsupported precondition, stale preview, or precision loss must never fall through to an unconditional write. The card and public calibration schemas remain provisional until verified; this approval is not a compatibility claim.
- **Rationale**: The resolution preserves one write authority, exact preview and consent, truthful unknown-outcome handling, and existing Folder Grants and setup boundaries. Retain the medium [ASSUMPTION] flag to verify discovery, fallback, and explicit save on the actual host/version/platform before locking protocol details.
- **Confidence**: high
- **Reopens if**: Ticket 06 cannot demonstrate at least one end-to-end interactive desktop flow, or implementation tests cannot preserve consent, precision, or freshness across supported cooperating writers.
- **Review Flag**: high [TRAP-DOOR]: This extends a public tool schema. Verify backward compatibility and test absent-to-created, stale or retargeted destinations, cooperating concurrent writes, and precision round-trips before release.

### Q2
- **Selection**: A
- **Answer**: Approve all five empty mutation arrays. Keep the observed host matrix and checklist with Ticket 06, and telemetry, documentation, drift, and release obligations with the affected implementation tickets. Record those owners without marking unverified host evidence complete.
- **Rationale**: No separate deliberation tickets or vocabulary changes are needed. Add a linked manual-prerequisite ticket only for a concrete operator action that blocks the run.
- **Confidence**: high
- **Reopens if**: Ticket 06 identifies a specific operator-only blocker, or the release or telemetry work uncovers a genuinely unresolved design decision.
- **Review Flag**: medium [ASSUMPTION]: Ticket 06 must return observed behavior or a specific evidence gap, not just a proposed checklist. Flag any identified run-blocking operator action as high [MANUAL-PREREQ].
```

<!-- BOUNDARY-END: ticket-05 -->

<!-- BOUNDARY-START: ticket-06 -->
### Boundary `ticket-06` — Ticket06Worker (Data-Round-ID 21, Data generation 1)

#### Data-Round-ID 21 — Worker Request (`Ticket06Worker` -> `agent://Data`)

```markdown
Data-Round-ID: 21
Caller-ID: Ticket06Worker
Phase: DecisionTicket
Checkpoint: Ticket 06 prototype verdict, wire-contract refinements, real-host verification gap, and closure approval
Context: Resolving HITL `prototype` Decision Ticket 06 (`Prototype the interactive desktop calibration card and preview-before-save flow`) under Delivery Posture `product-production`.

Sandboxed Prototype Artifacts (written strictly inside `.scratch/onboarding-preference-calibration/prototypes/06-desktop-calibration-card/`; zero tracked repo edits; zero desktop GUI apps launched or host configs mutated):
1. `.scratch/onboarding-preference-calibration/prototypes/06-desktop-calibration-card/calibration-card.html` — `54,107 B` (`956` lines; pure DOM-free `<script id="calibration-card-core">` is `23,398 B`; includes standalone double-click demo fixtures that activate only when `window.parent === window`). Offline single-file HTML5+CSS+JS MCP App card implementing SEP-1865 (`io.modelcontextprotocol/ui`, `protocolVersion: "2026-01-26"`) `postMessage` JSON-RPC 2.0 bridge (`ui/initialize` `inline`, `ui/notifications/initialized`, `ui/notifications/tool-result` strictly from `structuredContent` ignoring `_meta`, `ui/notifications/size-changed`, `tools/call`, `ui/update-model-context`, `ui/message`), strict data-only DOM rendering (zero `innerHTML` / unsafe sinks), zero external URLs or network calls (default zero-network CSP). Implements skippable Pure-Go-led First-Win orientation, Path 2 Curated Sample stepper (`hard_to_read` / `like_reading` / `too_easy` / `skip`) + Path 1 Document status summary, and Preview-before-Save (destination path, create/update & canonical TOML rewrite note, selectable canonical values, `if_match` freshness pill, winning Project Config overrides + Folder Grant boundary notices, 5 grouped omitted-leaf buckets with `unavailable` never `0`, stale-preview invalidation, unknown-outcome read-only verify state, and Save / Session-only / Cancel dispositions).
2. `.scratch/onboarding-preference-calibration/prototypes/06-desktop-calibration-card/verify_card.mjs` — Runnable Bun test harness executed EXCLUSIVELY via `run_prototype_sandbox.py` (`--check` exit `0`, Seatbelt write-confined & network-blocked, `bun 1.4.5`, macOS `27.2.0` `arm64`).
3. `.scratch/onboarding-preference-calibration/prototypes/06-desktop-calibration-card/host-verification-matrix.md` — Honest observed-vs-unverified desktop host matrix (`Claude Desktop` Chat/MCPB & Code Tab, `ChatGPT/Codex Desktop`, `VS Code`, `Oh My Pi`, `Pi`, plus `Cursor` portability note across macOS `arm64` and Windows `x64`) and step-by-step operator verification checklist.

Observed Sandboxed Execution Output (`ALL 9/9 CHECKS PASSED`):
- Static audit: PASS (`54,107 B`, `core=23,398 B`, 0 external URLs / `<script src>` / `<link stylesheet>` / `fetch` / `XHR` / `innerHTML` / `eval` patterns).
- Test A (full `serverTools` host): PASS (`ui/initialize` inline -> `_meta`-free `structuredContent` -> skip excluded -> `preview_calibration` -> `update_target_values(scope="user", set=..., if_match="etag-v1")`).
- Test B (degraded `serverTools: false` host): PASS (0 `tools/call`; explicit minimal handoff via `ui/update-model-context` + `ui/message`; `auto_save=false`, `save_approved=false`; injected sentinel prose `"SECRET_DOC_PROSE_NEVER_ECHO"` never leaked; Save hard-blocked).
- Test C (numeric precision round-trip): PASS (`0.00125` float, `18` int64 midpoint, `15.0` canonical float, `-0 -> "0.0"` preserved verbatim without display-text re-parsing).
- Test D (stale `if_match` mismatch): PASS (`if_match_mismatch` sets `previewStale=true`, blocks retry & unconditional fallback, requires fresh `preview_calibration` with `etag-v2`, never leaks `if_match` to chat).
- Test E (timeout / transport disconnect): PASS (`saveState="unknown"`, 0 blind retries, read-only `list_target_values` verification succeeds without writing).
- Test F (empty selection & Cancel): PASS (0 selected leaves disables both Save and Session-only with 0 `tools/call`; Cancel succeeds with 0 writes and 0 session override).
- Test G (grouped omitted taxonomy & overrides): PASS (all 5 omitted groups separated, `unavailable` never `0`, existing `User Preferences` and winning `Project Config` + boundary notices preserved).
- Test H (session-only posture): PASS (0 `update_target_values` calls, non-persistent `ui/update-model-context` with `saved_to_disk: false`, configured targets distinct).

### Q1
- **Question**: Should we adopt the four concrete wire-contract refinements surfaced while building the card prototype into the provisional MCP App specification for `/to-spec`?
  1. Explicitly declare `_meta.ui.visibility: ["model", "app"]` on `update_target_values` and `list_target_values` (so strict hosts permit in-card save and read-only post-timeout verification without relying on implicit defaults, while still enforcing host approval prompts on writes).
  2. Include a structured stale-precondition indicator (e.g., `structuredContent.code = "if_match_mismatch"` / `stale_preview: true`) alongside `"Nothing was written"` error text on `update_target_values` so cards deterministically invalidate stale previews without brittle substring parsing.
  3. Keep Path 1 user-pasted inline Markdown agent-driven into `preview_calibration` (never echoing raw Document prose into `start_calibration` or degraded card handoffs), while Path 1 Folder-Granted `path` Documents may iterate inside the card via `{ kind: "document_path", path, directory?, rating }`.
  4. When the user chooses **Use for this session only** inside the card, make zero disk writes and emit a concise non-persistent `ui/update-model-context` update (`saved_to_disk: false`, selected `targets`) when the host supports it so subsequent chat turns honor the live Reading Load Posture.
- **Options**: A. Adopt all four refinements into the provisional MCP App wire contract; B. Adopt only a subset (specify which to drop or adjust); C. Defer all four to implementation without recording them in `/to-spec`.
- **Recommendation**: Option A — every refinement closes a real state-machine gap exposed directly by coding and testing `calibration-card.html` (unknown-outcome recovery, deterministic stale invalidation, zero-prose-echo statelessness on Path 1 inline docs, and making Session-only actually observable to the chat agent without writing to disk).
- **Consequences**: Slightly tightens the provisional wire contract before `/to-spec` with zero new tools and zero ADR 0005 changes; remains fully reversible until real-host verification locks the contract.

### Q2
- **Question**: Ticket 06's prompt mentions "highlighted cognitive-load areas" and "iterative Target Value narrowing", whereas Ticket 04 explicitly locked neutral pre-rating framing (zero pre-rating scores, intended contrast roles, or evaluative hints). How should the card balance visual cues with neutrality?
- **Options**: A. Keep pre-rating sample excerpts strictly neutral data-only prose (zero metric scores, zero highlighted "good/bad" cues, zero evaluative hints) and surface concrete Target Value narrowing and per-leaf evidence/omission detail only after the reader rates and opens Preview (plus allowing Back-to-samples iteration to refine the preview); B. Add optional non-evaluative structural highlights (e.g., long sentences or list blocks) directly inside pre-rating excerpts.
- **Recommendation**: Option A — preserves Ticket 04's anti-anchoring invariant so readers judge genuine prose comfort rather than chasing highlighted spans, while still supporting iterative Target Value narrowing via Rate -> Preview -> Back-to-samples -> Re-preview.
- **Consequences**: Simpler, safer data-only DOM renderer (zero inline highlight span complexity and zero anchoring bias); easy to revisit after Peter inspects the card visually.

### Q3
- **Question**: Live desktop GUI verification inside real hosts (`Claude Desktop`, `ChatGPT/Codex Desktop`, `VS Code`, `Oh My Pi`, `Pi` on macOS `arm64` and Windows `x64`) cannot run unattended without operator action and requires the real Go MCP server implementation to exist. How should we track this real-host verification gap?
- **Options**: A. Keep the desktop MCP App contract explicitly **provisional**, attach a `high [MANUAL-PREREQ]` Review Flag (naming the exact run-blocking operator verification matrix & checklist in `host-verification-matrix.md`) plus the mandatory `high [ASSUMPTION]` Review Flag (visual aesthetics require Peter's eyes), record zero new Wayfinder decision tickets (`new_tickets: []`, `graduated_fog: []`), and fold the operator checklist into the `/to-spec` pre-release verification gate so compatibility claims stay blocked until observed real-host evidence is logged after the Go server tools are built; B. Spin out a separate `task-hitl-manual-prereq` Wayfinder Decision Ticket now (graduating the `Real-host desktop verification matrix and manual prerequisite checks` fog item) before `/to-spec`.
- **Recommendation**: Option A — the Go calibration tools (`start_calibration`, `preview_calibration`, `update_target_values(if_match)`, `ui://` resource) do not exist in tracked code yet, so an extra Wayfinder planning ticket cannot run real hosts either and would only duplicate the exact checklist and `high [MANUAL-PREREQ]` flag already produced here. Folding the checklist into `/to-spec` as a hard pre-release gate keeps the desktop contract honestly provisional without blocking spec/ticket planning.
- **Consequences**: Unblocks `/to-spec` zero-pause with an explicit working assumption, concrete `Reopens if` trigger, and hard compatibility-claim gate; no premature desktop support claims are permitted.

### Q4
- **Question**: Do you approve closing Ticket `06` with the sandboxed prototype artifacts (`calibration-card.html`, `verify_card.mjs`, `host-verification-matrix.md`), observed 9/9 sandboxed test results, provisional contract posture, mandatory review flags (`high [ASSUMPTION]` visual aesthetics require Peter's eyes; `high [MANUAL-PREREQ]` live real-host verification on macOS `arm64` and Windows `x64` before claiming desktop UI compatibility or freezing provisional wire details), and graph/glossary proposals (`new_tickets: []`, `graduated_fog: []`, `out_of_scope: []`, `invalidated_tickets: []`, `glossary_delta: []`)?
- **Options**: A. Approve and close Ticket `06` (`Status: approved`); B. Request specific revisions in another round (`Status: continue`).
- **Recommendation**: Option A — all sandboxed protocol, precision, security/CSP, degraded-host, stale-`if_match`, unknown-outcome, and empty-selection invariants are verified in code, and unverified real-host GUI and visual-aesthetics gaps are surfaced honestly with mandatory high review flags.
- **Consequences**: Completes the Wayfinder frontier (`Tickets 01–06`) cleanly so Main can advance to `/to-spec` with full provisional-contract guardrails.
```

#### Data-Round-ID 21 — Data Reply (`Data` -> `agent://Ticket06Worker`)

```markdown
Data-Round-ID: 21
Delivery-Posture: product-production
Status: approved

### Q1
- **Selection**: B
- **Answer**: Carry forward a provisional explicit app visibility declaration for `update_target_values` without granting authority, one structured stale-precondition code alongside the safe error text, the split between agent-carried direct paste and granted file paths, and the no-write session-only handoff. Do not adopt the prototype’s `list_target_values({})` verification call or expand its app exposure for that purpose: verify the exact personal snapshot through the read-only calibration preview, not a project's effective targets. If a host cannot deliver the selected override to the chat, offer an explicit no-write handoff and do not claim it was applied.
- **Rationale**: The mock accepted a request the existing Go handler rejects: `list_target_values` requires a granted path and returns the effective cascade, which can mask personal values. Only an acknowledged write is success; only a definite pre-commit refusal means nothing was written. A missing, malformed, or ambiguous save response stays unknown and permits read-only verification, never a retry or project/CLI fallback.
- **Confidence**: high
- **Reopens if**: A real host cannot expose the permitted user-scoped write, preserve a machine-readable stale refusal, or verify the personal snapshot without widening grants.
- **Review Flag**: high [TRAP-DOOR]: Carry Ticket 05’s public schema flag. Verify the additive precondition and structured error with old callers and real host permissions before release.

### Q2
- **Selection**: A
- **Answer**: Keep pre-rating excerpts neutral: no scores, highlighted load cues, or implied correct rating. Reveal evidence and proposed Target Values only after rating; allow back-to-samples and re-preview without carrying over save approval for a changed patch.
- **Rationale**: Ticket 04 already settles pre-rating neutrality. Iteration belongs after the reader’s judgment, not inside the excerpt they are being asked to judge.
- **Confidence**: high
- **Reopens if**: Human observation shows readers cannot understand the task with neutral labels and plain controls alone.
- **Review Flag**: none

### Q3
- **Selection**: A
- **Answer**: Carry the matrix and operator checklist into `/to-spec` as a pre-release gate; do not create another Wayfinder decision ticket or block specification on the unbuilt server. With the candidate binary and isolated preferences, verify at least one real desktop interactive flow end to end, and record exact host, version, platform, and behavior for each claimed macOS arm64 or Windows x64 path. Keep any unverified host/tier unclaimed and the wire details provisional. Use a valid fixture, such as `cogload-preferences.toml` with a `[targets]` table, for the Project Config override check.
- **Rationale**: The checklist is actionable once the candidate exists; a separate planning ticket cannot produce real-host evidence now. A sandboxed bridge cannot establish GUI mounting, actual CSP, approval prompts, or TOML persistence.
- **Confidence**: high
- **Reopens if**: No real desktop route completes preview and explicit save, or a required host cannot be tested without an additional concrete operator action.
- **Review Flag**: high [MANUAL-PREREQ]: After implementation, an operator must execute `host-verification-matrix.md` against the candidate in real desktop hosts, using isolated preferences, before desktop compatibility claims or final wire approval.

### Q4
- **Selection**: A
- **Answer**: Close Ticket 06 with the sandbox artifacts as design evidence, the Q1 corrections for production, and all five graph/glossary arrays empty. Record the worker-observed 9/9 as sandbox harness checks only. Carry both the real-host gate and Peter’s visual review into the Epic; do not ship the prototype shell or demo fixtures.
- **Rationale**: The prototype settles enough state transitions to specify implementation. Its mock tool responses cannot verify the real Go server, actual iframe behavior, filesystem writes, or human usability.
- **Confidence**: high
- **Reopens if**: Live host evidence or visual review contradicts the assumed card interaction or fallback.
- **Review Flag**: high [ASSUMPTION]: Visual quality and scannability remain unverified. Peter must inspect the card in a real host in light and dark modes before the visual design is accepted.
```

<!-- BOUNDARY-END: ticket-06 -->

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

- **[ROLLOVER]** Proactive context rollover from `Data` (generation 1, 67 requests, 189,260 tokens) to `Data2` (generation 2) before Step 5 (`/to-tickets`); monotonic `Data-Round-ID`s continue at `29`.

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

<!-- BOUNDARY: beads-filing (Main-owned, no Data Q&A) -->
- **[BEADS-HANDOFF COMPLETE]** Filed Epics: `ssr-ew1` (epic-1: Calibration engine, corpus, and safe preference writes), `ssr-ar1` (epic-2: MCP calibration tools, desktop card, and bundled skill). Children: `ssr-ew1.1` (epic-1/slice-1), `ssr-ew1.2` (epic-1/slice-2), `ssr-ew1.3` (epic-1/slice-3), `ssr-ar1.1` (epic-2/slice-1), `ssr-ar1.2` (epic-2/slice-2), `ssr-ar1.3` (epic-2/slice-3). All 6 DAG edges wired; `bd dep cycles` clean; `bd lint` clean (8 issues, 0 warnings); `kandev:ready` verified on both top-level Epics and absent on all 6 children. `bd dolt push` NOT run.
