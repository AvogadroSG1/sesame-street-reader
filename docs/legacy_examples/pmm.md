# Microsoft Teams Integration: PMM Brief

|**Field**|**Value**|
|---|---|
|**Date**|20 October 2026|
|**Scope**|Multi-tenant launch|
|**Status**|Planning|
|**Audience**|Product Marketing|

## Product Positioning & Launch Summary

Stack Internal is building a multi-tenant Microsoft Teams integration that supports multiple customer organizations concurrently from the first release. Customers can connect their Microsoft tenant, ingest standard Teams channels into knowledge, and run SME validation through personal Teams bot messages.

## What Customers Get in Release 1

- **Multi-tenant readiness:** Concurrent support for multiple customer tenants from day one
    
- **Knowledge ingestion:** Ability to connect a Microsoft tenant and select standard Teams channels to bring knowledge into Stack Internal
    
- **SME validation in Teams:** Personal Teams bot messages for subject-matter expert validation, paired with requester notifications when validation completes
    
- **Guided onboarding:** Coordinated customer onboarding for Graph consent and Teams bot installation, including app-catalog/Store and consent steps where required
    

## Slack Parity vs. Non-Gates

- **Included in baseline parity**
    
    - Personal and channel SME validation
        
    - Approved channel fallback
        
    - Source disclosure
        
    - Web-review card updates and requester notifications
        
- **Excluded from baseline parity**
    
    - User-to-user direct messages (not ingested in existing Slack)
        
    - Slack's Update, Delegate, and Dismiss card actions (stubs in existing Slack)
        

## Open Scope Decisions & Guardrails for Messaging

- **Explicit release decisions still open:** Whether private teams enter release 1, and gating/rollout decisions for restricted channels and file attachments
    
- **Phased / gated capabilities:** Standard/public channel ingestion works today, while restricted channels and files require explicit release decisions and permissions/ACL checks
    
- **Customer-facing experience:** SME selection and status messaging will update from Slack-specific phrasing to show Teams availability based on tenant and reviewer/channel reachability, with clear feedback if delivery fails or consent is revoked