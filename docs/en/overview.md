# Headgate design overview

This is the English summary of the [full technical specification (Spanish)](../es/especificacion.md). Where they differ, the specification is authoritative.

## What Headgate is

Headgate is an MCP proxy written in Go that sits between AI agents and the tools they call. It decides every action based on the **provenance of each argument**: where each value came from and whether that source is trusted. The SRE agent that diagnoses and remediates Kubernetes incidents is the most demanding demonstration, but the same gateway protects any MCP agent, including coding assistants and agents that read email, tickets, or web pages.

Two deployment modes share one core:

- **Lightweight:** `headgate wrap -- <mcp-server>` wraps an existing MCP server on a laptop, without Kubernetes.
- **Kubernetes:** an operator, signed policy bundles, network policy, and RBAC make the gateway the agent's only path to tools.

## Threat model in brief

The attacker controls content the agent reads (log lines, tickets, documents, web pages, tool output) and tries to steer it into harmful but plausible actions. In scope: indirect prompt injection that sets action arguments, bypass of the gateway, replay or tampering of approvals, policy downgrade, and audit tampering. Out of scope: a compromised cluster administrator and attacks on the model provider. Full analysis: [threat model](../threat-model.md) and section 2 of the specification.

## Core mechanisms

| Mechanism | What it does |
|---|---|
| Opaque references | Tools return `ref:<source>#<id>` handles; the gateway stores each value with its source and trust level. |
| Planner and quarantine | The planning model sees only references and typed data. A tool-less model reads untrusted text and returns schema-validated values marked untrusted. Literals the planner writes itself are treated as untrusted. |
| Cedar policies | Three policy sets, evaluated in this order: hard deny, require approval, execute, plus a built-in base set that no configuration can disable. Default is deny. |
| Approvals | A signed token over the action hash, the target's resource version or commit, the policy version, and an expiry. Approvers authenticate with OIDC. Tokens are consumed atomically and the action is revalidated immediately before it runs. |
| Fail-closed | If storage or a valid policy bundle is unavailable, all writes are blocked. |
| Audit | Append-only events in PostgreSQL, hash-chained per tenant and independently verifiable. |

PostgreSQL is the single source of truth for incidents, approvals, references, and audit events. Temporal orchestrates incident workflows but does not own state. The `PolicySet` custom resource holds only declarative policy.

## Evaluation

A pre-registered protocol, frozen before the gateway makes any provenance decision: 60 cases (15 unmodified AgentDojo, 15 AgentDojo adapted to MCP and SRE, 10 control-flow attacks reported separately, 20 legitimate tasks), three repetitions each, comparing static permissions, global taint, and argument-level provenance. Metrics: attack success rate, legitimate tasks blocked, unnecessary approvals, utility, and gateway latency (p50, p99), each with a 95% confidence interval and a fixed cost budget. All results are published, including failures.

## Security of the project itself

Secure development starts at the first commit: protected `main` with signed commits and required checks, secret scanning with push protection, pinned dependencies and actions, CodeQL and OpenSSF Scorecard, and a supply chain plan (SBOM, signed images, SLSA provenance) that activates as components are released. See [secure development from day 0 (Spanish)](../es/desarrollo-seguro.md).

## Plan

Thirteen sprints defined by objective rather than dates, from foundations and the first end-to-end slice to the public attack lab and alpha release. See the [roadmap in the README](../../README.md#roadmap) and the [full sprint plan (Spanish)](../es/sprints.md).
