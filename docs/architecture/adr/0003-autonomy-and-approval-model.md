# ADR-0003: Six-Level Autonomy and Approval Model

- **Status:** Proposed
- **Date:** 2026-12-28

## Context

Existing documents use different autonomy scales and meanings. A single vocabulary is required across product, policy, agent runtime, APIs, and owner controls.

## Decision

Adopt six levels:
- L0 Observe
- L1 Recommend
- L2 Assist
- L3 Execute
- L4 Orchestrate
- L5 Adaptive Autonomy

The definitions and constraints in `docs/architecture/autonomy-governance-and-execution.md` are normative.

Autonomy describes the operating mode; it is not an authorization grant. Capabilities and policy determine permitted operations. Approval rules apply independently of autonomy. High-impact actions remain operation-specifically approval-gated. No autonomy level permits self-expansion of capabilities or policy.

## Consequences

- Update all older L0–L3/L0–L4 references and UI labels.
- Add tests proving autonomy cannot bypass capability or approval checks.
- Expose current autonomy scope and active responsibilities to the owner.
- Version policy changes and require review for material changes.

## Rejected alternatives

- Keep different scales in different domains: creates ambiguity and unsafe policy translation.
- Treat L5 as unrestricted autonomy: violates owner authority and least privilege.
