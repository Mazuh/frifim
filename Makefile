SHELL := /bin/sh
GO ?= go
MOCKUP_PORT ?= 8765
DOCS_PORT ?= 8766
COVERAGE_MIN ?= 80
TOOLS := $(CURDIR)/.tools
ENV := $(if $(wildcard .env),.env,.env.example)
COMPOSE := docker compose --env-file $(ENV) -f deployments/compose.dev.yml
WITH_ENV := set -a; . ./$(ENV); set +a;
.PHONY: setup tools dev mockups docs generate build test test-integration test-coverage lint fmt db-up mail-up db-down migrate-up migrate-down migrate-status migrate-create clean build-linux
setup: tools
	@test -f .env || cp .env.example .env
	$(GO) mod download
	$(MAKE) generate

tools:
	mkdir -p $(TOOLS)
	GOBIN=$(TOOLS) $(GO) install github.com/a-h/templ/cmd/templ@v0.3.1118
	GOBIN=$(TOOLS) $(GO) install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0
	GOBIN=$(TOOLS) $(GO) install github.com/air-verse/air@v1.68.0
	GOBIN=$(TOOLS) $(GO) install github.com/pressly/goose/v3/cmd/goose@v3.30.2
	sh scripts/frontend-tools.sh

generate:
	$(TOOLS)/templ generate
	$(TOOLS)/sqlc generate
	$(TOOLS)/tailwindcss -i internal/assets/input.css -o internal/assets/static/app.css --minify

dev: db-up mail-up generate
	$(MAKE) migrate-up
	$(WITH_ENV) sh scripts/dev.sh

mockups:
	python3 -m http.server "$(MOCKUP_PORT)" --bind 0.0.0.0 --directory mockups

docs:
	python3 -m http.server "$(DOCS_PORT)" --bind 0.0.0.0 --directory docs/landing

build: generate
	mkdir -p bin
	CGO_ENABLED=0 $(GO) build -trimpath -o bin/frifim ./cmd/server

build-linux: generate
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -o bin/frifim-linux-amd64 ./cmd/server
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -o bin/frifim-linux-arm64 ./cmd/server

test:
	$(GO) test ./...

test-integration: db-up
	$(MAKE) migrate-up
	$(WITH_ENV) $(GO) test -tags=integration -count=1 ./...

test-coverage: db-up
	$(MAKE) migrate-up
	mkdir -p tmp/coverage
	$(WITH_ENV) $(GO) test -tags=integration -count=1 -covermode=atomic -coverpkg=./... -coverprofile=tmp/coverage/all.out ./...
	sh scripts/coverage.sh "$(GO)" tmp/coverage/all.out "$(COVERAGE_MIN)"

lint:
	$(GO) vet ./...
	@test -z "$$(gofmt -l cmd internal db)"

fmt:
	$(GO) fmt ./...
	$(TOOLS)/templ fmt .

db-up:
	$(COMPOSE) up -d --wait db

mail-up:
	$(COMPOSE) up -d --wait mail

db-down:
	$(COMPOSE) down

migrate-up migrate-down migrate-status:
	$(WITH_ENV) $(GO) run ./cmd/server migrate $(@:migrate-%=%)

migrate-create:
	@test -n "$(name)" || (echo 'Usage: make migrate-create name=example'; exit 1)
	$(TOOLS)/goose -dir db/migrations create "$(name)" sql

clean:
	rm -rf bin tmp
