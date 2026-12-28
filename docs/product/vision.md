# MARLOW — Product vision

## Purpose

MARLOW (Memory-Aware Reasoning, Learning and Orchestration Wingman) is a general-purpose personal intelligence platform that helps people understand, remember, decide, plan, and act across their digital environments—with user-controlled authority and transparent execution.

The platform is personal-first in experience but multi-user and multi-tenant in architecture. A user's private workspace is the initial deployment experience; the platform must not assume a single-user system.

## Product promise

A persistent intelligence layer that can:
- Understand requests and resolve intent.
- Retrieve relevant context and memories with provenance.
- Turn desired outcomes into explicit objectives, plans, and tasks.
- Delegate bounded work to agents and connected devices.
- Observe execution, verify results, and explain what happened.
- Learn from approved outcomes without silently expanding its authority.

## Three intelligence domains

### JARVIS — Cognitive intelligence
Conversation, intent interpretation, context assembly, reasoning, response generation, and memory interaction.

### FRIDAY — Operational intelligence
Event observation, monitoring, task dispatch, workflow execution, device communication, operational state, anomaly detection, and verification.

### Strategic Engine — Strategic intelligence
Objective management, goal decomposition, planning, scenario evaluation, resource estimation, delegation proposals, and outcome evaluation.

The domains share identity, memory, context, policy, tools, events, and execution infrastructure.

## Non-goals for the first releases

- Unrestricted autonomous control of a user's devices or accounts.
- Premature microservice decomposition.
- Continuous audio/video surveillance as a default behavior.
- Model-generated code with direct database or host access.
- Autonomous production changes, financial transactions, or external communications without policy authorization and required approval.
- Optimizing strategic planning before durable execution and verification work reliably.

## Trust principles

- User intent is not blanket authorization.
- Model confidence is not permission.
- Capabilities are explicit, scoped, revocable, and auditable.
- Approval is bound to the exact operation and parameters.
- Memory has provenance, retention, and deletion lifecycle.
- Users can inspect active agents, permissions, plans, and execution history.
