# Annotated Examples & Real `cogload` Deltas

These examples come from iterating on a real multi-team technical delivery plan (Microsoft Teams integration for Stack Internal) and adapting it across personas. They illustrate two core patterns:

1. **Fact-preserving cognitive-load reduction** (and how to avoid the *bullet-packing trap*).
2. **Audience Persona adaptation** (how scope and framing shift for CPTO, PMM, and Support readers).
3. **Converting prose comparisons into a Markdown table** (the *3×3 rule* and exposing missing side-by-side evaluations).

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
