# PostgreSQL data model baseline

PostgreSQL is the canonical system of record. This document defines logical table groups; production migrations must refine types, constraints, indexes, retention, and RLS policies. The initial product is single-owner. See ADR-0002 before extending the existing tenant-centric E02 schema.

## Identity and authority
- users / owner identity
- owner-scoped principals and sessions
- agents, service_principals, devices
- workspaces as subordinate organizational scopes
- existing tenants and memberships retained only where the reconciliation plan justifies them

## Intelligence and context
- intelligence_domains
- conversations
- messages
- interactions
- context_snapshots
- context_sources

## Memory and knowledge
- memories
- memory_sources
- memory_embeddings
- memory_versions
- memory_claims
- knowledge_entities
- knowledge_relationships
- memory_consolidations

## Agent runtime
- agents
- agent_versions
- agent_capabilities
- agent_assignments
- agent_messages

## Planning and execution
- objectives
- plans
- tasks
- task_dependencies
- executions
- execution_logs
- execution_results
- verification_records
- scheduled_jobs

## Trust and governance
- capabilities
- policies
- policy_bindings
- approvals
- approval_decisions
- consent_grants
- audit_logs
- autonomy_assignments
- emergency_stop_state

## Infrastructure
- device_capabilities
- integrations
- integration_scopes
- tool_definitions
- tool_bindings
- events
- outbox_events
- processed_events

## Ownership and integrity requirements

1. Every owner-scoped row has a non-null owner_id or an explicit, documented global/system scope.
2. Workspace-scoped rows include workspace_id and a composite relationship proving that workspace belongs to the same owner.
3. No resource can be attached to a different owner through a foreign-key or identifier substitution.
4. RLS is defense in depth; application authorization remains mandatory.
5. Tenant/workspace fields in the current E02 implementation must be reconciled so they cannot conflict with canonical owner authority.
6. Runtime DB roles are not superuser, do not have BYPASSRLS, and do not own protected tables.
7. Context is transaction-local for pooled connections; never rely on session-level scope state.
8. Test owner isolation with adversarial IDs, background workers, event consumers, and privileged code paths.
9. Enforce event deduplication with stable event IDs and unique constraints.
10. Tie approvals to immutable operation payloads or canonical payload hashes.
11. Deleting memory must remove or tombstone associated embeddings, caches, indexes, and derived references according to retention policy.
12. Use indexes for owner/workspace scope, state + created_at queues, memory retrieval metadata, and event consumption.

## Hybrid memory

PostgreSQL stores canonical memory content, ownership, provenance, versions, relationships, and lifecycle. pgvector stores/serves derived embeddings. Lexical search and structured filters complement semantic similarity. Embeddings are rebuildable derived data, not canonical truth or authorization.

## Transactional outbox

Write domain state and its outbox event in the same database transaction. A publisher delivers outbox records to JetStream and marks them published. Consumers are idempotent and track processed event IDs. Do not claim exactly-once delivery for arbitrary external effects.

## Migration policy

Do not apply a broad owner-model rewrite as an incidental schema change. First produce a reviewed migration plan from the current E02 tenant/workspace model to the canonical owner boundary, including data backfill, foreign keys, RLS policies, repository context, rollback, and adversarial integration tests.
