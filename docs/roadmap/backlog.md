# Roadmap and implementation backlog

## Release milestones

| Version | Outcome |
|---|---|
| v0.1.0 | Foundational architecture and engineering baseline |
| v0.2.0 | Identity, tenancy, model gateway, coordinator |
| v0.3.0 | Conversations and persistent memory |
| v0.4.0 | Agent registry and durable execution |
| v0.5.0 | Operational intelligence and first desktop node |
| v0.6.0 | Strategic objectives and planning |
| v0.7.0 | Proactive workflows and event-driven behavior |
| v0.8.0 | Mobile and edge nodes |
| v0.9.0 | Reliability, security, and operational hardening |
| v1.0.0 | Stable platform release |

## Epics

### E01 — Project foundation (P0)
Go module, configuration, structured logging, health/readiness, Docker, CI, linting, test harness, local development environment.

### E02 — Identity and tenancy (P0)
Users, tenants, memberships, workspaces, authentication, tenant context middleware, RLS, composite ownership constraints, isolation tests.

### E03 — Model gateway (P0)
Provider-neutral interface, first provider adapter, structured output, streaming, timeout/retry, model profiles, routing metadata, redaction.

### E04 — Intelligence coordinator (P0)
Request envelope, intent contract, context assembly, domain routing, coordinator lifecycle, structured response contract.

### E05 — Memory fabric (P0)
Memory types, persistence, provenance, access-aware retrieval, versioning/deletion lifecycle, embedding adapter boundary.

### E06 — Agent runtime (P1)
Agent contracts, registry, versioning, capability declarations, lifecycle, assignment and invocation protocol.

### E07 — Execution fabric (P0)
Tool contracts, registry, execution gateway, durable state machine, idempotency, cancellation, retries, structured logs, result verification.

### E08 — Strategic intelligence (P1)
Objectives, success criteria, plan generation/versioning, dependencies, approval, progress and outcome evaluation.

### E09 — Event fabric (P0)
Event envelope and schemas, JetStream integration, transactional outbox, idempotent consumers, retries, dead-letter handling.

### E10 — Trust fabric (P0)
Capability registry, policy evaluation, approval workflow, audit trail, revocation, security test suite.

### E11 — FRIDAY device runtime (P1)
Node registration, independent identity, secure connection, capability negotiation, task delivery, interruption/recovery.

### E12 — Experience layer (P1)
Conversation API/UI, activity timeline, approval inbox, agent/device status, memory inspection and controls.

## Definition of done

- Acceptance criteria and tests are present.
- Tenant/workspace context is explicit.
- Authorization is enforced at the boundary and in domain operations.
- State transitions are validated and durable.
- Logs/traces include correlation identifiers without leaking secrets.
- API/event contracts are documented and versioned.
- Failure and retry behavior is tested.
- User-visible side effects are auditable and approval-gated where required.

## Initial non-functional targets

- Initial hosted availability target: 99.5%.
- p95 below 300 ms for simple non-LLM API operations under agreed test load.
- Durable task state across process restarts.
- Authorization before every protected operation.
- Automated backup and restore verification.
- Cancellation and retry support for long-running tasks.
- Tenant isolation covered by automated security tests.

These are initial targets to validate, not claims of current performance.
