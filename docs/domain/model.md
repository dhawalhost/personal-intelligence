# Domain model

## Core concepts

- **Tenant:** security and billing boundary.
- **User:** human identity.
- **Membership:** user's role and access within a tenant/workspace.
- **Workspace:** logical scope for personal or collaborative resources.
- **Intelligence:** coordinated capability operating within an authorized context.
- **Agent:** bounded execution identity with declared capabilities.
- **Objective:** desired outcome and success criteria.
- **Plan:** versioned strategy for reaching an objective.
- **Task:** independently executable unit of work.
- **Execution:** one attempt to perform a task.
- **Capability:** explicit permission to perform an action within a scope.
- **Policy:** rule governing whether an action is allowed, denied, or requires approval.
- **Approval:** human decision bound to one proposed operation.
- **Tool:** registered operation exposed through the execution gateway.
- **Memory:** retained information with provenance, scope, confidence, and lifecycle.
- **Event:** versioned fact emitted by a domain.
- **Evaluation:** assessment of quality and outcome, separate from execution status.

## Important distinctions

Objective = what outcome is wanted.  
Plan = how the system proposes to achieve it.  
Task = a unit of work.  
Execution = an actual attempt.  
Evaluation = whether the outcome met its success criteria.

A task may have multiple executions. A plan is immutable after approval; a changed strategy creates a new plan version. Execution success means the operation completed, not necessarily that the objective succeeded.

## Memory classes

- **Working:** short-lived context for an active interaction.
- **Episodic:** records of interactions and events.
- **Semantic:** facts and concepts.
- **Procedural:** approved ways of performing tasks.
- **Prospective:** future intentions, reminders, and scheduled commitments.

Every memory should track tenant/workspace scope, source/provenance, creation and update times, confidence where meaningful, sensitivity, retention policy, and deletion state. Memory retrieval must enforce access controls before ranking or returning content.

## Lifecycle states

Suggested objective states: draft, active, paused, completed, cancelled, failed.

Suggested plan states: proposed, awaiting_approval, approved, rejected, superseded, completed.

Suggested task states: pending, ready, running, awaiting_approval, succeeded, failed, cancelled, blocked.

Suggested execution states: queued, running, awaiting_approval, succeeded, failed, cancelled, timed_out, interrupted.

State transitions must be validated by domain logic and recorded with correlation and actor information.
