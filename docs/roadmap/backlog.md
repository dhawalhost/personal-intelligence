# Roadmap and implementation backlog

The roadmap is capability-oriented. Version numbers are planning milestones, not claims that work is implemented. The v0.2.0 foundation consolidation introduces additional design work and should be reconciled with actual repository status before release tagging.

## Foundation gates

### F00 — Product and authority foundation (P0)
Identity Constitution, product vision, single-owner authority, principal model, autonomy L0–L5, decision hierarchy, and reconciliation plan for current E02 tenant/workspace code.

### F01 — Trust and policy foundation (P0)
Capability registry, policy evaluation, exact-operation approvals, revocation, audit, owner emergency stop, and adversarial authorization tests.

### F02 — Context and reasoning contracts (P0)
Intent contract, context snapshot, evidence/provenance model, uncertainty representation, decision record, structured output validation, and evaluation harness.

### F03 — Hybrid memory and knowledge (P0)
PostgreSQL canonical records, pgvector adapter, lexical/structured retrieval, memory classes, provenance, correction, supersession, retention, deletion propagation, and owner inspection.

### F04 — Durable execution and verification (P0)
Shared execution contract, Go-native workers, isolated untrusted runtime, durable state machine, idempotency, cancellation, retry, uncertain-side-effect reconciliation, independent verification, and audit evidence.

### F05 — Model gateway and governance (P0)
Provider-neutral adapters, task profiles, sensitivity-aware routing, structured output validation, timeout/retry/fallback, model/prompt versioning, cost/latency tracking, and regression evaluation.

## Product capability sequence

| Milestone | Outcome |
|---|---|
| v0.1.x | Existing project scaffold and initial identity implementation |
| v0.2.x | Consolidated product/authority/architecture foundation and reconciled identity boundary |
| v0.3.x | Context, conversations, reasoning contracts, and persistent hybrid memory |
| v0.4.x | Agent registry, capability governance, approvals, and durable execution |
| v0.5.x | Operational intelligence, verification, and first controlled device node |
| v0.6.x | Objectives, strategic planning, and outcome evaluation |
| v0.7.x | Governed proactive workflows and attention management |
| v0.8.x | Mobile/desktop/edge experience and owner control center |
| v0.9.x | Learning governance, privacy lifecycle, reliability, and operational hardening |
| v1.0.0 | Stable personal intelligence platform |

## Cross-cutting epics

- **Identity and owner scope:** owner identity, authentication, principal lifecycle, workspace organization, RLS, owner isolation, and delegated access only if approved.
- **Experience and control center:** conversation, activity timeline, approvals, memory controls, agent/device registry, permissions, proactive settings, export, pause, and shutdown.
- **Events and orchestration:** versioned envelopes, transactional outbox, idempotent consumers, retries, DLQ, scheduling, and workflow state.
- **Security and privacy:** untrusted input handling, data classification, consent, retention, deletion, backup semantics, supply-chain controls, and security testing.
- **Reliability:** SLOs, RPO/RTO, backup/restore tests, graceful degradation, backpressure, provider health, and recovery.
- **Reusable ecosystem:** adopt nqjson, Orphyl, gokit, Flagura, or other projects only after toolchain, API, license, security, quality, and ownership review.

## Definition of done

- Acceptance criteria and tests are present.
- Owner scope and principal identity are explicit.
- Authorization is enforced at boundaries and in domain operations.
- State transitions are validated and durable.
- Logs/traces include correlation identifiers without leaking secrets.
- API/event contracts are documented and versioned.
- Failure, retry, cancellation, recovery, and uncertain side effects are tested.
- User-visible side effects are auditable and approval-gated where required.
- Owner inspection, pause/revoke, and recovery controls exist for the capability.
- Documentation status accurately distinguishes proposed, implemented, tested, and operationally verified.

## Initial non-functional targets

- Initial hosted availability target: 99.5%.
- p95 below 300 ms for simple non-LLM API operations under agreed test load.
- Durable task state across process restarts.
- Authorization before every protected operation.
- Automated backup and restore verification.
- Cancellation and retry support for long-running tasks.
- Owner isolation covered by automated security tests.

These are initial targets to validate, not claims of current performance.
