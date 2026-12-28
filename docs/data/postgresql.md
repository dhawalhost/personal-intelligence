# PostgreSQL data model baseline

PostgreSQL is the canonical system of record. This document defines logical table groups; production migrations must refine types, constraints, indexes, retention, and RLS policies.

## Identity and tenancy
- tenants
- users
- tenant_members
- workspaces
- workspace_members
- sessions
- service_principals

## Intelligence
- intelligence_domains
- conversations
- messages
- interactions
- context_snapshots

## Memory and knowledge
- memories
- memory_sources
- memory_embeddings
- memory_versions
- knowledge_entities
- knowledge_relationships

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

## Trust
- capabilities
- policies
- policy_bindings
- approvals
- approval_decisions
- audit_logs

## Infrastructure
- devices
- device_capabilities
- integrations
- tool_definitions
- tool_bindings
- events
- outbox_events
- scheduled_jobs

## Integrity and isolation requirements

1. Every tenant-owned row includes tenant_id.
2. Workspace-scoped rows include workspace_id.
3. Use composite unique keys and foreign keys to prevent cross-tenant relationships.
4. Enable and force RLS on tenant-owned tables; set tenant context transaction-locally.
5. Application authorization remains mandatory; RLS is defense in depth.
6. Test isolation with multiple tenants and adversarial identifiers.
7. Enforce event deduplication with stable event IDs and unique constraints.
8. Tie approvals to immutable operation payloads or canonical payload hashes.
9. Deleting a memory must remove or tombstone associated embeddings and derived references according to retention policy.
10. Use indexes for tenant/workspace scope, state + created_at queues, memory retrieval metadata, and event consumption.

## Transactional outbox

Write domain state and its outbox event in the same database transaction. A publisher delivers outbox records to JetStream and marks them published. Consumers are idempotent and track processed event IDs. Do not claim exactly-once delivery for arbitrary external effects.
