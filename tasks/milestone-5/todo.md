# Milestone 5 Task Checklist

Detailed, verifiable tasks for [plan.md](plan.md). Check an item only after
the command or manual check has actually been run.

## M5-1 — Pull-based Compose stack

- [x] Add a Compose overlay that sets `image:` for every built service.
- [x] The five services and the frontend use their published image.
- [x] The five migrate jobs use the same image as their service, with the
      migrate entrypoint.
- [x] The overlay removes every `build:` block, so a host pulls and cannot
      compile.
- [x] `docker compose config` is valid with and without the override.
- [x] `docker compose pull` resolves all six published images.
- [x] `docker compose up --no-build` starts the pulled images.
- [x] `docker compose build` still builds locally.

**Verification:**
- [x] `docker compose -f compose.yaml -f compose.deploy.yaml config`
- [x] `docker compose -f compose.yaml -f compose.deploy.yaml config --images`
- [x] `docker compose -f compose.yaml -f compose.deploy.yaml pull`
- [x] `docker compose -f compose.yaml -f compose.deploy.yaml up -d --no-build`
- [x] `deploy/smoke.sh` passes against the pulled stack

## M5-2 — Host-side Cosign verification

- [x] A script verifies every image for a SHA against `deploy/cosign.pub`.
- [x] It resolves each image to its digest and verifies that digest.
- [x] It fails closed on a missing variable, a missing image, or a failed
      verification.
- [x] It prints no credential.
- [x] It uses the pinned Cosign container.

**Verification:**
- [x] The script verifies the images published for `e58c0a5`.
- [x] The script fails on a SHA with no published images.
- [x] The script fails when the public key does not match the image.

## M5-3 — Deploy script and host layout

- [x] A deploy script verifies, pulls, starts, waits for health, and smoke
      tests.
- [x] The host keeps a release directory per SHA.
- [x] The environment file lives outside the release directory.
- [x] The deploy records the SHA, the digests, and the smoke result.

**Verification:**
- [x] The deploy script runs against the host for a published SHA.
- [x] The recorded digests match the published manifests.

## M5-4 — Deploy access and CI wiring

- [x] A `deploy` account exists on the host and is in `AllowUsers`.
- [x] The CI key is restricted to two forced commands. A key stolen from a
      build log can only run `deploy <sha>` or `reports <sha>` through the
      deploy wrapper.
- [x] The host holds its own GHCR credential, so CI carries no registry secret.
      It is not read-only yet; that is an owner action listed in the handoff.
- [x] The Travis deploy stage deploys staging on a push to `main`.
- [x] A release tag deploys production after a recorded approval.
- [x] The deploy key is a Travis secure variable only.

**Verification:**
- [x] The forced command rejects any command other than `deploy <sha>` or
      `reports <sha>`.
- [x] The deploy user cannot read the administrator's files.
- [x] A push to `main` deploys staging and the smoke checks pass.
- [x] No credential appears in a build log. The deploy scripts echo only
      fixed strings; a captured host deploy output was scanned and held no
      credential. The Travis log API was unavailable on the tag build, so this
      rests on the script review and the captured output, not a fresh log read.

## M5-5 — Staging environment

- [x] The staging environment file is provisioned on the host with its own
      generated secrets.
- [x] `CLERK_AUTHORIZED_PARTIES` matches the origin the browser uses.
- [x] The exposure decision is recorded: loopback only, reached through an SSH
      tunnel, with public exposure deferred to the post-M5 Cloudflare edge
      (plan.md open decisions, ADR-0016).
- [x] The first staging deploy succeeds and the smoke checks pass.

**Verification:**
- [ ] A signed-in request from the deployed origin returns 200.
- [ ] A request from an origin that is not allowed returns 401.
- [x] `deploy/smoke.sh` passes on the host.

## M5-6 — OWASP ZAP baseline

- [x] A passive baseline scan runs against the staging URL.
- [x] The report is retained as a build artifact.
- [x] An unresolved critical or high finding fails the release.
- [x] The scan cannot reach production.

**Verification:**
- [x] The scan produces a report against staging.
- [x] The report is retained with the build.
- [x] The target is verified as staging before the scan runs.

## M5-7 — Production release workflow

- [x] A release tag promotes the staging-tested digest.
- [x] The owner approval is recorded.
- [x] The post-deployment health checks and the smoke checks pass.
- [x] The rollback path is verified by redeploying the previous SHA.

**Verification:**
- [x] The promoted digest equals the digest staging tested.
- [x] A rollback redeploys the previous SHA and the stack is healthy.

## M5-8 — Backup and restore

- [x] The backup procedure is verified on the host.
- [x] A restore into a scratch database leaves the running stack untouched.
- [x] The measured backup size is recorded against the 29 GB root disk
      (72 KB encrypted for staging's synthetic data; 20 GB free).

**Verification:**
- [x] A backup completes and its size is recorded.
- [x] A restore succeeds into a scratch database.

## Evidence log

| Date | Check | Result |
| --- | --- | --- |
| 2026-11-17 | Host reachability | `bobola` at `70.153.141.126`, Ubuntu 24.04.5 LTS, Docker 29.9.3, Compose v5.7.0 |
| 2026-11-17 | Host state | No containers, no Compose project, 26 GB free, UFW active with only 22/tcp open |
| 2026-11-17 | Published image contents | The service image carries both `server` and `migrate` |
| 2026-11-17 | Compose override behaviour | `image:` plus `build:` resolves to the pulled image under `--no-build` |
| 2026-11-17 | Signature verification | Six images for `e58c0a5` verified against their digests; a wrong key and an unknown SHA both fail closed |
| 2026-11-17 | Local deploy rehearsal | Six images pulled, stack started, all smoke checks passed, recorded digests match the published manifests |
| 2026-11-17 | Host deploy account | `deploy` created, added to `AllowUsers`, key restricted to the forced command |
| 2026-11-17 | First staging deploy | Six verified images pulled on the host, every container healthy, all smoke checks passed |
| 2026-11-17 | Travis main build | Published the six images, verified every signature on the host, deployed, and ran the passive scan with no high-risk finding |
| 2026-11-17 | Scan report retrieval | The reports came back over their own SSH channel and were extracted intact: valid ZAP JSON with 7 findings, no high risk |
| 2026-11-17 | Release tag | Annotated `v0.5.0` with `Approved-by:`; ruleset `protect release tags` restricts `v*` creation, update and deletion to the admin role |
| 2026-11-17 | Tag promotion | Build #135 promoted `5f01177` to production through the tag path; digests matched staging and the smoke checks passed |
| 2026-11-17 | Rollback drill | Promoted `8991085` back to production and then restored `5f01177`; both passed smoke and staging stayed untouched |
| 2026-11-17 | Cloudflare edge | `staging.bobola.tech` served 200 through Cloudflare, the origin IP timed out, `/config.json` was not cached, and the access log recorded the real client IP |
| 2026-11-17 | Production promotion drill | `6566413` promoted to `fcos-prod`: eight healthy containers on 8092, separate volumes and networks, digests matched staging, frontend 200 and unauthenticated API 401 |
| 2026-11-17 | Promotion guards | The host refused a SHA staging never deployed and a malformed SHA; `deploy.sh` refused a production run with the `fcos` project |
| 2026-11-17 | Encrypted backup | Staging backup produced 7 age artifacts plus checksums and a row-count manifest, 72 KB total |
| 2026-11-17 | Restore verification | All five databases restored into a disposable container; recorded row counts matched and the running stack was untouched |
| 2026-11-17 | Green `main` pipeline | Builds #124 and #128 passed every job; the host runs the current `main` SHA with all six containers healthy, the smoke checks passing, and the reports retrieved |
