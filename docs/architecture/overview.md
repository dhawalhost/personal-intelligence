# Architecture overview

## Architectural style

A Go modular monolith with explicit domain boundaries, durable asynchronous processing, and extraction-ready interfaces. Logical components do not imply separate deployable services. Split processes only when operational evidence justifies it.

## Logical layers

1. **Experience:** web, desktop, mobile, voice, and device interfaces.
2. **API gateway:** authentication, request validation, owner/workspace context, rate limits, and API versioning.
3. **Intelligence coordinator:** intent routing, context assembly, domain selection, orchestration, and response composition.
4. **Intelligence domains:** JARVIS, FRIDAY, and Strategic Engine.
5. **Shared intelligence fabric:** memory, knowledge, context, reasoning, learning, evaluation, and model routing.
6. **Governance fabric:** identity, capabilities, policy, approvals, consent, audit, and owner control.
7. **Execution fabric:** agents, tools, workflows, scheduler, isolated runtimes, verification, and recovery.
8. **Event fabric:** durable event distribution, outbox, retries, and dead-letter handling.
9. **Connected environments:** desktop/mobile/edge nodes and external APIs.

## Core infrastructure

- Go for application and worker processes.
- PostgreSQL as canonical system of record; pgvector supports semantic retrieval.
- NATS JetStream for durable event distribution.
- Provider-independent model gateway.
- OpenTelemetry-compatible traces, metrics, and structured logs.
- Object storage may be introduced for large artifacts; ownership metadata and lifecycle remain authoritative in PostgreSQL.

## Authority and scope

The initial product is a single-owner personal system. The human owner is the canonical authority for owner-scoped data, capabilities, integrations, agents, devices, and shutdown. Workspace is an organizational/context scope subordinate to owner authority.

The repository currently contains tenant/workspace-oriented E02 implementation artifacts. They must be reconciled with the owner authority decision before additional owner-scoped domain tables are introduced. Do not treat tenant_id and owner_id as independent competing security authorities. See [ADR-0002](adr/0002-owner-authority-and-scope.md).

## Key runtime flows

### Conversational flow

Request → authenticate principal → resolve owner and workspace scope → coordinator → intent resolution → authorized context and memory retrieval → reasoning → response or decision proposal.

### Action flow

Objective/task → plan → capability check → policy evaluation → approval if required → execution gateway → Go worker or isolated runtime/tool/device → independent verification → durable result → audit and governed memory update.

### Proactive flow

Authorized source/event/schedule → attention and initiative policy → context assembly → reasoning → defer/notify/recommend/approval/execute → verification → outcome evaluation.

### Event flow

Domain transaction + outbox record → publisher → JetStream → idempotent consumer → validated owner scope → state transition → resulting event.

## Dependency rules

- Domain packages do not import transport or infrastructure implementations.
- Domain logic depends on interfaces owned by the consuming domain.
- All tool execution passes through the execution gateway.
- No model-generated code gets direct database, credential-store, or host access.
- Cross-domain communication uses explicit interfaces or versioned events.
- Avoid circular dependencies.
- Every request and background job carries explicit owner and applicable workspace context.
- Authorization is evaluated by trusted application policy; broker subjects and model prompts are not security boundaries.

## Deployment evolution

Start with one central server process plus worker/scheduler roles as needed, PostgreSQL, and NATS. Keep process boundaries operational rather than prematurely turning every module into a service. Device nodes authenticate independently and connect outbound using scoped credentials. Local execution may be introduced behind the same authorization and execution contracts.
