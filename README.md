# MARLOW

**MARLOW** — **M**emory-**A**ware **R**easoning, **L**earning and **O**rchestration **W**ingman.

**Foundation:** v0.2.0 proposed consolidation  
**Primary language:** Go  
**Initial product model:** single-owner personal intelligence system  
**Architecture:** Go modular monolith with owner-scoped data, durable event and execution fabrics

MARLOW is a persistent personal intelligence ecosystem that understands its owner's context, remembers meaningful information with provenance, reasons under uncertainty, helps the owner decide, anticipates relevant needs, and executes authorized work with verification and accountability.

The GitHub repository intentionally remains named `personal-intelligence`; MARLOW is the product name.

## Intelligence domains

- **JARVIS — Cognitive intelligence:** conversation, intent interpretation, context retrieval, reasoning, knowledge, and decision support.
- **FRIDAY — Operational intelligence:** authorized observation, integrations, devices, workflow execution, and verification.
- **Strategic Engine — Strategic intelligence:** objectives, planning, prioritization, progress, and outcome evaluation.

These are logical domains within one platform, not separate services by default.

## Core architecture principles

1. One human owner holds ultimate authority in the initial personal deployment.
2. Owner-scoped data boundaries are canonical; workspaces organize but do not confer authority.
3. Start with a Go modular monolith and preserve clear domain boundaries.
4. PostgreSQL is the canonical system of record; pgvector supports semantic retrieval.
5. NATS JetStream supports durable asynchronous events with transactional outbox and idempotent consumers.
6. Models are provider-independent and never receive implicit authority.
7. Capabilities and policies authorize every protected operation.
8. Trusted deterministic work runs in Go workers; untrusted workloads use isolated runtimes.
9. Long-running work is durable, resumable, observable, and independently verified.
10. Learning and proactivity are governed; neither can expand authority.

## Documentation

### Foundation
- [Foundation assessment and consolidation](docs/foundation/assessment-and-consolidation.md)
- [Identity Constitution](docs/product/identity-constitution.md)
- [Product vision](docs/product/vision.md)

### Architecture
- [Architecture overview](docs/architecture/overview.md)
- [Architecture decision index](docs/architecture/decisions.md)
- [Reasoning, context, memory and knowledge](docs/architecture/reasoning-context-memory.md)
- [Autonomy, governance and execution](docs/architecture/autonomy-governance-and-execution.md)
- [Proactive intelligence, learning and model governance](docs/architecture/proactive-learning-model-governance.md)
- [Owner control and operational lifecycle](docs/architecture/owner-control-and-operational-lifecycle.md)
- [Reusable technology ecosystem](docs/architecture/reusable-technology-ecosystem.md)

### Domain and engineering
- [Domain model](docs/domain/model.md)
- [PostgreSQL data model](docs/data/postgresql.md)
- [API conventions](docs/api/conventions.md)
- [Trust and security](docs/security/trust-and-security.md)
- [Events and execution](docs/runtime/events-and-execution.md)
- [Roadmap and backlog](docs/roadmap/backlog.md)
- [First vertical slice](docs/implementation/first-vertical-slice.md)

### Architecture decisions
- [ADR-0001 Dual-mode intelligence](docs/architecture/adr/0001-dual-mode-intelligence.md)
- [ADR-0002 Owner authority and scope](docs/architecture/adr/0002-owner-authority-and-scope.md)
- [ADR-0003 Autonomy and approval](docs/architecture/adr/0003-autonomy-and-approval-model.md)
- [ADR-0004 Hybrid memory and knowledge](docs/architecture/adr/0004-hybrid-memory-and-knowledge.md)
- [ADR-0005 Hybrid agent execution](docs/architecture/adr/0005-hybrid-agent-execution.md)
- [ADR-0006 Proactive attention and learning](docs/architecture/adr/0006-proactive-attention-and-learning.md)

## Quick start

Requirements: Go 1.24+; Docker Compose is recommended for local infrastructure.

```bash
make test
make lint
make run

# Or start the containerized stack
docker compose up --build
```

The initial API exposes:
- `GET /healthz` — process liveness.
- `GET /readyz` — basic readiness response; dependency checks will be added as PostgreSQL and NATS clients are integrated.

The initial server does not yet use PostgreSQL or NATS; the Compose services establish local development dependencies for upcoming milestones.

## Implementation status

The repository contains the initial Go project foundation and identity/tenancy implementation artifacts. The new v0.2.0 documents are a proposed consolidated design baseline; they do not claim that reasoning, memory, execution, proactive intelligence, or owner-control capabilities are already implemented. Verify code and tests before marking any capability complete.
