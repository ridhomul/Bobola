# Performance Service

Owns player performance statistics, match records, and statistical summaries for Football Club OS. The service connects exclusively to its own PostgreSQL database (`fcos_performance`) and validates cross-domain references via internal HTTP endpoints.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Liveness |
| `GET` | `/readyz` | Readiness, including a database ping |
| `GET` | `/api/v1/performances` | List and filter performance records (player, match, date period) |
| `POST` | `/api/v1/performances` | Create a performance record (validates player and match references) |
| `GET` | `/api/v1/performances/{id}` | Read single performance record |
| `GET` | `/api/v1/performances/summary` | Aggregated performance summary for a player over a period |

Errors follow the canonical [ADR-0009](../../docs/adr/0009-error-schema.md) envelope:
`validation_error` (400), `not_found` (404), `conflict` (409), `dependency_unavailable` (503), `internal_error` (500).

## Configuration

| Variable | Required | Purpose | Default |
| --- | --- | --- | --- |
| `SERVICE_NAME` | no | Log field | `performance` |
| `PORT` | no | HTTP port | `8080` |
| `DATABASE_URL` | yes | PostgreSQL DSN for `fcos_performance` | — |
| `PLAYER_SERVICE_URL` | no | Base URL for internal Player service calls | `http://player:8080` |
| `MATCH_SERVICE_URL` | no | Base URL for internal Match service calls | `http://match:8080` |

The API contract is published at [api/openapi.yaml](api/openapi.yaml).

## Migrations

Migrations use goose v3 and are embedded into the service binary ([ADR-0010](../../docs/adr/0010-migrations.md)):

```bash
cd services/performance
DATABASE_URL='postgres://...' go run ./cmd/migrate up
DATABASE_URL='postgres://...' go run ./cmd/migrate status
```

In Compose, `performance-migrate` runs `up` once before the Performance service starts:

```bash
cd deploy
docker compose run --rm performance-migrate status
```

## Running Tests

```bash
cd services/performance
go test ./...
```
