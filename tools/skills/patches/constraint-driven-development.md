> **Project rule.** Write `CONSTRAINTS.md` at the repository root and add the
> required line to `AGENTS.md` only (there is no `CLAUDE.md`). Adapt the tool
> table to this stack: Go (`go test -cover`, `golangci-lint`, `govulncheck`),
> Angular (`npm run lint`, `npm run test`, `npm run build` once scaffolded), and
> the Gitleaks/Semgrep/Trivy controls from `AGENTS.md` §11. Do not invent
> thresholds: `AGENTS.md` §13 says performance and availability targets are
> established after capacity and load testing, and the PRD has no numeric
> coverage/performance bar. Record unknown numbers as `[VERIFY]` or "not yet
> measured" — never pick a default and present it as approved. Enforced checks
> must be runnable in Travis and must not disable linters or skip tests.
