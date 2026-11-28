# Microsoft Teams Integration: Stack Internal Delivery Plan

|**Field**|**Value**|
|---|---|
|**Owners**|Knowledge Layer (installation, ingestion); Trust Layer (SME validation, delivery)|
|**Date**|20 October 2026|
|**Scope**|Multi-tenant launch|
|**Status**|Planning|
|**Review**|For team review|

## Executive Overview & Release Scope

Stack Internal splits its four Microsoft Teams workstreams across two accountable layers: **Knowledge Layer** owns installation and ingestion, while **Trust Layer** owns SME validation and delivery.

  

- **Multi-tenant baseline:** Support multiple customer tenants concurrently from the first release
    
- **Customer setup & capabilities:** Each tenant connects its own Microsoft tenant, selects standard Teams channels for knowledge ingestion, and sends personal Teams bot messages for SME validation
    
- **Onboarding alignment:** Knowledge Layer designs a coordinated customer onboarding journey for Graph consent and bot installation
    
- **Current ingestion path:** Content Ingestion already reads channel content via tenant-scoped Graph settings and a customer-owned Entra app, without using ChatOps Management
    

### Feature Parity & Scope Boundaries

- **Required parity:** Personal and channel SME validation, approved channel fallback, source disclosure, web-review card updates, and requester notification
    
- **Channel support today:** Standard/public channel ingestion already works; restricted channels, files, and private teams need explicit release decisions
    
- **Non-gates from Slack:** Existing Slack does not ingest user-to-user DMs, and its Update, Delegate, and Dismiss card actions are stubs
    

## Ownership & Shared ChatOps Application

- **Knowledge Layer owns:** Customer-facing installation, consent, tenant binding, app registration, manifest, and installation credentials
    
- **Trust Layer owns:** Bot transport, interaction routing, conversation state, message delivery, and the shared ChatOps runtime
    
- **Shared operational split:** Each layer owns its own implementation, deployment configuration, telemetry, runbooks, and on-call operations
    
- **Pre-implementation contract:** Both layers agree on tenant-qualified installation, identity, routing, and delivery contracts before building
    
- **Platform role:** Platform supports using existing capabilities and evaluates specific new requests via normal support intake
    
- **Codebase starting point:** Reviewed ChatOps code handles Slack installation, ingress, routing, and egress; Teams delivery is new application work
    

## Work to Build: Cross-Layer & ChatOps

### 1. Knowledge Layer — App Registration and Distribution

- **Dedicated identity:** Register a dedicated Teams app and bot for ChatOps using a multi-tenant identity model
    
- **Azure Bot validation:** Confirm Azure Bot registration choices with Microsoft before locking design; a multitenant Entra Graph app does not by itself set the bot registration model
    
- **Manifest & scopes:** Package a Teams manifest and icons with personal and team scopes for direct and channel validation
    
- **Environment & rollout flow:** Plan separate dev and prod identities, customer app-catalog approval, and per-tenant consent and install flows
    

### 2. Knowledge Layer — Install and Consent Journey

- **Tenant binding flow:** Build an authenticated Connect Teams flow binding a verified Microsoft tenant ID to the exact Stack Internal tenant, supporting concurrent independent bindings in one ChatOps deployment
    
- **Separate state tracking:** Track Teams app installation and Microsoft Graph consent independently
    
- **Graph API constraint:** The existing `getAllMessages` connector needs `ChannelMessage.Read.All` application consent; team-scoped resource-specific consent is not a drop-in replacement and would require a different Graph API and connector design
    
- **Bot installation scopes:** Install the bot in personal scope for proactive SME messages and in each selected team for proactive channel messages
    
- **Install session safeguards:** Reuse Slack safeguards where appropriate—caller authorization, expiring state, validated return URL, single use, and auditable completion
    
- **Lifecycle transitions:** Handle partial install, reconsent, uninstall, and reconnect
    

### 3. Knowledge Layer — Installation Credentials and Access

- **Credential contract:** Define the tenant-qualified installation and credential contract that Trust delivery uses for bot routing and authorized outbound access
    
- **Current Key Vault setup:** Content Ingestion currently uses customer-owned, single-tenant Entra app credentials stored per tenant in Key Vault, separate from ChatOps Management
    
- **Onboarding & migration choices:** Decide whether Graph collection and bot setup share a customer onboarding journey while keeping permissions, identities, and install state separate; document coexistence or migration from the customer-owned Graph app, credential rotation, consent revocation, and least-privilege grants
    
- **Token model difference:** Teams does not provide a Slack-style long-lived workspace bot token
    

### 4. Trust Layer — Teams Ingress and Egress

- **Bot endpoint & inbound handling:** Deploy a Teams bot HTTPS endpoint with Bot Connector token validation, service URL validation, tenant binding, installation events (updating Knowledge Layer installation state), and Adaptive Card invoke handling
    
- **Outbox actions:** Publish tenant-scoped actions through the outbox
    
- **Egress & error handling:** Send proactive personal and channel messages, update original activities, handle `403` (blocked/uninstalled) and `429` (throttling) responses, retry safely, and publish terminal failure events
    
- **Persistence for follow-up:** Store the tenant, service URL, conversation reference, thread root (where applicable), and activity ID
    

### 5. Trust Layer — Routing and Identity

- **Notification Router:** Extend routing to pick an active Teams binding and the user's chosen or available channel
    
- **Platform-qualified identity:** Replace Slack-only state fields and persona lookup with platform-qualified targets and a tenant-scoped Entra-user-to-Persona mapping built from Knowledge Layer's canonical Entra user ID observations; resolve proactive recipients by Entra or Teams user ID, never email or UPN
    
- **Install & membership checks:** Read Knowledge Layer's personal and team app installation state and track selected channel membership (personal app access for proactive DMs; team installation for channel messages)
    
- **Optional auto-install permissions:** If automatic installation is needed, request `TeamsAppInstallation.ReadWriteSelfForUser.All` and/or `TeamsAppInstallation.ReadWriteSelfForTeam.All`, add `webApplicationInfo` to the manifest, publish to the customer org catalog or Teams Store, and get separate admin consent
    

### 6. Trust Layer — Shared ChatOps Contracts and Operations

- **Domain & event boundaries:** Define Teams inbound and rendered-message events, lifecycle events, service grants, and delivery-failure semantics without leaking Teams payloads into Trust or Knowledge domain events
    
- **Delivery-failure pipeline:** Implement the delivery-failure publisher and consumer end to end (defined in the Slack repo today, but not published or consumed)
    
- **Implementation split:** Trust Layer builds ChatOps deployment config, migrations, telemetry, support tooling, and a local Teams transport test harness; Knowledge Layer builds installation and connector changes
    
- **Platform & launch gates:** Use existing gateway, TLS, secret, and deployment services with Platform guidance where needed; prove callback auth, idempotency, uninstall handling, concurrent customer installs, and tenant isolation before launch
    

## Knowledge Layer: Installation and Ingestion

Content Ingestion already provides a Teams Graph connector and Control Center setup. It is tenant-visible via `msteams_enabled` and scheduled only when `Hangfire:MicrosoftTeams:Enabled` is set, with production disabled pending P0 readiness. Knowledge Layer owns installation, Graph consent, connector hardening, source selection/permissions, content lifecycle, and ingestion into tenant-scoped knowledge nodes, managing customer-specific Entra credentials separately from ChatOps Management today.

  

### Current Connector and Remaining Work

- **Source selection & permissions**
    
    - Control Center already supports Entra tenant ID, client ID, Key Vault-backed secret, team/channel ID allowlists, and a connection test; add team/channel discovery and explicit pairings
        
    - Current connector uses a customer-owned, single-tenant app with admin-consented Graph application permissions; the documented P0 direction (not yet built) is a Stack-owned multitenant Graph app with managed consent and certificate or federated credentials
        
    - `getAllMessages` requires `ChannelMessage.Read.All` and returns messages across the selected team—our channel allowlist filters in the app, not at the Graph permission boundary
        
    - Keep Graph consent separate from ChatOps bot installation and decide whether to keep or migrate the credential model
        
    - Standard channels in public teams work today; private and shared channels in public teams require `msteams_private_content_enabled` and ACL verification (org-domain ACL for standard channels; channel-group ACL for private/shared)
        
    - A separate membership job grants standard access to eligible internal Teams users and restricted access to channel members; private teams and user-to-user chats are excluded
        
    - Match Slack's gated restricted-channel behavior before claiming restricted-source parity, and decide explicitly whether private teams enter release 1
        
- **Graph collection & recovery**
    
    - Reuse the existing hourly Hangfire connector and separate ACL-membership sync job to read bounded initial history, poll `getAllMessages` for changes, follow pagination, rebuild changed threads, and track per-channel checkpoints
        
    - Harden production licensing and throttling, `429` and `Retry-After` handling, transient failures, stalled-run alerts, and large-window limits; consider change notifications if freshness targets require them
        
- **Content lifecycle**
    
    - Connector already stores roots and replies separately with stable team/channel/message keys and re-emits changed threads, always emitting Message v1 content with source ACLs (including when Statsig is unavailable)
        
    - Add deletion propagation (deleted messages currently advance checkpoints without removing stored content)
        
    - Build attachment parity: Teams currently keeps downloaded attachments in memory and the Postgres adapter does not persist them (unlike Slack's optional independent file documents); emit durable, independently keyed Teams attachment documents with size/type limits, source ACLs, and retries
        
- **Node extraction**
    
    - Teams connector emits Message v1 archetypes (reply links, authors, URLs, channel metadata), routed by schema via `NodeExtractor`'s shared Message v1 extractor; verify the end-to-end Teams-to-node contract (ACLs, relations, edits, reprocessing, tenant isolation)
        
    - Legacy Teams JSON output has no dedicated processor
        
    - `provider_hierarchy_ingestion_enabled` adds stable team/channel provenance, and the ACL-filtered content-hierarchy API returns visible channel paths; historical content needs an approved cursor reset and replay, and renames surface on next channel ingestion
        
- **Customer controls & health**
    
    - Control Center already has setup, connection tests, allowlist edits, enable/disable, Disconnect (disabling ingestion), source lifecycle, and run stats
        
    - Surface both `msteams_enabled` and deployment scheduling state so enabled tenants with jobs off do not look connected
        
    - Add an explicit disconnect API, per-channel progress and last-success visibility, actionable credential/permission errors, and production alerts; revoked consent must stop only the affected tenant's collection and show a clear reason
        

### Completion Check: Knowledge Layer

- **Multi-tenant ingestion & edits:** At least two independent customer tenants configure Teams, ingest authorized channel roots and replies as attributed nodes, and apply edits without duplicates
    
- **Isolation & lifecycle:** Source ACLs and cross-tenant isolation hold; deletions remove or tombstone stale content; revoked access stops only the affected tenant with a visible reason
    

## Trust Layer: SME Validation and Delivery

Trust Layer owns SME validation and end-to-end Teams delivery (including the shared ChatOps runtime), covering validation requests, reviewer decisions, business rules, bot ingress/egress, routing, conversation state, card updates, requester notifications, and delivery operations.

### Work to Build

- **Channel-neutral targeting**
    
    - Key validation requests and decisions to Stack Internal tenant, persona, request, and attempt IDs with a platform-qualified person or channel destination
        
    - Preserve named-SME targets, selected-channel targets, approved topic-channel fallback on SME timeout/exhaustion, and tenant-scoped channel mappings
        
    - Make Slack and Teams destinations and reachability explicit in the SME selection UI
        
    - Define the Teams routing contract and align on tenant binding and identity inputs with Knowledge Layer
        
    - Verify and fix the V2 guard mismatch on channel-targeted confirmation where ChatOps sends a Persona actor but the Trust guard accepts Persona actors only for SME-targeted attempts
        
- **Teams validation card**
    
    - Implement the Trust-owned Teams renderer/handler in ChatOps using an Adaptive Card matching Slack behavior: requester attribution, question/answer, linked sources on initial cards, optional one-way expansion from a compact state (no collapse action in Slack), and confirmation, no-answer, and outcome updates
        
    - Use `Action.Execute` and `adaptiveCard/action` invoke for supported Teams clients, plus `Action.Submit` fallback and both handlers for older clients
        
    - Refresh or replace the card after Teams and web decisions (including channel views); treat Slack Update, Delegate, and Dismiss stubs as non-gates
        
    - Keep copy and links safe and accessible
        
- **Reviewer identity & authorization**
    
    - Map the Teams or Entra user in inbound actions to a tenant-scoped Persona before accepting a decision
        
    - Correlate card actions to the exact validation attempt, authorize the intended reviewer, and handle duplicate clicks, stale cards, retries, and concurrent responses
        
    - Publish the platform-neutral validation event and remove remaining Slack-only fields from product events needing Teams parity
        
- **Product UI & delivery outcomes**
    
    - Update SME selection modal and status text currently hardcoded to Slack (such as "Send to Slack" and "Pinged … on Slack"), showing Teams only when the tenant and reviewer or selected team channel are reachable
        
    - Extend ChatOps's resolved-event consumer and message state (which already updates Slack cards from Trust's `attempt-completed` product events and `attempt-resolved` domain events) to update Teams cards
        
    - Notify the requester on successful validation like Slack; surface terminal delivery failures to the requester and define retry, alternate-channel, or escalation behavior without leaving undelivered requests marked pending with an SME
        
- **Workflow verification**
    
    - Exercise happy paths: named-SME and selected-channel requests, SME timeout/exhaustion fallback, source display/expansion, no-answer display, Teams click, web decision, card replacement, and requester notification
        
    - Exercise edge/failure cases: unauthorized and channel reviewers, uninstalled personal/team app, duplicate and stale actions, and revoked tenant binding
        

### Completion Check: Trust Layer

- **End-to-end validation & fallback:** Across at least two independent customer tenants, a named SME or eligible channel reviewer receives and confirms a Teams validation, including approved channel fallback
    
- **Rendering & notifications:** Sources and no-answer states render properly, Teams and web decisions update the original card, and the requester gets the result
    
- **State & authorization safety:** Trust records one authorized decision per valid tenant and attempt, and failed deliveries or rejected actions leave an accurate, recoverable state
    

## Platform Support & Concrete Dependencies

- **Existing Platform services:** Use existing Kubernetes deployment, gateway/TLS/DNS, workload identity, Key Vault, eventing, databases, and observability
    
- **Service & operational ownership:** Knowledge Layer owns installation/ingestion services and ops; Trust Layer owns SME validation/delivery services and ops; request Platform help only where existing services require guidance, access, review, or privileged changes
    
- **Intake & new capabilities:** Use Platform liaisons/contacts via normal support intake with capability, action, and acceptance criteria; new shared capabilities or ownership changes need separate agreement
    

### Completion Check: Cross-Layer Integration

- **Two-tenant setup & core flows:** In two independent customer tenants, complete Graph consent and Teams app installation separately; verify personal and team scopes, proactive SME/channel messages, card actions, source display, card updates, and requester notification
    
- **Failure & isolation checks:** Verify partial install, uninstall or revoked consent, blocked delivery, retries, credential isolation, and no cross-tenant routing across Knowledge Layer (installation, Graph consent, ingestion) and Trust Layer (interaction, delivery, SME validation)
    

## Working References

- **Stack Internal & Architecture:** [ChatOps implementation](https://www.google.com/search?q=https://github.com/StackEng/StackOverflow.StackInternalSlackBot) · [Slack app requirements](https://www.google.com/search?q=https://github.com/StackEng/StackOverflow.StackInternalSlackBot/blob/main/docs/slack-app-manifest-requirements.md) · [Trust request model](https://www.google.com/search?q=https://github.com/StackEng/StackOverflow.KnowledgeTrustService/blob/main/src/StackOverflow.KnowledgeTrustService.WebApi/Models/KnowledgeValidationRequestedEvent.cs) · [NodeExtractor Message v1 extractor](https://www.google.com/search?q=https://github.com/StackEng/StackInternal.NodeExtractor/blob/22b3427/src/StackInternal.NodeExtractor.WebApi/Services/ContentIngestion/Archetypes/MessageV1ArchetypeExtractor.cs) · [ADR 048 proposed](https://www.google.com/search?q=https://github.com/StackEng/TheArchitecture/blob/main/content/decisions/ADR-048.md) · [Direct API pattern](https://www.google.com/search?q=https://github.com/StackEng/TheArchitecture/blob/main/content/patterns/P-014.md) · [Notification Router pattern](https://www.google.com/search?q=https://github.com/StackEng/TheArchitecture/blob/main/content/patterns/P-015.md)
    
- **Microsoft Graph & Teams:** [Graph channel messages](https://learn.microsoft.com/en-us/graph/api/channel-list-messages?view=graph-rest-1.0) · [Graph change notifications](https://learn.microsoft.com/en-us/graph/teams-changenotifications-chatmessage) · [Teams resource-specific consent](https://learn.microsoft.com/en-us/microsoftteams/platform/graph-api/rsc/resource-specific-consent) · [Teams proactive messaging](https://learn.microsoft.com/en-us/microsoftteams/platform/bots/how-to/conversations/send-proactive-messages) · [Content Ingestion Teams connector](https://www.google.com/search?q=https://github.com/StackEng/StackInternal.ContentIngestion/blob/413a3c8/docs/connectors/microsoft-teams-connector.md) · [Teams app installation](https://learn.microsoft.com/en-us/microsoftteams/platform/graph-api/proactive-bots-and-messages/graph-proactive-bots-and-messages?tabs=dotnet) · [Teams card actions](https://learn.microsoft.com/en-us/microsoftteams/platform/task-modules-and-cards/cards/universal-actions-for-adaptive-cards/work-with-universal-actions-for-adaptive-cards) · [Bot Connector authentication](https://learn.microsoft.com/en-us/azure/bot-service/rest-api/bot-framework-rest-connector-authentication?view=azure-bot-service-4.0) · [Teams bot registration](https://learn.microsoft.com/en-us/microsoftteams/platform/concepts/build-and-test/manage-your-apps-in-developer-portal)