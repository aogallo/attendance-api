SHELL := /bin/sh
.DEFAULT_GOAL := help
PKG ?= ./...
RUN ?=
GOLANGCI_IMAGE := golangci/golangci-lint:v2.15.0
REDOCLY_IMAGE := redocly/cli:2.80.0
GO_FILES = $(shell find api cmd internal -type f -name '*.go' 2>/dev/null)

.PHONY: help doctor db-up db-down migrate migrate-validate run test test-integration fmt fmt-check lint openapi-check check hooks-install
help:
	@printf '%s\n' \
	  'doctor             Check Go >=1.26.4, Docker and Compose' \
	  'db-up              Start local PostgreSQL; bounded health wait' \
	  'db-down            Stop local services; preserve database volume' \
	  'migrate            Apply Flyway migrations (db-up first)' \
	  'migrate-validate   Validate migration checksums' \
	  'run                Run API; Swagger at http://127.0.0.1:8080/docs/ (read-only)' \
	  'test               Short uncached tests; PKG=./... RUN=TestName' \
	  'test-integration   Isolated disposable Compose database tests' \
	  'fmt / fmt-check    Format Go with feedback / check without changes' \
	  'lint               Run pinned golangci-lint in Docker' \
	  'openapi-check      Validate api/openapi.yaml with pinned Redocly' \
	  'check              fmt-check, lint, test, openapi-check (in order)' \
	  'hooks-install      Opt in to repository-local pre-commit hook' \
	  'Tooling tests: sh scripts/test-tooling.sh (requires Python 3)'

doctor:
	@version=$$(go version) || exit 1; printf '%s\n' "$$version" | awk '{v=$$3; sub(/^go/, "", v); split(v,a,"."); if (!(a[1]>1 || (a[1]==1 && (a[2]>26 || (a[2]==26 && a[3]>=4))))) {print "Go >= 1.26.4 required" > "/dev/stderr"; exit 1} print $$0}'
	@docker compose version
	@docker info --format '{{.OSType}}/{{.Architecture}}'
	@printf '%s\n' 'Tool images: $(GOLANGCI_IMAGE), $(REDOCLY_IMAGE)' 'Newer Go is allowed; lint uses its pinned container toolchain (see docs/development.md).'

db-up:
	@docker compose up -d --wait --wait-timeout 60 postgres

db-down:
	@docker compose down

migrate:
	@docker compose run --rm flyway migrate

migrate-validate:
	@docker compose run --rm flyway validate

run:
	@go run ./cmd/api

test:
	@go test -short -count=1 $(if $(RUN),-run '$(RUN)') $(PKG)

test-integration:
	@sh scripts/test-integration.sh

fmt:
	@files=$$(gofmt -l -w $(GO_FILES)) || exit 1; \
	if [ -n "$$files" ]; then \
		printf '%s\n' 'Formatted Go files:' "$$files" 'Formatting complete.'; \
	else \
		printf '%s\n' 'Go files are already formatted.'; \
	fi

fmt-check:
	@files=$$(gofmt -l $(GO_FILES)) || exit 1; if [ -n "$$files" ]; then printf '%s\n' "$$files"; printf '%s\n' 'Run make fmt' >&2; exit 1; fi

lint:
	@docker run --rm -v "$(CURDIR):/app:ro" -w /app -e GOCACHE=/tmp/go-build -e GOLANGCI_LINT_CACHE=/tmp/golangci-lint $(GOLANGCI_IMAGE) golangci-lint run

openapi-check:
	@docker run --rm -v "$(CURDIR):/spec:ro" -w /spec $(REDOCLY_IMAGE) lint --config .redocly.yaml api/openapi.yaml

# Recipes rather than prerequisites keep checks ordered even with make -j.
check:
	@$(MAKE) --no-print-directory fmt-check
	@$(MAKE) --no-print-directory lint
	@$(MAKE) --no-print-directory test
	@$(MAKE) --no-print-directory openapi-check

hooks-install:
	@sh scripts/install-hooks.sh
