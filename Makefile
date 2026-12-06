export HOST_UID := $(shell id -u)
export HOST_GID := $(shell id -g)

IMAGE ?= pyxis-go

.PHONY: init build up down restart logs shell migrate test lint image

init: build ## First run: image, dependencies, .env, database
	@bin/npm ci
	@test -f .env || bin/laravel key:generate
	@bin/laravel migrate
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

test:
	@bin/go test ./...

lint:
	@bin/in-app sh -c 'files=$$(gofmt -l $$(go list -f "{{.Dir}}" ./...)); test -z "$$files" || { echo "gofmt:"; echo "$$files"; exit 1; }'
	@bin/go vet ./...

image: ## Production image, tagged $(IMAGE):latest
	@docker build --pull --platform linux/amd64 -f docker/Dockerfile --target prod \
		--build-arg VERSION="$$(git describe --tags --always --dirty)" \
		--build-arg REVISION="$$(git rev-parse HEAD)" \
		--build-arg CREATED="$$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
		-t $(IMAGE):latest .
