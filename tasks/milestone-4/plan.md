# Implementation Plan: Milestone 4 — DevSecOps Pipeline

## Overview

Turn the existing Travis CI verification pipeline into the DevSecOps gate
required by the PRD: secret scanning, static analysis, reproducible image
builds, vulnerability scanning, SBOM generation, image publishing to GHCR,
and Cosign signing and verification.

The pipeline verifies pull requests and publishes immutable, signed images on
pushes to `main`. It does not deploy to staging or production; that is
Milestone 5.

**Product source:** PRD Milestone 4, `AGENTS.md` §11.

## Scope

### In scope

- Travis CI stages for verification, security scanning, and image delivery.
- Gitleaks over the full Git history.
- Semgrep SAST for Go, TypeScript, and OWASP Top Ten rules.
- Docker builds for the frontend and all five backend services.
- Trivy image scanning with an explicit blocking threshold.
- Syft SPDX JSON SBOM generation for every image.
- GHCR publishing with immutable Git-SHA tags.
- Cosign signing, SBOM attachment, and post-sign verification.
- Documentation for tool versions, thresholds, secrets, and promotion rules.

### Out of scope

- Staging deployment, pull-based deployment, and OWASP ZAP (Milestone 5).
- Production promotion and release approval (Milestone 5).
- New Relic, Falco, and runtime security (Milestone 6).
- MFA policy and frontend redesign.
- GitHub Actions, Kubernetes, or a second registry.
- Keyless Cosign signing that depends on a public OIDC/Fulcio service.

## Pipeline design

```text
pull request / push
        |
        +--> verify:  Go services | migrations + integration | frontend
        |
        +--> security: Gitleaks | Semgrep
        |
        +--> images: build 6 images -> Trivy -> Syft
                       |
                       +-- PR: stop after scans (no registry credentials)
                       |
                       +-- push to main: GHCR push -> attach SBOM -> sign -> verify
```

- Pull requests never publish and never receive publishing secrets.
- Pushes to `main` publish the exact commit SHA image.
- Release tags do not deploy in Milestone 4; Milestone 5 adds promotion.
- A failed scan stops the job before any push.
- Images are never overwritten with a mutable tag; the SHA is the identity.

## Pinned toolchain

| Tool | Version | Invocation |
| --- | --- | --- |
| Gitleaks | `v8.30.1` | `ghcr.io/gitleaks/gitleaks:v8.30.1` |
| Semgrep | `1.183.0` | `semgrep/semgrep:1.183.0` |
| Trivy | `0.76.2` | `aquasec/trivy:0.76.2` |
| Syft | `v1.57.1` | `anchore/syft:v1.57.1` |
| Cosign | `v3.1.4` | `ghcr.io/sigstore/cosign/cosign:v3.1.4` |
| Go | `1.27.3` | `golang:1.27.3` |
| Node.js | `24.21.0` | `node:24.21.0-alpine` |
| PostgreSQL | `18.6` | `postgres:18.6` |

## Blocking policy

| Gate | Policy |
| --- | --- |
| Gitleaks | Any detected secret fails the job; full history is scanned |
| Semgrep | Any finding from the configured rulesets fails the job |
| Trivy | `HIGH` and `CRITICAL` fixable vulnerabilities fail; `--ignore-unfixed` |
| Cosign verify | A signature that does not verify against the public key fails |
| Image build | Any failed image build fails the job; no partial claim of success |

No gate may be disabled or suppressed to obtain a green build. Exceptions
require the documented approval process in
[`docs/operations/release-process.md`](../../docs/operations/release-process.md).

## Image identity

- Registry: `ghcr.io`
- Namespace: `ghcr.io/ridhomul/bobola/<name>`
- Tag: the full Git commit SHA (`GIT_SHA` or `git rev-parse HEAD`)
- Images: `player`, `performance`, `match`, `medical`, `contract`, `frontend`
- SBOM: SPDX 2.3 JSON, attached to the image with `cosign attach sbom`
- Signature: key-based Cosign signature over the image digest

## Secrets

| Variable | Purpose | Required when |
| --- | --- | --- |
| `GHCR_USER` | GHCR account name | `PUBLISH=1` |
| `GHCR_TOKEN` | GitHub token with `write:packages` | `PUBLISH=1` |
| `COSIGN_PRIVATE_KEY_B64` | Base64-encoded encrypted Cosign private key | `PUBLISH=1` |
| `COSIGN_PASSWORD` | Password for the Cosign private key | `PUBLISH=1` |

Secrets live in Travis secure environment variables. They are never committed,
printed, or baked into an image. Pull-request builds run with `PUBLISH=0` and
do not require them.

## Tasks

### Task 1: Pipeline stages

- Add `verify`, `security`, and `images` stages.
- Keep the existing Go, integration, and frontend verification jobs.
- Scan the full Git history for Gitleaks.

### Task 2: Secret and static analysis gates

- Add the pinned Gitleaks job with redacted output.
- Add the pinned Semgrep job with Go, TypeScript, and OWASP Top Ten rules.
- Resolve findings in code; do not add suppressions.

### Task 3: Image build and scan script

- Add `tools/ci/images.sh` for build, Trivy, Syft, and optional publish.
- Fail on the first failed build or scan.
- Keep SBOM and signing material under the ignored `.ci/` directory.

### Task 4: Publishing and signing

- Authenticate to GHCR only on `main`.
- Push SHA-tagged images.
- Attach the SPDX SBOM.
- Sign with Cosign and verify the signature before the job succeeds.
- Remove private key material on exit.

### Task 5: Documentation and constraints

- Document versions, thresholds, secrets, retention, and PR-vs-main behavior.
- Record the resolved gates in `CONSTRAINTS.md`.
- Record the Milestone 4 checklist and validation evidence.

### Task 6: Validation and delivery

- Validate `.travis.yml`.
- Run the full image pipeline locally in scan-only mode.
- Commit only Milestone 4 files; preserve paused frontend work.
- Open a pull request and confirm all Travis jobs pass.
- After merge, provision secrets and verify a real publish, SBOM attachment,
  and signature verification.

## Risks and mitigations

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Publishing secrets are unavailable | `main` cannot publish | PR runs scan-only; publish fails closed with a clear missing-variable message |
| Trivy database download is transiently unavailable | False red build | Rerun the job; the gate is not lowered |
| A scan finding blocks delivery | Delivery delay | Fix the code or document an approved exception; never suppress silently |
| Cosign key loss | Cannot sign or verify future images | Back up the encrypted key and password in the approved secret store; record rotation |
| Key-based signing has no public transparency log | Weaker public provenance | Document the trade-off; keep the public key controlled; revisit keyless signing if approved |
| Mutable `latest` tags | Staging/production drift | Publish only SHA tags; promotion uses the SHA and digest |
| Partial publish after a mid-run failure | Some images pushed, others not | Rerun the same SHA; consumers use the digest recorded by the successful job |
| Image scripts consume CI time | Slower feedback | Trivy cache volume, Docker layer cache, and bounded per-image work |

## Completion criteria

- [ ] `.travis.yml` passes `travis lint`.
- [ ] Gitleaks scans the full history with no findings.
- [ ] Semgrep completes with no findings.
- [ ] All six images build and pass Trivy at `HIGH,CRITICAL` with
      `--ignore-unfixed`.
- [ ] Syft produces a valid SPDX JSON SBOM for every image.
- [ ] A pull request runs the full scan-only pipeline and passes.
- [ ] A `main` push publishes SHA-tagged images, attaches SBOMs, signs, and
      verifies them once the secrets are provisioned.
- [ ] Documentation and `CONSTRAINTS.md` match the implemented gates.
- [ ] No paused frontend or unrelated `docs/operations/` work is committed.
