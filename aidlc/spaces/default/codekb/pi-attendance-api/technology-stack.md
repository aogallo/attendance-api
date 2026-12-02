# Technology Stack

## Languages

| Language | Version / Constraint | Evidence | Usage |
|----------|----------------------|----------|-------|
| Go | `go 1.26.4` (`go.mod`) | `go.mod` | Lenguaje principal de implementación |
| Markdown | — | `docs/`, `specs/`, `prompts/`, `README.md` | Documentación de producto, políticas, TDs, specs |
| YAML | — | `opencode.json` (JSON), specs/TDs referencian OpenAPI 3.1.x planeado | Configuración/herramientas; OpenAPI planeado en `api/openapi.yaml` (no existe aún) |
| SQL (planeado) | PostgreSQL/SQL versionado por Flyway | TD-001 | Migraciones y persistencia; no implementado en `develop` |

## Frameworks / Runtime Libraries

| Library / Framework | Version | Type | Evidence | Notes |
|---------------------|---------|------|----------|-------|
| Go standard library `net/http` (planeado) | Go 1.26.4 stdlib | HTTP runtime | TD-001, TD-002 | Sin framework HTTP; no hay servidor implementado aún |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | Direct dependency | `go.mod`, `internal/auth/jwt.go` | Parseo/validación JWT; librería comunitaria, no oficial Go/Supabase |
| `github.com/MicahParks/keyfunc/v3` | v3.9.2 | Direct dependency | `go.mod`, `internal/auth/jwt.go` | Selección/parseo JWKS; librería comunitaria |
| `log/slog` (planeado) | Go stdlib | Logging | TD-006 | JSON handler aprobado; no implementado en código de app |

## Build / Tooling / Infrastructure (aprobado, parcial/no implementado)

| Tool | Status | Evidence | Notes |
|------|--------|----------|-------|
| Go modules | Implementado | `go.mod`, `go.sum` | Módulo `github.com/aogallo/attendance-api` |
| `pgx` | Aprobado, no implementado | TD-001 | Acceso SQL explícito a PostgreSQL |
| PostgreSQL | Aprobado, no implementado | TD-001 | Base de datos de aplicación |
| Flyway | Aprobado, no implementado | TD-001 | Migraciones SQL versionadas en `db/migrations/` (dir no existe) |
| OpenAPI 3.1.x + Swagger UI | Aprobado, no implementado | TD-002 | Contrato `api/openapi.yaml`; UI para mismo contrato |
| Supabase Auth | Aprobado, no integrado | TD-004, TD-005 | Email/password + TOTP MFA para admins; sin proyecto/config remota |
| Resend (Free plan) | Aprobado, no integrado | TD-007 | SMTP para Auth Supabase; integración API separada para invitaciones app-owned |

## Testing Stack

| Tool | Status | Evidence | Notes |
|------|--------|----------|-------|
| `go test` / `testing` | Disponible por Go toolchain | `internal/auth/*_test.go` | Pruebas table-driven, `httptest`, concurrencia (`sync.WaitGroup`, `t.Parallel` no visible pero workers concurrentes) |
| `go test -race` | Documentado para auth | `docs/p1-identity.md` | Comando sugerido; no ejecutado en este escaneo |

## Platform / Configuration

| Aspect | Current state | Evidence |
|--------|---------------|----------|
| Target runtime | No definido/implementado | No `cmd/`, no Dockerfile, no compose de app |
| Configuración | Código usa `JWTConfig` inyectado; no hay carga env/app config | `internal/auth/jwt.go` |
| Secretos | `.env` ignorado localmente; políticas prohíben exponer secretos | `.gitignore`, `AGENTS.md` |
| API versioning path | No aprobado `/v2` URL prefix; “API v2” es generación | `README.md`, TD-001, AGENTS |