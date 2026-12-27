# 0004. Identity, incident, signing, and target state in wrap mode

- **Status:** Accepted
- **Deciders:** @keylorpineda
- **Related:** [specification §3.3](../es/especificacion.md#33-modo-ligero-vs-kubernetes), [ADR 0003](0003-approval-lifecycle.md)

## Context

`headgate wrap` puts any MCP server behind the gateway on one machine. The specification reused the Kubernetes design without saying who fills these roles locally:

- Refs and approvals need an incident row, and nothing created one.
- Only `headgate-api` signs approvals, and wrap mode does not run it.
- Approvals required a Kubernetes `resourceVersion` or a Git SHA, which a generic MCP server does not have.
- Execution required a signed policy bundle, and wrap mode uses a local YAML file.

## Options considered

1. Give wrap mode a separate approval model: simpler locally, but two security-critical paths to build and test.
2. Require `headgate-api` for wrap mode: one path, but it breaks the promise of a single binary.
3. Keep one path and define local equivalents for each missing piece.

## Decision

Option 3.

| Piece | Kubernetes | Wrap |
|---|---|---|
| Tenant | Authenticated identity | `default` |
| Incident | Created by `headgate-api`; its id is a claim in the agent's token | One per process, created at startup with environment `local` |
| Approval signer | `headgate-api` after OIDC | `headgate approve`, with a local Ed25519 key created by `headgate init` and readable only by the user |
| `approver_sub` | OIDC subject | `local:<os user>` |
| `policy_version` | Digest of the signed bundle | SHA-256 of the canonical (JCS) policy file; no signature or `notAfter` |
| `target_state` | `k8s_resource_version` or `git_sha` | The same when a connector can read it; otherwise `none` |

- `none` is explicit. The approval shows that a change in the target cannot be detected. Kubernetes mode rejects it.
- An approval belongs to one incident, so it does not survive a restart of the wrapped process.
- A server's output is untrusted by default. The policy file can list trusted tools under `trustedOutputs`; a tool that is not listed never produces trusted values.

**Not decided here: how `--provenance=match` compares values.** Wrap mode cannot see the user's prompt, so a value that comes only from the user looks like a literal and would need approval. Story `HG-S0-R1-03` measures this with an unmodified client before the matching rules are frozen in a separate ADR.

## Security and trust boundary impact

The guarantee is weaker than in Kubernetes and is documented as such: a process running as the same user can read the local key. Wrap mode protects against injected content, not against an agent with a local shell. Tests: a missing or unreadable key fails closed, and Kubernetes mode rejects `target_state` of type `none`.

## Consequences

Both modes share the same approval states, JWS format, and executor. Contracts must allow `none` from `v1`.
