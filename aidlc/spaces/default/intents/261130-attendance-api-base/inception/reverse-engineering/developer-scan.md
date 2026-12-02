## Developer Code Scan Results

> Repository: /Users/allan/dev/projects/pi-attendance-api (branch `develop`, HEAD `a1384684ef7cc8ea07140fa3840a62c985e37aff`)
> Scan type: Full rescan (brownfield, greenfield implementation with approved foundations)

### Scan Coverage

**Analizado en profundidad (dentro de `./`):**
- `go.mod`, `go.sum` — módulo Go, versión y dependencias directas/indirectas.
- `internal/auth/` — `auth.go`, `jwt.go`, `auth_test.go`, `jwt_test.go`, `network_test.go` (implementación P1 de verificación de identidad administrativa y pruebas).
- `docs/` — `README.md`, `product-decisions.md`, `agent-workflow.md`, `p1-identity.md`, `core/*.md` (11 archivos), `actors/*.md` (2), `use-cases/principal-flow.md`, `security/administrative-access.md`, `operations/email-delivery.md`, `technical-decisions/README.md` y TD-001..TD-007 + `decision-template.md`.
- `specs/organization-onboarding/` — `spec.md`, `implementation-plan.md`, `intent.md`.
- `prompts/` — `00-project-foundation.md`, `01-clarify-organization-onboarding.md`, `02-create-organization-onboarding-spec.md`.
- `README.md`, `AGENTS.md` (solo contenido de proyecto; se excluyó la sección marcada AI-DLC para el análisis de producto/código), `.gitignore`, `opencode.json`.

**Revisado superficialmente:**
- `.atl/` — presente localmente (`.gitignore` lo ignora); no forma parte del producto.
- `odd/worktrees/*` — worktrees locales presentes en disco (`p1-application-docs`, `p1-auth-package-layout`, `p1-local-preservation`, `p1-organization-domain`), no rastreados por git en `develop` y fuera del alcance del snapshot del working tree; solo se confirmó su existencia.
- `.env` — existe localmente pero está ignorado por `.gitignore`; no se abrió ni se documentó su contenido.

**Excluido / no abierto (por política de escaneo):**
- Directorios/herramientas AI-DLC y harness: `.aidlc/`, `aidlc/`, `.opencode/`, `.claude/`, `.kiro/`, `.codex/`, `.cursor/`.
- Caches/herramientas/build: `.codegraph/`, `.git/`; no hay carpetas de dependencias/build (`vendor/`, `node_modules/`, `dist/`, etc.).
- Secciones marcadas AI-DLC de `AGENTS.md` y entradas AI-DLC de `opencode.json`/`.gitignore` tratadas como tooling, no producto.

### Source Files Scanned

| Directory | Files | Lines (approx.) | Purpose |
|-----------|-------|------------------|---------|
| `internal/auth` | 5 (`.go`) | ~615 | Verificación JWT/JWKS, composición autenticador+verificador de sesión, pruebas unitarias/red/concurrencia |
| `docs/core` | 11 (`.md`) | ~320 | Conceptos de dominio compartidos (attendance, person, organization, schedule, etc.) |
| `docs/technical-decisions` | 9 (`.md`) | ~620 | TD-001..TD-007 aceptadas + README + template |
| `docs/actors`, `docs/use-cases`, `docs/security`, `docs/operations` | 6 (`.md`) | ~360 | Roles, flujo principal, política de acceso administrativo y entrega de email |
| `specs/organization-onboarding` | 3 (`.md`) | ~357 | Spec consolidada, plan de implementación, intent/contexto |
| `prompts` | 3 (`.md`) | (no contabilizado) | Prompts de fundación/clarificación/spec para trabajo asistido |
| raíz (`go.mod`, `go.sum`, `README.md`, `AGENTS.md`, `.gitignore`, `opencode.json`) | 6 | ~120 | Módulo, dependencias, onboarding, reglas del repo, ignores/config |

**Totales observados (git-tracked, excluyendo AI-DLC/worktrees no rastreados):** ~53 archivos rastreados; implementación Go actual: 1 paquete (`internal/auth`) con 2 archivos de producción y 3 de prueba.

## Handoff Summary

- **Estado del repositorio:** brownfield documental / greenfield de implementación. Existen fundamentos técnicos aprobados (TD-001..TD-007), políticas de producto/seguridad/operaciones y spec+plan de Organization Onboarding aprobados por owner; **no hay aplicación HTTP, persistencia, migraciones, OpenAPI ni wiring de app** en `develop`.
- **Código implementado:** únicamente `internal/auth` (P1). Verifica identidad administrativa JWT (issuer/audience/exp/sub/session_id UUID, `kid`, allowlist asimétrica ES256/RS256/EdDSA), exige AAL2 con AMR `password`+`totp`, usa JWKS remoto acotado (HTTPS, sin redirects, 3s, 1MiB, cache 5m, backoff 5s, sin refresh por `kid` desconocido). `Authenticator` compone `TokenVerifier` + `SessionVerifier` y falla cerrado; no otorga autoridad de aplicación ni implementa sesión P2.
- **Dependencias Go:** `github.com/MicahParks/keyfunc/v3 v3.9.2`, `github.com/golang-jwt/jwt/v5 v5.3.1`; indirectas `github.com/MicahParks/jwkset`, `golang.org/x/time`.
- **Dominio objetivo (documentado):** plataforma de asistencia multi-industria, núcleo industry-neutral; separación persona/rol administrativo, método de asistencia vs tipo de evento, asistencia confirmada vs intento fallido, horario personal obligatorio para reportes, validación de ubicación opcional, aislamiento por organización.
- **Onboarding (spec aprobada, no implementada):** creación/configuración pre-aceptación por Platform Admin, invitaciones con lifecycle estricto (15 min, single-use, replace/revoke explícitos, resend sin extender), aceptación con email verificado+MFA, políticas de recovery/password/session/email con gates de diseño pendientes (G-02..G-06, P2+).
- **Calidad observada:** pruebas sólidas en `internal/auth` (table-driven, errores sentinela exactos, casos de red/cache/concurrencia, rechazo de config insegura). No se observan CI/CD, lint config, formatter config, migraciones Flyway, OpenAPI, `cmd/`, `internal/app`, `internal/postgres`, ni endpoints.
- **Riesgos/deuda temprana:** brecha grande entre documentación aprobada y código; P2 session enforcement faltante (P1 no autoriza writes por sí solo); políticas de seguridad/email tienen enforcement pendiente; worktrees locales `odd/worktrees/*` sugieren trabajo paralelo fuera de `develop`.

### Modules / Packages

| Package | Path | Responsibility | Key Files |
|---------|------|----------------|-----------|
| `auth` | `internal/auth` | Verificación criptográfica de credenciales administrativas (JWT+JWKS) y composición fail-closed con verificación de sesión; no asigna roles ni autoridad de aplicación. | `auth.go`, `jwt.go`, `*_test.go` |

### Public / Internal API Surface

| Kind | Location | Contract | Notes |
|------|----------|----------|-------|
| Go API (paquete) | `internal/auth/jwt.go` | `NewJWTVerifier`, `JWTVerifier.Verify`, `JWTConfig`, `Principal`, `TokenVerifier`, `SessionVerifier`, errores `ErrUnauthenticated/ErrMFARequired/ErrUnavailable` | Verificación JWT/JWKS; sin rutas HTTP. |
| Go API (paquete) | `internal/auth/auth.go` | `NewAuthenticator`, `Authenticator.Verify` | Compone token+sesión; mapea errores inesperados a `ErrUnavailable`. |
| HTTP API | (no existe) | — | TD-002 define OpenAPI 3.1.x en `api/openapi.yaml` y Swagger UI; aún no implementado. |

### Dependencies / Integrations

| Dependency | Version | Direction | Used by | Notes |
|------------|---------|-----------|---------|-------|
| `github.com/MicahParks/keyfunc/v3` | v3.9.2 | external | `internal/auth/jwt.go` | Parseo/selección de JWKS; librería comunitaria. |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | external | `internal/auth/jwt.go`, tests | Parseo/validación JWT; librería comunitaria. |
| `github.com/MicahParks/jwkset` | v0.11.4 (indirect) | transitive | keyfunc | — |
| `golang.org/x/time` | v0.15.0 (indirect) | transitive | keyfunc/jwkset stack | — |
| Supabase Auth (planeado) | — | external, no integrado | TD-004/spec | Identidad administrativa email/password+TOTP; sin llamadas en código actual. |
| Resend (planeado) | — | external, no integrado | TD-007/spec | Email transaccional; sin integración. |
| PostgreSQL + pgx + Flyway (planeado) | — | external, no integrado | TD-001 | Persistencia/migraciones SQL; sin código/migraciones. |

### Data / State Touchpoints

| Touchpoint | Type | Access pattern | Notes |
|------------|------|----------------|-------|
| JWKS remoto (configurado por `JWTConfig.JWKSURL`) | HTTP GET, solo HTTPS | Lectura con cache 5m, backoff 5s, límite 1MiB | Solo en `JWTVerifier.keyset/fetch`; sin background refresh. |
| Estado de sesión administrativa | Interfaz `SessionVerifier` | Lectura/verificación por llamada | Implementación P2 pendiente; contrato exige revocación, inactividad y límite absoluto. |

### Test / Quality Signals

| Area | Evidence | Gaps / Risks |
|------|----------|--------------|
| Pruebas unitarias/integración local | `internal/auth/*_test.go`: casos de claims, algoritmos, `kid`, config insegura, outage/backoff, concurrencia, composición auth+session, límites de red. | Cobertura limitada al paquete `auth`; no hay suite de aplicación/endpoints/migraciones. |
| Comandos observados | No se ejecutaron tests/builds (solo lectura/análisis). | No se pudo confirmar `go test ./...` en este entorno. |
| CI/CD / lint / format | No se observaron workflows, `.golangci.yml`, `.prettierrc`, Makefile, etc. en `develop`. | Falta pipeline y guardas de calidad automatizadas. |
| Documentación | Fuerte en `docs/`, `specs/`, `prompts/`, TDs; `docs/p1-identity.md` describe el paquete auth. | Documentación de implementación futura excede al código real; riesgo de deriva si no se actualiza. |

### Risks / Unknowns

| ID | Area | Description | Severity | Evidence |
|----|------|-------------|----------|----------|
| R-01 | Seguridad/sesión | P2 `SessionVerifier` no implementado; JWT válido no prueba revocación, inactividad 30m ni máximo 8h. | High | `internal/auth/auth.go`, `docs/p1-identity.md` |
| R-02 | Brecha spec-código | Spec/plan de onboarding aprobados pero sin `cmd/`, HTTP, DB, migraciones, OpenAPI, ni email/auth integration. | High | árbol repo, `specs/organization-onboarding/*` |
| R-03 | Calidad operacional | Sin CI/lint/format/make targets en develop; verificación automatizada no visible. | Medium | ausencia de archivos de tooling |
| R-04 | Integraciones externas | Supabase/Resend/PostgreSQL/Flyway definidos por TDs pero no integrados ni verificados. | Medium | TD-001/004/007, ausencia de código/config |
| R-05 | Worktrees locales | `odd/worktrees/*` existen localmente con trabajo paralelo; pueden divergir del snapshot de `develop`. | Low | `odd/worktrees/` presente, no rastreado |
| R-06 | Config local | `.env` existe localmente (ignorado). No se inspeccionó; posible riesgo si contiene secretos. | Low | `.gitignore`, presencia de `.env` |