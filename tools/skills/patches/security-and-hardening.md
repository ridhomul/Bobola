> **Project rule.** Follow `AGENTS.md` §8 and §6.4–§6.5: Clerk/OIDC
> authentication, backend-enforced RBAC, deny by default; unresolved asterisked
> permissions stay denied. Medical and contract data are sensitive: audit access,
> never log it, use synthetic data in development and tests, and keep it out of
> general player endpoints. Never log passwords, tokens, keys, medical notes or
> salary. CI scanners are Gitleaks, Semgrep, Trivy, Syft and Cosign as specified
> in §11 — do not substitute or bypass them.
