> **Project rule.** Backend tests are Go (`go test ./...`); frontend tests use the
> Angular test setup once the app is scaffolded (runner TBD — `[VERIFY]`). Do not
> add Jest/Vitest/Playwright or other frameworks without approval. Test success,
> invalid input, missing resources, and authorization boundaries; for medical and
> contract data, explicitly test that unauthorized roles cannot read or mutate
> records (`AGENTS.md` §13). Use synthetic data only.
