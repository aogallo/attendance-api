# API Documentation

## External HTTP APIs

No hay endpoints HTTP implementados en el snapshot actual de `develop`.

| Endpoint | Method | Status | Evidence |
|----------|--------|--------|----------|
| — | — | Not implemented | No existen `cmd/api`, `internal/httpapi`, `api/openapi.yaml`, handlers ni router. |

## Planned HTTP API (approved, not implemented)

Fuente: TD-002, `specs/organization-onboarding/spec.md`, `specs/organization-onboarding/implementation-plan.md`.

| Planned Area | Contract Status | Notes |
|--------------|-----------------|-------|
| Organization creation/configuration | Proposed in spec/plan, no OpenAPI | P1/P3; requiere auth+MFA Platform Admin; rutas exactas no aprobadas. |
| Invitation issuance/revocation/replacement/resend | Proposed | P3/P5; lifecycle app-owned, separación de Auth Supabase. |
| Invitation acceptance | Proposed | P4; requiere cuenta matching, email verificado por proveedor, TOTP MFA completado. |
| Auth email flows (verification/recovery) | Provider-owned behavior | Supabase Auth; la app no debe duplicar lifecycle de invitaciones. |

**Contrato aprobado por TD-002:** OpenAPI 3.1.x en `api/openapi.yaml`, Swagger UI sobre el mismo contrato; no generarlo desde anotaciones de controlador; exponer/proteger documentación antes de publicar.

## Internal Go APIs (implemented)

### Package `internal/auth`

| Symbol | Kind | Signature / Shape | Purpose | Security/Behavior Notes |
|--------|------|-------------------|---------|-------------------------|
| `ErrUnauthenticated` | sentinel error | `errors.New("unauthenticated")` | Credenciales inválidas/ausentes/no confiables | Mapear a 401; no filtrar detalles sensibles. |
| `ErrMFARequired` | sentinel error | `errors.New("MFA required")` | MFA/AAL2 no satisfecho | Mapear a 403. |
| `ErrUnavailable` | sentinel error | `errors.New("authentication unavailable")` | Fallos de JWKS/red/contexto/verificador downstream | Mapear a 503; no usar claves stale tras expiración de cache. |
| `Principal` | struct | `{Issuer, Subject, SessionID string}` | Identidad administrativa verificada | Sin email/roles; `sub` y `session_id` UUID. |
| `TokenVerifier` | interface | `Verify(context.Context, string) (Principal, error)` | Verificación criptográfica de token | Implementado por `JWTVerifier` y `Authenticator`. |
| `SessionVerifier` | interface | `Verify(context.Context, Principal) error` | Verificación de sesión viva | Debe enforcing revocación, inactividad 30m, máximo 8h (P2). |
| `JWTConfig` | struct | `Issuer, JWKSURL, Audience, Algorithms` | Trust anchors operados por config | HTTPS, sin user/query/fragment; `Audience="authenticated"`; algs ES256/RS256/EdDSA. |
| `NewJWTVerifier` | constructor | `(ctx, JWTConfig) (*JWTVerifier, error)` | Crea verificador lazy JWKS | Sin requests en constructor; rechaza config insegura. |
| `JWTVerifier.Verify` | method | `(ctx, rawToken) (Principal, error)` | Verifica firma/claims/AAL2+AMR/JWKS | Token máx 16KiB; deadline 3s; ignora `jku/x5u`; `kid` desconocido => 401. |
| `NewAuthenticator` | constructor | `(TokenVerifier, SessionVerifier) (*Authenticator, error)` | Compone verificación token+sesión | Rechaza nil/typed-nil. |
| `Authenticator.Verify` | method | `(ctx, rawToken) (Principal, error)` | Verifica token y luego sesión | Errores inesperados se mapean a `ErrUnavailable`; no otorga autoridad de app. |

## Integration Contracts / Boundaries

| Boundary | Direction | Contract | Status |
|----------|-----------|----------|--------|
| Supabase-issued JWT/JWKS | Inbound/external | JWT con issuer/audience configurados, `exp`, `sub` UUID, `session_id` UUID, `aal2`, AMR password+totp | Implementado verificador; integración real/provisión pendiente. |
| Session enforcement | Internal downstream | `SessionVerifier.Verify(ctx, Principal)` | Interfaz definida; implementación P2 faltante. |
| HTTP transport | Upstream caller | Extraer token crudo y mapear sentinelas a Problem JSON | No implementado. |
| Authorization local | Upstream caller | Resolver identidad/autoridad por issuer+subject, no por roles/email del token | No implementado.