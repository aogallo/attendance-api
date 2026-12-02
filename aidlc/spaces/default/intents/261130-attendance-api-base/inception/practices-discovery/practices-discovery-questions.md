# Preguntas de Prácticas

## Way of Working

- Estado: establecido por evidencia directa del owner.
- Decisión: integrar todo en `develop`, sin ramas adicionales y conservando los cambios existentes.
- No requiere pregunta.

## Walking Skeleton

- Pregunta: ¿Construimos primero un corte end-to-end delgado? Un walking skeleton es una versión mínima que recorre todo el sistema, construida primero para probar que las piezas se conectan antes de implementar las funciones reales.
- Opciones: Sí — construir ese corte primero / No — seguir con cortes por comportamiento.
- Respuesta: pendiente.

## Testing Posture

- Pregunta: ¿Qué orden de trabajo querés para las pruebas? Test-after implementa y luego prueba; test-first escribe una prueba fallida antes de implementar; BDD escribe escenarios de comportamiento antes del código; ATDD define criterios aceptados antes de implementar; custom combina cadencias.
- Opciones: test-after / test-first / bdd / atdd / custom.
- Respuesta: pendiente.

## Deployment

- Pregunta: ¿Qué política de despliegue querés afirmar mientras no existe pipeline? Staging al merge con aprobación manual para producción / Diferir despliegue hasta crear pipeline / Sin despliegue automático por ahora.
- Opciones: staging al merge con aprobación manual para producción / diferir hasta crear pipeline / sin despliegue automático por ahora.
- Respuesta: pendiente.

## Code Style

- Pregunta: ¿Querés exigir un linter automático además de `gofmt`? `gofmt` es el formateador estándar de Go; un linter agrega reglas estáticas automáticas.
- Opciones: solo `gofmt` / `gofmt` más `golangci-lint` en CI / `gofmt` más `golangci-lint` antes de merge, sin CI aún.
- Respuesta: pendiente.
