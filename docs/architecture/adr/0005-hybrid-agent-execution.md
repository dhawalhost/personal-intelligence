# ADR-0005: Hybrid Agent Execution Runtime

- **Status:** Proposed
- **Date:** 2026-12-28

## Context

MARLOW must support deterministic platform operations and potentially untrusted scripts or generated workloads. One runtime model cannot provide the best combination of typed integration, performance, and isolation for all work.

## Decision

Use Go-native workers for trusted, deterministic, typed operations and isolated execution environments for arbitrary, untrusted, or user-supplied workloads. Both paths share the same authorization gateway, capability model, durable execution lifecycle, audit contract, and independent verification.

Isolated environments receive short-lived scoped credentials, constrained network egress, resource limits, and no ambient host or database access. Model-generated code cannot access secrets or production resources directly.

## Consequences

- Maintain one execution contract and policy boundary, not two independent agent platforms.
- Isolation profiles and resource budgets are explicit and tested.
- Runtime escape, SSRF, secret exfiltration, and privilege escalation are security test cases.
- The execution environment can evolve independently behind the stable contract.

## Rejected alternatives

- Execute arbitrary generated code inside the main Go process: unacceptable isolation boundary.
- Put every operation in a sandbox: adds unnecessary overhead and weakens typed integration ergonomics.
