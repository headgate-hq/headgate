# Security Policy

Headgate is a security project, so we take reports seriously, even at this early stage.

## Supported versions

Headgate is **pre-alpha**. There are no supported releases yet; reports against `main` are welcome.

## Reporting a vulnerability

**Do not open a public issue, pull request or discussion for a suspected vulnerability.**

Report it privately through GitHub's private vulnerability reporting:

- Open a draft advisory: <https://github.com/headgate-hq/headgate/security/advisories/new>
- Or go to **Security → Report a vulnerability** on <https://github.com/headgate-hq/headgate>.

GitHub's guide to the process: <https://docs.github.com/en/code-security/security-advisories/guidance-on-reporting-and-writing-information-about-vulnerabilities/privately-reporting-a-security-vulnerability>.

If you cannot use GitHub, contact the project lead listed in [MAINTAINERS.md](MAINTAINERS.md) through their GitHub profile and ask for a private channel; do not include vulnerability details in that first message.

Please include the affected component and version or commit, steps to reproduce, and the impact you expect.

## What to expect

| Step | Target |
|---|---|
| Acknowledgement | 3 business days |
| Initial assessment | 7 business days |
| Fix for critical / high | 14 / 30 days |
| Fix for medium / low | 60 / 90 days |

## Disclosure process

We follow coordinated vulnerability disclosure:

1. You report the issue privately as described above.
2. We acknowledge the report, confirm the vulnerability and assess its severity (CVSS) within the targets above.
3. We develop and test a fix in a private fork linked to the advisory, and keep you informed of progress.
4. We agree a disclosure date with you, by default no later than 90 days after the report, or earlier once a fix is released.
5. We release the fix, publish a GitHub Security Advisory at <https://github.com/headgate-hq/headgate/security/advisories>, and request a CVE when applicable.

We credit reporters in the advisory unless they prefer to stay anonymous. If a vulnerability is already being exploited publicly, we may disclose sooner to protect users.

## Scope

In scope today: this repository's design documents, threat model, and CI workflows. As each component is released, the scope grows to include it: the gateway, policy engine, approval flow, operator, CLI, and the published container images and Helm charts.
Out of scope: denial of service through resource exhaustion on a local development setup, and issues in third-party dependencies that are already publicly known (please report those upstream).
