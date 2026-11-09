# Contract Service

Owns player contracts, duration, expiration tracking, salary and compensation, renewal options, and contract history for Football Club OS. The service connects exclusively to its own PostgreSQL database (`fcos_contract`) and validates player references via internal HTTP endpoints.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Liveness |
| `GET` | `/readyz` | Readiness, including a database ping |
| `GET` | `/api/v1/contracts` | List and filter contract history (player, status, date range) |
| `POST` | `/api/v1/contracts` | Create a contract (validates player reference, single active contract rule) |
| `GET` | `/api/v1/contracts/{id}` | Read single contract details |
| `PUT` | `/api/v1/contracts/{id}` | Update contract details and manage status transitions |

Errors follow the canonical [ADR-0009](../../docs/adr/0009-error-schema.md) envelope:
`validation_error` (400), `not_found` (404), `conflict` (409), `invalid_transition` (409), `dependency_unavailable` (503), `internal_error` (500).

## Configuration

| Variable | Required | Purpose | Default |
| --- | --- | --- | --- |
| `SERVICE_NAME` | no | Log field | `contract` |
| `PORT` | no | HTTP port | `8080` |
| `DATABASE_URL` | yes | PostgreSQL DSN for `fcos_contract` | — |
| `PLAYER_SERVICE_URL` | no | Base URL for internal Player service calls | `http://player:8080` |

The API contract is published at [api/openapi.yaml](api/openapi.yaml).

## Migrations

Migrations use goose v3 and are embedded into the service binary ([ADR-0010](../../docs/adr/0010-migrations.md)):

```bash
cd services/contract
DATABASE_URL='postgres://...' go run ./cmd/migrate up
DATABASE_URL='postgres://...' go run ./cmd/migrate status
```

In Compose, `contract-migrate` runs `up` once before the Contract service starts:

```bash
cd deploy
docker compose run --rm contract-migrate status
```

## Running Tests

```bash
cd services/contract
go test ./...
```
