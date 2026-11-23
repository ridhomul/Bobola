# Milestone 6 Handover — Observability and Runtime Security

- **Date:** 2026-11-23
- **Owner:** person B (Hafidz)
- **Status:** complete and verified on deployment host (`70.153.141.126`)
- **Plan:** [tasks/milestone-6/plan.md](plan.md)
- **Checklist:** [tasks/milestone-6/todo.md](todo.md)
- **Predecessor:** [tasks/milestone-5-handoff.md](../milestone-5-handoff.md)

This document is the handover state. It records what you inherit, what has
already been decided, and what is deliberately left open. Read the plan and the
checklist next, in that order.

## What you inherit

Milestones 1 to 5 are merged. Milestone 5 delivered the deployment platform,
and its handover remains accurate apart from the items listed below.

| Area | State |
| --- | --- |
| Platform | Five Go services, Kong, PostgreSQL, Angular frontend, all healthy |
| Staging | `main` deploys to the host on every push; running at `2272cdf` |
| Production | Promoted only from an annotated `v*` tag; running at `5f01177` (`v0.5.0`) |
| Edge | `staging.bobola.tech` served through Cloudflare; frontend stays on loopback |
| Backups | Encrypted with `age`; restore verified; on-host only |
| CI/CD | Travis with Gitleaks, Semgrep, Trivy, Syft, Cosign, staging deploy, production promote |

**Note the two SHAs differ.** Branding landed on `main` after `v0.5.0` was cut,
so staging runs newer code than production. That is normal between releases,
but do not assume the two environments are identical when comparing telemetry.

## Decisions already made that bind you

These are settled. Reopen one only with a new ADR.

1. **New Relic is the only observability stack.** `AGENTS.md` §4 and §12 name
   it for metrics, dashboards, log aggregation, and telemetry processing, and
   explicitly say not to add a parallel Prometheus/Grafana/Loki/OpenTelemetry
   stack. Do not introduce a second vendor because it is locally easier.
2. **Falco is in scope.** The PRD's Milestone 6 bullets list only New Relic and
   alerting, but the milestone title includes runtime security, §6.4 specifies
   Falco, and §7.2 assigns it runtime security events. Treating M6 as New Relic
   alone leaves the deliverable incomplete.
3. **Staging and production share one host.** Separate Compose projects
   (`fcos`, `fcos-prod`), separate volumes and networks. See ADR-0016. Tag
   telemetry by environment; do not attempt to separate by account.
4. **Numeric targets stay `[VERIFY]`.** `AGENTS.md` §13 forbids inventing
   availability, latency, or coverage numbers. Alert thresholds without a
   measured basis must be marked as provisional, not presented as targets.
5. **The backend network is `internal`.** Services reach the internet only
   through the separate non-internal `egress` network. Any agent that needs
   outbound access must join a network that can actually route, and should not
   join the internal one to get it.

## What already exists that you should build on

Do not rebuild these:

- **Structured logs.** Every Go service uses `log/slog` with a request logger.
- **Request correlation.** `X-Request-ID` is accepted or generated, propagated,
  and recorded per request. nginx and Kong already pass it through.
- **Health endpoints.** `/healthz` and `/readyz` exist on every service, and
  readiness already checks the database. Availability and database connectivity
  are therefore derivable without new code.
- **Audit trail.** `audit_events` carries `outcome` as `success`, `denied`, or
  `failure`, which is exactly the source for authentication and authorization
  failure monitoring. Query it; do not add a second audit path.
- **Scan and deploy evidence.** ZAP reports per staging deploy, and Trivy,
  Syft, Gitleaks, and Semgrep results in CI. The security dashboard should read
  these rather than replicate the scanning.
- **Deploy records.** `last-deployment.txt` per environment with the SHA,
  digests, and smoke result, which is the source for deployment failure
  monitoring.

## Measured constraints on the host

Measure again before relying on these; they were taken on 2026-11-23.

| Resource | Value |
| --- | --- |
| CPU | 2 vCPU |
| RAM | 7.7 GiB total, ~6.1 GiB available |
| Disk | 29 GB total, 19 GB free |
| Containers running | 16 (8 staging, 8 production) |
| Container logs on disk | 170 MB, `json-file` with `max-size=50m max-file=3` |
| BTF | Present at `/sys/kernel/btf/vmlinux` |
| UFW | 443 only from Cloudflare ranges; 80 denied; 22 open |

Two consequences:

- **Falco's modern eBPF driver will work** without installing kernel headers,
  because BTF is present. Prefer it; a compiled kernel module would break on a
  kernel update.
- **Headroom is limited.** Adding an agent and Falco to a host already running
  16 containers on 2 vCPU is the main risk in this milestone. Measure the
  overhead and record it in `host-sizing.md`.

## What is deliberately not done

These are known gaps. Do not assume they work.

### Off-host backups

Backups are encrypted and restore-verified, but they live on the same 29 GB
host disk. The RPO of 24 hours and RTO of 4 hours in
[backup-restore.md](../../docs/operations/backup-restore.md) are not genuinely
met until an off-host destination exists. Choosing one is an owner decision and
does not block M6.

### Sign-in from the deployed origin

Two Milestone 5 checklist items remain open: a signed-in request from
`https://staging.bobola.tech` returning `200`, and a request from a disallowed
origin returning `401`. The page loads and Clerk renders, and the origin is in
both `CLERK_AUTHORIZED_PARTIES` and the instance's allowed origins, but nobody
has signed in from that hostname yet. It needs a real Clerk session.

This matters for you directly: the security dashboard monitors authentication
failures, so you will want working sign-in to generate both the successes and
the failures you are monitoring.

### A production Clerk instance

Both environments share one Clerk development instance, so a role granted for
staging is also a production role. A separate production instance is required
before the platform holds real club data. This is a release blocker for real
data, not for M6.

### Production has no public hostname

Only staging is exposed through Cloudflare. Production is reached on
`127.0.0.1:8092` through an SSH tunnel. Exposing production is a separate
decision with its own hostname and certificate.

## Blocking issue: the Travis plan expired

Discovered on 2026-11-23 and confirmed from the Travis account page.

**Cause:** the Travis CI subscription has lapsed. The account page shows
"GitHub Student Developer Pack 1 Concurrent plan — **EXPIRED on November 19,
2026**". Travis does not create builds without an active plan, so this is a
missing trigger, not a failing stage.

The timeline fits exactly:

| Date | Event |
| --- | --- |
| 2026-11-17 03:03 | Build #136 ran, the last one before expiry |
| 2026-11-19 | Plan expired |
| 2026-11-23 | `3d7c7b1` and tag `v0.5.1` produced no build |

Do not chase a webhook or GitHub App problem. The repository has no repo-level
webhooks because Travis integrates through the GitHub App, and that is normal.
`api.travis-ci.com` responds `200`; the service is fine. **The plan is the
cause.**

Implications until it is restored:

- Nothing verifies a push. Gitleaks, Semgrep, Trivy, Syft, Cosign, and all
  tests are not running.
- Pushes to `main` no longer deploy staging automatically. Staging is frozen at
  `2272cdf`.
- Tags no longer promote to production. `v0.5.1` exists on the remote and is
  valid, but nothing has promoted it, so production remains on `5f01177`.
- Branch protection still requires the `Travis CI - Pull Request` status, so
  **pull requests cannot merge** until builds run again.

Restoring it is an owner action, and there are only three honest options:

1. **Re-apply for the GitHub Student Developer Pack**, which is what provided
   the plan. If student status still applies, this is the cheapest route.
2. **Subscribe to a paid Travis plan**, sized to the build volume. Builds take
   about 19 minutes each at 1 concurrent job.
3. **Change the CI platform.** This contradicts `AGENTS.md` §4 and §11, which
   name Travis CI, and the milestone briefs forbid introducing GitHub Actions.
   It is therefore an architecture decision requiring an ADR, not a quiet
   substitution.

Do not work around it by deploying from a workstation. That skips every
security gate the pipeline exists to enforce, which is precisely what
`AGENTS.md` §11 forbids.

Verify a push produces a build before starting M6, because the monitoring
changes need the pipeline to validate them.

## Things that will bite you

These cost time in earlier milestones. They are not hypothetical.

- **Three firewall layers, and each fails differently.** Azure NSG (Cloudflare
  returns 522 and no SYN reaches the host), UFW (522 with a UFW block logged),
  and nginx (TLS failure). The full table is in the deployment runbook. If a
  monitoring endpoint is unreachable, check all three before assuming the code
  is wrong.
- **Semgrep gates the pipeline and reads comments.** A rule matched a variable
  name inside an nginx comment and failed a build. If your monitoring config
  trips a rule, fix the code rather than adding a suppression: `CONSTRAINTS.md`
  forbids new `nosemgrep`, `//nolint`, and similar without an approved
  exception.
- **`docker compose` needs `--env-file` on the host.** Without it, interpolation
  fails with a wall of missing-variable errors. `smoke.sh` resolves its own
  environment; scripts you add should too.
- **The deploy logic travels with the release.** A rollback to an older SHA
  runs that SHA's scripts, not today's.
- **The `deploy` account is root-equivalent** through the `docker` group. It
  cannot read `/opt/fcos/env` directly, but it can reach any container. Do not
  widen this to solve a monitoring permission problem; use a narrower grant.
- **Travis log retrieval is flaky.** It returned HTTP 500 repeatedly on some
  jobs. If a log will not load, check the job status rather than concluding the
  job failed.

## Useful commands

```bash
# SSH to the host
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126

# Staging stack health
sudo -u deploy /opt/fcos/releases/<sha>/deploy/smoke.sh

# Production stack health (the env vars matter: without them smoke.sh
# falls back to the staging environment file)
sudo -u deploy bash -c 'cd /opt/fcos/production/releases/<sha>/deploy &&
  DEPLOY_ENV=production COMPOSE_PROJECT=fcos-prod \
  COMPOSE_ENV_FILE=/opt/fcos/env/production.env ./smoke.sh'

# Containers by project
docker ps --format '{{.Names}}\t{{.Status}}' | grep '^fcos-'

# Follow a request across services by its ID
docker logs fcos-player-1 2>&1 | grep '<request-id>'

# Which SHA is live
sudo grep -E '^(sha|environment|smoke)=' \
  /opt/fcos/releases/<sha>/deploy/last-deployment.txt

# Audit denials in the last hour
docker exec -i fcos-postgres-1 psql -U fcos_admin -d fcos_medical \
  -c "select occurred_at, action, outcome from audit_events \
      where outcome = 'denied' and occurred_at > now() - interval '1 hour'"
```

## What not to do

- Do not add a second observability stack, agent, or exporter vendor.
- Do not ship medical notes, salary, renewal terms, tokens, or request bodies
  to New Relic. Exclude at collection; do not rely on filtering afterwards.
- Do not invent alert thresholds. Keep them `[VERIFY]` until measured.
- Do not grant Falco more privilege than its driver demonstrably needs, and
  document what you grant.
- Do not relax a security gate to make monitoring pass. Fix the finding.
- Do not treat a running Falco container as working detection. Prove it fires.

## First three jobs

1. **Read** the plan, then the checklist, then `AGENTS.md` §12 and the PRD's
   §6.4 and §7.
2. **Get an account decision.** New Relic's free tier has ingest and retention
   limits, and this platform produces meaningful log volume from two
   environments. Confirm the plan before building a pipeline around it.
3. **Prove the cheapest signal first.** Confirm host metrics arrive before
   building dashboards or Falco. That validates credentials, egress, and the
   agent in one step, and everything else depends on it.
