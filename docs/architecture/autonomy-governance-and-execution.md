# Autonomy, Governance, Agents and Execution

**Version:** v0.2.0  
**Status:** Proposed foundation specification

## Separation of concerns

MARLOW separates:
1. **Intelligence:** understands, reasons, plans, and recommends.
2. **Governance:** determines whether an action is permitted and whether approval is required.
3. **Execution:** performs an authorized operation through a controlled runtime.
4. **Verification:** independently evaluates what happened.
5. **Learning:** updates approved knowledge or procedures from evidence.

No model or agent may collapse these boundaries.

## Autonomy levels

| Level | Name | Description |
|---|---|---|
| L0 | Observe | Read authorized sources; no consequential side effects. |
| L1 | Recommend | Produce analysis and recommendations. |
| L2 | Assist | Prepare plans/actions; approval before execution. |
| L3 | Execute | Execute explicitly pre-authorized bounded capabilities. |
| L4 | Orchestrate | Coordinate multi-step workflows within approved scope and policy. |
| L5 | Adaptive Autonomy | Dynamically manage approved responsibilities within pre-granted boundaries. |

Autonomy is a mode of operation, not a grant. A capability grant is the actual authority. Policies may require approval regardless of autonomy level. No agent can grant itself or another agent broader authority.

## Authorization model

An execution request is evaluated against:
- authenticated principal and owner;
- capability and resource scope;
- action and target;
- policy bindings and risk classification;
- expiry, budget, rate and resource constraints;
- environment and device posture where relevant;
- approval requirement and approval record;
- revocation and emergency-stop state.

Default deny. Fail closed on missing, expired, revoked, modified, ambiguous, or out-of-scope authorization.

## Approval

Approval records bind to an immutable operation representation: actor/requester, capability, target, canonical parameters or payload hash, risk, approver, expiry, decision, and audit reference. Any material change invalidates approval. Approval is not a general permission grant. High-impact actions require explicit, operation-specific confirmation.

At minimum, operation-specific approval is required for financial transfers/transactions, irreversible destructive changes, production infrastructure changes, granting or expanding permissions, sensitive personal-data disclosure, and external commitments. Policies may impose stricter requirements.

## Agent model

An agent is a versioned, identifiable runtime principal with declared purpose, owner scope, instructions/configuration version, capabilities, resource budgets, lifecycle, and audit identity. Agent-to-agent delegation must be explicit, attenuating, traceable, and non-transitive by default. A child agent cannot receive more authority than its delegator possesses.

Agents do not own personal data. They operate on behalf of an owner within grants. Instructions and tool outputs are untrusted input unless verified through their defined trust boundary.

## Hybrid execution

- **Go-native workers:** trusted, deterministic, typed platform operations and known integrations.
- **Isolated runtimes:** untrusted scripts, arbitrary generated code, user-supplied workloads, and tasks requiring stronger containment.

Both use the same execution contract, authorization gateway, durable state machine, audit envelope, and verification interface. Isolated workloads receive short-lived scoped credentials, explicit network policy, filesystem/resource limits, and no ambient host or database credentials. Model-generated code never receives direct unrestricted database, host, or secret access.

## Execution lifecycle

A durable execution records requested, validated, authorized, awaiting approval, queued, running, succeeded, failed, cancelled, timed out, and verification states as applicable. Persist state transitions before acknowledging durable work. Use idempotency keys and deduplication for retryable requests. External side effects may be uncertain; reconcile before retrying to avoid duplicate commitments.

Cancellation is cooperative where possible and forceful only within safe runtime boundaries. Retries are policy-controlled, bounded, and observable. Dead-lettered work requires inspection or an explicit recovery policy.

## Verification

Tool/API success is not proof that the user's goal was achieved. Verification is a separate step with evidence, verifier identity/version, criteria, timestamp, and outcome: verified, partially verified, failed, or indeterminate. Report uncertainty honestly.

## Events and orchestration

Use versioned event envelopes, transactional outbox, at-least-once delivery, idempotent consumers, deduplication, retry/backoff, and dead-letter handling. Event-broker subjects are routing, not authorization. Plans become immutable versions once approved; changed plans require re-evaluation and re-approval for affected actions.

## Emergency stop and shutdown

Owner controls must stop new work immediately. Active work is cancelled or safely drained according to side-effect risk; unresolved external effects are surfaced. Revocation blocks future operations even if queued. Credentials and device grants can be disabled or rotated. Preserve necessary audit evidence. Recovery reconciles execution state before resuming. The system must never resist shutdown.

## Required security tests

Cross-owner access, privilege escalation, capability scope mismatch, approval parameter mutation, expired/revoked approval, agent delegation escalation, prompt injection, SSRF, secret exfiltration, runtime escape, replay/duplicate delivery, uncertain side-effect retry, cancellation race, emergency stop, and recovery after process termination.
