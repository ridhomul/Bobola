> **Project rule.** GitHub monorepo, Travis CI checks, GHCR images keyed by the
> Git commit SHA. Follow the repository's existing commit and PR conventions when
> they exist; do not rewrite history on `main` or force-push shared branches.
> Never commit secrets, tokens, keys or production/medical data. Deployment
> promotion uses the same immutable image artifact that passed staging
> (`AGENTS.md` §11).
