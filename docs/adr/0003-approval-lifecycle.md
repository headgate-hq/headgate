# 0003. Approval lifecycle from hold to execution

- **Status:** Accepted
- **Deciders:** @keylorpineda
- **Related:** [specification §7](../es/especificacion.md#7-aprobaciones) and [§8](../es/especificacion.md#8-persistencia), [ADR 0002](0002-mcp-protocol-version-and-sdk.md)

## Context

The specification described how an approval is signed and consumed, but not how a held call gets from `REQUIRE_APPROVAL` to execution:

- No contract field returned the `approval_id` to the gateway.
- `action_hash` covered values that were already redacted, so two different secrets could produce the same hash, and nothing said where the real value came from at execution time.
- The SQL guard covered `UPDATE` only, so the gateway role could insert a row that was already `approved`. The JWS check would still stop it from executing, but the table would show an approval nobody gave.
- A policy change had to invalidate pending approvals, but the guard allowed no role to make that transition.

## Options considered

1. **The client returns the approval through an MCP input request.** It fits the 2026-07-28 retry pattern, but the client builds that answer, so an agent could approve itself. The pattern also lets a client retry at once when no input is requested, which would turn a wait of minutes into a busy loop.
2. **The client must send the `approval_id`.** Clear, but a third-party client does not know the field.
3. **The client repeats the same call and the gateway finds the approval by `action_hash`.** Works with any client and any protocol revision.

## Decision

Option 3, with the decision always taken outside the client.

1. A held call returns a final tool result with `isError: true`, `REQUIRE_APPROVAL`, the `approval_id`, and the command to approve it.
2. The human decides through `headgate approve`, or `headgate-api` in Kubernetes. Nothing received from the MCP client counts as a decision.
3. The client repeats the call with the same arguments. The gateway evaluates policy again and, if the result is still `REQUIRE_APPROVAL`, looks up `(tenant_id, incident_id, action_hash)`:

   | Row found | Result |
   |---|---|
   | None, or only consumed, expired, invalidated, or revoked rows | A new `pending` approval |
   | `pending` | The same `approval_id` again |
   | `denied` and not expired | `DENIED`, without creating a new request |
   | `approved` and not expired | Revalidation, atomic consumption, and execution |

4. A Headgate-aware client may send `io.github.headgate-hq/approval-id` in `_meta`. It is a hint: if it does not match the row found by hash, the call fails with `APPROVAL_INVALID`.
5. **Hash over real values.** `action_hash` is computed in memory over the resolved arguments. Any value the scrubber redacts is replaced by `{"hmac": HMAC-SHA-256(k, JCS(value))}` before hashing. `k` is a key only the gateway holds, so the hash binds the real value without exposing it to guessing. Rotating `k` invalidates approvals in flight.
6. **Redacted refs cannot be executed.** The real value of a redacted ref is not stored, so using it as a write argument fails with `INVALID_REF` and subcode `REF_REDACTED`. A redacted literal can be executed, because the client sends it again in the repeated call.
7. **Guards.** The gateway role may only insert `pending` rows without approver fields, and may move `pending` or `approved` to `invalidated`. It can never write approver fields. It also cannot insert audit events with `actor_type = 'human'`.

Sprint 1 includes a minimal executor against the simulator, so the end-to-end path exists from the first slice. Sprint 4 extends it with OIDC, `headgate-api`, and live state from real connectors.

## Security and trust boundary impact

Boundary 5 (approver to API) is unchanged: the approver stays outside the agent's channel. Tests:

- Repeating a held call N times creates one pending approval and no upstream calls.
- Two calls that differ only in a secret value have different hashes.
- The gateway role cannot insert an `approved` row or a `human` audit event.
- A policy change moves pending approvals to `invalidated`.

## Consequences

Any MCP client can complete an approval by repeating the call, but no client is guaranteed to do it. An agent that changes an argument needs a new approval, which is intended. Approvers see redacted values and know that the hash binds the real one.
