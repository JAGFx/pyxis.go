export HOST_UID := $(shell id -u)
export HOST_GID := $(shell id -g)

.PHONY: init build up down restart logs shell migrate test lint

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
