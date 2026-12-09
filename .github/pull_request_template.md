## What and why

<!-- What does this change do, and why is it needed? Link the issue. -->

## Security checklist

- [ ] No secrets, tokens, or real credentials in code, tests, fixtures, or logs.
- [ ] New input is validated (JSON Schema / typed models) and errors fail closed.
- [ ] Tests cover the deny / fail-closed path, not only the happy path.
- [ ] No new dependency, or it was reviewed (maintenance, license, known CVEs) and pinned.
- [ ] If this moves a trust boundary (policy, approval, provenance, operator, network), the threat model was updated.
- [ ] CI is green with no new high or critical findings.

## How was it tested?
