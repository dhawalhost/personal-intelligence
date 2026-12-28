# Architecture decision records

**Status:** Consolidated decision index for the v0.2.0 proposed foundation.

The Identity Constitution defines product identity and fundamental trust principles. ADRs record accepted architecture decisions. The v0.2.0 consolidation documents are proposed until reviewed and accepted. A proposed ADR must not be treated as implemented merely because it is documented.

| ADR | Decision | Status |
|---|---|---|
| ADR-0001 | Dual-mode intelligence and continuous lifecycle | Accepted baseline; autonomy section superseded by ADR-0003 |
| ADR-0002 | Owner authority and data scope | Proposed |
| ADR-0003 | Six-level autonomy and approval model | Proposed |
| ADR-0004 | Hybrid memory and knowledge architecture | Proposed; reflects previously agreed PostgreSQL + pgvector direction |
| ADR-0005 | Hybrid agent execution runtime | Proposed; reflects previously agreed Go workers + isolated workloads direction |
| ADR-0006 | Governed proactivity and learning | Proposed |
| ADR-001 | Go modular monolith | Existing baseline |
| ADR-002 | Multi-tenant foundation | Existing implementation decision; requires reconciliation with ADR-0002 before further domain expansion |
| ADR-003 | PostgreSQL system of record | Existing baseline |
| ADR-004 | NATS JetStream | Existing baseline |
| ADR-005 | Shared Intelligence Fabric | Existing baseline |
| ADR-006 | Provider-independent model gateway | Existing baseline |
| ADR-007 | Durable execution state machines | Existing baseline |
| ADR-008 | Capability-based authorization | Existing baseline |
| ADR-009 | Hybrid memory architecture | Existing baseline; refine through ADR-0004 |
| ADR-010 | Independent device identities | Existing baseline |
| ADR-011 | Explicit human approval | Existing baseline; refine through ADR-0003 |
| ADR-012 | No premature microservices | Existing baseline |

## Global constraints

- Application authorization remains mandatory; RLS is defense in depth.
- Owner identity is the canonical personal-data authority boundary. Workspace/tenant scopes cannot silently substitute for it.
- Broker subjects are routing constructs, not authorization boundaries.
- At-least-once delivery is assumed; consumers must be idempotent.
- External side effects cannot be made exactly-once by database transactions alone.
- Plans are versioned; approval applies to a specific immutable plan version and exact operation parameters.
- Model confidence never grants permission.
- Verification is distinct from tool success.
- Learning cannot expand capabilities or weaken policy.

## Reconciliation requirement

Before expanding identity-dependent domain tables, reconcile the current tenant-centric E02 schema, migrations, repository interfaces, and RLS tests with the single-owner decision. Do not maintain two competing ownership truths. Record the migration plan and tests in a follow-up ADR before implementation.
