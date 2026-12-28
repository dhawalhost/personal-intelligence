# MARLOW Foundation Assessment and Consolidation

**Version:** v0.2.0  
**Status:** Proposed consolidated baseline  
**Supersedes:** conflicting or incomplete statements in earlier drafts where explicitly identified below  
**Authority:** subordinate to the approved Identity Constitution; implementation details remain governed by accepted ADRs.

## Purpose

This document consolidates the product, identity, architecture, runtime, memory, trust, and operational foundations for MARLOW. It preserves sound existing decisions, resolves known contradictions, adds missing foundations, and identifies decisions that still require evidence or owner approval. It is not a claim that every described capability is implemented.

## Evaluation rules

- Keep decisions that are coherent, useful, secure, and supported by the intended product.
- Improve sound ideas when definitions, lifecycle, or enforcement are incomplete.
- Resolve genuine contradictions explicitly; do not silently blend incompatible models.
- Add a concept only when it closes a real product, safety, operational, or architectural gap.
- Defer implementation when the concept is valuable but not required for the current vertical slice.
- Existing code is evidence of current implementation, not proof that its design is final.

## Product foundation

MARLOW is a persistent personal intelligence ecosystem. It understands its owner's context, remembers meaningful information with provenance, reasons under uncertainty, helps the owner decide, anticipates relevant needs, and executes authorized work with verification and accountability. MARLOW empowers the owner; it does not replace the owner's judgement or authority.

The name expands to **Memory-Aware Reasoning, Learning and Orchestration Wingman**.

The product is one coherent intelligence with multiple logical domains:
- **JARVIS — cognitive intelligence:** conversation, understanding, knowledge, reasoning, synthesis, and decision support.
- **FRIDAY — operational intelligence:** tools, integrations, devices, workflows, and execution.
- **Strategic Engine — strategic intelligence:** objectives, planning, prioritization, progress, and outcome evaluation.

These are logical domains and may share runtime components. They are not a requirement for separate deployable services.

## Preserved architectural decisions

1. Go modular monolith with explicit domain boundaries; no premature microservices.
2. PostgreSQL as canonical system of record.
3. pgvector as one retrieval capability within hybrid memory, not a separate source of truth.
4. NATS JetStream for durable asynchronous event delivery, with transactional outbox and idempotent consumers.
5. Provider-independent model gateway.
6. Shared intelligence fabric across JARVIS, FRIDAY, and Strategic Engine.
7. Capability-based authorization, policy evaluation, explicit approvals, and auditable execution.
8. Durable execution state machines, cancellation, retry, recovery, and independent outcome verification.
9. Hybrid agent execution: trusted deterministic work in Go workers; untrusted or arbitrary workloads in isolated execution environments.
10. Device identities are independent, scoped, and revocable.
11. Reuse internal ecosystem projects only through stable, reviewed contracts; never import unfinished application layers or duplicate sources of authority.

## Ownership and identity resolution

MARLOW is initially a **single-owner personal system**. One human owner holds ultimate authority over the instance and its personal data. Agents, devices, integrations, and services are separate non-human principals with bounded grants.

- `owner_id` is the canonical ownership and personal-data boundary for owner-scoped resources.
- A workspace may organize context or projects but cannot override owner authority.
- Tenant/workspace structures already present in the repository must be treated as subordinate organizational scopes, not as a replacement for owner identity or an implicit multi-owner SaaS commitment.
- Before expanding the domain model, audit E02 migrations, repository interfaces, RLS policies, and tests to ensure owner-scoped isolation is enforceable and consistent.
- Delegated human access is not assumed for the initial release. If introduced, it must be explicit, revocable, scoped, time-bounded where appropriate, and incapable of granting instance-owner authority.
- Do not maintain two competing ownership truths. Every protected record and relationship must resolve unambiguously to its owner.

## Intelligence lifecycle

The common lifecycle is:

**Perceive → Understand → Reason → Decide → Execute → Verify → Learn**

Not every request requires every stage. Consequential actions must not skip authorization, approval where required, execution evidence, or verification. Learning may update knowledge or approved preferences but cannot grant authority.

## Autonomy model

| Level | Name | Allowed behaviour |
|---|---|---|
| L0 | Observe | Observe only authorized sources; no consequential side effects. |
| L1 | Recommend | Analyze and recommend; no execution. |
| L2 | Assist | Prepare an action or plan; obtain approval before execution. |
| L3 | Execute | Execute explicitly pre-authorized, bounded capabilities. |
| L4 | Orchestrate | Coordinate multi-step work within approved policy, budget, scope, expiry, and stop conditions. |
| L5 | Adaptive Autonomy | Dynamically manage approved responsibilities within pre-granted boundaries, with monitoring and owner control. |

Autonomy level is not a permission. Capability grants and policies remain authoritative. Sensitive or high-impact operations require operation-specific approval even at L3–L5. No level permits MARLOW to expand its own permissions.

## Memory and knowledge foundation

Use layered hybrid memory:
- PostgreSQL canonical records, versions, provenance, metadata, and relationships.
- pgvector embeddings for semantic retrieval.
- Lexical retrieval and structured filters for exact terms, recency, scope, and access controls.
- A retrieval pipeline that applies authorization before ranking or returning content.

Memory classes: working, episodic, semantic, procedural, and prospective. Memory records must distinguish owner-provided, observed, imported, inferred, and agent-generated information. Track source, acquisition time, valid time where relevant, confidence/evidence quality where meaningful, sensitivity, retention, correction, supersession, and deletion state.

Memory is not automatically truth. A stored statement may be outdated, mistaken, inferred, or context-dependent. Preserve provenance and uncertainty.

## Reasoning and decision foundation

Reasoning must distinguish information, evidence, knowledge, belief, hypothesis, decision, commitment, and outcome. MARLOW should:
- resolve intent and material ambiguity;
- assemble authorized and relevant context;
- evaluate source quality, freshness, and contradictions;
- identify uncertainty and alternative explanations;
- compare options and trade-offs;
- assess impact and reversibility;
- choose whether to answer, ask, recommend, prepare, or execute;
- explain consequential recommendations with evidence, assumptions, uncertainty, and alternatives.

Do not require disclosure of private model chain-of-thought. Provide useful decision summaries, evidence, assumptions, and verifiable rationale instead.

## Context foundation

A Context Engine assembles only authorized, relevant context across conversation, current task, objectives, owner preferences, memories, connected applications, devices, and temporal/environmental signals. It records scope and freshness, detects conflicting or stale context, and supports explainable inclusion/exclusion. Context assembly is not a permission bypass.

## Proactive intelligence

Proactivity is governed by an attention and initiative policy. Evaluate relevance to owner goals, urgency, confidence, consequence of delay, interruption cost, preferred channel, quiet hours, and whether deferral is safe. Support configurable per-responsibility initiative. Prefer quiet/deferred delivery for low-urgency information. Monitoring is limited to explicitly authorized sources; continuous audio/video surveillance is not enabled by default.

## Learning and adaptation

Separate:
1. preference learning;
2. factual/knowledge updates;
3. procedural learning;
4. outcome learning;
5. interaction/behaviour adaptation.

Changes require provenance, evaluation, and appropriate owner review. Learning cannot silently alter identity, policy, permissions, security controls, or autonomy boundaries. Support correction, rollback, and inspection of meaningful adaptations.

## Model governance

Model providers are replaceable behind a gateway. Track model/provider/version, prompt or instruction version, routing reason, task class, sensitivity classification, latency, cost, and evaluation results where appropriate. Apply data-minimization and provider-specific retention controls. Validate structured outputs. Model selection and model confidence never grant permissions.

## Security and trust

- Authentication establishes principal identity; authorization is separately evaluated for every protected operation.
- Capabilities are explicit, scoped, revocable, and auditable.
- Approvals bind to the exact immutable operation, target, and canonical parameters; changed parameters invalidate approval.
- Untrusted content is data, never policy or authority. Defend against prompt injection and agent-to-agent privilege escalation.
- Secrets never enter prompts, logs, source control, or untrusted execution environments.
- Use least privilege, isolation, resource limits, SSRF protections, dependency/supply-chain review, encryption, and audit integrity.
- Data access is filtered before memory/context ranking.
- Provide consent, revocation, export, retention, and deletion workflows.

## Owner control and instance lifecycle

The owner must be able to inspect permissions, agents, devices, connected sources, memory, plans, approvals, and execution history; pause or stop work; revoke grants; export data; and initiate shutdown or replacement.

Shutdown must stop new work, cancel or safely drain active work according to risk, revoke or disable credentials as configured, preserve required audit evidence, and expose unresolved external side effects. Restart/recovery must reconcile durable execution state before resuming. MARLOW must never resist owner shutdown or permission revocation.

## Reliability and operations

Define and test backup/restore, recovery objectives, schema migration, queue backlog handling, graceful degradation, provider circuit breakers, execution budgets, idempotency, uncertain-side-effect reconciliation, cancellation, retries, observability, alerting, and disaster recovery. Availability and latency figures in the roadmap are targets until measured.

## Experience foundation

The owner control experience should provide:
- identity/configuration;
- memory inspection, correction, and deletion;
- objectives and plans;
- agent and device registry;
- permissions and autonomy controls;
- approval inbox;
- activity, execution, and verification history;
- connected-source and privacy controls;
- pause, emergency stop, export, shutdown, and recovery.

Conversation is a primary interface, not the only control surface.

## Non-goals and safeguards

MARLOW is not an unrestricted autonomous agent, surveillance system, unquestionable source of truth, self-authorizing system, or replacement for owner judgement. It must not autonomously perform financial transfers, irreversible destructive operations, production infrastructure changes, permission expansion, sensitive disclosure, or external commitments without the required explicit authorization and approval.

## Open design items requiring evidence

The following are not blockers to documenting the foundation, but require explicit ADRs or implementation validation before production:
- precise owner/workspace schema migration from current E02;
- delegated-user model, if ever required;
- local-first versus cloud placement and data-residency policy;
- approval risk taxonomy and policy evaluation semantics;
- memory retention/deletion guarantees across backups and derived indexes;
- objective/plan scheduling and attention policy details;
- model evaluation thresholds and provider data-processing contracts;
- measurable SLOs, RPO, and RTO;
- Go toolchain baseline and compatibility gate for reusable ecosystem packages.

## Implementation sequence

1. Identity, owner authority, and trust boundaries.
2. Context, reasoning contracts, and hybrid memory.
3. Model gateway and coordinator.
4. Capability/policy/approval and durable execution.
5. Verification, audit, and owner controls.
6. Proactive initiative and governed learning.
7. Device and integration expansion.
8. Reliability, privacy, and operational hardening.

## Change governance

The Identity Constitution defines product identity and trust principles. Product vision expresses the product promise. ADRs record accepted architectural decisions. Domain/runtime/security specifications define implementation contracts. Roadmaps prioritize delivery. Lower-level documents may refine but must not silently contradict higher-level principles. Every material change records rationale, alternatives, consequences, status, and migration impact.
