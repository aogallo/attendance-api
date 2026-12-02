# Code Structure

## Repository Layout (snapshot `develop`)

| Path | Type | Purpose | Scan |
|------|------|---------|------|
| `internal/auth/` | Go package | Única implementación de código productivo: verificación identidad administrativa JWT/JWKS + composición con sesión | Deep |
| `docs/` | Documentation | Conceptos de dominio, actores, flujo principal, políticas de seguridad/email, TDs | Deep |
| `specs/organization-onboarding/` | Spec/plan | Spec consolidada, plan de implementación, intent histórico | Deep |
| `prompts/` | Prompts | Guías para trabajo asistido por agente (fundación, clarificación, spec) | Deep |
| `README.md`, `AGENTS.md` | Docs/policy | Entrada del repo y reglas para agentes/contribuidores | Deep (excluyendo secciones AI-DLC marcadas) |
| `go.mod`, `go.sum` | Go module | Definición de módulo y checksums | Deep |
| `.gitignore`, `opencode.json` | Config | Ignores y config de harness; entradas AI-DLC tratadas como tooling | Deep (filtrado) |
| `odd/worktrees/*` | Local worktrees | Trabajo paralelo local no rastreado en `develop` | Skim (existencia) |
| `.env`, `.atl/`, `.codegraph/`, `.git/`, `.aidlc/`, `aidlc/` | Local/tooling/cache | Ignorados/excluidos por política | Skipped |

## Code Classification

| Category | Files | Notes |
|----------|-------|-------|
| Production code | `internal/auth/auth.go`, `internal/auth/jwt.go` | Paquete `auth`; sin HTTP handlers, sin DB, sin CLI. |
| Tests | `internal/auth/auth_test.go`, `internal/auth/jwt_test.go`, `internal/auth/network_test.go` | `package auth` (white-box) para seams no exportados; usan `httptest`, claves efímeras. |
| Product documentation | `docs/**`, `README.md`, `AGENTS.md` (contenido no AI-DLC) | Fuente de verdad de dominio/políticas/TDs. |
| Feature specs/plans | `specs/organization-onboarding/*.md` | Spec aprobada por owner; plan aprobado para implementación local con gates. |
| Prompts | `prompts/*.md` | Opcionales, SDD asistido. |
| Tooling/config | `.gitignore`, `opencode.json`, AI-DLC dirs | Excluidos del análisis funcional. |

## Key Package: `internal/auth`

```text
internal/auth/
  auth.go          # Authenticator: TokenVerifier + SessionVerifier, fail-closed
  jwt.go           # JWTVerifier: JWT+JWKS, claims/MFA/network/cache boundaries
  auth_test.go     # Composición, mapeo de errores, typed-nil
  jwt_test.go      # Claims, algoritmos, kid, config insegura, concurrencia
  network_test.go  # Redirect/malformed/oversized/connection lost/backoff/cancel
```

### Design Patterns Observed

| Pattern | Where | Description |
|---------|-------|-------------|
| Interface segregation / ports | `TokenVerifier`, `SessionVerifier` en `jwt.go` | Contratos pequeños; `JWTVerifier` y `Authenticator` satisfacen/verifican a través de interfaces. |
| Composition / decorator-like gate | `Authenticator.Verify` | Primero verifica token, luego sesión; ambas requeridas. |
| Fail-closed | `NewAuthenticator`, `NewJWTVerifier`, mapeo de errores | Dependencias nil/typed-nil rechazadas; errores inesperados -> `ErrUnavailable`; config insegura rechazada. |
| Sentinel errors | `ErrUnauthenticated`, `ErrMFARequired`, `ErrUnavailable` | Contrato estable para mapeo HTTP por capa superior. |
| Bounded external I/O | `JWTVerifier` | HTTPS only, sin redirects, timeout 3s, body 1MiB, token 16KiB, cache 5m, backoff 5s. |
| Lazy cache with singleflight-like gate | `keyset()` usa `gate chan struct{}{1}` | Serializa refresh; evita tormentas por `kid` desconocido. |

## Planned/Approved Structure (not present in `develop`)

Según TD-002, se espera (convención, no generada): `cmd/api/main.go`, `internal/app/`, `internal/httpapi/`, `internal/organization/`, `internal/invitation/`, `internal/postgres/`, `api/openapi.yaml`, `db/migrations/`. **Ninguno existe actualmente** en el snapshot escaneado.

## File Naming / Conventions

- Go: `snake_case_test.go` para pruebas; paquete por directorio (`package auth`).
- Docs: Markdown por concepto/decisión; TDs numerados `NNN-title.md`.
- Specs: `specs/<feature>/{spec,intent,implementation-plan}.md`.
- Sin prefijos AI-DLC en artefactos de producto; artefactos AI-DLC excluidos.