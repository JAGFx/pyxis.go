@AGENTS.md

## Pyxis project

- Everything runs in Docker: use `bin/laravel …`, `bin/go …`, `bin/npm …` (or `bin/in-app <cmd>`) instead of `laravel`, `go`, `npm`; they relay into the `app` container. `make init` once, then `make up`.
- Checks: `make lint` and `make test` while working, `make ci` (lint, tests, production image, smoke test) before a commit: the CI runs the same targets.
- Framework docs: the version-matched guides bundled in the module, path printed by `bin/in-app .agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`.
- Dev journal: `docs/features/rewrite/laravel-go.md`. Reread its head before each step; the reference app is pyxis `master` at `74014e3`.
