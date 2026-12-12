GOCACHE ?= $(CURDIR)/.cache/go-build
GOFLAGS ?=
DATABASE_URL ?= postgres://media_manager:media_manager@localhost:15432/media_manager?sslmode=disable
IMAGE ?= project-mema:local
APP_VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo 0.0.0-dev)
APP_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
APP_SOURCE_URL ?= Not configured

.PHONY: api-generate api-generate-go api-generate-web build check coverage coverage-backend coverage-web db-clean db-wipe db-reset db-seed-local dev dev-api dev-api-watch dev-watch dev-web docker-build docs-build docs-dev docs-install docs-preview format river-migrate sqlc-generate test test-api test-deps test-e2e verify-generated verify-sqlc-generated web-install

.PHONY: check-web check-coverage-tool web-install-frozen test-preview test-recovery verify-subtitle-catalog subtitle-catalog

SUBTITLE_CATALOG_FILES := scripts/generate-subtitle-provider-catalog.go $(wildcard scripts/subtitle_provider_catalog_definitions*.go)

subtitle-catalog:
	GOCACHE=$(GOCACHE) go run $(filter-out %_test.go,$(SUBTITLE_CATALOG_FILES))

verify-subtitle-catalog:
	GOCACHE=$(GOCACHE) go test $(SUBTITLE_CATALOG_FILES)

api-generate: api-generate-go api-generate-web

api-generate-go:
	mkdir -p internal/httpapi
	GOCACHE=$(GOCACHE) go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml

api-generate-web:
	cd web && pnpm run api:generate

sqlc-generate:
	GOCACHE=$(GOCACHE) go run github.com/sqlc-dev/sqlc/cmd/sqlc generate

verify-generated:
	sh scripts/verify-openapi-generated.sh

verify-sqlc-generated:
	sh scripts/verify-sqlc-generated.sh

build: api-generate
	cd web && pnpm run build
	GOCACHE=$(GOCACHE) go build $(GOFLAGS) -o bin/server ./cmd/server

docker-build:
	docker build \
		--build-arg APP_VERSION="$(APP_VERSION)" \
		--build-arg APP_COMMIT="$(APP_COMMIT)" \
		--build-arg APP_SOURCE_URL="$(APP_SOURCE_URL)" \
		-t "$(IMAGE)" .

check: verify-generated verify-sqlc-generated verify-subtitle-catalog test-recovery
	GOCACHE=$(GOCACHE) go test ./...
	$(MAKE) check-web

check-web:
	cd web && pnpm run check
	cd web && pnpm run lint
	cd web && pnpm run format:check

coverage: coverage-backend coverage-web

check-coverage-tool:
	python3 -B -m unittest discover -s scripts -p 'test_file_coverage.py'

coverage-backend: test-deps
	mkdir -p coverage
	GOCACHE=$(GOCACHE) DATABASE_URL="$(DATABASE_URL)" go test ./... -coverpkg=./... -covermode=atomic -coverprofile=coverage/backend.out
	python3 scripts/check_file_coverage.py go coverage/backend.out > coverage/backend.txt

coverage-web:
	cd web && pnpm run test:coverage
	python3 scripts/check_file_coverage.py lcov web/coverage/lcov.info web/coverage/browser/lcov.info > web/coverage/per-file.txt

db-wipe: db-clean

db-clean:
	GOCACHE=$(GOCACHE) DATABASE_URL=$(DATABASE_URL) go run ./cmd/devdb clean

db-reset:
	GOCACHE=$(GOCACHE) DATABASE_URL=$(DATABASE_URL) go run ./cmd/devdb reset

db-seed-local:
	GOCACHE=$(GOCACHE) DATABASE_URL=$(DATABASE_URL) go run ./cmd/devdb seed-local

river-migrate:
	GOCACHE=$(GOCACHE) go run github.com/riverqueue/river/cmd/river migrate-up --database-url "$(DATABASE_URL)"

dev:
	$(MAKE) dev-api-watch & $(MAKE) dev-web & wait

# Host-run development uses the bundled Compose database unless configured otherwise.
dev-api dev-api-watch dev-watch: export MEMA_CONFIG_FILE ?= $(firstword $(wildcard mema.yaml) mema.example.yaml)

dev-api:
	GOCACHE=$(GOCACHE) go run ./cmd/server

dev-api-watch:
	./scripts/dev-api-watch.sh

dev-watch:
	./scripts/dev-watch.sh

dev-web:
	cd web && NVIM_LISTEN_ADDRESS=/tmp/project-mema.nvim LAUNCH_EDITOR=/Users/ntrp/_pws/project-mema/scripts/open-in-nvim.sh pnpm exec vite dev --host 0.0.0.0 --port 15173

docs-install:
	cd docs/website && pnpm install

docs-dev:
	cd docs/website && pnpm exec astro dev --host 0.0.0.0 --port 15174

docs-build:
	cd docs/website && pnpm run build

docs-preview:
	cd docs/website && pnpm exec astro preview --host 0.0.0.0 --port 15174

format:
	gofmt -w cmd internal
	cd web && pnpm run format

test:
	GOCACHE=$(GOCACHE) go test ./...
	cd web && pnpm run test

test-api: test-deps
	GOCACHE=$(GOCACHE) DATABASE_URL=$(DATABASE_URL) go test ./internal/httpapi ./internal/indexers ./internal/metadata

test-deps:
	@docker compose up -d --wait --wait-timeout 60 postgres || { \
		docker compose ps --all postgres; docker compose logs --no-color --tail=80 postgres; exit 1; \
	}

test-e2e:
	cd web && pnpm run e2e

test-recovery:
	python3 -B -m unittest discover -s scripts/recovery

test-preview:
	python3 -B scripts/preview/smoke.py

web-install:
	cd web && pnpm install

web-install-frozen:
	cd web && pnpm install --frozen-lockfile
