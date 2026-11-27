# Cognitive Load Rewrite Report

- **Source:** `testdata/l2sca/02-database-failover-incident.md`
- **Revised output:** `revised.md`
- **Mode:** Fact-preserving load reduction
- **Reader Profile:** **Low-bandwidth / scannable** posture for an **Engineering / postmortem** audience (zero technical facts, timelines, or action items dropped)
- **Vocabulary Sets active:** `engineering` (`built-in/engineering.toml`, 24 immutable terms, 7 identifiers)

## Before / After Cognitive Load Delta

All 11 Cognitive Load Metrics were measured with `sesame-street-reader cogload --json` (spaCy and GLiNER both available).

| Metric | Before | After | Delta | Notes |
| --- | ---: | ---: | ---: | --- |
| **Words / Sentences** | 390 / 21 | 332 / 32 | -58 / +11 | Shorter, one-thought sentences |
| **Mean Sentence Length (MSL)** | 18.57 | 10.38 | **-8.19** (-44%) | Cut compound clauses into standalone sentences |
| **Flesch-Kincaid Grade** | 9.81 | 7.60 | **-2.21** | Easier to parse under fatigue |
| **Max Sentence Length** | 31 words | 16 words | **-15 words** (-48%) | Eliminated the 31-word timeline bottleneck |
| **Paragraph Length (mean / max)** | 78.0 / 102 words | 14.4 / 33 words | **-63.6 / -69 words** | Replaced 5 walls of prose with headed sections and short bullets |
| **MTLD (Lexical Diversity)** | 92.61 | 96.20 | +3.59 | Slight uptick from cutting 58 filler words while keeping all domain terms |
| **Nominalization Density** | 1.54% (6) | 0.30% (1) | **-1.24 pp** (-83%) | Removed `action`, `promotion`, `decision`; kept `operations review` |
| **Mean T-Unit Length (MLTU)** | 15.60 | 10.38 | **-5.22** (-33%) | One independent clause per sentence |
| **Clauses per T-Unit (mean / max)** | 2.00 / 4 | 1.34 / 3 | **-0.66 / -1** | Flattened nested subordination |
| **Requirement / Action Density (mean / max)** | 1.90 / 4 | 1.31 / 3 | **-0.59 / -1** | Separated stacked obligations and events |
| **List-as-Prose** | 0 (0 / 0) | 0 (0 / 0) | 0 | Avoided the bullet-packing trap; no inline enumerations introduced |
| **Entity / Layer Churn (mean / max entities)** | 2.60 / 4 | 0.30 / 2 | **-2.30 / -2** | Isolated each system/actor into its own short Prose Block |
| **Entity / Layer Churn (transitions / rate)** | 7 / 1.00 | 0 / `too short` | **-7** | Blocks are now short enough that cross-entity ping-ponging is eliminated (`transition_status: "too short"`) |

## What Changed

- **Added scannable hierarchy:** Broke the 5 unheaded paragraphs into `Summary and Impact`, `Timeline`, `Root Causes` (with two numbered subsections), and `Follow-Up Plan`.
- **De-packed the timeline and action items:** Gave each timestamp (`18:02`, `18:04`, `18:05`, `After 18:05`) and each of the three follow-up items its own list entry with short, complete sentences ending in periods.
- **Reduced nominalizations and nested clauses:** Replaced nominalized phrasing (`started the promotion`, `match that decision`, `follow-up actions`) with direct verbs and nouns (`started the failover`, `match that limit`, `follow-up item`).

## Trade-Offs Preserved

- **Zero dropped facts:** Every timestamp, duration (4 minutes, 90 seconds, two days, two years earlier, following week, every quarter), quantity (~300 orders), root cause, shipped fix (shorter connection lifetime + health check on every checkout), and closure condition (progress at next operations review; close only when all three items are verified in production) is intact.
- **Preserved `operations review`:** Left "operations review" unchanged because it is a specific recurring meeting name, accounting for the single remaining nominalization (`operation`, 0.30%).
- **Minor MTLD uptick (92.61 → 96.20):** Removing 58 connective/filler words increased the ratio of unique technical terms per word slightly. We stopped after two passes rather than padding or artificially repeating words just to chase MTLD.

## Optional Vocabulary Set Suggestions

If your team writes incident reviews regularly, you could add a repo-level Vocabulary Set under `.sesame-street-reader/vocabulary/` (for example, `incidents.toml`) with:

- **`immutable`:** `"operations review"` (so the meeting name is not counted as a nominalization).
- **`[entities]`:** `"order service"`, `"cluster manager"`, `"connection pool"`, `"monitoring system"`, `"replication lag alert"`, `"support team"` (for consistent entity tracking across postmortems).
