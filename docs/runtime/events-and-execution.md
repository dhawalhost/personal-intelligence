# Event and execution model

## Event envelope

Every event carries:
- id
- type
- version
- tenant_id
- workspace_id when applicable
- source
- correlation_id
- occurred_at
- payload

Payload schemas are versioned. Consumers must tolerate supported schema evolution and reject unknown incompatible versions safely.

## Initial event catalog

conversation.created, intent.resolved, objective.created, plan.created, task.created, task.started, task.completed, execution.started, execution.completed, execution.failed, approval.requested, approval.granted, memory.created, memory.updated, device.connected, device.disconnected, observation.received.

## JetStream streams

- PIE.INTELLIGENCE
- PIE.AGENTS
- PIE.EXECUTION
- PIE.MEMORY
- PIE.DEVICES
- PIE.AUDIT

Broker subjects are not security boundaries. Consumers must validate tenant/workspace ownership and principal authorization independently.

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

A task can produce multiple execution attempts. Persist queued/running/awaiting_approval/succeeded/failed/cancelled/timed_out/interrupted states and append structured execution logs. Record actor, capability, tool version, input reference/hash, output reference, timestamps, and verification result.

A successful tool response is not proof of objective completion. Verification is a separate step with explicit criteria and evidence.

## Device nodes

Nodes (desktop, mobile, edge, server) have independent identities, declared capabilities, and revocable credentials. Prefer outbound secure connections. Nodes receive only authorized tasks, validate them locally, execute with isolation where possible, and report status. Network loss must not corrupt central execution state.
