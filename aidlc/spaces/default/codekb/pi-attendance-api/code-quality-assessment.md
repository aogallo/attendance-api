# Code Quality Assessment

## Overall Assessment

**Calidad del código implementado (`internal/auth`) es buena para un slice P1 aislado**, con pruebas claras y controles de seguridad defensivos. **La calidad de entrega del producto es incompleta**: la mayor parte de la arquitectura aprobada (HTTP, DB, migraciones, OpenAPI, integraciones, P2) no está implementada en `develop`.

## Strengths

| Area | Evidence | Assessment |
|------|----------|------------|
| Security boundaries | `internal/auth/jwt.go`, `auth.go` | Rechazo de config insegura, HTTPS-only JWKS, sin redirects, límites de tamaño/tiempo, sentinelas de error, sin roles/email en `Principal`. |
| Test design | `internal/auth/*_test.go` | Table-driven, casos negativos de seguridad, fallos de red, backoff, cancelación, concurrencia, typed-nil. |
| Domain/policy documentation | `docs/**`, `specs/**`, TDs | Alto nivel de claridad en reglas, invariantes y gates. |
| Separation of concerns (actual) | `TokenVerifier`/`SessionVerifier` | Facilita introducir P2 sin cambiar contrato principal. |

## Gaps / Weaknesses

| Area | Evidence | Severity | Notes |
|------|----------|----------|-------|
| No application runtime | ausencia de `cmd/`, `internal/app`, `internal/httpapi` | High | No se puede ejercer flujo end-to-end. |
| No persistence/migrations | ausencia de `db/migrations`, `internal/postgres`, `pgx` en go.mod | High | TD-001 aprobado pero no materializado. |
| No API contract artifact | ausencia de `api/openapi.yaml` | High | TD-002 requiere contrato explícito. |
| No CI/lint/format config | ausencia de workflows, golangci, Makefile | Medium | Calidad no enforceada automáticamente. |
| Session enforcement missing | `SessionVerifier` solo interfaz | High | Riesgo conocido P2; JWT solo no autoriza writes. |
| Real integrations unverified | Supabase/Resend no integrados | Medium | Riesgo de brecha entre dobles locales y comportamiento proveedor. |
| Documentation-to-code drift risk | Spec/plan extensos vs código mínimo | Medium | Requiere disciplina de actualización por slice. |

## Test Coverage Signals

| Scope | Evidence | Signal |
|-------|----------|--------|
| `internal/auth` | 3 archivos de test, ~354 LOC de tests para ~241 LOC de producción | Buena cobertura de caminos críticos y errores; no hay métrica de cobertura ejecutada aquí. |
| Resto del sistema | No hay código | N/A; brecha total de implementación. |

**No se ejecutaron tests** en esta corrida (solo análisis estático/lectura). `docs/p1-identity.md` sugiere `go test ./internal/auth -count=1` y `-race`.

## Maintainability / Complexity

- **Baja complejidad actual:** un paquete pequeño, interfaces claras, nombres explícitos.
- **Complejidad futura alta:** onboarding tiene invariantes de lifecycle, concurrencia, expiración, delivery y seguridad (OB-017..036, G-02..G-06). Requiere diseño cuidadoso de transacciones y pruebas deterministas.
- **Riesgo de acoplamiento a proveedor:** claims Supabase (AAL/AMR/session_id) están embebidos en verificación; mantener adaptadores/bordes claros.

## Security / Operational Readiness

| Control | Status | Notes |
|---------|--------|-------|
| Secret handling en código | Good | No secretos hardcodeados observados; config inyectada. |
| Input/bounds | Good | Token 16KiB, JWKS 1MiB, timeout 3s, HTTPS-only. |
| Error hygiene | Good | Sentinelas seguras; no filtra token/raw provider errors. |
| MFA claim check | Partial by design | Verifica claims firmadas; no sustituye sesión viva ni controles P2. |
| Audit/logging implementation | Missing | TD-006 aprobado; no hay logger de app implementado. |
| CI/security scanning | Missing | No evidencia de pipeline. |

## Technical Debt / Recommended Focus

1. **Implementar P2 session enforcement** antes de exponer writes administrativos.
2. **Crear esqueleto mínimo P1** (Go module wiring, HTTP, OpenAPI, migraciones, test harness) alineado a TD-001/002.
3. **Agregar CI** con `go test`, `-race` donde aplique, lint/format y validación OpenAPI.
4. **Definir contratos de integración** para Supabase/Resend con dobles y pruebas de proveedor autorizadas.
5. **Mantener trazabilidad spec→tests** (OB/G IDs) desde el primer slice implementado.