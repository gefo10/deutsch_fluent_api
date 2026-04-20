# Sprachfreund API — Developer Guide

## Quick Commands

```bash
# Build
go build ./...
make build              # outputs to bin/server

# Test
go test ./... -v -race -count=1
make test

# Lint
make lint               # requires golangci-lint installed

# Run locally (requires Postgres + Redis)
make docker-up          # start Postgres 16 + Redis 7
make migrate-up         # apply migrations
make run                # start the API server on :8080

# Migrations (requires goose CLI)
make migrate-up         # apply all pending migrations
make migrate-down       # roll back one migration

# Code generation (requires oapi-codegen CLI)
make generate           # regenerate types from api/openapi.yaml
```

## Project Architecture

```
cmd/server/          -> main.go entrypoint, wires dependencies
internal/
  api/               -> HTTP handlers and router (thin — no business logic)
  service/           -> Business logic layer
  repository/        -> Data access (PostgreSQL via pgx, Redis via go-redis)
  domain/            -> Core types, entities, and typed errors
  middleware/        -> HTTP middleware (request ID, structured logging, recovery, CORS)
  config/            -> Environment-based configuration loading
pkg/
  validator/         -> Reusable input validation helpers
  pagination/        -> Pagination parameter types and utilities
api/openapi.yaml     -> OpenAPI 3.1 spec (source of truth)
migrations/          -> Goose SQL migration files
```

### Layer Rules

- **Handlers** (internal/api): Parse request, call service, marshal response. No business logic.
- **Services** (internal/service): Business logic, validation, orchestration. No SQL, no HTTP.
- **Repositories** (internal/repository): Database/cache access only. Return domain types.
- **Domain** (internal/domain): Core structs, enums, typed errors. No dependencies on other internal packages.

### Error Pattern

All errors are typed in `internal/domain/errors.go` (NotFoundError, ValidationError, ConflictError). Handlers use `errors.As` to map domain errors to HTTP status codes. Never return raw error strings from services.

## Spec-First Development Workflow

1. Update `api/openapi.yaml` with new endpoints, schemas, examples
2. Run `make generate` to regenerate server interfaces and types
3. Implement the generated interface in `internal/api/`
4. Write service logic in `internal/service/`
5. Write repository methods in `internal/repository/`
6. Add table-driven tests for all new functions

## Environment

Configuration is loaded from environment variables. For local dev, a `.env` file is loaded automatically via godotenv. See `.env.example` for required variables.

## Database

- PostgreSQL 16 via pgxpool (connection pooling)
- Migrations managed with Goose
- Migration files in `migrations/` directory, numbered sequentially
- Always use parameterized queries (never string interpolation)

## Redis

- Key convention: `sprachfreund:{resource}:{id}:{field}`
- Always set TTLs on cached values
- Cache-aside pattern for all reads

## Logging

Uses `log/slog` exclusively with JSON output. Always include contextual attributes (request_id, user_id, resource IDs). Never use fmt.Println or log.Printf.

## Testing

- All tests use stdlib `testing` + testify for assertions
- Table-driven test pattern is mandatory for non-trivial functions
- Use interfaces for dependencies to enable mocking
- Test files live alongside the code they test

## Documentation

Maintained in `docs/`. **Always update the relevant doc when making changes.**

| File | What it covers | Update when |
|------|---------------|-------------|
| `docs/api-reference.md` | All endpoints — method, path, request/response fields, error codes, curl examples | Adding, changing, or removing any endpoint or its request/response shape |
| `docs/data-model.md` | All database tables, field types, relationships, enums | Adding migrations, changing domain structs, or adding new entity relationships |

Interactive docs (Swagger UI): **http://localhost:8080/docs**
Raw OpenAPI spec: **http://localhost:8080/openapi.yaml**

When updating `api/openapi.yaml`, also update `docs/api-reference.md` to keep them in sync.
