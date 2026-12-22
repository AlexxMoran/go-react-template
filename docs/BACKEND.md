# Backend Guide

Read this with [AGENTS.md](../AGENTS.md) before backend changes. Shared
engineering principles and the stack are defined there.

## Commands

Run Go tooling on the host from the repository root (integration tests need Docker):

```bash
make backend-test
make backend-test-integration
make backend-sqlc
make backend-migrate-up
```

Inside `backend/`, use the same targets without the `backend-` prefix.

## Runtime

Run the application through Docker Compose as described in `AGENTS.md`.
The `api` and `worker` services use prebuilt binaries without hot reload. After
changing Go source, rebuild before verifying running-app behavior:

```bash
docker compose up --build -d api
```

After changing job handlers or anything the worker wires, rebuild the worker
too:

```bash
docker compose up --build -d worker
```

Jobs are split across three processes. `cmd/api` only enqueues. `cmd/worker`
consumes, scales to as many replicas as you need, and owns no schedule.
`cmd/scheduler` owns every periodic task and **must run as a single replica** —
asynq coordinates nothing between schedulers, so a second one simply doubles
every tick.

Register a handler in `RegisterJobHandlers` of the owning module (wired up in
`RegisterJobHandlers` in `internal/app/worker.go`), and a schedule in its
`RegisterPeriodicJobs` (wired up in `internal/app/scheduler.go`).

Do not reach for `asynq.Unique` or a fixed `asynq.TaskID` to deduplicate ticks.
`Unique` drops its lock as soon as the task completes, and a fixed `TaskID` is
worse: a failed run keeps that key in retry and then archived state, where it
blocks every later enqueue for up to 90 days. A single scheduler needs neither.
Keep periodic handlers idempotent regardless.

The exception is a one-off task whose ID names exactly one piece of work that
must never repeat, such as an email per event and recipient
(`invoice-email:<invoice_id>`). Set `asynq.Retention` long enough to
cover every retry of the task that enqueues it and treat
`asynq.ErrTaskIDConflict` as success. A failed run blocking its own key is then
the point: that is the duplicate to refuse.

All three processes serve `/health`, `/health/live` and `/health/ready`: the API
on `HTTP_PORT`, the worker on `WORKER_HTTP_PORT` (3001), the scheduler on
`SCHEDULER_HTTP_PORT` (3002). The routes are
declared once in `internal/app/readiness.go`; register new ones there rather
than spelling the path out again. Both images are distroless, so each container
healthcheck is the binary probing itself (`api -health-check`,
`worker -health-check`, `scheduler -health-check`).

## Error Tracking

Every log record at Error level is also reported to Sentry when `SENTRY_DSN` is
set (`internal/platform/errortracking`, installed in `loadConfigAndLogger`).
Modules never call Sentry: a failure is reported because it is logged as an
error, so log at Error only what someone has to act on and use Warn for the
rest. A noisy Error record is fixed by lowering its level, not by filtering it
in the tracker.

The same error is sent at most once a minute, and a process sends at most 60
events an hour. An error is identified by the message, the `event`, `route`,
`error.code` and `task` attributes and the first line of `error.message` (or
`error`, or `panic`) with digits and UUIDs replaced. Keep the message constant
and put what varies in `error.message`. `user_id` becomes the reported user;
email addresses and phone numbers are masked in the report and kept in stdout.
A process that stops on an error logs it as `process stopped` first.
`httpx.WriteError` logs every 5xx as an error, except a request whose client
disconnected: its context is cancelled, nothing is broken, and it is logged as
a warning. Expected overload is answered with a 4xx (for example 429), not a
5xx, so it never reaches the tracker. The worker logs every failed task attempt: Warn while
retries remain, Error on the last attempt or on `asynq.SkipRetry`.

## Emails

Email wording lives in `internal/notifications/templates/`, one file per email
and locale (`ru/password_reset.tmpl`, `en/welcome.tmpl`). A file defines
`subject`, `body` and optionally `action` (button label) and `outro` as plain
text: a blank line starts a paragraph. Shared blocks such as the greeting are in
`<locale>/common.tmpl`. `layout.html` and `layout.txt`
turn the same paragraphs into the HTML and text parts, so templates never
contain markup and user data is escaped in one place.

Go code only prepares data, such as dates already formatted for the recipient. To add
an email, add its file to every locale and call `renderEmail` with its name;
start-up and tests fail if a locale is missing one. Check the result in Mailpit.

## Streaming

A route that streams server-sent events (an LLM answer, progress of a long job)
is registered on `streamAPI`, not `api`. Both groups share rate limiting and
authentication; `streamAPI` swaps `HTTP_REQUEST_TIMEOUT` for
`HTTP_STREAM_MAX_DURATION`. A module that streams receives a subgroup of it in
its `RegisterRoutes`.

`httpx.Stream(c, keepAlive, maxDuration, produce)` is the only writer of such
a response. It runs `produce(ctx, send)` in its own goroutine with the
request's context, writes and flushes each event it sends, sends keep-alive
comments while idle, lifts the server write deadline for this response only,
and returns when the producer returns or the client leaves. The producer uses
only that `ctx`, never the `gin.Context`, which Gin reuses once the handler
returns; `send` returns false once the client has gone. An error the producer
returns is sent as an `error` event; 5xx ones are logged like `WriteError`
does. Stream routes end when the server begins shutting down
(`middleware.EndOnShutdown`), so a deploy does not wait for open streams.
`GET /api/dev/stream` (development only) shows the whole pattern in
`internal/app/server.go`. Caddy proxies `/api` with `flush_interval -1`, so
events reach the browser one by one. See
[EXTENDING.md](EXTENDING.md#stream-a-response).

## Module Shape

Use the relevant parts of the existing module layout:

```text
internal/{module}/
  {module}api/
  domain/
  app/
    usecase/       # optional: complex application scenarios
      result/       # optional: typed outputs shared by those scenarios
    presenter/     # optional: API response composition
  adapters/
  dto.go
  input.go          # optional: HTTP request -> typed input or command
  handler.go
  routes.go
```

Responsibilities:

- `handler.go`: HTTP decode, extraction of authenticated input, use
  case/presenter calls, HTTP status and response envelope.
- `input.go`: optional HTTP-to-command conversion, including the actor.
- `app/commands.go`, `app/queries.go`: simple local writes and reads.
- `app/usecase/`: optional complex business scenarios: application validation,
  resource authorization, domain policy application, orchestration and
  transaction boundaries.
- `app/usecase/result/`: optional outputs with computed facts and permissions,
  independent of HTTP DTOs and JSON.
- `app/presenter/`: optional read-model and API response composition:
  batching, localization and reuse of existing `*api.ToResponse` mappers.
- `app/module.go`: facade and assembly of application components and ports.
- `domain/`: pure model, policy, decisions.
- `adapters/`: database/cache implementations behind app ports.
- `{module}api/`: published DTO contract for other modules.

Simple operations stay in `app/commands.go` or `app/queries.go`. A scenario
coordinating modules, policy decisions and writes belongs in `app/usecase`.
Keep transaction scope visible there and SQL execution in adapters. Extract
pure rules into `domain` and response composition into a presenter when needed.
Use narrow dependency interfaces; add result types and subpackages only when
they make the scenario clearer.

## Boundaries

- Other modules may import only a module's `*api` package.
- `domain` must not import Gin, HTTP, pgx, sqlc generated code, or platform I/O.
- Authentication belongs to middleware; it places an `authz.Actor` in the
  request context.
- Resource authorization belongs to application code: the scenario loads access
  facts and applies a pure domain policy. Handlers only pass the explicit actor.
- A presenter must not make authorization decisions or execute mutations.
- Request DTOs validate JSON shape only; reusable field and business validation
  belongs to application/domain code so non-HTTP callers cannot bypass it.
- Gin stays in `handler.go`, `input.go`, `routes.go`, server wiring, `platform/httpx`, and middleware.
- asynq stays in `platform/jobs` or module-level `jobs.go`.

For dependency or package changes, include `internal/arch` tests in verification.
Use domain/use-case tests for rules and integration tests for SQL, transactions
and HTTP contracts; import checks alone do not verify behavior.

## Rate Limiting

Everything about it lives in `platform/ratelimit`: `policy.go` describes an
allowance, `limiter.go` keeps the counters in Redis, `middleware.go` adapts it to
Gin. The package owns its own middleware rather than placing it in
`platform/middleware`, the same way `platform/metrics` does, because the policy,
the algorithm and the transport adapter only make sense together.

Two layers are meant to share the work, and it helps to know which is which:

| | handles | why there |
|---|---|---|
| Cloudflare | volumetric floods on a path | cheapest place to drop junk; one rule on the free plan |
| This service | a policy per route, counting per user, traffic that reaches the origin directly | the edge cannot see users, and cannot see requests that bypass it |

`RATE_LIMIT_*` is the backstop applied to every route under `/api`. A route that
is expensive or worth guessing at declares its own `ratelimit.Policy` and
attaches it explicitly. A module keeps its policies in its own `ratelimits.go`,
the same split as `jobs.go`: the platform owns the mechanism, the module owns
what it asks of it. They do not belong in `platform/ratelimit`, which would make
shared infrastructure name the endpoints of every module that uses it. Each policy
keeps its own buckets. Both the backstop and a route policy apply: skipping the
backstop would need a registry of paths or a reliance on registration order,
neither of which is worth one saved round trip on endpoints this rare.
`RATE_LIMIT_ENABLED` switches off the backstop only; a policy pinned to a route
is a deliberate guard and stays on.

Counters live in Redis so replicas share one allowance. A policy keys on the
client address by default, and the backstop is no exception: it runs ahead of
authentication, so that a request rejected for a bad token is still counted, and
so that a caller holding several accounts cannot multiply its allowance.
`ratelimit.ByIdentity` keys on the authenticated user and belongs only on routes
behind `requireAuth`, where the caller no longer chooses which identity to
present.

An address is only the real client once the hops in front are described.
`TRUSTED_PROXIES` lists them by CIDR; behind Cloudflare set
`TRUSTED_PLATFORM=CF-Connecting-IP` instead. Gin trusts that header without
checking who sent it, so **the origin has to be unreachable except through the
CDN** — a firewall on Cloudflare's ranges, or a tunnel. Leave both unset and
every caller lands in one bucket.

A refused request carries `Retry-After`. An unreachable limiter fails open and
pauses its checks briefly rather than paying the timeout on every request.

## Data and Performance

Bound growing lists, batch related reads and avoid database calls per result.
Keep writes that must succeed together in one transaction, and enforce
concurrent-write invariants with database constraints, locks or version checks.
Inspect query plans or measure the affected path before adding caches or
speculative optimizations.

## Account Deletion

`DELETE /api/auth/me` runs in one transaction that locks the user row.
`usecase.AccountDeletionModules` has one field per module that owns user data;
each is called inside that transaction (to refuse, clean up or anonymize) and
may publish after commit. A write that creates data for a user takes
`database.RequireActiveUser` first, so it either finishes before a deletion or
fails after it. See [EXTENDING.md](EXTENDING.md#join-account-deletion).

## Database Changes

For schema changes:

1. Add goose migration in `backend/db/migrations`.
2. Add or update sqlc queries in `backend/db/queries`.
3. Run `make backend-sqlc`.
4. Update adapters to map generated rows to domain/app types.
5. Update `backend/api/openapi.yaml` when the HTTP contract changes.
6. Add focused unit or integration tests.

## HTTP Contract

- Keep OpenAPI as the source of truth.
- Use existing response envelopes from `platform/httpx`.
- Keep backend errors in the existing application error shape.
- Surface permissions in list/detail responses when UI actions depend on policy.
