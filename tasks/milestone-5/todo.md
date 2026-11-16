# Milestone 5 Task Checklist

Detailed, verifiable tasks for [plan.md](plan.md). Check an item only after
the command or manual check has actually been run.

## M5-1 — Pull-based Compose stack

- [ ] Add a Compose override that sets `image:` for every built service.
- [ ] The five services and the frontend use their published image.
- [ ] The five migrate jobs use the same image as their service, with the
      migrate entrypoint.
- [ ] `docker compose config` is valid with and without the override.
- [ ] `docker compose pull` resolves all six published images.
- [ ] `docker compose up --no-build` starts the pulled images.
- [ ] `docker compose build` still builds locally.

**Verification:**
- [ ] `docker compose -f compose.yaml -f compose.staging.yaml config`
- [ ] `docker compose -f compose.yaml -f compose.staging.yaml config --images`
- [ ] `docker compose -f compose.yaml -f compose.staging.yaml pull`
- [ ] `docker compose -f compose.yaml -f compose.staging.yaml up -d --no-build`
- [ ] `deploy/smoke.sh` passes against the pulled stack

## M5-2 — Host-side Cosign verification

- [ ] A script verifies every image for a SHA against `deploy/cosign.pub`.
- [ ] It resolves each image to its digest and verifies that digest.
- [ ] It fails closed on a missing variable, a missing image, or a failed
      verification.
- [ ] It prints no credential.
- [ ] It uses the pinned Cosign container.

**Verification:**
- [ ] The script verifies the images published for `e58c0a5`.
- [ ] The script fails on a SHA with no published images.
- [ ] The script fails when the public key does not match the image.

## M5-3 — Deploy script and host layout

- [ ] A deploy script verifies, pulls, starts, waits for health, and smoke
      tests.
- [ ] The host keeps a release directory per SHA.
- [ ] The environment file lives outside the release directory.
- [ ] The deploy records the SHA, the digests, and the smoke result.

**Verification:**
- [ ] The deploy script runs against the host for a published SHA.
- [ ] A rerun with the same SHA is idempotent.
- [ ] The recorded digests match the published manifests.

## M5-4 — Deploy access and CI wiring

- [ ] A `deploy` account exists on the host and is in `AllowUsers`.
- [ ] The CI public key is restricted with a `from=` clause.
- [ ] CI holds a read-only GHCR credential.
- [ ] The Travis deploy stage deploys staging on a push to `main`.
- [ ] A release tag deploys production after a recorded approval.
- [ ] The deploy key is a Travis secure variable only.

**Verification:**
- [ ] A push to `main` deploys staging and the smoke checks pass.
- [ ] The deploy user cannot read the application secrets.
- [ ] No credential appears in a build log.

## M5-5 — Staging environment

- [ ] The staging environment file is provisioned on the host.
- [ ] `CLERK_AUTHORIZED_PARTIES` matches the origin the browser uses.
- [ ] The exposure decision is recorded.
- [ ] The first staging deploy succeeds and the smoke checks pass.

**Verification:**
- [ ] A signed-in request from the deployed origin returns 200.
- [ ] A request from an origin that is not allowed returns 401.
- [ ] `deploy/smoke.sh` passes on the host.

## M5-6 — OWASP ZAP baseline

- [ ] A passive baseline scan runs against the staging URL.
- [ ] The report is retained as a build artifact.
- [ ] An unresolved critical or high finding fails the release.
- [ ] The scan cannot reach production.

**Verification:**
- [ ] The scan produces a report against staging.
- [ ] The report is retained with the build.
- [ ] The target is verified as staging before the scan runs.

## M5-7 — Production release workflow

- [ ] A release tag promotes the staging-tested digest.
- [ ] The owner approval is recorded.
- [ ] The post-deployment health checks and the smoke checks pass.
- [ ] The rollback path is verified by redeploying the previous SHA.

**Verification:**
- [ ] The promoted digest equals the digest staging tested.
- [ ] A rollback redeploys the previous SHA and the stack is healthy.

## M5-8 — Backup and restore

- [ ] The backup procedure is verified on the host.
- [ ] A restore into a scratch database leaves the running stack untouched.
- [ ] The measured backup size is recorded against the 29 GB root disk.

**Verification:**
- [ ] A backup completes and its size is recorded.
- [ ] A restore succeeds into a scratch database.

## Evidence log

| Date | Check | Result |
| --- | --- | --- |
| 2026-11-17 | Host reachability | `bobola` at `70.153.141.126`, Ubuntu 24.04.5 LTS, Docker 29.9.3, Compose v5.7.0 |
| 2026-11-17 | Host state | No containers, no Compose project, 26 GB free, UFW active with only 22/tcp open |
| 2026-11-17 | Published image contents | The service image carries both `server` and `migrate` |
| 2026-11-17 | Compose override behaviour | `image:` plus `build:` resolves to the pulled image under `--no-build` |
