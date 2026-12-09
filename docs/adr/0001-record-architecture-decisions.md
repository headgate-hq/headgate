# 0001. Record architecture decisions

- **Status:** Accepted
- **Deciders:** @keylorpineda

## Context

Headgate is a security project built by a small team. Decisions about trust boundaries, policy semantics, and cryptography must stay explainable long after they are made, both for reviewers and for anyone auditing the project.

## Decision

We record every significant architecture and security decision as an ADR in `docs/adr/`, using the template in `0000-template.md`. ADRs are reviewed through pull requests like code and are immutable once accepted; changes are made by a new ADR that supersedes the old one.

## Security and trust boundary impact

Any ADR that changes a trust boundary must reference the affected section of `docs/threat-model.md` and the tests that verify the new behavior.

## Consequences

Decisions become reviewable and auditable, at the cost of a short document per decision.
