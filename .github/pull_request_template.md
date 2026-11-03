## Summary

<!-- What changed, why, and which milestone/task or decision gate it serves. -->

## Scope

- Milestone/task:
- Affected services:
- Affected screens or routes:
- [ ] No unrelated changes
- [ ] OpenAPI and service README updated when behavior changed
- [ ] No new suppression comment or skipped test without an approved exception

## How tested

<!-- Paste the commands and their actual results. Do not write "tests pass"
     without the command output or a short factual summary. -->

```bash
# Go, from each affected service directory
gofmt -l .
go build ./...
go vet ./...
go test ./...

# Frontend, when touched
cd frontend
npm run lint
npm run test -- --watch=false
npm run build

# Deployment, when touched
cd deploy
docker compose config
./smoke.sh
```

## Security and data

- [ ] No secret, token, password, private key, or real club/medical/contract data
- [ ] Logs do not include request bodies, medical notes, salary, or tokens
- [ ] Authorization and audit impact considered; M3 hooks noted if deferred
- [ ] SQL is parameterized and no service reads another service's database
- [ ] Medical and contract fields do not leak into general responses

## Review and merge

- [ ] Author fixed failing checks on this branch
- [ ] For B's PRs: A reviewed and approved this change. For A's optional PRs:
      any review is recorded below.
- [ ] Branch is up to date with `main`; stale approvals dismissed after new
      commits
- [ ] A squash-merges and deletes the branch; B does not merge
- [ ] Any admin bypass is recorded in the pull request or commit message
