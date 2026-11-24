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

## What you inherit

Two pull requests are already merged into `main`:

| PR | Merge | What it holds |
| --- | --- | --- |
| #27 | `0ef092d` | The frontend redesign and the 8091 origin fix |
| #29 | `776ec00` | This milestone |

Both were merged with the documented administrator bypass because person B's
review was unavailable at the time. **Review them properly rather than
assuming they are correct.** The code is the record of what was built without
a second pair of eyes, and the security work especially deserves one.

The commit history on `main` is the place to start:

```bash
git log --oneline 74ea1f8..main
```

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
| Deploy key | `~/.config/fcos/deploy/travis_deploy`, held only as a Travis secure variable |

The host already runs the `fcos` Compose project with the six published,
signed images for the current `main` SHA. Every container is healthy and the
smoke checks pass. Check which SHA is live with the command in job 1 below.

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
- **Restricted host key.** The CI key runs exactly two forced commands,
  `deploy <sha>` and `reports <sha>`. Anything else is rejected.
- **CI deploy stage.** `tools/ci/deploy-stage.sh` streams the release as a
  `git archive` tar and fetches the scan reports over a second connection. The
  host needs no repository credentials.
- **Passive scan.** `tools/ci/zap-baseline.sh` runs the ZAP passive baseline
  on the host against the frontend on the Compose edge network. The reports
  come back as a binary archive; a failure to retrieve them is a warning, not
  a failed deploy.

## Your first three jobs

### 1. Review what was merged

The deploy pipeline runs end to end: a push to `main` publishes the six
images, the host verifies every signature, pulls the exact digests, brings
the stack up healthy, runs the smoke checks, and runs the passive scan.

Confirm the staging stack on the host is running the current `main` SHA:

```bash
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126 \
  'docker ps --format "{{.Names}}\t{{.Image}}"'
```

Every application container must show `ghcr.io/ridhomul/bobola/<name>:<sha>`,
where the SHA is the current `main` commit.

Then read the pipeline code and the runbook, and look for what a second pair
of eyes would find.

### 2. Reach staging in a browser

Staging is on loopback only. Tunnel it:

```bash
ssh -i ~/Downloads/bobola-dev.pem -L 8091:127.0.0.1:8091 bobola@70.153.141.126
```

Then open <http://127.0.0.1:8091>.

**The local port must be 8091.** The browser's origin becomes the `azp` claim
on the Clerk token, and the services only accept
`http://127.0.0.1:8091` and `http://localhost:8091`. A tunnel on another
local port loads the page and then fails every request with
`authorized party is not allowed`.

The smoke script resolves its own environment, so it runs on the host with no
setup:

```bash
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126 \
  'sudo -u deploy /opt/fcos/releases/<commit-sha>/deploy/smoke.sh'
```

### 3. Create the first approved release tag

The production path is already built. A promotion needs an annotated tag on a
commit staging has deployed and smoke-tested, and the tag carries the approval:

```bash
git tag -a v0.5.0 -m "Release v0.5.0

Approved-by: <owner>"
git push origin v0.5.0
```

Add a GitHub tag protection rule for `v*` first, so only the owner can create
one. The `production` stage refuses a lightweight tag or a missing
`Approved-by:` line, and the host refuses a SHA staging never deployed.

Then confirm the production stack on `127.0.0.1:8092` and, once a second
release exists, redeploy the previous SHA to prove the rollback.

Staging and production stay separate on the shared host: different Compose
projects, release trees, environment files, networks, volumes and ports. See
[ADR-0016](../../docs/adr/0016-m5-production-isolation.md).

## Then, in order

- **Off-host backups.** Encryption is built and verified, but backups still
  land on the host disk. Choose the off-host destination and the key storage,
  then schedule the daily run.
- **The exposure decision.** Staging is reachable through the 8091 tunnel, but
  the frontend still binds to `127.0.0.1` and the firewall has 80 and 443
  closed. Public exposure is the post-M5 Cloudflare edge
  (`staging.bobola.tech`, origin locked to Cloudflare ranges). Whoever makes
  that change must also set `CLERK_AUTHORIZED_PARTIES` to the origin the
  browser actually uses, or every request fails with
  `authorized party is not allowed`. That mistake already cost us once.
- **A production Clerk instance.** Both environments currently share one
  development instance, so a staging role is also a production role.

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
  ssh -i ~/.config/fcos/deploy/travis_deploy deploy@70.153.141.126 "deploy <sha>"

# Watch the staging stack
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126 \
  'docker compose -f /opt/fcos/releases/<sha>/deploy/compose.yaml ps'

# Roll back
git archive --format=tar <previous-sha> |
  ssh -i ~/.config/fcos/deploy/travis_deploy deploy@70.153.141.126 "deploy <previous-sha>"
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
