# Constraints

Last reviewed: 2026-11-03 by project owner
Status: floor-only. The Milestone 1 Go/Angular skeleton and local Compose
baseline exist, but no numeric constraint has been approved. The rows below
name the commands that already run; they do not claim an enforced threshold.

## Floor (always enforced, no setup required)

-   No new suppression comments without an approved exception: `//nolint`,
    `eslint-disable`, `@ts-ignore`, `# noqa`, `istanbul ignore`, `nosemgrep`,
    `gitleaks:allow`.
-   No unimplemented stubs: `panic("not implemented")`,
    `throw new Error("Not implemented")`, empty `catch {}`, handlers that return
    success without doing the work.
-   No skipped or deleted tests without a reason in the commit message.
-   No secrets, tokens, keys, passwords, or real club, medical, or contract data
    in source, fixtures, tests, logs, screenshots, or commits.
-   Backend authorization is deny-by-default. Medical and contract data are
    reachable only through explicitly permitted, audited paths.
-   This file does not get weakened to make a change pass. Lowering a threshold,
    adding an exception, or removing a check is a reviewable change, not a fix.

## Enforced with numbers

None yet. Every row must name the command that produces the verdict; a number
without a runnable check is an aspiration, not a constraint.

| Dimension | Rule | Checked by | Runs at |
| --------- | ---- | ---------- | ------- |
| (none yet) | — | — | — |

## Pending dimensions

Targets and tooling to confirm once the Go/Angular skeleton and Travis pipeline
exist. Unknowns stay `[VERIFY]`; `AGENTS.md` §13 forbids inventing numbers.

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
| Secrets | `gitleaks dir . --redact --no-banner` | Required by `AGENTS.md` §11; not installed |
| SAST | Semgrep (Go and TypeScript rules) | Required by `AGENTS.md` §11; Milestone 4 |
| Dependencies and images | Trivy with configured severity threshold | Required by `AGENTS.md` §11; Milestone 4 |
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
