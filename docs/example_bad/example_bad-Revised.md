# Event Delivery Architecture for C# Services Across Azure and GCP with CNCF Portability

## 1. Executive Readout

Our C# services emit domain changes and operational signals in ad-hoc ways across Azure and GCP. This creates uneven delivery guarantees, fragile retry loops, and vendor-coupled routing. These gaps block multi-region scale and cloud portability.

We need an at-least-once event delivery architecture built on CNCF primitives:

- **CloudEvents** for event envelopes.
- **Kubernetes** for compute orchestration.
- **Dapr** or **KEDA** for event-driven consumers.
- An open log or broker layer that keeps C# domain code free of vendor SDKs.

The design must support our target brokers without vendor lock-in:

- Azure Service Bus and Azure Event Hubs.
- Google Cloud Pub/Sub.
- Managed or self-hosted Kafka, NATS, or Strimzi.

Before we migrate production traffic, we must align four core controls across both clouds:

- Transactional outbox writes.
- Idempotent consumer checks.
- Dead-letter quarantine.
- Cloud-neutral event envelopes.

### Core Trade-Off

CNCF standards reduce single-cloud lock-in. Teams can run the same C# worker images on both AKS and GKE.

However, cross-cloud standards add real costs:

- Cross-cloud network egress fees.
- Shared layer upkeep for on-call teams.
- Subtle mismatches in broker ack models, ordering rules, and poison-message paths.

## 2. Current State

### Runtimes and Publishing

Our C# services run on .NET 8 and .NET 9 across Azure Kubernetes Service (AKS) and Google Kubernetes Engine (GKE).

Teams publish events in four mixed ways:

- Direct HTTP calls.
- Fire-and-forget background tasks.
- Azure Service Bus queues.
- Google Cloud Pub/Sub topics.

Schema rules and observability vary across teams.

### Databases and Silent Data Loss

Our C# services write to four different databases without a standard outbox pattern:

- SQL Server.
- PostgreSQL.
- Cloud SQL.
- Cosmos DB.

Transient network faults cause dual-write errors on the write side.

On the consumer side, some consumers ack messages before downstream projections commit. Pod restarts or evictions during rollouts then drop data silently.

### Retries and Operations

Each code repo hardcodes its own retry logic:

- Some repos use exponential backoff with jitter.
- Some repos retry at once in tight loops.
- Some repos have no dead-letter queue (DLQ).

One bad payload or slow downstream service can amplify load across Azure and GCP.

Operators must then inspect raw logs in separate cloud consoles.

### Schemas and Local Testing

Teams adopt CloudEvents only in part. Custom headers use mixed casing and uneven trace fields.

Local dev workflows often skip brokers. Other local setups use cloud emulators that behave differently from staging and production.

## 3. Ecosystem of Options

Every option runs C# services on Azure and GCP with a shared CNCF base:

- **CloudEvents** (CNCF spec) for event envelopes.
- **Kubernetes** and **KEDA** for hosting and autoscaling.
- **OpenTelemetry** for traces, metrics, and logs.

The three options differ in transport and runtime design.

| Option | Brokers and Transport | C# Integration | Key Strength |
| --- | --- | --- | --- |
| **Option A: Cloud-Native Brokers + Abstraction** | Azure Service Bus or Event Hubs on Azure; Google Cloud Pub/Sub on GCP. | Dapr building blocks (Pub/Sub, State/Outbox, Dead Letter) or a thin C# port/adapter layer over CloudEvents. | Decouples app code from vendor SDKs while using managed cloud brokers. |
| **Option B: Portable Kafka-Compatible Log** | Kafka wire protocol on AKS and GKE via Strimzi, Redpanda, Confluent, or Event Hubs Kafka Endpoint. | `Confluent.Kafka` and `System.Text.Json` CloudEvents serializers, with CNCF operators and KEDA scalers. | Uniform partitions, replay, and consumer-group offset control across both clouds. |
| **Option C: Lightweight CNCF Messaging (NATS JetStream)** | NATS JetStream on Kubernetes across Azure and GCP. | Shared .NET outbox/inbox library, CloudEvents payloads, and KEDA autoscaling. | Compact CNCF footprint with streams, consumer acks, and dedup windows without JVM/Kafka weight or vendor queue lock-in. |

## 4. Our Constraints

Every option must meet four fixed boundaries.

| Constraint | Requirement |
| --- | --- |
| **Language and Runtime** | Core services use C# (.NET 8 and .NET 9). Services must compile cleanly, run predictably in containers, and emit structured OpenTelemetry traces, metrics, and logs. |
| **Delivery Guarantee** | Production event flows require at-least-once delivery. Consumers must be idempotent, retry safely, and route poison messages to a DLQ. Do not assume best-effort or strictly-once delivery across hops. |
| **Cloud and CNCF Portability** | Workloads must run on both Azure and GCP using CNCF standards and portable Kubernetes primitives. Teams must be able to shift workloads without rewriting C# domain logic. |
| **Operations and Cost** | Teams have finite on-call capacity and strict p99 latency budgets. Teams must watch cross-cloud network egress costs when replicating or bridging events between Azure and GCP. Compliance and data-residency rules may keep tenant data regionalized. |

## 5. Success Metrics

We evaluate all three options against twelve engineering and operational metrics.

| # | Metric | What It Measures | Target |
| --- | --- | --- | --- |
| 1 | **At-Least-Once Delivery & Zero Unintended Loss Rate** | Share of committed outbox events that reach a consumer or DLQ during pod restarts, node drains, or broker faults. | 100% of committed events accounted for. |
| 2 | **End-to-End p99 Delivery Latency** | Time from database commit of the domain event to first consumer handler run. | < 250 ms intra-region; < 1,500 ms cross-cloud. |
| 3 | **Duplicate Handling & Idempotency Success Rate** | Share of duplicate deliveries deduplicated without corrupting read models or repeating side effects. | 100% idempotent under synthetic duplicate and replay chaos tests. |
| 4 | **CNCF Portability & Vendor Lock-In Score** | Share of manifests, scaling rules, event envelopes, and C# messaging interfaces that run unchanged on Azure and GCP. | >= 85% portable config and code. |
| 5 | **Cross-Cloud Egress & Broker Cost Efficiency** | Monthly total cost (broker fees, compute, storage, and inter-cloud egress) per million delivered events at peak volume. | Not stated. |
| 6 | **Consumer Lag Recovery Time (MTTR for Backlog)** | Time for KEDA-scaled C# consumers to drain a 10x traffic spike or 30-minute outage backlog back within SLO without downstream cascades. | Not stated. |
| 7 | **Dead-Letter Quarantine & Replay Accuracy** | Share of poison messages captured with full CloudEvents metadata and replayed cleanly after schema or downstream fixes. | Not stated. |
| 8 | **Outbox Commit-to-Publish Reliability** | How well atomic local transactions plus relay/CDC publishing hold up during database failover and transient broker faults. | Not stated. |
| 9 | **Operational & On-Call Burden Index** | Count of stateful subsystems, custom operators, and failure modes on-call engineers must monitor, upgrade, and patch across both clouds. | Not stated. |
| 10 | **C# Developer Onboarding & Local Testability** | Time for a C# engineer to start a local broker/outbox harness and write an end-to-end test without live Azure or GCP credentials. | Not stated. |
| 11 | **Schema & CloudEvents Conformance Rate** | Share of emitted events that pass CloudEvents v1.0 checks and registered schema checks in CI/CD before release. | Not stated. |
| 12 | **Multi-Region / Cross-Cloud Failover RTO** | Recovery time when a primary broker zone, region, or cloud control plane degrades and traffic shifts to another path. | Not stated. |

## 6. Option Comparison

The table below maps all three options against the twelve success metrics. Cells marked `Not stated` show gaps where the original document did not score that option.

| # | Metric | Option A: Cloud-Native + Dapr | Option B: Kafka-Compatible Log | Option C: NATS JetStream |
| --- | --- | --- | --- | --- |
| 1 | **At-Least-Once & Zero Loss** | Not stated. | Straightforward to enforce centrally with standard producer and consumer interceptors. | Not stated. |
| 2 | **End-to-End p99 Latency** | Benefits from regional managed brokers, if the abstraction avoids extra serialization hops. | Can vary with producer batching, acks config, and rebalance pauses during rolling C# pod updates. | Fast, aided by a lightweight binary footprint. |
| 3 | **Duplicate & Idempotency** | C# services must test against both cloud profiles or risk subtle edge cases. | Not stated. | Reinforced by built-in stream deduplication windows. |
| 4 | **CNCF Portability & Lock-In** | Tempered. Ack semantics, message locking, batch limits, and DLQ rules differ across Service Bus, Event Hubs, and Pub/Sub. | Strong. Partition offsets, consumer groups, and retention windows act the same on both clouds. | High. Runs on Kubernetes across Azure and GCP with CloudEvents payloads. |
| 5 | **Egress & Broker Cost** | Avoids heavy cross-cloud cluster replication cost when events stay regional. | Rises if teams provision managed clusters or cross-cloud mirror/replication links. | Stays lean for regional traffic on existing Kubernetes nodes with no per-message cloud broker bills. |
| 6 | **Lag Recovery (MTTR)** | Not stated. | Strong. Offsets, consumer groups, and retention behave consistently across environments. | Needs strict C# max-deliver limits, nak/term handling, and outbox relay backpressure so slow consumers do not exhaust stream memory or replay loops. |
| 7 | **DLQ Quarantine & Replay** | C# services must test against both cloud profiles or risk subtle edge cases. | Not stated. | Needs strict C# max-deliver limits, nak/term handling, and outbox relay backpressure. |
| 8 | **Outbox Commit-to-Publish** | Not stated. | Not stated. | Needs strict outbox relay backpressure, max-deliver limits, and nak/term handling. |
| 9 | **Ops & On-Call Burden** | Low on broker patching because cloud teams use managed brokers. | Rises sharply if teams self-manage Kafka/Strimzi clusters on both clouds. | Higher. Engineering owns JetStream cluster sizing, stream limits, and storage on both clouds. |
| 10 | **C# Onboarding & Local Test** | Depends on how well Dapr sidecars or local emulators match prod broker quirks without slow startup or hard sidecar debugging. | Requires a local Kafka or Redpanda container alongside SQL/Postgres outbox tables. | Not stated. |
| 11 | **Schema & CloudEvents** | Not stated. | Straightforward to enforce centrally with standard producer and consumer interceptors. | Not stated. |
| 12 | **Multi-Region Failover RTO** | Not stated. | Needs careful partition leadership and ISR tuning rather than a single managed queue failover. | Depends on cluster topology, leaf nodes, or stream mirroring tested under network partitions. |

## 7. Decision and Guardrails

We select **Option B: Portable Kafka-Compatible Event Log on CNCF with CloudEvents and a Shared C# Outbox/Idempotency Library** for core cross-service event delivery.

### Why Option B Wins

Option B gives the best balance across four core needs:

- True at-least-once delivery in C#.
- Strong CNCF portability across Azure and GCP.
- Replayable consumer offsets during incidents.
- Uniform CloudEvents schema checks.

We accept higher initial tuning and ops discipline in return for fewer semantic surprises between Azure and GCP.

### Guardrails

Two rules bound cost and ops risk:

- **Prefer managed brokers:** Use a managed Kafka-compatible service where available instead of heavy self-managed clusters.
- **Keep regional data local:** Replicate across clouds only for events that teams intentionally share, not for chatty internal traffic.

## 8. Architecture and Rollout Plan

We split the design into five layers so C# domain logic stays decoupled from transport details.

### Layer 1: C# Domain and Transactional Outbox

Each C# service writes domain state and outbox records inside the same database transaction.

| Outbox Field (CloudEvents v1.0) | Purpose |
| --- | --- |
| `id` | Unique event ID used for inbox deduplication. |
| `type` | Event type name. |
| `source` | Emitting service URI. |
| `subject` | Target entity or aggregate. |
| `time` | Event creation timestamp. |
| `datacontenttype` | Payload media type. |
| `tenantid` / `partitionkey` | Tenant scope and partition routing key. |
| `data` | JSON event payload. |

A background relay or CDC publisher handles delivery:

- Read unpublished outbox rows in ordered batches.
- Publish to the Kafka-compatible topic with idempotent producer settings and trace headers.
- Mark rows as published after the broker confirms receipt.
- Retry transient faults with exponential backoff and jitter without dropping rows.

### Layer 2: Event Envelope, Schema, and Topic

All teams follow one shared contract:

- Name topics using `domain.subdomain.event-name.v1`.
- Use tenant or aggregate ID as the partition key when per-entity order matters.
- Use independent partition keys when throughput matters more than order.
- Enforce CloudEvents v1.0 headers and JSON Schema checks in CI/CD.
- Route unparseable or repeatedly failing messages after `N` tries to a `.dlq.v1` topic.

Each `.dlq.v1` message stores four fields so operators can inspect and replay safely:

- Original headers.
- Error reason.
- Attempt count.
- Failure timestamp.

### Layer 3: C# Consumer and Idempotency

A shared .NET consumer host wraps `Confluent.Kafka` and enforces safe handling:

- Extract OpenTelemetry context from incoming headers.
- Check an inbox store before applying side effects.
- Key the inbox store by CloudEvents `id` and consumer group or handler name.
- Commit consumer offsets only after durable state and inbox writes succeed, or after routing a poison message to the DLQ.
- Back off on transient downstream faults instead of committing early offsets.

### Layer 4: Kubernetes, KEDA, and CNCF Runtime

Teams run C# services on AKS and GKE with portable manifests:

- Package C# producers, consumers, and supporting components with portable Helm or Kustomize manifests.
- Authenticate with Azure Workload Identity on AKS and GKE Workload Identity Federation on GCP, never static long-lived secrets.
- Use KEDA scalers driven by topic lag metrics to scale consumers up during spikes and down during quiet periods.
- Configure liveness and readiness probes.
- Add `SIGUSR1` and `SIGTERM` shutdown hooks so in-flight batches finish before pods stop.

### Layer 5: Infrastructure, Observability, and Walking Skeleton

Modular Terraform provisions shared infra across Azure and GCP:

- Kafka-compatible clusters.
- TLS and mTLS endpoints.
- Network policies.
- Alert rules.

Services emit six OpenTelemetry metrics to our shared observability stack:

| Metric | What It Tracks |
| --- | --- |
| Outbox backlog age | How long unpublished rows wait in the outbox. |
| Publish latency | Time to publish batches to the broker. |
| Consumer lag | Unread offset backlog per consumer group. |
| Duplicate rate | Share of events caught by the inbox store. |
| DLQ count | Volume of poison messages routed to `.dlq.v1`. |
| Handler duration | Time spent processing each event. |

Before migrating core production flows, we will ship a **Walking Skeleton** on one non-critical C# event flow across one Azure and one GCP environment. It must prove five behaviors end to end:

- Outbox commit.
- At-least-once delivery.
- Duplicate injection handling.
- DLQ replay.
- KEDA lag-based scaling.
