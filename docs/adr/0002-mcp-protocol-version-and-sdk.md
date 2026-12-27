# 0002. MCP protocol version, SDK, and mediated surface

- **Status:** Accepted
- **Deciders:** @keylorpineda
- **Related:** [specification §5](../es/especificacion.md#5-contrato-mcp), [threat model](../threat-model.md)

## Context

The specification never named an MCP protocol version. The current revision, [2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28/changelog), is a breaking change: it removes the `initialize` handshake and protocol sessions, carries the protocol version and client capabilities in the `_meta` of every request, requires `resultType` in every result, and replaces server-initiated requests with a pattern where the client retries the original request. Contracts frozen without choosing a version would have to be redone.

MCP servers also expose more than tools. Resources, prompts, and server requests for sampling or elicitation can all carry untrusted text, and the specification did not say what the gateway does with them.

## Options considered

1. Target only 2026-07-28: the simplest contract, but existing clients and servers that speak older revisions would not work with `headgate wrap`.
2. Target 2025-11-25 and migrate later: wider support today, but the contracts would be built on a handshake and sessions that no longer exist.
3. Write the contracts for 2026-07-28 and let the official Go SDK negotiate older revisions at the edges.

## Decision

Option 3.

- `contracts/schemas/v1/` and its fixtures describe revision **2026-07-28**. At least one fixture set covers a 2025-11-25 peer.
- The gateway uses the official [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk), starting at v1.9.1, which supports 2026-07-28 and earlier revisions. Client and upstream versions are negotiated independently.
- Tenant and incident never come from the protocol. With no sessions, the gateway authenticates every request.
- **Only what Headgate can track is forwarded.** In `v1` that is `server/discover`, `tools/list`, and `tools/call`, plus the legacy handshake for older peers. Resources, prompts, completions, subscriptions, and extensions are not advertised, and calls to them are rejected and audited.
- An upstream result that asks for input (`resultType: "input_required"`) is not relayed. The call fails and the event is audited, because the client's answer could change the action without changing its `action_hash`.

Each excluded surface can be enabled later by an ADR that defines how its content gets a source and a trust level.

## Security and trust boundary impact

Boundary 2 (planner to gateway) becomes an explicit allow-list of methods. Tests: a call to `resources/read` and an upstream `input_required` result both fail closed, produce an audit event, and reach neither the upstream server nor the client.

## Consequences

Servers that depend on resources, prompts, or elicitation lose those features behind Headgate until a later ADR covers them. Go 1.26 or newer is required, because `cedar-go` v1.9.5 requires it.
