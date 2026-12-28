# First vertical slice

## Goal

Prove one complete, safe, observable path from user intent to verified outcome before introducing advanced autonomy, continuous perception, or multi-node orchestration.

## User journey

1. User creates a tenant and workspace.
2. User starts a conversation.
3. JARVIS receives a request.
4. Coordinator resolves intent into a typed request.
5. Relevant authorized memory is retrieved with provenance.
6. Model produces a structured plan.
7. System creates an objective and task.
8. Policy authorizes a bounded read-only operation.
9. An agent executes through the execution gateway.
10. Result is independently verified against explicit criteria.
11. Execution and outcome are recorded.
12. Relevant memory is updated with source and lifecycle metadata.

## Build order

1. Repository foundation.
2. Identity and tenant context.
3. PostgreSQL schema, RLS, and isolation tests.
4. Model gateway and first adapter.
5. Intelligence coordinator and typed contracts.
6. Conversation persistence and context assembly.
7. Memory persistence and retrieval.
8. Objective/task lifecycle.
9. Agent registry and capability declaration.
10. Execution gateway and durable state machine.
11. Policy, approval, and audit.
12. End-to-end vertical slice and evaluation fixtures.

## Explicitly defer

- Desktop automation.
- Continuous microphone/camera perception.
- Unrestricted filesystem or terminal access.
- Production deployments and financial actions.
- Advanced strategic optimization.
- Multi-node orchestration before single-node reliability.

## Acceptance criteria

- A tenant cannot access another tenant's conversation, memory, objective, task, execution, or device.
- The same request with the same idempotency key does not create duplicate work.
- Model output is schema-validated and cannot directly invoke tools.
- Tool invocation is denied without the required capability.
- Execution state survives worker restart.
- The system records evidence for verification and does not equate tool success with objective success.
- Every protected operation has a principal, policy decision, and audit record.
