# ADR-0001: Dual-Mode Intelligence and Continuous Operation

- **Status:** Accepted
- **Version:** v0.1.0
- **Decision scope:** Product and platform architecture

## Context

MARLOW is intended to combine the conversational assistance associated with JARVIS and the operational capabilities associated with FRIDAY. It must not be limited to a chatbot that waits for prompts, nor become an uncontrolled autonomous agent.

The platform must support both user-initiated interactions and ongoing work initiated by events, schedules, observations, and approved objectives.

## Decision

MARLOW is a **dual-mode personal intelligence system**:

1. **Reactive intelligence:** responds to user interactions, interprets intent, retrieves relevant context, reasons, communicates, and performs tasks when instructed.
2. **Proactive intelligence:** monitors authorized sources, tracks objectives and workflows, detects meaningful conditions, recommends actions, and executes bounded work without requiring a fresh prompt for every step.

Both modes use the same shared intelligence and execution platform. They differ primarily in what initiates a reasoning cycle, not in their underlying trust or execution architecture.

## Continuous Intelligence Loop

The shared operating loop is:

1. **Perceive** — receive user input, events, schedules, observations, and authorized environment signals.
2. **Understand** — resolve identity, intent, relevant context, memory, and current state.
3. **Reason** — evaluate objectives, constraints, risks, opportunities, and possible actions.
4. **Decide** — choose to respond, recommend, request approval, execute within authority, or defer.
5. **Execute** — dispatch authorized agents, tools, and workflows.
6. **Verify and learn** — independently evaluate outcomes, record evidence, and update appropriate memory.

The loop is continuous and event-driven where appropriate. It must not imply constant polling or unrestricted surveillance; perception is limited to explicitly connected and authorized sources.

## Autonomy and authority levels

MARLOW uses explicit, enforceable autonomy levels:

| Level | Name | Allowed behaviour |
|---|---|---|
| L0 | Observe | Read authorized signals and report state; no consequential mutations. |
| L1 | Recommend | Analyze and propose actions; do not perform consequential mutations. |
| L2 | Execute with approval | Prepare an exact operation and obtain required approval before execution. |
| L3 | Bounded autonomy | Execute independently only within explicitly granted, scoped, revocable, auditable capabilities and policy constraints. |

Autonomy is not a blanket property of an agent or user. It is evaluated per principal, capability, resource, operation, context, and policy. Sensitive or high-impact actions require approval even when an agent otherwise has L3 authority, where policy says so.

Approvals must be bound to the operation and material parameters being approved. Changes to those parameters invalidate the approval.

## Architectural consequences

- Reactive and proactive triggers enter the same Intelligence Coordinator and shared reasoning pipeline.
- Events, schedules, objectives, and observations are first-class triggers alongside conversations.
- Objectives, plans, tasks, executions, and evaluations remain distinct durable domain concepts.
- The event fabric supports durable delivery, idempotent consumers, correlation, and auditability.
- The policy and capability system enforces authority at execution boundaries; prompts and agent instructions are not security controls.
- Every consequential execution has traceable provenance, authorization context, and an independently verifiable outcome.
- Users can inspect, constrain, pause, revoke, and audit proactive activity.
- Proactive notifications are relevance- and urgency-aware; MARLOW should avoid interrupting users merely to demonstrate activity.

## Product principle

> **MARLOW must be available when called, useful when not called, and trustworthy whenever it acts.**

## Non-goals and safeguards

- This decision does not authorize unrestricted access to devices, accounts, files, sensors, or external services.
- It does not require continuous collection of all available signals.
- It does not equate model confidence with permission to act.
- It does not promise that every task can be completed autonomously.
- Tool success is not proof of objective success; outcomes require verification against explicit criteria.

## Acceptance criteria

The architecture and implementation should demonstrate that:

1. A user request can initiate the continuous intelligence loop.
2. An authorized event or scheduled trigger can initiate the same loop without a user prompt.
3. Both paths resolve context and policy before selecting actions.
4. L0–L3 authority is enforced by platform components, not merely described in agent prompts.
5. Approval requirements are checked before protected side effects.
6. Executions are auditable, idempotent where applicable, and independently verified.
7. Proactive activity can be inspected, paused, and revoked by an authorized user.
