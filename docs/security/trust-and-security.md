# Trust and security baseline

## Principals

User, Agent, Device Node, Service, and Administrator are distinct principal types. Each has an identity, lifecycle, and auditable authorization context.

## Capability model

Capabilities are explicit, scoped, and revocable. Examples:
- memory.read / memory.write / memory.delete
- repository.read / repository.analyze / repository.write
- filesystem.read / filesystem.write
- browser.navigate / browser.interact
- email.read / email.draft / email.send
- deployment.stage / deployment.production

Scope may include tenant, workspace, resource, principal, action, and time window. Never infer a capability from a natural-language request or model output.

## Policy and approval

Policy evaluation returns allow, deny, or require_approval with a reason and policy version. Approval records include requester, capability, target, exact operation/parameters, risk classification, approver, expiry, decision, and audit reference.

Approval is invalid if the proposed operation changes after approval. Expired, revoked, or out-of-scope approvals must fail closed.

## Security baseline

- TLS in transit and encryption at rest for sensitive data.
- Secrets stored outside source code, prompts, and ordinary logs.
- Short-lived credentials and least-privilege service identities.
- All tool execution passes through a validated execution gateway.
- Sandboxing and resource limits for untrusted workloads.
- SSRF defenses, URL and destination validation, and network egress controls.
- Prompt-injection defenses: treat retrieved documents and tool output as untrusted data.
- Rate limits and abuse controls.
- Immutable or tamper-evident audit trail for externally visible actions.
- Device revocation and credential rotation.
- Automated dependency, secret, and vulnerability scanning.

## Mandatory tests

Cross-tenant reads/writes, unauthorized capability use, approval bypass, modified-after-approval payload, revoked credentials, secret leakage, malicious tool arguments, SSRF, prompt injection, and privilege escalation.

Sensitive actions must require explicit human approval even when a model reports high confidence.
