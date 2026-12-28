# Domain model

## Authority and principals

- **Owner:** human authority for the initial personal MARLOW instance and its owner-scoped data.
- **User:** authenticated human actor. In the initial deployment, the owner is the sole human principal with full authority; delegated human access is deferred.
- **Agent:** versioned non-human principal with declared purpose and bounded capabilities.
- **Device node:** independently authenticated execution/observation principal with revocable grants.
- **Service principal:** non-human integration or platform identity with least-privilege scope.
- **Workspace:** organizational/context scope subordinate to owner authority. It does not independently grant access.
- **Tenant:** legacy/current repository organization boundary. Its relationship to canonical owner authority must be resolved by the identity reconciliation ADR before further domain expansion.

## Core concepts

- **Intelligence:** coordinated capability operating within an authorized context.
- **Conversation:** interaction history and message exchange.
- **Context snapshot:** bounded, provenance-bearing set of authorized information assembled for a reasoning cycle.
- **Memory:** retained information with provenance, owner scope, confidence/evidence quality where meaningful, and lifecycle.
- **Knowledge claim:** revisable proposition supported by evidence and provenance.
- **Objective:** desired outcome and success criteria.
- **Plan:** versioned strategy for reaching an objective.
- **Task:** independently executable unit of work.
- **Execution:** one attempt to perform a task.
- **Evaluation:** assessment of quality and outcome, separate from execution status.
- **Capability:** explicit permission to perform an action within a scope.
- **Policy:** rule governing whether an action is allowed, denied, or requires approval.
- **Approval:** human decision bound to one immutable proposed operation.
- **Tool:** registered operation exposed through the execution gateway.
- **Event:** versioned fact emitted by a domain.
- **Integration:** connected external system with consent, scopes, credentials, and lifecycle.
- **Proactive responsibility:** owner-authorized monitoring or scheduled work with attention and interruption policy.

## Important distinctions

Objective = what outcome is wanted.  
Plan = how the system proposes to achieve it.  
Task = a unit of work.  
Execution = an actual attempt.  
Verification = whether an operation/result is supported by evidence.  
Evaluation = whether the outcome met its success criteria.

A task may have multiple executions. A plan is immutable after approval; a changed strategy creates a new plan version. Execution success does not prove objective success.

## Memory classes and provenance

- **Working:** short-lived context for an active interaction.
- **Episodic:** records of interactions and events.
- **Semantic:** facts and concepts.
- **Procedural:** approved ways of performing tasks.
- **Prospective:** future intentions, reminders, and scheduled commitments.

Memory origin must distinguish owner-provided, observed, imported, inferred, and agent-generated information. Track source/provenance, owner scope, timestamps and validity where relevant, confidence/evidence quality where meaningful, sensitivity, retention, version, correction, supersession, and deletion state. Memory is not automatically truth. Retrieval enforces authorization before ranking or returning content.

## Lifecycle states

Suggested objective states: draft, active, paused, completed, cancelled, failed.

Suggested plan states: proposed, awaiting_approval, approved, rejected, superseded, completed.

Suggested task states: pending, ready, running, awaiting_approval, succeeded, failed, cancelled, blocked.

Suggested execution states: queued, validating, awaiting_approval, running, succeeded, failed, cancelled, timed_out, interrupted, verification_pending, verified, indeterminate.

Suggested memory states: candidate, active, superseded, archived, deletion_pending, deleted/tombstoned.

State transitions must be validated by domain logic and recorded with actor, owner scope, timestamp, and correlation identifiers.
