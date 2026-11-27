# Annotated Examples & Real `cogload` Deltas

These examples come from iterating on a real multi-team technical delivery plan (Microsoft Teams integration for Stack Internal) and adapting it across personas. They illustrate two core patterns:

1. **Fact-preserving cognitive-load reduction** (and how to avoid the *bullet-packing trap*).
2. **Audience Persona adaptation** (how scope and framing shift for CPTO, PMM, and Support readers).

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
