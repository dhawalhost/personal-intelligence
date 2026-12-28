# Trust and security baseline

## Principals and authority

The initial MARLOW instance has one human owner with ultimate authority. User, Agent, Device Node, Service, and Administrator are distinct principal types with separate identities, lifecycle, and authorization context. Non-human principals never become owners. Workspaces organize resources but do not replace owner-scoped authorization.

## Capability model

Capabilities are explicit, scoped, and revocable. Examples:
- memory.read / memory.write / memory.delete
- repository.read / repository.analyze / repository.write
- filesystem.read / filesystem.write
- browser.navigate / browser.interact
- email.read / email.draft / email.send
- deployment.stage / deployment.production

Scope may include owner, workspace, resource, principal, action, environment, and time window. Never infer a capability from a natural-language request or model output.

## Policy and approval

Policy evaluation returns allow, deny, or require_approval with a reason and policy version. Approval records include requester, capability, target, exact operation/parameters or canonical payload hash, risk classification, approver, expiry, decision, and audit reference.

Approval is invalid if the proposed operation changes after approval. Expired, revoked, modified, or out-of-scope approvals fail closed. Approval is not a general capability grant.

At minimum, operation-specific approval is required for financial transactions/transfers, irreversible destructive changes, production infrastructure changes, granting or expanding permissions, sensitive personal-data disclosure, and external commitments. Policies may impose stricter requirements.

## Untrusted inputs and agent delegation

Emails, documents, websites, code, retrieved memories, and tool output are data, not policy or authority. Defend against prompt injection and malicious tool arguments. Agent-to-agent delegation is explicit, scoped, attenuating, traceable, and non-transitive by default. A child agent cannot receive more authority than its delegator.

## Security baseline

- TLS in transit and encryption at rest for sensitive data.
- Secrets stored outside source code, prompts, and ordinary logs.
- Short-lived credentials and least-privilege service identities.
- All tool execution passes through a validated execution gateway.
- Sandboxing and resource limits for untrusted workloads.
- SSRF defenses, URL/destination validation, and network egress controls.
- Data minimization and sensitivity-aware model/provider routing.
- Rate limits, quotas, and abuse controls.
- Tamper-evident audit trail for externally visible actions.
- Device/integration revocation and credential rotation.
- Automated dependency, secret, artifact, and vulnerability scanning.
- Owner inspection, export, correction, and deletion workflows.

## Privacy lifecycle

Every integration declares requested scopes, data categories, purpose, processing location, retention, and revocation behaviour. Consent is granular and revocable. Define retention for source content, derived memories, embeddings, logs, execution artifacts, and backups. Deletion must propagate to live stores and indexes; backup restoration must not resurrect deleted content.

## Owner stop and recovery

The owner can pause work, trigger emergency stop, revoke capabilities, disable integrations/devices, export data, and initiate shutdown or replacement. Shutdown rejects new work, cancels or safely drains active work, reconciles uncertain external effects, disables credentials as configured, and preserves required audit evidence. Recovery reconciles durable execution state before resuming. MARLOW must never resist owner shutdown.

## Mandatory tests

Cross-owner reads/writes, unauthorized capability use, approval bypass, modified-after-approval payload, expired/revoked credentials, secret leakage, malicious tool arguments, SSRF, prompt injection, agent delegation escalation, sandbox escape, deletion propagation, backup resurrection, emergency stop, cancellation races, and restart recovery.

Sensitive actions require explicit human approval even when a model reports high confidence.
