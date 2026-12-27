# 0005. Require approval before execute in policy evaluation

- **Status:** Accepted
- **Deciders:** @keylorpineda
- **Related:** [specification §6.1](../es/especificacion.md#61-modelo-de-decisión)

## Context

Policies are grouped in three Cedar sets: `hard_deny`, `execute`, and `require_approval`. The specification evaluated `execute` before `require_approval`, so a single broad `execute` policy would silently skip an approval that another policy required, including the mandatory approval for high-risk actions that mitigates control-flow injection.

## Options considered

1. Keep the order and reject overlapping policies in the operator: it needs policy analysis that wrap mode does not have.
2. Evaluate `require_approval` first: the stricter result wins without any analysis.

## Decision

Option 2. The order is `hard_deny` (with the embedded base set), `require_approval`, `execute`, and `DENY` by default.

Sprint 1 ships the three sets in minimal form, because its acceptance criteria already need a `REQUIRE_APPROVAL` result. Sprint 2 completes them.

## Security and trust boundary impact

A policy author can no longer weaken a required approval by adding a permit. Test: with a `permit` for every action in `execute`, `argo_rollback` still returns `REQUIRE_APPROVAL`.

## Consequences

To let an action run without approval, the author must narrow the `require_approval` policy that covers it. The policies in the specification give the same decisions under both orders, because their conditions do not overlap for actions in `execute`.
