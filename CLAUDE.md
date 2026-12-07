@AGENTS.md

## Pyxis project

- Everything runs in Docker: use `bin/laravel …`, `bin/go …`, `bin/npm …` (or `bin/in-app <cmd>`) instead of `laravel`, `go`, `npm`; they relay into the `app` container. `make init` once (the database with the demo data), then `make up`; `make seed` reloads the demo data.
- Business operations go through the bus (`cqs/`, pyxis's CQS): a command or a query in `actions/` (one file per domain), its unexported handler listed in `actions.Handlers`, run with `cqs.Dispatch(ctx, command)` or `cqs.Ask(ctx, query)`. The bus validates the message's `Rules()`, runs commands in a transaction and logs; mark an expected failure with `cqs.Skip(err)`.
- Interface: Go views in `resources/views` (layout, `components/`), htmx for partial updates, Stimulus controllers in TypeScript, Tailwind 4, built by Vite; the Inertia and React parts of `AGENTS.md` do not apply.
- Checks: `make lint` and `make test` while working, `make ci` (lint, tests, production image, smoke test) before a commit: the CI runs `make lint` and `make test` on every push, the release (`v*` tags) builds the image and runs `make smoke` before publishing it.
- Framework docs: the version-matched guides bundled in the module, path printed by `bin/in-app .agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`.
- Dev journal: `docs/features/rewrite/laravel-go.md`. Reread its head before each step; the reference app is pyxis `master` at `74014e3`.
