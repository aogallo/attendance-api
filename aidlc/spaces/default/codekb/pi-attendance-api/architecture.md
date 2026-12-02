# Architecture

## System Overview

El sistema objetivo es **Attendance API v2**: una API Go multi-tenant lógica (aislamiento por organización) para asistencia configurable. En `develop`, la arquitectura implementada es mínima: un paquete de **verificación de identidad administrativa** (`internal/auth`) sin transporte HTTP, sin persistencia y sin wiring de aplicación.

```mermaid
flowchart LR
    subgraph Current["Estado actual (develop)"]
        Caller["Caller futuro / tests"] --> Authenticator["internal/auth.Authenticator"]
        Authenticator --> JWT["JWTVerifier"]
        JWT --> JWKS["JWKS remoto HTTPS\n(configurado)"]
        Authenticator --> Session["SessionVerifier\n(interfaz, P2 pendiente)"]
    end
```

## Target Architecture (approved by TDs, not implemented)

```mermaid
flowchart TB
    Client["Admin/Client"] --> HTTP["net/http + internal/httpapi"]
    HTTP --> C["Controllers\n(internal/organization, internal/invitation)"]
    C --> S["Services\n(use cases, reglas de negocio)"]
    S --> R["Repository interfaces\n(feature-owned)"]
    R --> P["Postgres adapters\ninternal/postgres + pgx"]
    P --> DB["PostgreSQL\nFlyway SQL migrations"]
    HTTP --> Auth["Auth integration\nSupabase Auth + local authorization"]
    S --> Mail["Email delivery\nResend via app integration / Auth SMTP"]
```

## Architectural Patterns

| Pattern | Status | Evidence | Notes |
|---------|--------|----------|-------|
| Layered Controller/Service/Repository | Approved, not implemented | TD-002 | Controllers HTTP; services reglas; repos interfaces por feature; adapters pgx concretos. |
| Feature-oriented packages | Approved, not implemented | TD-002 | `internal/organization`, `internal/invitation` previstos. |
| Dependency inversion via small interfaces | Implemented in auth | `TokenVerifier`, `SessionVerifier` | `Authenticator` compone interfaces; facilita tests y P2. |
| Fail-closed security | Implemented in auth | `NewAuthenticator`, `NewJWTVerifier`, error mapping | Config insegura/deps faltantes rechazan; errores inesperados no exponen detalle. |
| Explicit boundary to external IdP | Approved/partially implemented | TD-004, `internal/auth` | JWT verifica identidad; autorización y datos de negocio quedan en app. |
| Contract-first API | Approved, not implemented | TD-002 | OpenAPI 3.1.x como contrato explícito. |

## Component Relationships

| Component | Relationship | Component | Notes |
|-----------|--------------|-----------|-------|
| `Authenticator` | depends on | `TokenVerifier` | Verificación criptográfica primero. |
| `Authenticator` | depends on | `SessionVerifier` | Rechaza si sesión inválida/no disponible. |
| `JWTVerifier` | implements | `TokenVerifier` | Usa JWKS y claims firmadas. |
| `JWTVerifier` | fetches | JWKS endpoint | HTTPS, timeout 3s, 1MiB, cache 5m, backoff 5s. |
| Future HTTP layer | should call | `Authenticator` | Nunca JWT solo para writes administrativos. |
| Future services | should own | business rules/invariants | Invitaciones, aislamiento org, lifecycle. |
| Future postgres adapters | implement | feature repositories | SQL explícito, sin ORM. |

## Interaction Diagrams

### Implemented: Administrative token verification (P1)

```mermaid
sequenceDiagram
    participant C as Caller/Transport (futuro)
    participant A as Authenticator
    participant T as JWTVerifier
    participant J as JWKS HTTPS
    participant S as SessionVerifier (P2)

    C->>A: Verify(ctx, rawToken)
    A->>T: Verify(ctx, rawToken)
    T->>T: Validate shape/size/config/claims
    alt JWKS cache expired
        T->>J: GET JWKS (bounded, no redirect)
        J-->>T: JWKS JSON / error
    end
    T-->>A: Principal / ErrUnauthenticated / ErrMFARequired / ErrUnavailable
    alt token valid
        A->>S: Verify(ctx, Principal)
        S-->>A: nil / error
    end
    A-->>C: Principal or sentinel error
```

### Planned: Organization onboarding (spec, not implemented)

```mermaid
flowchart TD
    P["Platform Admin (MFA)"] --> Create["Create Organization\nname + intended admin email"]
    Create --> Config["Optional pre-acceptance config\nmethods/mode/location"]
    Create --> Invite["Issue invitation\n15m from record creation"]
    Invite --> Deliver["Email delivery\nResend/app integration"]
    Invite --> Accept["Invitee accepts\nmatching account + verified email + TOTP"]
    Accept --> Check{"Invitation eligible?\nnot expired/consumed/replaced/revoked"}
    Check -->|Yes| Grant["Assign org admin role\nconsume invitation atomically"]
    Check -->|No| Reject["Reject without granting authority"]
    Invite --> Replace["Explicit replace/revoke\nPlatform Admin only"]
```

## Security Architecture (current + approved)

- **Identidad ≠ autoridad:** `Principal` no contiene roles/email; la autoridad local se debe resolver por issuer+subject y asignaciones de aplicación.
- **MFA requerida:** JWT debe demostrar `aal2` y AMR `password`+`totp` para identidad administrativa.
- **Sesión viva requerida:** P1 no es suficiente para writes; P2 debe enforcing revocación, inactividad 30m y máximo 8h.
- **Aislamiento por organización:** regla de dominio/política; aún no implementada en código de aplicación.
- **Secretos/suministro:** no exponer credenciales; trust anchors por configuración; sin fetch a `jku/x5u`.

## Architectural Risks

| Risk | Impact | Evidence | Mitigation direction |
|------|--------|----------|----------------------|
| Falta P2 session enforcement | Alto | `docs/p1-identity.md`, `internal/auth` | Implementar `SessionVerifier` con estado confiable antes de writes. |
| No hay app wiring/HTTP/DB | Alto | repo snapshot | Implementar slices P1+ según plan aprobado, con gates. |
| Complejidad de lifecycle de invitaciones | Alto | spec OB-017..023 | Transacciones/serialización explícitas; pruebas de concurrencia y fallos. |
| Dependencia de comportamiento real de proveedores | Medio | TD-004/007 | Dobles locales + verificación en entorno autorizado separado. |