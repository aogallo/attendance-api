# Dependencies

## External Dependencies (Go module)

| Dependency | Version | Kind | Used In | Purpose | Risk / Notes |
|------------|---------|------|---------|---------|--------------|
| `github.com/MicahParks/keyfunc/v3` | v3.9.2 | direct | `internal/auth/jwt.go` | Parseo de JWKS JSON y selección de clave por `kid` para verificación JWT | Librería comunitaria; fijar versión y revisar actualizaciones de seguridad. |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | direct | `internal/auth/jwt.go`, tests | Parseo/validación de JWT con claims y métodos permitidos | Librería comunitaria; superficie crítica de seguridad. |
| `github.com/MicahParks/jwkset` | v0.11.4 | indirect | transitiva de keyfunc | Soporte JWKS/JWK | Actualizar junto con keyfunc. |
| `golang.org/x/time` | v0.15.0 | indirect | transitiva | Utilidades de tiempo/rate (dependencia transitiva) | Sin uso directo observado en código propio. |

## Planned External Dependencies / Services (aprobados, no integrados)

| Dependency / Service | Status | Evidence | Purpose | Notes |
|----------------------|--------|----------|---------|-------|
| PostgreSQL | Approved, not implemented | TD-001 | Persistencia de aplicación | SQL explícito vía `pgx`; sin ORM. |
| `pgx` | Approved, not implemented | TD-001 | Driver/SQL explícito | No aparece en `go.mod` aún. |
| Flyway | Approved, not implemented | TD-001 | Migraciones SQL versionadas | Migraciones en `db/migrations/`; herramienta externa al binario Go. |
| Supabase Auth | Approved, not integrated | TD-004, TD-005 | Autenticación administrativa (email/password + TOTP) | App posee autorización/invitaciones; no crear/provisionar sin aprobación operativa. |
| Resend | Approved, not integrated | TD-007 | Email transaccional | Auth SMTP Supabase + integración API separada para invitaciones; Free plan aprobado como inicio, sin config real. |
| OpenAPI 3.1.x / Swagger UI tooling | Approved, not implemented | TD-002 | Contrato HTTP y documentación | Herramientas de validación/visualización por seleccionar. |

## Internal Dependencies

| From | To | Type | Notes |
|------|----|------|-------|
| `internal/auth/auth.go` (`Authenticator`) | `internal/auth/jwt.go` types/interfaces (`TokenVerifier`, `SessionVerifier`, `Principal`, errores) | intra-package composition | `Authenticator` depende de interfaces; `JWTVerifier` implementa `TokenVerifier`. |
| Tests `internal/auth/*_test.go` | `internal/auth` exported/unexported test seams | same package (`package auth`) | Tests usan constructor no exportado `newJWTVerifier` para inyectar cliente TLS de `httptest`. |

## Cross-Package / Cross-Module Dependencies

- **No hay dependencias entre paquetes internos** más allá del único paquete `internal/auth`.
- **No hay módulos Go adicionales / workspaces** en `develop`.
- **Worktrees locales `odd/worktrees/*`** contienen copias/ramas con más código (observado por listado superficial), pero están fuera del snapshot analizado de `develop` y no se consideran dependencias del módulo actual.

## Dependency Risks

| Risk | Severity | Evidence | Recommendation |
|------|----------|----------|----------------|
| Dependencias de seguridad comunitarias | Medium | `jwt/v5`, `keyfunc/v3` | Monitorear CVEs, fijar versiones, actualizar con pruebas. |
| Integraciones externas críticas no implementadas | High | TD-004/007, spec | Diseñar adaptadores con dobles locales y pruebas de integración autorizadas antes de producción. |
| Ausencia de `pgx`/Flyway en código actual | Medium | TD-001 vs `go.mod` | Añadir solo cuando se implemente slice con persistencia; mantener SQL versionado. |
| Acoplamiento a Supabase Auth semantics | Medium | TD-004, `internal/auth` asume claims AAL/AMR/session_id | Mantener verificación de identidad separada de autorización de aplicación; encapsular proveedor.