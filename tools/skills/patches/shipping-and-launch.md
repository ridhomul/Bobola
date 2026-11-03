> **Project rule.** Deployment is Docker Compose on an Ubuntu Server 24.04 LTS
> home lab, promoted through staging to production as immutable SHA-tagged GHCR
> images. Do not propose Vercel, Netlify, Kubernetes or multi-host/high-availability
> designs (`AGENTS.md` §10, §16). Verify the Cosign signature before deploying,
> run post-deployment health checks, and keep a documented rollback to the
> previous SHA. Production release approval requirements are unresolved — ask,
> do not assume.
