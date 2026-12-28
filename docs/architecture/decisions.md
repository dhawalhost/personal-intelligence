# Architecture decision records

Status: accepted baseline for v0.1.0. Revisit decisions when evidence or product requirements change; document changes as new ADRs.

| ADR | Decision | Rationale |
|---|---|---|
| ADR-001 | Go modular monolith | Fast iteration with enforceable boundaries and lower operational complexity. |
| ADR-002 | Multi-tenant foundation | Tenant and workspace isolation are core correctness properties. |
| ADR-003 | PostgreSQL system of record | Transactions, relational integrity, JSON support, and mature operational tooling. |
| ADR-004 | NATS JetStream | Durable asynchronous messaging without coupling domains to synchronous calls. |
| ADR-005 | Shared Intelligence Fabric | JARVIS, FRIDAY, and Strategic Engine reuse memory, context, policy, and execution. |
| ADR-006 | Provider-independent model gateway | Avoid provider lock-in; route by capability, sensitivity, latency, cost, and availability. |
| ADR-007 | Durable execution state machines | Work must survive restarts, retries, worker loss, and network interruption. |
| ADR-008 | Capability-based authorization | Agents and devices receive bounded, revocable authority. |
| ADR-009 | Hybrid memory architecture | Relational metadata plus semantic retrieval and graph-like relationships. |
| ADR-010 | Independent device identities | Nodes are separately authenticated and receive only explicitly granted work. |
| ADR-011 | Explicit human approval | Sensitive operations require human authorization regardless of model confidence. |
| ADR-012 | No premature microservices | Extract services only when scaling, ownership, or isolation needs justify it. |

## Additional constraints

- PostgreSQL row-level security supplements, but does not replace, application authorization.
- Broker subjects are routing constructs, not authorization boundaries.
- At-least-once delivery is assumed; consumers must be idempotent.
- External side effects cannot be made exactly-once by database transactions alone.
- Plans are versioned; approval applies to a specific immutable plan version.
- Approval binds to the exact action, target, and parameters.
