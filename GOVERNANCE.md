# Governance

Headgate is an open source project maintained by a small team. This document describes how decisions are made and how responsibility is shared.

## Roles

- **Maintainers** (`maintainers` team) own the project direction, releases, security response, and repository settings. They are listed in [MAINTAINERS.md](MAINTAINERS.md).
- **Area owners** (`gateway`, `policy`, `platform`, `evaluation` teams) own a component, review changes to it through `.github/CODEOWNERS`, and keep its part of the threat model current.
- **Contributors** propose changes through pull requests following [CONTRIBUTING.md](CONTRIBUTING.md).

## Decisions

- Day-to-day changes are decided in pull requests by the area owner's review.
- Architecture and security decisions are recorded as ADRs in [`docs/adr/`](docs/adr/). An ADR is accepted when the affected area owners and one maintainer approve its pull request.
- Changes to trust boundaries (policy evaluation, approvals, provenance, the operator, network policy, CI workflows) require a security-focused review and an update to [`docs/threat-model.md`](docs/threat-model.md).
- Disagreements that cannot be resolved in review are decided by a majority of maintainers; the reasoning is recorded in the pull request or an ADR.

## Bootstrap period

While the organization has a single member, an administrator may merge a pull request without a second approval through the ruleset's pull-request bypass. Required checks, signed commits, and linear history still apply. The bypass is removed, and critical paths move to two required approvals, as soon as the remaining area owners join.

## Security response

Vulnerability reports follow [SECURITY.md](SECURITY.md). Maintainers coordinate fixes and disclosure. Once the team has more than one member, a weekly security champion rotation starts, as described in [`docs/es/desarrollo-seguro.md`](docs/es/desarrollo-seguro.md).

## Changes to this document

Changes to governance require approval from a majority of maintainers.
