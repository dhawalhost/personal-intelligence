# ADR-0001: Dual-Mode Intelligence and Continuous Operation

- **Status:** Accepted
- **Version:** v0.1.0
- **Decision scope:** Product and platform architecture

## Context

MARLOW combines conversational cognition with operational and strategic capabilities. It must not be limited to a chatbot that waits for prompts, nor become an uncontrolled autonomous agent. It supports user-initiated interactions and work initiated by authorized events, schedules, observations, and approved objectives.

## Decision

MARLOW is a dual-mode personal intelligence system:

1. **Reactive intelligence:** responds to user interactions, interprets intent, retrieves authorized context, reasons, communicates, and performs tasks when authorized.
2. **Proactive intelligence:** evaluates authorized signals, tracks objectives and workflows, detects meaningful conditions, recommends actions, and may execute bounded work under policy without a fresh prompt for every step.

Both modes use the same shared intelligence and execution platform. They differ primarily in what initiates a reasoning cycle, not in their trust or execution architecture.

## Continuous intelligence lifecycle

**Perceive → Understand → Reason → Decide → Execute → Verify → Learn**

The lifecycle is continuous and event-driven where appropriate. It does not imply constant polling or unrestricted surveillance. Perception is limited to explicitly connected and authorized sources. Each stage is applied proportionately; consequential actions must pass governance and verification.

## Autonomy and authority

The canonical six-level model is defined by [ADR-0003](0003-autonomy-and-approval-model.md) and [Autonomy, Governance and Execution](../autonomy-governance-and-execution.md):

| Level | Name | Meaning |
|---|---|---|
| L0 | Observe | Observe authorized information; no consequential side effects. |
| L1 | Recommend | Analyze and recommend; no execution. |
| L2 | Assist | Prepare actions; approval before execution. |
| L3 | Execute | Perform explicitly pre-authorized bounded capabilities. |
| L4 | Orchestrate | Coordinate multi-step work within approved boundaries. |
| L5 | Adaptive Autonomy | Dynamically manage approved responsibilities within pre-granted constraints. |

Autonomy is not a permission grant. Capability and policy evaluation authorize operations. High-impact actions remain operation-specifically approval-gated. No level permits self-expansion of authority.

## Architectural consequences

- Reactive and proactive triggers enter the same Intelligence Coordinator and shared reasoning lifecycle.
- Events, schedules, objectives, and observations are first-class triggers alongside conversations.
- Objectives, plans, tasks, executions, and evaluations remain distinct durable domain concepts.
- Event delivery is durable and idempotent where applicable.
- Policy and capability systems enforce authority at execution boundaries; prompts are not security controls.
- Consequential executions have traceable authorization context and independently verifiable outcomes.
- The owner can inspect, constrain, pause, and revoke proactive activity.
- Proactive notifications are relevance-, urgency-, and interruption-aware.

## Product principle

> **MARLOW must be available when called, useful when not called, and trustworthy whenever it acts.**

## Non-goals and safeguards

This decision does not authorize unrestricted access to devices, accounts, files, sensors, or external services. It does not require continuous collection of all signals, equate model confidence with permission, or promise every task can be completed autonomously. Tool success is not proof of objective success.

## Acceptance criteria

1. A user request can initiate the intelligence lifecycle.
2. An authorized event or scheduled trigger can initiate the same lifecycle.
3. Both paths resolve context and policy before selecting actions.
4. L0–L5 behaviour is enforced by platform components, not merely agent prompts.
5. Approval requirements are checked before protected side effects.
6. Executions are auditable, idempotent where applicable, and independently verified.
7. Proactive activity can be inspected, paused, and revoked by the owner.
