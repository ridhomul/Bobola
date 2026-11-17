# ADR-0016: Milestone 5 production isolation on the single host

- **Status:** Accepted
- **Date:** 2026-11-17
- **Supersedes:** none
- **Extends:** [0010](0010-migrations.md), [0012](0012-m3-auth-audit-seam.md)

## Context

Milestone 5 adds a production release workflow. The deployment target in
`AGENTS.md` §10 is a single Ubuntu host, and high availability and multi-host
orchestration are explicitly out of scope. At the same time, `AGENTS.md` §10
requires staging and production to keep separate environment variables,
networks, and persistent volumes.

The staging stack already runs on the host as the Compose project `fcos`, with
volumes and networks named after that project. `production.env` was provisioned
with its own secrets and port before this decision was taken.

## Decision

Staging and production run on the same host as two separate Compose projects.

| | Staging | Production |
| --- | --- | --- |
| Compose project | `fcos` | `fcos-prod` |
| Environment file | `/opt/fcos/env/staging.env` | `/opt/fcos/env/production.env` |
| Release tree | `/opt/fcos/releases` | `/opt/fcos/production/releases` |
| Frontend | `127.0.0.1:8091` | `127.0.0.1:8092` |
| Volumes and networks | `fcos_*` | `fcos-prod_*` |

`COMPOSE_PROJECT_NAME` takes precedence over the top-level `name: fcos` in
`compose.yaml`, so naming the project `fcos-prod` gives production its own
volumes and networks without a second Compose file.

Because a forgotten project name would silently attach production to the
staging volumes and databases, `deploy.sh` refuses to run with
`DEPLOY_ENV=production` while the project is still `fcos`.

Production promotion is a distinct forced command, `promote <sha>`, separate
from the staging `deploy <sha>`. The host refuses a SHA that staging never
deployed or that failed its staging smoke checks, and compares every promoted
image digest against the staging deployment record.

The passive OWASP ZAP scan runs against staging only and is never pointed at
production.

## Consequences

- The separation is logical, not a security boundary. Both environments use the
  same `deploy` account, which is in the `docker` group and therefore
  root-equivalent on the host. A compromised staging deploy path can reach the
  production volumes. Real isolation requires a second host.
- Staging and production share one failure domain: a reboot, disk exhaustion,
  or a Docker daemon failure takes both down together.
- Both environments currently use the same Clerk development instance, so a
  role granted for staging is also valid in production. A production Clerk
  instance is required before the platform holds real club data.
- Backups cover both environments and are encrypted with `age` before they are
  written. The private key is held off-host, so the host can create a backup
  but cannot read one.
- Production backups share the host disk with staging until an off-host
  destination is chosen, which remains `[VERIFY]` in
  [backup-restore.md](../operations/backup-restore.md).

## Alternatives considered

- **A second host for production.** This would provide a real failure and
  privilege boundary, but contradicts the single-host target in `AGENTS.md`
  §10 and is not required by the Milestone 5 deliverable.
- **A second Compose file for production.** Rejected: the overlay
  `compose.deploy.yaml` already swaps builds for published images, and the
  project name is enough to separate volumes and networks. A second file would
  duplicate the stack description and drift.
- **Publishing the production frontend on a public port.** Rejected: the
  frontend stays on loopback, matching staging. Public exposure is a separate
  decision handled by the Cloudflare edge plan.
