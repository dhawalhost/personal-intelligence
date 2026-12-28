# ADR-0006: Governed Proactivity and Learning

- **Status:** Proposed
- **Date:** 2026-12-28

## Context

Reactive and proactive intelligence is part of MARLOW's product direction. Proactivity without attention management becomes intrusive; learning without governance can silently change behaviour or authority.

## Decision

Proactive behaviour is source-authorized, owner-configurable, and mediated by an attention policy that weighs relevance, urgency, confidence, consequence of delay, interruption cost, channel, and quiet hours.

Learning is separated into preference, knowledge, procedural, outcome, and interaction adaptation. Material learned changes carry provenance and support inspection, correction, and rollback. Learning cannot change permissions, security controls, identity, or owner authority.

Continuous audio/video monitoring is off by default and requires explicit source-level consent.

## Consequences

- Add proactive workflow lifecycle and duplicate suppression.
- Measure false-positive interruptions and missed urgent signals.
- Provide owner controls for initiative, channels, quiet hours, and pause.
- Evaluate learned procedural changes before promotion.

## Rejected alternatives

- Proactive notifications based only on model confidence: inadequate.
- Unrestricted continuous monitoring: inconsistent with privacy and trust principles.
