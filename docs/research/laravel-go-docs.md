# Laravel for Go: notes from the docs (read 2026-12-06)

Since step 1.1 the reference is the version-matched copy bundled in the module (`go.laravel.com@v0.2.0/docs`, path printed by `bin/in-app .agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`); these notes only helped the framing.

Source: https://laravel.com/go/docs/ (version selector « 0.x Main »). Facts read in the docs, condensed for the pyxis rewrite; check the page again before relying on a detail. The framework postdates the assistant's knowledge: these notes, and the `AGENTS.md`, `CLAUDE.md` and `.agents/skills/` that `laravel new` generates, are the reference.

Pages read: installation, structure, configuration, lifecycle, context, development, routing, middleware, session, errors, logging, validation, database, models, migrations, seeding, factories, views, templates, vite, inertia, console, scheduling, queues (tail unread), events, testing, packages, deployment.
Not read yet: authentication, authorization, pagination, services, cache, filesystem, http-client, schema, queries, handlers, requests, responses, csrf, tasks. 404: `deploy`, `localization`, `translations`, `i18n`. No link to a GitHub repository of the framework or of the app skeleton.

## Status and requirements

- Beta: « Laravel for Go is currently in beta. Releases before 1.0 may include breaking changes to APIs and configuration. »
- Go 1.27 or later; Node.js LTS for the frontend build; Git.

## CLI and scaffolding

- Install: `curl -fsSL https://laravel.com/install.sh | sh` (binary in `~/.laravel/bin`; check `laravel --version` starts with « Laravel CLI », Herd or the old Composer installer can shadow it).
- `laravel new example-app` (`--go` skips the language prompt): downloads the app, writes `.env`, installs the frontend, compiles, sets `APP_KEY`. Default stack: Inertia, React, TypeScript, Tailwind, Vite Plus. No option to skip the frontend found.
- Go module is always `app` (imports `app/models`).
- Commands: `laravel dev` (server + queue worker + Vite, http://127.0.0.1:8000), `laravel migrate`, `route:list`, `make:command`, `make:job`, `make:migration` (no `make:controller` nor `make:model` found), `db:seed`, `migrate:fresh --seed`, `schema:dump`, `queue:work`, `schedule:run`, `schedule:work`. Without the CLI: `go run . <command>`; in production: `./app <command>`.
- Generated for AI agents: `AGENTS.md`, `CLAUDE.md`, `.agents/skills/` (eight skills).

## Layout of a new app

`main.go` (`laravel.Run(bootstrap.Options())`), `bootstrap/app.go` (`Options()`), `routes/` (`web.go`, `api.go`, `channels.go`), `handlers/<resource>/` (plain functions, no controllers), `models/`, `services/services.go`, `commands/` (`commands.go`, `schedule.go`), `events/`, `listeners/`, `jobs/`, `database/{migrations,schema,seeders,factories}/`, `resources/{js,views,css,images}/` + `resources.go` (embeds views), `public/`, `storage/`, `tests/` (`tests.go`, `feature/`).

- Nothing is auto-discovered except models, routes and views: jobs, listeners, commands, migrations, seeders are listed in `All` slices and passed to `bootstrap.Options`.
- No app package may be named `middleware` (clashes with the framework's); middleware lives in the feature package.
- The docs suggest domain packages (`billing/`, `features/`, `policies/`…).

## Config

- Typed `config.Config` struct, filled from env plus a `Configure(cfg, env)` function; `env.String/Int/Bool/List/Require`. Process env overrides `.env`; `.env.testing` used in tests.
- Defaults worth knowing: `APP_ENV=production` when unset, `APP_DEBUG=false`, `SESSION_DRIVER` cookie (database for new apps), `QUEUE_CONNECTION` database when `DATABASE_URL` is set, `LOG_CHANNEL=stderr`, `CACHE_STORE=memory`.
- In production only the `APP_URL` host (and subdomains) is answered, others get 400.

## Routing, handlers, middleware

- Handler: `func(r *web.Request) *web.Response`; routes in `routes/web.go` (`route.Get("/users/{user}", users.Show).Name("users.show")`), `Resource`, groups (`Prefix`, `Middleware`, `Name`, `Without`), constraints (`Where`), model binding `model.FromRoute[M](r, "post")`.
- `web` routes: session, encrypted cookies, CSRF, Inertia. `api` routes: stateless, `/api` prefix, JSON errors. `Bare`: nothing (webhooks).
- Responses: `web.View`, `web.JSON`, `web.Redirect`, `web.RedirectRoute`, `web.Back`, `web.Fail(err)`, `web.Invalid(field, msg)`, `web.Download`, `web.File`, `.Fragment("form")` (htmx partials), `inertia.Render`.
- Unmatched paths are served from `public/`, then fallback, then 404. Method spoofing via `_method`.
- Middleware: `Handle(r, next) *web.Response` or `web.MiddlewareFunc`; global / `m.Web` / `m.API` / route; `web.WrapMiddleware` for `net/http` ones.

## Validation and forms

- Form = struct with `json` tags and `Rules() validation.Rules` (`rule.Field(&f.Title, rule.Required, rule.Max(255), model.Unique[models.Post]())`); `r.Validate[T]()`; optional `Authorize(r) error`; `Rules(r)` variant with the request.
- On failure: browser form → redirect back with errors and old input; Inertia → `errors` prop; JSON → 422 `{"message", "errors": {...}}`. Business errors: `web.Invalid("name", "…")`.
- No Symfony-like form builder: the form is a struct, the HTML is written in the view (`{{csrfField}}`, `{{old "title"}}`, `{{with error "title"}}`, `selected`, `checked`).

## Database, models, migrations

- On `database/sql`; drivers compiled in: `postgres` (default), `mysql` (MySQL and MariaDB, scheme `mariadb://` for MariaDB), `sqlite` (pure Go). `DATABASE_URL` picks the connection.
- Raw SQL `db.Select[T]`, `db.Exec`…; query builder `db.Table(...)`; models are plain structs (`db:"col"` tags, `TableName()`, `db.JSON[T]`, `numeric.Decimal`, `date.Date`), `model.Query[M]().WhereEq(...).Get(r)`, `model.Find`, `model.Create`, `model.Update`, `model.Delete`, `Paginate`, relationships with `model.Load`.
- No unit of work nor identity map: every write is an explicit call. Hooks `Creating/Updating/Deleting` run in the write's transaction; `model.Created[M]`… events run after commit.
- `db.Transaction(ctx, func(ctx) error)` (nested = savepoints); pass the transaction's `ctx` to every call inside.
- Migrations: Go functions `func(ctx) error` with `schema.Create/Alter`, listed in `migrations.All`; forward-only, no `down` and no rollback command; one transaction per migration on PostgreSQL and SQLite, not on MySQL/MariaDB (implicit DDL commit). `schema:dump` needs `pg_dump`/`mysqldump`.
- Seeders listed in `seeders.All`; factories with `factory.New(func(fake) models.X)`, states, `For`, `Has`, `Sequence`.

## Views and frontend

- Server-rendered views: Go `html/template` in `resources/views/*.html`, layouts with `define`/`template`/`block`, helpers (`route`, `vite`, `csrfField`, `old`, `error`, `auth`, `can`, `session`), custom functions via `ViewFuncs`. Views embedded in the binary outside debug.
- Inertia (default): React pages in `resources/js/pages/`, `inertia.Render`, flash with `inertia.Flash`.
- Vite builds to `public/build/`.

## Sessions, auth, errors, logging

- Session drivers: database, redis, file, cookie, memory; `r.Session().Flash(...)`, `web.Redirect(...).With(...)`.
- Auth: `auth.Session[models.User]{}`, `auth.Authenticate{}`, `r.User[models.User]()`, policies with `auth.Authorize(r, policies.X(...))`. Login starter kit: not confirmed (authentication page not read).
- Errors: `web.Fail(err)`, errors with `StatusCode()`, `web.Abort`; 4xx not reported, 5xx logged; error pages `resources/views/errors/{404,4xx,5xx}.html`.
- Logging: `log/slog`, `LOG_LEVEL`, `LOG_FORMAT` text/json, `LOG_CHANNEL` stderr/stdout/daily, `request_id` on every line.

## Services (dependency injection)

- No container, no autowiring. `services/services.go`: a `Services` struct built once by `New(env, app)`, read with `services.From(ctx)`; must be safe for concurrent use. Tests replace a field on `services.From(client.Context())`.
- Every request, job, command and test carries the app in `context.Context`; functions should take `ctx`, not `*web.Request`.

## Console, scheduler, queues, events

- Command: a type with `Name`, `Description`, `Flags`, `Run(ctx, c *console.Console) error`, listed in `commands.All`.
- Scheduler: `commands/schedule.go`, `s.Command(...)`, `s.Job(...)`, `s.Call(...)`, frequencies in UTC; one cron `./app schedule:run` every minute.
- Queues: a job is a struct with `Handle(ctx) error`, listed in `jobs.All`; `queue.Dispatch(r, job)`, `queue.DispatchSync`; drivers database, redis, sqs, cloud, sync, discard; dispatched with a transaction's `ctx`, pushed after commit.
- Events: plain structs, listeners `func(ctx, E) error` registered in `listeners.All` with `laravel.Listen`; `event.Dispatch(ctx, e)` runs listeners in order, first error stops; queued listeners.
- No command bus nor query bus is documented: the closest pieces are synchronous jobs, events and plain functions.

## Testing

- `tests/feature/*_test.go`, `tests.New(t)` builds an isolated app per test (own config, session, clock, fakes, transaction), `laraveltest.RefreshDatabase`, parallel-safe.
- HTTP client (`Get`, `Post`, `ActingAs`…) and assertions (`AssertOK`, `AssertRedirect`, `AssertInvalid`, `AssertSee`, `AssertViewHas`, `AssertDatabaseHas`…), factories `client.Create(factories.User)`, fakes (`eventtest`, `queuetest`, `mailtest`), time travel, `client.Command(...)`.
- Tests need PostgreSQL by default (`DATABASE_URL`); CI: `go test -race ./...`.

## Build and deployment

- `npm run build`, then `go build -o app .` (cross-compile `GOOS=linux GOARCH=amd64`), run `./app`.
- The binary carries the Go code, the views, the migrations and the schema dumps; `public/` (with `public/build/`), `storage/` and `bootstrap/ssr/` stay on disk next to it (`APP_BASE_PATH`).
- Production: `./app migrate --force` (holds a lock), `./app queue:restart`, `./app schedule:interrupt` after a deploy; Laravel Cloud runs the scheduler and the queues.

## Second read (2026-12-06)

- **Install**: `laravel new` documents only `--go`. The generated `.agents/skills/` hold eight skills: writing-laravel-go-apps (packages by domain, CRUD handler packages, an `actions/` convention), database-and-models, validation-and-input, auth-and-authorization, queues-and-workflows, testing-laravel-go-apps, inertia-frontend, upgrading-laravel-go. Version-matched docs are bundled in the `go.laravel.com` module.
- **Deployment**: « Your application compiles to a single binary, with your migrations, seeders, and views built in »; `npm run build` then `go build -o app .`. `public/` and `storage/` sit next to the binary (`APP_BASE_PATH` otherwise); serving `public/` by the binary is implied (vite page: « Laravel serves the file as it is »), not stated. In a container: `SERVER_HOST=0.0.0.0`, `SERVER_PORT=8000`. SIGTERM: graceful, `SERVER_SHUTDOWN_TIMEOUT` (20 s). Health `/up`. `./app migrate --force` before serving (database lock). `./app queue:work` beside the server, `./app queue:restart` after a deploy. Scheduler: cron `* * * * * cd /path && ./app schedule:run`; `schedule:work` is documented for local only. No Docker, Forge nor CI guidance.
- **Vite without React**: not documented for apps (no flag, no removal guide). `{{vite "resources/css/app.css" "resources/js/app.tsx"}}`; « If you don't use React, leave it out » about `{{viteReactRefresh}}`; manifest read once outside debug (restart after a rebuild). The views page: views are « useful whenever you want server-rendered HTML pages (including with tools like htmx) ».
- **htmx**: no helper; `web.View(...).Fragment("form")` renders one `{{define "form"}}` block; check `r.Header.Get("HX-Request")`. On invalid input: `errors.AsType[*web.InputError](err)`, then `.Fragment("form").WithErrors(invalid).WithStatus(http.StatusUnprocessableEntity)`; htmx must be configured to swap 422 responses.
- **Validation outside a request**: `failed, err := validation.Validate(ctx, &v)` runs the struct's `Rules()` (or inline `rule.Field(...)`); `failed` is `validation.Errors` (`All()`, `Messages(field)`), `err` means a rule could not complete. Custom rule: `Validate(ctx, field validation.Field) error` returning `field.Fail("…")`; `field.Other("x")` reads a sibling field; `rule.Func(...)` inline. No struct-level rule hook. From business code: `web.Invalid(field, msg)` or `validation.Errors.Add` + `web.InvalidErrors`.
- **Translations**: none. Messages are English; per rule `.Message("…")`, per field `.Label("…")`, type errors `.Invalid("…")`.
- **Packages**: `Register(app *laravel.Registrar) error`, listed in `Options.Packages`; can add services, routes, middleware, views, assets, migrations, seeders, commands, jobs, schedule, listeners, ticks, error handling, log handler, stores.
- **Test database**: `RefreshDatabase` builds a numbered copy per test package (`laravel_test_1`…) on PostgreSQL or MySQL (the user must be allowed to create databases), rebuilt when migrations change; each test runs in a transaction never committed, app transactions become savepoints. `go test -race ./...` in CI; no CI example.
- **Scheduler**: `schedule:run` runs due tasks and exits, no catch-up; `WithoutOverlapping` and `OnOneRunner` need a shared cache store (database).

## Not found in the pages read

- Translations / i18n (pages 404).
- An official Dockerfile or container image.
- A CI example (GitHub Actions) or a linter config (golangci-lint).
- An option to scaffold without Inertia/React, or a guide to remove it.
- A command or query bus.
- A production scheduler that runs inside the server process (to check: « ticks », `tasks` page not read).
