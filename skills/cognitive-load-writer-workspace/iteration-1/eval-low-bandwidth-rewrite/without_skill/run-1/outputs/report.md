# Cognitive Load Rewrite Report

**Input:** `testdata/l2sca/02-database-failover-incident.md` (unmodified)  
**Revised Output:** `skills/cognitive-load-writer-workspace/iteration-1/eval-low-bandwidth-rewrite/without_skill/outputs/revised.md`  
**Tool:** `sesame-street-reader cogload`

## What Changed

To make the incident review easy to scan and process before a postmortem without dropping any technical facts, timelines, or action items, the rewrite applies four targeted changes:

1. **Clear section hierarchy:** Replaced a single untitled five-paragraph wall of text with scannable headings (`Summary`, `Timeline`, `Root Causes` with two numbered sub-causes, `Fix Already Shipped`, and `Follow-Up Plan`).
2. **Scannable lists for sequence and actions:** Converted the narrative timeline into bold timestamped bullets (`18:02`, `18:04`, `18:05`, `After 18:05`) and turned the three follow-up items into a numbered list with bold lead-ins.
3. **Shorter, flatter sentences:** Broke long multi-clause sentences (up to 31 words and 4 clauses) into direct, single-idea sentences (max 17 words, max 2 clauses per T-unit).
4. **Active verbs and consistent terminology:** Replaced nominalizations (`promotion`, `decision`, `action`) with concrete verbs and kept system terms consistent (`primary node`, `connection pool`, `order service`, `failover`), reducing both lexical churn and entity transitions per block.

## Cognitive Load Metric Comparison

| Metric | Original | Revised | Change |
| --- | ---: | ---: | --- |
| **Words / Sentences** | 390 / 21 | 346 / 34 | -44 words, +13 sentences |
| **Sections** | 1 (untitled) | 8 | +7 structured headings |
| **Mean Sentence Length** | 18.57 | 10.18 | **-8.39 (-45.2%)** |
| **Flesch-Kincaid Grade Level** | 9.81 | 7.15 | **-2.66 grades (-27.1%)** |
| **Max Sentence Length** | 31 | 17 | **-14 words (-45.2%)** |
| **Paragraph Length (mean / max)** | 78.00 / 102 | 23.07 / 42 | **-54.93 mean (-70.4%) / -60 max** |
| **MTLD (Lexical Diversity)** | 92.61 | 91.66 | **-0.95 (-1.0%)** |
| **Nominalization Density** | 1.54 (6/390) | 0.29 (1/346) | **-1.25 pp (-81.2%)** |
| **Mean T-Unit Length** | 15.60 | 10.09 | **-5.51 (-35.3%)** |
| **Clauses per T-Unit (mean / max)** | 2.00 / 4 | 1.35 / 2 | **-0.65 mean (-32.5%) / -2 max** |
| **Requirement / Action Density (mean / max)** | 1.90 / 4 | 1.26 / 3 | **-0.64 mean (-33.7%) / -1 max** |
| **List-as-Prose / Enumeration Density** | 0.00 | 0.00 | **0.00 (no regressions)** |
| **Entity / Layer Churn (mean entities / rate)** | 2.60 / 1.00 (7 transitions, max 4) | 0.60 / 1.00 (1 transition, max 2) | **-2.00 mean entities (-76.9%), -6 transitions (-85.7%)** |

## Fact-Preservation Check

All original facts, timestamps, root causes, and action items remain intact:

- **Impact:** Evening of the 14th; primary node lost network connection for ~4 minutes; automated failover promoted a replica ~90 seconds behind; acknowledged order writes in that window were lost; support spent two days manually reconciling ~300 orders.
- **Timeline:** `18:02` monitoring flagged rising order-service connection errors; `18:04` cluster manager judged primary unhealthy and started failover; `18:05` new primary accepted writes; post-`18:05` app kept connections open to the old primary for several minutes because the pool checked health only on request failure, returning database outage errors.
- **Root causes:** (1) Failover worked as designed, but asynchronous replication (configured for write latency) had no documented acceptable data-loss limit, no conscious current-team trade-off, and a replication lag alert silenced two years earlier due to alert fatigue; (2) connection pool reused old-primary sessions that returned stale reads until timeout, showing already-cancelled orders to customers refreshing order history.
- **Shipped fix:** Shorter connection lifetime and a health check on every checkout, shipped the following week.
- **Follow-up plan & closure:** Named owner and due date on all three items—(1) agree with finance on acceptable order data loss and align replication, (2) restore the lag alert to page only when lag would exceed that limit, (3) rehearse failover quarterly in staging—plus progress reporting at the next operations review and closure only after production verification of all three items.
