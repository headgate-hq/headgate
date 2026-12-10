# Contributing to Headgate

Headgate is developed secure-by-default from the first commit. The full process is in [docs/es/desarrollo-seguro.md](docs/es/desarrollo-seguro.md); this is the short version.

## Before your first commit

1. **Enable 2FA** on your GitHub account. The organization will require it for every member before the first teammate is invited.
2. **Sign your commits.** `main` only accepts signed commits. The simplest option is SSH signing:

   ```bash
   git config --global gpg.format ssh
   git config --global user.signingkey ~/.ssh/id_ed25519.pub
   git config --global commit.gpgsign true
   ```

   Then add the same public key on GitHub as a **Signing key** (Settings → SSH and GPG keys → New SSH key → Key type: Signing Key).
3. Never commit secrets. Push protection blocks known secret formats, but it is a last line of defense, not the first.

## Workflow

- Branch from `main` (`feat/…`, `fix/…`, `docs/…`), open a pull request, and fill in the template.
- `main` requires: a pull request, an approving review (including the code owner for the area), passing checks, resolved conversations, linear history, and signed commits.
- Once the code exists, changes to the planned `internal/policy`, `internal/approval`, `internal/provenance`, and `operator/` components need a security-focused review and an update to the threat model when they move a trust boundary.

## Definition of done

- Tests cover the change, including the deny / fail-closed path.
- CI is green; no new high or critical findings.
- Docs and the threat model are updated when behavior or trust boundaries change.
