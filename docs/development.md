# Develop locally without touching shared services

Use Go >=1.26.4 and Docker Compose for the API and its isolated local PostgreSQL. Migrations run only through Flyway; startup never changes the schema or seeds administrative authority.

## Quick path

```sh
make help
make doctor
make db-up
make migrate
# Set DATABASE_URL in this shell (the application does not load .env):
export DATABASE_URL='postgres://attendance:attendance_local_only@127.0.0.1:5432/attendance_dev?sslmode=disable'
make run
```

The API binds `localhost:8080`; open Swagger UI at **http://127.0.0.1:8080/docs/** after `make run`. No second documentation process is required. Administrative writes fail closed until P2 supplies verified session enforcement. There is no development authentication bypass and no administrator bootstrap command.

Compose has harmless local-only defaults; no environment file is required. Optional `.env` overrides are consumed by Compose, not automatically exported to Go. Never put real credentials in tracked files. The default database is `attendance_dev`, user `attendance`, password `attendance_local_only`; PostgreSQL is published only on `127.0.0.1:5432`. Set `POSTGRES_PORT` to avoid a local port conflict and adjust `DATABASE_URL` accordingly.

## Everyday commands

| Command | Effect |
|---|---|
| `make db-up` | Start `postgres`, wait for health with a 60-second bound |
| `make db-down` | Stop Compose services; keep the database volume |
| `make migrate` | Apply `db/migrations/` using the `flyway` service |
| `make migrate-validate` | Check Flyway migration checksums |
| `make run` | Run `cmd/api` and embedded read-only Swagger UI at `http://127.0.0.1:8080/docs/` |
| `make test` | Run uncached short tests (`-short -count=1`) |
| `make test PKG=./internal/organization` | Test one package |
| `make test PKG=./internal/organization RUN=TestCreate` | Select named tests |
| `make test RUN='^TestCreate$$'` | Exact regular expression; Make requires doubled `$` |
| `make test-integration` | Invoke `scripts/test-integration.sh` with isolated test state |
| `make fmt` | Apply gofmt under `api/`, `cmd/` and `internal/`; list changed files and print `Formatting complete.`, or `Go files are already formatted.` if unchanged |
| `make fmt-check` | Reject unformatted Go without modifying files |
| `make lint` | Run pinned golangci-lint against a read-only checkout |
| `make openapi-check` | Lint `api/openapi.yaml` with pinned Redocly in Docker |
| `make check` | Run fmt-check, lint, short tests, and OpenAPI validation in order |
| `sh scripts/test-tooling.sh` | Hermetic tooling/hook behavior tests; requires Python 3 |

Use simple Go package patterns and test regexes, not shell fragments, for `PKG` and `RUN`. Integration is intentionally excluded from the ordinary short test/hook path. Its runner uses a separate Compose project, `POSTGRES_DB=attendance_test`, and `POSTGRES_PORT=0` for a random loopback host port. Never point integration tests at the development database. Ordinary commands do not delete volumes; there is no clean/reset target. Flyway clean is disabled.

Swagger UI and the single `api/openapi.yaml` source are embedded in the API binary. `/docs/` serves the viewer and `/docs/openapi.yaml` serves the exact embedded contract; no CDN, external validator, separate port, Compose docs profile, or `docs-up`/`docs-down` commands are needed. Rebuild/restart after changing the contract or assets (`make run` rebuilds). Try it out and URL-query configuration overrides remain disabled. Documentation does not invoke authentication or business repositories; administrative routes retain their guards. The executable binds loopback only; public deployment needs a separate documentation-exposure decision. See [asset provenance and updates](../internal/apidocs/README.md).

## Explicit hook opt-in

```sh
make hooks-install
```

Installation changes only this repository's `core.hooksPath` to `.githooks`. It refuses a different effective setting, including inherited global configuration or an explicitly empty value; manage an existing hook system manually instead. Reinstallation with `.githooks` is safe. No hook is activated by cloning, tests, or `make check`.

The pre-commit hook runs `make check` and propagates failure. It checks the **working tree**, not a staged snapshot: stage intended changes yourself, and use the same checks in CI. It never formats or stages files. To opt out, run `git config --local --unset core.hooksPath`; inherited configuration then applies again.

## Version pins and compatibility

Registry/release checks during implementation selected these current stable versions:

| Tool | Pin | Evidence / limitation |
|---|---|---|
| PostgreSQL | `postgres:18.7` | Docker Hub `latest` and `18.7` resolved to the same manifest; Linux amd64 and arm64 available |
| Flyway | `flyway/flyway:13.12.2` | GitHub stable release `flyway-13.12.2`; Docker Hub manifest has Linux amd64 and arm64 |
| golangci-lint | `golangci/golangci-lint:v2.15.0` | GitHub latest stable release `v2.15.0`; container bundles its own Go toolchain |
| Swagger UI | Vendored 5.35.0 | JS/CSS embedded from the previously pinned image; no container/runtime dependency. See asset provenance and licenses. |
| Redocly CLI | `redocly/cli:2.80.0` | npm latest stable `2.80.0`; Docker Hub has Linux amd64 and arm64 |

`redgate/flyway:13.12.2` is amd64-only; use the pinned multi-architecture `flyway/flyway` image on Apple Silicon. PostgreSQL 18 stores data beneath `/var/lib/postgresql`, which is the mounted persistent volume location here.

Go 1.26.4 is a **minimum**, not an equality lock. Newer host Go versions may run the API and tests. The linter is deliberately reproducible in its container, so its bundled Go must support the language version declared by `go.mod`; upgrading the module's Go requirement may require an explicit linter-image upgrade. Host Go upgrades do not upgrade the lint container. Docker image pulls and Go dependency downloads require network access on a cold cache. No global tool installation is required.

References: [TD-001](technical-decisions/001-api-foundation.md), [TD-002](technical-decisions/002-application-structure-and-api-contract.md).
