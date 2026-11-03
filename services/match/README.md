# Match Service

Owns match fixtures and results for Football Club OS. The service has its own
PostgreSQL database and does not read another service's database.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Liveness |
| `GET` | `/readyz` | Readiness, including a database ping |
| `GET` | `/api/v1/matches` | List and filter match history |
| `POST` | `/api/v1/matches` | Create a match |
| `GET` | `/api/v1/matches/{id}` | Match detail |
| `PUT` | `/api/v1/matches/{id}` | Replace a match, including result and status |
| `GET` | `/internal/v1/matches/{id}/reference` | Minimal reference for Performance |

The reference response is:

```json
{ "id": "7c1d3e5f-2a4b-4c6d-8e0f-1a3b5c7d9e2f" }
```

A missing match returns `404 not_found`; a malformed UUID returns
`400 validation_error`. Errors use
[ADR-0009](../../docs/adr/0009-error-schema.md).

`/internal/...` is not routed through Kong. It is reachable only from other
containers on the backend network. Milestone 2 has no authentication; do not
expose it outside the local stack.

## Configuration

| Variable | Required | Purpose |
| --- | --- | --- |
| `SERVICE_NAME` | no | Log field; defaults to `match` |
| `PORT` | no | HTTP port; defaults to `8080` |
| `DATABASE_URL` | yes | PostgreSQL DSN for `fcos_match` |

The API contract is [api/openapi.yaml](api/openapi.yaml).

## Migrations

Migrations use goose and are embedded in the service image
([ADR-0010](../../docs/adr/0010-migrations.md)).

```bash
cd services/match
DATABASE_URL='postgres://...' go run ./cmd/migrate up
DATABASE_URL='postgres://...' go run ./cmd/migrate status
```

In Compose, `match-migrate` runs `up` once before the Match service starts.

```bash
cd deploy
docker compose run --rm match-migrate status
```

Production is forward-only. Do not use `down` outside a disposable database.

## Tests

```bash
cd services/match
gofmt -l .
go build ./...
go vet ./...
go test ./...
```

### Integration tests

Repository integration tests use a build tag and a dedicated database DSN:

```bash
TEST_DATABASE_URL='postgres://...' go test -tags=integration ./internal/match
```

Apply migrations to that database first. The tests insert synthetic rows and
delete them afterwards. Never point `TEST_DATABASE_URL` at production.
