> **Project rule.** `docs/PRD.md` is the product source of truth; do not duplicate
> or reinterpret it. Record material architecture decisions (database ownership,
> API versioning, inter-service communication, permission policy) as ADRs only
> when the repository adopts them — `AGENTS.md` §15 permits ADRs but none exist
> yet. Update documentation whenever behavior, contracts, schema, environment
> variables, Compose services or CI stages change. Never put secrets or real club
> data in docs.
