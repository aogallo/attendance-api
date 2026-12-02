# Business Overview

## Purpose

Attendance API v2 es la nueva implementación de una plataforma de asistencia configurable para organizaciones de distintos contextos (escuelas, empresas, gimnasios, etc.). El núcleo debe permanecer **industry-neutral**: no absorber reglas de nómina, membresías, control de acceso físico o procesos sectoriales.

## Current State

- **Repositorio brownfield en documentación, greenfield en implementación de aplicación.** Existen fundamentos técnicos aprobados (TD-001..TD-007), políticas de producto/seguridad/operaciones y una spec/plan de Organization Onboarding aprobados por el owner.
- **Código productivo actual:** solo `internal/auth` (P1) implementa verificación de identidad administrativa JWT/JWKS y composición fail-closed con `SessionVerifier`. No hay endpoints HTTP, persistencia, migraciones, OpenAPI, integración Supabase/Resend ni bootstrap operativo.
- **Fuera de alcance en repo:** API v1 y cliente existente; no se inspeccionan ni se asume su comportamiento interno.

## Core Business Concepts

| Concept | Business Meaning | Key Rule |
|---------|------------------|----------|
| Organization | Límite de cliente/contexto de asistencia | Datos y administración aislados por organización. |
| Person | Individuo cuya asistencia puede registrarse dentro de una organización | No se comparte/auto-vincula entre organizaciones; no es cuenta admin por sí mismo. |
| Platform Administrator | Rol de operación de plataforma | Crea/configura organizaciones e invita admins; no participa en asistencia ni tiene Person/schedule. |
| Organization Administrator | Rol administrativo de una organización | Puede solo administrar, o también participar en asistencia con Person+schedule dentro de la misma org; sin segundo login por combinar responsabilidades. |
| Attendance | Registro confirmado de captura exitosa | Cada captura exitosa crea evento separado; intento fallido no cuenta como asistencia. |
| Attendance Capture Attempt | Intento no exitoso | Se registra separado; nunca se convierte en Attendance confirmada. |
| Attendance Method | Cómo se identifica/inicia captura (PIN, huella, facial) | Separado de tipo de evento; facial es primer/único método del primer release, no auto-habilitado. |
| Attendance Event Type | Propósito de captura exitosa cuando el flujo lo distingue | No inferir entrada/salida/pausa por secuencia o conteo. |
| Schedule | Horario esperado personal obligatorio | Pertenece a Person, no a establecimiento; referencia para reportes de tardanza/salida temprana/ausencia; mismatch no bloquea captura exitosa. |
| Establishment | Lugar físico asociado a organización | Contexto opcional para ubicación; opening hours no reemplazan schedule personal. |
| Location Validation | Validación opcional de proximidad | Si no hay ubicación, la asistencia puede registrarse pero no se marca como ubicación validada. |

## Key Business Flows

### 1. Organization Onboarding (spec aprobada, implementación pendiente)
- Platform Admin autenticado con email/password + TOTP MFA crea organización (nombre + email admin inicial requerido).
- Puede diferir emisión de invitación y configuración de perfil de asistencia; antes de registrar asistencia debe completarse configuración (>=1 método soportado, exactamente 1 modo de registro, decisión explícita de validación de ubicación).
- Invitaciones: vinculadas a org+email, 15 min desde creación de registro, single-use, reemplazo/revocación explícitos solo por Platform Admin, resend manual sin extender vigencia.
- Aceptación: cuenta matching, email verificado por proveedor, TOTP MFA completado; no crea Person/schedule/enrollment.

### 2. Attendance Capture (flujo principal documentado, no implementado)
- Primer release: modo asistencia en dispositivo compartido activado por Organization Admin con MFA; sesión capture-only con alcance de organización.
- Personas ordinarias no requieren login individual; identificación facial prevista como primer método.
- Capturas exitosas crean Attendance; fallidas crean Attendance Capture Attempt.
- Ubicación opcional; horario personal usado para reportes, no para rechazar captura exitosa.

## Business Rules / Invariants

- Núcleo industry-neutral y aislamiento estricto por organización.
- Separación de autoridad administrativa vs participación en asistencia.
- No inferir significado de evento por orden/conteo de capturas.
- Cambios de configuración aplican prospectivamente; no reescriben historial de asistencia.
- Métodos deshabilitados no pueden producir capturas exitosas futuras.
- Validación de ubicación no disponible no bloquea asistencia; tampoco afirma validación exitosa.

## Open Product Questions (from `docs/product-decisions.md`)

Asignación/selección de método cuando hay varios; enrollment/recovery por método; tipos de evento del primer release y UI de selección; precedencia config organización/persona; radio/comportamiento de ubicación; fórmulas de reportes (feriados, TZ, solapes, excepciones); visibilidad/retención de errores; matriz detallada de permisos; comportamiento al re-habilitar método; lifecycle de establecimientos; asignación/selección de schedules; lifecycle de sesión de modo asistencia y reauth; resolución de contexto de establecimiento sin binding permanente.