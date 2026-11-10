# Milestone 4 Task Checklist

Detailed, verifiable tasks for [plan.md](plan.md). Check an item only after
the command or manual check has actually been run.

## Task 1: Pipeline stages

- [x] `.travis.yml` declares `verify`, `security`, and `images` stages.
- [x] The existing Go, integration, and frontend verification jobs remain.
- [x] `git.depth: false` gives Gitleaks the full history.
- [x] Pull-request builds cannot publish.
- [x] `main` builds publish only after all scans pass.

**Verification:**
- [x] `travis lint .travis.yml` reports `valid`.
- [x] `python3 -c "import yaml; yaml.safe_load(open('.travis.yml'))"` succeeds.

## Task 2: Secret and static analysis gates

- [x] Gitleaks `v8.30.1` scans `git .` with `--redact`.
- [x] A local full-history scan reports no leaks.
- [x] Semgrep `1.183.0` runs `p/golang`, `p/typescript`, and
      `p/owasp-top-ten` with `--error` and metrics disabled.
- [x] The Nginx `Host` header finding is fixed with `$proxy_host`.
- [x] A local Semgrep scan reports zero findings.
- [x] No `nosemgrep` or Gitleaks allowlist was added.

**Verification:**
- [x] `docker run --rm -v "$PWD:/repo" -w /repo ghcr.io/gitleaks/gitleaks:v8.30.1 git . --redact --no-banner`
- [x] `docker run --rm -v "$PWD:/src" -w /src semgrep/semgrep:1.183.0 semgrep scan ...`
- [ ] CI runs both jobs green.

## Task 3: Image build and scan script

- [x] `tools/ci/images.sh` builds the frontend and five services.
- [x] Trivy `0.76.2` blocks `HIGH,CRITICAL` fixable vulnerabilities.
- [x] Trivy uses `--ignore-unfixed` and the vulnerability scanner only.
- [x] Syft `v1.57.1` writes SPDX JSON SBOMs to `.ci/sbom/`.
- [x] `.ci/`, `cosign.key`, and `cosign.key.b64` are ignored.
- [x] All six images pass the local scan-only pipeline.
- [x] All six SPDX SBOMs are valid JSON.

**Verification:**
- [x] `PUBLISH=0 tools/ci/images.sh`
- [x] `jq -e '.spdxVersion == "SPDX-2.3"' .ci/sbom/*.spdx.json`

## Task 4: Publishing and signing

- [x] `PUBLISH=1` requires `GHCR_USER`, `GHCR_TOKEN`,
      `COSIGN_PRIVATE_KEY_B64`, and `COSIGN_PASSWORD`.
- [x] Images are tagged `ghcr.io/ridhomul/bobola/<name>:<sha>`.
- [x] The SBOM is attached with `cosign attach sbom --type spdx`.
- [x] Cosign signs with the pinned container and a committed no-tlog signing
      config.
- [x] Cosign verifies with the public key before the job succeeds.
- [x] The private key is removed by the exit trap.
- [x] Cosign secrets and `GHCR_USER` are provisioned in Travis.
- [x] `deploy/cosign.pub` is committed and matches the configured signing key.
- [ ] `GHCR_TOKEN` is provisioned by the repository owner.
- [ ] A real `main` publish pushes, attaches, signs, and verifies all images.

**Verification:**
- [ ] `cosign verify --key cosign.pub --insecure-ignore-tlog <image>`
- [ ] `cosign download sbom <image>` returns SPDX JSON.
- [ ] `docker pull <image>` succeeds with a read-only credential.

## Task 5: Documentation and constraints

- [x] [plan.md](plan.md) records scope, design, versions, and risks.
- [x] [todo.md](todo.md) records the checklist.
- [x] A pipeline document records versions, thresholds, secrets, SBOM
      retention, promotion, and PR-vs-main behavior.
- [x] `CONSTRAINTS.md` marks the implemented gates as available or enforced.
- [x] `docs/development.md` no longer claims security gates are missing.

## Task 6: Validation and delivery

- [x] `tools/ci/images.sh` passes `bash -n`.
- [x] `travis lint .travis.yml` reports `valid`.
- [x] The full local scan-only image pipeline passes.
- [x] The Milestone 4 commit contains only intended files.
- [ ] The pull request runs all stages green.
- [ ] `main` publishes signed images after merge.
- [ ] The handoff records actual results and remaining risks.

## Evidence log

| Date | Check | Result |
| --- | --- | --- |
| 2026-11-10 | Gitleaks full history (66 commits) | No leaks |
| 2026-11-10 | Semgrep local scan | 0 findings after Nginx fix |
| 2026-11-10 | Trivy local images (`HIGH,CRITICAL`, ignore unfixed) | Clean for six images |
| 2026-11-10 | Syft Player SBOM | SPDX 2.3 JSON generated |
| 2026-11-10 | `travis lint` | Valid |
| 2026-11-10 | `bash -n tools/ci/images.sh` | Valid |
| 2026-11-10 | Full scan-only image pipeline | Six images built, Trivy clean, six SPDX 2.3 SBOMs |
| 2026-11-10 | `travis lint .travis.yml` | Valid |
