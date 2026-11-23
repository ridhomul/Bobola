# Production release process

- **Status:** Approved
- **Owner:** project owner
- **Approved:** 2026-11-03

## Trigger

Production deploys only from a release tag, after the same immutable image has
passed staging. Pull requests never deploy. Pushes to `main` deploy staging
only.

## Approval

The project owner approves each production release and records the approval in
an annotated release tag:

```text
Approved-by: <owner>
```

Tag creation for `v*` is restricted to the owner by a GitHub tag protection
rule, so the tag is both the approval record and the deployment trigger. The
production stage refuses a lightweight tag or a tag without that line. There is
no second approver in the initial single-owner setup.

## Required evidence

- [ ] The CI pipeline is green on the release commit.
- [ ] Gitleaks and Semgrep meet the configured blocking policy.
- [ ] Go and Angular tests pass.
- [ ] Frontend and all five service images build.
- [ ] Trivy meets the configured severity threshold.
- [ ] Syft SBOM is attached as a build artifact.
- [ ] Cosign signature is present and verified.
- [ ] The staging-tested image digest is the image being promoted.
- [ ] Staging deployment is healthy and post-deployment checks pass.
- [ ] OWASP ZAP passive baseline report is reviewed; no unresolved critical or
      high finding.
- [ ] A rollback target (previous SHA-tagged image) is identified.
- [ ] Release notes or changelog are written.
- [ ] Owner approval is recorded.

## Promotion

Do not rebuild for production. Promote the same immutable image artifact that
passed staging. Tag images with the Git commit SHA; do not rely on `latest`.

## Deployment

1. Verify the Cosign signature before deployment.
2. Deploy with Docker Compose using the production configuration.
3. Run post-deployment health checks.
4. Confirm New Relic is receiving metrics and logs. **This step depends on
   Milestone 6.** No New Relic integration exists yet, so it cannot be
   satisfied by the Milestone 5 production path. It becomes a release
   requirement once M6 lands.
5. Record the deployed SHA and result.

## Rollback

Redeploy the previous SHA-tagged image with Docker Compose, verify health, and
record the rollback reason. Rollback procedures must be tested before they are
needed.

## Exceptions

Any skipped gate requires an explicit, documented exception approved by the
project owner. A failed security gate is not bypassed by editing the pipeline.

## Secrets

Registry, SSH, signing, and New Relic credentials live in GitHub Actions
secrets or the approved secret store. They are never committed, logged, or
baked into an image.
