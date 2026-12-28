# ADR-0004: Hybrid Memory and Knowledge Architecture

- **Status:** Proposed
- **Date:** 2026-12-28

## Context

MARLOW needs durable personal memory, semantic retrieval, exact lookup, structured relationships, provenance, and owner-controlled lifecycle. A vector database alone cannot provide the required authority and lifecycle guarantees.

## Decision

PostgreSQL remains the canonical store for memory records, ownership, metadata, provenance, versions, relationships, and lifecycle. pgvector provides semantic retrieval. Lexical search and structured filtering complement semantic similarity. Access and sensitivity filtering occur before ranking and context assembly.

Memory classes are working, episodic, semantic, procedural, and prospective. Every durable memory records origin and provenance and distinguishes owner-provided, observed, imported, inferred, and agent-generated information.

## Consequences

- Embeddings are derived indexes, never canonical truth.
- Retrieval quality is evaluated across semantic, lexical, freshness, and scope signals.
- Correction, supersession, deletion, and export propagate to derived indexes and caches.
- Contradictions preserve lineage and uncertainty rather than silently overwriting history.
- Retention and backup deletion semantics require explicit operational policies.

## Rejected alternatives

- Vector-only memory: inadequate for provenance, exact filtering, lifecycle, and referential integrity.
- Separate graph database at the outset: premature until relational graph traversal is measured as a bottleneck.
