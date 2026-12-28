# E02 — Identity and tenancy implementation

> **Implementation record / reconciliation required:** This document describes the current E02 tenant-centric implementation, not the final MARLOW ownership target. The consolidated product decision is single-owner with canonical owner-scoped data boundaries. See [ADR-0002](../architecture/adr/0002-owner-authority-and-scope.md). Do not extend tenant-centric assumptions into new domain tables until the reconciliation plan is accepted.

## Scope

E02 establishes the tenant, user, membership, workspace, session, and service-principal persistence model. It includes the identity domain model, application services, PostgreSQL repository, migrations, and PostgreSQL-backed integration tests. It does not implement password authentication, OAuth/OIDC, invitation delivery, or HTTP handlers.

## Current implementation model

- A **user** is a global human identity. The normalized email is globally unique.
- A **tenant** is the current implementation's security and administrative boundary.
- A **tenant membership** grants a user a role within a tenant.
- A **workspace** is a resource scope inside one tenant.
- A **workspace membership** grants a tenant member access to a workspace.
- A **service principal** represents an agent, device, or service and is currently tenant-scoped.
- A **session** stores only a token hash, never the bearer token.

Tenant membership roles: owner, admin, member, viewer. Workspace roles: owner, admin, editor, viewer. Workspace kinds: personal and shared.

## Database isolation and RLS guarantees

Migration `000001_identity_tenancy.up.sql` enables and forces row-level security on tenant-owned tables. Repository operations start a transaction and set transaction-local context before accessing tenant-owned rows:

```sql
SELECT set_config('marlow.tenant_id', $1, true);
SELECT set_config('marlow.user_id', $2, true);
```

The third argument `true` makes each setting transaction-local. Never use session-level tenant context with pooled connections. The context and protected queries must run on the same transaction.

**Important trust boundary:** PostgreSQL custom settings such as `marlow.tenant_id` and `marlow.user_id` are context values, not authenticated identity credentials. The application runtime role can set these values. RLS policies using them protect against accidental omission of tenant predicates and constrain ordinary repository query paths; they do not independently prove that the supplied user or tenant belongs to the caller. A caller able to execute arbitrary SQL as the runtime role may set another context. RLS must therefore not be described as protection against a compromised application runtime role or arbitrary SQL execution.

The identity service and repository methods in E02 are trusted internal application interfaces. Their ID arguments must only be populated by a trusted caller. Any future HTTP/API handler must derive the user ID from a successfully verified authentication principal and resolve the requested tenant against that principal's active membership. It must never accept actor, user, or tenant identity as authoritative merely because it appeared in a request body, path, header, or query parameter. Authentication middleware and this principal-to-use-case adapter are not implemented in E02 and are a required integration contract before exposing these use cases externally.

The runtime database role must be a dedicated non-owner role without `SUPERUSER` or `BYPASSRLS`. Migration ownership and runtime access must use separate roles. `FORCE ROW LEVEL SECURITY` subjects table owners to policies during ordinary queries, but it does not prevent an owner from altering the table or its policies; non-ownership remains a required control.

## Security requirements

- Hash high-entropy session tokens with SHA-256 before persistence; return raw tokens only once.
- Use TLS for all remote traffic and secure, HttpOnly, SameSite cookies for browser sessions.
- Rotate and revoke sessions; enforce absolute and idle expiry in application logic.
- Do not log passwords, bearer tokens, session hashes, or credential material.
- Account registration and tenant bootstrap require a narrowly scoped trusted path because RLS intentionally prevents anonymous user enumeration.
- Derive tenant context from authenticated membership; never trust client-supplied tenant IDs.
- Test with multiple tenants and attempt cross-tenant reads, writes, foreign-key references, and workspace membership escalation.
- Keep migration credentials separate from application runtime credentials.

## Application service boundary

The identity application layer exposes a repository-backed service for two use cases:

- `CreateTenant`: creates a tenant for an existing, trusted user ID and atomically creates the owner membership, initial personal workspace, and workspace-owner membership.
- `CreateSharedWorkspace`: requires an active tenant membership with the owner or admin role. The repository repeats this authorization check under a transaction and locks the membership row to avoid a time-of-check/time-of-use race with concurrent role changes.

These service methods are not authentication endpoints. Their actor/user/tenant ID parameters are trusted inputs, not proof of authentication. Until an authentication layer exists, callers must be trusted internal code and must not forward unvalidated request values.

## PostgreSQL repository

`PostgresRepository` implements the application repository contract using `database/sql`. Each tenant-scoped operation opens a transaction and sets `marlow.tenant_id` and `marlow.user_id` with transaction-local `set_config(..., true)` before accessing tenant-owned rows.

Tenant bootstrap generates application-side UUIDs so tenant context can be set before the first insert. It creates the tenant, owner membership, initial personal workspace, and workspace-owner membership atomically. Shared-workspace creation re-reads and locks the active tenant membership inside the write transaction, then creates the workspace and owner membership atomically.

The repository accepts an already configured `*sql.DB`; driver selection and connection configuration remain in the composition root. Use a dedicated non-owner database role without `BYPASSRLS` for runtime access.

## Live PostgreSQL repository integration tests

The Go integration suite is in `internal/identity/postgres_repository_integration_test.go`. It uses a separate administrative connection only to seed and clean up users; all application repository operations run through the dedicated `marlow_runtime` role.

Set these environment variables against a database where the identity migration and `migrations/tests/identity_tenancy_rls.sql` have already run:

- `MARLOW_TEST_ADMIN_DATABASE_URL`: administrative database connection.
- `MARLOW_TEST_DATABASE_URL`: application runtime connection as `marlow_runtime`.

Run:

```sh
go test -race ./internal/identity -run '^TestPostgresRepositoryIntegration$' -v
```

The suite verifies that the runtime role is neither superuser nor BYPASSRLS and does not own protected tables; tenant bootstrap creates the owner and personal workspace membership; owner-only shared-workspace authorization is enforced; failed workspace creation leaves no partial state; and cross-tenant reads/writes are rejected.

The PostgreSQL CI job provisions the runtime role, applies the SQL RLS checks, and runs this Go repository integration suite. A green run is required before E02 can be considered validated.

## Deferred work

- Authentication credential lifecycle and login/refresh/logout endpoints.
- A verified authenticated-principal boundary connecting HTTP handlers to identity use cases.
- Invitation and membership-management use cases.
- OpenAPI contracts for identity and tenancy.

## Required reconciliation before further identity expansion

1. Define owner identity as the canonical authority boundary in domain contracts.
2. Decide whether the current tenant is retained as a one-owner personal container or replaced by a simpler owner scope; it must not be a second authority truth.
3. Define how service principals, agents, devices, sessions, workspaces, and all future owner-scoped rows reference owner identity.
4. Design data backfill and migration from existing tenant IDs.
5. Align repository methods and transaction-local RLS context with the chosen owner contract.
6. Add cross-owner tests for API, repository, worker, event-consumer, and background-job paths.
7. Document rollback and recovery before production migration.

## Migration notes

The up migration is transactional and uses PostgreSQL's built-in `gen_random_uuid()`. The down migration drops the E02 tables and is destructive. Run it only in disposable environments or after an explicit data migration plan.
