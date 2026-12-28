# MARLOW

**MARLOW** — **M**emory-**A**ware **R**easoning, **L**earning and **O**rchestration **W**ingman.

**Version:** v0.1.0  
**Status:** Foundational architecture and initial Go foundation  
**Primary language:** Go  
**Initial deployment:** Self-hosted central server  
**Architecture:** Multi-tenant, event-driven modular monolith

MARLOW is a persistent, trustworthy intelligence ecosystem that combines conversational cognition, operational execution, and strategic planning behind a shared memory, policy, and execution fabric.

The GitHub repository intentionally remains named `personal-intelligence`; MARLOW is the product name.

## Intelligence domains

- **JARVIS — Cognitive intelligence:** conversation, intent interpretation, context retrieval, reasoning, and response.
- **FRIDAY — Operational intelligence:** observation, monitoring, task dispatch, device communication, workflow state, and verification.
- **Strategic Engine — Strategic intelligence:** objectives, goal decomposition, planning, scenario evaluation, delegation proposals, and outcome evaluation.

These are logical domains within one platform, not separate services at the outset.

## Engineering principles

1. Multi-tenant foundations from day one; personal workspaces are the first use case.
2. Start with a Go modular monolith and preserve extraction-ready boundaries.
3. PostgreSQL is the canonical system of record.
4. Durable asynchronous work flows through NATS JetStream.
5. Models are provider-independent and never receive implicit authority.
6. Every action is mediated by capabilities, policies, and the execution gateway.
7. Long-running work is durable, resumable, observable, and auditable.
8. Sensitive operations require explicit human approval.
9. Tenant isolation is enforced in the application and database.
10. Verify outcomes; do not equate tool invocation with success.

## Quick start

Requirements: Go 1.24+; Docker Compose is recommended for local infrastructure.

```bash
# Run unit tests and static analysis
make test
make lint

# Start the API locally
make run

# Or start the containerized stack
docker compose up --build
```

The initial API exposes:
- `GET /healthz` — process liveness.
- `GET /readyz` — currently a basic readiness response; dependency checks will be added as PostgreSQL and NATS clients are integrated.

The initial server does not yet use PostgreSQL or NATS; the Compose services establish the local development dependencies for upcoming milestones.

## Documentation

- [Product vision](docs/product/vision.md)
- [Architecture overview](docs/architecture/overview.md)
- [Architecture decision records](docs/architecture/decisions.md)
- [Domain model](docs/domain/model.md)
- [API conventions](docs/api/conventions.md)
- [Data model](docs/data/postgresql.md)
- [Trust and security](docs/security/trust-and-security.md)
- [Event and execution model](docs/runtime/events-and-execution.md)
- [Roadmap and backlog](docs/roadmap/backlog.md)
- [First vertical slice](docs/implementation/first-vertical-slice.md)

## Initial implementation sequence

Repository foundation → identity and tenancy → database isolation → model gateway → intelligence coordinator → conversation and context → memory → objectives and tasks → agent registry → execution gateway → policy and approval → end-to-end intelligence loop.

## Status

The repository contains the v0.1.0 architecture baseline and the first E01 project-foundation scaffold. The implementation should follow the documented decisions and record material deviations as ADRs.
