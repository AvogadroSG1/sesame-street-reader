# Executive Brief: Billing Monolith Decomposition

**Prepared for:** CPTO — Thursday Leadership Sync  
**Source:** Architecture Decision Record (`testdata/l2sca/01-architecture-decision.md`)

---

## Bottom Line

Last spring, the platform group proposed splitting our 6-year-old billing monolith (invoicing, tax handling, payment retries) into services. Rather than maintaining the status quo or attempting a full rewrite, leadership chose a **Year-1 bounded bet: extract only the payment path**—the highest-incident area—to validate service boundaries under real traffic.

Extraction exposed heavier-than-expected data coupling and required **two months** to build a compatibility layer. The architecture does **not** make the system simpler; it trades simplicity for team deployment autonomy. Any further extraction is gated on a **12-month review** across three delivery and reliability metrics.

**Focus for Thursday:** Confirm named owners (not specified in the ADR), lock in pass/fail thresholds for the 12-month gate, and align on operational risk posture.

---

## 1. Ownership & Accountability

**Core Policy Guardrail:** No service may be extracted unless a named owner agrees to carry the pager for it. Without clear ownership, extracted services become an unowned "second monolith" nobody understands.

| Scope | What the ADR Establishes | Gap to Close Thursday |
| --- | --- | --- |
| **Initiative Proposal** | Originated by the **platform group** last spring. | Confirm executive sponsor for the 12-month review. |
| **Payment Service** | Extracted for Year 1; must have a pager-carrying owner under policy. | Name the accountable team/owner and confirm on-call health. |
| **Compatibility Layer** | Built over 2 months so legacy code and the new service agree on shared records and field meanings. | Confirm who owns ongoing maintenance and eventual retirement. |
| **Cross-Service Reporting** | Separate service databases break direct SQL joins; requires an **event stream + read model** (two legacy reporting jobs read payment tables directly). | Confirm owner for event stream/read model and legacy job migration. |
| **Remaining Monolith (Invoicing, Tax)** | Kept intact for Year 1; extraction deferred. | Confirm interim ownership and future on-call capacity before any Phase 2 split. |

---

## 2. Open Decisions

1. **Go / No-Go on Phase 2 Extractions (Invoicing & Tax Handling)**
   - **Gate:** Deferred until the 12-month review completes.
   - **Rule:** If the three review metrics do not move in the right direction, revisit scope before extracting anything else.
2. **Success Criteria & Baselines for the 12-Month Review**
   - The ADR defines *what* to measure, but **not** baselines, targets, or reporting ownership:
     - **Lead time** for changes in the billing area
     - **Cross-boundary incidents** (count of incidents spanning service boundaries)
     - **Cross-team release blocks** (how often teams report being blocked by another team's release)
   - **Decision needed:** Agree on baselines, target thresholds, and exact review date before the 12-month checkpoint.
3. **Compatibility Layer Sunset Plan**
   - **Decision needed:** Define target timeline and exit criteria to deprecate the compatibility layer so it does not become permanent dual-write tech debt.
4. **Future On-Call Capacity**
   - **Decision needed:** Verify which teams can realistically absorb pager ownership if leadership green-lights extracting invoicing or tax handling.

---

## 3. Key Risks & Accepted Trade-Offs

| Risk | Type | Impact | Mitigation / Monitoring |
| --- | --- | --- | --- |
| **4× Failure Surface per User Action** | Operational | Deployments are faster and more independent, but a single user action can now fail in **four places instead of one**. | Accepted trade-off; monitor closely via cross-boundary incident count. |
| **Hidden Data Coupling & Schedule Drag** | Delivery | Payment extraction hit foreign keys into invoicing, drifted field definitions across 6 years, and direct DB reads by 2 reporting jobs—adding **2 months** for a compatibility layer. | Treat as a leading indicator: budget discovery and schema-reconciliation time before approving any next extraction. *(Silver lining: documenting field semantics surfaced latent bugs.)* |
| **Reporting Complexity & Maintenance** | Architectural | Per-service database ownership eliminates direct joins, requiring an event stream and read model for cross-service reports. | Track build/run cost of the event pipeline and ensure legacy reporting jobs are cleanly migrated. |
| **Unowned Services ("Second Monolith")** | Organizational | Distributed services without clear owners degrade reliability and comprehensibility. | Enforced by hard policy: no pager owner, no extraction. |
| **Complexity Without Velocity Payoff** | Strategic | System complexity is higher by design; if delivery speed and autonomy do not measurably improve, the trade-off fails. | Hard stop at the 12-month review gate before expanding scope. |

---

## 4. Recommended Questions for Thursday's Sync

- **Ownership:** Who holds the pager for the payment service, the compatibility layer, and the cross-service reporting read model today?
- **Metrics:** Do we have baseline numbers for billing lead time, cross-boundary incidents, and release blocks—and what threshold triggers a pause vs. Phase 2?
- **Reliability:** How are we trending on the 4-point failure path since payment traffic moved over?
- **Debt:** What is the concrete timeline to retire the compatibility layer and migrate the two legacy reporting jobs?
