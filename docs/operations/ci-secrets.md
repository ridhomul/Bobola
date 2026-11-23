# GitHub Actions secrets

- **Status:** required before staging deploys resume
- **Owner:** project owner
- **Applies to:** `.github/workflows/ci.yml`

Secrets live in GitHub, not in the repository and not on the deployment host.
Set them at **Settings → Secrets and variables → Actions**, or with `gh`:

```bash
gh secret set NAME --body "$VALUE"
```

## Required

| Name | Purpose | Where it comes from |
| --- | --- | --- |
| `DEPLOY_SSH_KEY_B64` | Base64 of the deploy private key | `base64 -w0 ~/.config/fcos/deploy/travis_deploy` |
| `DEPLOY_HOST` | Host address | `70.153.141.126` |
| `DEPLOY_USER` | Host account | `deploy` |
| `DEPLOY_KNOWN_HOSTS` | Pinned host keys, comma separated | `grep -v '^#' ~/.config/fcos/deploy/host_known_hosts \| tr '\n' ','` |
| `COSIGN_PRIVATE_KEY_B64` | Base64 of the Cosign signing key | `base64 -w0 <key>` |
| `COSIGN_PASSWORD` | Passphrase for that key | the existing value |

`GITHUB_TOKEN` is provided automatically. Publishing uses it for GHCR, so no
`GHCR_USER` or `GHCR_TOKEN` secret is needed: the workflow passes the actor and
the token to `tools/ci/images.sh` at run time, and the token expires with the
job.

## Not secrets

These are constants and belong in the workflow, not in a secret:
`GITLEAKS_IMAGE`, `SEMGREP_IMAGE`, `TRIVY_IMAGE`, `SYFT_IMAGE`,
`COSIGN_IMAGE`, `GO_IMAGE`, `NODE_IMAGE`, `POSTGRES_IMAGE`.

## Verify after setting

```bash
gh secret list
gh workflow run CI --ref main
```

A push to `main` should then publish images and deploy staging. Until the
deploy secrets exist, those two jobs are skipped on pull requests by design.

## Security notes

- `COSIGN_PRIVATE_KEY_B64` lets whoever holds it sign images that verify
  against the committed `deploy/cosign.pub`. Treat it as the release authority.
- `DEPLOY_SSH_KEY_B64` reaches the host as the `deploy` account, which is in
  the `docker` group and therefore root-equivalent. The key is restricted by a
  forced command, but that restriction is the only thing bounding it.
- Rotate by setting a new value; delete the old credential at its source.
- Never echo a secret in a workflow step. GitHub redacts registered secrets,
  but redaction is a safety net, not a control.
