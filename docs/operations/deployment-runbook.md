# Deployment runbook

- **Status:** Implemented for staging
- **Owner:** project owner
- **Applies to:** Milestone 5

This runbook covers the staging deployment on the Ubuntu host. The production
release workflow follows
[release-process.md](release-process.md) and is not yet implemented.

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
```

Nothing is rebuilt on the host. The release travels as a `git archive` stream,
so the host holds exactly the committed tree and needs no repository
credentials.

## Host layout

```text
/opt/fcos/
  releases/<commit-sha>/     the release tree for one commit
  env/staging.env            the application secrets, mode 600
```

The environment file lives outside the release directory, so rolling back to an
older SHA does not replace it.

The deploy script writes `last-deployment.txt` into the release directory with
the SHA, the image digests, and the smoke result.

## Host accounts

| Account | Purpose | Access |
| --- | --- | --- |
| `bobola` | Administration | Key-only SSH, passwordless sudo |
| `deploy` | Deployment | Key-only SSH, Docker group, no sudo |

Both are listed in `AllowUsers`. The `deploy` account runs the deploy script
and holds the registry credential. Membership in the `docker` group is
root-equivalent on the host, so a compromised deploy key can reach the host.
The key is restricted to two forced commands (`deploy` and `reports`) to limit
the damage.

## The CI key

The CI public key is installed in `/home/deploy/.ssh/authorized_keys` with
these options:

```text
restrict,command="/usr/local/bin/fcos-deploy",no-agent-forwarding,no-X11-forwarding,no-port-forwarding,no-pty
```

The forced command accepts exactly two forms:

```text
deploy <commit-sha>
reports <commit-sha>
```

The first deploys a release; the second returns the scan reports that release
produced as a tar archive. Any other command is rejected. The command also
refuses a SHA that is not lowercase hexadecimal or that is too short to be a
commit.

The private key lives only in the Travis secure variable
`DEPLOY_SSH_KEY_B64`, base64 encoded. The deploy script writes it to a
temporary file with mode 600 and removes it on exit.

## Required Travis variables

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

## Rolling back

```bash
git archive --format=tar <previous-sha> |
  ssh -i <key> <user>@<host> "deploy <previous-sha>"
```

The previous images are still in GHCR, so the rollback pulls the same digests
that were tested. The environment file is unchanged, so the secrets and the
database state stay as they are.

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

- The deploy stage runs on every push to `main` and has no separate approval
  step. Production requires a recorded owner approval.
- The frontend is published on loopback only. A browser reaches it through the
  SSH tunnel described above; how to expose it beyond a tunnel is a post-M5
  decision (Cloudflare, `staging.bobola.tech`).
- Backups are not yet configured on the host. The 29 GB root disk is tight for
  images, PostgreSQL data, and retained backups.
