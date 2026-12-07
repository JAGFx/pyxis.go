# Pyxis en Laravel Go (R&D, no ticket)

Rewrite the pyxis savings app (Symfony 7.4, `master`) in Go with Laravel for Go, following its docs as closely as possible while keeping pyxis's CQS logic. Branch: `main`, the trunk, on GitHub [JAGFx/pyxis.go](https://github.com/JAGFx/pyxis.go) (public, SHA-256; §7 *`main`, the trunk*, *Repository in SHA-256*). Links: source `~/Work/Dev/bugr2` (JAGFx/pyxis, `master` at `74014e3`, 2026-10-25); Laravel for Go docs https://laravel.com/go/docs/installation; [docs notes](../../research/laravel-go-docs.md).

> **Status (2026-12-07):** 4.2 done and pushed (a pyxis database's data copied as it is, locally, `make import`; no production switch, §7), the working tree clean, the dev database reloaded with the demo data (§8 *Closing a step*). Next: open 6.1 (the target budget does not offer the source budget) with its brainstorm; 5.1 waits for the user's first `v*` tag. Blocked: —.

## Plan

| #   | Step | Depends on | Status | Waiting for |
|-----|------|------------|--------|-------------|
| 1   | **Socle** | | | |
| 1.1 | L'appli Laravel Go tourne en local, dans Docker | — | Done | |
| 1.1a | Une image de dev contient Go, Node et l'outil `laravel` | — | Done | |
| 1.1b | Le squelette Laravel Go est généré tel quel | 1.1a | Done | |
| 1.1c | L'appli tourne sur MySQL avec docker compose | 1.1b | Done | |
| 1.1d | Le README et le CLAUDE.md disent comment démarrer | 1.1c | Done | |
| 1.2 | Une image de production autosuffisante se construit | 1.1 | Done | |
| 1.2a | L'image de prod se construit | — | Done | |
| 1.2b | Au démarrage, l'image attend la base, la sauvegarde et la migre | 1.2a | Done | |
| 1.2c | Le planificateur tourne dans un second conteneur, et l'ensemble se lance comme en prod | 1.2b | Done | |
| 1.3 | Chaque changement est vérifié par la CI | 1.2 | Done (reworked 2026-12-06) | |
| 1.3a | Une seule commande vérifie tout en local | — | Done | |
| 1.3b | La CI GitHub rejoue ces vérifications à chaque push | 1.3a | Done | |
| 1.3c | La CI passe sur GitHub | 1.3b | Done | |
| 1.4 | Le modèle de données de pyxis existe en base | 1.1 | Done | |
| 1.4a | Le squelette n'a plus d'utilisateurs, comme pyxis | — | Done | |
| 1.4b | Comptes, budgets, historiques et affectations existent en base | 1.4a | Done | |
| 1.4c | Entrées et entrées périodiques existent en base, avec leurs drapeaux et leurs budgets | 1.4b | Done | |
| 1.5 | Chaque commande et requête passe par le bus (validation, transaction, journalisation) | 1.1 | Done | |
| 1.5a | Une commande et une requête vont jusqu'à leur traitement par le bus | — | Done | |
| 1.5b | Le bus valide, ouvre une transaction pour les commandes et journalise | 1.5a | Done | |
| 1.6 | Les pages s'affichent comme dans pyxis, en français | 1.1 | Done | |
| 1.6a | Le squelette n'a plus Inertia ni React : l'accueil est une vue Go | — | Done | |
| 1.6b | Le gabarit de pyxis s'affiche : thème, menu et navigation | 1.6a | Done | |
| 1.6c | Les erreurs s'affichent en français, et htmx est prêt | 1.6b | Done | |
| 2   | **Domaines** | | | |
| 2.1 | Gérer ses comptes | 1.4, 1.5, 1.6 | Done | |
| 2.1a | La liste des comptes actifs s'affiche, triée par nom | — | Done | |
| 2.1b | On crée un compte et on le renomme | 2.1a | Done | |
| 2.1c | On désactive un compte sans entrée ni affectation, et on le réactive | 2.1b | Done | |
| 2.1d | On cherche un compte par nom et par état | 2.1a | Done | |
| 2.2 | Gérer ses budgets | 2.1 | Done | |
| 2.2a | La liste des budgets actifs s'affiche, triée par nom, avec leur montant | — | Done | |
| 2.2b | On crée un budget et on le modifie | 2.2a | Done | |
| 2.2c | On désactive un budget et on le réactive | 2.2b | Done | |
| 2.2d | On cherche un budget par nom et par état | 2.2a | Done | |
| 2.2e | La liste montre le report des années passées, et sa répartition par compte | 2.2a | Done | |
| 2.3 | Gérer ses affectations | 2.1 | Done | |
| 2.3a | La liste des affectations s'affiche, triée par nom, avec leur solde, leur objectif et leur compte | — | Done | |
| 2.3b | Un compte montre sa répartition : dépense, provision et affectations | 2.3a | Done | |
| 2.3c | On crée une affectation et on la modifie, dans la limite de ce qui reste disponible sur son compte | 2.3b | Done | |
| 2.3d | On supprime une affectation | 2.3c | Done | |
| 2.3e | On cherche une affectation par compte et par nom | 2.3c | Done | |
| 2.4 | Saisir et retrouver ses entrées | 2.2, 2.3 | Done | |
| 2.4a | La liste des entrées s'affiche, des plus récentes aux plus anciennes, par pages de six | — | Done | |
| 2.4b | Chaque page montre le solde de tous les comptes, sa répartition et les premiers comptes | — | Done | |
| 2.4c | On saisit une entrée et on la modifie, sans dépasser ce qui reste sur son affectation | 2.4a | Done | |
| 2.4d | On supprime une entrée | 2.4b, 2.4c | Done | |
| 2.4e | On cherche une entrée par nom, type, étiquette, compte et budget | 2.4a | Done | |
| 2.5 | Gérer ses entrées périodiques | 2.4 | Done | |
| 2.5a | La liste des entrées périodiques actives s'affiche, triée par nom, avec leur montant, leur type et leur jour | — | Done | |
| 2.5b | On crée une entrée périodique et on la modifie, versement sur une affectation ou répartition sur des budgets | 2.5a | Done | |
| 2.5c | On supprime une entrée périodique | 2.5b | Done | |
| 2.5d | On cherche une entrée périodique par état, nom et type | 2.5a | Done | |
| 3   | **Opérations** | | | |
| 3.1 | Transférer un montant entre deux budgets | 2.4 | Done | |
| 3.2 | Équilibrer un budget sur un compte | 2.4 | Done | |
| 3.3 | Les entrées périodiques s'appliquent chaque jour | 2.5 | Done | |
| 3.4 | Les budgets de l'année passée sont historisés au 1er janvier | 2.4 | Done | |
| 3.5 | L'accueil montre la dépense de chaque budget, année par année | 2.4, 3.4 | Done | |
| 4   | **Données** | | | |
| 4.1 | Des données de démo se chargent en local | 2.5 | Done | |
| 4.2 | Les données d'une base pyxis sont reprises | 2.5 | Done | |
| 5   | **Livraison** | | | |
| 5.1 | Une image est publiée à chaque tag | 1.3 | Validated | A first tag (the user) |
| 6   | **Finitions** | | | |
| 6.1 | Le budget cible ne propose pas le budget source | 3.1 | To do | |

Logical order: 1.1 to 1.3 first, to run the whole chain (Docker dev environment, production image, CI) on an almost empty app: with the bus, the most uncertain parts of the R&D. 1.4, 1.5 and 1.6 can run in parallel after 1.1. Domains follow their links: an entry needs an account, a budget and an assignment; periodic entries create entries. Each domain brings its pyxis tests rewritten in Go. Operations need entries and are independent of each other. The data import waits for a stable data model (after 2.5). Delivery last; no deployment step, the published image is run outside the repository (§7 *Self-sufficient image, run outside the repository*). Finishing touches at the end: the small interface details noticed on the way, each a step of 6 (the user, 2026-12-07).

## Open questions

Pending only; once answered, a question moves to §7 *Decisions* with its date.

Priority: P1 changes the design or the scope, to ask first; P2 needed before its step; P3 a detail, may come during the dev; Later: a deferred subject, not to ask now.

| #   | Prio | Question | To | Step |
|-----|------|----------|----|------|
| —   |      |          |    |      |

---

## 1. Why

R&D, no business deadline. Laravel for Go came out recently: its docs are at « 0.x », in beta (« Releases before 1.0 may include breaking changes to APIs and configuration »). The goal is to try it on a small but real app (§3 R1).

- Pyxis is a known reference: a mobile-first personal savings app (accounts, budgets, entries, periodic entries, assignments, exports) that its README presents as the author's technical playground. Rewriting it compares the same features on another stack.
- Follow the Laravel for Go docs as closely as possible (R2), to judge the framework as it is meant to be used rather than bent into Symfony habits.
- Keep pyxis's own CQS logic (R3): commands and queries, each with its handler, dispatched through a bus. This is where the framework's conventions and the project's architecture meet.
- The move is two jumps at once, Symfony to Laravel conventions and PHP to Go, so some things have to be decided rather than translated (« un certain nombre de choses à fixer »). Hence a brainstorm before any code on the architecture, the CI, the build and the deployment (R4).
- The code lives in `pyxis.go` (R5); the reference is pyxis `master` (R6).

## 2. Glossary

| Term | Meaning |
|------|---------|
| Compte (Account) | A savings account; can be disabled. Holds entries and assignments. |
| Budget | A yearly provision envelope (vacations, insurance…) with a target amount; can be disabled or read-only. Its cash flow is read per account. |
| Historique de budget (HistoryBudget) | Yearly snapshot of a budget: amount, spent, relative progress. |
| Entrée (Entry) | A signed movement on an account, in cents. With a budget it is a **Provision** (code: forecast); without, a **Dépense** (code: spent). |
| Drapeau (flag) | Marks an entry made by the app: `balance` (Équilibrage), `transfert`, `periodic_entry`, `hidden`. A flagged entry is not editable. |
| Entrée périodique (PeriodicEntry) | A monthly entry applied on a given day, either a spending or split over several budgets; can feed an assignment and stop once its target is reached. |
| Affectation (Assignment) | Part of the spending money set aside for a personal project, on one account; optional target; its balance is computed from its linked entries. |
| Transfert (Transfer) | Moves an amount between two budgets (or the spending pool) of one account: two flagged entries. |
| Équilibrer (ApplyBudgetAccountBalance) | Brings a budget's cash flow on an account back to zero with two `balance` entries. |
| Command / Query | pyxis CQS messages: a command changes state and returns nothing; a query returns data. Each has one handler. |
| Handler | In pyxis, the class handling a command or a query. In Laravel for Go, the HTTP function handling a route (`func(r *web.Request) *web.Response`). Same word, two meanings. |
| MessageBus | pyxis's facade over the two Symfony Messenger buses (`command.bus`, `query.bus`). |
| Back / Front (controllers) | In pyxis, *Back* controllers render full pages (list, create, edit; routes `back_*`), *Front* controllers answer Turbo requests with fragments (search, toggle, remove, balance; routes `front_*`). Not an admin/public split. |

## 3. Spec

Raw request (2026-12-06), IDs added:

> On va fair eun petite projet R&D.
>
> Récement laravel-go est sorite. JE voudrais tester ça avec un petit projet.
> La doc: https://laravel.com/go/docs/installation
>
> **[R1]** L'objectif est de recrer le projet pyxis vers laravel go. **[R2]** Dans l'idée, si on peut suivre au mieux la doc ça serait top. **[R3]** Mais en concervant la logique CQS du projet lui même.
> On part d'un projet symfony à migré vers une logiuqe laravel dans un language GO.
>
> Donc on va avoir un certains nombre de choses à fixé.
>
> **[R4]** L'idée est donc de bien brainstorm au départ. Tant sur la partie CI, la partie build & déploiement, la partie archi.
>
> **[R5]** tu mettra le code dans ce dossier, pyxis.go

Follow-up (2026-12-06):

> **[R6]** Base toi su la branche master pour pyxis

## 4. Before

Pyxis `master` at `74014e3` (2026-10-25), read 2026-12-06. PHP 8.4, Symfony 7.4, 172 PHP files in `src/`, 54 in `tests/`, 72 templates.

### Business

- Single user, no authentication: every firewall has `security: false`. The voters (`AccountVoter`, `BudgetVoter`, `EntryVoter`) check business rules only, e.g. a flagged entry cannot be managed.
- Five domains under `src/Domain/`: Account, Assignment, Budget (with HistoryBudget), Entry, PeriodicEntry. Cross-domain logic in `src/Shared/Message/`: Transfer, ApplyBudgetAccountBalance, AddSplitForBudgets (applies one periodic entry), GenerateHistoryBudgetsForYear, and the queries GetAmountBalance, GetBudgetBalanceProgresses, GetBudgetCashFlowsByAccount.
- Amounts stored as integer cents. Budget progress statuses: `has-more-save`, `is-in-progress`, `is-soon-full`, `is-full`, `is-over`.
- Business validation messages in `translations/validators.fr.yaml`: same source and target budget, assignment balance too low, assignment forbidden with a budget, assignment on another account, amount or budgets required, auto-stop requires a target.

### CQS

- Marker interfaces `CommandInterface`, `QueryInterface`, `CommandHandlerInterface`, `QueryHandlerInterface` (`src/Shared/Cqs/`). One invokable handler per message, side by side in `Domain/<X>/Message/{Command,Query}/<Name>/`. Handlers are registered by `_instanceof` in `config/services.yaml`.
- Two synchronous Symfony Messenger buses (`config/packages/messenger.yaml`):
  - `command.bus`: Correlation, validation, `doctrine_transaction`, Logging;
  - `query.bus`: Correlation, validation, Logging.
- `Infrastructure/Cqs/Bus/MessageBus::dispatch()` is the single entry point. Commands are validated with the `Default` and `business` groups and return nothing. Queries are validated with `Default` and return the handler's result. 404 and 403 exceptions are unwrapped from Messenger's `HandlerFailedException`.
- Messages carry Symfony validation attributes. Class-level business constraints (`HasEnoughAmountAssignment`, `AmountLessOrEqualTotalValueAccount`) read the database. On a business violation the controller maps the errors back onto the form (`FormErrorMappingTrait`).
- Commands carry entities (`?Account`, `?Budget`), not ids. Create and update share one command (`CreateOrUpdate*`) with an `originId` (`HasOriginIntIdentifierTrait`); the ObjectMapper maps entity and command both ways.
- In a handler: `EntityFinder::findByIntIdentifierOrFail` (404), `AuthorizationChecker::denyAccessUnlessGranted` (403 via the voters), then persist and flush.
- Handlers dispatch other commands: Transfer, ApplyBudgetAccountBalance and AddSplitForBudgets create their entries through `CreateOrUpdateEntryCommand`, GenerateHistoryBudgetsForYear dispatches queries and `CreateHistoryBudgetCommand`. Nested transactions rely on savepoints (`use_savepoints: true`).
- Logging middleware: « Started / Completed / Failed » per message, duration on the `performance` channel, correlation id per request (`CorrelationIdListener`, `CorrelationStamp`). Exceptions implementing `ExpectedFailureInterface` are logged as « Skipped » (info).
- Queries return entities, value objects (`BudgetValueObject`, `AmountBalance`, `EntryBalance`…) or KnpPaginator paginations (`PaginableTrait`, `OrderableTrait`).

### HTTP and UI

- Server-rendered: Twig, Symfony Forms (with `symfonycasts/dynamic-forms`), Turbo frames and streams, Stimulus controllers (menu, overlay, long press), 8 Live components (the search forms, the entry and periodic entry forms, the budget progress), Twig components (Button, Card, List, Overlay, Tooltip…), Tailwind 4, Flowbite, Font Awesome; built with Webpack Encore.
- About 30 routes declared with attributes, per domain in a Back and a Front controller (§2 *Glossary*), plus `home`, `home_transfer` and `front_home_search_form`.
- Turbo actions (DELETE…) are protected by a CSRF token in a header (`TurboCsrf`); a listener adds security headers.
- French only: `default_locale: fr`, 5 translation files (forms, interface, messages, navigation, validators; about 240 lines).
- Mobile-first UI, screenshots in `ressources/`.

### Data

- MySQL 8 with Doctrine ORM 2.20 (`pdo_mysql`), 26 migrations since 2022-12, Gedmo timestampable.
- MySQL-specific DQL functions (`IFNULL`, `IF`, `YEAR`, `JSON_LENGTH`, `JSON_SEARCH`) in the Entry, Budget and HistoryBudget repositories; entry flags stored as a JSON column.
- Messenger `async` (Doctrine transport) is routed only for mail and notifier messages, which the app does not send; no app message is asynchronous. A `failed` transport exists.
- Dev only: an `old_bugr` connection and two legacy commands (`bugr:old-data:import`, `OldBudgetSummaryCommand`) for the former « bugr » data. `Infrastructure/LeagueCsv/CsvExtract` is not used in `src/`.

### Console and schedule

- `bugr:periodic-entry:apply` (`AsPeriodicTask` daily at 14:00, `--target-date`): applies every periodic entry, keeps going after a failure, resets the entity manager, logs expected skips as info.
- `bugr:create_annually_history_budget` (yearly, 1 January 01:00): historizes last year's budgets.
- Symfony Scheduler, stateful through the cache, last missed run only. Nothing in the repository runs it; in production the same image runs in a second container started with the scheduler command (the user, 2026-12-06).

### Tests and quality

- PHPUnit, 54 files: `tests/Unit` (entities, handlers with mocks, validators, LoggingMiddleware) and `tests/Integration` (handlers, repositories, Back controllers, anonymous smoke test, security headers, Turbo CSRF, component props). Foundry factories with `ResetDatabase`; Alice YAML fixtures in `fixtures/dev` for dev and CI.
- php-cs-fixer, PHPStan, Rector; a stylelint config.

### CI, build and deployment

- CI (`.github/workflows/ci.yaml`, push on `master` and `dev`, also `workflow_call`): builds and pushes a dev image `ghcr.io/jagfx/pyxis-php:ci`, then runs inside it: dependencies (cached), a quality matrix (cs-fixer, phpstan, rector), a frontend quality job with no check, unit tests, integration tests with a MySQL 8 service (migrations, fixtures, asset build).
- CD (`.github/workflows/cd.yaml`, tags `v*`): `composer install --no-dev` and `npm run build` on the runner, then the `prod` target pushed as `ghcr.io/jagfx/pyxis-php:latest` and `:<tag>` (linux/amd64). No deploy step: where the image runs is not in the repo (live demo at demo-pyxis.jagfx.fr).
- Image: FrankenPHP 1.13, PHP 8.4 alpine, worker mode. The entrypoint waits for the database, dumps it when `BACKUP_DIR` is set (keeps 10), then runs pending migrations (`RUN_MIGRATIONS`, default on).
- Local: docker compose (FrankenPHP + MySQL 8.2), Makefile (`init`, `db`, `fixture`, `test`, `lint`, `ci`).

### Not on `master`

`wip/architecture-alignment` adds the Symfony 8.1 upgrade, Foundry stories for the fixtures, a CI gate on releases with images pinned by digest, and an architecture alignment plan (`docs/plan-alignement-architecture.md`). Not the reference (§3 R6).

## 5. Target

Outline validated 2026-12-06; the choices and their alternatives are in §7. Database: MySQL (§7 *MySQL as the single engine*).

### Layout

```
main.go, bootstrap/app.go          entry point and options (routes, migrations, commands, schedule)
routes/web.go                      routes, Laravel naming
handlers/<resource>/               HTTP: bind the form, dispatch, render a page or an htmx fragment
actions/                           commands, queries and their handlers, one file per domain
support/                           value objects, enums, errors
rules/                             reused validation rules (French messages)
cqs/                               the bus and its middlewares
models/                            every entity, one package (no import cycle)
database/{migrations,factories,seeders}/
commands/                          console commands and the schedule
resources/{views,css,js}/          Go templates, Tailwind, htmx and Stimulus, built by Vite
tests/feature/                     HTTP and integration tests; unit tests next to the code
docker/, Makefile, bin/laravel     Docker dev environment and production image
```

### Request flow

```mermaid
flowchart LR
    browser["Browser (htmx, Stimulus)"] -->|form| handler["handlers/&lt;resource&gt;"]
    handler -->|command or query| validation
    subgraph bus["cqs: the bus"]
        validation["validation, business rules"] --> transaction["transaction (commands)"]
        transaction --> logging["logs, duration"]
    end
    logging --> domainHandler["actions: handler"]
    domainHandler --> models["models, database"]
    domainHandler -.->|nested command, savepoint| validation
    handler -->|page or fragment| browser
```

### Build and run

- Dev: docker compose with `app` (Go 1.27, Node, the `laravel` CLI, running `laravel dev` on `0.0.0.0`) and the database; a Makefile (`up`, `test`, `lint`, `ci`) and `bin/laravel` relaying commands into the container. The skeleton is generated by `laravel new` in a throwaway container, then copied into `pyxis.go`.
- Image: multi-stage (assets by Node into `public/build`, a static Go binary, an alpine runtime, non-root user; the health check on `/up` in the compose file, not in the image). Entrypoint as pyxis: wait for the database, back it up when `BACKUP_DIR` is set, `./app migrate --force`, then serve. The same image, started with `./app schedule:work`, runs the scheduler.
- CI and release: §7 *CI on GitHub runners*.

### Settled in their step

- 1.1: whether `laravel dev` rebuilds Go on change; pinning the CLI version; the `actions/` convention of the generated skill.
- 1.2: `schedule:work` holds in production (§6 1.2).
- 1.4: how entry flags are stored: §7 *Entry flags in a JSON column*.
- 1.5: how a handler reaches the bus from `ctx` without an import cycle: §7 *The bus, an in-app Laravel package*.
- 2.1: the convention of htmx fragments, with the first htmx action (§6 1.6): §7 *htmx fragments, the docs' way*.
- 2.3: an account's « Voir la répartition » (pyxis's `GetAmountBalance`), with the assignment rule reading it first (§6 2.1): §6 2.3.
- 2.4: the format of dates, with the entries list, the first page showing one (§6 1.6); the balances by account in the entries' header (pyxis's `FindAccountIds`, §6 2.1), with `GetAmountBalance` for several accounts and for all (§6 2.3): §7 *Dates shown in French, at Paris time*, §6 2.4.

## 6. Steps

### 1.1 L'appli Laravel Go tourne en local, dans Docker

A developer starts the Laravel for Go app (the generated skeleton, no pyxis feature yet) on MySQL with one command, with nothing but Docker on the machine. First step of the plan; unblocks 1.2, 1.4, 1.5 and 1.6.

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1)
- « Dans l'idée, si on peut suivre au mieux la doc ça serait top. » (R2)
- « tu mettra le code dans ce dossier, pyxis.go » (R5)
- Decisions it applies: §7 *Everything in Docker*, *MySQL as the single engine*, *Laravel for Go pinned, generated agent files kept*; Inertia and React leave in 1.6 (§7 *Interface: server-rendered pages with htmx*).

**Decided**

- Image: `docker/Dockerfile`, target `dev` now, target `prod` in 1.2. Node LTS base (version in `.nvmrc`), Go 1.27 copied from the official image, the `laravel` CLI installed at build by the official script.
- Skeleton: `laravel new pyxis --go` in a throwaway container, copied into `pyxis.go` without touching `docs/`. Committed first as generated (Inertia, React, `User` included) as the baseline; React leaves in 1.6, `User` and the auth middleware in 1.4 and 1.6.
- MySQL 8.2: the documented driver switch in `bootstrap/app.go`, PostgreSQL driver removed, database `pyxis`; the database user may create the test copies (`pyxis_test_N`).
- docker compose: `app` (target `dev`, sources mounted, `laravel dev`, `SERVER_HOST=0.0.0.0`, ports 8000 and 5173, Go caches in volumes) and `db` (`mysql:8.2`, volume, health check awaited by `app`). Containers run with the host UID and GID.
- `bin/laravel`, `bin/go`, `bin/npm` relay into the container; a Makefile with `init`, `up`, `down`, `logs`, `migrate`, `test`, `lint`, `shell`.
- `AGENTS.md` and the skills stay as generated; `CLAUDE.md` gets the project lines (the `bin/` wrappers, the journal).
- Versions: `go.laravel.com` v0.2.0 in `go.mod`, Go 1.27.4, Node 26 (`.nvmrc`; removed in 1.3, the Dockerfile's `NODE_VERSION` being the only source). The CLI is pinned without running the installer: the v0.5.1 release archive is downloaded and checked against the sha256 that `https://laravel.com/install.sh` embeds (2026-12-06).
- The `actions/` convention of the generated skill is read at generation; a change to §7 *Laravel layout with a CQS domain layer* is proposed before 1.5 if it fits.
- On the way (2026-12-06): Vite listens on `0.0.0.0` with `hmr.host: 'localhost'` (`vite.config.ts`) so the browser reaches it from the host; the database is published on host port 3307 (`DB_PORT`) to live beside pyxis's 3306; `make init` runs `key:generate` (when `.env` is missing) and `migrate` before starting the app, so the queue worker never polls a missing `jobs` table.

**To settle**

—

### 1.2 Une image de production autosuffisante se construit

Whoever runs the app starts one published image and gets the app, as with pyxis today: it waits for its database, backs it up, migrates it and serves; the same image started with another command runs the scheduled tasks. Follows 1.1; unblocks the CI (1.3) and the release (5.1).

**Spec**

- « dans l'idée b) pour le flow complet » (Q5: an image published on each tag)
- « actuellement on a une image autosuffisante. On la lance et elle fait tourner l'app. De la même façon qu'en local. » (Q12)
- « en prod on a le container php qui est lancé avec la commande pour le run de scheduler. » (E8)
- Decisions it applies: §7 *Self-sufficient image, run outside the repository*, *Scheduler in a second container of the same image*, *MySQL 8.2, as production*, *Behind Traefik, plain HTTP*; §5 *Build and run*.

**Decided**

- Build: all in `docker/Dockerfile`, target `prod`: stage `assets` (Node: `npm ci`, `npm run build` into `public/build`), stage `build` (Go: modules in a cached layer, then `CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"`, a static binary holding views and migrations), final stage on alpine with the binary, `public/` and `storage/` beside it, a non-root user, `SERVER_HOST=0.0.0.0`, port 8000. Same build locally and in the CI.
- Start (`docker/entrypoint.sh`, as pyxis's): wait for the database by looping on `./app migrate:status`; when `BACKUP_DIR` is set and migrations are pending, `mariadb-dump` gzipped, the last `BACKUP_RETENTION` (10) kept, credentials read from `DATABASE_URL` (percent-encoded characters decoded: first left undecoded and documented, then decoded on the way, 2026-12-06); `./app migrate --force` unless `RUN_MIGRATIONS=0`; then `exec` the command under `tini`.
- Scheduler: the same image with `./app schedule:work` and `RUN_MIGRATIONS=0`; ticks are not a scheduler (the docs send time-of-day work to the scheduler). Fallback if `schedule:work` misbehaves: `supercronic` running `./app schedule:run` in that container. No queue worker: no asynchronous work.
- Configuration through the environment only, no `.env` in the image (`APP_ENV=production`, `APP_DEBUG=false`, `APP_KEY`, `APP_URL`, `DATABASE_URL`, `TRUSTED_PROXIES`); in production Laravel answers only `APP_URL`'s host.
- `TRUSTED_PROXIES` (2026-12-06, 1.2c): read in `bootstrap/app.go` into `m.Proxies` with `config.ReadEnv(cfg.App.BasePath).List(...)`, the framework's reader (`.env`, then the process), since the `Middleware` hook receives the configuration but not the environment; IPs, CIDR networks or `*`, so pyxis's value works as is (Symfony's `REMOTE_ADDR` has no equivalent: `*`). An invalid value stops the app at start.
- No `HEALTHCHECK` in the image, as pyxis (the scheduler container serves no page); `/up` documented for the platform.
- OCI labels (source, licence, version, revision, created) from build arguments, platform `linux/amd64`.
- Local check: `docker/compose.prod.yaml` (database, app, scheduler from the production image, production settings), also the model for the server; `make image` builds the image.
- `docker/compose.prod.yaml` (2026-12-06, 1.2c): project `pyxis-go-prod`, app on host port 8080 with its health check on `/up` (`/up` answers whatever the host, so a check from inside the container passes `APP_URL`'s host check), the scheduler started once the app is healthy (migrations done), MySQL with a non-root `pyxis` user, the dumps in a named volume on `/backups` (the image creates `/backups` owned by its user, so the volume inherits it writable); `APP_KEY` required by every compose command (`:?`). `**/.env` kept out of the build context.
- On the way (2026-12-06): the image sets in `ENV` the settings where the skeleton's `.env.example` and the framework defaults differ (`SESSION_DRIVER=database`, `CACHE_STORE=database`; without them, cookie sessions and an in-memory cache), plus `APP_NAME=Pyxis`, `APP_ENV=production`, `APP_DEBUG=false`, `SERVER_HOST=0.0.0.0`: whoever runs it gives `APP_KEY`, `APP_URL`, `DATABASE_URL`. Alpine 3.25, user `pyxis` (uid 10001) owning only `storage/`, the binary read-only. The assets stage copies only the frontend inputs (`package*.json`, `vite.config.ts`, `tsconfig.json`, `resources/`, `public/`), so a Go change does not rebuild them; Go modules in their own layer, the Go build cache in a BuildKit cache mount. No `source` label until the GitHub repository exists; version, revision and date are build arguments (`make image` passes `git describe`, the commit, the UTC date).

- On the way (2026-12-06), 1.2b: `docker/entrypoint.sh` installed as `entrypoint` under `/sbin/tini`; pending migrations read from `migrate:status` (a status other than `ran`); the dump is written to `<file>.part` then renamed, so a failed dump is never counted in the retention; file names in UTC (`pyxis-20261206-114046.sql.gz`); a failed dump or migration stops the container before it serves. Every command of the image goes through this start, as pyxis's: a one-off command without a database runs with `--entrypoint ./app`. The MariaDB client brings the image from 42 to 88 MB.

- `schedule:work` holds in production (2026-12-06, 1.2c): it ran the skeleton's hourly task at 12:00:00 UTC in its own container and stops on SIGTERM in 0.2 s; the `supercronic` fallback is not needed.

**To settle**

—

### 1.3 Chaque changement est vérifié par la CI

Every push is checked as pyxis's is: lint, tests on MySQL, and the production image built and started; the same checks run locally with one command until the GitHub repository exists. Follows 1.2 (the image to build); the release (5.1) reuses this CI.

**Spec**

- « Tant sur la partie CI, la partie build & déploiement, la partie archi. » (R4)
- « dans l'idée b) pour le flow complet » (Q5)
- « pour l'instant pas de dépôt, mais ça sera un nouveau oui » (Q6)
- Decisions it applies: §7 *CI on GitHub runners*, *Everything in Docker*, *MySQL 8.2, as production*, *Pyxis tests rewritten in Go*, *New GitHub repository, later*.

**Decided**

- The same commands locally and in the CI: `make lint`, `make test`, `make ci` (lint, tests, image, smoke test); locally in the dev container, `make image` on the host's Docker.
- Go lint: golangci-lint v2.15.0, run with `go run …@v2.15.0` (built with our Go 1.27.4, where a released binary may be built with an older Go and refuse the code); the `standard` linters, the `gofmt` and `goimports` formatters with `app` as the local prefix. It replaces `gofmt -l` and `go vet` in `make lint`.
- Frontend lint: the skeleton's `npm run check` (`vp check`: lint, format, YAML included) and `npm run types:check`; no stylelint (§7 *CI on GitHub runners*). The two compose files reformatted.
- Workflows: actionlint, from its official image at a pinned version, in `make lint`.
- Tests: `go test -race ./...` on MySQL 8.2 (a service in the CI, `DATABASE_URL` in the environment, root for the `pyxis_test_N` copies).
- Image in the CI: the production image built with buildx and the GitHub cache, not pushed (5.1); `docker/smoke-test.sh` starts it with a throwaway MySQL 8.2, waits for `/up` 200, checks `/`, shows the logs on failure, cleans up; the same script in `make ci`. First on every push, then (2026-12-06) on tags only, by the release (§6 5.1); `make ci` keeps it before each commit.
- Workflow `.github/workflows/ci.yaml`: on every branch push (tags ignored) and `workflow_call` (5.1), as pyxis; cancel in progress per branch; `contents: read`; two parallel jobs `lint` and `test` (a third, `image`, until 2026-12-06), Go and npm caches; no `pull_request` trigger (one developer, branch pushes cover it).
- Versions: the CI reads `GO_VERSION` and `NODE_VERSION` from the Dockerfile, their only place; `.nvmrc` removed (nothing on the host reads it).
- Before the repository: the workflow replayed once with `act`, in a throwaway container on the host's Docker, pinned; the `image` job skips the GitHub cache under `act` if it is missing there.
- Checks: `make ci` green, then the workflow green under `act`, and one deliberate failure of each kind caught (Go format, failing test, broken Dockerfile, badly formatted YAML).
- On the way (2026-12-06), 1.3c: the repository [JAGFx/pyxis.go](https://github.com/JAGFx/pyxis.go), public, `main` its default branch (§7 *`main`, the trunk*). Created in SHA-256, it refused the SHA-1 history: converted with `git fast-export --all` into `git fast-import` in a new SHA-256 repository, whose `.git` replaced the old one (§7 *Repository in SHA-256*); nothing was signed nor cited by its hash. The workflow runs unchanged on SHA-256 (`actions/checkout` v7 included); `act`, no longer needed with GitHub's runners, not tried on it.
- On the way (2026-12-06), 1.3b: actions at their current majors (checkout, setup-go and setup-node v7, setup-buildx v4, build-push v7); actionlint 1.7.12 reads each workflow on its standard input, so it needs no mount and runs the same on the host, the runner and under `act`; the MySQL service on the fixed port `3306:3306`, `DATABASE_URL` on `127.0.0.1:3306` (first the service name under `act`, then GitHub's dynamic port: `act` supports neither, its job containers run on the host's network; the port is free on GitHub's runners); the image job skips the GitHub cache under `act` (`!env.ACT`).
- On the way (2026-12-06), 1.3a: the Makefile runs Go and npm through `GO ?= bin/go` and `NPM ?= bin/npm`, so the CI runs the same targets on its runner with `GO=go NPM=npm`; the golangci-lint version lives in the Makefile (`GOLANGCI_LINT_VERSION`). `vp check` formats YAML with the skeleton's settings (4 spaces, single quotes): the compose files reindented, their resolved configuration unchanged (`docker compose config` compared). The smoke test sends its requests from inside the app container (`wget`, `Host: localhost`): no published port to collide with, no `curl` needed on the host or the runner.

**To settle**

—

### 1.4 Le modèle de données de pyxis existe en base

pyxis's tables exist in MySQL with their Go models: accounts, budgets and their history, assignments, entries and their flags, periodic entries and their budgets; no business behavior yet. Follows 1.1; with 1.5 and 1.6, unblocks 2.1 and every domain; the import (4.2) relies on its mapping.

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2)
- Decisions it applies: §7 *Commands carry ids, explicit writes, no repositories* (a fresh migration set, Laravel table names, mapped by the import), *Amounts in integer cents*, *MySQL as the single engine* (one table change per migration), *One-shot import of pyxis data*, *No authentication*, *Laravel layout with a CQS domain layer*; §5 *Settled in their step* (entry flags).

**Decided**

- Mapping, from pyxis's final schema (its 26 migrations read 2026-12-06, the cents conversion `Version20261017170000` included); columns keep pyxis's names:

  | pyxis | pyxis.go | Columns |
  |---|---|---|
  | `account` | `accounts` | `name`, `enabled` (default true), timestamps |
  | `budget` | `budgets` | `name`, `amount`, `enabled` (default true), `read_only` (default false), timestamps |
  | `history_budget` | `history_budgets` | `budget_id` (nullable), `date`, `relative_progress`, `amount`, `spent` (nullable); no timestamps |
  | `assignment` | `assignments` | `account_id`, `name`, `amount`, `target` (nullable), timestamps |
  | `entry` | `entries` | `account_id`, `budget_id` (nullable), `assignment_id` (nullable), `name`, `amount`, `flags`, timestamps |
  | `periodic_entry` | `periodic_entries` | `account_id`, `assignment_id` (nullable), `name`, `amount` (nullable), `execution_date`, `last_execution_date` (nullable), `enabled` (default true), `disable_when_target_reached` (default false), timestamps |
  | `periodic_entry_budget` | `budget_periodic_entry` | `periodic_entry_id`, `budget_id`: the join table, named as Laravel names it (both models, alphabetical) |

- Keys and types: §7 *Laravel keys, pyxis's columns*. Amounts `Integer` (signed INT, cents) read as `int64`, the nullable ones as `*int64`; booleans with pyxis's database defaults, plain `bool` fields always written (see *On the way*); `relative_progress` `Double` (`float64`); `history_budgets.date` `Date` (`date.Date`); `execution_date` and `last_execution_date` `Timestamp` (`time.Time`); `name` `String` (255).
- Dates: §7 *Dates stored in UTC*. An entry's `created_at` stays its business date: pyxis filters the years and sorts on it.
- Flags: §7 *Entry flags in a JSON column*. `EntryFlag`, a string enum in `models/entry.go` (`balance`, `transfert`, `periodic_entry`, `hidden`), in a `db.JSON[EntryFlags]` field (see *On the way*). An entry without flag stores `[]`, never `null`: pyxis's « without flag » filter is `JSON_LENGTH(flags) = 0`.
- Foreign keys as pyxis: removing an assignment unlinks its entries and periodic entries (`NullOnDelete`); removing an account removes its assignments (`CascadeOnDelete`); the join table follows the removal of either side; the other links restrict. pyxis's ORM cascade removing a budget's entries is not reproduced: no budget is ever deleted, only disabled. (deduced from the existing)
- Content: the migrations (`laravel make:migration`, one table each), the models (fields, relationships, `EntryFlag`) and their factories. Left to their domain: business rules, queries, the computed budget status (first `support/`, 2.2; then (2026-12-06) 3.5, the home page being its only reader, §6 2.2); demo data: 4.1.
- On the way (2026-12-06), 1.4c: `db.JSON` encodes a nil slice as JSON `null`, and MySQL's `JSON_LENGTH` counts `null` as one value: an entry without flag would pass for flagged. The flags are therefore `EntryFlags`, a named `[]EntryFlag` whose `MarshalJSON` writes `[]` when empty, in a `db.JSON[EntryFlags]`: every write path holds it (`model.Create`, `Save`, `db.Values`, the factories), with no hook. The join table keeps pyxis's composite primary key (`table.Primary`, where the docs' example puts a unique index). Factories: `Entry` (a spending without flag) and `PeriodicEntry` (an enabled monthly spending), each with an account of its own.
- On the way (2026-12-06), 1.4b: booleans carry no `db:",default"` tag. With it, `model.Create` leaves a `false` out of the insert and the database's `true` applies (the docs' way out is a `*bool`), while pyxis creates a budget or a periodic entry disabled when its form says so; the commands and the factories set them, the database defaults stay pyxis's for raw inserts and the import. Dates come out as `datetime(6)` (pyxis: `DATETIME`), no effect on the import. Factories: `Account`, `Budget`, `HistoryBudget` (with a budget of its own), `Assignment` (with an account of its own); amounts in whole euros, in cents.
- The skeleton's `User` leaves (§7 *No authentication*): the `users` table out of the generated migration, never deployed, so edited in place and renamed `create_sessions_table` (the local database rebuilt once with `migrate:fresh`); the `User` model, its factory and the seeder's content; the `auth.Session` middleware; the example private channel, typed on `User`. The bus's 404 test reads a missing row with the query builder.
- Tests: Feature (`tests/feature`): each factory's row read back with its relationships; an entry without flag stores `[]`, its flags read back; `WhereJSONContains` and `WhereJSONLength` find the flagged and the unflagged entries; removing an assignment unlinks its entries and periodic entries; removing a periodic entry removes its budget links; a periodic entry on two budgets read back with both. Check: after `migrate:fresh`, each table's `SHOW CREATE TABLE` against the mapping.

**To settle**

—

### 1.5 Chaque commande et requête passe par le bus (validation, transaction, journalisation)

Every business operation of pyxis, writing (command) or reading (query), goes through one bus that validates it, wraps commands in a transaction and logs it, as pyxis's Messenger buses do; the domains (2.x) and operations (3.x) are written on it. Follows 1.1; with 1.4 and 1.6, unblocks 2.1.

**Spec**

- « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Full CQS bus kept*, *Typed bus on Laravel for Go primitives*, *Commands carry ids, explicit writes, no repositories*, *Laravel layout with a CQS domain layer*; §5 *Settled in their step* (how a handler reaches the bus from `ctx`).

**Decided**

- Reaching the bus: §7 *The bus, an in-app Laravel package*. `cqs.New(actions.Handlers...)` in `Options.Packages`; `cqs.Dispatch(ctx, command) error` and `cqs.Ask(ctx, query) (R, error)` find it with `laravel.ServicesOf[*cqs.Bus](ctx)`.
- Messages: a command is a plain struct and returns only an error, as pyxis's; a query embeds `cqs.Returns[R]`, so `cqs.Ask` returns `R`, checked at compile time. Handlers are unexported functions of `actions` (`func(ctx, Command) error`, `func(ctx, Query) (R, error)`), listed in `actions.Handlers` with `cqs.HandleCommand` and `cqs.HandleQuery`: reachable only through the bus.
- Middlewares, in pyxis's order: validation, transaction (commands), logging, then the handler. Validation: `validation.Validate(ctx, &message)` on the message's `Rules()`, business rules reading the database as custom rules (`rules/` when reused); failures returned as `&web.InputError{Fields: …}`, which `web.Fail` renders as a failed form (back with errors and input, or 422); a nested command is validated inside its caller's transaction. Transaction: `db.Transaction` around each command, a nested one in a savepoint; none for queries.
- Logs (slog with `ctx`, so `request_id` or the task and command tags give the correlation): « Started » and « Completed » with `duration_ms` at info, « Failed » at error with the error, « Skipped » at info with the reason for an expected failure (`cqs.Skip(err)`, pyxis's `ExpectedFailureInterface`) and for an error carrying a 4xx status (404, 403: Laravel's expected outcomes; pyxis logged them « Failed »); still returned to the caller. Validation failures are not logged by the bus, as in pyxis.
- Errors pass through unwrapped: `db.NotFoundError` answers 404, a business refusal (pyxis's voters) returns `web.Errorf(http.StatusForbidden, …)`; an HTTP handler returns `web.Fail(err)`.
- Checks: a message type registered twice stops the app at start; a message without a handler, or a query sent to `Dispatch`, returns an error naming its type.
- Tests: Go tests of `cqs/` with test messages, on a test app (`tests.New`'s database, the test bus in place of the app's): routing, typed result, validation, rollback, savepoint, queries outside a transaction, log lines, the checks.
- `CLAUDE.md`: business operations go through the bus.
- On the way (2026-12-06), 1.5b: each handler carries a generic validator, so `validation.Validate` gets a pointer to the message's own type (its `Rules()` on the pointer) without reflection, and the handler receives the validated copy; a message without `Rules()` is not validated. Log lines: `msg` is the outcome, `message` the type (`actions.TransferAmount`), `duration_ms` in milliseconds, `error` or `reason`; written with `slog.InfoContext` and `slog.ErrorContext`, the docs' way, through slog's default logger that `App.Run` sets to the application's. `Skip` wraps the error (`errors.Is` and the status still reach it); a 4xx is found through any `StatusCode()` in the chain (`db.NotFoundError`, `web.Error`, `web.InputError`).
- On the way (2026-12-06), 1.5a: the handler map is built in `Register` (Laravel may call it more than once, so it is assigned, not appended to); `cqs.Ask(ctx, query Query[R])` lets Go infer `R` from the query's embedded `Returns[R]`, no type argument to write; `actions.Handlers` starts empty. The tests build their application as the docs' package tests do (`laravel.Options` with the MySQL driver, the app's migrations and a bus of test handlers, `RefreshDatabase`), the duplicate checked with `laravel.New`.

**To settle**

- Settled in 2.1a: the bus's lines carry the request's `request_id` in a real request (§8 2.1a).
- Settled in 2.1, with the first form: `r.Validate` binds and validates at once, so a command bound with it would be validated twice (handler, bus); §7 *Pyxis's commands bound from the form, validated by the bus only*.

### 1.6 Les pages s'affichent comme dans pyxis, en français

pyxis's interface replaces Laravel's welcome page (Inertia and React), in French: mobile first, purple background and orange gradients, the Fredoka font, the bottom menu whose central logo opens the navigation grid. The shell only: each domain brings its pages (lists, forms, search) with its step. Follows 1.1; the last prerequisite of 2.1.

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2)
- Decisions it applies: §7 *Interface: server-rendered pages with htmx* (Go templates, fragments on `HX-Request`, `hx-swap-oob`, 422 swapped; Stimulus for menu, overlay and long press; Tailwind 4 and Flowbite built by Vite; Twig components as template blocks; Inertia and React removed by hand), *French-only interface*, *French written in place*, *Whole app rewritten*; §6 1.1 (React leaves in 1.6).

**Decided**

- Scope: §7 *Interface built page by page*. In 1.6: Inertia and React out; the theme (CSS, font, icons, Flowbite, images, favicons); the layout (bottom menu, navigation overlay); the components the layout uses (button, overlay, click trigger, grid button, page title); the error pages; htmx installed and set; the home page, empty. With their first page: lists, cards, tooltips, amounts, form fields (pyxis's 370-line form theme), search and long press, pagination, the balance header (2.4, 3.5), the home page's content (3.5).
- Inertia and React leave: `@inertiajs/*`, `react`, `react-dom`, the React plugin and `vgpu` from `package.json`, their Vite plugins, `resources/js/pages` and `welcome/`, the `app.html` root view, `inertia.Middleware` and its `share`, the `welcome` handler and its test, the SSR scripts and `INERTIA_SSR`. TypeScript stays, for the Stimulus controllers (`types:check` in the CI). `AGENTS.md` stays as generated (§7 *Laravel for Go pinned, generated agent files kept*); `CLAUDE.md` says the interface is views, htmx and Stimulus, and that `AGENTS.md`'s Inertia lines do not apply.
- Theme: pyxis's CSS (colors, gradients, acrylic, overlay classes) in `resources/css/app.css`, Tailwind 4 through `@tailwindcss/vite`; Font Awesome and Flowbite from npm, as pyxis; Fredoka from `@fontsource-variable/fredoka`, bundled and versioned by Vite (pyxis: Google Fonts, called at each visit). Images from pyxis `master`: `bg.png` referenced by the CSS, the logo through `viteAsset`, the favicons in `public/img/favicon` linked by absolute path (as pyxis, and as the docs place a favicon).
- Layout `resources/views/layout.html`: `<html lang="fr">`, `{{head}}` (title « Pyxis »), favicons, the CSRF token in a `meta`, `vite`; a block for the balance header (empty until 2.4, 3.5), the content block, the bottom menu as pyxis's (Chercher and Ajouter shown when the page gives their URL). The navigation grid holds Statistiques; each domain adds its link with its step.
- Components as views in `resources/views/components/` with `dict`, `merge` and `render` (docs' *Components*); pyxis's `icons` Twig global becomes an `icon` view function in `ViewFuncs` (`{{icon "budget"}}`).
- JavaScript: one entry `resources/js/app.ts` (htmx, `@hotwired/stimulus` without Symfony's bridge, Flowbite). pyxis's controllers ported to TypeScript: overlay and click trigger in 1.6, search and long press with 2.1. Navigation by full page loads, as pyxis (`data-turbo="false"`); htmx for the partial updates of the domains. Set in 1.6: the CSRF token sent as `X-CSRF-TOKEN` on each htmx request (docs' CSRF guide), 422 responses swapped (docs' views guide).
- Error pages `errors/404.html` (« Page introuvable »), `errors/403.html` (the message of the refusal), `errors/419.html` (« Session expirée »), `errors/4xx.html`, `errors/5xx.html`, in the layout: §7 *French where pyxis shows English*. The debug page in dev unchanged.
- Home: `/`, named `home`, handler `handlers/home`, the page title « Statistiques » with its icon; its content in 3.5. The smoke test keeps checking `/`.
- French: pyxis's YAML wording written in the views.
- On the way (2026-12-06), 1.6c: an error page's `<title>` comes from `head.Config.Errors`, which the docs make win over the view's own `{{head "…"}}`: the French titles live in `resources.ErrorTitle(status)`, used both there and in the views (`errorTitle .Status`), one place for both. The error views share `components/error.html` (the page title with a warning icon, the message, a link back home). htmx 2 from npm, exposed as `window.htmx` (its extensions and the checks need it); the 422 rule put first in `htmx.config.responseHandling`; the CSRF token read from the `meta` at each request (`htmx:configRequest`).
- On the way (2026-12-06), 1.6b: the menu's button (Chercher, Ajouter) comes with the first menu action (2.1), with Flowbite's JavaScript and its first component (the tooltip); then (2026-12-06, 2.1) Flowbite's JavaScript in 2.2, the tooltip being first used by the budgets. Flowbite's CSS (theme and plugin) is in now. The layout has `menu-start` and `menu-end` blocks for the pages, and the menu turns to its gradient when a page fills one (`has-[[data-menu-action]]:bg-gradient-purple2`, pyxis's `hasActions`). Packages at pyxis's majors (Font Awesome 6, Flowbite 3, Stimulus 3); Fredoka from `@fontsource-variable/fredoka` as `--font-sans`. pyxis's `logo2.png`, its only logo in use, becomes `resources/images/logo.png`; the skeleton's Laravel `favicon.ico` leaves. `icon` returns an error for an unknown name, so a typo fails the render. The overlay controller binds its listeners once (pyxis's bound new functions in `disconnect`, so they were never removed).
- On the way (2026-12-06), 1.6a: the page title renders as « Statistiques · Pyxis » through the docs' title template, from `APP_NAME`: `Pyxis` in `.env.example` (the image already sets it) and in `tests.New`, since the CI has no `.env`. Until 1.6b the layout loads only the CSS entry; `resources/js/app.ts` comes with the first script.
- Tests: Feature: `/` renders `home`, in French, with the menu; an unknown URL answers the French 404 page in the layout; a 403 shows its message; a server error with `APP_DEBUG=false` answers the French 5xx page. No Go test for the JavaScript. Checks: screenshots at mobile size (412×915) by a headless Chromium in a container, against pyxis's (`ressources/capture3.jpg` for the open menu); the overlay opens and closes, no console error; the production image serves the built CSS, JS and font (`make ci`).

**To settle**

- Settled in 2.1, with the first htmx action: the convention of fragments, §7 *htmx fragments, the docs' way*.
- Settled in 2.4, with the entries list: the format of dates, §7 *Dates shown in French, at Paris time*.

### 2.1 Gérer ses comptes

The user manages their savings accounts: sees the active ones sorted by name, creates one and renames it (a name required, 255 characters at most), disables an account without entry nor assignment and enables it again, searches by name and state. The first domain step: follows the base (1.4, 1.5, 1.6); unblocks budgets (2.2) and assignments (2.3).

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2) « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Full CQS bus kept*, *Commands carry ids, explicit writes, no repositories* (voters as business methods answering 403), *Interface built page by page*, *French written in place*, *Pyxis tests rewritten in Go*; §5 *Settled in their step* (fragments); §6 1.5 *To settle* (double validation, `request_id`).

**Decided**

- Scope: the list, create and rename, disable and enable, search. Later: an account's « Voir la répartition » (2.3) and the balances by account in the entries' header with `FindAccountIds` (2.4), §5 *Settled in their step*. Not rewritten: the search's budget and balance filters (§7 *Legacy tools and dead code not rewritten*); the « Compte activé » flash, never shown (§10).
- Routes: §7 *Resource routes, state changes as sub-resources*. `handlers/accounts` with `route.Resource("accounts", …)`: `Index` `GET /accounts`, `Create` `GET /accounts/create`, `Store` `POST /accounts`, `Edit` `GET /accounts/{account}/edit`, `Update` `PUT /accounts/{account}` (`methodField` in the form), named `accounts.index`… `handlers/disabledaccounts`: `Store` `POST /accounts/{account}/disabled` disables, `Destroy` `DELETE /accounts/{account}/disabled` enables, named `accounts.disabled.store` and `accounts.disabled.destroy`.
- Messages, `actions/accounts.go`: `FindAccounts{Enabled *bool, Name string}` returns `[]models.Account` sorted by name, active only by default as pyxis (`nil`: all); `GetAccount{ID}` returns one (404 when missing), for the edit form and the item re-rendered after a state change (§7 *Every read through the bus, route models included*); `CreateOrUpdateAccount{ID, Name}`, ID 0 creating; `DisableAccount{ID}` and `EnableAccount{ID}` (pyxis's `ToggleEnableAccount` split, §7 *Resource routes, state changes as sub-resources*). pyxis's other order, by id (`GetBudgetCashFlowsByAccount`), comes with its step if it matters.
- Rule (pyxis's `AccountVoter`): `Account.CanDisable()`, active without entry nor assignment; `Account.CanEnable()`, disabled. `HasEntries` and `HasAssignments` filled by `WithExists`, by `FindAccounts` and `GetAccount` (one query for the whole list, where pyxis counted per row). A refusal answers 403: « Seul un compte actif sans entrée ni affectation peut être désactivé. », « Ce compte est déjà actif. ». The item's overlay shows only the allowed action, as pyxis.
- Form: §7 *Pyxis's commands bound from the form, validated by the bus only*. `r.Bind[actions.CreateOrUpdateAccount]()`; `ID` tagged `json:"-"`, set from `{account}` only, so a forged body cannot turn a creation into an update. Rules: name required, 255 characters at most, with pyxis's French messages in `rules/` (« Cette valeur ne doit pas être vide. », « Cette chaîne est trop longue. Elle doit avoir au maximum 255 caractères. »). A failure goes back to the form with its errors and input (pyxis re-rendered it with a 422); a success redirects to the list.
- Search: §7 *Searches in the query string*. `GET /accounts?enabled=…&name=…` read with `r.QueryInto`; « Actif » sends `all`, `yes` or `no` (a blank reads as missing, so « Tout » needs a value), `yes` by default; « Nom » contains, `%` and `_` searched literally (pyxis's `LikeExpression`). The form sits in the page, in a menu block; htmx swaps the list and pushes the URL; without JavaScript it is a plain GET.
- Fragments: §7 *htmx fragments, the docs' way*. `list` (root `#accounts`) answers the search; `item` (root `#account-{id}`) answers a state change. The item's overlay has its own id (`account-{id}-actions`; pyxis gave both the same, §10).
- Interface, §7 *Interface built page by page*: components button, card, list and item, long-press trigger, text field and segmented choice (pyxis's form theme, the two widgets used); the menu's Chercher and Ajouter buttons and its search panel; Stimulus controllers `overlay-trigger-long-press` and `search-form` ported to TypeScript, the latter without pyxis's lazy loading (no placeholder, no mutation observer). An overlay swapped out while open releases the page (`overlay-active` removed on disconnect). The grid's « Comptes » link after Statistiques, pyxis's order kept as the other links come. Wording from pyxis's YAML: « Comptes », « Nom », « Actif », « Tout », « Oui », « Non », « Editer », « Désactiver », « Activer », « Valider », « Retour », « Chercher », « Ajouter », « Aucune donnée ».
- On the way (2026-12-06), 2.1d: the search's filters are a `search` struct of the handler (`enabled` checked by `rule.In("all", "yes", "no")`, a wrong value dropped by `r.QueryInto`, so `yes` stays), mapped onto `FindAccounts`; the name's pattern escapes `\`, `%` and `_` as pyxis's `LikeExpression`, through the query builder's `WhereLike(…, false)` (`lower(name) like lower(?)` on MySQL). The layout's `<menu>` carries the `search-form` controller and a `menu-search` block; `components.search-panel` holds the folded panel, its GET form (`hx-get`, `hx-target`, `hx-push-url`) and pyxis's Retour and Chercher; `components.field-choice` is pyxis's segmented radios, its options given with `list` and `dict`. The panel is `inert` while folded and so are the menu's buttons while it is open (pyxis disabled them). `html/template` reads `data-action` as a URL, so a Stimulus action given through `merge` loses its `->` (`click-%3e…`): those use Stimulus's default event (`search-form#toggle` on a button), and an action with an explicit event is written in the markup (§10). The fragment convention gets two settings for `hx-push-url` (§7 *htmx fragments, the docs' way*).
- On the way (2026-12-06), 2.1c: `HasEntries` and `HasAssignments` are `*bool`, so an account read without `WithExists` cannot be disabled (`nil` is not « none »); both queries read them through one `accountsWithUse()` builder, and `DisableAccount` reads its account the same way, `EnableAccount` with a plain `model.Find`. The state is written with `model.Update` and `db.Values{"enabled": …}`. `disabledaccounts` answers htmx with the `item` fragment of `accounts.index`, rendered with the account as data, and a plain request with a redirect to the list. `grid-action-button` renders a `<button type="button">` when given no `URL`, so an htmx action is not a link that a click without JavaScript would GET; it takes `Attrs` for `hx-post` or `hx-delete`, `hx-target` (`#account-{id}`) and `hx-swap`. `overlay-active` is styled nowhere, here as in pyxis: the overlay controller still removes it when disconnected open.
- On the way (2026-12-06), 2.1b: components `button` (an `<a>` when given `Href`, else a `<button type="button">`) and `card`, their variants as maps of classes (pyxis's `cva`); `page-title` takes `Before` (pyxis's `beforeActions`, the back button), `overlay` takes `SubHeader` (the account's name); `field-text` writes pyxis's form row (label with the required dot, input, first error, spacing), with `required` on the input as Symfony rendered it, so a browser stops a blank name before the server (the server's rule is still tested). `merge` writes attributes in alphabetical order. The `create` icon joins `icons` (pyxis wrote its class in the menu). The long-press controller keeps what pyxis's template used (target, 400 ms, touch and main button, no context menu, the release not clicking), without its unused options (vibration, active and triggered classes), its listeners bound once.
- On the way (2026-12-06), 2.1a: the list is a plain `<ul id="accounts">` written by the page, and `components.list-item` the styled card inside each `<li>`, so an item's `<li>` can hold its long-press trigger and its overlay side by side (2.1b); no list component.
- Sub-steps: 2.1a the list (`FindAccounts`, `Index`, list and item, the grid link); 2.1b create and rename (`CreateOrUpdateAccount`, `GetAccount`, `rules/`, the form and its fields, Ajouter, long press and the item's overlay with Editer); 2.1c disable and enable (the two commands and the rule, `disabledaccounts`, the `item` fragment); 2.1d search (the filters, the search panel and its controller, the segmented choice, the `list` fragment). One commit each.

**To settle**

—

### 2.2 Gérer ses budgets

The user manages their budgets, yearly provision envelopes with a target amount: sees the active ones sorted by name with their amount, creates one and changes it (active or not, name, amount typed in euros), disables it and enables it again, searches by name and state; the list shows what the past years left on each budget (« Surplus sur N-1 », « Dépassement sur N-1 ») and its split by account (« Voir la répartition »). Follows the accounts (2.1); unblocks entries (2.4).

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2) « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Amounts in integer cents*, *Resource routes, state changes as sub-resources*, *Every read through the bus, route models included*, *Pyxis's commands bound from the form, validated by the bus only*, *Searches in the query string*, *htmx fragments, the docs' way*, *Amounts typed in euros, as decimals in commands*; §6 1.6 (Flowbite's JavaScript and the tooltip come here).

**Decided**

- Scope: the list, create and change, disable and enable, search, the carried balance and its split by account. Later: « Équilibrer » (3.2), a budget's progress and status (3.5, read by the home page only; first announced for 2.2 in §6 1.4), the budgets' history (3.4). Not rewritten: `FindBudgetsQuery`'s dead filters (§7 *Legacy tools and dead code not rewritten*); the « Budget activé » flash, never shown (§10).
- Routes, as the accounts': `handlers/budgets` with `route.Resource("budgets", …)` (`Index`, `Create`, `Store`, `Edit`, `Update`); `handlers/disabledbudgets`, `Store` `POST /budgets/{budget}/disabled` disables, `Destroy` `DELETE` enables; `handlers/budgetcashflows`, `Index` `GET /budgets/{budget}/cash-flows`, the split by account that htmx puts under the budget (pyxis's Turbo frame).
- Messages, `actions/budgets.go`: `FindBudgets{Enabled *bool, Name string}`, active only by default and sorted by name as pyxis, each budget with its carried balance by account; `GetBudget{ID}`; `CreateOrUpdateBudget{ID, Name, Amount, Enabled}`, ID 0 creating; `DisableBudget{ID}` and `EnableBudget{ID}` (pyxis's `ToggleEnableBudget` split); `GetBudgetCashFlowsByAccount{BudgetID}`.
- Rule (pyxis's `BudgetVoter`): a read-only budget is neither changed, disabled nor enabled (`CanManage`); only an active budget is disabled, only a disabled one enabled. A refusal answers 403 with a French message, as the accounts'. The item has no overlay when the budget is read-only, as pyxis. The edit form of a read-only budget still opens by its URL, as pyxis; its submission is refused.
- Amount: §7 *Amounts typed in euros, as decimals in commands*. `Amount numeric.Decimal`; required, strictly positive (« Cette valeur doit être strictement positive. », pyxis's `Positive`), two decimals at most (« Veuillez saisir un montant valide. », pyxis's money field); the handler stores cents.
- Display: a `currency` view function writes an amount in cents as pyxis's filter (« 1 200.00 € », the sign forced on demand: « +150.00 € »), the framework's `number.Cents` writing English formats (« €1,200.00 »); a component `amount` colors it as pyxis's macro (green from 0 up, secondary below, muted for a disabled budget).
- Carried balance (pyxis's `Budget::getCashFlow`): the sum of a budget's entries created before 1 January of the current year, plus those flagged `balance`. pyxis loaded every entry of each budget; here one query grouped by budget and account for the whole list, the year read from the application's clock (`date.Now`, UTC), so tests move it around 1 January. From the balances by account: « Surplus sur N-1 » or « Dépassement sur N-1 » with the signed total, and « Voir la répartition » when an account's balance is not zero (both can show, as pyxis). The split lists the active accounts whose balance is not zero, by account id as pyxis.
- Form: Actif (Oui, Non), Nom, Montant; the amount in a number field (step 0.01, « € » on the right, pyxis's money widget), shown in euros when changing a budget; Actif on Oui when creating.
- Search, as the accounts': `GET /budgets?enabled=…&name=…`, Actif (Tout, Oui, Non; Oui by default), Nom containing, `%` and `_` literal. The handler's `search` struct is copied from the accounts' rather than shared: the entries' search will differ.
- Fragments: `list` (`#budgets`) answers the search, `item` (`#budget-{id}`) a state change, the split its own block under the item.
- Interface: page « Budgets » with the budget icon; the grid's « Budgets » link between Statistiques and Comptes (pyxis's order); the item shows the name (struck when disabled) and the amount, then the tooltip of the carried balance and « Voir la répartition »; the overlay offers Editer, Désactiver or Activer; the menu Chercher and Ajouter. Flowbite's JavaScript comes with the tooltip, driven by a Stimulus controller that creates Flowbite's tooltip when its element connects and destroys it when it leaves, so an item swapped by htmx keeps its own (pyxis's global initialization on page load missed them). Wording from pyxis's YAML: « Budgets », « Montant », « Actif », « Nom », « Surplus sur N-1 », « Dépassement sur N-1 », « Voir la répartition ».
- On the way (2026-12-06), 2.2a: `currency` reads the digits from `numeric.New(cents, 2)`, exact, and groups the thousands with a plain space as pyxis's `number_format` (so a narrow screen may wrap inside an amount, as in pyxis); it sits in `resources/` next to `icon`. `components.amount` takes `Amount`, `Muted` and `Signed`; pyxis's `color` option, set by every budget page, comes with the first page leaving it off.
- On the way (2026-12-06), 2.2b: the amount's rules are `rules.Money` (`DecimalBetween(0, 2)`) then `rules.PositiveAmount` (`Min(0.01)`, exact on a decimal, the framework's `GT` comparing two fields): with two decimals at most, 0.01 or more is « strictly positive », and `0.001` gets the money message. `Required` left out of the amount: a blank field reads as missing, so the bus validates a zero decimal, which `Required` lets through when it checks a struct; the positive rule answers it. `cents` multiplies by 100 and rounds to the unit, exact. `field-text` takes `Type`, `Step` and `Suffix`, pyxis's money widget being its simple widget with a suffix (`type="number"`, `step="0.01"`, « € » on the right), so the browser stops a third decimal itself. The form's data has `Enabled` (« 1 » or « 0 », the Actif choice's values, which `r.Bind` reads as a bool) and `Amount` (in euros, blank for a new budget, where pyxis's field may have shown 0). A read-only budget's item has no long press at all, where pyxis wrapped it in one with no overlay to open.
- On the way (2026-12-06), 2.2c: `Budget.CanDisable()` and `CanEnable()` add the state to `CanManage()`; the refusals answer « Seul un budget actif, hors lecture seule, peut être désactivé. » and « Seul un budget désactivé, hors lecture seule, peut être activé. ». Both commands read their budget with a plain `model.Find`, its rules needing no relationship. `disabledbudgets` is `disabledaccounts` for budgets: the `item` fragment of `budgets.index` for htmx, a redirect to the list otherwise.
- On the way (2026-12-06), 2.2d: the accounts' search as is: `FindBudgets` takes `Name` and uses the accounts' `contains` (same package); the handler's `search`, the `Vary` header and the `list` fragment, the menu's Chercher and the search panel, the Ajouter button hidden while it is open.
- On the way (2026-12-06), 2.2e: `withCashFlows` fills `Budget.CashFlows` (a `db:"-"` field) for `FindBudgets` and `GetBudget`, so the item re-rendered after a state change keeps its detail: one query on `entries` grouped by budget and account, `created_at` before 1 January of `date.Now`'s year (UTC) or `flags` containing `balance` (`OrWhereGroup` around `WhereJSONContains`, §10), the groups summing to zero left out by `having`. `HasCashFlowToBalance()` is then « an account remains », and the total is the sum of those accounts. `GetBudgetCashFlowsByAccount` reads the budget through `GetBudget` (404 when missing), then the active accounts among those that remain, by id. The detail shows only when an account remains (pyxis rendered an empty one for every budget). `budgetcashflows.Index` answers htmx with the `cash-flows` fragment, put into `#budget-{id}-cash-flows`, and a plain request with a redirect to the list, both with `Vary: HX-Request`; « Voir la répartition » is a button with `hx-get` (pyxis: a link fetching a Turbo stream). `components.tooltip` takes `ID`, `Title`, `Placement`, `Content` and `Attrs`, pyxis's variants as maps; the `tooltip` controller imports Flowbite's `Tooltip` from `flowbite/lib/esm/components/tooltip`, the package's entry initializing on page load every `data-tooltip-target`, which is also the Stimulus target attribute of a `tooltip` controller; the placement's type comes from Flowbite's options, Popper being only its dependency. `html/template` writes the forced « + » as `&#43;`, shown as « + ». `components.amount` trims its trailing newline, which fell inside the `<small>` around it.
- Sub-steps: 2.2a the list (`FindBudgets` without the balance, `Index`, list and item, `currency` and `amount`, the grid link); 2.2b create and change (`CreateOrUpdateBudget`, `GetBudget`, the amount's rules, the money field, the form, Ajouter, the overlay with Editer, the read-only refusal); 2.2c disable and enable (the two commands, `disabledbudgets`, the `item` fragment); 2.2d search (the filters, the search panel); 2.2e the carried balance and its split (the grouped query, `GetBudgetCashFlowsByAccount`, `budgetcashflows`, Flowbite and the tooltip controller). One commit each.

**To settle**

—

### 2.3 Gérer ses affectations

The user sets part of an account's spending money aside for personal projects: sees every assignment sorted by name with its balance (its starting amount plus its linked entries), its target, its progress and its account; creates one and changes it (account, name, starting amount, optional target) within what remains available on the account; removes one after confirming; searches by account and name; and sees an account's split (« Voir la répartition »: spending, provisions, assignments). Follows the accounts (2.1); unblocks entries (2.4).

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2) « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Amounts in integer cents*, *Resource routes, state changes as sub-resources*, *Every read through the bus, route models included*, *Pyxis's commands bound from the form, validated by the bus only*, *Searches in the query string*, *htmx fragments, the docs' way*, *Amounts typed in euros, as decimals in commands*; §5 *Settled in their step* (an account's « Voir la répartition », read first by the assignment rule).

**Decided**

- Scope: the list, create and change, remove, search, an account's split. Later: an entry linked to an assignment and its rule « assignment balance too low » (2.4), periodic entries feeding an assignment and stopping at its target (2.5), the balances of several or all accounts in the entries' header (2.4). pyxis's `GetAssignmentBalance` is folded into the account's split, its only reader. (2.3-1)
- Routes: `handlers/assignments` with `route.Resource("assignments", …)` (`Index`, `Create`, `Store`, `Edit`, `Update`, `Destroy`; pyxis removed with `DELETE /assignments/{id}/remove`); `handlers/accountbalances`, `Show` `GET /accounts/{account}/balance`, named `accounts.balance.show`, the split that htmx puts under the account (pyxis: `/accounts/{id}/cash-flow`). (2.3-2)
- Messages: `actions/assignments.go`, `FindAssignments{AccountID, Name}` sorted by name, all of them by default as pyxis, each with its balance and its account; `GetAssignment{ID}`; `CreateOrUpdateAssignment{ID, AccountID, Name, Amount, Target}`, ID 0 creating; `RemoveAssignment{ID}`. `actions/accounts.go`, `GetAmountBalance{AccountID}`.
- Balance (pyxis's `Assignment::getBalance`): the starting amount plus the sum of the linked entries, read with `WithSum("entries", "amount")`, one query for the list (pyxis loaded each assignment's entries); `Assignment.Balance()` and `TargetProgress()`. Progress: none without a target (or one of 0 or less), « Complet » from 100 %, otherwise rounded to the unit as pyxis's `number_format` (99.5 % shows « 100% » without « Complet », kept). (2.3-3)
- Account's split (pyxis's `GetAmountBalance` for one account): `models.AmountBalance` with Provision, the entries with a budget; Affectation, the balances of the account's assignments; Dépense, the entries without budget minus Affectation; the total, every entry of the account. An unknown account answers 404 (pyxis). One account only: pyxis's list of accounts and its « all accounts » form serve only the entries' header, which brings them (2.4). Shown: the total, colored, then Dépense, Provision, and Affectation only when above 0 (pyxis). `components.amount` gets pyxis's `color` option. pyxis's « Balance » tooltip on the total uses Bootstrap attributes in a Flowbite app, never shown: not rewritten (§10). (2.3-4)
- Rule (pyxis's `AmountLessOrEqualTotalValueAccount`): the starting amount plus the assignment's linked entries may not exceed the account's total minus the balances of its other assignments. In the command's rules: on the amount, a `rule.Func` asking `GetAmountBalance` through the bus (pyxis's validator dispatched it too); on the account, a rule refusing a change of account while entries are linked (« Le compte ne peut pas changer : des entrées sont liées à cette affectation. »), the amount then left unchecked (pyxis). A missing, unknown or disabled account gets its own rule's error, the amount rule staying silent. Message: « Ce montant doit être inférieur ou égal au montant encore disponible sur le compte (1 000.00 €) », the highest starting amount in the app's format (`currency`), where pyxis wrote « 1 000,00€ » (2.3-5 b, the user). pyxis checked it once its form was valid; the bus validating everything at once, a blank name and a too high amount show both errors (§7 *Pyxis's commands bound from the form, validated by the bus only*). (2.3-5)
- Form: Compte, a select of the active accounts by name, the first one selected for a new assignment (Symfony's required choice without placeholder), an unknown or disabled account refused with « Le choix sélectionné est invalide. »; Nom, required, 255 characters at most; Montant de départ, 0 or more (« Cette valeur doit être supérieure ou égale à zéro. », pyxis's `PositiveOrZero`), two decimals at most, « 0.00 » for a new assignment (pyxis's default: an envelope filled over time); Objectif, optional, strictly positive when typed, blank for none. A new component `field-select`, pyxis's select field. (2.3-6)
- Remove: the overlay's « Supprimer » (secondary color, pyxis) after the browser's confirmation « Supprimer « Vacances » ? Cette action est définitive. » (`hx-confirm`; pyxis's Turbo confirm, both `window.confirm`); `RemoveAssignment` answers 404 for an unknown assignment and has no rule (pyxis); the database unlinks its entries and periodic entries (1.4), which count as spending again. htmx removes the item (`hx-swap="delete"`, an empty 200), a plain request redirects to the list. The last one removed leaves an empty list without « Aucune donnée », as pyxis's Turbo stream. (2.3-7)
- Search: `GET /assignments?account=…&name=…`: Compte (« Tout », then the active accounts by name), Nom containing, `%` and `_` literal; no filter by default (pyxis lists them all). (2.3-8)
- Fragments: `list` (`#assignments`) answers the search; the account's split its own block under the account (`#account-{id}-balance`).
- Interface: page « Affectations » with the assignment icon; the grid's « Affectations » link after Comptes (pyxis: Comptes, Entrées périodiques, Affectations; the periodic entries come in 2.5). The item shows the name, then the balance, « / 2 000.00 € » muted with a target, the account (its icon, tooltip « Compte ») and the progress (the bullseye, tooltip « Progression vers l'objectif »), with a component `entity-value-item` (pyxis's `List:EntityValueItem`, its tooltip on top); the overlay offers Editer and Supprimer; the menu Chercher and Ajouter. The accounts' item gets « Voir la répartition » next to the name, on every account (pyxis), and its split a component `metric-overview-item` (pyxis's `List:MetricOverviewItem`). `grid-action-button` gets a color. Wording from pyxis's YAML: « Affectations », « Compte », « Nom », « Montant de départ », « Objectif », « Progression vers l'objectif », « Complet », « Supprimer », « Dépense », « Provision », « Affectation », « Voir la répartition ». (2.3-9)
- On the way (2026-12-06), 2.3a: `Assignment.EntriesAmount` (`model:"sum=entries.amount"`) is filled by `WithSum`; `Balance()` falls back to the starting amount when it is not, and `TargetCompleted()` gives the view « Complet ». The progress is written by a view function `percent`, pyxis's `number_format(…, 0)`: halves away from zero (Go's `%.0f` rounds them to even, 12.5 % would show « 12% ») and no « -0 » (PHP 8). `components.entity-value-item` wraps `components.tooltip`, its value a block defined in its own file (`render` reads a block of the same file); the `target` icon joins `icons` (pyxis wrote `fa-solid fa-bullseye` in place). The names are sorted by MySQL's collation, accents ignored (« Épargne » before « Travaux »), as pyxis on the same database. The item has no overlay until 2.3c.
- On the way (2026-12-06), 2.3b: `models.AmountBalance` (`Spent`, `Forecast`, `Assignments`, `Total()`) sits in `models/account.go`. `GetAmountBalance` reads the account (404), the entries' two sums in one query (`sum(case when budget_id is null …)`, `First`), and the account's assignments through `findAssignments`, which takes `AccountID` (the search's filter, 2.3e), their `Balance()` summed: the balance is defined in one place (pyxis: three queries, the entries, the starting amounts, the linked entries). The figures are written by `currency` alone: pyxis's macro without color wrote a bare `<span class="">`, so `components.amount` gets no `color` option after all. « Voir la répartition » is a button with `hx-get` into `#account-{id}-balance`, an empty block always in the item (pyxis's Turbo frame); a second click fetches the split again; a disabled account offers it too (pyxis). The view's blocks are `amount-balance` and `amount-balance-frame`: a page's `define` replaces the layout's `block` of the same name, and `balance` is the layout's (the balance header, 2.4 and 3.5), which then rendered the split at the top of every account page.
- On the way (2026-12-06), 2.3c: `CreateOrUpdateAssignment`'s rules: on the account, `rule.Bail`, `rules.ActiveAccount` (`model.Exists[models.Account]().Where("enabled", true)` with Symfony's choice message, for the entries and periodic entries too), then `keepsItsAccount`; on the amount, `rule.Bail`, `rules.Money`, `rules.PositiveOrZeroAmount`, then `fitsTheAccount`; so a business rule runs only once its field's own rules pass. Both ask `GetAssignment` (with `GetAmountBalance` for the amount) through the bus, and say nothing for an unknown account (its rule answers) or an unknown assignment (its handler answers 404). `Required` is left out of the account: a blank select reads as 0, which `Required` lets through when the bus validates a struct (as a zero decimal, §10), and `ActiveAccount` answers it with « Le choix sélectionné est invalide. » (pyxis: « Cette valeur ne doit pas être nulle. », a forged request only). A blank target binds to a nil `*numeric.Decimal`: no target. The message's figure is written by `resources.Currency`. `GetAssignment` reads the balance and `HasEntries` (`exists=entries`), for the edit form and the rules. The form's data: `AccountOptions`, `AccountID` (blank for a new assignment, so no option is `selected` and the browser shows the first, as Symfony's required select without placeholder), `Amount` (« 0.00 » for a new one) and `Target` (blank without target); the page title shows the account icon, as pyxis's form (§10). Components: `field-select` (pyxis's select with its chevron inline, `Options` of `Value` and `Label`, a `Placeholder` for the search), and `field-label` and `field-error` taken out of `field-text` to share them. The item gets its long press and its overlay with Editer, the menu Ajouter.
- On the way (2026-12-06), 2.3d: `RemoveAssignment` reads its assignment (404) and deletes it with `model.Delete`. `assignments.Destroy` answers htmx with an empty 200 (`web.Text("")`: htmx swaps nothing on a 204, so `hx-swap="delete"` would not remove the item), a plain request with a redirect to the list, both with `Vary: HX-Request`. `grid-action-button` takes `Color` (`primary`, `secondary`), pyxis's variants as a map. The test client has no assertion on an exact body: the test reads `Body`.
- On the way (2026-12-06), 2.3e: `FindAssignments` takes `Name` (the accounts' `contains`); the handler's `search` reads `account` as an `int64` (blank or not a number: all) and `name`; the htmx answer renders the `list` fragment without reading the accounts, the page reads the active accounts for the Compte field (`activeAccounts`, shared with the form, as `accountOptions`). The field is `field-select` with « Tout » as `Placeholder`. The `tooltip` controller (2.2e) now registers each tooltip with Flowbite under an id of its own (the element's id and a counter): htmx connects the new element before the old one leaves, so the new tooltip replaced the old one in Flowbite's registry, under their shared element id, and the old one then unregistered the new one (« Instance with ID … does not exist. » once that one left in turn, after a second search).
- Sub-steps: 2.3a the list (`FindAssignments` with the balance, `Index`, list and item, `entity-value-item`, the grid link); 2.3b an account's split (`GetAmountBalance`, `accountbalances`, `metric-overview-item`, the accounts' « Voir la répartition »); 2.3c create and change (`CreateOrUpdateAssignment` and its rules, `GetAssignment`, `field-select`, the form, Ajouter, the overlay with Editer); 2.3d remove (`RemoveAssignment`, `Destroy`, Supprimer); 2.3e search (the filters, the search panel). One commit each.

**To settle**

—

### 2.4 Saisir et retrouver ses entrées

The user records the movements of their accounts: sees their entries newest first, six per page, those without flag by default, each with its date, its signed amount, its flags, its type (a provision on a budget, a spending otherwise) and its account; enters one and changes it (account, name, budget, amount, and when entering, an assignment of the account to draw on, never below zero); removes one after confirming, unless the application made it (a flag); searches by name, type, flags, account and budget. Every page shows at its top the balance of all accounts, the first three accounts, and its split between spending and provisions. Follows budgets (2.2) and assignments (2.3); unblocks periodic entries (2.5) and the operations (3.x).

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2) « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Amounts in integer cents*, *Entry flags in a JSON column*, *Dates stored in UTC*, *French where pyxis shows English* (the format of dates), *Interface built page by page* (pagination, the balance header), *Resource routes, state changes as sub-resources*, *Every read through the bus, route models included*, *Pyxis's commands bound from the form, validated by the bus only*, *Searches in the query string*, *htmx fragments, the docs' way*, *Amounts typed in euros, as decimals in commands*; §5 *Settled in their step* (the format of dates; the balances by account in the header, `FindAccountIds`, `GetAmountBalance` for several accounts and for all).

**Decided**

- Scope: the list (paginated, the entries without flag by default, as pyxis), the balance header on every page, enter and change, remove, search. Later: the header's Transfert button (3.1, §7 *Interface built page by page*); the flags the application sets (transfer 3.1, balancing 3.2, periodic entries 3.3), the command getting `Flags` with its first dispatcher; periodic entries feeding an assignment (2.5). pyxis's `GetEntryBalance` is already folded into `GetAmountBalance` (2.3b, one query); `FindAccountIds`, read only by the header, is folded into `FindAccounts` (every account by name). Not rewritten: `FindEntriesQuery`'s date filters, read by nothing (§7 *Legacy tools and dead code not rewritten*). (2.4-1)
- Dates: §7 *Dates shown in French, at Paris time*. pyxis's format (Twig's `format_datetime`, medium date and short time) in French, the month in letters: « 9 sept. 2025, 20:39 », in Europe/Paris, UTC being for storage only. A view function of ours, `dateTime`, the docs' `date` writing English months only (and an app function named `date` would replace it). (2.4-2, the user)
- Pagination: the docs' `Paginate` through the bus: `FindEntries` carries the `pagination.Page` of `r.Page(6)` and returns a `*pagination.Paginator[models.Entry]`. Six per page (pyxis's `PaginableTrait`); newest first, `created_at` then `id` descending (pyxis: `createdAt` only, §10). Laravel's `pagination::links` in pyxis's look (arrows, the current page in the gradient, « … » for a gap), with `OnEachSide(1)` (pyxis's `page_range: 2`), nothing on a single page; first a component of ours, then (2026-12-06, 2.4a) Laravel's own views published with `vendor:publish pagination link links` and restyled, the docs' way to restyle them. Its links keep the search (`Appends`); htmx swaps the list and pushes the URL, the links boosted (`hx-boost` on their block, targeting `#entries`). A wrong page reads as the first (pyxis's `PaginationBuilder`), one past the last shows « Aucune donnée ». Not kept: `SimplePaginate` and cursors, without page numbers. (2.4-3)
- Balance header: on every page, loaded by htmx once the page is shown (`hx-trigger="load"`), as pyxis's lazy Turbo frame: `handlers/balance`, `Show` `GET /balance`, named `balance.show`, its loader in the layout's `balance` block. Shown as pyxis: a card with « Balance » and the total of all accounts (`GetAmountBalance{AccountID: 0}`); the first three accounts by name, disabled ones included, each with its total (`FindAccounts` with every account, `GetAmountBalance` for each), and « Voir tous les comptes » to the accounts list beyond three; Dépense and Provision with their icons. Refreshed after an entry is removed in place, by an `HX-Trigger` event its loader listens to (pyxis kept its figures until the next page, §10). Without JavaScript, no header (pyxis's frame neither). Not kept: `view.Share` in a middleware (computed for every request, posts and fragments included); a view function asking the bus (a query hidden in the layout, run by the error pages too). (2.4-4)
- Form: Compte, the active accounts by name, the first one selected (Symfony's required choice without placeholder); Nom; Budget, optional, the active budgets by name, « -- Pas de budget -- »; Montant, in euros, negative or positive; Affectation à utiliser, when entering only, the assignments of the account shown, by name, « -- Pas d'affectation -- ». The field follows the account: the account's select gets `GET /entries/create?account=…` with htmx, which answers the field's fragment; without JavaScript the same URL is the whole form for that account. pyxis showed the field only once the account was changed (§10). Not kept: a sub-resource `GET /accounts/{account}/assignments`; one select of every assignment grouped by account (another account's assignment offered). (2.4-5)
- Rules, in the command's rules: account, an active account (« Le choix sélectionné est invalide. », a blank one included, as 2.3); name, required, 255 characters at most; amount, two decimals at most, not 0 (« Cette valeur ne doit pas être égale à 0. », pyxis's `NotEqualTo(0)`); budget, optional, an active budget otherwise (« Le choix sélectionné est invalide. »). When entering, the assignment, optional: one of the account's (« Le choix sélectionné est invalide. », pyxis's choice list); refused with a budget (« Une affectation ne peut être utilisée que pour une entrée sans budget. »); its balance after the entry not below zero (pyxis's `HasEnoughAmountAssignment`, on the amount: « Le montant de l'affectation doit être inférieur ou égal au montant restant de l'affectation : 150.00 €. », the balance in the app's format as 2.3-5 b, where pyxis wrote « 150,00 »). On a change, the entry keeps its assignment, never read from the form, and the balance is checked without the stored amount; a budget on a linked entry is refused, the message under Budget (pyxis's path `assignment` has no field on the edit form); moving a linked entry to another account is refused, « L'affectation doit appartenir au compte sélectionné. » (pyxis's message for periodic entries; pyxis allowed it, §10), as 2.3 keeps an assignment with entries on its account. A flagged entry is neither changed nor removed (pyxis's `EntryVoter`): `Entry.CanManage()`, without flag; no overlay on its item (pyxis), and a forged request answers 403 « Une entrée étiquetée ne peut être ni modifiée ni supprimée. ». (2.4-6)
- Remove: as 2.3d: the overlay's « Supprimer » after « Supprimer « Courses » ? Cette action est définitive. »; `RemoveEntry` answers 404 for an unknown entry, 403 for a flagged one; htmx removes the item and the header is refreshed, a plain request redirects to the list. A linked entry removed gives its amount back to its assignment.
- Search: `GET /entries?name=…&type=…&flags[]=…&account=…&budget=…`: Nom containing, `%` and `_` literal; Type, « Tout », « Provision », « Dépense » (segmented choice; with or without budget); Étiquettes, a multiple select of « Sans étiquette », « Équilibrage », « Transfert », « Entrée périodique », « Caché », several meaning any of them (pyxis's `OR`), « Sans étiquette » being no flag at all; Compte and Budget, « Tout » then the active ones by name. Without `flags` in the URL, the entries without flag (pyxis's default); the form always sends a marker among the flags too, so a search with none selected shows every entry, as pyxis's search did: first a blank `flags`, then (2026-12-06, 2.4e) `flags[]=all`, Laravel dropping a list that holds a blank value. A new search starts at page 1. (2.4-7)
- Messages and model: `actions/entries.go`, `FindEntries{Name, Type, Flags, AccountID, BudgetID, Page}` with each entry's account and budget; `GetEntry{ID}`; `CreateOrUpdateEntry{ID, AccountID, Name, Amount, BudgetID, AssignmentID}`, ID 0 creating, `AssignmentID` read when entering only; `RemoveEntry{ID}`. `actions/accounts.go`, `GetAmountBalance{AccountID}` for all accounts without one (pyxis's empty list): first 0, then (2026-12-06, 2.4b) a pointer, nil for all, since 0 would have read `/accounts/0/balance` as the split of every account. `models.Entry`: `IsForecast()`, `CanManage()`, the flags' labels. Routes: `route.Resource("entries", …)` (`Index`, `Create`, `Store`, `Edit`, `Update`, `Destroy`; pyxis: `/entries/{id}/update`, `DELETE /entries/{id}/remove`), `GET /balance`. (2.4-9)
- Fragments: `list` (`#entries`, with its pagination) answers the search and the page links; the form's assignment field answers a change of account; the header is a view of its own.
- Interface: page « Entrées » with the entry icon; the grid's « Entrées » link after Statistiques (pyxis's order). The item, as pyxis: the name and, on its right, the date muted (tooltip « Date de valeur », on the left); the amount colored, with its sign when negative only (pyxis's `currency.amount(entry.amount, true)` passes the color, not the forced sign); the flags as badges (« Équilibrage », « Transfert », « Entrée périodique », « Caché »); the type, « Provision » in the secondary color with the budget's name as tooltip, or « Balance » in the primary color with « Type » (pyxis's word for a spending, kept); the account (tooltip « Compte »). `entity-value-item` gets pyxis's `Color`. The overlay offers Editer and Supprimer; the menu Chercher and Ajouter. Wording from pyxis's YAML: « Entrées », « Date de valeur », « Type », « Compte », « Budget », « Nom », « Montant », « -- Pas de budget -- », « Affectation à utiliser », « -- Pas d'affectation -- », « Étiquettes », « Sans étiquette », « Équilibrage », « Transfert », « Entrée périodique », « Caché », « Balance », « Dépense », « Provision », « Voir tous les comptes ». (2.4-8)
- Sub-steps: 2.4a the list (`FindEntries` paginated, `Index`, the item, the pagination views, `dateTime`, `entity-value-item`'s color, the grid link); 2.4b the balance header (`GetAmountBalance` for all accounts, `handlers/balance`, the layout's loader); 2.4c enter and change (`CreateOrUpdateEntry` and its rules, `GetEntry`, the form and its assignment field, Ajouter, the overlay with Editer); 2.4d remove (`RemoveEntry`, `Destroy`, Supprimer, the header refreshed); 2.4e search (the filters, the search panel, a multiple select, the badges). One commit each. The badges first in 2.4a, then (2026-12-06) in 2.4e: the list shows a flagged entry only once searched.
- On the way (2026-12-06), 2.4e: Laravel reads a list from the query string written `flags[]=…` only (a repeated `flags=` reads as nothing), and drops the whole list when one value is blank: hence the marker `all` (2.4-7). The search opens with « Sans étiquette » chosen, pyxis's query default, the list's own filter. Type: « Tout » blank, « Provision » `forecast`, « Dépense » `spent`, `models.EntryType` (pyxis's `EntryTypeEnum`); an unknown type reads as all. `models.Flags`, in pyxis's order, and `EntryFlag.Label()` name the options and the badges (pyxis's markup, after the amount). `field-select` gets `Multiple`, its options chosen by the docs' `selected` (a list matching any of its items), and `ID`, `flags[]` being no id; the multiple select keeps pyxis's look, the browser's list box. The page links keep the search through `Appends`, in the request's order, without its blank fields.
- On the way (2026-12-06), 2.4d: the header's loader listens to `balance-changed` on the body (`hx-trigger="load, balance-changed from:body"`), which `Destroy` sends to htmx in `HX-Trigger`: named after what the header shows, so a later change of balances in place sends the same; htmx fires it on receiving the answer, before the item goes. `RemoveEntry` reads its entry and refuses a flagged one itself, as pyxis's handler; nothing to give back by hand, an assignment's balance counting its entries.
- On the way (2026-12-06), 2.4c: the form shows the account the query string names, else the one of the last failed attempt (the session's old input), else the first active one; a blank account has no assignment to offer (`FindAssignments` without account reads them all). The Montant of a new entry is blank, 0 being refused. A flagged entry's edit form answers 403 too, never shown: `actions.ErrFlaggedEntry`, shared by the handler and the command. The messages sit under the field the user changes: the assignment's under Affectation à utiliser when entering, under Budget on a change, the account's move under Compte. `rules.NonZeroAmount` and `rules.ActiveBudget` beside `ActiveAccount`; `field-select` takes `Attrs` (the account's `hx-get`).
- On the way (2026-12-06), 2.4b: the header in one request, `handlers/balance` asking the total, then `FindAccounts` and each of the first three accounts' split (pyxis: two frames, the accounts' one loading after the card); a view of its own, without the layout. pyxis's `<twig:Card class="p-0">` and its accounts' `MetricOverviewItem` classes, merged by `tailwind_merge`, become variants: the card's size `none`, the metric's `Width` `auto` (`flex-initial w-auto`), its icon optional. The error pages, in the layout, load the header too.
- On the way (2026-12-06), 2.4a: `FindEntries{Flags, Page}`, an entry carrying any of `Flags`, every entry when empty; `actions.WithoutFlag` (« none ») stands for no flag at all, the list's default (pyxis's `WITHOUT_FLAG_VALUE`), each flag a `WhereJSONLength` or `WhereJSONContains` group joined by `or`. `dateTime` in `resources/datetime.go`, the zone database embedded (`time/tzdata`), the production image having none.

**To settle**

—
### 2.5 Gérer ses entrées périodiques

The user describes the movements that come back each month on the same day: a fixed positive amount, a saving that may feed an assignment of the account and stop once its target is reached (« Balance »), or the yearly amounts of budgets split over twelve months (« Provision »). They see the active ones by name, each with its monthly total, its type, its account, its day, its assignment and its number of budgets; create and change one; remove one after confirming; search by state, name and type. Applying them each day, which makes the entries flagged « Entrée périodique », is 3.3. Follows the entries (2.4); unblocks 3.3 and the demo data (4.1).

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2) « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Amounts in integer cents*, *Amounts typed in euros, as decimals in commands*, *Dates stored in UTC*, *Resource routes, state changes as sub-resources*, *Every read through the bus, route models included*, *Pyxis's commands bound from the form, validated by the bus only*, *Searches in the query string*, *htmx fragments, the docs' way*, *Interface built page by page*.

**Decided**

- Scope: the list, create and change, remove, search. Later: applying them (3.3), the demo data (4.1). No Désactiver in the overlay, as pyxis: the state is the form's « Active ». (2.5-1)
- List: `/periodic-entries` (Laravel's URL, pyxis's `/periodic_entries`), the active ones by default, by name (pyxis's `FindPeriodicEntriesQuery` defaults). Each item: the name, struck through and muted when disabled; the total, colored; the type, « Provision » in the secondary color or « Balance » in the primary color, tooltip « Type »; the account (« Compte »); « Jour 15 » (« Date d'exécution », the calendar-day icon); the assignment when there is one (« Affectation »); for a provision its number of budgets (« Nombre de budget(s) actif », the coins icon). The total: the amount of a « Balance »; for a « Provision » the sum of its active budgets' base monthly shares (the yearly amount divided by 12, the remainder's cents left out), as pyxis's `getTotalAmount`. The grid's « Entrées périodiques » link between Comptes and Affectations (pyxis's order). (2.5-2)
- Number of budgets: the active ones only, as the label says and as the total counts (pyxis counts the disabled ones too, §10). Not kept: pyxis's count. (2.5-3, the user)
- Form, in pyxis's order: Compte, the active accounts by name, the first one selected; Nom; Montant, in euros, optional; Affectation à alimenter, the account's assignments by name, « -- Pas d'affectation -- », following the account with htmx as in 2.4, and changeable on an edit (unlike an entry's); « Désactiver une fois l'objectif de l'affectation atteint », Oui or Non; Date d'exécution, a date field, blank for a new one (pyxis's command); Budgets, a multiple select of the active budgets by name (2.4e's `field-select`); Active, Oui or Non. On an edit, a budget disabled since is no longer offered and leaves on saving, as pyxis. (2.5-4)
- Rules, pyxis's, in the command's rules: account, an active account (« Le choix sélectionné est invalide. »); name, required, 255 characters at most; date, required; without budget, an amount above 0 (« Cette valeur doit être supérieure à 0. », pyxis's `GreaterThan(0)`); with budgets, no amount (« Cette valeur doit être nulle. »); neither, « Renseignez un montant ou au moins un budget. » under Budgets; budgets, active ones (« Le choix sélectionné est invalide. »); the assignment, one of the account's (« Le choix sélectionné est invalide. », as 2.4), refused with budgets (« Une affectation ne peut être utilisée que pour une entrée périodique sans budget. »); stopping at the target, only with an assignment that has one (« L'arrêt automatique nécessite une affectation avec un objectif. »). (2.5-5)
- Remove: as 2.3d: the overlay's « Supprimer » after « Supprimer « Loyer » ? Cette action est définitive. »; 404 for an unknown one; htmx removes the item, a plain request redirects to the list. The entries it made stay; its links to budgets go with it. (2.5-6)
- Search: `GET /periodic-entries?enabled=…&name=…&type=…`, in pyxis's order: Active, « Tout », « Oui », « Non », « Oui » by default (`enabled=all|yes|no`, as accounts and budgets); Nom containing, `%` and `_` literal; Type, « Tout », « Provision », « Dépense », as 2.4e: a « Balance » has no budget and an amount, a « Provision » budgets and no amount. (2.5-7)
- Messages and model: `actions/periodic_entries.go`, `FindPeriodicEntries{Name, Type, Enabled}` with each one's account, assignment and budgets; `GetPeriodicEntry{ID}`; `CreateOrUpdatePeriodicEntry{ID, AccountID, Name, Amount, ExecutionDate, BudgetIDs, AssignmentID, Enabled, DisableWhenTargetReached}`, `Amount` a `*numeric.Decimal`, `ExecutionDate` a `*date.Date`, the budgets written with `model.Sync` (the docs' way); `RemovePeriodicEntry{ID}`. `models.PeriodicEntry`: `IsForecast()`, `TotalAmount()`, `ExecutionDay()`; a given month's share, with the remainder's cents, waits for 3.3. The date stored at midnight UTC. Routes: `route.Resource("periodic-entries", …)`, its parameter `{periodic_entry}`. (2.5-8)
- On the way (2026-12-06), 2.5a: the factory's periodic entry, a negative amount since 1.4c, now a positive one, pyxis's rules wanting one without budget (pyxis's factory too). The views in `resources/views/periodic-entries`, as the route names; the icons `execution_day` and `budgets_count` named for the app's `icon`, pyxis writing their classes in place. `IsForecast` reads the budgets, so `FindPeriodicEntries` loads them with the account and the assignment.
- On the way (2026-12-06), 2.5b: `rule.Each` puts a budget's error under `budgets.1`, while pyxis showed « Le choix sélectionné est invalide. » under the field: `rules.ActiveBudgets` checks the list as a whole. The multiple select is named `budgets[]`, the only list form Laravel binds (2.4e); `field-select` takes a `Field`, the name its errors and old input go by (`budgets`). `field-choice` shows its field's error (the stop at the target). « Neither amount nor budget » with an assignment gets both messages, the periodic entry then being a provision (pyxis's `isForecast`). `rules.AboveZero` and `rules.Null` carry Symfony's `GreaterThan(0)` and `IsNull` messages. A new periodic entry is written with `model.Create`, a changed one with `model.Save` (which refuses a zero id), its budgets then with `model.Sync`. The multiple select keeps pyxis's look (its theme's classes, the arrow included).
- On the way (2026-12-06), 2.5d: the type filters keep pyxis's two conditions each (`DoesntHave("budgets")` and an amount, `Has("budgets")` and none), so a periodic entry with both, which only older data may hold, is of neither type, as in pyxis; the list's `IsForecast` still shows it as a provision. An unknown `enabled` reads as the default, as accounts and budgets; an unknown `type` filters nothing, as entries.
- Sub-steps: 2.5a the list (`FindPeriodicEntries`, the model's methods, `Index`, the item, the grid link); 2.5b create and change (`CreateOrUpdatePeriodicEntry` and its rules, `GetPeriodicEntry`, the form, its assignment field, the budgets' multiple select, Ajouter and Editer); 2.5c remove (`RemovePeriodicEntry`, `Destroy`, Supprimer); 2.5d search (the filters, the panel). One commit each, pushed once 2.5 is done.

**To settle**

—

### 3.1 Transférer un montant entre deux budgets

The user moves an amount, on one account, from a budget to another, from the spending to a budget or back: two entries flagged « Transfert », the source's negative and the target's positive, leave the account's total as it is and change its split between spending and provision. Reached from the balance header's button, on every page. Follows the entries (2.4), whose flags, list and rules it relies on.

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2) « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Whole app rewritten* (transfers), *Full CQS bus kept* (commands dispatched from a handler), *Amounts in integer cents*, *Amounts typed in euros, as decimals in commands*, *Entry flags in a JSON column*, *Resource routes, state changes as sub-resources*, *Every read through the bus, route models included*, *Pyxis's commands bound from the form, validated by the bus only*, *French where pyxis shows English*, *Interface built page by page* (the header's button).

**Decided**

- Scope: the transfer page, its command and the header's button, as pyxis. The two entries follow 2.4: out of the list by default, found by the flag search, neither changed nor removed. A transfer done, back to the home page (pyxis's `home`). (3.1-1)
- The spending side: Budget source and Budget cible offer « Dépense » first, then the active budgets by name: the side pyxis's command, its handler (the entry named « Dépense ») and two of its three tests mean, which pyxis's form never offers (§10). Not kept: budgets only, as pyxis's form. (3.1-2, the user)
- Rules, in the command's rules: account, an active account (« Le choix sélectionné est invalide. »); each budget, an active budget or « Dépense » (« Le choix sélectionné est invalide. »); the target other than the source, « Dépense » to « Dépense » included (pyxis compared two budgets only, its form offering no « Dépense »; the rule's intent, a transfer within one side making no sense: the user, 2026-12-07), under Budget cible: « Le budget cible doit être différent du budget source. » (pyxis's « doivent » corrected); amount, two decimals at most and strictly positive (`rules.Money`, `rules.PositiveAmount`: « Cette valeur doit être strictement positive. », pyxis's `Positive`). No check of the source's balance, as pyxis: balancing (3.2) brings a budget back to zero. (3.1-3, the user)
- Command: `actions/transfers.go`, `Transfer{AccountID, SourceBudgetID, TargetBudgetID, Amount}`, the budgets `*int64` (nil for « Dépense »), `Amount` a `numeric.Decimal`; pyxis's field names, `account`, `budget_source`, `budget_target`, `amount`. Its handler dispatches two `CreateOrUpdateEntry` through the bus (each in a savepoint, as pyxis): the source first, `Amount.Neg()` on the source budget, named after it or « Dépense », then the target. `CreateOrUpdateEntry` gets `Flags`, `json:"-"` so no form sets it, stored when creating (2.4-1). Not kept: the two entries written with `model.Create` (the entry's rules and pyxis's nested command skipped). (3.1-4)
- Routes and page: `route.Resource("transfers", …)` with `Create` and `Store`, `GET /transfers/create` and `POST /transfers` (pyxis: `/transfer`, GET and POST), in `handlers/transfers`; a failure goes back to the form with its errors and input. Page « Transfert » (pyxis's title says « Transfer »), the transfer icon, no back button (pyxis); Compte, the active accounts by name, the first one selected; Budget source; Budget cible; Montant, in euros, blank, `step="0.01"`, « € »; Valider. The header: pyxis's `transparent-25` button with the transfer icon between Dépense and Provision, to `transfers.create`. Wording from pyxis's YAML: « Compte », « Budget source », « Budget cible », « Montant », « Dépense ». (3.1-5)
- Sub-steps: none, one commit (`actions/transfers.go`, `actions/entries.go`, `actions/handlers.go`, `handlers/transfers`, `routes/web.go`, the view `transfers/create.html`, the header, three test files, the journal), pushed with it.
- On the way (2026-12-07): a rule skips a blank field, `rule.Func` included (the docs: only a rule with `Implicit()` checks one), so « Dépense » to « Dépense » is `rule.When(source is « Dépense », rule.Required)` on the target with the same-budget message, the docs' way of 2.5b's « Renseignez un montant… »; `rule.Func` compares two budgets. The handler reads each budget's name with `GetBudget`, through the bus. « Dépense » is a choice of its own in both selects (value blank), not a placeholder in the muted style.

**To settle**

—

### 3.2 Équilibrer un budget sur un compte

The user brings back to the spending what the past years left on a budget for one account, a surplus or an overrun: two entries flagged « Équilibrage », named after the budget, the spending's taking the carry-over and the budget's provision giving it up; the budget's carry-over on that account falls to zero, the account's total is kept. Reached from the budget's overlay. Follows the carry-over by account (2.2e) and the entries' flags (3.1).

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2) « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Whole app rewritten* (balancing), *Full CQS bus kept* (commands dispatched from a handler), *Entry flags in a JSON column*, *Resource routes, state changes as sub-resources*, *Every read through the bus, route models included*, *Pyxis's commands bound from the form, validated by the bus only*, *Interface built page by page*.

**Decided**

- Scope, as pyxis: « Équilibrer » in the budget's overlay, a page choosing the account, then two entries flagged « Équilibrage », named after the budget, on the account: the spending first (the carry-over, without budget), then the provision (its opposite, on the budget); back to the budgets list. A disabled budget may be balanced, pyxis's rule reading only read-only and the carry-over (deduced from the existing). (3.2-1)
- Compte: the active accounts carrying something for the budget, by id as pyxis (`GetBudgetCashFlowsByAccount`, 2.2e), the first one selected. The command's rule is that choice list (« Le choix sélectionné est invalide. »), so an account with nothing to balance is refused where pyxis's handler did nothing. (3.2-2)
- Refusals (pyxis's `BudgetVoter::BALANCE`): a read-only budget, or one without carry-over, answers 403 on the page and on the command, « Seul un budget hors lecture seule, avec un report des années passées, peut être équilibré. » (pyxis: Symfony's 403 page, no message); « Équilibrer » is then not in the overlay. An unknown budget answers 404. (3.2-3, the user)
- A disabled budget: `CreateOrUpdateEntry` wants an active budget only for the entries the user types, without flag; an operation checks its own budget. The rule came from pyxis's form, its command having none (2.4-6). Not kept: no balancing of a disabled budget, which would have to be enabled again to give its carry-over back. (3.2-4, the user)
- Command and routes: `ApplyBudgetAccountBalance{BudgetID, AccountID}` in `actions/budgets.go`, `BudgetID` from the route, `AccountID` from `account`. Its handler reads the budget and its carry-over by account (`GetBudget`) and dispatches two `CreateOrUpdateEntry` through the bus. `models.Budget.CanBalance()`: not read-only, a carry-over somewhere. A nested resource, the docs' way: `route.Prefix("/budgets/{budget}").Name("budgets.").Resource("balances", …)` with `Create` and `Store`, `GET /budgets/{budget}/balances/create` and `POST /budgets/{budget}/balances`, in `handlers/budgetbalances` (pyxis: `/budgets/{id}/balance`, GET and POST). (3.2-5)
- Page, as pyxis: « Budgets » with pyxis's account icon (kept, as the assignment form, 2.3), « Vacances - Équilibrer » as detail, the back button to the list; Compte; Valider. The overlay's « Équilibrer », pyxis's scale icon, after Désactiver or Activer. Wording from pyxis's YAML: « Budgets », « Équilibrer », « Compte ». (3.2-6)
- Sub-steps: none, one commit (`actions/budgets.go`, `actions/entries.go`, `actions/handlers.go`, `models/budget.go`, `handlers/budgetbalances`, `routes/web.go`, the budget's overlay and the page's view, the tests, the journal, the README), pushed with it.
- On the way (2026-12-07): the bus validates before the handler runs, so the account's rule first refuses a budget that cannot be balanced with the 403, as pyxis's voter answered before its form, then checks the choice list; the handler trusts it, without pyxis's « nothing to balance » return. The two entries' amounts are `numeric.New(cents, 2)` (§7 *Amounts typed in euros, as decimals in commands*, its cost). The overlay's « Équilibrer » is a plain link to the page, as Editer. The tests' `assertFlagged` (3.1's `assertTransferred`) checks the entries of any flag.

**To settle**

—

### 3.3 Les entrées périodiques s'appliquent chaque jour

Each day at 14:00 UTC, the application applies the active periodic entries whose day of the month it is: a « Balance » makes an entry of its amount feeding its assignment, a provision an entry per active budget of the month's share; all flagged « Entrée périodique », once a month at most. The first scheduled task. Follows the periodic entries (2.5) and the scheduler container (1.2c).

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2) « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Same scheduled tasks, same times*, *Missed scheduled runs not caught up*, *Scheduler in a second container of the same image*, *Full CQS bus kept* (expected failures logged as skipped), *Entry flags in a JSON column*, *Amounts in integer cents*.

**Decided**

- Scope: the console command and its daily schedule, the bus command applying one periodic entry, a budget's share for a given month (2.5-8). The skeleton's `inspire` example leaves, command and hourly task: the first real task replaces it, and it logged a line an hour in production. (3.3-1)
- Console command: `periodic-entries:apply` (pyxis's `bugr:periodic-entry:apply`, the legacy « bugr » prefix dropped), `--target-date=2025-10-05`, pyxis's option, the day applied. It reads the active periodic entries (pyxis's default) and dispatches one bus command each, each in its own transaction, so a failure stops none of the others; the expected skips printed as info, the failures as errors, then « The job has been executed successfully. » or « The job has been executed with N failure(s). » with exit status 1, which Laravel reports too. Console and log messages in English, as pyxis's, not being the interface. (3.3-2)
- Schedule, as pyxis's Symfony Scheduler: `commands/schedule.go`, `s.Command("periodic-entries:apply").DailyAt("14:00")` (cron `0 14 * * *`, in UTC), run by the scheduler container's `./app schedule:work` (1.2c), which starts the due tasks each minute; the scheduled task and a rerun by hand go through the same command (`s.Command`, a new process of the application). A missed run is rerun by hand with `--target-date` (§7 *Missed scheduled runs not caught up*). One scheduler, a daily task: no `WithoutOverlapping` nor `OnOneRunner`; the « already applied this month » guard keeps the entries from doubling anyway. Not kept: `s.Call` on a function, which would need a command of its own for the reruns; pyxis's attribute on the command (`AsPeriodicTask`), the schedule being in one place in Laravel. (3.3-2, the user: « si c'est bien intégré comme sf, alors on est bon »)
- Bus command: `ApplyPeriodicEntry{ID, Date}` in `actions/periodic_entries.go`. Expected skips, `cqs.Skip` (logged « Skipped » by the bus), pyxis's messages: disabled, not its day, already applied this month. Not kept: pyxis's name `AddSplitForBudgets`, the command applying a « Balance » too. (3.3-3)
- Applying, as pyxis: a « Balance », one entry of its amount, named after it, on its account, feeding its assignment; a provision, one entry per active budget of the month's share, named « Loyer - Vacances » cut to 255 characters, on the budget, without assignment, a share of 0 skipped. The month's share: the yearly amount divided by 12, the remainder's cents on the first months (12.05 € gives 1.01 € from January to May, then 1.00 €), so the twelve months add up to the yearly amount. The last execution date is the day applied; the entries are dated at the run, `--target-date` included (pyxis). (3.3-4)
- Target reached, as pyxis: with the option on and the assignment's balance at or above its target, before applying the periodic entry is disabled and nothing applied (no error, which would roll the disabling back); after applying it is disabled; an info line each time. (3.3-5)
- A day the month lacks: a periodic entry applies on the month's last day when its own does not exist (the 31st on 30 November, on 28 February); the « already applied this month » guard keeps it from doubling. Not kept: pyxis's comparison of the day's number, which never applies the 31st in April, June, September, November nor February, the 29th and 30th in February. (3.3-6, the user)
- A disabled account: `CreateOrUpdateEntry` wants an active account only for the entries the user types, as the budget (3.2-4): a periodic entry of a disabled account still applies, as pyxis, whose entry command has no active-account rule. Not kept: skipping the periodic entries of a disabled account. (3.3-7, the user)
- Sub-steps: none, one commit (`models/periodic_entry.go` and its test, `actions/periodic_entries.go`, `actions/entries.go`, `actions/handlers.go`, `commands/` with the new command, `commands.go`, `schedule.go` and `inspire.go` removed, the feature test, the journal, the README), pushed with it.
- On the way (2026-12-07): the bus gains `cqs.Skipped(err)`, telling an error marked with `cqs.Skip` from a failure, wrapped or not, so the console command counts only the failures; a 4xx error, though logged « Skipped » by the bus, counts as a failure there, the three expected skips being the only ones `ApplyPeriodicEntry` marks. A « Balance » whose entry its assignment refuses (a balance that would stay below zero) is a failure, nothing written for it, its last execution date left, as pyxis. The console's messages go to standard error, Laravel's own (`c.Infof`, `c.Errorf`, `c.Success`), with the bus's log lines; a bad `--target-date` stops the command before anything is read, exit status 1.

**To settle**

—

### 3.4 Les budgets de l'année passée sont historisés au 1er janvier

Each 1 January at 01:00 UTC, the application records each budget's past year: what was spent on it against its amount, and its relative progress; the home page shows that record for a past year (3.5). Follows the entries (2.4) and the scheduler (3.3); unblocks 3.5's past years.

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2) « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Whole app rewritten* (budgets and their history), *Same scheduled tasks, same times*, *Missed scheduled runs not caught up*, *Full CQS bus kept*, *Commands carry ids, explicit writes, no repositories*, *Dates stored in UTC*.

**Decided**

- Scope: the writing, the console command, its yearly schedule, the bus command and the two queries it reads. The reading (the years available, a past year's progress) goes with the home page (3.5). (3.4-1)
- What is historized, as pyxis (deduced from the existing): the year before the run (`date.Now`, UTC); every budget, active or not, read-only or not, with a spending in the year: an entry of that budget, negative, without flag (transfers, balancing and periodic entries left out), on any account, made from 1 January of the year included to 1 January of the next excluded; spent, the sum in positive; amount, the budget's at the run (pyxis keeps no history of amounts); relative progress, spent × 100 / amount, 0 for an amount of 0; dated 1 January of the year. No history for a budget without spending (pyxis's test); a budget already historized for the year is skipped, so a rerun adds only what is missing; one transaction for the whole year, a failure rolling it all back. Not kept: pyxis's bounds, `BETWEEN` 00:00:00 and 23:59:59, which leave out the last second's fractions, the dates being stored to the microsecond (1.4b). (3.4-2)
- Bus command: `GenerateHistoryBudgetsForYear{Year}` in `actions/history_budgets.go`; its handler asks the year's spending by budget and the year's histories, then creates the missing ones with `model.Create`. Not kept: pyxis's nested `CreateHistoryBudgetCommand`, a plain insert without rule nor other caller (a savepoint and log lines per budget); pyxis's check per budget, one query each. (3.4-3, the user)
- Queries, read again by 3.5: `FindBudgetProgresses{Year}` (pyxis's `FindBudgetVOQuery` with its year and `showCredits: false`), each budget with a spending in the year, its name, amount, state and spending, as `models.BudgetProgress`, whose `RelativeProgress()` is pyxis's `BudgetProgressTrait`; 3.5 adds the credits and the status. `FindHistoryBudgets{Year}`, a year's histories with their budget. Not kept: the name `FindBudgetVO`; `FindHistoryBudgetsQuery`'s `budgetId`, read only by the check per budget. (3.4-4)
- Console command and schedule: `budgets:historize` (pyxis's `bugr:create_annually_history_budget`, the « bugr » prefix dropped as in 3.3), without option as pyxis: the year before the run, so a missed 1 January is rerun by hand any day of the year. Messages in English on standard error, as 3.3: « Historizing the budgets of 2025. » (pyxis's log line, « Creating annually history budgets for year 2025 », reworded), then « The job has been executed successfully. »; a failure, its error and exit status 1. `s.Command("budgets:historize").YearlyOn(time.January, 1, "01:00")`, cron `0 1 1 1 *`, in UTC. Not kept: a `--year` option, the import (4.2) copying the histories. (3.4-5)
- Sub-steps: none, one commit (`actions/history_budgets.go`, `actions/handlers.go`, `models/budget.go` and its test, `commands/` with the new command, `commands.go` and `schedule.go`, the feature test, the journal, the README), pushed with it and the journal's pending commit.
- On the way (2026-12-07): `FindBudgetProgresses` joins the budgets to their entries, so only the budgets spent on in the year are listed (pyxis's inner join), by budget id; its spending is `-sum(e.amount)`, the entries being negative. `FindHistoryBudgets` reads the year as a range of dates, from 1 January to 1 January of the next year excluded, as the entries. The bus logs one « Started / Completed » for the command and each of its two queries, none per history.

**To settle**

—

### 3.5 L'accueil montre la dépense de chaque budget, année par année

On the « Statistiques » page, the user sees for each budget what was spent on it in the year against its amount (amount, spending, balance and a progress ring), and may pick a past year, read from the histories of 3.4. The balances' header is already on every page, the home page included (2.4b). The last operation; follows the entries (2.4) and the histories (3.4).

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2) « Mais en conservant la logique CQS du projet lui même. » (R3)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Whole app rewritten* (home and statistics), *Searches in the query string*, *htmx fragments, the docs' way*, *Interface built page by page*, *Every read through the bus, route models included*, *Amounts in integer cents*.

**Decided**

- Scope: the budgets' progress on the home page, its year select, the two queries and the value they return. The title first said « les soldes et la progression des budgets »: the balances' header came with 2.4b. (3.5-1, the user)
- What is shown, as pyxis (deduced from the existing): the current year by default (`date.Now`, UTC); the select offers the current year, then the years with histories, most recent first. The current year: each budget spent on this year (`FindBudgetProgresses`, 3.4), disabled and read-only ones included, its amount of today, its progress computed. A past year: its histories, the budget's name, the amount and the spending recorded, the progress recorded, not computed again. Per budget: its name; « Montant » and « Dépenses » without color; « Balance », amount minus spending, signed, in the success color or the secondary one when over; a ring filled up to 100, in the primary color or the secondary one when over, labelled with the progress rounded to the unit, half away from zero as PHP's `number_format` (56.5 gives 57, where Go's formatting rounds half to even). Nothing to show: « Aucune donnée ». By budget id, the order pyxis's queries give without sorting (as 2.2e's split). Not kept: by name, as the other lists. (3.5-2)
- Over: the spending above the amount. Not kept: pyxis's progress above 100 %, under which a budget of 0 with spending, its progress 0 by the division's guard, shows 0 % and a negative balance in the success color; here it is over, its ring full in the secondary color, labelled « – » rather than a percentage. Same as pyxis for a positive amount; the histories keep their recorded progress, 0 for an amount of 0. (3.5-2, the user)
- Statuses: of pyxis's `BudgetStatusEnum`, only « is-over » is read (the balance's and the ring's color): `Over()` only (§7 *Legacy tools and dead code not rewritten*). (3.5-3)
- Queries and value: `GetBudgetBalanceProgresses{Year}` (pyxis's name) returns `[]models.BudgetBalanceProgress{Name, Amount, Spent, RelativeProgress}`, with `Balance()` and `Over()`: for the current year it asks `FindBudgetProgresses`, otherwise `FindHistoryBudgets`. `GetHistoryAvailableYears` (pyxis's name), the histories' distinct years, most recent first. Not kept: `BudgetProgress` for a past year, its progress computed again from the record. (3.5-4)
- Page: `GET /?year=2024` (§7 *Searches in the query string*), `home.Show` reading `year` with `r.QueryInto`, a year the select does not offer falling back to the current year, as the searches' wrong values. pyxis's acrylic card holds the select, without label, in a GET form: `hx-get` on `/`, `hx-trigger="change"`, `hx-target` the list `#budget-balance-progresses`, `hx-push-url`; htmx gets that fragment, with `Vary: HX-Request`. Not kept: pyxis's live component, which leaves the URL as it is, so a reload loses the year. The ring is pyxis's markup (`role="progressbar"`, a `conic-gradient`), `var(--color-black)` for pyxis's `theme(color.black)`; its color written in each branch of the view, `html/template` filtering the CSS values it does not know. Wording from pyxis's YAML: « Statistiques », « Montant », « Dépenses », « Balance », « Aucune donnée ». (3.5-5)
- Sub-steps: none, one commit (`actions/history_budgets.go`, `actions/handlers.go`, `models/budget.go` and its test, `handlers/home`, the views `home.html` and `components/field-select.html`, the feature tests, the journal, the README), pushed with it.
- On the way (2026-12-07): `Fill()` gives the ring's share, all of it once over; « – » stands for any amount of 0, a record of 0 without spending included. The current year is taken out of the histories' years before it is put first, so a history dated this year does not offer it twice (pyxis's `array_combine` did the same). The `search` struct of `home.Show` carries the years offered (`json:"-"`, so the query string cannot add one) for its `rule.In`; a year as text is dropped by `r.QueryInto` too. The options' values are strings, as the other selects; `components.field-select` leaves its label out when given none (pyxis's `label: false`). `GetHistoryAvailableYears` reads `distinct year(date)`. The view writes the balance's forced « + » as `&#43;` (§6 2.2e).

**To settle**

—

### 4.1 Des données de démo se chargent en local

One command fills the dev database with pyxis's demo data (accounts, budgets and their histories, entries, assignments, periodic entries) and its scenarios for checks by hand (balancing, a periodic entry failing, another reaching its target): a known database, reloaded at will. Follows the whole model (2.5, 3); the import (4.2) comes next.

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2)
- « le plus possible. La totalité serait le best » (Q2)
- Decisions it applies: §7 *Whole app rewritten*, *Everything in Docker*, *Amounts in integer cents*, *Entry flags in a JSON column*, *Dates stored in UTC*; §8 (« Alice fixtures become seeders (4.1) »).

**Decided**

- Scope: the seeders, a command reloading them, the first run (`make init`); the CI loads none, the tests keep their factories, a test checks the seeders. The seeders being compiled in the binary, `./app db:seed --force` would also fill a demo instance; the image does not run it (§10). (4.1-1)
- Content: pyxis's two files as they are, `fixtures/dev` (« Budget Over », « Periodic dépence »… data, not the interface, those of pyxis's captures) and `Scenario.yaml`. Not kept: the dev database built by hand along the steps, never versioned. (4.1-2)
- Fixed values and anchored dates: pyxis's random values (`numberBetween`, `name()`) fixed, so each load gives the same database, the checks' baseline (§8). Dates relative to the application's clock, but anchored on the year where pyxis means last year (`'-1 year -6 month'` to `'-1 year'` falls last year or the year before depending on the day): 15 June of last year, with last year's histories dated 1 January of last year; the periodic entries due on the day of the load, as pyxis, so `periodic-entries:apply` applies them at once. Not kept: the factories' randomness. (4.1-3)
- Writing: rows written directly (`model.Create`, `model.Attach`), as Alice, outside the bus, whose rules would refuse the scenario's negative assignment and which has no command for a history nor a hidden entry. Two seeders, a file each (the docs): `demo`, pyxis's dev set; `scenarios`, `Scenario.yaml`, calling `demo` with `laravel.CallSeeder` and reading Livret A and LDDS by name. The skeleton's empty `database` seeder leaves. Not kept: a seeder per pyxis file, each reading the others' rows by name. (4.1-4)
- Commands: `make seed` (pyxis's `make fixture`, Laravel's word), `migrate:fresh --seed`: the dev database rebuilt and both seeders loaded; `make init` calls it, as pyxis, a first run starting empty. Not kept: `make init` without data, safer when rerun but away from pyxis. (4.1-5)
- The checks' baseline: §8 *Closing a step* reloads the dev database with `make seed` after a real check, instead of removing the rows added by hand; its baseline is the demo data. (4.1-6)
- Sub-steps: none, one commit (`database/seeders/` with `seeders.go`, `demo.go` and `scenarios.go`, the `Makefile`, the feature test, the journal, the README, `CLAUDE.md`), pushed with it.
- On the way (2026-12-07): the fixed values: « Budget disabled » 450.00 €, « Budget empty » 750.00 €, « Periodic dépence » 1 253.56 € (the amount of pyxis's capture), the seven spending entries and seven provisions of -150.00 € to 150.00 € written out, named « Entry current year N » and « Entry current year forecast N », « Entry budget full forecast » for pyxis's `name()`. The initial entries an hour before the load, this year's between 50 and 20 minutes before; the scenarios a year, two days and a day before, the same second on 1 January of last year at 14:00, as pyxis. pyxis's `' @account_a'` (a space before the reference) read as Livret A. The rows' ids follow the seeders' order, not Alice's. `make init` runs `make seed` where it ran `migrate`.

**To settle**

—

### 4.2 Les données d'une base pyxis sont reprises

A pyxis database's data (accounts, budgets and their histories, assignments, entries, periodic entries) copied as it is into pyxis.go's, locally, to see the rewrite on real data: no production switch (§7 *No production switch for now*). Follows the whole model (2.5) and the demo data (4.1), whose `make seed` brings the demo back.

**Spec**

- « L'objectif est de recrer le projet pyxis vers laravel go. » (R1) « si on peut suivre au mieux la doc ça serait top. » (R2)
- « faudra prevoir une commande oneshote de migration (cli ou OTO) » (Q7)
- « on en est pas a un remplacement non plus de la prod . Laravel go est en beta donc calmos. » (the user, 2026-12-07)
- Decisions it applies: §7 *One-shot import of pyxis data*, *No production switch for now*, *MySQL as the single engine*, *Laravel keys, pyxis's columns* (ids copied), *Dates stored in UTC*, *Entry flags in a JSON column*, *Amounts in integer cents*, *Legacy tools and dead code not rewritten* (Messenger); §6 1.4 (the mapping).

**Decided**

- Form: a console command, `pyxis:import`, run by hand (named as `periodic-entries:apply` and `budgets:historize`). Not kept: a data migration run at the image's start, hidden, idle in dev and tests, its failure blocking the start; a SQL script across two databases of one server, outside the docs. (4.2-1)
- Source: pyxis at `master` only, checked by its last migration (`DoctrineMigrations\Version20261018090000` in `doctrine_migration_versions`), refused otherwise (« bring pyxis up to date first »): pyxis's own migrations convert the amounts to cents, with their rounding. The dump of 2026-10-18 (`~/Work/Dev`) stops at the 21st of the 26 migrations (amounts in euros, no assignment target, no entry or periodic entry linked to an assignment, no periodic entry state): refused as it is. Not kept: reading the older schema too, a second path redoing the cents conversion and guessing the missing columns. (4.2-2)
- Access: a named connection `pyxis`, its URL from `PYXIS_DATABASE_URL` (`configure`, docs *Defining more connections*), set in the dev compose file to the `pyxis_source` database of the dev MySQL. Not kept: the URL as an argument, its password in the shell's history. (4.2-3)
- Copy: the seven tables in the foreign keys' order (accounts, budgets, assignments, entries, histories, periodic entries, their budget links), ids, dates, amounts and flags unchanged, the auto-increments following; one transaction, all or nothing; written directly, as the seeders, outside the bus: rows copied as they are, even those the rules would refuse; each table read whole (a few hundred rows). `messenger_messages` and `doctrine_migration_versions` not copied. (4.2-4)
- Guards: no « target empty » check, a row already there failing on its primary key and the transaction rolling back; the source's schema checked; the rows copied printed by table. (4.2-5)
- Local only: `make import DUMP=<file>` loads a pyxis dump into `pyxis_source`, rebuilds the dev database and imports; `make seed` brings the demo back. No switch procedure, nothing in §9. (4.2-6)
- The user's data: a dump never committed, the tests on rows written by hand, the journal (public repository) keeping counts and equalities only, no name nor amount. (4.2-7)
- Sub-steps: none, one commit (`bootstrap/app.go`, the command and `commands.go`, `compose.yaml`, the `Makefile`, the feature test and its `testdata/pyxis.sql`, the README, the journal), pushed with it.
- On the way (2026-12-07): each table read with the connection's `QueryContext` into the driver's values (integers, `time.Time`, `float64`, bytes for the text and JSON, `nil`), written back as they are with `db.Table(...).Insert` by 1 000 rows: the query builder scans only into structs, and the models' non-pointer `updated_at` would refuse pyxis's nullable one. `make import` rebuilds the dev database before the import, which a refused source then leaves empty: `make seed` brings the demo back. The source databases of the tests built by the test (`db.Open` on the test server, `testdata/pyxis.sql`), the `pyxis` connection pointed at them by wrapping `Configure` (`laraveltest.OptionFunc`), dropped at the end.

**To settle**

—

### 5.1 Une image est publiée à chaque tag

A version of the app is released by pushing a `v*` tag: its production image is checked, then published on GitHub's registry, where the server pulls it; pushes no longer build it. Follows the CI (1.3), whose checks it runs first; deploying stays outside the repository (§7 *Self-sufficient image, run outside the repository*).

**Spec**

- « Tant sur la partie CI, la partie build & déploiement, la partie archi. » (R4)
- « dans l'idée b) pour le flow complet » (Q5: an image published on each tag)
- Decisions it applies: §7 *Docker image published on each tag*, *CI on GitHub runners*, *`main`, the trunk*.

**Decided**

- Pushes: lint and tests only, on every branch as before (§6 1.3); `make ci` stays whole locally (lint, tests, image, smoke test), so a broken Dockerfile is caught before the commit rather than at the tag. Not kept: `make ci` without the image. (5.1-1)
- Release: `.github/workflows/release.yaml` on `v*` tags, pyxis's trigger: the CI called on the tagged commit (`workflow_call`), then the image built once, started by `make smoke`, pushed only when green. Not kept: pyxis's `cd.yaml`, which publishes without tests nor smoke test. (5.1-2)
- Image: `ghcr.io/jagfx/pyxis-go`, tagged with the git tag (`v1.2.0`) and `latest`, as pyxis; `linux/amd64`; `VERSION`, `REVISION` and `CREATED` as `make image`; the Dockerfile's labels get `org.opencontainers.image.source`, which links the package to the repository. (5.1-3)
- Cache: none that would hit, a tag reading only its own GitHub cache and `main`'s, and `main` no longer building the image: each tag builds cold (3 min 37 s on the first CI run), tags being rare. Not kept: a registry cache (a `buildcache` tag in the package). (5.1-4)
- Visibility: the package public, as pyxis's `pyxis-php` (pulled anonymously, deduced from the existing); GHCR may create it private: checked after the first tag (§9). (5.1-5)
- Real check: a first tag pushed, which publishes an image: its version asked to the user then. (5.1-6)
- Sub-steps: the image out of the push CI (§6 1.3, README, CLAUDE.md); then the release (`release.yaml`, the Dockerfile's label, README). One commit each.
- On the way (2026-12-06): the image built once with `load`, then pushed by `docker push --all-tags` after `make smoke`, rather than a second `build-push-action`; the registry login only after the smoke test. `make smoke` reads the image's name from the job's `IMAGE` (the Makefile's `IMAGE ?=`). `docker/compose.prod.yaml` already takes a published version through `PYXIS_IMAGE`.

**To settle**

—

## 7. Decisions

### No authentication (2026-12-06)

Single-user app without login, as pyxis (`security: false` on every firewall). Access checks stay business rules (a flagged entry cannot be managed). (deduced from the existing)
Not kept: Laravel for Go's `User` model and auth middleware; pyxis has no user.

### French-only interface (2026-12-06)

French only, with the wording of pyxis's translation files. How the labels are held is settled with the interface. (deduced from the existing)

### Amounts in integer cents (2026-12-06)

Amounts stored and computed as integer cents, as pyxis since `0f02dbe`. (deduced from the existing)

### Same scheduled tasks, same times (2026-12-06)

Periodic entries applied daily at 14:00 (with a target-date option), last year's budgets historized on 1 January at 01:00, both UTC: pyxis sets no PHP timezone (UTC) and Laravel for Go schedules in UTC. (deduced from the existing)

### Legacy tools and dead code not rewritten (2026-12-06)

Not rewritten: the dev-only `bugr:old-data:import` and `OldBudgetSummaryCommand` (tied to the former « bugr » database), `CsvExtract` (unused), the Messenger `async` and `failed` transports (no app message is asynchronous, no mail nor notification is sent). (deduced from the existing)
Then (2026-12-06, step 2.1): `FindAccountsQuery`'s `budgetId` and `positiveOrNegativeBalance` filters, used only by a repository test, and that test. (deduced from the existing)
Then (2026-12-06, step 2.2): `FindBudgetsQuery`'s `year`, `showCredits`, `excludeCurrentYear` and `budgetId`, which its repository never reads. (deduced from the existing)
Then (2026-12-07, step 3.4): `FindBudgetVOQuery`'s `name` and `budgetId`, which no caller sets. (deduced from the existing)
Then (2026-12-07, step 3.5): four of `BudgetStatusEnum`'s five statuses (only « is-over » is read) and the `currency.progress` macro, never read; `GetBudgetBalanceProgressesQuery`'s `showCredits` with the credits' side of `FindBudgetVOQuery`, which the home page's form never sets. (deduced from the existing)

### Whole app rewritten (2026-12-06)

Every feature of pyxis `master`: accounts, budgets and their history, entries, periodic entries, assignments, transfers, balancing, home and statistics. (Q1, the user)

### Full CQS bus kept (2026-12-06)

« Le plus possible, la totalité serait le best »: every command and query goes through a bus with pyxis's common treatments: validation (default, then business rules reading the database), a transaction around commands, logs with correlation id and duration, expected failures logged as skipped, commands dispatched from a handler. (Q2, the user)
Not kept: plain handler calls without a bus, closer to the Laravel for Go docs.
Cost: the bus is written in the app; Laravel for Go has none.

### Interface: server-rendered pages with htmx (2026-12-06)

First left to the outline, the user leaning to htmx (Q3); then (2026-12-06) server-rendered Go templates with htmx: a fragment (`.Fragment`) when the request comes from htmx (`HX-Request`), `hx-swap-oob` where pyxis updates several zones at once, htmx set to swap 422 responses. Stimulus kept for visual behaviors (menu, overlay, long press); Tailwind 4 and Flowbite built by Vite; pyxis's Twig components become template blocks (`dict`). (Q3, E5, the user)
Not kept: Turbo and Stimulus as is (outside the docs, Turbo streams built by hand); Inertia and React (the docs' default, the whole interface rewritten in React).
Cost: Inertia and React are removed from the skeleton by hand, which the docs do not cover.

### One database engine (2026-12-06)

First PostgreSQL as the target with MySQL as a plus (Q4); then (2026-12-06) no hybrid: the app runs on a single engine, PostgreSQL or MySQL, and the CI checks only that one (E4, the user). The engine: §7 *MySQL as the single engine*.
Not kept: PostgreSQL with the integration tests replayed on MySQL.

### Docker image published on each tag (2026-12-06)

Full flow as pyxis: the CI, then a production image published on each tag. (Q5, the user)

### Self-sufficient image, run outside the repository (2026-12-06)

As pyxis today: the image is self-sufficient, it is started and runs the app, the same way as locally. Deploying is running the published image, outside the repository: no deployment step in the plan. (Q12, the user)

### New GitHub repository, later (2026-12-06)

First no repository, a new GitHub repository later (Q6, the user); then (2026-12-06, 1.3c) [JAGFx/pyxis.go](https://github.com/JAGFx/pyxis.go), public, created by the user.

### One-shot import of pyxis data (2026-12-06)

The data of an existing pyxis database is migrated once, by a console command or a one-time operation (« OTO »); the form is settled in its step. (Q7, the user)
Then (2026-12-07): a console command, `pyxis:import`, run locally (§7 *No production switch for now*, §6 4.2).

### Everything in Docker (2026-12-06)

Go, the `laravel` CLI and the database run in containers, as pyxis; nothing is installed on the machine. (Q8, the user)
Not kept: Go and the CLI installed locally, the path of the docs.
Cost: the docs' `laravel …` commands run through a container.

### Pyxis tests rewritten in Go (2026-12-06)

Pyxis's unit and integration tests are rewritten in Go as the non-regression of each step. (Q9, the user)

### Missed scheduled runs not caught up (2026-12-06)

A run missed while the server is down is not caught up, unlike pyxis; it is rerun by hand with its command. For periodic entries a catch-up on another day was refused anyway (the day of the month must match). (Q10, answer « q) » read as a)
Not kept: a catch-up mechanism on top of the Laravel for Go scheduler.

### Reference frozen at master 74014e3 (2026-12-06)

Pyxis `master` at `74014e3` (2026-10-25) is the reference for the whole R&D, whatever pyxis becomes meanwhile. (Q11, the user)

### Laravel layout with a CQS domain layer (2026-12-06)

Laravel for Go's layout (`models/`, `handlers/<resource>/`, `routes/`, `database/`, `commands/`, `resources/`), `cqs/` for the bus. Every entity lives in `models/`: Go forbids import cycles, and pyxis's entities reference each other both ways. HTTP handlers stay thin: bind the form, dispatch, render. (E1, the user)
First the commands, queries and their handlers in `domain/<domain>/` and `domain/shared/`; then (2026-12-06) the skeleton's conventions, found in its `writing-laravel-go-apps` skill: commands, queries and their handlers in `actions/` (one package, one file per domain: `actions/entries.go`…), value objects and enums in `support/`, reused validation rules in `rules/`. (Q16, the user)
Not kept: everything per domain, models included, as pyxis: import cycles between models, far from the docs. `domain/<domain>/` packages: per-domain folders, but cross-domain imports to manage and a layout the docs do not use.

### Typed bus on Laravel for Go primitives (2026-12-06)

`cqs.Dispatch(ctx, command)` and `cqs.Ask(ctx, query)`, the result type checked at compile time; one handler per message, listed per domain and assembled at start (as `jobs.All`). Middlewares, in pyxis's order: validation (`validation.Validate(ctx, &msg)`, business rules as custom rules reading the database), a transaction around commands (`db.Transaction`; a command dispatched from a handler runs in a savepoint), logging (slog: started, completed with duration, failed, skipped for expected failures). Correlation is Laravel for Go's `request_id`. 404 from `db.NotFoundError`, 403 as an error carrying its status, business violations back to the form with `web.InvalidErrors`. (E2, no objection from the user)
Not kept: synchronous jobs (`queue.DispatchSync`): no return value, queue semantics.

### Commands carry ids, explicit writes, no repositories (2026-12-06)

Commands carry ids, checked with `model.Exists`; the handler loads the models. Writes are explicit model calls in the bus transaction, the ObjectMapper becomes mapping functions. Queries read with `model.Query` or `db.Table` in their handler, with Laravel for Go's pagination. Pyxis's voters become business methods answering 403. A fresh migration set lays pyxis's final schema with Laravel table names; the import (4.2) maps them. (E3, no objection from the user)
Not kept: entities in commands (forms bind scalars), a repository layer (absent from the docs), Laravel policies (tied to a user).

### French written in place (2026-12-06)

French text written in the templates; French validation messages through a shared package of the rules in use. (E6, the user)
Not kept: an in-app translation helper reading pyxis's YAML files: more code for a single language.

### Scheduler in a second container of the same image (2026-12-06)

As pyxis in production: the same image is started a second time with the scheduler command. With Laravel for Go: `./app schedule:work`, long-running; the docs show it for local use only, checked in 1.2. (E8, the user)
Not kept: a cron (supercronic) beside the server in one container; Laravel for Go « ticks » (page not read).

### CI on GitHub runners (2026-12-06)

Lint (`gofmt`, `go vet`, `golangci-lint`, stylelint), tests (`go test -race`, the database as a service), production image build; on GitHub's runners with the Go and npm caches. Release on `v*` tags reusing the CI (`workflow_call`), pushing to ghcr. Until the repository exists: `make ci` in the dev container, and `act` for the workflows. (E9, no objection from the user)
Then (2026-12-06, step 1.3): no stylelint, the skeleton's `npm run check` (`vp check`) and `npm run types:check` instead; golangci-lint includes `gofmt` and `go vet`; the production image is also started against MySQL (smoke test). (the user)
Not kept: a CI image built first and every job run inside it, as pyxis: slower, only for exact parity with dev.
Then (2026-12-06, 5.1): the production image leaves the push CI, built on `v*` tags only by the release, which runs the CI first and publishes the image once started; pyxis builds its production image on tags only. (the user: « on va pas s'amuser à build une nouvelle image à chaque push sur main »)

### The bus, an in-app Laravel package (2026-12-06)

`cqs/` implements `laravel.Package`: `cqs.New(handlers...)` registers the bus as the package's service (`app.Services`), listed in `Options.Packages`; `cqs.Dispatch` and `cqs.Ask` find it from any `ctx` (request, command, scheduled task) with `laravel.ServicesOf`, the documented way for a package's services. `cqs` imports only the framework, `actions` imports `cqs`, `bootstrap` assembles them: no import cycle. (step 1.5, the user)
Not kept: a package-level registry (global state, raced by parallel tests); a field of `services.Services` (an import cycle as soon as an action reads a service).

### Laravel for Go pinned, generated agent files kept (2026-12-06)

`go.laravel.com` pinned in `go.mod`, upgraded on purpose with the generated `upgrading-laravel-go` skill. `AGENTS.md`, `CLAUDE.md` and `.agents/skills/` kept as generated. (E11, no objection from the user)

### MySQL as the single engine (2026-12-06)

MySQL: pyxis's production database server and backup tooling stay, the import stays MySQL to MySQL. Laravel for Go runs MySQL migrations outside a transaction: one table change per migration, and the backup before migrating (entrypoint) is kept. The PostgreSQL driver leaves the skeleton. (Q13, the user)
Not kept: PostgreSQL, the docs' default: a new server in production and an import across engines.

### MySQL 8.2, as production (2026-12-06)

Production runs MySQL 8.2; dev and CI run the same image (`mysql:8.2`), with `mysql://` URLs. (Q14, the user)

### Local git repository, one commit per step (2026-12-06)

A local git repository from step 1.1, no remote until the GitHub repository exists; one commit per sub-step, the untouched skeleton first as the baseline. (Q15, the user) Then (2026-12-06, 1.3c) pushed to GitHub, each commit on `main` (§7 *`main`, the trunk*).

### Behind Traefik, plain HTTP (2026-12-06)

In production the app sits behind the existing Traefik, which serves HTTPS: the image serves plain HTTP on port 8000 and trusts the proxies listed in `TRUSTED_PROXIES`, as pyxis does. (Q17, the user)
Not kept: a TLS server in the image, as FrankenPHP could: outside the docs, which expect a load balancer for TLS.

### Entry flags in a JSON column (2026-12-06)

An entry's flags stay a JSON array, as pyxis: `db.JSON[[]EntryFlag]`, queried with the query builder's `WhereJSONContains` and `WhereJSONLength` (pyxis's `JSON_SEARCH` and `JSON_LENGTH`); the import copies the column. (1.4-4, the user)
Not kept: a link table (one more table and joins for four fixed values); MySQL's `SET` (no query builder helper); one boolean column per flag (a conversion at import).

### Dates stored in UTC (2026-12-06)

Dates and times stored in UTC, as Laravel for Go writes them and as pyxis already stores them (PHP without `date.timezone`, so UTC): the import copies them unchanged, the years cut in UTC as today. (1.4-3, the user)
Not kept: local time (Europe/Paris) in the database: against the docs, and a conversion at import.

### Laravel keys, pyxis's columns (2026-12-06)

The keys as the docs make them, `table.ID()` and `ForeignID` (unsigned BIGINT), and `Timestamps()` (both nullable); otherwise pyxis's columns, types, defaults and foreign key actions (§6 1.4). The import copies the ids unchanged. (1.4-1, 1.4-2, the user)
Not kept: pyxis's INT keys and its non-null `created_at`: away from the docs, for no gain.

### Interface built page by page (2026-12-06)

The layout and its components come in 1.6; each other component (lists, cards, form fields, search, pagination…) and each link of the navigation grid comes with the first domain page using it: tested by that page, never a dead link. (1.6-1, 1.6-4, the user)
Not kept: every pyxis component and the six links at once: a catalogue without a page to check it, five links answering 404 until their step.

### French where pyxis shows English (2026-12-06)

The interface being French only, the rewrite says `<html lang="fr">` and shows its error pages in French, in pyxis's look, where pyxis says `lang="en"` and shows Symfony's English error page. The format of dates is settled in 2.4: §7 *Dates shown in French, at Paris time*. (1.6-7, the user)

### Resource routes, state changes as sub-resources (2026-12-06)

Each domain's pages are Laravel resource routes (`route.Resource`: `Index`, `Create`, `Store`, `Edit`, `Update`, named `<resource>.<action>`), so pyxis's URLs change (`/accounts/{id}/update` becomes `PUT /accounts/{account}`); nothing else calls them. A change of state is a sub-resource with its own handler package, as the generated skill's `publishedposts`: `handlers/disabledaccounts`, `Store` disabling and `Destroy` enabling, each with its own command checking its own rule of pyxis's voter. Budgets and periodic entries follow. (2.1-2, 2.1-3, the user)
Not kept: pyxis's toggle command on `POST …/toggle`: a custom verb the skill rules out, and a double submit toggles twice.

### Every read through the bus, route models included (2026-12-06)

A page reading one model from its route asks the bus (`GetAccount{ID}`, 404 when missing), as every other read, after « la totalité serait le best » (Q2). (2.1-4, the user)
Not kept: `model.FromRoute` in the handler, the docs' way and the equivalent of pyxis's param converter, which read outside its bus.

### Pyxis's commands bound from the form, validated by the bus only (2026-12-06)

pyxis's `CreateOrUpdate*` commands stay, one per domain (ID 0 creates). The HTTP handler binds the body into the command with `r.Bind`, which does not validate, and the bus validates it once; an id comes only from the route (`json:"-"`). A failure is the docs' one: back to the form with its errors and input (pyxis re-rendered the form with a 422). Validation messages in French, pyxis's wording, through `rules/`. Settles §6 1.5 *To settle*. (2.1-5, the user)
Not kept: `r.Validate` on the command (validated twice, in the handler and by the bus); a form struct copied into the command (one more type per form); a create and an update command per domain (pyxis's commands no longer one to one).

### Searches in the query string (2026-12-06)

A list's search is a GET on its `Index` with the filters in the query string, read with `r.QueryInto` (the docs' way for a listing page); the form is in the page (a menu block), htmx swaps the list and pushes the URL, so a reload keeps the search. (2.1-6, the user)
Not kept: pyxis's shared `/search-form?target=…` loaded on opening and its `POST /<resource>/search`.

### htmx fragments, the docs' way (2026-12-06)

A handler answering htmx renders a named block of its view with `.Fragment("<block>")` when the request has `HX-Request`; the block's root element carries the id htmx targets, swapped with `hx-swap="outerHTML"`. Written in each handler; a helper only if the pattern repeats. (2.1-7, the user)
Not kept: a helper from the first fragment; `hx-select` on full pages (the whole page rendered for one block).
Then (2026-12-06, step 2.1d), for a page whose URL htmx pushes: `htmx.config.historyRestoreAsHxRequest = false`, so a page missing from htmx's history cache is reloaded whole rather than as a fragment (htmx's own advice when answering `HX-Request` with partials), and `Vary: HX-Request` on the response, so a browser's cache does not serve the fragment for the page or the reverse.

### Amounts typed in euros, as decimals in commands (2026-12-06)

A command bound from a form carries the amount the user typed, in euros, as a `numeric.Decimal`, the docs' type for money input; its handler stores cents (§7 *Amounts in integer cents*). More than two decimals are refused (pyxis's money field rounded them, and its browser field already stops them); amounts are shown by a `currency` view function in pyxis's format. (2.2-4, the user)
Not kept: a `Cents` type decoding euros into cents (commands in cents as pyxis, but a type of our own the docs do not have); pyxis's rounding (0.004 € would pass the positive rule and store 0).
Cost: a handler dispatching a command from cents passes `numeric.New(cents, 2)`; a text that is not a number, which only a forged request can send to a number field, gets `r.Bind`'s English message (§10).

### Dates shown in French, at Paris time (2026-12-06)

Every date the interface shows is in Europe/Paris, whatever the server's zone, in pyxis's format (Twig's `format_datetime`, medium date and short time) written in French, the month in letters: « 9 sept. 2025, 20:39 ». UTC is for storage only (§7 *Dates stored in UTC*). A view function of ours, Go's layouts knowing English month names only. (2.4-2, the user)
Not kept: the docs' `date` function with a numeric layout (« 09/09/2025 20:39 »); pyxis's output, in English and in UTC (§10).
Cost: an entry made on 1 January before 1:00 shows 1 January but counts in the past year, the years being cut in UTC.

### `main`, the trunk (2026-12-06)

The local branch `rewrite/laravel-go` renamed `main`, the repository's default branch; each sub-step's commit lands on `main` and is pushed, the CI checking every push; the tags of 5.1 are taken on `main`. (the user) Then (2026-12-06): a commit per sub-step still, pushed once the whole step is done rather than after each commit (the user: « Evite de pousser toutes les 3 secondes »).
Not kept: `main` plus a work branch merged by pull request at chosen steps (ceremony for one developer, the CI already runs on every branch push, §6 1.3); `rewrite/laravel-go` alone as the default branch.

### Repository in SHA-256 (2026-12-06)

The GitHub repository was created in SHA-256 and refused the local SHA-1 history (« the receiving end does not support this repository's hash algorithm »): the local repository is converted rather than the GitHub one recreated. (the user)
Not kept: recreating the GitHub repository in SHA-1, git's default, the format every tool is proven on (`act` reads the repository with go-git; `actions/checkout`, Dependabot).
Cost: every commit hash changed (none was cited); each git tool is checked on SHA-256 as it comes (the dev container's git 2.39 reads it); the SHA-1 history kept in `../pyxis.go-sha1-backup.git`.

### No production switch for now (2026-12-07)

pyxis stays the production app: Laravel for Go is in beta, the rewrite an R&D. The import of pyxis data (4.2) is a local tool, to see the rewrite on real data, with no switch procedure; the production image and its release (1.2, 5.1) stay ready for a later switch. (the user)
Not kept: preparing the switch now (a procedure, its checklist in §9).

## 8. Tests

Non-regression: pyxis's tests rewritten in Go, step by step (§7 *Pyxis tests rewritten in Go*). Unit tests (entities, rules, value objects) next to the code, without database. Integration tests (handlers, queries, pages) with Laravel for Go's test client: `tests.New(t)`, a database copy per package, a transaction rolled back after each test. Foundry factories become `database/factories`, Alice fixtures become seeders (4.1).

*Closing a step*, the protocol followed since 2.4 (the scripts stay local and unversioned):

1. The step's tests, then `make lint` and `make test`.
2. Mutation checks: each key rule of the step broken by hand in turn (a condition dropped, a bound shifted, a guard skipped), the targeted tests run, the file restored; every mutation caught, listed in the step's bullet.
3. Real checks on the dev server (`make up`, http://localhost:8000), described in the step's bullet:
   - pages: Playwright in the `mcr.microsoft.com/playwright:v1.65.2-noble` image on the host's network (`npm i --no-save playwright@1.65.2`), Chromium at 412×915, pyxis's mobile width; no console error and no failed request but the dev server's reload stream (`/_laravel/reload`, cut at each page change); a long press opens an item's overlay, and with several overlays hidden in the page, a locator is scoped to its item;
   - commands: `bin/laravel <command>`, the real exit status read without a pipe;
   - the dev database read with `docker compose exec -T db sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -uroot --default-character-set=utf8mb4 pyxis -e "…"'`, then reloaded with `make seed`: its baseline is the demo data (2026-12-07, 4.1), 29 entries, 9 budgets, 2 accounts, 3 assignments, 4 histories, 4 periodic entries due on the day of the load. First (2026-12-06) a database built by hand, the rows added by a check removed one by one.
4. §8's bullet, §6 (*Decided*, the notes « On the way »), §9 when the step brings a deployment item, §10 for the findings, the plan, the status, the README.
5. `make ci`, then one commit per step, or per sub-step for a split step, the journal included; pushed at the end of the whole step.

- 4.2: Feature (`tests/feature/import_pyxis_test.go`, a source database from `testdata/pyxis.sql`, pyxis's final schema and rows written by hand): every row of the seven tables copied as it is (ids, nullable columns, booleans, dates, a double's full precision, flags compared as JSON, the budget links), the rows printed by table; a source without pyxis's last migration refused with its message, nothing written; a budget already there with a pyxis id: the import fails and the accounts copied before it are rolled back. Mutations checked: the transaction removed, the schema check removed, a column left out (an assignment's target, an entry's `updated_at`, a periodic entry's `disable_when_target_reached`), the budget links' table left out, the flags emptied, a progress rounded, the dates shifted by an hour, each caught; the text first converted to strings (« MySQL refuses a JSON value sent as binary »): kept as bytes, the tests stayed green, the conversion removed. Checks (2026-12-07), on the dump of 2026-10-18 kept local: `make import` loads it then refuses it (21 of the 26 migrations); the five missing migrations' SQL, read on `master`, replayed on `pyxis_source`, then `bin/laravel pyxis:import`: 7 tables copied, every row identical to its source column by column (`<=>`, the names byte for byte), the balance of each account and the total shown by pyxis.go equal to pyxis's sums; Playwright on every page without console error, failed request nor error status (the home page without spending this year, as the source; the 9 enabled budgets of 14). `make seed` and `pyxis_source` dropped afterwards. `make ci` green.
- 4.1: Feature (`tests/feature/seeders_test.go`, `client.Seed` on 15 June 2026 at noon): `demo` writes 2 accounts, 6 budgets, 4 histories (2025 and 2024, a spending left empty), an assignment, 20 entries, 2 periodic entries and their 2 budget links; « Budget disabled » disabled, « Budget initial value » of 0 and read-only; the three initial entries out of the list, found among the hidden ones; 5 budgets listed, « Budget Over » carrying -500.00 €, « Budget full » nothing; the home page offers 2026, 2025 and 2024, 2025 showing Budget Over at 250 %, Budget full and Budget empty; both periodic entries applied on the day (1 253.56 €, Budget full's 16.67 € of June, the disabled budget skipped). `scenarios` adds the demo on its own: 9 budgets, 3 assignments, 29 entries, 4 periodic entries; the same second carrying 300.00 € on Livret A, the two accounts' 300.00 € and -100.00 €, the opposite 50.00 € and -50.00 €; the envelope at 15 %; applying fails once (exit status 1, « 1 failure(s) »), the failing one writes nothing, the envelope's stops at its target, the others applied. Mutations checked: the initial entries not hidden (first slipped through, the list's first page not reaching them: now searched), last year's entries this year, last year's histories a year earlier, the periodic entries due the next day, `scenarios` without the demo, the same second's entries spread over this year, the envelope's periodic entry not stopping, the negative assignment positive, each caught. Checks (2026-12-07): `make seed` on the dev database, 10 migrations then `demo` and `scenarios`, 29 entries; Playwright on the dev server: this year Budget current year 132.50 € of 1 000.00 € (13 %), 2025 Budget Over -300.00 € (250 %), Budget full (100 %), Budget empty (0 %); the budgets list with Budget Over's -500.00 €, the multi-account scenario's +200.00 €, the same second's +300.00 €, the opposite one with « Voir la répartition » only; Epargne de précaution 1 500.00 €, the envelope 300.00 € / 2 000.00 € at 15 %; the four periodic entries due on the 7th; the balance 9 838.00 €; no console error nor failed request. `bin/laravel periodic-entries:apply` then: the failing one refused by its assignment, exit status 1, « 1 failure(s) »; the envelope fed 1 700.00 € and disabled; « Periodic dépence » and Budget full's December share (16.66 €) applied. `make seed` again afterwards. `make ci` green.
- 3.5: Unit (`models/budget_test.go`): a budget's year in progress, fully spent, overspent, of 0 spent on (over, the ring full) and of 0 without spending: its balance, `Over()` and `Fill()`. Feature (`tests/feature/budget_progresses_test.go`), pyxis's `GetBudgetBalanceProgressesHandlerTest` rewritten through the page, the clock in June 2026: no spending nor history, « Aucune donnée » and 2026 alone in the select; this year (pyxis's 350.00 € of 800.00 €: « +450.00 € », 43.75, « 44% »; an entry of last year left out), a disabled budget overspent (« -50.00 € » and the ring in the secondary color, filled to 100, « 125% »), 56.5 % labelled « 57% », listed by budget id and not by name; a past year from its histories (pyxis's 2024 and 2023, here 2025 and 2024), its progress as recorded (« 83.33 »), this year from the entries; each year its own budgets (pyxis's mixed scenarios: a budget of this year only, of the history only, of both); a read-only budget of 0 over, « – », this year and from a record; the select: 2026, then 2025, 2023 and 2019, each once, though two histories share 2025 and one is dated 2026, no label; the year from the URL selected, 2022, 2027 and `abc` falling back to 2026; the form's `hx-get`, `hx-trigger`, `hx-target` and `hx-push-url`; htmx gets the list alone, both answers with `Vary: HX-Request`. Mutations checked: this year read from the histories, over at the amount itself, over by pyxis's progress, the ring not capped, the dash dropped, the years oldest first, this year offered twice (first slipped through, the options' assertion not anchored on the select), any year accepted, a past year's progress computed again, the whole page for htmx, the balance's color ignored, each caught (over at the amount by the unit test only). Checks (2026-12-07): Playwright on the dev server, with three spending entries of 2026 added (Vacances 773.00 €, Noël 350.00 €, « Budget initial » 50.00 €) and 2025 historized: the select offers 2026 (selected) and 2025; Vacances « +577.50 € » and « 57% », its ring `conic-gradient` in `#ffc500` to 57.24 % on `#22223b`, 64 px; Noël « -50.00 € », « 117% »; « Budget initial » « 0.00 € », « -50.00 € », « – »; 2025 picked: one htmx GET, the URL `/?year=2025`, Vacances, Assurance auto and Noël as recorded; a reload keeps 2025; back shows 2026 again; the layout as pyxis's capture (the select in the card, the three figures, the ring on the right); no console error nor failed request. The entries and the histories removed afterwards. `make ci` green.
- 3.4: Unit (`models/budget_test.go`), pyxis's `BudgetProgressTrait`: the relative progress at 0, 40, 100 and 125 %, a third, 0 for an amount of 0. Feature (`tests/feature/historize_budgets_test.go`), pyxis's `GenerateHistoryBudgetsForYearHandlerTest` (integration and unit) rewritten through `client.Command`, the clock on 1 January 2026 at 01:00: 2025 historized, dated 1 January 2025, « Historizing the budgets of 2025. » and the success line, an entry of the new year not counted; a budget without spending has no history; pyxis's 40 %, 100 % and 125 % (two entries) with their amount, spent and progress; ten budgets spent at 80 % in one to three entries (pyxis's random dataset made fixed, a third losing its cents); the year's bounds, 1 January at 00:00 and 31 December at 23:59:59.999999 counted, the microsecond before and 1 January after not; the spending of two accounts summed, a provision, each of the four flags and a spending without budget left out, a budget with only a transfer and a provision not historized; a disabled, a read-only and a budget of 0 historized (0 %); twice the same run, one history; the histories of 2024 and 2026 counting for none; a rerun in March adding the budget typed late and leaving the historized one as it was; `schedule:list`, `0 1 1 1 *`. Mutations checked: either bound of the entries' year shifted, the flags' or the sign's filter dropped, the « already historized » guard skipped, the amount of 0 divided, the year of the run historized, the histories' year ignored or either of its bounds dropped, each caught (the histories' upper bound first slipped through: the 2026 history added). Checks (2026-12-07): `bin/laravel budgets:historize` on the dev database, with a spending of 2025 added on the disabled « Ancien budget » and a transfer on the read-only « Budget initial »: « Historizing the budgets of 2025. », four histories dated 2025-01-01, Vacances 100.00 € of 1 350.50 € (7.40 %), Assurance auto 50.00 € of 450.50 € (11.10 %), Noël 150.00 € of 300.00 € (50 %), Ancien budget 200.00 € of 800.00 € (25 %), the read-only budget left out; rerun, still four; exit status 0 both times; the histories and the two entries removed afterwards. `make ci` green.
- 3.3: Unit (`models/periodic_entry_test.go`), pyxis's `getAmountFor` rewritten: the twelve monthly shares of 1 200.00 €, 12.05 € (1.01 € from January to May) and 0.11 €, each adding up to the yearly amount, nothing for a disabled budget; the day applied, its own or the month's last when the month lacks it (the 31st on 30 November and 28 February, not on 29 November nor 30 December; the 29th on 29 February 2024, the 30th on 28 February 2025); applied in a month, not the month nor the year before. Feature (`tests/feature/apply_periodic_entries_test.go`), pyxis's `ApplyPeriodicEntryConsoleCommandTest` and `AddSplitForBudgetsHandlerTest` (integration and unit) rewritten through `client.Command`: a « Balance » applied on the day of the run without `--target-date`, one entry flagged « Entrée périodique » feeding its assignment, the run's time as last execution date; a provision, the month's share of each active budget (50.00 €, 20.01 € in October for 240.11 €), a disabled budget and one of 0 skipped, without assignment; a name of 250 characters plus the budget's cut at 255; only the periodic entries of the day (pyxis's day scenarios, a month and a year before or after included), « not scheduled for today »; once a month, « already applied this month » with its id, the assignment fed once, one applied the month before applied again; the 31st applied on 30 November, 31 December and 28 February, not on 29 November nor 30 December; a failing one (its assignment refusing the entry) stopping none of the others, exit status 1, « 1 failure(s) », its last execution date left; the target: reached or passed after applying with the option on, disabled, still enabled below it by a cent or with the option off; already reached, disabled without being applied; a disabled one left silent; a disabled account's « Balance » and provision applied; a bad `--target-date` refused; `schedule:list`, `0 14 * * *`. `cqs/middleware_test.go`: a skipped error told as skipped, wrapped too, a plain or 4xx one not. Mutations checked: the last day of the month left out, the month compared without its year, the remainder's cent one month short, either disabling at the target skipped, the month's guard skipped, a share of 0 kept, every entry wanting an active account, a failure not counted, a skip counted, each caught. Checks (2026-12-07): `bin/laravel periodic-entries:apply` on the dev database: on the 7th both skipped, « not scheduled for today », exit status 0; on the 5th « Contrôle épargne », 50.00 € on Livret A feeding Vacances; again on the 5th « already applied this month »; on the 28th « Contrôle charges », Vacances 112.54 € (1 350.50 €, December without the remainder's cent) and Assurance auto 37.54 €, the disabled budget skipped, on LDDS; each flagged `periodic_entry`, the last execution dates set; `--target-date=07/12/2026` refused, exit status 1; `schedule:list` shows `periodic-entries:apply  0 14 * * *`, next run 2026-12-08 14:00 UTC; the three entries removed and the two periodic entries reset afterwards. `make ci` green.
- 3.2: Feature (`tests/feature/budget_balances_test.go`), pyxis's `GetBudgetAccountBalanceHandlerTest` (integration and unit) rewritten through the page: a surplus and an overrun balanced, two entries flagged « Équilibrage » named after the budget, the spending's first (the carry-over, without budget), then the provision's (its opposite, on the budget), the account's split moved (Dépense takes the carry-over, Provision keeps this year's 500.00 €, the total kept), the budget no longer showing its carry-over nor « Équilibrer »; only the chosen account balanced, the other left in the split until balanced in turn, then « Équilibrer » gone and the page 403; a disabled budget balanced. The overlay offers « Équilibrer » with a carry-over, a disabled budget included, not to a read-only budget, one whose years cancel out or one with this year's entries only. The form: the active accounts carrying something, by id, the first selected, « Vacances - Équilibrer », the account icon, the back button. Refused: a blank, unknown or carrying-nothing account (« Le choix sélectionné est invalide. », nothing written); a read-only budget or one carrying nothing, 403 with the message on the page and the command; an unknown budget, 404. Mutations checked: every entry wanting an active budget, a read-only budget balanced, any account accepted, the signs swapped, each caught. Checks (2026-12-07): Playwright on the dev server (Chromium, 412×915): a long press on « Vacances » (+200.00 €: Livret A +300.00 €, LDDS -100.00 €) offers Editer, Désactiver, Équilibrer; the page offers Livret A then LDDS; balanced on Livret A, back to the budgets, the header's Dépense 3 800.00 € to 4 100.00 €, Provision 1 050.00 € to 750.00 €, the balance kept; « Vacances » now shows -100.00 €, its split LDDS alone; the flag search lists the two entries « Équilibrage »; no console error nor failed request but the dev server's reload stream; the two entries removed from the dev database afterwards. `make ci` green.
- 3.1: Feature (`tests/feature/transfers_test.go`), pyxis's `TransferHandlerTest` rewritten through the page: the form (Compte, the active accounts by name, the first selected; Budget source and Budget cible, « Dépense » selected then the active budgets by name; Montant blank; no disabled account nor budget; no back button); spending to budget, budget to budget (`120.5`), budget to spending, each two entries flagged « Transfert », the source's first (named after its budget or « Dépense », negative, on its budget), on the account, and the account's split moved by the amount, its total kept, then the home page; refused, back to the form with pyxis's message and the typed amount, nothing stored: a blank, disabled or unknown account, a disabled or unknown source or target, the same budget on both sides, « Dépense » on both, a blank, zero or negative amount, three decimals; a failed transfer keeps the sides chosen. `balance_test.go`: the header's button to `/transfers/create`, between Dépense and Provision. `entries_test.go`: a `flags[]` sent with an entry is not stored. Mutations checked: `Flags` bound from the form, `Flags` not stored, « Dépense » to « Dépense » let through, each caught. Checks (2026-12-07): Playwright on the dev server (Chromium, 412×915): the header's button opens the form; « Dépense » to « Vacances », 25 €, back to the home page, the header's Dépense 3 800.00 € to 3 775.00 €, Provision 1 050.00 € to 1 075.00 €, the balance 8 200.00 € kept; « Dépense » to « Dépense » shows the message under Budget cible, 10 kept; the flag search lists the two entries with their badge, no long press on them; no console error; the only failed requests are the dev server's reload stream (`/_laravel/reload`, an event source cut at each page change); the look matches pyxis's `capture2.jpg`, the button in place; the two entries removed from the dev database afterwards. `make ci` green.
- 1.3c: Checks (2026-12-06): the conversion to SHA-256 compared with the old history, every commit's authors, dates, message and diff identical but for the hashes, and the same final tree (`git archive`); the working tree clean afterwards, from the host and from the dev container. The first run on GitHub (on `054b506`), with empty caches, green in 3 min 42 s: Lint 2 min 22 s, Test 1 min 32 s, Production image 3 min 37 s (build and smoke test).
- 2.5a: Unit (`models/periodic_entry_test.go`), pyxis's `PeriodicEntryTest` rewritten but for the monthly shares with their remainder (3.3): a provision with budgets or without amount, a « Balance » with an amount and no budget; the total, the amount or the active budgets' base shares (4999 cents for 100, 200 and 300 euros, 2499 with the last disabled, nothing for a budget below a cent a month or negative); the day of the date. Feature (`tests/feature/periodic_entries_test.go`): titled « Entrées périodiques · Pyxis » with its icon, the active ones by name, the disabled left out; a provision on two active budgets and a disabled one, 150.08 € and « 2 »; a « Balance » of 75 €, its account, « Jour 5 » and its assignment; neither assignment nor count for a « Balance » without; « Aucune donnée » with none active. `home_test`: the grid's link between Comptes and Affectations. Checks (2026-12-06): Playwright on the dev server (Chromium, 412×915), two periodic entries added to the dev database (kept for 2.5b and 2.5c): the items as pyxis's, no console error, no failed request. `make ci` green.
- 2.5b: Feature (`tests/feature/periodic_entries_test.go`), pyxis's `CreateOrUpdatePeriodicEntryHandlerTest` and `PeriodicEntryControllerTest` rewritten: Ajouter and the overlay's Editer; the new form in pyxis's order, the first active account selected with its assignments, the assignment field right after the amount, the active budgets by name, Active Oui, the stop Non, the date blank; the assignment field following the account with htmx; a « Balance » of 75.50 € feeding an assignment with a target, due on 2026-01-05 at midnight UTC, and a disabled provision over two budgets; every rule of 2.5-5 by its field and message (16 cases), nothing written; a failed attempt keeping the account, its assignment, the amount, the date, Active and the chosen budgets; a « Balance » changed into a provision on another account, its last application kept; a disabled one enabled again; a budget disabled since not offered and left on saving; 404 for an unknown one. Mutations checked: without `AboveZero`, without `Sync`, the date at midnight in another zone, each caught. Checks (2026-12-06): Playwright on the dev server (Chromium, 412×915): the account changed, its assignments in place; a « Balance » without amount refused with both messages, then entered with 40 €; edited into a provision over Noël and Vacances, 137.54 €; no console error, no failed request (the row « Contrôle 2.5b » kept for 2.5c). `make ci` green.
- 2.5c: Feature (`tests/feature/periodic_entries_test.go`): the overlay's Supprimer after Editer, its confirmation naming the periodic entry, quotes escaped; htmx removes it with an empty answer (`Vary: HX-Request`), its budget links gone, the budget, the entry it made and the other periodic entry kept; a plain request redirected to the list; 404 for an unknown one, with or without htmx. Checks (2026-12-06): Playwright on the dev server (Chromium, 412×915): the overlay, the confirmation cancelled (no request) then accepted, the item gone without a page load and still gone after a reload, no console error, no failed request. `make ci` green.
- 2.5d: Feature (`tests/feature/periodic_entries_test.go`), pyxis's `PeriodicEntryRepositoryTest` rewritten (its type and state filters): the active ones without search, the disabled ones, all of them; the name containing, whatever its case, `%` and `_` literal; « Balance » and provision, a periodic entry with an amount and budgets in neither; the filters combined; an unknown state and blank fields reading as no search; nothing found. The panel in pyxis's order (Active, Nom, Type), Oui and Tout checked without search, the page's search shown; htmx gets the list alone (`Vary: HX-Request`). Mutations checked: the « Balance » filter without its budgets' condition, the provision filter without its amount's condition, a case-sensitive name, each caught. Checks (2026-12-06): Playwright on the dev server (Chromium, 412×915): the panel, provisions then « Balance » found without a page load, the URL pushed and the search kept after a reload, no console error, no failed request. `make ci` green.
- 2.4e: Feature (`tests/feature/entries_test.go`), pyxis's search untested: by name (any case, containing, `%` and `_` literal), type (provisions, spendings, blank or unknown for all), account, budget, and combined; by flags: none in the URL the entries without flag, `all` alone every entry, `none`, one flag, several (any of them), unknown nothing; each flag a badge after the amount, none on the default list. The form: Chercher in the menu, Nom, Type with Tout checked, the marker, Étiquettes as a multiple select with « Sans étiquette » chosen by default, Compte and Budget with Tout then the active ones by name (the disabled left out), Retour and Chercher; each field showing the search of the page. An htmx search answers the list alone, its page links keeping the search. Checks (2026-12-06): with `all` kept as a flag, or the type ignored, a test fails; Playwright on the dev server (Chromium, 412×915), an entry flagged « Équilibrage » added then removed: the panel opens with Tout and « Sans étiquette »; no flag chosen, the 11 entries over two pages, the flagged one first with its badge, page 2 keeping `flags[]=all`; Dépense, Équilibrage, Livret A and « contrôle », that entry alone; the panel keeps the search, the pushed URL reloads to the same list; no page load, no console error nor warning, no failed request. `make ci` green.
- 5.1: Checks (2026-12-06): actionlint reads `release.yaml` (a `needs` on a missing job caught); `make smoke` with `IMAGE=ghcr.io/jagfx/pyxis-go` starts the image under that name; `make ci` green.
- 1.3 (reworked 2026-12-06): Checks: `make ci` green, actionlint included, the image still built and started locally; on GitHub, the push of `f02c646` runs Lint and Test only, green in 1 min 46 s (2 min 13 s with the image, caches warm).
- 2.4d: Feature (`tests/feature/entries_test.go`), pyxis's removal untested: the overlay offers Supprimer in the secondary color, an `hx-delete` confirmed by « Supprimer « Courses "bio" » ? Cette action est définitive. » (the quotes escaped); removed through htmx, an empty answer with `HX-Trigger: balance-changed`, the other entry kept; a plain request redirected to the list; an entry of -80 on an assignment of 100: -50 refused (« 20.00 € »), the entry removed, -50 accepted; a flagged entry not removed (403, htmx or not); an unknown entry and a non-numeric id answer 404. `tests/feature/balance_test.go`: the loader listens to `balance-changed`. Checks (2026-12-06): without the flag refused, or without `HX-Trigger`, a test fails; Playwright on the dev server (Chromium, 412×915): -20 entered on Voiture (header 8 200.00 → 8 180.00 €, Voiture 1 480.00 €); the long press offers Supprimer; « Supprimer « Contrôle 2.4d » ? Cette action est définitive. », cancelled nothing is sent, confirmed the item goes, the header back to 8 200.00 € with one more `/balance`, no page load, no overlay left open, Voiture back to 1 500.00 €; no console error nor warning, no failed request. `make ci` green.
- 2.4c: Feature (`tests/feature/entries_test.go`), pyxis's `CreateOrUpdateEntryHandlerTest` and both `HasEnoughAmountAssignmentValidatorTest` rewritten through the form, pyxis's untested `EntryVoter` covered: the list's Ajouter and each item's overlay with Editer; the new form titled « Ajouter », the active accounts by name (the first selected, `hx-get` on the form's URL into `#assignment-field`), Nom, Budget (« -- Pas de budget -- », the active budgets), Montant blank, the first account's assignments (« -- Pas d'affectation -- »), a disabled account and budget and another account's assignment left out; htmx changing the account gets that account's assignments alone with `Vary`, the same URL without htmx the whole form, a blank account none; a spending (« -12.5 » stored -1250, no budget, no assignment, no flag) and a provision entered, newest first in the list; a blank, disabled or unknown account, a blank or 256-character name, 0, « -0.00 », three decimals, a disabled or unknown budget refused with pyxis's messages, the amount kept, nothing stored, 255 accented characters accepted; an assignment of 100: -200 refused with « 100.00 € » and the assignment kept selected, -50 then -50 accepted, -0.01 refused with « 0.00 € », +20 then -20 accepted; another account's or an unknown assignment refused under Affectation à utiliser, with a budget « Une affectation ne peut être utilisée que pour une entrée sans budget. »; the edit form with its values selected, `PUT`, no assignment field nor `hx-get`, the change stored and its date kept, its title kept after a failed change; a linked entry: -1 000.01 refused with « 1 000.00 € » (its stored -150 left out), -400 accepted, an assignment sent with it ignored (balances 600 and 1 000), a budget refused under Budget, another account refused under Compte; an unlinked one moved and given a budget; a flagged entry's form and change answer 403 with the message, unchanged; an unknown or non-numeric entry 404. Unit (`models/entry_test.go`, pyxis's `EntryTest`): only an entry without flag can be managed. Checks (2026-12-06): without the stored amount left out, or without the assignment's account checked, a test fails; Playwright on the dev server (Chromium, 412×915): Ajouter opens the form on LDDS with its assignment, choosing Livret A swaps in its three; -2 000 on Voiture refused with « 1 500.00 € », the account, the assignment and the name kept; -20 accepted, listed first, the header at 8 180.00 €; a long press opens the overlay, Editer the form without assignment, moving to LDDS refused, -25 accepted; no console error, no failed request; the entry removed from the dev database afterwards. `make ci` green.
- 2.4b: Feature (`tests/feature/balance_test.go`), pyxis's `GetAmountBalanceHandlerTest` (every account) and `FindAccountIdsHandlerTest` rewritten through the header: `/`, `/entries` and `/accounts` load it once shown (`hx-get` on `/balance`, `hx-trigger="load"`); two accounts with a spending, a provision and an assignment each give a balance of 1 250.00 €, 600.00 € of spending (the assignments set aside) and 450.00 € of provision, in the gradient card, without the layout; the accounts by name, a disabled one included, each with its total (0.00 €, 350.00 €, 900.00 €), no « Voir tous les comptes » with three; with five, the first three and the link to the accounts list; without account, 0.00 € three times and no accounts block, an account without entry at 0.00 €. `accounts_test.go`: the split of account 0 answers 404. Checks (2026-12-06): Playwright on the dev server (Chromium, 412×915): the header loads on the entries, home, accounts, budgets, assignments and 404 pages, 8 200.00 € as the dev database's entries add up (LDDS 1 850.00 €, Livret A 6 350.00 €, the disabled account at 0.00 €); none without JavaScript; no console error, no failed request; the look matches pyxis's `capture2.jpg`, less its Transfert button (3.1). `make ci` green.
- 2.4a: Feature (`tests/feature/entries_test.go`, pyxis's list untested): titled « Entrées · Pyxis » with the cash register icon; a spending and a provision, each with its name, its date at Paris time with « Date de valeur », its amount in its color (« -12.50 € », « 300.00 € »), « Balance » in the primary color with « Type », or « Provision » in the secondary color with its budget's name, and its account; eight entries newest first, six on page 1 with the previous arrow disabled, page 1 current, a link to page 2 and the next arrow, the last two on page 2 with the arrows reversed (an entry created last but older stays in its place); seven entries of the same second by id, newest first, across pages; the four flags left out; « Aucune donnée » and no pagination without entry; `page` « abc », « 0 », « -3 » read as page 1, one past the last « Aucune donnée »; htmx gets the list alone with `Vary`, the page links boosted into `#entries`; the grid's Entrées after Statistiques (`home_test.go`). Unit (`resources/datetime_test.go`): « 9 sept. 2025, 20:39 », the month and year changing at Paris midnight, both sides of the March clock change, a non-UTC moment. The union of several flags is tested with the search (2.4e). Checks (2026-12-06): Playwright on the dev server (Chromium, 412×915) with 51 entries added for the check then removed: ten pages, « 1 2 3 4 5 6 … 9 10 » on page 1 and « 1 2 … 5 6 7 8 9 10 » on page 6; a page link and the next arrow swap the list in the same document and push the URL, back restores page 6; the flagged entry left out; the grid's Entrées after Statistiques; no console error, no failed request; the look matches pyxis's `master` (its `capture2.jpg` comes from another version: « Dépense » and the budget as a third value). The production image, run on the dev database (port 8081), serves both pages, dates at Paris time from its embedded zone database. `make ci` green.
- 2.3e: Feature (`tests/feature/assignments_test.go`): the assignments searched by account, by name (any case, containing, `%` and `_` literal), by both, with « Tout » (a blank account), a non-numeric account (all), an unknown account or name (none); the menu's Chercher and Ajouter, the search panel with Compte (« Tout » then the active accounts by name, a disabled one left out) and Nom; the page's search shown back (the account selected, the name typed); an htmx search answers the list alone with `Vary`. The progress assertions of 2.3a look for « %</span> », the select's inline chevron putting « % » in the page. Checks (2026-12-06): without the name's filter, or without the account's, the search test fails; Playwright on the dev server: Chercher unfolds the panel, Compte offers Tout, LDDS, Livret A; LDDS finds Épargne de précaution, the URL holds the search and the panel folds back; Tout and « VA » find Travaux and Vacances; Flowbite's registry then holds the four tooltips of the page; a reload keeps the search; no page load (a first run was reloaded by the dev server after the controller's change); no console error nor warning (a first run showed Flowbite's « Instance with ID assignment-2-account-tooltip does not exist. », fixed in the `tooltip` controller); the check of 2.2e passes again. `make ci` green.
- 2.3d: Feature (`tests/feature/assignments_test.go`), untested in pyxis: each overlay offers Supprimer, in the secondary color, with `hx-delete` on the assignment, `hx-target` its item, `hx-swap="delete"` and the confirmation naming it (its quotes escaped); an htmx removal answers an empty 200 with `Vary`, removes it alone, and keeps its entry, unlinked; a plain removal redirects to the list; an unknown or non-numeric assignment is a 404. Checks (2026-12-06): without the deletion, the test fails; Playwright on the dev server: the long press offers Supprimer in the secondary color; a click asks « Supprimer « Travaux » ? Cette action est définitive. », cancelled nothing is sent, confirmed the item goes and the others stay, no overlay left open, the linked entry « Devis » kept without assignment; no page load (a first run was reloaded by the dev server after the mutation check); no console error nor warning. `make ci` green.
- 2.3c: Feature (`tests/feature/assignments_test.go`), pyxis's nine command tests through the form: an assignment created on an account holding enough (150 out of 200, no target stored as null); an envelope at 0 with a target of 2 000 on an empty account; 300 refused beside an assignment of 800 on an account of 1 000, with « (200.00 €) » on the amount and the account kept selected, then 200 accepted; a changed assignment not counted twice (800 raised to 1 000 on 1 000); its linked entries counted (an account of 700 after a linked entry of -300: 1 000 accepted, 1 000.01 refused with « (1 000.00 €) »); an assignment without entry moved to another account within its means, one with a linked entry refused on the account, without the amount's message. Also: the list's Ajouter and each item's overlay with Editer; the new form (the active accounts by name, none selected, « 0.00 », the target optional); a blank, disabled or unknown account, a blank name, a negative amount, three decimals, a target of 0, negative or of three decimals go back to the form with their message and the typed amounts, and nothing is stored; the edit form shows the account selected and the amounts in euros, a change is stored (a blank target removes it); an unknown assignment is a 404; an id sent with a new assignment changes no other. Checks (2026-12-06): with the id bound from the form, the current assignment counted twice, its linked entries ignored, without the account's lock, without the available amount rule, with the limit excluded, or with disabled accounts accepted, a test fails; Playwright on the dev server: Ajouter opens the form with LDDS selected, « 0.00 » and no target, the browser stops a third decimal, 5 000 on Livret A is refused with « (4 600.00 €) » and the form keeps the input, 500 with a target of 3 000 lists « Moto 500.00 € / 3 000.00 € Livret A 17% »; the long press and Editer open Vacances with Livret A, 0.00 and 2000.00, a blank target removes it; moving Travaux, which has a linked entry, is refused on its account alone; no console error nor warning. A first run read the items with their overlay's text, the cards alone since. `make ci` green.
- 2.3b: Feature (`tests/feature/accounts_test.go`): every account, a disabled one too, offers « Voir la répartition » (`hx-get` on its balance, into its empty block), kept by the item swapped after disabling; pyxis's `GetAmountBalance` cases for one account: spending 400, provision 300 and an assignment of 100 give 700 in total, 300 of spending, 300 of provision and 100 of assignment, another account's entries and assignment ignored, each figure in its color with its icon; an entry linked to an assignment counts in it (a spending of 600, an assignment of 150 with a linked entry of -50: 550 in total, 450 of spending, 100 of assignment); Affectation hidden at 0 and below (provisions alone, an empty account, an assignment overspent), a blank block in its place; without htmx, a redirect to the list with `Vary`; an unknown or non-numeric account is a 404. Checks (2026-12-06): with the spending not less the assignments, with the entries or the assignments of every account, or with Affectation shown at 0, a test fails; Playwright on the dev server: each account offers its split, Livret A shows « 6 350.00 € », Dépense 3 400.00 €, Provision 1 200.00 €, Affectation 1 750.00 € (its assignments' balances, linked entries included), LDDS « 1 850.00 € » with a provision of -150.00 €, in pyxis's colors; a short click opens no overlay, a second one shows the same split; no page load (a first run was reloaded by the dev server's live reload after the mutation checks); no console error nor warning. `make ci` green.
- 2.3a: Unit (`models/assignment_test.go`): pyxis's progress cases (without target, in progress, starting amount counted, exceeded), plus a target of 0, a target just reached (« Complet ») and a balance below zero; the balance is the starting amount until the entries are summed. Unit (`resources/percent_test.go`): 12.5 gives « 13% », 99.5 « 100% », -0.4 « 0% ». Feature (`tests/feature/assignments_test.go`): pyxis's three list tests (« 300.00 € », « / 2 000.00 € » and « 15% » with the account and its tooltip « Compte »; « Complet » at the target and beyond, no « % »; neither progress nor « / » without a target); the assignments by name, each with its own entries only (an entry without assignment not counted, a balance below zero in the secondary color); the empty list; the grid's link after Comptes. Checks (2026-12-06): without `WithSum`, two tests fail; sorted by id, the order test fails; without the `+0` of `percent`, its test fails; Playwright on the dev server, with assignments added to the dev database: the grid's « Affectations » after Comptes leads to the list, the four assignments in order with their balance, target, account and progress (« -6% », « 15% », « Complet »), a click on the account shows « Compte » above it, a click on the progress shows « Progression vers l'objectif » and hides the other; no console error nor warning. `make ci` green.
- 2.2e: Feature (`tests/feature/budgets_test.go`), the clock set on 15 June 2031 (another year than the real one): pyxis's three cases (three entries of the same second last year carry 300 €; opposite balances on two accounts carry nothing but are to balance; a balanced account has nothing to balance), a balancing entry of this year counted and a plain one not, the 31 December counted and the 1 January not, a budget without entry and an entry without budget carrying nothing; the list shows « Dépassement sur N-1 » and « Surplus sur N-1 » with the signed total in its tooltip, and « Voir la répartition » with its `hx-get`, nothing for a budget without balance; the item swapped after disabling keeps them; the split (pyxis's handler test) lists the active accounts left with something, by id (« Livret A » created before « LDDS »), not the balanced nor the disabled one, alone for htmx with `Vary`, a redirect to the list otherwise; a budget without balance gets an empty split; an unknown budget is a 404. Checks (2026-12-06): with `time.Now` instead of the application's clock, with `<=` on 1 January, without the balancing flag, without the `having`, or without the active accounts' filter, a test fails; Playwright on the dev server, with entries added to the dev database: Vacances shows « +200.00 € », a click shows « Surplus sur N-1 » on its right and a click elsewhere hides it, Noël « -150.00 € » and « Dépassement sur N-1 », Assurance auto (accounts cancelling out) no total but « Voir la répartition »; the split of Vacances lists « 300.00 € Livret A » and « -100.00 € LDDS », its click not opening the overlay; after Désactiver, the swapped item's tooltip still opens; the page never reloads; no console error nor warning. `make ci` green.
- 2.2d: Feature (`tests/feature/budgets_test.go`): the accounts' search cases on budgets (active by default, `enabled=no`, `all`, the name containing whatever its case, `%` and `_` literal, a wrong `enabled` falling back to the active ones, a name found nowhere); the search form shows the page's search; an htmx search answers the list alone, both answers with `Vary: HX-Request`. Checks (2026-12-06): without the escaping, the `%` and `_` cases fail; Playwright on the dev server: Chercher unfolds the panel, Non lists the disabled budgets with their amounts muted and puts the search in the URL, the panel folds back; Tout with « NOË » finds Noël; the page never reloads, the searches are htmx requests; no console error nor failed request. A first run lost the page during a search: the dev server's live reload, after a source file changed for a mutation check. `make ci` green.
- 2.2c: Feature (`tests/feature/budgets_test.go`): the overlay offers Désactiver for an active budget (an `hx-post` on `#budget-{id}`); disabled through htmx, the item comes back alone, struck, its amount muted, with Activer; enabled through htmx, it comes back with Désactiver and its amount colored; a read-only budget is neither disabled nor enabled, a disabled one not disabled, an active one not enabled (403, French message, nothing stored); without htmx, back to the list; an unknown budget is a 404. Checks (2026-12-06): without the read-only condition, or without the state condition, a test fails; Playwright on the dev server: a long press then Désactiver strikes the item in place with its amount muted and closes the overlay, Activer brings it back, the page never reloads; no console error nor failed request. `make ci` green.
- 2.2b: Feature (`tests/feature/budgets_test.go`): the menu's Ajouter and each budget's overlay with Editer, none for a read-only budget; the new budget form (Actif on Oui, blank name and amount, the amount a number field of step 0.01 with « € »); a budget created active with `1200.5` (120050 cents), another disabled with `300`; a blank name, a blank, zero or negative amount, three decimals or `0.001` go back to the form with pyxis's message and the typed amount, a text amount goes back with an error (§10), and nothing is stored; the edit form shows the amount in euros (`1200.00`) and the state, a change of state, name and amount is stored and shown back; a read-only budget's form opens but its change answers 403 and nothing changes; an unknown budget is a 404; an id sent with a new budget changes no other. Checks (2026-12-06): without `json:"-"`, without the read-only rule, or without `rules.Money`, a test fails; Playwright on the dev server: no long press on the read-only budget, a long press opens the overlay, Editer shows `1200.00` and Oui, the browser stops `12.345` itself, `1350.5` is listed as « 1 350.50 € », Ajouter opens a blank form on Oui, a budget created on Non stays out of the active list; no console error nor failed request. `make ci` green.
- 2.2a: Feature (`tests/feature/budgets_test.go`): the active budgets by name with their amount, in pyxis's format and color (`<span class="text-success">1 200.00 €</span>`), a disabled budget left out; « Aucune donnée » when none is active; the grid's « Budgets » between Statistiques and Comptes (`home_test.go`). Unit (`resources/currency_test.go`): `Currency` for zero, a few cents, thousands, millions, negative amounts, with and without a forced sign. Checks (2026-12-06): Playwright on the dev server: the grid lists Statistiques, Budgets, Comptes; Budgets opens the list of the active budgets by name with their amounts, colored; no console error nor failed request. `make ci` green.
- 2.1d: Feature (`tests/feature/accounts_test.go`): with active and disabled accounts, the list keeps by default the active ones by name; `enabled=no` the disabled one; `enabled=all` all of them; `name` contains, whatever its case, alone or with the state; `%` and `_` are searched literally (`100%` does not find `Taux 1000`, `e_t` does not find `Compte titres`); a wrong `enabled` falls back to the active ones; a name found nowhere lists nothing. The menu offers Chercher and the folded panel, its GET form targeting `#accounts`, with Actif (Tout, Oui, Non), Nom, Retour and Chercher; the form shows the page's search (`yes` checked by default, `all` and the name kept from the URL); the home page has no panel; an htmx search answers the list alone, and both answers carry `Vary: HX-Request`. Checks (2026-12-06): without the escaping, the `%` and `_` cases fail; Playwright on the dev server: Chercher unfolds the panel (244 px) and hides the menu's buttons, Non sends an htmx GET, the URL becomes `/accounts?enabled=no&name=`, the list shows the disabled account, the panel folds back and the buttons return; the long press works on the swapped list; a reload keeps the search in the form and the list; Enter in Nom searches; back restores the previous list from htmx's cache, and, the cache emptied, reloads the whole page without `HX-Request` (with `historyRestoreAsHxRequest` left on, the body becomes the list alone); Retour folds the panel; no console error nor failed request. `make ci` green.
- 2.1c: Feature (`tests/feature/accounts_test.go`), pyxis's untested `AccountVoter` covered: an account without entry nor assignment offers Désactiver (an htmx POST on its `disabled` sub-resource, targeting its item) and not Activer; disabling answers its item alone, struck through with Activer (an htmx DELETE), and stores it disabled; enabling answers it active again; an account with an entry, or with an assignment, offers no Désactiver and its disabling answers 403 with « Seul un compte actif sans entrée ni affectation peut être désactivé. », still active; disabling a disabled account and enabling an active one (« Ce compte est déjà actif. ») answer 403; without `HX-Request` a disabling redirects to the list; an unknown or non-numeric account answers 404. Checks (2026-12-06): without the rule in `DisableAccount`, the two refusal tests fail; Playwright on the dev server: the long press offers Désactiver, htmx POSTs it (200), the item is struck through in place with its overlay closed, the page no longer marked covered, no navigation; then Activer sends a DELETE (200) and the item is plain again; no console error nor failed request. `make ci` green.
- 2.1b: Feature (`tests/feature/accounts_test.go`), pyxis's `AccountControllerTest` and `CreateOrUpdateAccountHandlerTest` rewritten: a valid name creates an active account and goes back to the list; a 256-character name and a blank one go back to the form with pyxis's French message, the input kept and the field outlined, nothing stored; 255 accented characters accepted (characters, not bytes). New: the list links to the form from the menu's Ajouter, and each item's long press to its overlay, titled with the account's name, with Editer; the edit form shows the name, posts `PUT` through `_method`, keeps the stored name in its title after a failed rename, then renames; an unknown or non-numeric account answers 404 on edit and update; an `id` sent with a new account does not rename another. The test client follows redirects, so the errors are read on the page it lands on; its host is `example.com`. Checks (2026-12-06): without `json:"-"` on the command's ID, the forged-id test fails; Playwright 1.65.2 on the dev server (Chromium, 412×915): the menu turns to its gradient with Ajouter, a click leaves the item's overlay closed, a long press opens it, Editer leads to the form, a 256-character name shows the French error, the rename and a creation come back to the list; no console error; the only failed requests are the dev server's `/_laravel/reload` stream, cut at each navigation; screenshots match pyxis's look. `make ci` green.
- 2.1a: Feature (`tests/feature/accounts_test.go`): the list shows the active accounts by name, titled « Comptes · Pyxis » with the bank icon, without the disabled one; « Aucune donnée » when no account is active; every page's grid links to the accounts after Statistiques (`home_test.go`). Checks (2026-12-06): on the dev server, `/accounts` lists the two active accounts of three; the bus's `Started` and `Completed` lines of `actions.FindAccounts` carry the request's `request_id`. `make ci` green.
- 1.6c: Feature (`tests/feature/errors_test.go`, with a test option adding routes that fail as a handler would): an unknown URL answers 404 with `errors.404`, titled « Page introuvable · Pyxis », in the layout; a 403 (`web.Errorf`) shows its message; a form posted cross-site without token answers 419 « Session expirée »; a server failure with `APP_DEBUG=false` answers « Erreur serveur » without its cause; another 4xx (a POST on `/`, 405) answers the fallback « Requête refusée ». Checks (2026-12-06), Playwright on the dev server: `window.htmx` loaded, the 422 rule first; an htmx POST carries `X-CSRF-TOKEN` equal to the `meta` and `HX-Request`, and reaches the router (405, not 419); the 404 page in pyxis's look. `make ci` green.
- 1.6b: Feature (`tests/feature/home_test.go`): the home page's title in pyxis's pill with the statistics icon; every page has the favicons, the CSRF `meta`, the logo triggering the overlay, the overlay with the catchphrase and the Statistiques link. Unit (`resources/icons_test.go`): an icon found by its name, an unknown one an error. Checks (2026-12-06): `npm run build` versions the CSS, the JS, Font Awesome, Fredoka and the two images; with Playwright 1.65.2 in its container (Chromium, 412×915, the host network), on the dev server then on the production image run against the dev database (port 8081): the font is Fredoka, the overlay is closed, opens on the logo, closes on the cross; no console error, no failed request; the screenshots match pyxis's (`ressources/capture3.jpg` for the open menu). The trigger wraps an absolutely positioned logo, so it has no size of its own: the check clicks the logo, as a user does. `make ci` green.
- 1.6a: Feature (`tests/feature/home_test.go`): `/` renders the `home` view, `lang="fr"`, titled « Statistiques · Pyxis ». Checks (2026-12-06): in dev, `/` served by the Go view with Vite's CSS from the dev server; `make ci` green (`tsc` and `vp check` without React, the image builds its assets, the smoke test passes on `/`); `npm audit`: one high vulnerability left (`ws` 8.22.2, through `vite-plus` and `@vitest/browser`, a dev tool absent from the image), three with the skeleton.
- 1.4c: Feature (`tests/feature/models_test.go`): an entry without flag stored as `[]` (`WhereJSONLength("flags", "=", 0)` finds it) and read back empty; `WhereJSONContains` finds the entry flagged `hidden`, its flags read back in order, and the length filter only the unflagged one; an entry read back with its account, budget and assignment; a periodic entry created disabled, without amount, stopping at the target, read back with its two budgets; removing a periodic entry removes its budget links, not the budgets; removing an assignment unlinks its entries and periodic entries. Checks (2026-12-06): without the `[]` encoding, the two flag tests fail; without `NullOnDelete` on entries, or without the join table's cascade, their removal test fails; after `migrate` on the dev database, the three `SHOW CREATE TABLE` match the mapping; `make ci` green (the smoke test migrates the 10 migrations on a fresh MySQL).
- 1.4b: Feature (`tests/feature/models_test.go`): an account read back with its assignments (a negative amount, a target, none); a budget created disabled and read-only; the database defaults of pyxis on a raw insert (`enabled` true, `read_only` false); a history budget read back with its date, progress, nullable spent and its budget; removing an account removes its assignments. Checks (2026-12-06): without `CascadeOnDelete`, the removal test fails (MySQL 1451); after `migrate` on the dev database, the four `SHOW CREATE TABLE` match the mapping (types, nullability, defaults, foreign keys and their actions).
- 1.4a: Feature: the skeleton's and the bus's tests green without `User` (the bus's 404 now a missing row read with the query builder). Checks (2026-12-06): `migrate:fresh` on the dev database runs the 3 migrations, `sessions` created, no `users` table; the test copies rebuilt by `RefreshDatabase` without `users`, no manual cleanup; `/up` and `/` answer 200 in dev, `db:seed` runs the empty seeder; `make lint` green.
- 1.5b: Unit (`cqs/middleware_test.go`, on a test app writing to the `cache` table, slog's default logger set to a recorder for the test): an invalid command and an invalid query come back as `*web.InputError` on their field, their handler not run, nothing logged; a business rule reading the database sees the writes of the command that dispatched it; a failed command rolls back its writes; a failed nested command rolls back only its own (savepoint), its caller's kept; a query's writes are not rolled back (no transaction); « Started » then « Completed » with `duration_ms` at info; « Failed » at error with the error; `cqs.Skip`, a 404 (a missing row) and a 403 (`web.Errorf`) logged « Skipped » at info with the reason, and still returned (`errors.Is` on a skipped error). Checks (2026-12-06): without the commands' transaction, the two rollback tests fail; without validation, the two invalid-message tests fail. `make ci` green.
- 1.5a: Unit (`cqs/cqs_test.go`, on a test app): a command reaches its handler; a query returns its handler's answer, typed; a handler dispatches another command through the bus from its `ctx`; a query sent to `Dispatch` and a message without handler fail with an error naming the type; two handlers for one type stop the app. Compile-time checks (2026-12-06, a throwaway file): assigning `Ask`'s result to the wrong type, and sending a command to `Ask`, do not compile.
- 1.3b: Checks (2026-12-06): actionlint clean, and catches a wrong step reference (`steps.version`); `vp check` covers `.github` (a double-quoted value flagged). The workflow replayed with `act` 0.2.99 (release checked against its checksums) from a throwaway Alpine container on the host's Docker, runner image `catthehacker/ubuntu:act-24.04`: the three jobs green in 194 s (golangci-lint 0 issues, `vp check`, `tsc`, actionlint; the tests on the MySQL service; the image built then « Smoke test passed »), no container left. On the way, two failures specific to `act`, described in §10.
- 1.3a: Checks (2026-12-06): `make ci` green in about 30 s with the image cached (golangci-lint 0 issues, `vp check` and `tsc` green, tests with `-race`, image, smoke test). Deliberate failures, each reverted: imports badly grouped (goimports) and a badly formatted line (gofmt) fail `make lint`; a failing test fails `make test`; a double-quoted YAML value fails `make lint` (`vp check`); a wrong npm script fails `make image`; an entrypoint exiting before the server fails `make smoke` (« the app stopped », with the logs); no container nor network left by the smoke test.
- 1.2c: Feature: the skeleton's tests still green with `TRUSTED_PROXIES` read at start; `make lint` green. Checks (2026-12-06) with `docker/compose.prod.yaml` on the rebuilt image: database, then app (dump, 3 migrations, healthy), then scheduler; `/` 200 on port 8080; the dump in the named volume, owned by the image's user; `schedule:list` shows `inspire` at the next hour and `schedule:work` ran it at 12:00:00 UTC (14 ms); `docker stop` of the scheduler in 0.2 s, exit 0. Trusted proxies: with `X-Forwarded-Proto: https`, the session cookie is `Secure` only when `TRUSTED_PROXIES` lists the caller (`127.0.0.1`), not when unset; `TRUSTED_PROXIES=not-an-ip` stops the app (« isn't an IP address or network »).
- 1.2b: Checks (2026-12-06), on a throwaway MySQL 8.2 with a non-root user whose password needs encoding (`p@ss:w/rd%`, given as `p%40ss%3Aw%2Frd%25`): started together with the database, the app waits (about 20 s, the reason shown every fifth attempt), dumps, runs the 3 migrations, serves `/up`; restarted, « No migration to run » and no dump; one migration made pending (its tables dropped, its row deleted) with 3 older dumps and `BACKUP_RETENTION=2`: dump with the existing tables and rows, migration run, 2 dumps left; `RUN_MIGRATIONS=0`: no dump, the migration still pending; wrong password: « Access denied » shown, waits; `BACKUP_DIR` not writable: exits 1 before migrating; a migration in conflict: exits 1; `docker stop` under tini in 0.2 s, exit 0. shellcheck clean (it caught a `pipefail` race on `grep -q`, fixed).
- 1.2a: Checks (2026-12-06), no Go test (no app code): `make image` builds in about 30 s from scratch, under 3 s cached; image 41.8 MB (binary 31 MB, `public/` 0.7 MB), labels set, runs as uid 10001. Started against the dev database with `APP_KEY`, `APP_URL`, `DATABASE_URL` only: `/up` and `/` 200, the five compiled assets and the favicon 200, no reference to the Vite dev server, a request for another host than `APP_URL`'s answered 400, no error in the logs; `docker stop` returns in under a second (the binary is PID 1 and handles SIGTERM).
- 1.1: Feature: the skeleton's tests green on MySQL 8.2 (`bin/go test ./...`, test copy `pyxis_test_1` created). Checks (2026-12-06): `make init` from scratch (no `.env`, fresh volumes) in about a minute, then `/up` and `/` answer 200, Vite serves on 5173, a saved `.go` file rebuilds and restarts the server and the worker (air; a bare `touch` does not), no error in the logs; `make lint` green.

## 9. Deployment

### Before

- [ ] The server's compose file from `docker/compose.prod.yaml`: the app and the scheduler (`./app schedule:work`, `RUN_MIGRATIONS=0`) on the same image, the Traefik labels of the server, no published port (1.2c).
- [ ] Its `.env`: a new `APP_KEY` (README, *Production image*), `APP_URL` the public URL (other hosts answered 400), `DATABASE_URL`, `TRUSTED_PROXIES` as pyxis's (`REMOTE_ADDR` becomes `*`), `BACKUP_DIR` (1.2c).
- [ ] The backup directory mounted on `BACKUP_DIR` is writable by uid 10001 (the image's `pyxis` user; pyxis's ran as another user) (1.2b).
- [ ] A `v*` tag pushed on `main`, its release green; the server's compose file on `ghcr.io/jagfx/pyxis-go:<version>` (`PYXIS_IMAGE`) (5.1).
- [ ] Switching from pyxis: its scheduler stopped before this one starts, so a day is not applied by both; the periodic entries' last execution dates, brought with the data, keep the month's applications from being redone (3.3).

### Deploy

—

### After

- [ ] The GHCR package `pyxis-go` public, as pyxis's `pyxis-php`: its settings, *Change visibility*, if the first tag created it private (5.1).
- [ ] The first day at 14:00 UTC, the scheduler's log: `periodic-entries:apply` run, « The job has been executed successfully. »; a missed day applied by hand, `docker compose exec scheduler ./app periodic-entries:apply --target-date=<day>` (3.3).
- [ ] The first 1 January at 01:00 UTC, the scheduler's log: `budgets:historize` run, « The job has been executed successfully. »; missed, or the switch from pyxis made after a 1 January its scheduler missed, `docker compose exec scheduler ./app budgets:historize` any day of the year, which adds only the budgets not yet historized (3.4).

### Rollback

—

### Later

—

## 10. Out of scope

### Laravel for Go findings (R&D)

- No command nor query bus: written in the app (§7 *Typed bus on Laravel for Go primitives*).
- No translations; validation messages in English, overridden rule by rule.
- No documented way to create an app without Inertia and React, nor to remove them.
- No Dockerfile, CI example nor linter configuration.
- `schedule:work` documented for local use only; production is a cron on `schedule:run`.
- The full version-matched docs ship in the module (`go.laravel.com@v0.2.0/docs`, 70 guides), found through the generated skill's `docs-path.sh`: the reference from now on, rather than the website.
- `laravel new --go` has no option at all (the PHP flavor has starter kits, database, no-node…).
- The skeleton's dev scripts make air warn « build.bin is deprecated »; `npm ci` warns that two packages of the welcome page (`@vgpu/adapter-node`, `webgpu`) have install scripts not allowed. Both left as generated; the welcome page leaves in 1.6. (2026-12-06) The welcome page left in 1.6a, and its two packages with it.
- Every command of the binary refuses to start without `DATABASE_URL` once `SESSION_DRIVER` or `CACHE_STORE` is `database`, `key:generate --show` included (« CACHE_STORE is set to database, but the application has no database »). With the production image, a key is generated with `docker run --rm -e SESSION_DRIVER=cookie -e CACHE_STORE=memory pyxis-go ./app key:generate --show`.
- The `Middleware` option receives the configuration but not the environment, and the configuration has no field for trusted proxies: a project reading them from the environment calls `config.ReadEnv` itself.
- `migrate:status` fails when the database does not exist (« run `migrate` to create it ») while `migrate --force` creates it: the start of the image waits on `migrate:status`, so the database must exist beforehand (the MySQL image creates it from `MYSQL_DATABASE`).
- `npm audit` on the skeleton: `vite-plus` 1.8.0 pulls `ws` 8.22.2 (high) through `@vitest/browser`; a dev tool, not in the production image. Left as generated, to be seen at the next Laravel for Go upgrade.
- CSRF: Laravel for Go accepts a request whose `Sec-Fetch-Site` is `same-origin` without a token; the test client sends that header, so a test of the 419 page sends `Sec-Fetch-Site: cross-site`. Browsers send it too, so the `X-CSRF-TOKEN` header of htmx requests only matters for a browser without Fetch Metadata.
- Error pages: the title from `head.Config.Errors` (by default the English reason phrase, « Not Found · Pyxis ») wins over a `{{head "…"}}` written in the error view.
- Test databases: `RefreshDatabase` records the migrations it ran in a `laraveltest_build` table of each test copy and rebuilds the copy when they change, so a migration edited in place before deployment needs no cleanup of the test databases.
- Logging in tests: `laraveltest` does not set slog's default logger, and `slog.InfoContext`, the documented way to log, writes through it; `Options.Logger` of a test application therefore does not see these lines. A test watching logs sets the default itself, and cannot run in parallel.
- `act` 0.2.99: job containers on the host's network, so a service is reachable neither by its name nor on a dynamic port (`job.services.<id>.ports`); two jobs installing Go at once in the shared tool cache made `setup-go` fail in one of them on the first run only; a failed run leaves its containers and volumes (`act-CI-*`). The volumes `act-toolcache` and `act-Create-*` on this machine predate this work.
- Go's `html/template` (not Laravel for Go) reads a `data-action` attribute as a URL, so a Stimulus action written with `{{…}}` or given to `merge` is escaped (`click->x#y` becomes `click-%3ex#y`); the docs' `merge` note covers `template.URL`, which is still normalized. Stimulus's default events avoid the arrow.
- `r.Bind` writes its type errors in English (« The amount field must be a number. ») and offers no way to change them, `Invalid` being read by `r.Validate` only: under §7 *Pyxis's commands bound from the form, validated by the bus only*, a text sent to a number field gets that message. The page's number field keeps a person from typing one.
- Query builder: no `OrWhereJSONContains` (Laravel PHP has `orWhereJsonContains`); `OrWhereGroup` around `WhereJSONContains` does it.
- Validation: no rule compares a number with a value strictly (`GT` compares two fields); `Min(0.01)` does it for amounts of two decimals. `Required` lets a zero `numeric.Decimal` or `int64` through when a struct is validated directly.
- In dev, the live reload's `/_laravel/reload` stream is cut at each navigation, so a browser check sees it as a failed request.
- The generated `LICENSE.md` is Laravel's (Copyright Laravel Holdings), pyxis is MIT by its author: to align when the GitHub repository is created. Aligned (2026-12-06, 1.3c): pyxis's MIT licence, « Copyright (c) 2026 SMITH Emmanuel ».

### Pyxis findings (not fixed)

- `Infrastructure/LeagueCsv/CsvExtract` is not used.
- French-only interface, but `<html lang="en">`, Symfony's English error pages, and dates in English (`Sep 9, 2025, 18:39`: `format_datetime` takes the request's locale, `en`, while the translator's `default_locale` is `fr`), in UTC (PHP without `date.timezone`).
- Heavy images: the menu logo `logo2.png` weighs 2 MB for 64 px, the background `bg.png` 4 MB; copied as they are.
- `overlay.js` removes in `disconnect` listeners other than those added in `connect` (each `bind` makes a new function): they are never removed.
- The Account and Budget front controllers add a « success » flash message, but the toast container is commented out in `base.html.twig`: the messages are never shown.
- `FindAccountsQuery`'s `budgetId` and `positiveOrNegativeBalance` filters are used only by `AccountRepositoryTest`, never by the app.
- An account's list item and its overlay share one id (`account_list_item_<id>`); the long press works only because the overlay compares ids rather than looking the element up.
- `AccountVoter` is untested (`// TODO: Add test for it`).
- The assignment form's title shows the account icon, the list's the assignment one.
- An account's split puts its total in a tooltip « Balance » written with Bootstrap's attributes (`data-bs-toggle`), in an app that loads Flowbite only: it is never shown.
- `BudgetVoter` is untested (`// TODO: Add test for it`), and `FindBudgetsQuery`'s `year`, `showCredits`, `excludeCurrentYear` and `budgetId` are never read by its repository.
- Flowbite's tooltips are initialized once, on page load (`import 'flowbite'`): a budget item updated by the Turbo stream of a toggle gets a tooltip that no click opens (read in the code, not run).
- A budget's list offers « Voir la répartition » when any account carries something, the split then reads only the active accounts: a disabled account carrying a balance would leave it empty. Unlikely, an account with entries cannot be disabled.
- The money field of a new budget is prefilled with the command's default amount, 0 (read in the code, not run).
- Entries are sorted by `createdAt` only: two entries of the same second may swap between pages.
- The entry form shows « Affectation à utiliser » only once the account is changed: the account shown selected at first is not yet the form's data (read in the code, not run).
- An entry linked to an assignment may move to another account when changed: the assignment then counts an entry of another account, and each account's split counts it on both sides.
- The balance header keeps its figures after an entry is removed in place, until the next page.
- With no account at all, the header's accounts show the balance of every account under an empty name: `FindAccountIds` returns no id, and `GetAmountBalance` reads an empty list as all accounts (read in the code, not run).
- `EntryVoter` is untested (`// TODO: add test for it`).
- Changing an entry whose budget was disabled drops its budget: the Budget field offers the active budgets only, the entry's own then missing (read in the code, not run). Kept in the rewrite.
- A periodic entry's « Nombre de budget(s) actif » counts its disabled budgets too, while its total leaves them out (`countBudgets`). The rewrite counts the active ones (§6 2.5).
- The transfer form offers no « Dépense » side: its budget fields set no placeholder, so Symfony's blank option has an empty label, which the theme's select leaves out (`placeholder is not empty`, where Symfony's own theme tests `is not none`); both fields then always hold a budget, though the command, its handler and two of its tests take the spending (read in the code, not run). The rewrite offers it (§6 3.1).
- The transfer's message reads « Le budget cible doivent être différent du budget source. ».
- `bugr:create_annually_history_budget` logs its failures as « Periodic entry command: Unable to execute the job », copied from the periodic entries' command.
- The dev fixtures' periodic entries reference their account as `' @account_a'`, a space before the reference.

### Rewrite findings (not fixed)

- A periodic entry's failure ends with two periods on the console (« … -1 000.00 €.. »): `periodic-entries:apply` adds one to an error message that already has one (3.3, seen in 4.1).
- The seeders are compiled in the binary: `./app db:seed --force` would fill a demo instance (pyxis has one, demo-pyxis.jagfx.fr), which the image does not do (4.1).
- The tables take MySQL 8's default collation, `utf8mb4_0900_ai_ci`, where pyxis's are `utf8mb4_unicode_ci`: both ignore case and accents, a comparison across the two needs a `collate` (1.4, seen in 4.2).
