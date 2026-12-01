# Annotated Examples & Real `cogload` Deltas

These examples come from iterating on real technical plans, comparisons, and control-flow specifications. They illustrate four core patterns:

1. **Fact-preserving cognitive-load reduction** (and how to avoid the *bullet-packing trap*).
2. **Audience Persona adaptation** (how scope and framing shift for CPTO, PMM, and Support readers).
3. **Converting prose comparisons into a Markdown table** (the *3×3 rule* and exposing missing side-by-side evaluations).
4. **Converting diagrammable prose into a Mermaid diagram + framing prose** (dual-coding without losing constraints, and reading the `0.5` section attenuation honestly).

---

## Part 1: Fact-Preserving Progression (`always_bad` → `better_still_dense` → `good`)

All three versions preserve the same ~2,150 words of technical requirements. Measuring all three with `sesame-street-reader cogload --json` shows why visual formatting alone is not enough:

| Metric | `always_bad` | `better_still_dense` | `good` | What Happened |
| --- | ---: | ---: | ---: | --- |
| Words / Sentences | 2,224 / 150 | 2,086 / 102 | 2,150 / 176 | `better_still_dense` merged sentences inside bullets (`150 → 102`), then `good` split them back into crisp sentences (`176`). |
| Mean Sentence Length (MSL) | 14.83 | **20.45** *(worse)* | **12.22** | Semicolon-joined bullets spiked MSL by +38%; real periods brought it down. |
| Flesch-Kincaid Grade | 13.96 | **16.65** *(worse)* | **13.06** | Longer bullet sentences drove reading grade up nearly 3 full grades. |
| Max Sentence Length | 33 | **40** *(worse)* | **32** | One packed bullet became longer than any paragraph sentence in `always_bad`. |
| Mean T-Unit Length (MLTU) | 14.06 | **17.33** *(worse)* | **12.23** | Grammatical weight per T-unit rose in `better_still_dense`, then dropped below baseline in `good`. |
| Clauses per T-Unit | 1.15 | 1.17 | **1.14** | Slight improvement once stacked clauses were unpacked. |
| Nominalization Density | 7.96% | 8.39% | 8.19% | Technical domain nouns stayed roughly steady (many are fixed domain concepts). |
| Paragraph Length (mean / max) | 67.39 / **186** | 21.07 / 57 | **17.62** / 62 | Breaking walls of text worked immediately in both revisions. |
| MTLD (Lexical Diversity) | 100.37 | 94.42 | **83.86** | Repeating consistent Canonical Preferred Terms lowered vocabulary scatter. |
| Req / Action Density (mean / max) | 1.31 / 5 | 1.23 / **6** *(worse)* | **1.14 / 4** | Packing multiple obligations into one bullet raised the single-sentence peak to 6 actions. |
| List-as-Prose (% sentences) | 32.67% | **41.18%** *(worse)* | **26.70%** | Fewer total sentences with inline lists still inside them drove the percentage up in `better_still_dense`. |
| Entity / Layer Churn (mean ent / max / trans / rate) | **6.36 / 25 / 68 / 0.99** | 1.92 / 9 / 1 / 1.00 | **1.80 / 10 / 14 / 0.81** | Grouping blocks by owning layer/entity slashed context switching per block. |

### Concrete Excerpt Comparison

**Before (`always_bad` — wall of text, high Entity Churn, stacked obligations):**
> **Trust Layer — routing and identity.** Extend Notification Router to select an active Teams binding and the user's chosen or available channel. Replace Slack-only state fields and persona lookup with platform-qualified targets and a tenant-scoped Entra-user-to-Persona mapping built from Knowledge Layer’s canonical Entra user ID observations. Resolve proactive recipients by Entra or Teams user ID, never email or UPN. Consume Knowledge Layer’s personal and team app installation state, and track selected channel membership; proactive direct messages require personal app access, and channel messages require team installation. If automatic installation is required, request TeamsAppInstallation.ReadWriteSelfForUser.All and/or TeamsAppInstallation.ReadWriteSelfForTeam.All, add webApplicationInfo to the manifest, publish to the customer organization catalog or Teams Store, and obtain separate admin consent.

**Intermediate trap (`better_still_dense` — shorter blocks, but packed semicolon bullets):**
> - **Platform-qualified identity:** Replace Slack-only state fields and persona lookup with platform-qualified targets and a tenant-scoped Entra-user-to-Persona mapping built from Knowledge Layer's canonical Entra user ID observations; resolve proactive recipients by Entra or Teams user ID, never email or UPN
> - **Optional auto-install permissions:** If automatic installation is needed, request `TeamsAppInstallation.ReadWriteSelfForUser.All` and/or `TeamsAppInstallation.ReadWriteSelfForTeam.All`, add `webApplicationInfo` to the manifest, publish to the customer org catalog or Teams Store, and get separate admin consent

*Why `cogload` flags this:* Visual scanning improved, but each bullet is a 35–40 word sentence with multiple obligations and inline lists.

**After (`good` — same facts, one obligation per sentence, real periods, lower working-memory load):**
> - Extend Notification Router to select an active Teams binding and the user's chosen or available channel.
> - Replace Slack-only state fields and persona lookup with platform-qualified targets.
> - Build a tenant-scoped Entra-user-to-Persona mapping from Knowledge Layer's canonical Entra user ID observations.
> - Resolve proactive recipients by Entra user ID or Teams user ID. Never resolve proactive recipients by email or UPN.
> - Read Knowledge Layer's personal and team app installation state and track selected channel membership. Proactive direct messages require personal app access. Proactive channel messages require team installation.
> - If automatic installation is needed, request `TeamsAppInstallation.ReadWriteSelfForUser.All` and/or `TeamsAppInstallation.ReadWriteSelfForTeam.All`.
> - For automatic installation, add `webApplicationInfo` to the manifest, publish to the customer organization catalog or Teams Store, and obtain separate admin consent.

*Why this works:* Zero requirements were dropped, code identifiers stay in Code Spans, every sentence ends cleanly, and the reader can evaluate one invariant at a time.

---

## Part 2: Audience Persona Adaptations

Starting from the exact same source plan (~2,200 words), adapting for three different **Audience Personas** reshapes both scope and metric profile:

| Metric | Engineering (`good`) | Executive (`ctpo`) | Product Marketing (`pmm`) | Support (`support`) |
| --- | ---: | ---: | ---: | ---: |
| Words | 2,150 | 315 (-85%) | 223 (-90%) | 535 (-75%) |
| Mean Sentence Length | 12.22 | 16.58 | 13.12 | 12.16 |
| Flesch-Kincaid Grade | 13.06 | 14.75 | 14.49 | 12.64 |
| Paragraph Length (mean / max) | 17.62 / 62 | 18.53 / 54 | 13.94 / 40 | 12.44 / 34 |
| Req / Action Density | 1.14 | 1.16 | **0.71** | 1.14 |
| List-as-Prose (% sentences) | 26.70% | 47.37% | **5.88%** | 27.27% |
| Entity Churn (mean ent / trans) | 1.80 / 14 | 2.06 / 2 | **0.94 / 1** | **0.86 / 0** |

### How Framing Shifts by Persona

- **CPTO Brief (`ctpo`)**: Organizes into *Executive Takeaway*, *Ownership & Operating Model*, *Decisions Needed Before / During Build*, and *Key Risks & Launch Gates*. Keeps cross-layer accountability and open decisions; omits API/handler mechanics.
- **PMM Brief (`pmm`)**: Organizes into *Product Positioning & Launch Summary*, *What Customers Get in Release 1*, *Slack Parity vs. Non-Gates*, and *Open Scope Decisions & Guardrails for Messaging*. Drops internal architecture so Action Density (`0.71`) and List-as-Prose (`5.88%`) stay low and customer-facing claims stay crisp.
- **Support Runbook & Triage Guide (`support`)**: Organizes into *Current Rollout State & Feature Gates*, *Common Failure Modes & What to Check*, and *Ownership & Escalation Paths*. Retains concrete flags (`msteams_enabled`, `Hangfire:MicrosoftTeams:Enabled`) and error codes (`403`, `429`) while achieving `0` Entity Churn transitions and `12.44` words/block for fast incident triage.

---

## Part 3: Prose Comparisons → Markdown Table (the 3×3 Rule)

When a paragraph compares **3+ options across 3+ recurring criteria**, running prose forces the reader to build a mental grid—and hides where options were compared unevenly.

**Before (narrative prose comparison — mental tracking + hidden gaps):**
> We believe that we are looking at Rootly for its good AI integrations, simple UI interface, great Slack integrations, even if its process is clunky. Even if Datadog can do AI integrations, and have good APM and OTEL metric collection it doesn't outweigh the costs. Finally, we could try to use PagerDuty, they are great at UI, Slack, and Process; their AI integrations aren't good but they do have a great display for on-call rotations.

**After (framing sentence + Markdown table — scannable side-by-side, gaps exposed):**
> We are evaluating three incident-management tools across our core criteria:
>
> | Tool | AI Integrations | UI | Slack | Process | Notable Extras / Notes |
> | --- | --- | --- | --- | --- | --- |
> | **Rootly** | Good | Simple | Great | Clunky | Not stated |
> | **Datadog** | Supported | Not stated | Not stated | Not stated | Good APM and OTEL metric collection; cost outweighs benefits |
> | **PagerDuty** | Not good | Great | Great | Great | Great display for on-call rotations |

### Real `cogload` Delta

| Metric | Before (Prose) | After (Framing + Table) | What Happened |
| --- | ---: | ---: | --- |
| Prose Words / Sentences | 75 / 3 | 10 / 1 | Structured cells move out of Prose Blocks into a scannable Markdown table. |
| Mean Sentence Length (MSL) | 25.00 | **10.00** | Only the crisp framing sentence remains in prose. |
| Paragraph Length (words) | 75 | **10** | Eliminates the 75-word comparison block. |
| List-as-Prose (% sentences) | 33.33% | **0.00%** | Removes the inline 3-item list (*"UI, Slack, and Process"*). |
| Entity / Layer Churn (distinct / trans / rate) | **7 / 2 / 1.00** | **1 / 0 / `too short`** | Stops bouncing across tools and criteria inside one Prose Block. |
| Prose Comparison & Pseudo-Table Density | 0.00 (`0` tables, `1` table-free section) | 0.00 (`1` table, `0` table-free sections) | Narrative connectors (*"even if"*, *"but"*, *"finally"*) scored `0` on `prose_comparison` even though the prose was a clear 3×3 pseudo-table—showing why the editorial 3×3 rule complements the quantitative score. |

> **Reading this delta honestly:** Because Markdown tables are excluded from **Prose Blocks**, the "After" column measures only the 10-word framing sentence (`75 → 10` words). The drops in MSL, Paragraph Length, List-as-Prose, and Entity / Layer Churn reflect moving the comparison matrix out of measured prose rather than simply rewriting shorter sentences, and `prose_comparison` reads `0.00` both before and after. The real payoff here is visual side-by-side scannability and surfacing the `Not stated` gaps below.

### What the Table Exposes (Report in Step 4)

Without inventing any facts, the table makes asymmetric coverage obvious at a glance:
- **Missing cells on recurring criteria:** **Datadog** has no stated evaluation for **UI**, **Slack**, or **Process**.
- **One-off criteria (grouped in `Notable Extras / Notes`):** **Cost** and **APM / OTEL metrics** appear only for Datadog, and **on-call rotations** only for PagerDuty—flag these for the author in case any should be promoted to a full comparison column across all three tools.

---

## Part 4: Diagrammable Prose → Mermaid Diagram + Framing Prose

When a diagram-free `Section` packs nested conditionals, retry loops, and explicit fallbacks into running prose, `cogload` flags **Diagrammable Prose Density** (here dominated by `control_flow_units`, which maps to `flowchart TD`).

**Before (dense control-flow prose — 73 words in 2 sentences, 0 diagrams):**
> ## Token Refresh Policy
>
> If the access token is expired and the session is still active, the API Gateway refreshes it with the Auth Service unless the revocation flag is set, in which case the API Gateway returns 401 and clears the session cookie. If the refresh request fails with a 5xx error, the API Gateway retries up to 3 times with exponential backoff until a response succeeds; otherwise, the API Gateway redirects the browser to login.

**After (dual-coded Mermaid `flowchart TD` + framing sentence + crisp invariant bullets):**
> ## Token Refresh Policy
>
> When an expired access token arrives on an active session, the API Gateway follows this refresh flow:
>
> ```mermaid
> flowchart TD
>     Expired["Expired access token\n(active session)"] --> Revoked{"Revocation flag set?"}
>     Revoked -->|Yes| Clear["Return 401 and\nclear session cookie"]
>     Revoked -->|No| Refresh["Request token refresh\nfrom Auth Service"]
>     Refresh --> Result{"Refresh outcome"}
>     Result -->|Success| Continue["Continue request"]
>     Result -->|5xx error| Retry{"Retries < 3?"}
>     Retry -->|Yes| Backoff["Wait (exponential backoff)"] --> Refresh
>     Retry -->|No| Login["Redirect browser to login"]
>     Result -->|Other error| Login
> ```
>
> Key constraints preserved by this flow:
>
> - If the revocation flag is set, immediately return `401` and clear the session cookie without attempting a refresh.
> - Only `5xx` refresh errors trigger retries (up to 3 attempts with exponential backoff).
> - Any non-`5xx` refresh failure or exhausted retry budget redirects the browser to login.

### Real `cogload` Delta

| Metric | Before (Prose Only) | After (Mermaid + Framing Prose) | What Happened |
| --- | ---: | ---: | --- |
| Prose Words / Sentences | 73 / 2 | 67 / 5 | Nearly identical prose word count, split into one clear invariant per sentence. |
| Mean Sentence Length (MSL) | 36.50 | **13.40** | Untangled 33–40 word conditional chains into scannable sentences. |
| Flesch-Kincaid Grade | 17.69 | **10.24** | Dropped 7+ grade levels without dropping a single technical constraint. |
| Max Sentence Length | 40 | **18** | Cut the longest runaway conditional sentence by more than half. |
| Mean T-Unit Length (MLTU) | 24.33 | **15.25** | Removed nested `if ... unless ... in which case` clause stacking. |
| Clauses per T-Unit | 3.00 | **1.50** | Halved finite clause embedding per T-unit. |
| Paragraph Length (mean) | 73.00 | **13.40** | Replaced one dense block with a framing lead-in and three focused bullets. |
| Req / Action Density | 4.00 | **1.40** | Dropped from 4 obligations per sentence to crisp single-obligation checks. |
| Diagrammable Prose (`raw_score` / `score` / density) | 7.50 / 7.50 / **10.27** (`CF: 7`, `0` diagrams) | **2.50 / 1.25 / 1.87** (`CF: 2`, `1` diagram) | Both genuine prose simplification (`raw_score` `7.50 → 2.50`) and the Section's `0.5` diagram factor (`2.50 → 1.25`). |

> **Reading this delta honestly:** Look at `raw_score` and `score` separately. Moving the nested decision tree into the Mermaid `flowchart TD` and keeping single-invariant bullets genuinely simplified the prose (`raw_score` `7.50 → 2.50`, `CF` units `7 → 2`) while keeping prose length nearly constant (`73 → 67` words, so the drop is not a Word-denominator artifact). Placing the Mermaid fence in the same flat `Section` (`diagrams: 0 → 1`) then applied the mechanical `0.5` attenuation factor (`2.50 → 1.25`, density `1.87`). Always disclose validation status alongside the delta — here `mermaid_validate.py` verified valid `flowchart` syntax, while visual layout rendering remains unverified unless `mmdc` or a live renderer inspects the output.
