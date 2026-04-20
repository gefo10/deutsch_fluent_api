---
name: project stack
description: Language, frameworks, and library choices for the Sprachfreund API
type: project
---

- Language: Go 1.25
- Module: `github.com/evtim/sprachfreund-api`
- HTTP router: `go-chi/chi/v5`
- Database: PostgreSQL 16 via `jackc/pgx/v5` (pgxpool) + `pgx/v5/stdlib` for goose
- Cache: Redis 7 via `redis/go-redis/v9`
- Migrations: `pressly/goose/v3`
- Auth: JWT via `golang-jwt/jwt/v5`
- AI providers: Anthropic (`anthropic-sdk-go`) and Google Gemini (`google.golang.org/genai`), selected via `TUTOR_PROVIDER` env var
- Logging: `log/slog` with JSON handler, stdout only
- Config: manual `os.Getenv` in `internal/config/config.go` + `joho/godotenv` for local `.env` loading
- Testing: stdlib `testing` + `stretchr/testify`
- Code generation: `oapi-codegen` from `api/openapi.yaml`

**Why:** AI provider is runtime-selectable via TUTOR_PROVIDER. Both providers coexist in the binary. The server starts even if neither API key is configured — the /chat endpoint returns an error rather than failing at startup.
