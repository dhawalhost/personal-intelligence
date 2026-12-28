# Reusable Technology Ecosystem

MARLOW should reuse proven components from the wider dhawalhost engineering
ecosystem where doing so improves reliability or delivery speed. Reuse must not
create accidental coupling to unfinished products or force incompatible
toolchains into the MARLOW core.

## Integration principles

1. **Independent first:** a reusable project remains independently buildable,
   testable, documented, and versioned.
2. **Stable contracts:** MARLOW integrates through narrow interfaces or released
   module versions, not copied internal implementation details.
3. **Compatibility before adoption:** Go toolchain, dependencies, license,
   security posture, API stability, and test quality must be checked.
4. **No premature platform dependency:** a project is not a MARLOW dependency
   merely because it could be useful later.
5. **Upstream improvements:** defects and generally useful features discovered
   through MARLOW should be fixed in the owning library when appropriate.
6. **Evidence over claims:** benchmark and test claims must be reproduced before
   being used to justify adoption.

## Initial repository inventory

This inventory is based on the repository metadata and top-level documentation
available during the first review. It is a candidate map, not a certification
of implementation quality.

| Repository | Potential MARLOW contribution | Initial disposition |
|---|---|---|
| `nqjson` | JSON path queries and transformations for dynamic payloads, agent outputs, and configuration inspection | Evaluate first; Go 1.23.10 and zero runtime dependencies are compatible with MARLOW's Go 1.24 baseline. Keep typed domain state in typed Go models. |
| `orphyl` | Definition graph, schema validation, versioned snapshots, provenance, decision tables, transforms, templates, workflow definitions, and dynamic UI evaluation | Very high strategic fit for declarative definitions and deterministic plan/config evaluation. Core is database/auth agnostic, but currently requires Go 1.26.2. Evaluate as a module after the MARLOW toolchain decision. |
| `orphyl-cloud` | Multi-tenant definition control plane, protected releases, approvals, audit, webhooks, and embedded console | Strong reference implementation and potential external control-plane integration. It overlaps MARLOW tenancy, identity, approvals, and audit, and currently requires Go 1.26.11. Do not import its application layer into MARLOW. |
| `flagura` | Feature management, local SDK evaluation, rollout rules, change governance, config synchronization, and audit | Strong later-stage candidate for operational feature rollout. Current module declares Go 1.26.7 and toolchain Go 1.27.3; not compatible with the current MARLOW baseline without a toolchain decision. Never use feature flags as authorization. |
| `gokit` | Shared HTTP, middleware, health, logging, audit, crypto, id generation, event bus, and observability primitives | High strategic value, but current module requires Go 1.26.11. Do not import into MARLOW until toolchain compatibility and package-level boundaries are resolved. |
| `wardseal` | IAM, OIDC/OAuth2, SAML, MFA, SCIM, machine identity, policy, and governance reference implementation | Treat as a separate product and reference architecture. Current module requires Go 1.26.10; do not couple the MARLOW identity core to the full Wardseal application. Explore stable protocol clients or extracted packages later. |
| `leverflag` | Feature flags, rollout rules, evaluation API, workspace and API-key patterns | Separate earlier feature-management project; review independently from Flagura and avoid integrating overlapping feature-flag systems without a clear reason. Its module requires Go 1.24.6. |
| `go-service-template` | Service composition, integration-test patterns, migrations, deployment and developer experience | Reference material only for now; it depends on newer Go and gokit versions. |
| `atlas-knowledge` | Knowledge provenance, evidence, decision records, evolving knowledge graph, and documentation governance | Use as a conceptual/documentation reference. Do not treat it as a runtime dependency. |
| `hooknetic` | Webhook ingestion, delivery, retries, and provider patterns | Revisit when MARLOW's event/webhook integration boundary is designed; top-level README alone is insufficient for adoption. |
| `go-automator` | Potential automation primitives | Revisit after inspecting implementation, tests, and API stability. |
| `apigate`, `authn`, `eventr` | Potential future gateway, authentication, and event components | Repositories were empty at review time; no implementation to adopt yet. |
| `pubsub`, `corelib`, `awetools` | Potential shared utilities | Insufficient top-level documentation to recommend integration. Inspect code and tests before deciding. |

RepoNerve was not returned by the current repository search; revisit it if its
repository location or name is clarified.

## Proposed reuse sequence

### Near term: E02 identity and tenancy

- Keep MARLOW's identity domain model and PostgreSQL/RLS boundary native.
- Use Wardseal as a security and protocol design reference, not as an imported
  monolith.
- Review gokit's ID generation, audit, error, health, and observability packages
  individually after resolving its Go toolchain requirement.
- Add reusable test helpers only when their contracts are small and stable.

### Core platform: events and execution

- Evaluate Orphyl core for definition graphs, declarative workflow definitions,
  decision tables, transforms, templates, and provenance. Let it validate and
  evaluate definitions; MARLOW must remain authoritative for durable task state,
  retries, approvals, side-effect execution, and outcome verification.
- Do not import Orphyl Cloud's tenancy or authorization layer into MARLOW. Its
  control-plane implementation is useful as a reference or a separately hosted
  integration, not as a second source of truth for MARLOW identity.
- Evaluate gokit's event bus and reliability primitives against MARLOW's
  NATS JetStream architecture. Do not replace JetStream with an in-memory bus.
- Evaluate hooknetic and go-automator for webhook and workflow capabilities
  after inspecting their actual code.
- Keep MARLOW's durable execution state machine and event contracts authoritative.

### Cognition and configuration

- Benchmark nqjson on representative MARLOW payloads before adopting it.
- Use it for dynamic JSON exploration or transformation where its semantics
  are valuable; do not use untyped JSON as a replacement for domain models.
- Reuse Atlas knowledge practices for provenance, evidence, and decision history.

### Later capabilities

- Evaluate Flagura as the preferred feature-management candidate for staged
  rollouts and operational switches once MARLOW needs runtime feature controls.
  Keep authorization and autonomy permissions in MARLOW's capability/policy
  enforcement, never in feature flags.
- Revisit Wardseal interoperability for identity federation, service principals,
  machine identity, and policy governance. Keep authorization enforcement
  inside MARLOW's own capability model unless a deliberate service boundary
  is introduced.


## Go toolchain compatibility decision

The current MARLOW module declares Go 1.24. The strongest reusable projects
currently declare newer baselines:

- Orphyl core: Go 1.26.2.
- Wardseal: Go 1.26.10.
- Orphyl Cloud and gokit: Go 1.26.11.
- Flagura: Go 1.26.7 with a Go 1.27.3 toolchain directive.

Before importing Orphyl or gokit directly, decide whether MARLOW should move to
Go 1.26.11. That would align with Orphyl core, Wardseal, Orphyl Cloud, and
gokit, but it is a platform-wide toolchain decision that must update CI,
Dockerfiles, local development guidance, and compatibility testing together.
Flagura should be assessed separately because its toolchain directive is newer.
Until that decision is made, keep these projects independent and integrate only
through stable external contracts where necessary.

## Adoption gate

A candidate can become a MARLOW dependency only after a short technical review
records:

- exact package/API surface used;
- supported Go versions and transitive dependency impact;
- license and security posture;
- test coverage and failure behaviour;
- performance evidence where relevant;
- versioning and compatibility policy;
- ownership and upstream contribution plan;
- fallback or replacement boundary.

## Decision

MARLOW will be developed alongside the reusable dhawalhost libraries, but
will not depend on every repository by default. Improvements should flow back
to the library that owns the capability, while MARLOW consumes stable releases
through explicit interfaces.
