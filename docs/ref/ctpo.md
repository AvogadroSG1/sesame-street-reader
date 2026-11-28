# Microsoft Teams Integration: CPTO Brief

|**Field**|**Value**|
|---|---|
|**Date**|20 October 2026|
|**Scope**|Multi-tenant launch|
|**Status**|Planning|
|**Primary Owners**|Knowledge Layer (installation, ingestion); Trust Layer (SME validation, delivery)|

## Executive Takeaway

Stack Internal plans a multi-tenant Microsoft Teams rollout across four workstreams split between **Knowledge Layer** and **Trust Layer**. Release 1 must support multiple customer tenants concurrently for standard channel ingestion and personal SME validation. Before building, leadership and the two layers need to align on ownership contracts, open design/scope choices, and launch safety gates.

## Ownership & Operating Model

- **Knowledge Layer**
    
    - Owns installation, Graph consent, tenant binding, app registration, manifests, credentials, and ingestion into knowledge nodes
        
    - Manages customer-specific Entra credentials in Key Vault separately from ChatOps Management today
        
- **Trust Layer**
    
    - Owns bot transport, routing, conversation state, Adaptive Card validation/delivery, and the shared ChatOps runtime
        
    - Builds Teams delivery as new application work (existing ChatOps code is Slack-specific)
        
- **Platform**
    
    - Provides existing Kubernetes, gateway/TLS/DNS, workload identity, Key Vault, eventing, database, and observability services
        
    - Handles new requests or shared-capability changes through normal support intake or explicit agreement
        

## Decisions Needed Before / During Build

- **Azure Bot & app identity:** Confirm Azure Bot registration options with Microsoft, separate dev/prod identities, and whether Graph collection and bot setup share an onboarding journey with separate state
    
- **Credential & API model:** Decide whether to keep the single-tenant customer Entra app or migrate to a Stack-owned multitenant Graph app, and keep `ChannelMessage.Read.All` rather than switching to team-scoped resource-specific consent
    
- **Release 1 scope & parity:** Decide whether private teams enter release 1 and confirm gating for restricted channels and file attachments
    
- **Delivery & auto-install:** Confirm fallback/escalation rules for undelivered validations and whether automatic bot installation (requiring extra Graph app permissions, manifest `webApplicationInfo`, catalog/Store publishing, and admin consent) is needed
    

## Key Risks & Launch Gates

- **Tenant & permission isolation:** Keep Teams app installation and Graph consent tracked separately, resolve recipients by Entra or Teams ID (never email/UPN), and verify cross-tenant isolation
    
- **Reliability & failure handling:** Harden `403`/`429` handling, retries, uninstall/reconsent/revocation flows, and end-to-end delivery-failure events (currently unused in Slack)
    
- **Correctness & parity:** Fix the channel-targeted V2 guard Persona mismatch, keep Slack-only fields/copy out of Teams paths, and verify all flows across at least two independent customer tenants before launch