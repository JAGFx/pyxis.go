export HOST_UID := $(shell id -u)
export HOST_GID := $(shell id -g)

IMAGE ?= pyxis-go
GOLANGCI_LINT_VERSION := v2.15.0
ACTIONLINT_VERSION := 1.7.12

# Locally, Go and npm run in the app container; the CI sets GO=go NPM=npm to run the same targets on its runner.
GO ?= bin/go
NPM ?= bin/npm

.PHONY: init build up down restart logs shell migrate seed import test lint image smoke ci

init: build ## First run: image, dependencies, .env, database with the demo data
	@bin/npm ci
	@test -f .env || bin/laravel key:generate
	@$(MAKE) seed
	@$(MAKE) up

build:
	@docker compose build --pull

up:
	@docker compose up -d

down:
	@docker compose down --remove-orphans

restart: down up

logs:
	@docker compose logs -f app

shell:
	@bin/in-app bash

migrate:
	@bin/laravel migrate

seed: ## Rebuild the dev database with the demo data: pyxis's fixtures and scenarios
	@bin/laravel migrate:fresh --seed

import: ## Rebuild the dev database with a pyxis dump's data (pyxis at master): make import DUMP=<file>
	@test -f "$(DUMP)" || { echo 'Usage: make import DUMP=<pyxis dump .sql>'; exit 1; }
	@docker compose exec -T db sh -c 'MYSQL_PWD="$$MYSQL_ROOT_PASSWORD" mysql -uroot -e "drop database if exists pyxis_source; create database pyxis_source"'
	@docker compose exec -T db sh -c 'MYSQL_PWD="$$MYSQL_ROOT_PASSWORD" mysql -uroot --default-character-set=utf8mb4 pyxis_source' < "$(DUMP)"
	@bin/laravel migrate:fresh
	@bin/laravel pyxis:import

test: ## Go tests on MySQL, with the race detector
	@$(GO) test -race ./...

lint: ## golangci-lint (gofmt, go vet included), frontend lint, format and types, GitHub workflows
	@$(GO) run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run
	@$(NPM) run check
	@$(NPM) run types:check
	@for workflow in .github/workflows/*.yaml; do \
		docker run --rm -i rhysd/actionlint:$(ACTIONLINT_VERSION) -stdin-filename "$$workflow" - < "$$workflow" || exit 1; \
	done

image: ## Production image, tagged $(IMAGE):latest
	@docker build --pull --platform linux/amd64 -f docker/Dockerfile --target prod \
		--build-arg VERSION="$$(git describe --tags --always --dirty)" \
		--build-arg REVISION="$$(git rev-parse HEAD)" \
		--build-arg CREATED="$$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
		-t $(IMAGE):latest .

smoke: ## Start the production image with a throwaway MySQL and check it serves
	@docker/smoke-test.sh $(IMAGE):latest

ci: lint test image smoke ## Everything the CI checks
