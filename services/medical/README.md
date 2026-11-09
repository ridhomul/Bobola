# Medical Service

Owns player medical records, injury tracking, rehabilitation progress, recovery status, and player availability for Football Club OS. The service connects exclusively to its own PostgreSQL database (`fcos_medical`) and validates player references via internal HTTP endpoints.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Liveness |
| `GET` | `/readyz` | Readiness, including a database ping |
| `GET` | `/api/v1/medical` | List and filter medical records (player, availability, rehab, recovery, date) |
| `POST` | `/api/v1/medical` | Create a medical record (validates active player reference) |
| `GET` | `/api/v1/medical/{id}` | Read single medical record |
| `PUT` | `/api/v1/medical/{id}` | Update rehabilitation/recovery/availability statuses and medical notes |

Errors follow the canonical [ADR-0009](../../docs/adr/0009-error-schema.md) envelope:
`validation_error` (400), `not_found` (404), `conflict` (409), `dependency_unavailable` (503), `internal_error` (500).

## Configuration

| Variable | Required | Purpose | Default |
| --- | --- | --- | --- |
| `SERVICE_NAME` | no | Log field | `medical` |
| `PORT` | no | HTTP port | `8080` |
| `DATABASE_URL` | yes | PostgreSQL DSN for `fcos_medical` | — |
| `PLAYER_SERVICE_URL` | no | Base URL for internal Player service calls | `http://player:8080` |

The API contract is published at [api/openapi.yaml](api/openapi.yaml).

## Migrations

Migrations use goose v3 and are embedded into the service binary ([ADR-0010](../../docs/adr/0010-migrations.md)):

```bash
cd services/medical
DATABASE_URL='postgres://...' go run ./cmd/migrate up
DATABASE_URL='postgres://...' go run ./cmd/migrate status
```

In Compose, `medical-migrate` runs `up` once before the Medical service starts:

```bash
cd deploy
docker compose run --rm medical-migrate status
```

## Running Tests

```bash
cd services/medical
go test ./...
```
