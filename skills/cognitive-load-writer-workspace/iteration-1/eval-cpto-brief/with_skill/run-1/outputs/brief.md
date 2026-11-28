# CPTO Brief: Billing Monolith Split

## Executive Takeaway

Last spring, the platform group proposed splitting the six-year-old billing monolith into billing services. Engineering chose a staged split instead of keeping the billing monolith or doing a full split.

- **Year 1 scope:** Teams split out only the payment path first, since it caused most billing incidents.
- **Core goal:** Let teams release billing code at their own pace rather than build a simpler system.
- **Review gate:** Leadership will review the payment split at twelve months before approving more splits.

## Ownership Model

Clear ownership rules apply to every billing service that leaves the billing monolith.

- **Sponsor:** The platform group proposed the billing monolith split, while service owners run each extracted billing service.
- **On-call owner:** No team may split out a billing service without a named service owner who carries its pager.
- **Database owner:** Each billing service owns its database instead of sharing tables with the billing monolith.
- **Release owner:** Each service owner releases its own billing code instead of sharing one billing pipeline.

## Open Decisions

Engineering paused further billing splits until the twelve-month review. Leadership should align on the review gate and open items at Thursday's sync.

### Twelve-Month Review Gate

At twelve months, engineering will check three review measures:

- Lead time for billing changes.
- Incidents that cross a service boundary.
- How often one team blocks another team's release.

If these review measures do not improve, engineering will revisit scope before splitting invoicing or tax handling.

### Decisions for Thursday's Sync

- **Agree on review targets:** The record names three review measures, yet it sets no target numbers for them.
- **Name future service owners:** Confirm a service owner before approving any split of invoicing or tax handling.

## Key Risks and Trade-Offs

- **More failure points:** Independent releases move faster, yet one user action can now fail in four places instead of one.
- **Hidden coupling delays:** Shared tables and drifted field meanings forced two months of compatibility-layer work on the payment split. Future splits carry the same delay risk.
- **Extra reporting work:** Separate databases remove direct joins. Teams must run an event stream and a read model for cross-service reports.
- **Unowned service risk:** Relaxing the on-call owner rule creates an unowned billing service that nobody understands.
- **Higher system cost:** This split buys team release speed, not a simpler system.
