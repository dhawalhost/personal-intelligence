# E02 — Identity and tenancy implementation

## Scope

E02 establishes the tenant, user, membership, workspace, session, and service-principal persistence model. It does not yet implement password authentication, OAuth/OIDC, invitation delivery, or API handlers.

## Ownership model

- A **user** is a global human identity. The normalized email is globally unique.
- A **tenant** is the security and administrative boundary.
- A **tenant membership** grants a user a role within a tenant.
- A **workspace** is a resource scope inside one tenant.
- A **workspace membership** grants a tenant member access to a workspace.
- A **service principal** represents an agent, device, or service and is always tenant-scoped.
- A **session** stores only a token hash, never the bearer token.

Tenant membership roles: owner, admin, member, viewer. Workspace roles: owner, admin, editor, viewer. Workspace kinds: personal and shared.

## Database isolation

Migration `000001_identity_tenancy.up.sql` enables and forces RLS on tenant-owned tables. The application must set transaction-local context after authenticating the principal and resolving membership:

```sql
SELECT set_config('marlow.tenant_id', $1, true);
SELECT set_config('marlow.user_id', $2, true);
```

The third argument `true` makes each setting transaction-local. Never use session-level tenant context with pooled connections. Begin a transaction, set context, perform authorized queries, then commit or roll back.

RLS is defense in depth, not a substitute for application-level authorization. Database owner and superuser roles can bypass RLS; the runtime role must be a non-owner role without BYPASSRLS. Migration ownership and runtime access must use separate database roles before production.

## Security requirements

- Hash high-entropy session tokens with SHA-256 before persistence; return raw tokens only once.
- Use TLS for all remote traffic and secure, HttpOnly, SameSite cookies for browser sessions.
- Rotate and revoke sessions; enforce absolute and idle expiry in application logic.
- Do not log passwords, bearer tokens, session hashes, or credential material.
- Account registration and tenant bootstrap require a narrowly scoped trusted path because RLS intentionally prevents anonymous user enumeration.
- Tenant context must be derived from authenticated membership, never trusted directly from client-supplied tenant IDs.
- Test with two tenants and attempt cross-tenant reads, writes, foreign-key references, and workspace membership escalation.

## Migration notes

The up migration is transactional and uses PostgreSQL's built-in `gen_random_uuid()`. The down migration drops the E02 tables and is destructive. Run it only in disposable environments or after an explicit data migration plan.

## Deferred work

- Authentication credential lifecycle and login/refresh/logout endpoints.
- Invitation and membership-management use cases.
- Tenant/workspace application services and repository interfaces.
- PostgreSQL integration tests that prove RLS behavior using the actual non-owner runtime role.
- OpenAPI contracts for identity and tenancy.

## Application service boundary

The identity application layer now exposes a repository-backed service for two
use cases:

- `CreateTenant`: accepts an already authenticated user and validates tenant
  name and slug before delegating an atomic bootstrap operation.
- `CreateSharedWorkspace`: requires an active tenant membership with the
  owner or admin role before requesting workspace creation.

Tenant bootstrap is an atomic repository contract: implementations must create
the tenant, owner membership, initial personal workspace, and workspace-owner
membership in one transaction. Shared-workspace creation must repeat the
authorization check inside its database transaction; the service-level check
provides a clear application error but is not sufficient against a concurrent
role change.

The service intentionally does not implement user registration, password
authentication, invitations, or HTTP handlers. Those remain separate use cases.
The PostgreSQL repository implementation is now present; repository-level
integration tests against a live PostgreSQL runtime role remain the next
validation step.

## PostgreSQL repository

`PostgresRepository` implements the application repository contract using
`database/sql`. Each tenant-scoped operation opens a transaction and sets
`marlow.tenant_id` and `marlow.user_id` with transaction-local
`set_config(..., true)` before accessing tenant-owned rows.

Tenant bootstrap generates application-side UUIDs so the tenant context can be
set before the first insert. It creates the tenant, owner membership, initial
personal workspace, and workspace-owner membership atomically. Shared workspace
creation re-reads and locks the active tenant membership inside the write
transaction, then creates the workspace and owner membership atomically.

The repository deliberately accepts an already configured `*sql.DB`; driver
selection and connection configuration remain in the composition root. Use a
dedicated non-owner database role without `BYPASSRLS` for runtime access.

## Live PostgreSQL repository integration tests

The Go integration suite is in
`internal/identity/postgres_repository_integration_test.go`. It uses a
separate administrative connection only to seed and clean up users; all
application repository operations run through the dedicated
`marlow_runtime` role.

Set these environment variables against a database where the identity
migration and `migrations/tests/identity_tenancy_rls.sql` have already run:

- `MARLOW_TEST_ADMIN_DATABASE_URL`: administrative database connection.
- `MARLOW_TEST_DATABASE_URL`: application runtime connection as
  `marlow_runtime`.

Then run:

```sh
go test -race ./internal/identity -run '^TestPostgresRepositoryIntegration$' -v
```

The suite verifies that the runtime role is not a superuser and cannot bypass
RLS, tenant bootstrap creates the owner and personal workspace, owner-only
shared workspace authorization is enforced, failed workspace creation leaves
no partial state, and cross-tenant reads/writes are rejected.

The PostgreSQL CI job provisions the runtime role, applies the SQL RLS checks,
and then runs this Go integration suite. A green run is required before E02
can be considered validated.
