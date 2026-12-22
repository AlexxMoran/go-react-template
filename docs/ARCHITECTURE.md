# Architecture

A short map of the system. The rules live in [AGENTS.md](../AGENTS.md),
[BACKEND.md](BACKEND.md) and [FRONTEND.md](FRONTEND.md); the recipes for
growing it in [EXTENDING.md](EXTENDING.md).

## Processes

```
browser ──► frontend (Vite in dev, Caddy in prod) ──/api──► api ──► PostgreSQL
                                                             │ └──► Redis (rate limits, job queue)
                                                             └── enqueues jobs
                                          worker ◄── Redis ──► scheduler
                                            └──► PostgreSQL, SMTP
```

| Process | Entry point | Does | Never does |
| --- | --- | --- | --- |
| `api` | `cmd/api` | HTTP, enqueues jobs | runs job handlers |
| `worker` | `cmd/worker` | runs job handlers; scales out | owns schedules |
| `scheduler` | `cmd/scheduler` | enqueues periodic tasks; one replica | handles jobs |
| `migrate` | `cmd/migrate` | applies embedded migrations, exits | |

Each serves `/health`, `/health/live` and `/health/ready`; the images are
distroless and probe themselves (`api -health-check`).

## Backend: modular monolith

```
internal/
  app/            composition root: wires modules into the three processes
  platform/       shared mechanisms with no business meaning
                  (config, database, httpx, middleware, ratelimit, jobs, mail,
                   errortracking, health, metrics, logger)
  apperror/       the application error type
  authz/          Actor, roles, Authorize
  auth/           authentication module (domain / app / adapters / transport)
  user/           users store; userapi is its published contract
  notifications/  emails: templates per locale, sent by the worker
  arch/           tests that enforce the boundaries below
```

- A module talks to another only through its `<module>api` package.
- `domain` is pure: no Gin, HTTP, pgx or generated SQL.
- Authentication is middleware that puts an `authz.Actor` in the context;
  authorization happens in application code against domain policy.
- SQL is written by hand in `db/queries`, typed by sqlc; the schema is goose
  migrations in `db/migrations`.

## Frontend: Feature-Sliced Design

```
src/app → pages → features → entities → shared
```

Each layer imports only the ones to its right; ESLint enforces it. Server data
is TanStack Query in `entities/*/api`; the session is the one MobX object.
Types for the API come from the OpenAPI spec.

## Contract

`backend/api/openapi.yaml` is written by hand and is the source of truth. The
backend serves it at `/docs`, an integration test validates real responses
against it, and the frontend generates `schema.d.ts` from it. CI fails when
either side drifts.

## Requests in flight

- Access tokens are short-lived JWTs kept in memory; refresh tokens rotate and
  live in an httpOnly cookie scoped to `/api/auth`.
- The browser only talks to its own origin (Vite proxy in dev, Caddy in prod),
  so there is no CORS and the cookie just works.
- Rate limits are counted in Redis so replicas share one allowance.
- Every Error-level log record goes to Sentry when a DSN is set.
