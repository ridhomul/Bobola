> **Project rule — this section supersedes the GitHub Actions and Vercel examples
> below.** CI is Travis CI; images go to GHCR; deployment is Docker Compose on an
> Ubuntu Server 24.04 LTS host. Follow `AGENTS.md` §11 exactly; do not introduce
> GitHub Actions, Vercel, Netlify, Kubernetes or a second registry.
>
> Required pipeline (PR: verify only; `main`: verify → build → publish → staging →
> ZAP; release tag: promote the tested artifact):
> 1. Gitleaks (blocking per configured policy).
> 2. Semgrep SAST for Go and TypeScript.
> 3. Go unit/integration tests and Angular tests/build.
> 4. Docker build for the frontend and each of the five Go services.
> 5. Trivy (configured severity threshold) and Syft SBOM retained as an artifact.
> 6. Cosign sign; verify the signature before deployment.
> 7. Push to GHCR tagged with the immutable Git commit SHA.
> 8. Staging deploy over the approved SSH workflow with separate staging config;
>    run post-deployment health checks.
> 9. OWASP ZAP passive baseline against staging only; retain the report.
> 10. Production promotion of the same SHA artifact after signature verification.
>
> No gate may be skipped without an approved, documented exception. Rollback is
> redeploying the previous SHA-tagged image via Compose. Credentials live in
> Travis secure variables; never in the repo. Numeric pipeline-duration targets
> are not defined — do not invent them.
