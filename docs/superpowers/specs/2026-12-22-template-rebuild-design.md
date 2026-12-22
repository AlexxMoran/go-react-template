# go-react-template rebuild — design

Date: 2026-12-22
Source of truth for patterns: the Garagey repository (`~/Desktop/Workspace/-garagey`),
state at commit `e5ed671`.

## Intent

`go-react-template` was written before Garagey's architecture settled. Garagey
has since grown a production-tested backend platform, a layered auth module, a
strict Feature-Sliced frontend on TanStack Query, production deployment and
agent-facing documentation. The template should be rebuilt on that foundation so
that any new project — a small AI assistant, a small CRM or SaaS for businesses,
something else AI-shaped — starts from a proven skeleton and goes straight to its
own business logic without reworking the foundation.

The template is a **skeleton, not a sample app**. It carries what almost every
project needs (platform, auth, runtime, deployment, CI, agent docs) and documents
where everything else plugs in.

## Goals

- Backend platform and process layout at Garagey's level: API, worker and
  scheduler as separate processes; error tracking; Redis rate limiting with
  per-module policies; transactions and DB error mapping; readiness; email
  templates per locale.
- Auth as a complete module in Garagey's domain/app/adapters shape:
  register, login, rotating refresh tokens, logout, `me`, profile update,
  password change, password reset by email, account deletion.
- Frontend at Garagey's level: strict FSD with lint-enforced boundaries,
  TanStack Query, the `httpClient` with `ApiError` kinds, session handling,
  i18n en/ru, one neutral theme with tokens, Vitest logic and screen tests,
  Sentry, Prettier.
- Production-ready runtime: dev and prod compose, Caddy, a production frontend
  image, Postgres backup, image release workflow.
- Agent docs modelled on Garagey (`AGENTS.md`, `CLAUDE.md`, `docs/BACKEND.md`,
  `docs/FRONTEND.md`, …) so an agent understands the structure from the first
  session, plus recipes for every extension point.
- One command to rename the project.

## Non-goals

- No business modules: no organizations/memberships, no example module (the old
  `article` module is removed and not replaced), no billing, no LLM layer.
- No Garagey-specific product pieces: legal documents and acceptances, two
  shells/two themes, phone numbers, geocoding, text search, timezone helpers,
  catalogs and seeds, motion library, map.
- No new tooling Garagey does not use (no generators, no DI framework, no ORM).

## Anti-goals

The rebuild fails, even if everything compiles, when:

- any Garagey domain leaks in (bookings, points, garage, cars, workspace,
  `CLIENT_THEME`, Russian «ты/вы» copy rules, catalog jobs);
- the template contains speculative abstractions "for later" (cache layers,
  plugin registries, LLM interfaces) instead of a recipe in the docs;
- docs describe something the code does not do, or the code has patterns the
  docs do not explain;
- a fresh clone does not come up with `make up` and pass every check.

## Constraints

- Go 1.26 with the toolchain pin from Garagey (`go1.26.11`); Node 22; React 19,
  MUI 7, TypeScript 5.9, Vite 7, Vitest — same versions as Garagey.
- Same core libraries as Garagey: Gin, pgx/v5, sqlc, goose, golang-jwt, asynq,
  go-redis, sentry-go, testcontainers, kin-openapi; TanStack Query, axios, MobX
  (session only), Formik/Yup, i18next, notistack, Phosphor icons, Sentry React.
- Work happens in the existing template repository, keeping its git history.
- The module path stays a placeholder (`github.com/yourorg/goapp`) until the
  rename command is run.

## Approaches considered

- **A. Rebuild from Garagey (chosen).** Copy Garagey's platform, auth/user,
  process wiring, test support, compose, CI and frontend core into the template,
  strip the domain, replace old template code. Code is newer and production-
  tested; risk is leftover domain, handled by a grep gate and arch tests.
- **B. Evolve the template piece by piece.** Port one capability at a time.
  Slower, and the frontend cannot evolve from MobX root services into strict
  FSD + TanStack — it ends as A anyway.
- **C. Hybrid.** Evolve backend in place, rebuild frontend. Leaves old decisions
  (`pkg/apperror`, `platform/authz`, unlayered auth) to be rewritten one by one.

The user chose A.

## Decisions made with the user

- Skeleton only; auth is the single feature module.
- No example module; extension points are documented as recipes.
- No multi-tenancy in the core; organizations are a business module a project
  adds when it needs them.
- Agent docs are carried over from Garagey, cleaned of domain.
- The platform is ready for streaming responses (SSE) now, because AI projects
  are a primary use case; see "Streaming".
- The template is for any developer, not only its author: neutral English docs,
  no personal conventions, MIT license.

## Backend

### Layout

```text
backend/
  api/                 openapi.yaml + embed.go (served at /docs)
  cmd/
    api/               HTTP only; enqueues jobs
    worker/            consumes jobs
    scheduler/         owns periodic tasks; single replica
    migrate/           goose runner image
  db/
    migrations/        fresh, squashed set (see below)
    queries/           users, refresh_tokens, password_reset_tokens
  internal/
    app/               composition: app.go, api.go, server.go, worker.go,
                       scheduler.go, readiness.go
    apperror/          the application error type
    authz/             Actor, roles, Authorize
    arch/              boundary tests
    auth/              module (see below)
    user/              users store + userapi contract
    notifications/     email composition and sending; templates/{en,ru}
    platform/
      config/ database/ errortracking/ health/ httpx/ jobs/ logger/
      mail/ metrics/ middleware/ ratelimit/
  test/
    integration/       auth, auth HTTP, jobs, notifications, migrations,
                       OpenAPI contract
    testsupport/
```

Take each package from Garagey and remove domain references:

- `internal/app`: drop `booking_composition.go` and every non-auth module from
  `server.go`, `worker.go`, `scheduler.go`; keep the process split, readiness,
  health-check flags and graceful shutdown as they are.
- `platform/config`: drop sections for legal, geocoding, catalog and any
  domain-specific setting; keep app, HTTP, DB, Redis, JWT, mail, rate limit,
  Sentry, trusted proxies, jobs, log.
- `platform/database/gen`: regenerated from the reduced queries.
- `platform/httpx`, `middleware`, `ratelimit`, `jobs`, `mail`, `metrics`,
  `errortracking`, `health`, `logger`: copy; remove domain-specific identifiers
  from tests and comments.
- Old template packages `platform/cache`, `platform/authz`, `pkg/apperror`,
  `internal/article`, `cmd/seed` are deleted.

### Auth and user

- Take Garagey's `internal/auth` (domain, app/usecase, app/presenter, adapters,
  handler, input, dto, routes, middleware, jobs, worker, ratelimits) and
  `internal/user`.
- Remove legal acceptance from registration and the `legalapi` dependency from
  `userapi`.
- Remove phone from user, registration, profile and OpenAPI.
- Keep: first and last name, email, locale, role, password change, password
  reset (token table, email, reset URL from `APP_PUBLIC_URL`), account deletion.
- Account deletion keeps Garagey's `AccountDeletionModules` shape: a struct with
  one typed field per participating module (veto, in-transaction cleanup,
  post-commit publish), empty in the template. No generic interface.
  `docs/EXTENDING.md` shows how a module adds its field and call.
- Dropped from Garagey's auth/user: business mode (`business_enabled`, its
  endpoint, `RequireBusinessMode`) and `is_verified` with every read of it.
  `is_active` stays: Garagey's user queries filter on it.
  `role` stays `user`/`admin` with no promotion endpoint. *(builder's call)*
- Jobs kept: password reset request (worker), refresh token purge (scheduler),
  welcome and password-changed emails.

### Streaming

A project should be able to write a streaming handler without touching the
platform, middleware, server or proxy config:

- `platform/httpx` gains an SSE writer: sets the event-stream headers, writes
  events and flushes after each, stops when the request context ends, sends a
  periodic keep-alive comment.
- Routes can opt out of the global request timeout (`middleware.Timeout`) and
  the server write deadline is cleared per streaming response
  (`http.ResponseController`), so the global `HTTP_WRITE_TIMEOUT` stays for
  everything else. Streaming routes get their own maximum duration from config.
- Caddy (production) flushes immediately for streamed responses; the Vite dev
  proxy passes them through unbuffered.
- Frontend `shared/api` gains a fetch-based stream reader that sends the bearer
  token, refreshes it once on `invalid_token` the same way `httpClient` does,
  parses SSE events, and aborts on unmount via `AbortSignal`. `EventSource` is
  not used because it cannot send the token.
- No production route uses it in the template. It is covered by unit tests
  (writer, timeout exemption, frontend reader) and an integration test against a
  test-only route, and `docs/EXTENDING.md` shows a full example.

### Migrations

The template has no live data, so the migration history is squashed into a fresh
set describing the final schema for: `users` (including locale, role,
deletion fields), `refresh_tokens`, `password_reset_tokens`. Numbering restarts
at `00001`.

### Emails

`notifications/templates/{en,ru}`: `common.tmpl`, `welcome.tmpl`,
`password_reset.tmpl`, `password_changed.tmpl`, plus `layout.html`/`layout.txt`.
The locale-completeness check stays.

## Frontend

### Layout

```text
frontend/src/
  app/        index, create-session, session-data-provider, error-tracking,
              stale-build-reload, error-boundary, routes (+ with-auth),
              layout/ (app-shell, account-menu, language-switcher, brand)
  pages/      home, login, register, password-reset, profile, not-found
  features/   authenticate
  entities/   session
  shared/     api (http-client, api-error, error-keys, query-client, viewer,
              schema.d.ts), config (i18n, theme), constants/appRoutes,
              hooks (use-error-notice, use-debounced, use-route-id),
              lib (error-text, navigation, contrast), ui (form-card,
              shell-baseline)
```

- Take these from Garagey and strip domain: routes, menu entries, translation
  keys, theme tokens tied to the garage look.
- `home` is a protected placeholder page that greets the signed-in user; it is
  where a project starts its own screens. Anonymous visitors on `/` go to login.
  No footer. Russian copy uses «вы». *(builder's call)*
- One shell (`AppShell`): header with brand, account menu and language switcher;
  phone layout under `sm`. No workspace shell.
- One theme in `shared/config/theme/` built on Garagey's token structure
  (`surface.*`, `attention`, typography `eyebrow`/`data`, Paper variants
  `section`/`tile`), neutral palette, system font stack (no font packages).
  The WCAG contrast test is kept.
- Kept from Garagey's rules: only `entities/*/api` imports `httpClient`;
  `privateKey(viewerId, …)` and `clearSessionData`; no retry/no refetch on focus;
  MobX only for `SessionService`; one message per failure.
- Dropped dependencies: fonts, leaflet/react-leaflet, motion.
- Old template code (`shared/services/*`, root service, CRUD/pagination
  services, `with-auth` HOC, users page) is deleted.

### Tests

- Logic: `http-client`, `auth-refresh`, `session`, `query-client`,
  `navigation`, `translations`, `theme`, `user-locale`, `account-deletion`.
- Screens: `render-with-app` harness, routes, registration form, shell.

## Infrastructure

- Root `docker-compose.yml`: db, redis, mailpit, migrate, api, worker,
  scheduler, frontend. Host ports overridable via root `.env`. No catalog job.
- `docker-compose.prod.yml` + `frontend/Caddyfile` + production frontend image +
  Postgres daily backup, as in Garagey, without the catalog job.
- `backend/Dockerfile` with targets for api, worker, scheduler, migrate
  (distroless, self health-check). `frontend/Dockerfile` with dev and prod
  targets.
- GitHub Actions: backend (lint, unit with race, integration, govulncheck),
  frontend (format/lint/typecheck, test, build, OpenAPI drift), release (build
  on PR, publish api/worker/scheduler/migrate/frontend images to GHCR on
  version tags only, so pushes to the template's `main` publish nothing).
  Dependabot kept. The extra `backend/docker-compose.yml` is removed.
  *(builder's call)*
- Root `Makefile` as in Garagey, minus catalog targets, plus `rename`.

### Rename command

`make rename MODULE=github.com/acme/app NAME=app` runs `scripts/rename.sh`,
which rewrites the Go module path in every `.go` file, `go.mod` and `sqlc.yaml`,
the project name in `package.json`, compose project and database names, image
names in the release workflow and prod compose, and titles in README and
`index.html`; then runs `go mod tidy`. It refuses to run on a dirty work tree.

## Documentation

- `CLAUDE.md`: entry point that points to `AGENTS.md` and the guides (as in
  Garagey).
- `AGENTS.md`: stack, engineering direction, runtime layout, architecture,
  before/after changes, collaboration — Garagey's text without domain.
- `docs/BACKEND.md`, `docs/FRONTEND.md`: Garagey's guides minus domain sections
  (booking emails, point/Today/booking desk, two looks, car UI, «ты/вы»).
- `docs/ARCHITECTURE.md`: short overview of the modular monolith, processes,
  FSD and the OpenAPI contract.
- `docs/EXTENDING.md` (new): recipes, each a short sequence of steps with the
  files to touch:
  - a business module (`internal/{module}` with `{module}api`, migration,
    queries, OpenAPI, frontend entity/feature/page, arch test expectations);
  - a platform capability with config-selected providers (interface in
    `platform/<capability>`, providers, config, thin module; LLM, payments,
    geocoding as examples);
  - an external integration (adapter in the module, webhook route, job);
  - background and periodic jobs; one-off tasks with a deduplicating task ID;
  - an email;
  - joining account deletion;
  - a rate limit policy;
  - streaming responses (SSE) from a handler to the UI;
  - multi-tenancy (organizations and memberships) as a business module.
- `docs/DEPLOY.md`: Garagey's VPS + compose + Caddy guide, without domain.
- `docs/OPENSPEC.md` + `openspec/config.yaml`: Garagey's workflow for larger
  changes, with an empty `changes/` folder and prose in English.
- `README.md`: what the template is, quick start, rename, links to the docs.
- `LICENSE`: MIT.
- Not carried over: personal agent commands (`.claude/commands/*`),
  `.claude/settings.local.json`. This spec and its plan live in
  `docs/superpowers/` while the rebuild is in progress and are removed in the
  final stage, so the template ships without them. *(builder's call)*

## Verification

- `go test ./...` (including `internal/arch`), integration suite, golangci-lint,
  govulncheck.
- `npm run check`, `npm test`, `npm run build`, `npm run gen:api` with no diff.
- `make up` from a clean clone; manual pass: register → welcome email in Mailpit
  → logout → login → profile edit → password change → password reset via
  Mailpit link → account deletion. Worker and scheduler healthy.
- A streamed response through Caddy and the Vite proxy arrives event by event
  (test-only route), and a non-streaming route still times out as configured.
- Grep gate over the repository for Garagey leftovers: `garagey`, `booking`,
  `point`, `garage`, `vehicle`, `organization`, `legal`, `catalog`, `workspace`,
  `phone`, `CLIENT_THEME`, `BUSINESS_THEME`. Every hit reviewed.
- `make rename` on a throwaway clone, then all backend and frontend checks pass.

## Left to the builder

- Exact neutral palette and brand mark of the single theme, within the token
  structure and contrast test.
- Wording of the home placeholder and recipes, following Garagey's doc style.
- Which Garagey tests carry over unchanged versus trimmed, as long as every kept
  behavior stays covered.
- Order of work, split into stages: backend platform → auth/user → frontend →
  infrastructure/CI → docs → verification.
