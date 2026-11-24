# Milestone 5 Handover — Deployment and DAST

- **Date:** 2026-11-17
- **Owner:** now person B (Hafidz)
- **Status:** merged into `main` (#27 as `0ef092d`, #29 as `776ec00`); the
  production promotion path and encrypted backups were added afterwards
- **Remaining work:** sign-in verification from the deployed origin, a
  production Clerk instance, and an off-host backup destination
- **Plan:** [tasks/milestone-5/plan.md](milestone-5/plan.md)
- **Checklist:** [tasks/milestone-5/todo.md](milestone-5/todo.md)
- **Runbook:** [docs/operations/deployment-runbook.md](../docs/operations/deployment-runbook.md)

This document is the handover state. The work below is done and verified; the
work below that is not done is listed with the reason.

## Where the milestone stands

Milestones 1 to 4 are merged. Milestone 5 was built on `feat/m5-deployment`
and merged into `main` as pull request #29. Both the staging path and the
production promotion path are built and run end to end on the host; the work
that remains is listed below and is small.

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

### Production promotion

`deploy/host-deploy-wrapper.sh` accepts a third verb, `promote <sha>`, which
deploys a release to production. Production is a separate Compose project
(`fcos-prod`) with its own environment file, release tree, volumes, networks
and loopback port 8092. `deploy/deploy.sh` refuses to run a production deploy
while the project is still `fcos`, because that would attach production to the
staging volumes and databases.

A promotion is refused unless staging already deployed that SHA and recorded
`smoke=0`, and every promoted image digest is compared against the staging
deployment record. The passive scan never runs for production and production
has no `scan/` directory.

Verified by a drill on `6566413`: production came up on 8092 with eight healthy
containers, separate `fcos-prod_*` volumes and networks, matching digests, and
a frontend that returned `200` and a `401` for an unauthenticated API call.
The host refused a SHA staging never deployed and a malformed SHA.

### Encrypted backups

`tools/backup.sh` dumps the five databases, the PostgreSQL globals and the
profile-photo volume, encrypts each artifact with `age`, writes checksums and a
row-count manifest, and prunes after 30 days. `tools/restore-verify.sh`
restores into a disposable container and compares the counts.

Verified: a 72 KB encrypted backup of staging, and a restore that reproduced
all five databases with matching row counts while the running stack stayed
untouched and the scratch container was removed.

### The host registry credential is read-only

`/home/deploy/.docker/config.json` holds a token whose only scope is
`read:packages`. Verified through the registry API: the manifest fetch returns
`200` and a push attempt is denied with `403`. This closes the `AGENTS.md` §11
requirement that the deployment host use read-only registry credentials.

### Release tagging and promotion

`v0.5.0` is an annotated tag carrying `Approved-by:`, and a repository ruleset
(`protect release tags`) restricts `creation`, `update`, `deletion` and
`non_fast_forward` on `refs/tags/v*` to the admin role. A contributor with
write access can no longer create a release tag, so the approval gate is
enforced by GitHub rather than by convention.

Build #135 promoted `5f01177` to production through the tag path: the host
refused nothing, the promoted digests matched the staging record, and the
production smoke checks passed.

### The rollback drill

Production was rolled back to `8991085` and then restored to `5f01177`. Both
promotions passed the smoke checks with matching digests, and staging was not
touched. Note that the deploy logic travels with the release, so a rollback to
a SHA older than the `DEPLOY_ENV` change would run that older script.

### The Cloudflare edge

`staging.bobola.tech` is served through Cloudflare with the Compose frontend
still bound to loopback. Verified: the hostname returns `200` through the edge,
`curl -k https://70.153.141.126` times out, `/config.json` is not cached, and
the access log records the real client IP rather than a Cloudflare address.

Three layers had to agree and each fails differently: the Azure NSG (522, no
SYN at the host), UFW (522 with a UFW block logged), and nginx (TLS failure).
The NSG stays open while UFW holds the Cloudflare ranges, because duplicating
the generated range list in Azure would only add a second place to forget.

## What is not done, and why

### Sign-in from the deployed origin is unverified

The two remaining checklist items need a real Clerk session: a signed-in
request returning `200`, and a request from a disallowed origin returning
`401`. The page loads and Clerk renders at the new origin, and the origin is in
both `CLERK_AUTHORIZED_PARTIES` and the dev instance's allowed origins, but
nobody has signed in from `https://staging.bobola.tech` yet.

### The production Clerk instance

Both environments use the same Clerk development instance, so a role granted
for staging is also a production role. A separate production instance is
required before the platform holds real club data.

### Off-host backups

Encryption is in place, but the off-host destination is `[VERIFY]`. Backups
stay on the host disk until one is chosen, and they share the 29 GB root disk
with both stacks.

## The open decisions

These are recorded rather than guessed, per `AGENTS.md` §16.

1. **How the frontend is exposed.** Decided and implemented: Cloudflare serves
   `staging.bobola.tech`, nginx on the host forwards to the loopback frontend,
   port 80 stays closed, and UFW allows 443 only from Cloudflare's ranges. The
   8091 tunnel still works for a direct check against the origin. Production
   has no public hostname yet and is reached on 8092 through a tunnel.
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
  ssh -i ~/.config/fcos/deploy/travis_deploy deploy@70.153.141.126 "deploy <sha>"

# Fetch the scan reports
ssh -i ~/.config/fcos/deploy/travis_deploy deploy@70.153.141.126 "reports <sha>" > reports.tar.gz

# Watch the staging stack (resolves its own environment)
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126 \
  'sudo -u deploy /opt/fcos/releases/<sha>/deploy/smoke.sh'

# Roll back
git archive --format=tar <previous-sha> |
  ssh -i ~/.config/fcos/deploy/travis_deploy deploy@70.153.141.126 "deploy <previous-sha>"
```

## The rule that matters most

Never rebuild an image on the host. The release process requires promoting the
same digest that passed staging, and the signature check exists to prove it.

## What comes next

Milestone 6 — observability and runtime security — is handed over in
[tasks/milestone-6/handoff.md](milestone-6/handoff.md). It records the two M5
items left open (sign-in from the deployed origin, and off-host backups) along
with the constraints that will shape the monitoring work.
