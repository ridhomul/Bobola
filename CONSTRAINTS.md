# Constraints

Last reviewed: 2026-11-03 by project owner
Status: floor-only. The application skeleton does not exist yet, so no numeric
constraint can be measured or enforced.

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
| Go build | `go build ./...` | `[VERIFY]` once services exist |
| Go tests | `go test ./...` | `[VERIFY]` |
| Go lint | `golangci-lint run` | `[VERIFY]` tool not selected |
| Go coverage | `go test -cover ./...` | `[VERIFY]` threshold not set |
| Angular lint | `npm run lint` | `[VERIFY]` once frontend scaffolded |
| Angular tests | `npm run test -- --watch=false` | `[VERIFY]` runner not chosen |
| Angular build | `npm run build` | `[VERIFY]` |
| Secrets | `gitleaks dir . --redact --no-banner` | required by `AGENTS.md` §11 |
| SAST | Semgrep (Go and TypeScript rules) | required by `AGENTS.md` §11 |
| Dependencies and images | Trivy with configured severity threshold | required by `AGENTS.md` §11 |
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
-   The floor-guard reference shipped with `constraint-driven-development` is not
    installed: the repository has no `scripts/` directory or language toolchain
    yet. Adopt it when the skeleton exists and after approval.
