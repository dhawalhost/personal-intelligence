# Event and execution model

## Event envelope

Every event carries:
- id
- type
- version
- owner_id (or an explicitly documented global/system scope)
- workspace_id when applicable
- source principal
- correlation_id
- occurred_at
- payload

Legacy tenant_id may be carried during the E02 reconciliation period, but it must not contradict owner_id or become an alternative authority source. Payload schemas are versioned. Consumers reject unknown incompatible versions safely.

## Initial event catalog

conversation.created, intent.resolved, context.assembled, objective.created, plan.created, task.created, task.started, task.completed, execution.started, execution.completed, execution.failed, execution.verified, approval.requested, approval.granted, memory.created, memory.updated, memory.superseded, memory.deleted, device.connected, device.disconnected, observation.received, proactive.signal_qualified.

## JetStream streams

- PIE.INTELLIGENCE
- PIE.AGENTS
- PIE.EXECUTION
- PIE.MEMORY
- PIE.DEVICES
- PIE.AUDIT

Broker subjects are not security boundaries. Consumers validate owner scope, workspace relationship, source principal, and authorization independently.

## Delivery and reliability

- Assume at-least-once delivery.
- Make consumers idempotent.
- Use transactional outbox for database-to-broker publication.
- Use deduplication keys and bounded retries.
- Route poison messages to dead-letter handling with operator visibility.
- Persist execution state before acknowledging work.
- Support cancellation, timeout, retry, worker crash recovery, and reconciliation.
- Do not claim exactly-once semantics for external side effects.

## Execution lifecycle

A task can produce multiple execution attempts. Persist queued, validating, awaiting_approval, running, succeeded, failed, cancelled, timed_out, interrupted, verification_pending, verified, and indeterminate states as appropriate. Record actor, owner scope, capability, tool/runtime version, input reference/hash, output reference, timestamps, and verification evidence.

A successful tool response is not proof of objective completion. Verification is a separate step with explicit criteria and evidence. When an external side effect may have occurred but cannot be confirmed, mark it indeterminate and reconcile before retrying.

## Hybrid runtime

Trusted deterministic platform operations use Go-native workers. Arbitrary, untrusted, or user-supplied workloads use isolated runtimes with short-lived scoped credentials, explicit egress policy, resource limits, and no ambient host/database access. Both paths share the same execution contract and governance gateway.

## Device nodes

Nodes (desktop, mobile, edge, server) have independent identities, declared capabilities, and revocable credentials. Prefer outbound secure connections. Nodes receive only authorized tasks, validate them locally, execute with isolation where possible, and report status. Network loss must not corrupt central execution state.
