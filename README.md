<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/brand/headgate-horizontal-dark.svg">
    <img src="docs/assets/brand/headgate-horizontal-light.svg" alt="Headgate" width="320">
  </picture>
</p>

**Argument-level provenance gateway for AI agents.**

Headgate sits between AI agents and your infrastructure. Every action an agent wants to take passes through it, and Headgate checks **where each argument came from** before letting it through. Values that come from trusted sources pass. Values that came from untrusted content — a log line, a ticket, a web page an attacker could have written — require a human approval bound to that exact action.

> **Status: pre-alpha, under active design.** Nothing here is ready for production. The design is public from day one.

## Why

Agents can already investigate an outage in seconds. But an agent that reads attacker-controlled text (indirect prompt injection) can be steered into harmful actions that look legitimate: rolling back to a vulnerable version, scaling a service to zero, or exfiltrating data with an allowed tool. Static allow-lists can't tell those apart from real work. Provenance can.

## How it works (planned)

- **MCP proxy in Go** — the agent's only path to tools; network policy and RBAC enforce it.
- **Opaque references** — tools return `ref:<source>#<id>` handles; the gateway knows the origin of every value.
- **Planner / quarantine split** — the planning model never reads untrusted text; a tool-less quarantined model extracts typed data from it.
- **Cedar policies** — decisions per argument origin: allow, deny, or require approval.
- **Approvals** — signed, single-use, bound to the exact action, and revalidated right before execution.
- **Fail-closed** and a **hash-chained, verifiable audit log**.

## Documentation

- [Technical specification (ES)](docs/es/especificacion.md)
- [Secure development from day 0 (ES)](docs/es/desarrollo-seguro.md)
- [Workflow: branches, PRs and commits (ES)](docs/es/flujo-de-trabajo.md)
- [Sprint plan (ES)](docs/es/sprints.md)
- [Threat model](docs/threat-model.md)
- [Architecture decision records](docs/adr/)
- [Governance](GOVERNANCE.md) and [maintainers](MAINTAINERS.md)

## Security

Please report vulnerabilities privately — see [SECURITY.md](SECURITY.md).

## License

[Apache-2.0](LICENSE)
