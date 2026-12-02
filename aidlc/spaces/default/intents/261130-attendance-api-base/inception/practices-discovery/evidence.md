# Evidencia de Prácticas

## Participantes

- Lead: `aidlc-pipeline-deploy-agent`. Los dos intentos de delegación fallaron por límite de uso del proveedor; el conductor produjo el borrador en la conversación actual con la autorización `Run it here`.
- Colaboradores de soporte: ninguno. El scope `classic` activo declara `collaborators: off`, por lo que no se emitieron contribuciones de quality, developer ni devsecops.

## Fuentes inspeccionadas

- `aidlc/spaces/default/intents/261130-attendance-api-base/aidlc-state.md`: proyecto brownfield, scope `classic`, Learnings on, Collaborators off, rama de integración deducida de la instrucción del owner.
- `git log --all --date=short --pretty=format:'%h %ad %d %s' -40`: historial con ramas de feature ya fusionadas en `develop` y commits locales preservados en worktrees.
- `git status --short --branch`: repositorio en `develop`, con cambios preexistentes del owner en `.gitignore` y `AGENTS.md`, y directorios no rastreados `.aidlc/`, `.opencode/`, `aidlc/`, `odd/` y `opencode.json`.
- `go.mod`: módulo Go `github.com/aogallo/attendance-api`, Go 1.26.4, dependencias JWT/JWKS.
- `README.md` y `docs/agent-workflow.md`: SDD opcional, una sola fuente de verdad documental, verificación real y reglas de propiedad de documentos.
- `specs/organization-onboarding/implementation-plan.md`: entrega incremental por slices P1–P5, pruebas sin herramienta ejecutable aún, autorización operativa separada y registro de evidencia real.
- `aidlc/spaces/default/codekb/pi-attendance-api/code-quality-assessment.md`: pruebas table-driven y negativas en `internal/auth`; ausencia de runtime, persistencia, OpenAPI, CI, lint y configuración de cobertura.
- `aidlc/spaces/default/codekb/pi-attendance-api/technology-stack.md`: Go, `net/http` planeado, `pgx`, PostgreSQL, Flyway, OpenAPI 3.1.x, `log/slog`, Supabase y Resend aprobados pero no integrados.
- `aidlc/spaces/default/codekb/pi-attendance-api/code-structure.md`: único código productivo en `internal/auth`; documentación y specs como mayoría del repositorio.
- `.aidlc/scopes/aidlc-classic.md`: `skeleton: off`, `collaborators: off`, `learnings: on`, `guard_policy: off`, CI y etapas de operación omitidas.
- `aidlc/active-memory/org.md`: defaults de framework para branch de integración, walking skeleton, testing, deployment y estilo de código; tratados como sugerencias, no como práctica afirmada del equipo.

## Inferencias

- La restricción de trabajar solo en `develop` y conservar cambios existentes viene directamente del owner, no del historial de ramas.
- El enfoque de entrega por slices y la disciplina de documentación/verificación están aprobados por el owner en el plan de Organization Onboarding.
- El estilo Go es idiomático y usa `gofmt` por convención del lenguaje; no hay evidencia de linter obligatorio.
- No hay evidencia de pipeline de CI/CD, cobertura ejecutada, formato o análisis estático automatizado en `develop`.

## Incertidumbre pendiente de entrevista

- Si se adopta o no la ceremonia de esqueleto mínimo para futuros trabajos, pese a que el scope activo la desactiva.
- Si la metodología de pruebas será test-after, test-first/BDD/ATDD o una combinación, y si el piso de cobertura del 80% debe quedar como regla del equipo.
- Si se adopta la política de staging al merge con aprobación manual para producción, o se difiere hasta crear pipeline.
- Si se incorpora un linter automático además de `gofmt` y cuándo se exigiría.
