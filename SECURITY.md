# Security Policy

Headgate is a security project, so we take reports seriously, even at this early stage.

## Supported versions

Headgate is **pre-alpha**. There are no supported releases yet; reports against `main` are welcome.

## Reporting a vulnerability

**Do not open a public issue.** Use GitHub's private vulnerability reporting:
**Security → Report a vulnerability** on this repository.

Please include the affected component, steps to reproduce, and the impact you expect.

## What to expect

| Step | Target |
|---|---|
| Acknowledgement | 3 business days |
| Initial assessment | 7 business days |
| Fix for critical / high | 14 / 30 days |
| Fix for medium / low | 60 / 90 days |

We will coordinate disclosure with you and credit you unless you prefer otherwise.

## Scope

In scope: the gateway, policy engine, approval flow, operator, CLI, and the published container images and Helm charts.
Out of scope: denial of service through resource exhaustion on a local development setup, and issues in third-party dependencies that are already publicly known (please report those upstream).
