# ADR-0017: Continuous integration moves from Travis CI to GitHub Actions

- **Status:** Accepted
- **Date:** 2026-11-23
- **Supersedes in part:** `AGENTS.md` §4 (CI/CD row), §11 ("The CI/CD platform
  is Travis CI"), §19 (CI/CD skill scope)
- **Extends:** [0010](0010-migrations.md)

## Context

Milestones 1 to 5 built the delivery pipeline on Travis CI: seven jobs covering
Go verification, migrations and integration tests, the frontend, Gitleaks,
Semgrep, image build with Trivy/Syft/GHCR/Cosign, staging deploy, and
production promotion.

On 2026-11-19 the Travis CI plan expired. It was a GitHub Student Developer
Pack allowance on the account `ridhomul`:

| Date | Event |
| --- | --- |
| 2026-11-17 03:03 | Build #136 ran — the last build before expiry |
| 2026-11-19 | The plan expired |
| 2026-11-23 | `3d7c7b1` and tag `v0.5.1` produced no build at all |

Travis does not create builds without an active plan, so the failure was a
missing trigger rather than a failing stage. No commit since 2026-11-17 was
verified, staging stopped deploying, tags stopped promoting, and pull requests
could not merge because branch protection still required the
`Travis CI - Pull Request` status.

Renewal is not self-service. Travis documents that a student plan "might not be
assigned automatically" and directs users to email support. Reassignment is
therefore a support queue with no committed turnaround.

Alternatives were evaluated and rejected:

- **Travis CI Enterprise (self-hosted).** Requires a Kubernetes cluster, which
  `AGENTS.md` §10 excludes explicitly, and its documented minimum is 4 vCPU and
  8 GB RAM for core services alone. The deployment host has 2 vCPU and 7.7 GB
  and already runs 16 containers. It is also a licensed commercial product, not
  a recovery path for a student allowance.
- **Promoting a third-party account to repository admin so its Travis plan
  could build this repository.** GitHub refused the role change with
  `Cannot assign ... permission of admin`, which its documentation attributes
  to an organisation base-permission ceiling. The route also required granting
  a third party admin on a private repository holding medical and contract
  domain data, and would have widened who can reach production.
- **Transferring the repository to another account.** Changes the image
  namespace, which invalidates existing rollback targets under
  `ghcr.io/ridhomul/bobola`, and moves administrative ownership of the
  repository away from the owner who is required to approve production
  releases.
- **Deploying by hand from a workstation.** Skips every security gate, which
  `AGENTS.md` §11 forbids.

## Decision

Continuous integration runs on **GitHub Actions**. Travis CI is retired.

The pipeline keeps its existing shape and its existing scripts. The seven
Travis jobs map one-to-one onto GitHub Actions jobs, in the same order, with
the same gates and the same failure conditions:

| Job | Trigger | Publishes | Deploys |
| --- | --- | --- | --- |
| Go services | every push and pull request | no | no |
| Migrations and integration | every push and pull request | no | no |
| Frontend | every push and pull request | no | no |
| Gitleaks | every push and pull request | no | no |
| Semgrep SAST | every push and pull request | no | no |
| Images, Trivy, Syft, GHCR, Cosign | every push and pull request | `main` only | no |
| Deploy staging | push to `main` | no | staging |
| Promote to production | annotated `v*` tag | no | production |

`tools/ci/images.sh`, `tools/ci/deploy-stage.sh`, and
`tools/ci/deploy-prod.sh` are unchanged. They are plain shell over the Docker
CLI and already accept their inputs from the environment.

The gates stay as they are. The Trivy threshold, the Semgrep rulesets, the
Cosign key, and the `Approved-by:` requirement in the annotated release tag all
carry over unchanged. This decision changes the runner, not the standard.

### What improves

- **No expiry cliff.** The pipeline is tied to the repository's own GitHub
  access, not to a separately billed vendor subscription on a personal account.
- **Registry credentials narrow.** Publishing uses `GITHUB_TOKEN`, scoped to
  this repository and expiring with each job, instead of a long-lived classic
  PAT held as a secret.
- **Third-party actions are pinned to commit SHAs**, not version tags. A tag
  such as `v4` is mutable, so whoever controls the upstream action could change
  what executes here, and the images job runs with `packages: write`. Semgrep
  enforces this with `github-actions-mutable-action-tag`, and it blocked the
  first Actions run on twelve unpinned uses before they were fixed.
- **Production approval can be enforced at deploy time** by a protected
  environment with required reviewers, in addition to the tag rule.

## Consequences

- `AGENTS.md` §4, §11, and §19 are amended: the CI/CD platform is GitHub
  Actions, and the `ci-cd-and-automation` skill scope covers GitHub Actions,
  GHCR, and Docker Compose.
- The required status check in branch protection must change from
  `Travis CI - Pull Request` to the Actions check names. Until it does, pull
  requests cannot merge.
- Nine secrets must be provisioned as GitHub Actions secrets:
  `GHCR_USER`, `GHCR_TOKEN`, `COSIGN_PRIVATE_KEY_B64`, `COSIGN_PASSWORD`,
  `DEPLOY_SSH_KEY_B64`, `DEPLOY_HOST`, `DEPLOY_USER`, `DEPLOY_KNOWN_HOSTS`,
  and `COSIGN_IMAGE` where overridden.
- `.travis.yml` is retained until one full green Actions run confirms parity,
  then deleted in a follow-up commit. Keeping it longer would leave two
  pipeline definitions to drift apart.
- Travis build history is not migrated. It remains readable in Travis for as
  long as the account retains it, and is not authoritative after this decision.
- The free tier allows 2000 minutes per month for private repositories. The
  pipeline consumes roughly 20 minutes per push, which is well inside that
  allowance, but the figure is a real constraint and must be watched.

## Alternatives considered

- **Renewing the student allowance.** Cheapest if it succeeds, and it was
  attempted first. It remains the fallback if Actions proves unworkable, but it
  does not remove the dependency that caused this outage.
- **A paid Travis plan.** Also works, and requires no migration. Rejected
  because it pays to preserve the expiry risk rather than remove it.

## Compliance

This decision does not lower any gate. Per `AGENTS.md` §11, a failed security
gate is still not bypassed by editing the pipeline. If Actions cannot reproduce
a Travis verdict, that is a defect to fix before cutover, not a threshold to
relax.
