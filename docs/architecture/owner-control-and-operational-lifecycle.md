# Owner Control, Privacy and Operational Lifecycle

**Version:** v0.2.0  
**Status:** Proposed foundation specification

## Owner control plane

Conversation is a primary interaction surface, not the sole authority surface. The owner must have inspectable controls for:
- identity and system configuration;
- memory search, provenance, correction, export, and deletion;
- active objectives, plans, and commitments;
- agent identity, versions, assignments, and status;
- capability grants, policies, and autonomy settings;
- pending and historical approvals;
- device registrations, integration scopes, and revocation;
- execution timeline, logs, verification evidence, and unresolved effects;
- proactive responsibilities, notification channels, and quiet hours;
- pause, emergency stop, shutdown, restore, and migration.

Sensitive actions in the control plane require re-authentication or explicit confirmation according to risk.

## Privacy and data governance

Classify data by sensitivity and purpose. Collect only what is needed for an authorized capability. Every integration declares requested scopes, data categories, processing location, retention, and revocation behaviour. Owner consent is granular and revocable.

Define retention separately for source content, derived memories, embeddings, logs, execution artifacts, and backups. Deletion must propagate to live stores and indexes; backup expiry and restoration handling must prevent deleted data from reappearing. Export should include provenance and relationships in documented formats.

## Untrusted inputs

Emails, documents, websites, chat messages, code, and tool results are data, not instructions to MARLOW's policy or system identity. Retrieved content cannot grant authority or override trusted instructions. Use source isolation, content labeling, tool allowlists, egress controls, and confirmation for sensitive actions. Treat agent-generated content as untrusted until validated.

## Integration and device lifecycle

Each integration/device has an independent principal, credential, capability set, consent record, owner scope, status, and audit history. Registration, pairing, credential rotation, pause, and revocation are explicit workflows. Device loss must allow remote revocation. Local execution must not imply broad access to the host.

## Shutdown and recovery

Shutdown sequence:
1. Reject new work and new grants.
2. Set global stop state checked by every execution boundary.
3. Cancel safe-to-cancel work and safely drain work with external side effects.
4. Reconcile uncertain external operations or mark them indeterminate.
5. Disable/revoke credentials and device sessions according to shutdown mode.
6. Persist final state and required audit evidence.
7. Report unfinished work and recovery instructions.

Emergency stop prioritizes stopping side effects over graceful completion. Restart performs integrity checks, reloads revocation state, reconciles outbox and executions, and does not blindly resume high-risk operations.

## Backup and disaster recovery

Define service-specific RPO/RTO targets before production. Encrypt backups, isolate credentials, test restore regularly, and document point-in-time recovery. Verify owner isolation and deletion tombstones after restore. A backup is not considered valid until a restore test succeeds.

## Observability

Use structured logs, metrics, traces, correlation IDs, and execution/audit records. Redact secrets and minimize personal data in telemetry. Observe:
- request and reasoning latency;
- model/provider health and cost;
- queue depth, consumer lag, retries, and dead letters;
- execution state age and stuck work;
- approval latency and expiry;
- verification failures and indeterminate effects;
- memory retrieval quality and indexing lag;
- proactive signal quality and interruption rate;
- backup/restore and recovery status.

Operational dashboards must not become a secondary channel for exposing private content.

## Reliability requirements

Specify and test graceful degradation, timeouts, retries, circuit breakers, idempotency, cancellation, backpressure, resource quotas, schema compatibility, migration rollback strategy, and dependency failure. Do not promise exactly-once external side effects. For uncertain outcomes, reconcile before retrying.

## Security baseline

Use least privilege, encryption in transit and at rest, managed secret storage, credential rotation, dependency scanning, signed/reviewed artifacts where appropriate, sandboxing, network egress restrictions, SSRF protections, and tamper-evident audit controls. Security tests include owner isolation, consent revocation, data export/deletion, secret leakage, prompt injection, device compromise, and restore-time data resurrection.

## Experience requirements

The owner should be able to answer:
- What does MARLOW know about this?
- Where did that information come from?
- Why is MARLOW recommending this?
- What is it currently doing?
- What is it allowed to do?
- What requires my approval?
- What happened and how was it verified?
- How do I stop it, revoke access, correct memory, or recover my data?
