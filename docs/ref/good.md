# Microsoft Teams Integration: Stack Internal Delivery Plan

|**Field**|**Value**|
|---|---|
|**Owners**|Knowledge Layer (installation, ingestion); Trust Layer (SME validation, delivery)|
|**Date**|20 October 2026|
|**Scope**|Multi-tenant launch|
|**Status**|Planning|
|**Review**|For team review|

## Executive Overview & Release Scope

Stack Internal splits four Microsoft Teams workstreams across two accountable layers. Knowledge Layer owns installation and ingestion. Trust Layer owns SME validation and delivery.

  

- Support multiple customer tenants concurrently from the first release.
    
- Let each tenant connect its own Microsoft tenant.
    
- Let each tenant select standard Teams channels for knowledge ingestion.
    
- Let each tenant send personal Teams bot messages for SME validation.
    
- Have Knowledge Layer design a coordinated customer onboarding journey for Graph consent and bot installation.
    
- Keep Content Ingestion reading channel content via tenant-scoped Graph settings and a customer-owned Entra app. Content Ingestion does not use ChatOps Management.
    

### Feature Parity & Scope Boundaries

- Match Slack on personal SME validation and channel SME validation.
    
- Match Slack on approved channel fallback, source disclosure, web-review card updates, and requester notification.
    
- Keep standard/public channel ingestion as already working today.
    
- Make explicit release decisions for restricted channels, files, and private teams.
    
- Exclude user-to-user DMs and Slack's Update, Delegate, and Dismiss card actions from baseline parity. Existing Slack does not ingest user-to-user DMs. Those three Slack card actions are stubs.
    

## Ownership & Shared ChatOps Application

- Knowledge Layer owns customer-facing installation, consent, tenant binding, app registration, manifest, and installation credentials.
    
- Trust Layer owns bot transport, interaction routing, conversation state, message delivery, and the shared ChatOps runtime.
    
- Each layer owns its own implementation, deployment configuration, telemetry, runbooks, and on-call operations.
    
- Both layers must agree on tenant-qualified installation, identity, routing, and delivery contracts before implementation starts.
    
- Platform supports using existing capabilities. Platform evaluates specific new requests via normal support intake.
    
- Reviewed ChatOps code handles Slack installation, ingress, routing, and egress. Teams delivery is new application work.
    

## Work to Build: Cross-Layer & ChatOps

### 1. Knowledge Layer — App Registration and Distribution

- Register a dedicated Teams app and bot for ChatOps using a multi-tenant identity model.
    
- Confirm Azure Bot registration choices with Microsoft before fixing the design. A multitenant Entra Graph app does not by itself set the bot registration model.
    
- Package a Teams manifest and icons with personal and team scopes. Use personal scope for direct validation and team scope for channel validation.
    
- Plan separate development and production identities.
    
- Plan customer app-catalog approval and per-tenant consent and install flows.
    

### 2. Knowledge Layer — Install and Consent Journey

- Build an authenticated Connect Teams flow that binds a verified Microsoft tenant ID to the exact Stack Internal tenant.
    
- Support concurrent, independent customer bindings in one ChatOps deployment.
    
- Track Teams app installation state and Microsoft Graph consent state separately.
    
- Keep using `ChannelMessage.Read.All` application consent for the existing `getAllMessages` connector. Team-scoped resource-specific consent is not a drop-in replacement. Team-scoped resource-specific consent would require a different Graph API and connector design.
    
- Install the Teams bot in personal scope for proactive SME messages.
    
- Install the Teams bot in each selected team for proactive channel messages.
    
- Reuse Slack install session safeguards where appropriate: caller authorization, expiring state, validated return URL, single use, and auditable completion.
    
- Handle partial install, reconsent, uninstall, and reconnect.
    

### 3. Knowledge Layer — Installation Credentials and Access

- Define the tenant-qualified installation and credential contract that Trust delivery consumes for bot routing and authorized outbound access.
    
- Keep Content Ingestion using customer-owned, single-tenant Entra app credentials stored per tenant in Key Vault, separate from ChatOps Management today.
    
- Decide whether Graph collection and bot setup can share a customer onboarding journey while keeping permissions, identities, and install state separate.
    
- Document coexistence or migration from the customer-owned Graph app.
    
- Document credential rotation, consent revocation, and least-privilege grants.
    
- Do not expect a Slack-style long-lived workspace bot token from Teams. Teams does not provide that token model.
    

### 4. Trust Layer — Teams Ingress and Egress

- Deploy a Teams bot HTTPS endpoint with Bot Connector token validation and service URL validation.
    
- Handle tenant binding, installation events that update Knowledge Layer installation state, and Adaptive Card invoke handling on that endpoint.
    
- Publish tenant-scoped actions through the outbox.
    
- Send proactive personal messages and proactive channel messages from Teams Egress.
    
- Update original activities from Teams Egress.
    
- Handle `403` (blocked or uninstalled) and `429` (throttling) responses, retry safely, and publish terminal failure events from Teams Egress.
    
- Persist the tenant, service URL, conversation reference, thread root (where applicable), and activity ID for follow-up.
    

### 5. Trust Layer — Routing and Identity

- Extend Notification Router to select an active Teams binding and the user's chosen or available channel.
    
- Replace Slack-only state fields and persona lookup with platform-qualified targets.
    
- Build a tenant-scoped Entra-user-to-Persona mapping from Knowledge Layer's canonical Entra user ID observations.
    
- Resolve proactive recipients by Entra user ID or Teams user ID. Never resolve proactive recipients by email or UPN.
    
- Read Knowledge Layer's personal and team app installation state and track selected channel membership. Proactive direct messages require personal app access. Proactive channel messages require team installation.
    
- If automatic installation is needed, request `TeamsAppInstallation.ReadWriteSelfForUser.All` and/or `TeamsAppInstallation.ReadWriteSelfForTeam.All`.
    
- For automatic installation, add `webApplicationInfo` to the manifest, publish to the customer organization catalog or Teams Store, and obtain separate admin consent.
    

### 6. Trust Layer — Shared ChatOps Contracts and Operations

- Define Teams inbound events, rendered-message events, lifecycle events, service grants, and delivery-failure semantics. Do not leak Teams payloads into Trust or Knowledge domain events.
    
- Implement the delivery-failure publisher and consumer end to end. The Slack repository currently defines that event but neither publishes nor consumes that event.
    
- Have Trust Layer implement ChatOps deployment configuration, migrations, telemetry, support tooling, and a local Teams transport test harness.
    
- Have Knowledge Layer implement installation changes and connector changes.
    
- Use existing gateway, TLS, secret, and deployment services with Platform guidance where needed.
    
- Prove callback authentication, idempotency, uninstall handling, concurrent customer installs, and tenant isolation before launch.
    

## Knowledge Layer: Installation and Ingestion

Content Ingestion already provides a Teams Graph connector and Control Center setup. Content Ingestion is tenant-visible via `msteams_enabled` and scheduled only when `Hangfire:MicrosoftTeams:Enabled` is set. Production remains disabled pending P0 readiness. Knowledge Layer owns installation, Graph consent, connector hardening, source selection and permissions, content lifecycle, and ingestion into tenant-scoped knowledge nodes. Today Knowledge Layer manages customer-specific Entra credentials separately from ChatOps Management.

  

### Current Connector and Remaining Work

- **Source selection & permissions**
    
    - Control Center already accepts an Entra tenant ID, client ID, Key Vault-backed secret, team/channel ID allowlists, and a connection test. Add team/channel discovery and explicit pairings.
        
    - The current connector uses a customer-owned, single-tenant app with admin-consented Graph application permissions. The documented P0 direction (not yet built) uses a Stack-owned multitenant Graph app with managed consent and certificate or federated credentials.
        
    - `getAllMessages` requires `ChannelMessage.Read.All` and returns messages across the selected team. The channel allowlist filters in the app, not at the Graph permission boundary.
        
    - Keep Graph consent separate from ChatOps bot installation. Decide whether to keep or migrate the current credential model.
        
    - Standard channels in public teams work today. Private channels and shared channels in public teams require `msteams_private_content_enabled` and ACL verification.
        
    - Standard channels use an organization-domain ACL. Private channels and shared channels use channel-group ACLs.
        
    - A separate membership job grants standard access to eligible internal Teams users and restricted access to channel members. Private teams and user-to-user chats are excluded.
        
    - Match Slack's gated restricted-channel behavior before claiming restricted-source parity. Decide explicitly whether private teams enter release 1.
        
- **Graph collection & recovery**
    
    - Reuse the existing hourly Hangfire connector and separate ACL-membership sync job. Read bounded initial history, poll `getAllMessages` for changes, follow pagination, rebuild changed threads, and track per-channel checkpoints.
        
    - Harden production licensing and throttling, `429` and `Retry-After` handling, transient failures, stalled-run alerts, and large-window limits. Consider change notifications if freshness targets require change notifications.
        
- **Content lifecycle**
    
    - The connector already stores roots and replies as separate records with stable team/channel/message keys. The connector also re-emits changed threads and always emits Message v1 content with source ACLs, including when Statsig is unavailable.
        
    - Add deletion propagation. Deleted messages currently advance checkpoints without removing stored content.
        
    - Build attachment parity. Teams currently keeps downloaded attachments in memory, and the Postgres adapter does not persist those attachments (unlike Slack's optional independent file documents). Emit durable, independently keyed Teams attachment documents with size limits, type limits, source ACLs, and retries.
        
- **Node extraction**
    
    - The Teams connector emits Message v1 archetypes with reply links, authors, URLs, and channel metadata. `NodeExtractor`'s shared Message v1 extractor routes by schema, so a Teams-specific processor is not required for that path. Verify the end-to-end Teams-to-node contract across ACLs, relations, edits, reprocessing, and tenant isolation.
        
    - Legacy Teams JSON output has no dedicated processor.
        
    - `provider_hierarchy_ingestion_enabled` adds stable team/channel provenance. The ACL-filtered content-hierarchy API returns visible channel paths. Historical content requires an approved cursor reset and replay. Channel renames surface when channel content is next ingested.
        
- **Customer controls & health**
    
    - Control Center already supports setup, connection tests, allowlist edits, enable/disable, Disconnect (disabling ingestion), source lifecycle, and run stats.
        
    - Surface both `msteams_enabled` and deployment scheduling state so enabled tenants with jobs off do not look connected.
        
    - Add an explicit disconnect API, per-channel progress and last-success visibility, actionable credential/permission errors, and production alerts. Revoked consent must stop only the affected tenant's collection and show a clear reason.
        

### Completion Check: Knowledge Layer

- Have at least two independent customer tenants configure Teams, ingest authorized channel roots and replies as attributed nodes, and apply edits without duplicates.
    
- Verify source ACLs and cross-tenant isolation.
    
- Ensure deletions remove or tombstone stale content.
    
- Ensure revoked access stops only the affected tenant's collection and shows a clear reason.
    

## Trust Layer: SME Validation and Delivery

Trust Layer owns SME validation and end-to-end Teams delivery, including the shared ChatOps runtime. Trust Layer covers validation requests, reviewer decisions, business rules, bot ingress/egress, routing, conversation state, card updates, requester notifications, and delivery operations.

### Work to Build

- **Channel-neutral targeting**
    
    - Key validation requests and decisions to Stack Internal tenant ID, persona ID, request ID, and attempt ID, with a platform-qualified person or channel destination.
        
    - Preserve named-SME targets, selected-channel targets, approved topic-channel fallback on SME timeout or exhaustion, and tenant-scoped channel mappings.
        
    - Make Slack destinations, Teams destinations, and destination reachability explicit in the SME selection UI.
        
    - Define the Teams routing contract and align on tenant binding and identity inputs with Knowledge Layer.
        
    - Verify and fix the V2 guard mismatch on channel-targeted confirmation. ChatOps sends a Persona actor, while the Trust guard accepts Persona actors only for SME-targeted attempts.
        
- **Teams validation card**
    
    - Implement the Trust-owned Teams renderer and handler in ChatOps using an Adaptive Card. Match Slack behavior on requester attribution, question and answer, linked sources on initial cards, optional one-way expansion from a compact state (Slack has no collapse action), and confirmation, no-answer, and outcome updates.
        
    - Use `Action.Execute` and `adaptiveCard/action` invoke for supported Teams clients. Include `Action.Submit` fallback and both handlers for older Teams clients.
        
    - Refresh or replace the Adaptive Card after Teams decisions and web decisions, including channel views. Treat Slack Update, Delegate, and Dismiss stubs as non-gates.
        
    - Keep card copy and links safe and accessible.
        
- **Reviewer identity & authorization**
    
    - Map the Teams user or Entra user in inbound actions to a tenant-scoped Persona before accepting a decision.
        
    - Correlate card actions to the exact validation attempt, authorize the intended reviewer, and handle duplicate clicks, stale cards, retries, and concurrent responses.
        
    - Publish the platform-neutral validation event. Remove remaining Slack-only fields from product events that need Teams parity.
        
- **Product UI & delivery outcomes**
    
    - Update SME selection modal text and status text currently hardcoded to Slack (such as "Send to Slack" and "Pinged … on Slack"). Show Teams only when the tenant and the reviewer or selected team channel are reachable.
        
    - Extend ChatOps's resolved-event consumer and message state to update Teams cards. ChatOps already consumes Trust's `attempt-completed` product events and `attempt-resolved` domain events to update Slack cards.
        
    - Notify the requester on successful validation like Slack. Surface terminal delivery failures to the requester. Define retry, alternate-channel, or escalation behavior without marking undelivered requests as pending with an SME.
        
- **Workflow verification**
    
    - Exercise happy paths: named-SME requests, selected-channel requests, SME timeout or exhaustion fallback, source display or expansion, no-answer display, Teams clicks, web decisions, card replacement, and requester notification.
        
    - Exercise edge and failure cases: unauthorized reviewers, channel reviewers, uninstalled personal or team app, duplicate and stale actions, and revoked tenant binding.
        

### Completion Check: Trust Layer

- Across at least two independent customer tenants, have a named SME or eligible channel reviewer receive and confirm a Teams validation, including approved channel fallback.
    
- Verify sources and no-answer states render properly.
    
- Verify Teams decisions and web decisions update the original card, and the requester receives the result.
    
- Ensure Trust records one authorized decision per valid tenant and attempt.
    
- Ensure failed deliveries and rejected actions leave an accurate, recoverable state.
    

## Platform Support & Concrete Dependencies

- Use existing Platform services for Kubernetes deployment, gateway/TLS/DNS, workload identity, Key Vault, eventing, databases, and observability.
    
- Keep Knowledge Layer owning installation/ingestion services and ops, and Trust Layer owning SME validation/delivery services and ops. Request Platform help only where existing Platform services require guidance, access, review, or privileged changes.
    
- Use Platform liaisons or contacts via normal support intake with capability, action, and acceptance criteria. Require separate agreement for new shared capabilities or ownership changes.
    

### Completion Check: Cross-Layer Integration

- In two independent customer tenants, complete Graph consent and Teams app installation separately.
    
- In those two tenants, verify personal and team scopes, proactive SME/channel messages, card actions, source display, card updates, and requester notification.
    
- Verify partial install, uninstall or revoked consent, blocked delivery, retries, credential isolation, and no cross-tenant routing across Knowledge Layer (installation, Graph consent, ingestion) and Trust Layer (interaction, delivery, SME validation).
    

## Working References

- **Stack Internal & Architecture:** [ChatOps implementation](https://www.google.com/search?q=https://github.com/StackEng/StackOverflow.StackInternalSlackBot) · [Slack app requirements](https://www.google.com/search?q=https://github.com/StackEng/StackOverflow.StackInternalSlackBot/blob/main/docs/slack-app-manifest-requirements.md) · [Trust request model](https://www.google.com/search?q=https://github.com/StackEng/StackOverflow.KnowledgeTrustService/blob/main/src/StackOverflow.KnowledgeTrustService.WebApi/Models/KnowledgeValidationRequestedEvent.cs) · [NodeExtractor Message v1 extractor](https://www.google.com/search?q=https://github.com/StackEng/StackInternal.NodeExtractor/blob/22b3427/src/StackInternal.NodeExtractor.WebApi/Services/ContentIngestion/Archetypes/MessageV1ArchetypeExtractor.cs) · [ADR 048 proposed](https://www.google.com/search?q=https://github.com/StackEng/TheArchitecture/blob/main/content/decisions/ADR-048.md) · [Direct API pattern](https://www.google.com/search?q=https://github.com/StackEng/TheArchitecture/blob/main/content/patterns/P-014.md) · [Notification Router pattern](https://www.google.com/search?q=https://github.com/StackEng/TheArchitecture/blob/main/content/patterns/P-015.md)
    
- **Microsoft Graph & Teams:** [Graph channel messages](https://learn.microsoft.com/en-us/graph/api/channel-list-messages?view=graph-rest-1.0) · [Graph change notifications](https://learn.microsoft.com/en-us/graph/teams-changenotifications-chatmessage) · [Teams resource-specific consent](https://learn.microsoft.com/en-us/microsoftteams/platform/graph-api/rsc/resource-specific-consent) · [Teams proactive messaging](https://learn.microsoft.com/en-us/microsoftteams/platform/bots/how-to/conversations/send-proactive-messages) · [Content Ingestion Teams connector](https://www.google.com/search?q=https://github.com/StackEng/StackInternal.ContentIngestion/blob/413a3c8/docs/connectors/microsoft-teams-connector.md) · [Teams app installation](https://learn.microsoft.com/en-us/microsoftteams/platform/graph-api/proactive-bots-and-messages/graph-proactive-bots-and-messages?tabs=dotnet) · [Teams card actions](https://learn.microsoft.com/en-us/microsoftteams/platform/task-modules-and-cards/cards/universal-actions-for-adaptive-cards/work-with-universal-actions-for-adaptive-cards) · [Bot Connector authentication](https://learn.microsoft.com/en-us/azure/bot-service/rest-api/bot-framework-rest-connector-authentication?view=azure-bot-service-4.0) · [Teams bot registration](https://learn.microsoft.com/en-us/microsoftteams/platform/concepts/build-and-test/manage-your-apps-in-developer-portal)