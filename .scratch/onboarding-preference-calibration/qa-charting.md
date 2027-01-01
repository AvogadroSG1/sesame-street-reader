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
