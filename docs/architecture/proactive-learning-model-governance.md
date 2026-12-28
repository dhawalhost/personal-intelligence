# Proactive Intelligence, Learning and Model Governance

**Version:** v0.2.0  
**Status:** Proposed foundation specification

## Proactive intelligence

Proactive behaviour is a governed capability, not unrestricted background monitoring. MARLOW may observe only sources explicitly authorized by the owner and must respect source-specific consent, scope, retention, and revocation.

## Attention and initiative policy

Before interrupting or notifying the owner, evaluate:
- relevance to active goals and known priorities;
- urgency and time sensitivity;
- confidence and source quality;
- consequence of delay or inaction;
- interruption cost and likely attention value;
- preferred channel, quiet hours, and notification frequency;
- whether a safe deferral or digest is sufficient;
- whether the observation requires owner input or approval.

Support owner-configurable initiative per responsibility, source, and channel. Provide controls for pause, mute, quiet hours, frequency limits, and escalation thresholds. Avoid repeated alerts for unchanged conditions. Explain why a proactive notification was generated.

Continuous audio/video monitoring is disabled by default and requires explicit source-level consent and visible controls.

## Proactive workflow lifecycle

A proactive workflow should move through detected, qualified, deferred/notified, proposed, awaiting approval, authorized, executing, verified, dismissed, expired, or cancelled states as applicable. Persist trigger provenance, policy decision, owner response, and outcome. A dismissed signal should inform future relevance only within approved learning rules; it must not silently suppress safety-critical alerts.

## Learning taxonomy

1. **Preference learning:** interaction and presentation preferences.
2. **Knowledge learning:** factual claims and relationships.
3. **Procedural learning:** validated task methods.
4. **Outcome learning:** evaluation of plans and actions.
5. **Behaviour adaptation:** changes in timing, detail, or interaction style.

Each learned change should record source evidence, scope, confidence, timestamp, affected version, and review/approval state. Support owner inspection, correction, rollback, and disabling learning categories.

## Learning constraints

Learning cannot:
- create or broaden capabilities;
- modify authorization policies or approval thresholds;
- weaken privacy, retention, or security rules;
- alter the Identity Constitution or owner authority;
- convert inference into owner-stated fact;
- silently change consequential behavioural commitments.

Changes to procedures that can cause side effects require tests and approval before promotion to active use.

## Model gateway governance

The provider-independent gateway exposes typed task contracts rather than raw provider-specific APIs to domain services. Track provider, model/version, task profile, instruction/template version, routing rationale, sensitivity class, latency, token/cost metadata where available, and evaluation cohort.

Routing may consider task suitability, quality, latency, cost, availability, privacy constraints, and owner policy. Sensitive context must use only approved processing paths. Provider retention and training policies are configuration inputs to routing and consent, not assumptions.

## Model safety and resilience

- Validate structured outputs against versioned schemas.
- Treat model output as untrusted until validated.
- Never interpret model confidence as authorization.
- Apply timeout, retry, circuit-breaker, fallback, and rate-limit policies.
- Redact secrets and minimize context.
- Track model and prompt changes.
- Evaluate upgrades against representative regression suites before rollout.
- Support rollback to a known-good configuration.
- Avoid silent provider/model changes for high-impact workflows.

## Evaluation framework

Evaluate grounding, factuality, calibration, intent accuracy, retrieval quality, task completion, tool selection, policy compliance, harmful side effects, latency, cost, and user correction rates. Maintain versioned test sets with privacy-safe fixtures. Use shadow/canary evaluation for material model or prompt changes. Production outcomes must be interpreted with context; user acceptance alone is not proof of correctness.

## Proactive success measures

Measure useful-action rate, false-positive interruptions, missed urgent signals, duplicate alerts, owner dismissal, deferral success, and objective impact. Optimize for owner value and trust, not raw notification volume or agent activity.
