# Milestone 4 Handoff — DevSecOps Pipeline

- **Date:** 2026-11-10
- **Status:** Complete. The pipeline is merged, and the six images are
  published, signed, and independently verified in GHCR.
- **Product source:** [PRD Milestone 4](../../docs/PRD.md), `AGENTS.md` §11
- **Pipeline documentation:**
  [docs/ci-security-pipeline.md](../../docs/ci-security-pipeline.md)

## 1. Delivered

### Travis stages

- `verify`: Go services, PostgreSQL migrations and integration tests, and the
  Angular lint/test/build job.
- `security`: full-history Gitleaks and Semgrep SAST.
- `images`: build the frontend and five service images, scan them with Trivy,
  generate SPDX SBOMs with Syft, and publish/sign on `main`.

Pull requests run scan-only. Pushes to `main` publish immutable SHA-tagged
images. Pull requests never receive the publishing secrets.

### Gates

| Gate | Behavior |
| --- | --- |
| Gitleaks `v8.30.1` | Scans the full Git history; any finding fails |
| Semgrep `1.183.0` | Go, TypeScript, and OWASP Top Ten rules; any finding fails |
| Trivy `0.76.2` | Fixable `HIGH`/`CRITICAL` vulnerabilities fail; `--ignore-unfixed` |
| Syft `v1.57.1` | SPDX 2.3 JSON SBOM for every image |
| Cosign `v3.1.4` | Sign and verify every pushed image |

### Images

- Registry: `ghcr.io/ridhomul/bobola`
- Tag: `33cc366b12297c4391b0d2c74b452f00530a3789`
- Images: `player`, `performance`, `match`, `medical`, `contract`, `frontend`
- No `latest` tag is published.
- All six GHCR packages are private.

## 2. Merge

| Item | Value |
| --- | --- |
| Pull request | #26 |
| Merge commit | `33cc366b12297c4391b0d2c74b452f00530a3789` |

## 3. Validation

### Local

- Gitleaks: 66 commits scanned, no leaks.
- Semgrep: 0 findings after changing the Nginx `Host` header to `$proxy_host`.
- Trivy: all six locally built images clean at `HIGH,CRITICAL` with
  `--ignore-unfixed`.
- Syft: SPDX 2.3 JSON SBOM for every image.
- Cosign: attach, sign, verify, and SBOM download tested against a disposable
  local registry.

### CI

- Travis PR #80 passed all six jobs.
- Travis `main` #81 passed all six jobs.
- The first `main` attempt failed closed because `GHCR_TOKEN` was present but
  empty. The token was corrected and `main` #81 was restarted successfully.
- The API log is truncated after the first image, so the published artifacts
  were checked directly rather than relying on the truncated log.

### Independent GHCR checks

For `ghcr.io/ridhomul/bobola/<image>:33cc366...`:

| Image | Manifest | Signature | SBOM |
| --- | --- | --- | --- |
| `player` | present | verified | 131,730 bytes |
| `performance` | present | verified | 132,155 bytes |
| `match` | present | verified | 131,645 bytes |
| `medical` | present | verified | 131,815 bytes |
| `contract` | present | verified | 131,900 bytes |
| `frontend` | present | verified | 1,044,668 bytes |

## 4. Security posture

- Publishing is gated on `TRAVIS_PULL_REQUEST=false` and `TRAVIS_BRANCH=main`.
- `GHCR_USER`, `GHCR_TOKEN`, `COSIGN_PRIVATE_KEY_B64`, and `COSIGN_PASSWORD`
  live in Travis secure variables. Values are not committed or printed.
- The Cosign private key is written under `.ci/` with mode `600` and removed by
  an exit trap. `.ci/`, `cosign.key`, and `cosign.key.b64` are ignored by Git
  and excluded from the Docker build context.
- The Cosign container runs as the calling user and mounts only the committed
  signing-config file, not the whole `deploy/` directory.
- Signing uses `deploy/cosign-signing-config.json`, whose Rekor and TSA
  sections are empty. No transparency log or timestamp authority is used.
- `deploy/cosign.pub` is committed and checked against the configured private
  key before every publish.

## 5. Known limitations

1. **No public transparency log:** key-based signing proves possession of the
   private key but provides no public timestamp or Rekor inclusion. Key custody
   and rotation are manual.
2. **SBOM attachment is deprecated:** `cosign attach sbom` still works in the
   pinned version, but upstream recommends signed SBOM attestations. Migrate in
   a reviewed follow-up.
3. **No deployment yet:** staging, pull-based deployment, host-side Cosign
   verification, OWASP ZAP, and production promotion are Milestone 5.
4. **Classic PAT expiry:** rotate `GHCR_TOKEN` before it expires. Update Travis
   and re-run a `main` build.
5. **Local token copy:** `deploy/.env` contains a local `GHCR_TOKEN` used for
   the Docker login check. It is ignored by Git, but it should be protected or
   removed if not needed locally.
6. **M3 transaction gap remains:** audit writes and domain writes are still not
   one transaction in the sensitive services.

## 6. Operational notes

### Required Travis secrets

| Name | Purpose |
| --- | --- |
| `GHCR_USER` | GHCR account name (`ridhomul`) |
| `GHCR_TOKEN` | Classic PAT with `write:packages` and `read:packages` |
| `COSIGN_PRIVATE_KEY_B64` | Base64 of the encrypted Cosign private key |
| `COSIGN_PASSWORD` | Password protecting the Cosign private key |

### Verify a published image

```bash
cosign verify \
  --key deploy/cosign.pub \
  --insecure-ignore-tlog \
  ghcr.io/ridhomul/bobola/player:33cc366b12297c4391b0d2c74b452f00530a3789

cosign download sbom \
  ghcr.io/ridhomul/bobola/player:33cc366b12297c4391b0d2c74b452f00530a3789
```

### Key rotation

1. Generate a new key pair outside the repository.
2. Replace `deploy/cosign.pub`.
3. Update `COSIGN_PRIVATE_KEY_B64` and `COSIGN_PASSWORD` in Travis.
4. Re-run a `main` build.
5. Keep the old public key if older images must remain verifiable.

### Local frontend

The canonical local Compose frontend is **http://127.0.0.1:8091**. The committed
defaults and docs use `FRONTEND_PORT=8091`; port 8090 is not used by the
Compose stack.

## 7. Next milestone

Milestone 5: Ubuntu deployment setup, Docker Compose staging, pull-based
deployment, Cosign verification on the host, OWASP ZAP baseline, and the
production release workflow. Do not deploy from a pull request or rebuild an
image that has not passed the pipeline.
