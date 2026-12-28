# API conventions

Base path: /api/v1

## Conventions

- JSON request and response bodies.
- UUID identifiers; UTC RFC3339 timestamps.
- Cursor-based pagination for collections.
- Standard error envelope with stable machine-readable code, message, and request ID.
- Correlation/request IDs propagated to logs, events, and executions.
- Idempotency keys for retryable create/action endpoints.
- Optimistic concurrency for mutable versioned resources.
- OpenAPI is the API contract source of truth.
- Breaking changes require a new API version or explicit compatibility plan.
- Every request resolves authenticated principal, tenant, and workspace context; clients cannot self-assert tenant authority.

## Initial endpoint groups

### Identity and tenancy
- POST /auth/login
- POST /auth/refresh
- POST /auth/logout
- GET /me
- GET /tenants
- GET /tenants/{tenant_id}

### Workspaces
- GET /workspaces
- POST /workspaces
- GET /workspaces/{workspace_id}

### Intelligence and conversations
- POST /conversations
- GET /conversations/{conversation_id}
- POST /conversations/{conversation_id}/messages
- POST /intelligence/route
- GET /intelligence/status

### Memory
- POST /memories
- GET /memories/{memory_id}
- DELETE /memories/{memory_id}
- POST /memories/search
- POST /memories/consolidate

### Objectives and plans
- POST /objectives
- GET /objectives/{objective_id}
- POST /objectives/{objective_id}/plan
- GET /plans/{plan_id}
- POST /plans/{plan_id}/approve
- POST /plans/{plan_id}/execute

### Agents, tasks, and execution
- GET /agents
- POST /agents
- GET /agents/{agent_id}
- POST /tasks
- POST /tasks/{task_id}/cancel
- POST /tasks/{task_id}/retry
- GET /executions/{execution_id}
- GET /executions/{execution_id}/logs

### Approvals and devices
- GET /approvals
- POST /approvals/{approval_id}/approve
- POST /approvals/{approval_id}/reject
- POST /devices/register
- GET /devices
- POST /devices/{device_id}/revoke

These are initial resource boundaries, not a claim that all endpoints are implemented in v0.1.0.
