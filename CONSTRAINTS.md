# Constraints

Last reviewed: 2026-11-10 for Milestone 4
Status: floor plus enforced CI security gates. The Milestone 1 Go/Angular
skeleton, local Compose baseline, and Milestone 4 Travis pipeline exist. No
numeric coverage, latency, availability, or bundle-size target has been
approved; those stay `[VERIFY]`.

## Floor (always enforced, no setup required)

-   No new suppression comments without an approved exception: `//nolint`,
    `eslint-disable`, `@ts-ignore`, `# noqa`, `istanbul ignore`, `nosemgrep`,
    `gitleaks:allow`.
-   No unimplemented stubs: `panic("not implemented")`,
    `throw new Error("Not implemented")`, empty `catch {}`, handlers that return
    success without doing the work.
-   No skipped or deleted tests without a reason in the commit message.
-   No secrets, tokens, keys, passwords, or real club, medical, or contract data
    in source, fixtures, tests, logs, screenshots, or commits. Real player
    identity data is permitted in staging and production only, per
    [ADR-0018](docs/adr/0018-real-player-data-import-and-demo.md); it is never
    committed, seeded, or used in tests, and the local development stack stays
    synthetic.
-   Backend authorization is deny-by-default. Medical and contract data are
    reachable only through explicitly permitted, audited paths.
-   This file does not get weakened to make a change pass. Lowering a threshold,
    adding an exception, or removing a check is a reviewable change, not a fix.

## Enforced CI security gates

These gates fail the Travis pipeline; they are not advisory. Versions, thresholds,
and the PR-versus-`main` behavior are documented in
[docs/ci-security-pipeline.md](docs/ci-security-pipeline.md).

| Gate | Rule | Checked by | Runs at |
| ---- | ---- | ---------- | ------- |
| Secrets | Any finding in the full Git history fails | Gitleaks `v8.30.1` | `security` stage |
| SAST | Any Go, TypeScript, or OWASP Top Ten finding fails | Semgrep `1.183.0` | `security` stage |
| Dependencies (Go) | Any reachable vulnerability fails | `govulncheck v1.10.0` per module | `security` stage |
| Dependencies (npm) | Any `high` or `critical` advisory with a fix fails | `npm audit --audit-level=high` | `security` stage |
| Dockerfile | Any `MEDIUM`+ misconfiguration fails | Trivy `0.76.2` `dockerfile` ruleset | `security` stage |
| Compose invariants | Segmentation, loopback-only publishing, no privilege escalation | `tools/ci/iac-check.sh` | `security` stage |
| Image vulnerabilities | Any fixable `HIGH` or `CRITICAL` vulnerability fails | Trivy `0.76.2` with `--ignore-unfixed --exit-code 1` | `images` stage |
| Image signature | The pushed image must verify against the public key | Cosign `v3.1.4` | `images` stage on `main` |

## Enforced with numbers

None yet. Every row must name the command that produces the verdict; a number
without a runnable check is an aspiration, not a constraint.

| Dimension | Rule | Checked by | Runs at |
| --------- | ---- | ---------- | ------- |
| (none yet) | — | — | — |

## Pending dimensions

Targets that are not yet approved. Unknowns stay `[VERIFY]`; `AGENTS.md` §13
forbids inventing numbers.

| Dimension | Intended check | State |
| --------- | -------------- | ----- |
| Go build | `for module in services/*/go.mod; do (cd "$(dirname "$module")" && go build ./...); done` | Available |
| Go tests | `for module in services/*/go.mod; do (cd "$(dirname "$module")" && go test ./...); done` | Available |
| Go lint | `golangci-lint run` | `[VERIFY]` tool not selected |
| Go coverage | `go test -cover ./...` per module | `[VERIFY]` threshold not set |
| Angular lint | `cd frontend && npm run lint` | Available |
| Angular tests | `cd frontend && npm run test -- --watch=false` | Available with Vitest |
| Angular build | `cd frontend && npm run build` | Available |
| Compose configuration | `cd deploy && docker compose config` | Available |
| Stack health | `cd deploy && ./smoke.sh` | Available on a running stack |
| Secrets | `gitleaks git . --redact --no-banner` | Enforced in Travis (Milestone 4) |
| SAST | Semgrep Go, TypeScript, and OWASP Top Ten rules | Enforced in Travis (Milestone 4) |
| Dependencies (Go) | `tools/ci/sca.sh go` | Enforced in Travis (`security` stage) |
| Dependencies (npm) | `tools/ci/sca.sh npm` | Enforced in Travis (`security` stage) |
| Dockerfile | `tools/ci/iac-check.sh dockerfile` | Enforced in Travis (`security` stage) |
| Compose invariants | `tools/ci/iac-check.sh compose` | Enforced in Travis (`security` stage) |
| Host posture | `tools/ci/host-posture.sh` | Run on the host; see [host-hardening](docs/operations/host-hardening.md) |
| Dependencies and images | Trivy `HIGH,CRITICAL` with `--ignore-unfixed` | Enforced in Travis (Milestone 4) |
| Image signature | `cosign verify --key ... --insecure-ignore-tlog` | Enforced for published images (Milestone 4) |
| Accessibility | axe-core or equivalent | `[VERIFY]` tool not selected |
| Performance | Go benchmarks, Angular build budgets, browser traces | `[VERIFY]` targets set after capacity and load testing |

## Measured, not yet enforced

| Metric | Today | Direction |
| ------ | ----- | --------- |
| (none yet) | — | — |

## Exceptions

| ID | Rule | Path | Reason | Owner | Expires |
| -- | ---- | ---- | ------ | ----- | ------- |
| — | — | — | — | — | — |

## Notes

-   Numeric targets for coverage, latency, availability, and bundle size are not
    defined by the PRD. Per `AGENTS.md` §13 they are established after capacity
    and load testing; until then they stay `[VERIFY]`.
-   A row moves from "Pending dimensions" to "Enforced with numbers" only when
    an approved threshold exists and the named command fails the build or
    pipeline. Recording a command is not the same as enforcing a number.
-   The floor-guard reference shipped with `constraint-driven-development` is
    not installed: the repository now has Go and Angular toolchains but still
    has no `scripts/` directory. Adopt it when the project owner approves.
-   Milestone 1 records idle measurements in
    [docs/operations/host-sizing.md](docs/operations/host-sizing.md); they are
    observations, not sizing or performance targets.
