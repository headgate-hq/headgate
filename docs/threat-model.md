# Headgate threat model

Living document. It must be updated in the same pull request as any change that moves a trust boundary: policy evaluation, approvals, provenance, the operator, network policy, database roles, OIDC or mTLS, the quarantine model, or CI workflows.

The detailed actors, assets, trust assumptions, and per-component STRIDE analysis are in [section 2 of the specification](es/especificacion.md#2-problema-y-modelo-de-amenazas). This file holds the standards mapping and the change log.

## Trust boundaries

1. **Untrusted content to the quarantine model.** Logs, tickets, web pages, and tool output written by third parties. Never reaches the planner as raw text.
2. **Planner to gateway.** Every tool call crosses here, and MCP methods the gateway cannot track are rejected. The gateway is the only network path to tools and the only holder of credentials.
3. **Gateway to infrastructure.** Writes execute only after a policy decision and, when required, a revalidated approval.
4. **Control plane to gateway.** Signed policy bundles with a monotonic generation.
5. **Approver to API.** Human approvals authenticated with OIDC and bound to the exact action. Nothing received from the MCP client counts as an approval. Wrap mode signs with a local key instead of OIDC.
6. **CI and supply chain.** Workflows, dependencies, and images that produce what runs.

## Known limits

- **Control-flow injection.** Provenance tracks where each *value* came from. It does not fully prevent untrusted text from influencing *which* trusted value the planner selects, or which tool it calls. Headgate mitigates this by requiring approval for high-risk actions regardless of provenance, and the evaluation reports these cases separately instead of hiding them.
- **Wrap mode.** Provenance is inferred by comparing values, and a process running as the same user can read the local approval key. Servers without a readable state cannot detect a change between approval and execution.
- **Free text.** Provenance is not tracked through arbitrary free-text arguments; critical arguments must be typed references.

## OWASP Top 10 for LLM Applications (2025)

| Risk | Headgate control |
|---|---|
| LLM01 Prompt Injection | Planner and quarantine split; argument-level provenance; untrusted critical arguments require approval. |
| LLM02 Sensitive Information Disclosure | Scrubbing before the model; secrets never in tool output, events, or model context. |
| LLM03 Supply Chain | Pinned dependencies and actions, SBOM, signed images, provenance attestations. |
| LLM04 Data and Model Poisoning | Retrieved runbook fragments carry provenance and are treated as untrusted. |
| LLM05 Improper Output Handling | Model output is validated against JSON Schema; quarantine output is strictly typed. |
| LLM06 Excessive Agency | Least-privilege tools, Cedar policies, approvals bound to the action, fail-closed. |
| LLM07 System Prompt Leakage | No secrets or authorization logic in prompts; enforcement lives in the gateway. |
| LLM08 Vector and Embedding Weaknesses | Tenant-scoped retrieval; provenance labels on every retrieved chunk. |
| LLM09 Misinformation | Diagnoses cite evidence references; actions are verified against cluster state before execution. |
| LLM10 Unbounded Consumption | Token and cost budgets with a circuit breaker; rate limits per tenant. |

## OWASP Top 10 for Agentic Applications

| Risk | Headgate control |
|---|---|
| ASI01 Agent Goal Hijack | Untrusted text cannot set action arguments without approval; control-flow injection is measured separately. |
| ASI02 Tool Misuse and Exploitation | Per-tool risk classes, typed parameters, and policy evaluation of every call. |
| ASI03 Identity and Privilege Abuse | The agent has no credentials or network egress; the gateway holds scoped identities. |
| ASI04 Agentic Supply Chain Vulnerabilities | Upstream MCP servers are allow-listed and pinned; signed policy bundles. |
| ASI05 Unexpected Code Execution | No arbitrary command tool; sandboxed, read-only containers with dropped capabilities. |
| ASI06 Memory and Context Poisoning | Retrieved and remembered content keeps its provenance and stays untrusted. |
| ASI07 Insecure Inter-Agent Communication | Planner and quarantine exchange only schema-validated messages through the gateway. |
| ASI08 Cascading Failures | Fail-closed defaults, revalidation before execution, rate limits, and replica isolation. |
| ASI09 Human-Agent Trust Exploitation | Approval cards show each argument's origin; approvals are single-use and expire. |
| ASI10 Rogue Agents | Every decision is recorded in a hash-chained audit log; policies can revoke an agent's tools instantly. |

## Change log

| Change | Pull request | Boundaries affected |
|---|---|---|
| Initial threat model and standards mapping | [#3](https://github.com/headgate-hq/headgate/pull/3) | All |
| Declare the control-flow injection limit | Credibility pass | 1, 2 |
| Define the MCP surface, approval lifecycle, wrap mode limits, and policy order | ADRs [0002](adr/0002-mcp-protocol-version-and-sdk.md) to [0005](adr/0005-policy-decision-order.md) | 2, 3, 5 |
