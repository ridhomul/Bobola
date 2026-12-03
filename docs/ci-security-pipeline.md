# CI and image security pipeline

- **Status:** Implemented through Milestone 5
- **Scope:** Pull-request verification, security gates, image delivery to
  GHCR, staging deployment, and production promotion
- **Sources:** [PRD Milestone 4](PRD.md), `AGENTS.md` §11,
  [release process](operations/release-process.md)

This document describes the pipeline that `.travis.yml`, `tools/ci/images.sh`,
`tools/ci/deploy-stage.sh` and `tools/ci/deploy-prod.sh` implement. OWASP ZAP
and Cosign verification run on the deployment host; see
[the deployment runbook](operations/deployment-runbook.md).

## Stages

| Stage | Job | Pull request | Push to `main` |
| --- | --- | --- | --- |
| `verify` | Go services | Format, build, vet, test, Compose config | Same |
| `verify` | Migrations and integration | PostgreSQL 18.6 migrations and tagged tests | Same |
| `verify` | Frontend | npm ci, lint, tests, production build | Same |
| `security` | Gitleaks | Full-history secret scan | Same |
| `security` | Semgrep SAST | Go, TypeScript, and OWASP Top Ten rules | Same |
| `security` | Dependency audit (SCA) | `govulncheck` per Go module, `npm audit` on the lockfile | Same |
| `security` | IaC checks | Trivy Dockerfile scan and Compose invariants | Same |
| `images` | Build and scan | Build all six images, Trivy, Syft | Same |
| `images` | Publish and sign | Never | Push, attach SBOM, sign, verify |

Pull-request builds run with `PUBLISH=0`. They do not receive the publishing
secrets and cannot write to GHCR.

Release tags do not run the staging deploy stage. Milestone 5 adds a
`production` stage that promotes a staging-tested release from an annotated
`v*` tag carrying the owner approval; it never rebuilds an image. See
[operations/release-process.md](operations/release-process.md).

## Pinned tools

| Tool | Version | Image |
| --- | --- | --- |
| Gitleaks | `v8.30.1` | `ghcr.io/gitleaks/gitleaks:v8.30.1` |
| Semgrep | `1.183.0` | `semgrep/semgrep:1.183.0` |
| govulncheck | `v1.10.0` | `golang:1.27.4` |
| npm audit | npm bundled with Node | `node:24.21.0-alpine` |
| Trivy | `0.76.2` | `aquasec/trivy:0.76.2` |
| Syft | `v1.57.1` | `anchore/syft:v1.57.1` |
| Cosign | `v3.1.4` | `ghcr.io/sigstore/cosign/cosign:v3.1.4` |

Tool versions are pinned so a new upstream release cannot change the gate
between builds. Updating a version is a reviewed change.

## Blocking policy

### Gitleaks

Gitleaks scans the complete Git history (`git.depth: false`) rather than only
the current tree. A detected secret fails the job. Output is redacted so the
build log does not repeat the secret.

The repository does not use a Gitleaks baseline or allowlist. A false positive
requires a reviewed configuration change and an approved exception; it must
not be silenced with `gitleaks:allow`.

Run locally:

```bash
docker run --rm -v "$PWD:/repo" -w /repo \
  ghcr.io/gitleaks/gitleaks:v8.30.1 git . --redact --no-banner
```

### Semgrep

Semgrep runs the `p/golang`, `p/typescript`, and `p/owasp-top-ten` rulesets.
`--error` makes any finding fail the job, and metrics are disabled. Generated
directories and dependencies are excluded.

A finding is fixed in code. Suppressing it with `nosemgrep` is a policy
exception, not a fix.

Run locally:

```bash
docker run --rm -v "$PWD:/src" -w /src semgrep/semgrep:1.183.0 \
  semgrep scan \
  --config p/golang \
  --config p/typescript \
  --config p/owasp-top-ten \
  --metrics=off \
  --error \
  --exclude node_modules \
  --exclude dist \
  --exclude .angular \
  --exclude .git
```

### Dependency audit (SCA)

`tools/ci/sca.sh` audits the dependency graphs committed to the repository.
Trivy scans built images, so a vulnerable library shipped in an image is caught
there; this gate covers what the image scan cannot see — the Go module graph
before a binary is built, and the npm lockfile before an install.

| Scope | Command | Blocking policy |
| --- | --- | --- |
| Go | `govulncheck v1.10.0 ./...` per module | Any reachable vulnerability fails |
| npm | `npm audit --audit-level=high` | Any `high` or `critical` advisory with a fix fails |

`govulncheck` reports only vulnerabilities reachable from the code, not every
advisory in `go.sum`, so a dormant library does not block a release. The Go
image is `golang:1.27.4`, which fixes `GO-2026-6859` in `net/http`; `1.27.3`
would fail this gate on all five modules.

The npm audit reads the committed lockfile and does not install. Installing
would execute lifecycle scripts, which a dependency gate must not do on a
machine it does not trust.

Run locally:

```bash
tools/ci/sca.sh          # both
tools/ci/sca.sh go       # Go modules
tools/ci/sca.sh npm      # frontend lockfile
```

#### The `ws` override

`frontend/package.json` pins `ws` to `8.23.0` through `overrides`. The
dependency tree reaches `ws` through `viem`, which declares `8.21.0` and is
inside the advisory range (`>=8.0.0 <8.23.0`, GHSA-37g9-w4hg-h9qr, memory
exhaustion via unbounded pong responses). `viem` has no release at the time of
writing that moves the pin, so upgrading it is not an option; the override moves
only the leaf package. The Angular build and the 61 frontend tests pass with it,
and `npm audit --audit-level=high` exits 0.

Remove the override when a `viem` release declares `ws@8.23.0` or later. That is
a dependency upgrade, not a policy change.

### IaC checks

`tools/ci/iac-check.sh` runs two checks.

**Dockerfile misconfiguration.** Trivy's `dockerfile` ruleset at `MEDIUM` and
above, failing on any finding. This is a real ruleset with no project-specific
false positives, and all six Dockerfiles currently pass.

**Compose invariants.** Checked against the rendered Compose model — the output
of `docker compose config`, after anchors and the deploy overlay are resolved —
not against the YAML text. The invariants are:

- the `backend` network is `internal`, so a compromised service cannot route
  externally by default;
- `postgres` and `kong` attach only to `backend` and publish no host port;
- only `frontend` publishes a port, and only on loopback;
- no service is `privileged` or shares a host namespace (`pid`, `network`,
  `ipc`);
- every service sets `no-new-privileges`, and no application service adds a
  capability;
- no service mounts `/etc`, `/var/run/docker.sock`, or `/` writable.

The invariants are asserted by this script rather than by a generic IaC scanner
because `trivy config`, KICS, and Checkov all flag `${VAR:?message}` as a
hard-coded secret and the Falco socket mount as an exposed host directory. Both
are the intended design here (ADR-0008, ADR-0017). A generic scanner would
either fail permanently or force suppressions, and `CONSTRAINTS.md` forbids
adding one without an approved exception.

Run locally:

```bash
tools/ci/iac-check.sh             # both
tools/ci/iac-check.sh compose     # invariants only
tools/ci/iac-check.sh dockerfile  # Dockerfile scan only
```

Both scripts fail closed: a missing Dockerfile, an unrenderable Compose model,
or a failing check exits non-zero.

### Trivy

Trivy scans each built image for `HIGH` and `CRITICAL` vulnerabilities and
fails the job with exit code 1. The policy is:

```text
--severity HIGH,CRITICAL --ignore-unfixed --scanners vuln --exit-code 1
```

`--ignore-unfixed` avoids blocking on vulnerabilities that have no available
fix. Secret scanning is already covered by Gitleaks, so Trivy runs the
vulnerability scanner only.

The threshold is a reviewable policy, not a numeric performance target. It is
recorded in `CONSTRAINTS.md`.

### Syft

Syft generates an SPDX 2.3 JSON SBOM for every image. The SBOM is written under
`.ci/sbom/` during the job and attached to the published image in GHCR. The
file is not committed to Git.

### Cosign

Images are signed with a key pair supplied through Travis secure variables.
The job signs the pushed image, then verifies the signature with the derived
public key. A verification failure fails the job.

Signing uses the committed `deploy/cosign-signing-config.json`, whose Rekor and
TSA sections are empty, so Cosign does not upload to a transparency log or a
timestamp authority. Verification uses `--insecure-ignore-tlog` for the same
reason. This is deliberate: the project does not operate a public transparency
log or use keyless OIDC signing. A valid signature proves that the signer held
the private key; it does not provide a public timestamp or public
transparency-log inclusion. Key custody and rotation are therefore operational
controls. Revisit keyless signing only with an approved decision and an
external identity/transparency-log service.

## Image identity and registry

| Item | Value |
| --- | --- |
| Registry | `ghcr.io` |
| Namespace | `ghcr.io/ridhomul/bobola` |
| Tag | Full Git commit SHA |
| Images | `player`, `performance`, `match`, `medical`, `contract`, `frontend` |

Example:

```text
ghcr.io/ridhomul/bobola/player:4f3c2a1...
```

No `latest` tag is published. Staging and production must promote the same
SHA and digest, not rebuild. GHCR packages are private unless the owner
changes visibility.

## SBOM retention

Each SBOM is attached to its image in GHCR with:

```bash
cosign attach sbom --sbom player.spdx.json --type spdx \
  ghcr.io/ridhomul/bobola/player:<sha>
```

`cosign attach sbom` stores the document as an OCI attachment next to the
image, so the SBOM is retained as long as the image is retained. The
attachment mechanism is deprecated upstream in favour of in-toto SBOM
attestations; it is retained here because it is the documented Milestone 4
behavior. Migrating to attestations is a reviewed follow-up, not a silent
change.

Retrieve an SBOM with:

```bash
cosign download sbom ghcr.io/ridhomul/bobola/player:<sha>
```

## Required secrets

These variables are required only when `PUBLISH=1`:

| Variable | Purpose |
| --- | --- |
| `GHCR_USER` | GHCR account name |
| `GHCR_TOKEN` | GitHub token with `write:packages` for publishing |
| `COSIGN_PRIVATE_KEY_B64` | Base64 of the encrypted Cosign private key |
| `COSIGN_PASSWORD` | Password protecting the Cosign private key |

Store them as Travis secure environment variables, never in Git, a Dockerfile,
an image layer, or a build log. The deployment host gets a separate read-only
GHCR credential in Milestone 5.

The publish job checks all four variables before login and fails closed with a
clear message when one is missing. The private key is written under `.ci/`
with mode `600` and removed by an exit trap.

### Provisioning the signing key

Generate the key pair on a trusted workstation, not in CI:

```bash
mkdir -p .ci
COSIGN_PASSWORD='<strong-password>' \
  docker run --rm -it \
  --user "$(id -u):$(id -g)" \
  -e HOME=/tmp \
  -v "$PWD/.ci:/work" \
  -w /work \
  -e COSIGN_PASSWORD \
  ghcr.io/sigstore/cosign/cosign:v3.1.4 generate-key-pair

base64 -w0 .ci/cosign.key
```

Add the base64 output as `COSIGN_PRIVATE_KEY_B64` and the password as
`COSIGN_PASSWORD` in Travis. Keep an encrypted backup in the approved secret
store. The public key is committed at `deploy/cosign.pub` for Milestone 5
verification; the publish job derives the public key from the configured
private key and fails if the two do not match. Never commit `cosign.key`.

## Local reproduction

Scan and build every image without publishing:

```bash
PUBLISH=0 tools/ci/images.sh
```

Build one image while iterating:

```bash
PUBLISH=0 IMAGE_FILTER=player tools/ci/images.sh
```

Both commands write SBOMs to `.ci/sbom/`, which is ignored by Git. Publishing
also needs a successful `docker login` and the four secrets above; do not run
`PUBLISH=1` against production from a workstation.

## Failure behavior

- A failed verification job stops later stages.
- A Trivy finding stops the image before it is pushed.
- A missing publishing secret fails the `main` image job before login.
- A failed Cosign verification fails the job even though the image was pushed.
- If a run fails after some images were pushed, rerunning the same SHA is
  idempotent for tags; the successful job records the digests that must be
  promoted.

## Known limitations

- Key-based Cosign signing has no public transparency log.
- SBOMs use the deprecated OCI attachment mechanism.
- The pipeline publishes images but does not deploy them; staging, DAST,
  signature verification on the host, and production promotion are Milestone
  5 work.
- The IaC checks cover the Dockerfiles and the Compose invariants. There is no
  Terraform, Ansible, or Kubernetes manifest in this repository to scan, because
  `AGENTS.md` §10 and §16 rule them out. Adding a generic cloud-IaC scanner
  would find nothing until one of those exists.
