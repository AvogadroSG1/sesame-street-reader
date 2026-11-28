# Microsoft Teams Integration: Support Runbook & Triage Guide

|**Field**|**Value**|
|---|---|
|**Date**|20 October 2026|
|**Scope**|Multi-tenant launch|
|**Status**|Planning|
|**Audience**|Support & Operations|
|**Owners**|Knowledge Layer (installation, ingestion); Trust Layer (SME validation, delivery)|

## Current Rollout State & Feature Gates

Check these gates and current capabilities first when triaging tenant behavior:

- **Production & scheduling gates**
    
    - `msteams_enabled` controls tenant visibility
        
    - `Hangfire:MicrosoftTeams:Enabled` controls job scheduling
        
    - Production remains disabled pending P0 readiness
        
    - Enabled tenants with scheduling jobs off must not look connected; surface both `msteams_enabled` and deployment scheduling state
        
- **Channel & content ingestion today**
    
    - Standard channels in public teams work today using an organization-domain ACL
        
    - Private and shared channels inside public teams require `msteams_private_content_enabled`, ACL verification, and a channel-group ACL
        
    - A separate ACL-membership sync job grants standard access to eligible internal Teams users and restricted access to channel members
        
    - Private teams and user-to-user chats/DMs are excluded
        
    - `provider_hierarchy_ingestion_enabled` adds stable team/channel provenance; channel renames appear when channel content is next ingested
        
- **Credentials & token model today**
    
    - Content Ingestion currently uses customer-owned, single-tenant Entra app credentials stored per tenant in Key Vault, separate from ChatOps Management
        
    - Teams does not yield a Slack-style long-lived workspace bot token
        
    - Teams app installation state and Microsoft Graph consent state are tracked separately
        
- **Known gaps & non-gates**
    
    - Deleted messages currently advance checkpoints without removing stored content (deletion propagation is pending)
        
    - Teams keeps downloaded attachments in memory and the Postgres adapter does not persist them yet
        
    - Legacy Teams JSON output has no dedicated processor (Message v1 goes through `NodeExtractor`'s shared extractor)
        
    - Existing Slack does not ingest user-to-user DMs, and Slack's Update, Delegate, and Dismiss card actions are stubs
        

## Common Failure Modes & What to Check

- **Consent revoked or blocked**
    
    - Revoked Graph consent must stop only the affected tenant's collection and display a clear reason
        
    - Check tenant isolation and whether credential/permission errors are surfaced actionably
        
- **Outbound Teams delivery failures (`403` and `429`)**
    
    - Teams Egress handles `403` (blocked or uninstalled) and `429` (throttling / `Retry-After`) responses, retries safely, and publishes terminal failure events
        
    - Verify whether the delivery-failure event is published and consumed end to end (the Slack repo defines it without publishing or consuming it)
        
    - Confirm undelivered requests are not left marked as "pending with an SME," and surface terminal delivery failures to the requester
        
- **Install, uninstall, reconsent, or reconnect issues**
    
    - Check whether the install was partial, the bot was uninstalled, or reconsent/reconnect is needed
        
    - Proactive DMs require personal app installation/access; proactive channel messages require team installation and selected channel membership
        
    - Note that automatic bot installation requires `TeamsAppInstallation.ReadWriteSelfForUser.All` and/or `TeamsAppInstallation.ReadWriteSelfForTeam.All`, `webApplicationInfo` in the manifest, catalog/Store publishing, and separate admin consent
        
- **Wrong recipient or channel-targeted SME issues**
    
    - Proactive recipients must resolve by Entra user ID or Teams user ID—never by email or UPN
        
    - Check for the V2 guard mismatch on channel-targeted confirmation where ChatOps sends a `Persona` actor while the Trust guard accepts `Persona` actors only for SME-targeted attempts
        
    - Check whether SME selection modal or status copy still shows legacy Slack phrasing ("Send to Slack", "Pinged … on Slack") or surfaces Teams when unreachable
        

## Ownership & Escalation Paths

- **Knowledge Layer**
    
    - Handles installation, Graph consent, tenant binding, app registration, manifests, credentials, connector hardening, content lifecycle, and knowledge node ingestion
        
- **Trust Layer**
    
    - Handles bot transport, interaction routing, conversation state, Adaptive Card rendering/handling, SME validation rules, requester notifications, and message delivery
        
- **Platform**
    
    - Provides Kubernetes deployment, gateway/TLS/DNS, workload identity, Key Vault, eventing, databases, and observability
        
    - Engage Platform liaisons/contacts via normal support intake (include capability, action, and acceptance criteria) only where existing Platform services require guidance, access, review, or privileged changes; new shared capabilities or ownership shifts require separate agreement