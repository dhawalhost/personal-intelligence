# Reasoning, Context, Memory and Knowledge Architecture

**Version:** v0.2.0  
**Status:** Proposed foundation specification

## Responsibilities

This specification defines the conceptual contracts for four cooperating capabilities. They may initially be implemented inside the Go modular monolith.

- **Context Engine:** assembles authorized, relevant context for a task.
- **Reasoning Framework:** evaluates intent, evidence, uncertainty, options, and consequences.
- **Memory Fabric:** stores and retrieves owner-scoped memories and their provenance.
- **Knowledge Layer:** represents entities, relationships, claims, and evidence where structured knowledge is useful.

## Context assembly

Context is assembled from bounded sources: current conversation, task and plan state, active objectives, owner preferences, memories, explicitly connected applications, registered devices, and authorized temporal/environmental signals.

Each context item carries:
- source and source identity;
- owner and applicable workspace scope;
- access classification and sensitivity;
- observed/acquired time and valid-time interval where relevant;
- freshness/expiry policy;
- provenance and transformation history;
- confidence/evidence quality where meaningful.

Authorization and data minimization occur before retrieval results enter the reasoning context. Relevance ranking must not expose unauthorized content. The engine should identify stale, conflicting, duplicated, or low-confidence items and allow the reasoning layer to qualify them.

A context snapshot should be reproducible enough to explain a consequential decision without retaining unnecessary sensitive raw content. Store references, hashes, or minimized summaries where appropriate.

## Reasoning contract

Reasoning inputs include normalized intent, authorized context, task constraints, available capabilities (as descriptive data only), policies, and model/task profile. Reasoning output is structured and validated.

A decision record should capture:
- intent interpretation and material ambiguity;
- relevant evidence references;
- assumptions and unknowns;
- alternatives considered at a useful summary level;
- expected benefits, risks, and reversibility;
- recommendation or selected action;
- confidence calibrated to evidence;
- required clarification or approval;
- model/provider/version and instruction version when applicable.

Do not persist or expose private chain-of-thought. Preserve concise rationale, evidence, assumptions, and decision outcomes.

Reasoning is advisory to the policy engine. It cannot authorize itself, mint capabilities, bypass approval, or directly execute tools.

## Epistemic vocabulary

| Term | Definition |
|---|---|
| Information | Received or retrieved content not yet assessed. |
| Evidence | Information relevant to supporting or challenging a claim. |
| Knowledge | A claim or model retained with context and provenance. |
| Belief | A current, revisable assessment of a proposition. |
| Hypothesis | A candidate explanation awaiting validation. |
| Decision | A selected course of action with rationale. |
| Commitment | An authorized obligation or intention. |
| Outcome | An observed result, including failure or uncertainty. |

A memory is a record, not a guarantee of truth. Inferences must remain labelled as inferences. Contradictory claims should coexist with provenance until reconciled; do not silently overwrite history.

## Hybrid memory model

PostgreSQL is canonical for memory records, ownership, provenance, metadata, version history, relationships, and lifecycle state. pgvector supports semantic retrieval. Lexical search and structured filters support exact names, identifiers, dates, scope, and freshness.

Retrieval combines:
1. owner/workspace and permission filtering;
2. sensitivity and retention filtering;
3. lexical, semantic, and structured retrieval;
4. freshness and source-quality signals;
5. deduplication and contradiction awareness;
6. ranking and context-budget selection;
7. provenance-bearing results.

Embedding similarity is a relevance signal, not authorization or truth.

## Memory classes

- **Working:** short-lived task/conversation context.
- **Episodic:** events and experiences with temporal context.
- **Semantic:** facts, concepts, preferences, and relationships.
- **Procedural:** validated ways of performing tasks.
- **Prospective:** future intentions, reminders, and pending commitments.

Memory class does not determine sensitivity or authority.

## Memory provenance and lifecycle

Every durable memory must identify its origin class: owner-provided, observed, imported, inferred, or agent-generated. Where available, retain source reference, acquisition timestamp, extractor/agent, transformation version, confidence/evidence notes, and the actor responsible for correction.

Lifecycle states should include candidate, active, superseded, archived, deletion-pending, and deleted/tombstoned as appropriate. Support:
- owner inspection and correction;
- duplicate detection and consolidation with lineage;
- time validity and freshness;
- explicit supersession rather than destructive overwrite;
- retention and expiry;
- deletion propagation to embeddings, caches, indexes, and derived references;
- export and audit of lifecycle operations.

Backup retention and legal/operational deletion guarantees must be documented separately. A tombstone must prevent deleted content from being reintroduced by stale indexes or restored backups.

## Knowledge graph

Use entities and relationships when they provide clear value for identity resolution, temporal facts, dependencies, or cross-document connections. Every claim/edge should retain provenance, scope, validity, and confidence as appropriate. Avoid turning every text fragment into a graph entity. Relational records remain authoritative; graph-like traversal can be implemented over PostgreSQL until scale justifies another store.

## Privacy and isolation

Memory access is owner-scoped. Workspace scope may narrow access but must not broaden it beyond owner authority. Access checks precede ranking. Sensitive data receives explicit classification, retention, and processing rules. Model providers receive only the minimum context required for a task. User correction/deletion must cover derived data.

## Evaluation

Test retrieval precision/recall on representative tasks, stale-memory handling, contradictory facts, provenance preservation, owner isolation, unauthorized retrieval, deletion propagation, embedding rebuild, prompt injection in retrieved content, and context budget behavior. Evaluate reasoning outputs for factual grounding, uncertainty calibration, decision usefulness, and policy compliance.
