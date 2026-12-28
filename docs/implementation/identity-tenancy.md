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
