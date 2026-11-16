# Milestone 5 Handover — Deployment and DAST

- **Date:** 2026-11-17
- **Owner:** now person B (Hafidz)
- **Status:** merged into `main` (#27 as `0ef092d`, #29 as `776ec00`)
- **Remaining work:** production release path, backups, read-only host token
- **Plan:** [tasks/milestone-5/plan.md](milestone-5/plan.md)
- **Checklist:** [tasks/milestone-5/todo.md](milestone-5/todo.md)
- **Runbook:** [docs/operations/deployment-runbook.md](../docs/operations/deployment-runbook.md)

This document is the handover state. The work below is done and verified; the
work below that is not done is listed with the reason.

## Where the milestone stands

Milestones 1 to 4 are merged. Milestone 5 was built on `feat/m5-deployment`
and merged into `main` as pull request #29. The staging path is built and runs
end to end; the work that remains is listed below.

The plan follows the PRD Milestone 5 scope: Ubuntu deployment setup, Docker
Compose deployment, staging environment, pull-based deployment, Cosign
verification, OWASP ZAP integration, and the production release workflow.

## The host is already ready

The deployment host was provisioned and hardened before this milestone started.
It is not a task to complete.

| Item | Value |
| --- | --- |
| Address | `70.153.141.126` |
| Name | `bobola` |
| OS | Ubuntu 24.04.5 LTS |
| CPU / RAM / disk | 2 vCPU / 7.7 GiB / 29 GB (26 GB free) |
| Docker | Engine 29.9.3, Compose v5.7.0 |
| SSH | Key-only, `PermitRootLogin no`, `PasswordAuthentication no`, `AllowUsers bobola deploy` |
| Firewall | UFW active, default deny incoming, only 22/tcp open |
| Admin key | `~/Downloads/bobola-dev.pem`, fingerprint `SHA256:e+rCTppx8qE3GCrpo09zUmOXVM6qTZb0PYCEdGp4xn8` |

Full details are in
[docs/operations/host-baseline.md](../docs/operations/host-baseline.md). That
file is not committed yet: it is one of the uncommitted `docs/operations/`
changes the owner was working on.

The host currently runs the `fcos` Compose project with the six published,
signed images for the current `main` SHA, every container healthy, and the
smoke checks passing.

## What is done and verified

### Pull-based deployment

`deploy/compose.deploy.yaml` replaces each `build:` block with the published
image and removes the build block entirely, so Compose pulls and cannot
compile. The base `deploy/compose.yaml` still builds locally, so one file
serves both the workstation and the host.

The five migrate jobs use the same image as their service. The published image
carries both `server` and `migrate`, so one image serves both.

### Signature verification

`tools/ci/verify-images.sh` resolves every published image to its digest and
checks the Cosign signature against the committed `deploy/cosign.pub`. It fails
closed on a missing tag, an unresolvable image, or a signature that does not
match.

Verified: the six images for `e58c0a5` verify; a genuinely different public
key fails; an unknown SHA fails.

### Release deploy

`deploy/deploy.sh` verifies, pulls, starts the stack, waits for every
container to become healthy, runs the smoke checks, and writes
`last-deployment.txt` with the SHA, the image digests, and the smoke result.

Verified: a local rehearsal and a host deployment both pulled the six
published images, brought the stack up healthy, and passed every smoke check.
The recorded digests match the published manifests.

### Host access

- A `deploy` account exists with Docker access and no sudo.
- The CI key in `/home/deploy/.ssh/authorized_keys` is limited to two forced
  commands, `deploy <sha>` and `reports <sha>`. Port forwarding, agent
  forwarding, and PTY allocation are all refused.
- The application secrets live in `/opt/fcos/env/staging.env`, mode 600,
  outside the release directory, with their own generated values.
- The host holds its own GHCR credential, so CI carries no registry secret. It
  is not read-only yet; see the outstanding item below.

Verified: the forced command rejects `id` and `rm -rf /`.

### CI stage

`tools/ci/deploy-stage.sh` streams the release to the host as a `git archive`
tar over SSH. The host receives exactly the committed tree and needs no
repository credentials. The Travis `deploy` stage runs after the `images`
stage, only on a push to `main`.

Travis variables, all secure:

| Name | Purpose |
| --- | --- |
| `DEPLOY_SSH_KEY_B64` | Base64 of the deploy private key |
| `DEPLOY_HOST` | `70.153.141.126` |
| `DEPLOY_USER` | `deploy` |
| `DEPLOY_KNOWN_HOSTS` | Pinned host keys, comma separated |

### Passive scan and report retrieval

The scan runs on the host against the frontend on the Compose edge network, so
no port is published and the scan cannot reach production. It refuses a target
whose name contains `production`, and it fails on a high-risk finding.

The reports travel over their own SSH connection as a binary archive, not
through the build log. A failure to retrieve them is a warning, not a failed
build, because a reporting problem is not a deployment problem.

`deploy/host-deploy-wrapper.sh` is the installed forced command, version
controlled in the repository so the host copy and the repository copy can be
compared.

## What is not done, and why

### The production release path does not exist

The release process document already defines it: a release tag, a recorded
owner approval, promotion of the staging-tested digest, post-deployment
checks, and a rollback to the previous SHA. Only the staging path is built.

`tasks/milestone-5/todo.md` lists the tasks: M5-4 covers the CI wiring, M5-6
the scan, M5-7 the production workflow, and M5-8 backup and restore.

### The host registry credential is not read-only

`AGENTS.md` §11 requires the deployment host to hold read-only GHCR
credentials. The host currently holds a different token from the publishing
token, but it is still a write-capable classic PAT with `write:packages`.

Replace it with a token that has only `read:packages`. Creating it needs a
GitHub device-flow confirmation in a browser, so it is the owner's action. The
host credential file is `/home/deploy/.docker/config.json`, and the token is
installed with `docker login` rather than written by hand, because a
hand-written file must be valid JSON for the Docker client to read it.

### Backups are not configured

`docs/operations/backup-restore.md` describes the procedure, but it has not
been run on the host. The 29 GB root disk is tight for images, PostgreSQL
data, and retained backups. Measure before enabling.

## The open decisions

These are recorded rather than guessed, per `AGENTS.md` §16.

1. **How the frontend is exposed beyond the tunnel.** The Compose file binds
   it to `127.0.0.1` and the firewall has 80 and 443 closed. A browser reaches
   staging today through the 8091 SSH tunnel described in the brief. Serving it
   publicly is a post-M5 decision (Cloudflare, `staging.bobola.tech`). The
   origin that results must be reflected in `CLERK_AUTHORIZED_PARTIES`, or
   every request fails with `authorized party is not allowed`.
2. **The Azure NSG.** Port 22 is allowed from anywhere. Restricting it to a
   stable administrator source is an open item.
3. **The deploy account.** The plan proposes the dedicated `deploy` account
   over `bobola`, and the account is in place. The docker group is
   root-equivalent, so this limits scope rather than removing privilege.
4. **Backup destination.** Off-host storage is `[VERIFY]`.
5. **Numeric targets.** CPU, memory, availability, and latency stay
   `[VERIFY]` until load testing, per `AGENTS.md` §13.

## The merged pull requests

| Pull request | Merge | What it holds |
| --- | --- | --- |
| #27 | `0ef092d` | The frontend redesign and the 8091 origin fix |
| #29 | `776ec00` | This milestone |

The 8091 origin fix was cherry-picked onto `feat/m5-deployment` as `021af7d`
before the merge. Both pull requests were green on their last build and were
merged with the documented administrator bypass, because person B's review was
unavailable at the time. Review them properly now rather than assuming they
are correct.

## Useful commands

```bash
# Verify a release by hand
IMAGE_TAG=<sha> tools/ci/verify-images.sh

# Deploy by hand (the deploy key, not the admin key)
git archive --format=tar <sha> |
  ssh -i ~/.cache/fcos-ci/travis_deploy deploy@70.153.141.126 "deploy <sha>"

# Fetch the scan reports
ssh -i ~/.cache/fcos-ci/travis_deploy deploy@70.153.141.126 "reports <sha>" > reports.tar.gz

# Watch the staging stack (resolves its own environment)
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126 \
  'sudo -u deploy /opt/fcos/releases/<sha>/deploy/smoke.sh'

# Roll back
git archive --format=tar <previous-sha> |
  ssh -i ~/.cache/fcos-ci/travis_deploy deploy@70.153.141.126 "deploy <previous-sha>"
```

## The rule that matters most

Never rebuild an image on the host. The release process requires promoting the
same digest that passed staging, and the signature check exists to prove it.
