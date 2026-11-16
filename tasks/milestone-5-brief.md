# M5 brief for person B (Hafidz)

You are picking up **Milestone 5 — Deployment and DAST**. This is what you
need to know to start on day one.

## Read these first, in this order

1. `tasks/milestone-5-handoff.md` — the current state: what is done, what is
   not, and why.
2. `tasks/milestone-5/plan.md` — the scope, the design decisions, the tasks,
   the risks, and the open decisions.
3. `tasks/milestone-5/todo.md` — the checklist. The checked boxes are done and
   verified; the unchecked ones are yours.
4. `docs/operations/deployment-runbook.md` — how a release reaches the host and
   how to roll back.
5. `AGENTS.md` — the operating contract. §10 (deployment), §11 (CI/CD), and
   §13 (testing) are the parts that bind this milestone.

Do not read the whole repository. Those five files carry the decisions.

## The two pull requests you inherit

| PR | Branch | What it holds |
| --- | --- | --- |
| #27 | `feat/frontend-redesign` | The frontend redesign and the 8091 origin fix |
| #29 | `feat/m5-deployment` | This milestone |

**Merge #27 first.** #29 is based on it. Both were merged with the documented
administrator bypass because person B's review was unavailable at the time.
When you pick them up, review them properly rather than assuming they are
correct.

## The host is ready

It was provisioned and hardened before this milestone started. Do not rebuild
it.

| Item | Value |
| --- | --- |
| Address | `70.153.141.126` |
| Name | `bobola` |
| OS | Ubuntu 24.04.5 LTS |
| CPU / RAM / disk | 2 vCPU / 7.7 GiB / 29 GB, 26 GB free |
| Docker | Engine 29.9.3, Compose v5.7.0 |
| SSH | Key-only. `PermitRootLogin no`, `AllowUsers bobola deploy` |
| Firewall | UFW active, default deny incoming, only 22/tcp open |
| Admin key | `~/Downloads/bobola-dev.pem` |
| Deploy key | `~/.cache/fcos-ci/travis_deploy`, held only as a Travis secure variable |

The host already runs the `fcos` Compose project with the six published
images for `e58c0a5`. Every container is healthy and the smoke checks pass.

```bash
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126
```

## What is already built

Do not rebuild these. They are implemented and verified by hand:

- **Pull-based deployment.** `deploy/compose.deploy.yaml` swaps each `build:`
  for the published image and removes the build block, so the host pulls and
  cannot compile. The base file still builds locally.
- **Signature verification.** `tools/ci/verify-images.sh` resolves each image
  to its digest and checks the Cosign signature against `deploy/cosign.pub`.
  It fails closed.
- **Release deploy.** `deploy/deploy.sh` verifies, pulls, starts the stack,
  waits for health, runs the smoke checks, and records the digests.
- **Restricted host key.** The CI key runs one forced command, `deploy <sha>`.
  Anything else is rejected.
- **CI deploy stage.** `tools/ci/deploy-stage.sh` streams the release as a
  `git archive` tar. The host needs no repository credentials.
- **Passive scan.** `tools/ci/zap-baseline.sh` runs the ZAP passive baseline
  on the host against the frontend on the Compose edge network.

## Your first three jobs

### 1. Merge #27, then #29

Watch the `main` build. This is the first time the deploy stage runs from a
`main` build, and the first time the images for the merged SHA exist.

Confirm:

- the images job publishes all six images,
- the deploy stage passes,
- the staging stack on the host runs the new SHA:

```bash
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126 \
  'docker ps --format "{{.Names}}\t{{.Image}}"'
```

Every application container must show `ghcr.io/ridhomul/bobola/<name>:<sha>`.

### 2. Fix the ZAP report on the host

The scan runs and finds no high-risk finding, but it cannot write its reports
on the host. The image runs as uid 1000 and the deploy account is 1001.

Two things to check:

- whether the ZAP image's entrypoint does work that assumes its own uid,
- whether running the container as the calling user, or making the scan
  directory writable by uid 1000, is the right answer.

`tools/ci/zap-baseline.sh` already runs the container as the calling user,
which works on the development machine. Verify it on the host.

Then verify the report comes back over the SSH channel. The CI key runs one
forced command, so the reports travel back in the same session.

### 3. Build the production release path

`docs/operations/release-process.md` already defines it. Implement it:

- a release tag triggers the production deploy,
- the owner approval is recorded in the GitHub release,
- the staging-tested digest is promoted, never a rebuild,
- the post-deployment health checks and the smoke checks run,
- the rollback path is verified by redeploying the previous SHA.

Staging and production must stay separate: separate directories, separate
environment files, separate networks, separate volumes. `AGENTS.md` §10
requires this.

## Then, in order

- **Backups.** Run the procedure in `docs/operations/backup-restore.md` on
  the host and record the measured size against the 29 GB disk.
- **The exposure decision.** Staging is not reachable from a browser yet. The
  frontend binds to `127.0.0.1` and the firewall has 80 and 443 closed.
  Decide how to expose it, then set `CLERK_AUTHORIZED_PARTIES` to the origin
  the browser actually uses. If the origin does not match the claim the
  backend validates, every request fails with
  `authorized party is not allowed`. That mistake already cost us once.

## The rule that matters most

Never rebuild an image on the host. Promote the same digest that passed
staging. The signature check exists to prove it, and it is the only thing
standing between a staging pass and a production release.

Two more:

- OWASP ZAP stays passive and only against staging. Never production.
- Application secrets never travel through CI. They live on the host.

## Useful commands

```bash
# Verify a release by hand
IMAGE_TAG=<sha> tools/ci/verify-images.sh

# Deploy by hand
git archive --format=tar <sha> |
  ssh -i ~/.cache/fcos-ci/travis_deploy deploy@70.153.141.126 "deploy <sha>"

# Watch the staging stack
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126 \
  'docker compose -f /opt/fcos/releases/<sha>/deploy/compose.yaml ps'

# Roll back
git archive --format=tar <previous-sha> |
  ssh -i ~/.cache/fcos-ci/travis_deploy deploy@70.153.141.126 "deploy <previous-sha>"
```

## What not to do

- Do not lower the Trivy threshold. It caught three real CVEs in the base
  image on its own. Fix the package instead.
- Do not add a mutable tag. The SHA is the identity.
- Do not introduce Kubernetes, GitHub Actions, or a second registry.
- Do not invent numeric performance targets. They stay `[VERIFY]` until load
  testing.
- Do not read or log medical notes, salary, renewal terms, or any personal
  data. The audit trail records access, not contents.
