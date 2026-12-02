# Component Inventory

## Application Components (implemented)

| Component | Type | Path | Responsibility | Dependencies | Notes |
|-----------|------|------|----------------|--------------|-------|
| `JWTVerifier` | Go struct/service | `internal/auth/jwt.go` | Verifica JWT administrativo con trust anchors configurados, allowlist de algoritmos, claims requeridos y JWKS remoto acotado. | `jwt/v5`, `keyfunc/v3`, `net/http`, `context` | No hace red en constructor; cache lazy 5m; no refresca por `kid` desconocido. |
| `Authenticator` | Go struct/service | `internal/auth/auth.go` | Compone `TokenVerifier` + `SessionVerifier`; exige ambos y mapea errores a sentinelas seguras. | Interfaces de `internal/auth` | Fail-closed: typed-nil rechazado; errores inesperados -> `ErrUnavailable`. |
| `Principal` | Data model | `internal/auth/jwt.go` | Identidad verificada mínima (`Issuer`, `Subject`, `SessionID`). | — | Sin email/roles; autoridad local se resuelve fuera. |
| `JWTConfig` | Config model | `internal/auth/jwt.go` | Trust anchors y política de verificación JWT. | — | HTTPS obligatorio, `Audience=authenticated`, algoritmos asimétricos explícitos. |
| `TokenVerifier` / `SessionVerifier` | Interfaces | `internal/auth/jwt.go` | Contratos para verificación criptográfica y de sesión viva. | `context` | Permiten composición y sustitución en tests; P2 debe implementar `SessionVerifier`. |

## Documentation / Governance Components

| Component | Type | Path | Responsibility |
|-----------|------|------|----------------|
| Core domain docs | Knowledge base | `docs/core/*.md` | Definiciones canónicas de Person, Organization, Attendance, Schedule, etc. |
| Product decisions | Decision log | `docs/product-decisions.md` | Decisiones confirmadas, propuestas no aprobadas, preguntas abiertas. |
| Technical decisions | ADR/TD set | `docs/technical-decisions/*.md` | TD-001..TD-007 aceptadas; baseline técnico. |
| Security policy | Policy | `docs/security/administrative-access.md` | Reglas de acceso administrativo, MFA, sesiones, recovery. |
| Email delivery policy | Policy | `docs/operations/email-delivery.md` | Sender/lenguaje, cuota, fallos de entrega. |
| Onboarding spec | Feature spec | `specs/organization-onboarding/spec.md` | Criterios OB-001..OB-036, gates G-01..G-06. |
| Onboarding plan | Delivery plan | `specs/organization-onboarding/implementation-plan.md` | Slices P1-P5+Condicional, gates de diseño/operación. |
| Prompts | Agent prompts | `prompts/*.md` | Flujo opcional SDD para fundación/clarificación/spec. |

## Planned Components (approved by TDs/spec, not implemented)

| Component | Planned Path | Source | Status |
|-----------|--------------|--------|--------|
| API entrypoint | `cmd/api/main.go` | TD-002 | Not present |
| App wiring | `internal/app/` | TD-002 | Not present |
| HTTP router/middleware | `internal/httpapi/` | TD-002 | Not present |
| Organization feature | `internal/organization/` | TD-002 | Not present |
| Invitation feature | `internal/invitation/` | TD-002 | Not present |
| PostgreSQL adapters | `internal/postgres/` | TD-001/002 | Not present |
| OpenAPI contract | `api/openapi.yaml` | TD-002 | Not present |
| SQL migrations | `db/migrations/` | TD-001 | Not present |