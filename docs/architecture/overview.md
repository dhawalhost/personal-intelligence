# Architecture overview

## Architectural style

A Go modular monolith with explicit domain boundaries, durable asynchronous processing, and extraction-ready interfaces. Logical components do not imply separate deployable services. Split processes only when operational evidence justifies it.

## Logical layers

1. **Experience:** web, desktop, mobile, voice, and device interfaces.
2. **API gateway:** authentication, request validation, tenant/workspace context, rate limits, and API versioning.
3. **Intelligence coordinator:** intent routing, context assembly, domain selection, orchestration, and response composition.
4. **Intelligence domains:** JARVIS, FRIDAY, and Strategic Runtime.
5. **Shared intelligence fabric:** memory, knowledge, context, policy, evaluation, and model routing.
6. **Execution fabric:** agents, tools, workflows, scheduler, sandbox, verification, and approvals.
7. **Event fabric:** durable event distribution, outbox, retries, and dead-letter handling.
8. **Connected environments:** desktop/mobile/edge nodes and external APIs.

## Core infrastructure

- Go for application and worker processes.
- PostgreSQL as canonical system of record; use tenant-aware composite keys and row-level security.
- NATS JetStream for durable event distribution.
- Provider-independent model gateway.
- OpenTelemetry-compatible traces, metrics, and structured logs.
- Object storage may be introduced for large artifacts; metadata and ownership remain in PostgreSQL.

## Key runtime flows

### Conversational flow
Request → authenticate → resolve tenant/workspace → coordinator → intent resolution → context and memory retrieval → model reasoning → policy evaluation → response.

### Action flow
Objective/task → plan → capability check → policy evaluation → approval if required → execution gateway → tool/agent/device → independent verification → durable result → audit and memory update.

### Event flow
Transaction + outbox record → publisher → JetStream → idempotent consumer → state transition → resulting event.

## Dependency rules

- Domain packages do not import transport or infrastructure implementations.
- Domain logic depends on interfaces owned by the consuming domain.
- All tool execution passes through the execution gateway.
- No model-generated code gets direct database, credential-store, or host access.
- Cross-domain communication uses explicit interfaces or versioned events.
- Avoid circular dependencies.
- Every request and background job carries explicit tenant/workspace context where applicable.

## Deployment evolution

Start with one server process plus worker/scheduler roles as needed, PostgreSQL, and NATS. Keep process boundaries operational rather than prematurely turning every module into a service. Device nodes authenticate independently and connect outbound using scoped credentials.
