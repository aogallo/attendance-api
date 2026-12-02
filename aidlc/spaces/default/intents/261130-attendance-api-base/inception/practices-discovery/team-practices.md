# Prácticas del Equipo

## Way of Working

- **Integration branch**: develop
- Todo el trabajo de este intent se integra únicamente en `develop`. No se crean otras ramas ni se cambia de rama mientras esté vigente la instrucción del owner.
- Se conservan los cambios existentes del owner: no se descartan ni se sobrescriben durante la reorganización del repositorio.
- El historial disponible muestra trabajo previo en ramas de feature ya fusionadas en `develop`; esa es evidencia histórica, no una autorización para crear ramas nuevas en este intent.

## Walking Skeleton

- Borrador: no ejecutar la ceremonia de esqueleto mínimo en este intent. El scope `classic` activo declara `skeleton: off` y el plan aprobado organiza la entrega por cortes de comportamiento coherentes, no por un corte técnico inicial.
- Pendiente de confirmación en la entrevista.

## Testing Posture

- **Methodology**: test-after
- **Methodology evidence**: el default del scope `classic` establece test-after; el código implementado en `internal/auth` tiene pruebas table-driven con casos negativos de seguridad. El plan aprobado de Organization Onboarding propone observar una prueba fallida antes de implementar comportamientos deterministas, pero esa regla aún no está afirmada como práctica del equipo.
- **Ordering**: implementar cada capa aplicable con comportamiento verificable y después escribir y ejecutar las pruebas de esa capa, salvo confirmación contraria del owner.
- El default del scope `classic` fija un piso de cobertura de línea del 80% y ejecución en CI antes de merge. No hay medición de cobertura ni CI implementada en `develop`.
- Las pruebas existentes de `internal/auth` cubren caminos críticos, errores de red, backoff, cancelación, concurrencia y valores typed-nil.

## Deployment

- Borrador: no hay pipeline de CI/CD ni configuración de despliegue en `develop`; el scope `classic` omite las etapas de CI y operación.
- La política por defecto del framework —despliegue a staging al fusionar y aprobación manual para producción— es una sugerencia, no un hecho afirmado por el equipo.
- Toda acción real contra Supabase, Resend, DNS, hosting o bootstrap privilegiado requiere autorización operativa separada según el plan aprobado.
- Pendiente de confirmación en la entrevista.

## Code Style

- El proyecto usa módulos Go y nombres idiomáticos de Go. No se observa configuración de linter, formateador ni pipeline que los haga cumplir.
- Las decisiones técnicas aprobadas fijan `net/http` sin framework HTTP, SQL explícito con `pgx`, migraciones Flyway versionadas y logging JSON con `log/slog`.
- Borrador: aplicar `gofmt` y convenciones idiomáticas de Go a todo código nuevo; la adopción de un linter automático queda pendiente de confirmación.
