# Milestone 2 service slice checklist

Use this order for every service slice. It keeps migrations, handlers, tests,
and contracts consistent across both owners.

1. **Migration**
   - Add `services/<domain>/migrations/000N_<change>.sql` with goose `Up` and
     `Down` sections.
   - Add constraints and indexes for the approved fields.
   - Add `migrations/embed.go` if the service does not have it yet.
   - Run the migration against a disposable database.

2. **Domain**
   - Add the domain types and approved value constants.
   - Put validation and status-transition rules in the domain or service layer,
     not in the handler.
   - Do not add fields that the PRD or an ADR has not approved.

3. **Repository**
   - Add the PostgreSQL repository for the service's own database.
   - Use parameterized queries.
   - Return domain errors such as `ErrNotFound`; do not leak database errors.

4. **Handler**
   - Validate request input at the boundary.
   - Map domain errors to the ADR-0009 envelope.
   - Return the documented status codes.
   - Keep the handler thin; business rules stay in the domain layer.

5. **Migration command**
   - Add or update `cmd/migrate`.
   - Build `server` and `migrate` in the service Dockerfile.
   - Add a one-shot `<service>-migrate` Compose service and make the service
     depend on `service_completed_successfully`.

6. **Tests**
   - Domain validation tests.
   - Handler tests for success, invalid input, missing resource, and internal
     failure.
   - Repository integration test against a disposable PostgreSQL database.
   - Authorization tests in M3, not M2.

7. **OpenAPI**
   - Update `services/<domain>/api/openapi.yaml`.
   - Document public and internal paths, errors, and examples.
   - Mark internal operations with `x-internal: true`.

8. **README**
   - Update the service README with endpoints, environment variables,
     migration commands, and test commands.

9. **Checks**
   ```bash
   gofmt -l .
   go build ./...
   go vet ./...
   go test ./...
   ```

   Then run `docker compose config` and `./smoke.sh` from `deploy/`.

## Done when

- The slice works against a real disposable database.
- The handler returns the ADR-0009 shape for every failure.
- No sensitive field appears in logs or unrelated responses.
- The OpenAPI file and README match the behavior.
- `gofmt`, build, vet, and tests pass.
