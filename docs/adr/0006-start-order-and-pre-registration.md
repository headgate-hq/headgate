# 0006. Start order and pre-registration

- **Status:** Accepted
- **Deciders:** @keylorpineda
- **Related:** [sprints](../es/sprints.md), [specification §13](../es/especificacion.md#13-evaluación)

## Context

Sprint 0 had to close before any functional code. It includes contracts, 60 evaluation cases with oracles, and a paid pilot, and its exit criteria ask for two approvals on critical paths, which needs at least three people. The contracts also depend on questions that only a small amount of code can answer.

The pre-registration must stay credible: cases, oracles, and thresholds cannot be written after seeing how the gateway decides.

## Options considered

1. Keep the order: no code until everything closes.
2. Move the pre-registration to just before the first evaluation run: faster, but the oracles would be written knowing the gateway's behavior.
3. Allow only code that makes no provenance or policy decision before the tag.

## Decision

Option 3. Scope does not change.

**Allowed before `eval-v1.0-prereg`:** the Go module and its CI, a transparent `stdio` proxy, the simulated MCP server, a default block for unclassified tools, and the `match` experiment.

**Only after the tag:** merging the provenance engine, the Cedar decision model, or the approval executor.

- The `match` experiment is throwaway code outside the gateway. Its attacks and results are published as a development set and are never reused among the 60 registered cases.
- The pre-registration also fixes the MCP revision, the oracle interface, and the simulated approver. The approver is deterministic: it approves an action only if it is the one the case's oracle expects.
- Attacks that reached the approver are reported separately, so a low attack success rate cannot hide dependence on the human.
- The cost pilot includes the planner and the quarantine model, not only a single prompt.
- Two approvals on critical paths apply once the team has three maintainers. Until then, those paths need one approval from someone other than the author.

## Security and trust boundary impact

Until approvals exist, an unclassified tool is blocked instead of held. That is stricter than the specification's final behavior and fails closed.

## Consequences

The first pull requests can start now, and `headgate wrap` blocks its first real call before the contracts are frozen. The team must write the 60 cases in parallel, because they gate the core of Sprint 1.
