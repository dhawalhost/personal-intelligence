# ADR-0002: Owner Authority and Data Scope

- **Status:** Proposed
- **Date:** 2026-12-28
- **Decision owners:** MARLOW product owner and architecture maintainers

## Context

The repository's current E02 foundation uses tenants, memberships, workspaces, and tenant-scoped RLS. A later implementation decision established MARLOW as a single-owner personal system initially, with owner-scoped data boundaries and future extensibility. These concepts must not create competing ownership authorities.

## Decision

MARLOW v0.x is a single-owner personal system. The human instance owner is the ultimate authority for personal data, permissions, integrations, agents, and shutdown.

- `owner_id` is the canonical ownership boundary for owner-scoped data and relationships.
- Workspaces organize context and projects but do not confer ownership.
- Existing tenant/workspace constructs may remain temporarily as subordinate organizational scopes where technically useful, but they must not substitute for owner checks.
- Any delegated human access is deferred and must be explicit, scoped, revocable, and subordinate to the instance owner.
- Agents, devices, and services are distinct principals with bounded capabilities; they are not owners.
- The migration from the current tenant-centric E02 implementation must be planned and tested before expanding owner-scoped domain tables. Do not add an inconsistent second source of truth.

## Consequences

- Identity, repository, migrations, RLS, and tests need a coherent owner-scoped contract.
- Cross-owner isolation becomes a first-class security invariant.
- A personal tenant/workspace may be used as a compatibility or organizational container, but not as the authority source.
- Future multi-owner hosting requires a separate ADR and explicit migration, not an implicit assumption.

## Rejected alternatives

- Treat current multi-tenant SaaS semantics as the final product requirement: conflicts with the single-owner initial product decision.
- Remove all workspace organization immediately: unnecessary; workspaces can still help organize context.
- Use both owner_id and tenant_id as independent authority boundaries: creates ambiguity and inconsistent authorization.
