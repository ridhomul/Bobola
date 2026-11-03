# Development guide

Pinned versions were verified on 2026-11-03. Update this file when a
version changes.

## Toolchain

| Tool | Version | Location |
| --- | --- | --- |
| Node.js | 24.21.0 | `.nvmrc` |
| npm | 11.19.0 | bundled with Node |
| Go | 1.27.3 | `~/.local/go1.27.3` |
| gofmt | 1.27.3 | `~/.local/bin/gofmt` |
| Angular CLI | 22.2.5 | invoked with `npx`, not installed globally |
| Docker Engine | 29.9.1 | host |
| Docker Compose | v5.6.0 | Docker plugin |
| PostgreSQL | 18.6 | `postgres:18.6` image |
| Kong | 3.9.4 | `kong:3.9.4` image |
| Nginx | 1.30.6 | `nginx:1.30.6-alpine` image |

## Go

Go is installed at `~/.local/go1.27.3`; `go` and `gofmt` are symlinked into
`~/.local/bin`, which is on `PATH`.

```bash
go version
```

Run commands from the service module, for example:

```bash
cd services/player
go build ./...
go vet ./...
go test ./...
```

Each service is an independent Go module. Do not add a root `go.mod` or
import another service's packages; see
[ADR-0001](adr/0001-monorepo-layout.md).

If the local toolchain is unavailable, the pinned container is the
fallback:

```bash
docker run --rm -v "$PWD/services/player:/src" -w /src \
  golang:1.27.3 sh -c 'go build ./... && go vet ./... && go test ./...'
```

## Angular

The frontend workspace lives in `frontend/`. Use the local CLI through npm
scripts; do not install a global Angular CLI.

```bash
cd frontend
npm ci
npm run lint
npm run test -- --watch=false
npm run build
```

The Angular CLI that generated the workspace is pinned in
`frontend/package.json`. Use `npx @angular/cli@22.2.5` when a one-off CLI
command is needed.

## Docker Compose baseline

Once the baseline exists, the local stack starts from `deploy/`.

```bash
cd deploy
cp .env.example .env
# Replace every placeholder in .env. Never commit .env.
docker compose up -d --build
docker compose ps
./smoke.sh
```

Stop the stack without deleting data:

```bash
cd deploy
docker compose down
```

`docker compose down -v` deletes the PostgreSQL volume. Use it only when a
clean local reset is intended.

Only the frontend is published, on `127.0.0.1:${FRONTEND_PORT:-8080}`.
PostgreSQL, the Kong Admin API, and service ports are not host-published.

## Secrets and data

- Never commit `deploy/.env` or real credentials.
- `.env.example` contains placeholders only.
- Development and tests use synthetic data. Do not put real club, medical,
  or contract data in fixtures, logs, screenshots, or commits.
- Do not log request bodies, tokens, passwords, medical notes, or salary.

## Checks before committing

```bash
cd frontend
npm run lint
npm run test -- --watch=false
npm run build

cd ../../services/player   # repeat for each service
go build ./...
go vet ./...
go test ./...

cd ../../deploy
docker compose config
./smoke.sh
```

Documentation-only changes still require a link check and
`git diff --check`.
