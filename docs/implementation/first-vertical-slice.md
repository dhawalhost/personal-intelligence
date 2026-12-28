# First vertical slice

## Goal

Prove one complete, safe, observable path from owner intent to verified outcome before introducing advanced autonomy, continuous perception, or multi-node orchestration.

## User journey

1. Owner is authenticated and operating within their personal MARLOW instance.
2. Owner starts a conversation.
3. JARVIS receives a request.
4. Coordinator resolves intent into a typed request.
5. Context Engine assembles relevant authorized context.
6. Hybrid memory retrieval returns provenance-bearing results.
7. Reasoning produces a structured recommendation or plan with assumptions and uncertainty.
8. System creates an objective and task where appropriate.
9. Policy authorizes a bounded read-only operation.
10. An agent executes through the shared execution gateway.
11. Result is independently verified against explicit criteria.
12. Execution and outcome are recorded.
13. Relevant memory is updated with source and lifecycle metadata.

## Build order

1. Repository foundation.
2. Identity and canonical owner-scope reconciliation.
3. PostgreSQL schema, RLS, and owner-isolation tests.
4. Model gateway and first adapter.
5. Intelligence coordinator and typed contracts.
6. Conversation persistence and context assembly.
7. Hybrid memory persistence, retrieval, and lifecycle.
8. Objective/task lifecycle.
9. Agent registry and capability declaration.
10. Execution gateway and durable state machine.
11. Policy, exact-operation approval, and audit.
12. Independent verification and evaluation.
13. End-to-end vertical slice.

## Explicitly defer

- Desktop automation.
- Continuous microphone/camera perception.
- Unrestricted filesystem or terminal access.
- Production deployments and financial actions.
- Advanced strategic optimization.
- Multi-node orchestration before single-node reliability.
- Adaptive autonomy before bounded execution, verification, and recovery are proven.

## Acceptance criteria

- One owner cannot access another owner's conversation, memory, objective, task, execution, or device.
- Workspaces cannot grant access outside owner authority.
- The same request with the same idempotency key does not create duplicate work.
- Model output is schema-validated and cannot directly invoke tools.
- Tool invocation is denied without the required capability.
- Approval is bound to the exact operation and parameters.
- Execution state survives worker restart.
- The system records evidence for verification and does not equate tool success with objective success.
- Every protected operation has a principal, owner scope, policy decision, and audit record.
