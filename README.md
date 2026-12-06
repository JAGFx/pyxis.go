# Pyxis, in Laravel for Go

R&D rewrite of [pyxis](https://github.com/JAGFx/pyxis), a mobile-first personal savings app written with Symfony, in Go with [Laravel for Go](https://laravel.com/go/docs) (beta), keeping pyxis's CQS architecture.

The dev journal carries the whole rewrite: spec, plan, decisions, progress. Start there: [docs/features/rewrite/laravel-go.md](docs/features/rewrite/laravel-go.md).

## Requirements

Docker with Compose, and `make`. Go, Node and the `laravel` CLI run in containers; nothing else is installed on the machine.

## Getting started

```shell
make init
```

It builds the dev image, installs the npm dependencies, creates `.env` with an application key, runs the migrations on MySQL, then starts the app. Open http://localhost:8000.

`make init` runs once; afterwards:

| Command | What it does |
|---|---|
| `make up` / `make down` | Start / stop the app and the database |
| `make logs` | Follow the app logs (server, queue worker, Vite) |
| `make migrate` | Run the migrations |
| `make test` | Run the test suite |
| `make lint` | `gofmt` and `go vet` |
| `make shell` | A shell in the app container |
| `make image` | Build the production image, `pyxis-go:latest` |

Saving a `.go` file rebuilds and restarts the server; frontend changes hot-reload through Vite.

## Running commands

`bin/laravel`, `bin/go` and `bin/npm` run `laravel`, `go` and `npm` in the app container, so the framework docs' commands work as written with the `bin/` prefix:

```shell
bin/laravel route:list
bin/go test ./tests/feature -run Welcome
bin/npm run build
```

The database is published on host port 3307 (`DB_PORT` to change it), user `root`, password `pyxis`, database `pyxis`.
