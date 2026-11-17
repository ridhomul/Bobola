# Implementation Plan: Milestone 5 — Deployment and DAST

## Overview

Turn the signed images that Milestone 4 publishes into a running deployment.
This milestone delivers a staging environment on the prepared Ubuntu host, a
pull-based deployment that verifies Cosign signatures before it pulls, a
passive OWASP ZAP baseline, and a production release workflow that promotes the
same artifact that passed staging.

The deliverable is an automated staging-to-production deployment.

**Product source:** PRD Milestone 5, `AGENTS.md` §10, §11, and
[docs/operations/release-process.md](../../docs/operations/release-process.md).

## Scope

### In scope

- A pull-based Compose deployment of the six published images.
- Host-side Cosign verification of every image before it is pulled.
- The staging environment on the Azure host.
- Deploy access control: a dedicated account, key, and credential.
- A passive OWASP ZAP baseline against staging.
- The production release workflow: release tag, approval, promotion, rollback.
- Backup and restore verification on the host.

### Out of scope

- New Relic, Falco, and runtime security: Milestone 6.
- MFA policy, which is a separate backend change.
- Numeric performance and availability targets: `[VERIFY]` until load testing.
- Load testing and capacity planning.
- A CDN or edge tier. `AGENTS.md` §4 lists Cloudflare in the target stack, but
  the PRD Milestone 5 scope does not include it, so it is not introduced here.
- Kubernetes, which `AGENTS.md` §10 excludes explicitly.
- Rebuilding images on the host. The release process forbids it.

## Current state

| Item | State |
| --- | --- |
| Host | Azure VM `bobola`, Ubuntu 24.04.5 LTS, 2 vCPU / 7.7 GiB / 29 GB |
| Host access | Key-only SSH, `PermitRootLogin no`, `AllowUsers bobola`, passwordless sudo |
| Host firewall | UFW active, default deny incoming; only 22/tcp open |
| Docker on host | Engine 29.9.3, Compose v5.7.0, `bobola` in the `docker` group |
| Host contents | No containers, no Compose project, 26 GB free |
| Images | Six published and signed at `ghcr.io/ridhomul/bobola/<name>:<sha>` |
| Compose file | `deploy/compose.yaml`, 24 services, `edge` / `backend` / `egress` networks |
| Local checks | `deploy/smoke.sh` verifies the stack is healthy |

Host details are recorded in
[docs/operations/host-baseline.md](../../docs/operations/host-baseline.md).

## Design decisions

1. **Pull-based, never rebuilt.** Every service that the pipeline builds gains
   an `image:` reference alongside its `build:` block. Compose pulls the image
   when `image:` is set and no `--build` flag is passed, and still builds
   locally for development. The tag comes from `IMAGE_TAG`, so one Compose file
   serves both the workstation and the host.

2. **Verify the signature before pulling.** A script resolves the digest of
   every image for the target SHA and runs `cosign verify` against
   `deploy/cosign.pub`. The deploy aborts if any image fails to verify. The
   signed image is what gets pulled; the tag is never trusted on its own.

3. **The deploy account is separate from the administrator.** The `deploy`
   account is a member of the `docker` group with no sudo. Membership in the
   `docker` group is root-equivalent, so this is a documented limit rather
   than a solved problem. It is still better than the administrator account,
   because it cannot edit the host configuration or read the application
   secrets by default.

4. **Application secrets never travel through CI.** The staging environment
   file is provisioned on the host by the project owner and is never committed,
   never printed, and never sent over the wire by a build. CI carries only the
   deploy key and a read-only GHCR credential.

5. **One deploy script runs on the host.** It verifies the signatures, pulls
   the images, starts the stack, waits for every container to become healthy,
   and runs the existing smoke checks. It reports one verdict.

6. **The staging and production environments are separate.** Separate
   directories, separate environment files, separate networks, and separate
   volumes. `AGENTS.md` §10 requires this. A staging deploy must never touch
   production data.

7. **ZAP stays passive and only against staging.** The baseline scan is
   retained as an artifact. `AGENTS.md` §11 forbids active scanning against
   production or any target outside the authorized scope.

8. **The same artifact is promoted.** A release tag deploys the digest that
   staging validated. Nothing is rebuilt for production.

## Tasks

### M5-1 — Make the Compose stack pull-based

- [ ] Add `image:` to every service with a `build:` block: the five services,
      their five migrate jobs, and the frontend.
- [ ] Resolve the repository and tag from `IMAGE_REPOSITORY` and `IMAGE_TAG`,
      with local development defaults.
- [ ] Confirm `docker compose build` still works locally and
      `docker compose pull` resolves the published images.
- [ ] Confirm `docker compose config` is valid with and without the variables.

### M5-2 — Host-side Cosign verification

- [ ] Add a script that takes a SHA and verifies all six images against
      `deploy/cosign.pub`, using the pinned Cosign container.
- [ ] Resolve each image to its digest and verify that digest.
- [ ] Fail closed on any verification error, missing image, or empty tag.
- [ ] Print nothing that reveals a credential.

### M5-3 — Deploy script and host layout

- [ ] Add a deploy script that verifies, pulls, starts, waits for health, and
      smoke-tests the stack.
- [ ] Define the host directory layout: a release directory per SHA and a
      stable environment file that never changes per release.
- [ ] Keep the environment file outside the release directory so a rollback
      does not need it replaced.
- [ ] Record the deploy verdict: SHA, digests, and the smoke result.

### M5-4 — Deploy access and CI wiring

- [ ] Create the `deploy` account on the host and add it to `AllowUsers`.
- [x] Add the CI public key. No `from=` clause: Travis egress addresses are not
      stable, recorded as an accepted exception in the runbook.
- [ ] Give CI a read-only GHCR credential.
- [ ] Add the Travis deploy stage: push to `main` deploys staging; a release
      tag deploys production after approval.
- [ ] Store the deploy key only as a Travis secure variable.

### M5-5 — Staging environment

- [ ] Provision the staging environment file on the host.
- [ ] Set `CLERK_AUTHORIZED_PARTIES` to the origin the browser actually uses.
      The origin must match the claim the backend validates, or every request
      fails with `authorized party is not allowed`.
- [ ] Decide how the frontend is exposed to the network and record the
      decision.
- [ ] Run the first staging deploy and confirm the smoke checks pass.

### M5-6 — OWASP ZAP baseline

- [ ] Add a passive baseline scan against the staging URL.
- [ ] Retain the report as a build artifact.
- [ ] Fail the release on an unresolved critical or high finding.
- [ ] Keep the scan out of any path that can reach production.

### M5-7 — Production release workflow

- [ ] Implement the release tag path: promote the staging-tested digest.
- [ ] Record the owner approval in the GitHub release.
- [ ] Run the post-deployment health checks and the smoke checks.
- [ ] Verify the documented rollback path by redeploying the previous SHA.

### M5-8 — Backup and restore

- [ ] Verify the backup procedure in
      [docs/operations/backup-restore.md](../../docs/operations/backup-restore.md)
      on the host.
- [ ] Confirm a restore into a scratch database leaves the running stack
      untouched.
- [ ] Record the measured backup size against the 29 GB root disk.

## Risks and mitigations

| Risk | Impact | Mitigation |
| --- | --- | --- |
| The 29 GB root disk fills with images, data, and backups | Outage | Measure image and data growth before enabling backups; prune by digest, never by tag |
| The staging host is smaller than the development baseline | Memory pressure | Measure the stack on the host; the allocation stays `[VERIFY]` until then |
| Docker group membership is root-equivalent | Host compromise | Use a dedicated account; accept and document the limit |
| The frontend origin and `CLERK_AUTHORIZED_PARTIES` disagree | Every request fails with 401 | Set the origin from the deployed URL and verify it in the smoke check |
| A deploy runs a stale tag | Wrong code in staging | Verify the digest and record it; never deploy a mutable tag |
| ZAP reaches production | Out of scope scanning | Restrict the target to staging; keep the scan passive |
| Secrets leak into a build log | Credential exposure | Secrets never enter CI; the environment file stays on the host |
| The staging environment becomes a second source of truth | Divergence | Staging and production hold separate environments, networks, and volumes |

## Open decisions

These are recorded rather than guessed, per `AGENTS.md` §16.

- **How the frontend is exposed.** Decided. The Compose file keeps binding the
  frontend to `127.0.0.1`, staging on 8091 and production on 8092, and the
  host firewall keeps 80 and 443 closed. A browser reaches an environment
  through an SSH tunnel; the local port must match the environment's
  `CLERK_AUTHORIZED_PARTIES`. Public exposure is deferred to the post-M5
  Cloudflare edge work (`staging.bobola.tech`, origin locked to Cloudflare
  ranges), which is not part of Milestone 5. The resulting origin must be added
  to `CLERK_AUTHORIZED_PARTIES` before it is used.
- **The Azure NSG.** Port 22 is currently allowed from anywhere. Restricting it
  to a stable administrator source is an open item in the host baseline.
- **The CI deploy account.** The baseline asks whether CI deploys as `bobola`
  or as a dedicated account. This plan proposes the dedicated account.
- **Staging and production on one host.** Decided. Separate Compose projects on
  the single host, with separate environment files, release trees, volumes,
  networks and loopback ports. The shared failure domain and the shared
  root-equivalent `deploy` account are recorded as limitations in
  [ADR-0016](../../docs/adr/0016-m5-production-isolation.md).
- **Backup encryption.** Decided: `age`, with the private key held off-host so
  the deployment host can create a backup but cannot read one.
- **Backup destination.** Off-host storage is `[VERIFY]`.
- **Numeric targets.** CPU, memory, availability, and latency remain
  `[VERIFY]` until load testing, per `AGENTS.md` §13.

## Completion criteria

- [ ] `deploy/compose.yaml` builds locally and pulls the published images on
      the host, using one file.
- [ ] Every image for a release SHA verifies against `deploy/cosign.pub`
      before it is pulled.
- [ ] A push to `main` deploys staging automatically and the smoke checks
      pass on the host.
- [ ] A passive ZAP baseline runs against staging and its report is retained.
- [ ] A release tag promotes the staging-tested digest to production after a
      recorded approval.
- [ ] The rollback path is verified by redeploying the previous SHA.
- [ ] The backup and restore procedure is verified on the host.
- [ ] No credential appears in a build log, a repository, or an image layer.
- [ ] The staging and production environments remain separate.
