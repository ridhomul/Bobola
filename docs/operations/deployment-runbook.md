# Deployment runbook

- **Status:** Implemented for staging and production
- **Owner:** project owner
- **Applies to:** Milestone 5

This runbook covers the staging deployment and the production promotion on the
Ubuntu host. The production policy is
[release-process.md](release-process.md).

## How a release reaches the host

```text
push to main
    |
    +--> verify: Go | migrations + integration | frontend
    +--> security: Gitleaks | Semgrep
    +--> images: build -> Trivy -> Syft -> GHCR push -> attach SBOM -> Cosign sign
    +--> deploy: stream the release to the host
                   |
                   host verifies every signature
                   host pulls the exact tags
                   host starts the stack, waits for health, runs the smoke checks

annotated release tag with "Approved-by:"
    |
    +--> production: promote the same commit SHA
                   |
                   host refuses a SHA staging never deployed
                   host verifies and pulls the same digests
                   host compares the promoted digests against staging's record
                   host starts the production stack, waits for health, runs the smoke checks
```

Nothing is rebuilt on the host. The release travels as a `git archive` stream,
so the host holds exactly the committed tree and needs no repository
credentials.

## Host layout

Staging and production are separate Compose projects on the same host. They
share the Docker daemon and the machine, and nothing else.

```text
/opt/fcos/
  releases/<commit-sha>/                the staging release tree for one commit
  env/staging.env                       staging secrets, mode 600
  production/releases/<commit-sha>/     the production release tree for one commit
  env/production.env                    production secrets, mode 600
  backups/<environment>/<timestamp>/    encrypted backups, mode 700
```

| | Staging | Production |
| --- | --- | --- |
| Compose project | `fcos` | `fcos-prod` |
| Frontend origin | `127.0.0.1:8091` | `127.0.0.1:8092` |
| Environment file | `/opt/fcos/env/staging.env` | `/opt/fcos/env/production.env` |
| Release tree | `/opt/fcos/releases` | `/opt/fcos/production/releases` |
| Volumes | `fcos_*` | `fcos-prod_*` |
| Networks | `fcos_*` | `fcos-prod_*` |

The environment files live outside the release directories, so rolling back to
an older SHA does not replace them.

`deploy.sh` refuses to run with `DEPLOY_ENV=production` while the Compose
project is still `fcos`. That guard exists because `compose.yaml` names the
project `fcos`, so a production deploy that kept the default name would attach
to the staging volumes and databases.

The deploy script writes `last-deployment.txt` into each release directory with
the environment, the SHA, the image digests, and the smoke result.

## Host accounts

| Account | Purpose | Access |
| --- | --- | --- |
| `bobola` | Administration | Key-only SSH, passwordless sudo |
| `deploy` | Deployment | Key-only SSH, Docker group, no sudo |

Both are listed in `AllowUsers`. The `deploy` account runs the deploy script
and holds the registry credential. Membership in the `docker` group is
root-equivalent on the host, so a compromised deploy key can reach the host.
The key is restricted to three forced commands (`deploy`, `promote` and
`reports`) to limit the damage.

## The CI key

The CI public key is installed in `/home/deploy/.ssh/authorized_keys` with
these options:

```text
restrict,command="/usr/local/bin/fcos-deploy",no-agent-forwarding,no-X11-forwarding,no-port-forwarding,no-pty
```

The forced command accepts exactly three forms:

```text
deploy <commit-sha>     deploy a release to staging
promote <commit-sha>    promote a staging-tested release to production
reports <commit-sha>    return the staging scan reports as a tar archive
```

Any other command is rejected. The command also refuses a SHA that is not
lowercase hexadecimal or that is too short to be a commit.

The private key lives only in the GitHub Actions secret
`DEPLOY_SSH_KEY_B64`, base64 encoded. The deploy script writes it to a
temporary file with mode 600 and removes it on exit.

**No `from=` clause, by decision.** The key is not restricted by source
address. GitHub-hosted runners do not use stable egress addresses, so an address
restriction would break every build. The controls that limit the key are the
forced command, the disabled agent forwarding, X11 forwarding, port forwarding
and PTY, and the fact that the host pulls with its own read-only registry
credential rather than a CI-held token. A fixed-egress CI runner would allow
adding the clause later.

## Required Actions secrets

| Name | Purpose |
| --- | --- |
| `DEPLOY_SSH_KEY_B64` | Base64 of the deploy private key |
| `DEPLOY_HOST` | Host address |
| `DEPLOY_USER` | Host account; `deploy` |
| `DEPLOY_KNOWN_HOSTS` | Pinned host keys, comma separated |

The host holds its own GHCR credential, so CI never carries a registry
secret.

## Reaching staging in a browser

Staging is published on loopback only, so a browser reaches it through an SSH
tunnel:

```bash
ssh -i ~/Downloads/bobola-dev.pem -L 8091:127.0.0.1:8091 bobola@70.153.141.126
```

Then open <http://127.0.0.1:8091>.

**The local port must be 8091.** The browser's origin becomes the `azp` claim
on the Clerk session token, and the services reject a token whose `azp` is not
listed in `CLERK_AUTHORIZED_PARTIES`. That list holds
`http://127.0.0.1:8091` and `http://localhost:8091` and nothing else.

A tunnel on any other local port loads the sign-in page and then fails every
request with `authorized party is not allowed`. The tunnel command looks
symmetrical, so the port is easy to change by accident. If a different local
port is needed, add it to `CLERK_AUTHORIZED_PARTIES` on the host first.

## Reaching staging at the edge

`staging.bobola.tech` is served through Cloudflare. The browser talks to
Cloudflare, Cloudflare talks to nginx on the host over TLS with a Cloudflare
Origin CA certificate, and nginx forwards to the Compose frontend on
`127.0.0.1:8091`. The frontend is never published publicly.

Three layers must all allow the traffic. A failure at any layer produces a
different symptom, which is the fastest way to locate the problem:

| Layer | Rule | Symptom when it blocks |
| --- | --- | --- |
| Azure NSG | inbound TCP 443 allowed | Cloudflare returns **522**; no SYN reaches the host |
| UFW | 443/tcp from Cloudflare ranges only, 80/tcp denied | Cloudflare returns **522**; UFW logs a block |
| nginx | `staging.bobola.tech` only, everything else rejected at the handshake | TLS failure, **525** |

The NSG is deliberately open rather than listing Cloudflare ranges. UFW already
drops everything outside those ranges, and duplicating the list in Azure would
mean regenerating it in two places whenever Cloudflare publishes a change.

The Cloudflare ranges are generated, never hand-copied:

```bash
tools/cloudflare-ranges.sh --nginx | sudo tee /etc/nginx/snippets/fcos-cloudflare-realip.conf
tools/cloudflare-ranges.sh --ufw | sudo sh
```

The origin address must stay unreachable directly:

```bash
curl -k --max-time 5 https://70.153.141.126/    # must time out
```

`CLERK_AUTHORIZED_PARTIES` must include the public origin alongside the loopback
origins, or every API call from that hostname fails with
`authorized party is not allowed`. The value lives in the environment file, so
a change takes effect when the service containers are recreated.

## Checking the running stack

The smoke script resolves its own environment, so it runs on the host from
any directory with no setup:

```bash
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126 \
  'sudo -u deploy /opt/fcos/releases/<commit-sha>/deploy/smoke.sh'
```

It finds the environment file at `/opt/fcos/env/staging.env` and checks the
running containers by service name, so the same script works against a
locally built stack and against one pulled from the registry.

To check it by hand instead:

```bash
ssh -i ~/Downloads/bobola-dev.pem bobola@70.153.141.126 \
  'sudo -u deploy docker ps --format "{{.Names}}\t{{.Image}}\t{{.Status}}"'
```

Every application container must show `ghcr.io/ridhomul/bobola/<name>:<sha>`
and the status `healthy`.

## Verifying a release by hand

From a workstation with the deploy key:

```bash
git archive --format=tar <commit-sha> |
  ssh -i <key> -o StrictHostKeyChecking=yes <user>@<host> "deploy <commit-sha>"
```

The host prints one line per image as it verifies the signature, then the
smoke result.

## Verifying an image by hand

```bash
IMAGE_TAG=<commit-sha> tools/ci/verify-images.sh
```

The script resolves each image to its digest and checks the Cosign signature
against `deploy/cosign.pub`.

## Promoting to production

A production release is an annotated tag on a commit that staging already
deployed and that passed its smoke checks. The tag carries the owner approval:

```bash
git tag -a v1.0.0 -m "Release v1.0.0

Approved-by: <owner>"
git push origin v1.0.0
```

Tag creation is restricted to the owner by a GitHub tag protection rule, so the
tag is both the approval record and the trigger. The `production` stage in
`.github/workflows/ci.yml` then runs `tools/ci/deploy-prod.sh`, which:

1. refuses a lightweight tag or a tag without an `Approved-by:` line,
2. streams the tagged commit to the host as `promote <sha>`,
3. lets the host refuse a SHA that staging never deployed or that failed its
   staging smoke checks,
4. compares every promoted image digest against the staging deployment record.

To promote by hand:

```bash
git archive --format=tar <commit-sha> |
  ssh -i <key> <user>@<host> "promote <commit-sha>"
```

The production frontend listens on `127.0.0.1:8092`. Its origin must appear in
the production environment's `CLERK_AUTHORIZED_PARTIES`, which is separate from
staging's list.

## Backups

Backups are encrypted with `age` before they are written. The private key never
exists on the host, so the host can create a backup but cannot read one.

On the host, as `deploy`:

```bash
sudo -u deploy env BACKUP_AGE_RECIPIENT=age1... \
  /opt/fcos/releases/<commit-sha>/tools/backup.sh staging
```

Use `production` as the argument for the production databases. The script dumps
the five databases, the PostgreSQL globals, and the profile-photo volume,
encrypts each artifact, writes `SHA256SUMS` and a `manifest.txt` that records
row counts, and prunes backups older than `BACKUP_KEEP_DAYS` (default 30). It
refuses to run without a recipient, so an unencrypted backup cannot be created
by accident.

Restore verification runs where the private key is held, never against the
running stack:

```bash
AGE_IDENTITY_FILE=fcos-backup.key tools/restore-verify.sh <backup-dir>
```

It verifies the checksums, decrypts, restores into a disposable PostgreSQL
container, and compares the restored row counts with the manifest.

## Rolling back

Staging:

```bash
git archive --format=tar <previous-sha> |
  ssh -i <key> <user>@<host> "deploy <previous-sha>"
```

Production:

```bash
git archive --format=tar <previous-sha> |
  ssh -i <key> <user>@<host> "promote <previous-sha>"
```

The previous images are still in GHCR, so the rollback pulls the same digests
that were tested. The environment file is unchanged, so the secrets stay as
they are. A production rollback also requires the previous SHA to still have a
staging deployment record, which it has if it was ever promoted.

## Troubleshooting

**`cannot resolve ghcr.io/...`** — the tag has no published image. Only a
build of `main` publishes images, so a branch SHA has none.

**`signature verification failed`** — the image was not signed by the key in
`deploy/cosign.pub`. Check that `deploy/cosign.pub` still matches the key in
`COSIGN_PRIVATE_KEY_B64`.

**`the environment file ... is missing`** — `/opt/fcos/env/staging.env` was
removed or is not readable by the `deploy` account.

**`containers did not become healthy`** — the deploy script prints the
container states. Check `docker compose logs` on the host for the failing
service.

**The deploy job is skipped** — the deploy stage runs only on a push to
`main`. A pull request or a branch build never reaches the host.

## Known limitations

- Staging and production share one host, so they share one failure domain: a
  reboot, a full disk, or a Docker daemon failure takes both down together.
  This matches the single-host target in `AGENTS.md` §10, which excludes
  high availability and multi-host orchestration.
- Staging and production also share the `deploy` account, which is in the
  `docker` group and therefore root-equivalent. The separation between the two
  environments is logical, not a security boundary. A second host would be
  required for real isolation.
- Both environments currently use the same Clerk development instance, so a
  role granted for staging is also a production role. A separate production
  Clerk instance is required before the platform holds real club data.
- The frontend is published on loopback only. A browser reaches it through the
  SSH tunnel described above; how to expose it beyond a tunnel is a post-M5
  decision (Cloudflare, `staging.bobola.tech`).
- The passive scan covers staging only. Production is never scanned.
- The 29 GB root disk is tight for images, PostgreSQL data, and retained
  backups. Backups are pruned after 30 days and their size is recorded at each
  run; measure before raising retention.
