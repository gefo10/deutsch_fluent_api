---
name: infrastructure decisions
description: Core deployment infrastructure choices made for the Sprachfreund API
type: project
---

Module name: `github.com/evtim/sprachfreund-api`
Go version: 1.25 (go.mod)
Binary entrypoint: `./cmd/server`

## Dockerfile
- Builder: `golang:1.25-alpine` with `CGO_ENABLED=0 GOOS=linux -trimpath -ldflags="-s -w"`
- Runtime: `gcr.io/distroless/static-debian12` (no shell, no libc) — runs as `nonroot:nonroot` (uid 65532)
- Copies: binary at `/app/server`, `migrations/`, `api/openapi.yaml`

**Why:** distroless chosen over alpine for runtime to eliminate shell-based attack surface and keep image minimal. The binary is fully static so no libc is needed.

**How to apply:** Any future Dockerfile changes must keep the two-stage structure and distroless runtime. Do not add shell utilities to the runtime stage.

## Docker Compose
- Services: `postgres` (16-alpine), `redis` (7-alpine), `api` (builds from Dockerfile)
- `api` service uses `env_file: .env` for all config, then overrides `DATABASE_URL` and `REDIS_URL` with Compose service names (not localhost)
- Health check uses `wget` (available in distroless? No — distroless has no wget; this is fine because Docker healthcheck runs on the host, not inside the container)

**Why:** Explicit URL overrides in `environment:` mean developers can copy `.env.example` to `.env` without editing URLs — the Compose environment block always wins for those two keys.

## Database migrations
- Tool: `github.com/pressly/goose/v3` (added 2026-04-14)
- Migration files: `migrations/` directory, numbered `00001_` through `00008_` sequentially (not timestamps)
- Migration runner: `internal/repository/migrations.go` — `RunMigrations(ctx, databaseURL, migrationsDir)`
- Uses `jackc/pgx/v5/stdlib` as the `database/sql` driver (already in go.mod via pgx)
- Called in `main.go` immediately after the pgxpool is established, before any repositories are created

**Why:** goose needs `database/sql`, not pgxpool. We open a separate sql.DB just for migrations then close it — this does not affect the pool used by repositories.

**How to apply:** New migrations go in `migrations/` with the next sequential number. The RunMigrations call in main.go is a no-op when already up to date.

## Health endpoint
- Path: `/healthz` (NOT `/health` or `/ready`) — defined in `internal/api/router.go`
- Used in: docker-compose healthcheck, Dockerfile ENTRYPOINT target

## CI/CD
- Platform: GitHub Actions
- Workflow: `.github/workflows/ci.yml`
- Triggers: push to `main`, all PRs
- Jobs: `test` (go test -race), `lint` (golangci-lint-action), `build` (go build ./...)
- Go module cache: handled automatically by `actions/setup-go@v5` with `cache: true`
- No Docker build in CI currently — added later when registry is set up

## Makefile targets added
- `docker-build`: `docker build -t sprachfreund-api .`
- `docker-run`: `docker compose up --build` (full stack)
- `docker-down`: `docker compose down`
- `docker-up` updated to start only `postgres redis` (not the api service) for local dev without Docker build
