# Pyxis, in Laravel for Go

R&D rewrite of [pyxis](https://github.com/JAGFx/pyxis), a mobile-first personal savings app written with Symfony, in Go with [Laravel for Go](https://laravel.com/go/docs) (beta), keeping pyxis's CQS architecture.

The dev journal carries the whole rewrite: spec, plan, decisions, progress. Start there: [docs/features/rewrite/laravel-go.md](docs/features/rewrite/laravel-go.md).

## Where it stands

2026-12-07: the base and the five domains are done, the operations are done (transfer, balancing, periodic entries, the budgets' history and the home page), the demo data loads locally, a pyxis database is imported locally; the journal's plan has the detail.

| Part | State |
|---|---|
| Dev environment | Docker, `make init` then `make up`, Go rebuilt and views reloaded on save |
| Production image | Self-sufficient (waits for MySQL, dumps, migrates), the scheduler in a second container, `docker/compose.prod.yaml` |
| CI | Lint and tests on every push, on GitHub; the production image built, checked and published on `v*` tags; `make ci` checks all of it locally |
| CQS bus | `cqs.Dispatch` and `cqs.Ask`: validation, a transaction for commands, logs |
| Data model | pyxis's seven tables, their models and factories |
| Interface | pyxis's layout and theme, the menu and its navigation, French error pages, htmx and Stimulus |
| Accounts | Listed, created, renamed, disabled and enabled again, searched; each account's split between spending, provisions and assignments |
| Budgets | Listed with the past years' carry-over, created, changed, disabled and enabled again, searched; each budget's split by account |
| Assignments | Listed with their balance and target, created and changed within what their account has left, removed, searched |
| Entries | Listed newest first, six per page, a flag as a badge; the balance of all the accounts at the top of every page; entered and changed within their assignment's balance, removed, searched by name, type, flags, account and budget |
| Periodic entries | Listed with their monthly total, type and day; created and changed, a « Balance » feeding an assignment or a provision split over budgets; removed, searched by state, name and type; applied each day at 14:00 UTC by the scheduler, a « Balance » as one entry, a provision as each budget's monthly share, flagged « Entrée périodique » |
| Transfers | An amount moved on an account between two budgets, or with the spending, from the balance's button: two entries flagged « Transfert » |
| Balancing | What the past years left on a budget for an account brought back to its spending, from the budget's actions: two entries flagged « Équilibrage » |
| Budgets' history | Each 1 January at 01:00 UTC, the scheduler records the past year of each budget spent on: its spending against its amount |
| Home page | « Statistiques »: each budget's spending of the year against its amount, its balance and a progress ring; a past year picked from the histories |
| Demo data | pyxis's dev fixtures and its scenarios to check by hand, the same at each load, dated from the day of the load: `make seed` |
| pyxis data | A dump of a pyxis database at `master` copied as it is into the dev database: `make import DUMP=<file>`; no production switch for now, Laravel for Go being in beta |

Next: the transfer's target budget no longer offering its source budget (6.1).

## Requirements

Docker with Compose, and `make`. Go, Node and the `laravel` CLI run in containers; nothing else is installed on the machine.

## Getting started

```shell
make init
```

It builds the dev image, installs the npm dependencies, creates `.env` with an application key, builds the database on MySQL with the demo data (pyxis's dev fixtures and its scenarios to check by hand), then starts the app. Open http://localhost:8000.

The interface is mobile first, as pyxis: in a desktop browser, open the developer tools' device toolbar (F12, then Ctrl+Shift+M) at a phone width. The logo at the bottom opens the navigation; any unknown URL shows the 404 page. The styles and scripts come from Vite's dev server on port 5173, which `make up` starts with the app: a page without style means it is not running (`make logs`).

`make init` runs once; afterwards:

| Command | What it does |
|---|---|
| `make up` / `make down` | Start / stop the app and the database |
| `make logs` | Follow the app logs (server, queue worker, Vite) |
| `make migrate` | Run the migrations |
| `make seed` | Rebuild the dev database with the demo data, its rows lost |
| `make import DUMP=<file>` | Rebuild the dev database with the data of a pyxis dump, pyxis at `master` (its 26 migrations); an older one is refused |
| `make test` | Run the Go tests on MySQL, with the race detector |
| `make lint` | golangci-lint (`gofmt`, `go vet` included), frontend lint, format and types, actionlint on the workflows |
| `make shell` | A shell in the app container |
| `make image` | Build the production image, `pyxis-go:latest` |
| `make smoke` | Start the production image beside a throwaway MySQL and check it serves |
| `make ci` | Before a commit: lint, tests, image and smoke test |

Saving a `.go` file rebuilds and restarts the server; frontend changes hot-reload through Vite.

## Running commands

`bin/laravel`, `bin/go` and `bin/npm` run `laravel`, `go` and `npm` in the app container, so the framework docs' commands work as written with the `bin/` prefix:

```shell
bin/laravel route:list
bin/go test ./tests/feature -run Home
bin/npm run build
```

The database is published on host port 3307 (`DB_PORT` to change it), user `root`, password `pyxis`, database `pyxis`.

## CI

`.github/workflows/ci.yaml` checks every branch push with the same Makefile targets, run on GitHub's runner with Go and Node at the Dockerfile's versions: `make lint`, and `make test` beside a MySQL 8.2 service. Pushes do not build the production image: run `make ci` before each commit, which also builds it and starts it with `make smoke`.

## Release

Pushing a `v*` tag releases the app (`.github/workflows/release.yaml`): the CI runs on the tagged commit, then the production image is built, started by `make smoke`, and pushed to `ghcr.io/jagfx/pyxis-go` with two tags, the version and `latest`.

```shell
git tag v1.0.0
git push origin v1.0.0
```

`docker/compose.prod.yaml` runs a published version with `PYXIS_IMAGE=ghcr.io/jagfx/pyxis-go:<version>`.

## Production image

`make image` builds the production image, `pyxis-go:latest`. It is self-sufficient: at start it waits for its database, dumps it before pending migrations, runs them, then serves on port 8000. The same image started with `./app schedule:work` runs the scheduled tasks (`./app schedule:list`). A day the scheduler missed is applied by hand: `./app periodic-entries:apply --target-date=2026-12-05`; a missed 1 January, any day of the year: `./app budgets:historize`, which adds only the budgets not yet historized.

`docker/compose.prod.yaml` runs it as on the server (app, scheduler, MySQL 8.2), the model for the server's own compose file:

```shell
make image
export APP_KEY=$(docker run --rm --entrypoint ./app -e SESSION_DRIVER=cookie -e CACHE_STORE=memory pyxis-go key:generate --show)
docker compose -f docker/compose.prod.yaml up -d
```

Open http://localhost:8080. Every `docker compose` command on this file needs `APP_KEY`: on a server, keep the settings in a `.env` file next to the compose file.

| Variable | Meaning |
|---|---|
| `APP_KEY` | Required. The encryption key, one per environment, generated as above. |
| `APP_URL` | The public URL. In production the app answers only its host, other hosts get a 400. |
| `DATABASE_URL` | `mysql://user:password@host:3306/database`, special characters of the password percent-encoded. |
| `TRUSTED_PROXIES` | The reverse proxies (Traefik) whose `X-Forwarded-*` headers to trust: IPs or CIDR networks, comma-separated (pyxis's `127.0.0.1,172.16.0.0/12,192.168.0.0/16,10.0.0.0/8` works as is), or `*` when only the proxy can reach the app. Symfony's `REMOTE_ADDR` does not exist here: use `*`. |
| `BACKUP_DIR` | Optional. Where to dump the database before migrating; writable by uid 10001. |
| `BACKUP_RETENTION` | Dumps kept in `BACKUP_DIR`, 10 by default. |
| `RUN_MIGRATIONS` | `0` on every container but the app (the scheduler). |

`/up` answers 200 once the app has started, whatever the host: point the platform's health check at it.

Every command of the image goes through the start (waiting for the database, migrations). A command that needs no database skips it with `--entrypoint ./app`, as the key generation above.
