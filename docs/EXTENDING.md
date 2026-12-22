# Extending the template

The template ships with authentication and nothing else that has business
meaning. Everything a project adds goes through one of the recipes below. Each
names the files to touch; [BACKEND.md](BACKEND.md) and
[FRONTEND.md](FRONTEND.md) hold the rules they follow.

- [Add a business module](#add-a-business-module)
- [Add a platform capability with providers](#add-a-platform-capability-with-providers) (LLM, payments, geocoding, storage)
- [Add an external integration](#add-an-external-integration) (webhooks, third-party APIs)
- [Run work in the background](#run-work-in-the-background)
- [Send an email](#send-an-email)
- [Join account deletion](#join-account-deletion)
- [Limit an expensive route](#limit-an-expensive-route)
- [Stream a response](#stream-a-response)
- [Add organizations and memberships](#add-organizations-and-memberships)

## Add a business module

A module is a bounded context: `projects`, `invoices`, `conversations`.

1. **Schema.** `make backend-migrate-create name=projects`, write the table in
   the new file under `backend/db/migrations/`. Reference `users (id)` for
   ownership.
2. **Queries.** `backend/db/queries/projects.sql`, then `make backend-sqlc`.
3. **Module** in `backend/internal/projects/`:

   ```text
   projectsapi/      DTOs other modules may import (ToResponse, Permissions)
   domain/           the model and pure rules: policy.go, decisions
   app/              module.go (facade), commands.go, queries.go;
                     usecase/ when a scenario coordinates several steps
   adapters/         store.go: SQL through gen, maps rows to domain types
   dto.go input.go handler.go routes.go
   ```

   Start with `app/commands.go` and `app/queries.go`; add `usecase/` only when
   a scenario needs authorization facts, several writes or other modules.
   `internal/auth` is the reference for every layer.
4. **Authorization.** Load the facts in the app layer, decide in `domain`
   (`domain.CanEdit(actor, project)`), and return `permissions` in responses so
   the UI shows only allowed actions.
5. **Wiring.** Build the module in `NewServer` (`internal/app/server.go`) and
   register its routes on a subgroup of `api`
   (`projectsHandler.RegisterRoutes(api.Group("/v1/projects"), requireAuth)`).
   Business routes live under `/api/v1`; authentication stays at `/api/auth`.
6. **Contract.** Add paths and schemas to `backend/api/openapi.yaml` and a call
   per response shape to `test/integration/openapi_test.go`.
7. **Tests.** Domain rules as unit tests, SQL and HTTP in
   `backend/test/integration/`. Add the new tables to
   `test/testsupport/db.go` so each test starts clean. `go test ./internal/arch`
   checks the boundaries.
8. **Frontend.** `npm run gen:api` in the frontend container, then:
   - `entities/project/api/` — `queryOptions`, query and mutation hooks over
     `httpClient`, keys through `privateKey(viewerId, "projects", ...)`;
   - `entities/project/ui/` — views of one project; `index.ts` exports;
   - `features/<action>/` when an action is reused across pages;
   - `pages/projects/` and a route in `app/routes/index.tsx` wrapped in
     `withAuth`, plus an entry in `app/layout/app-layout/navigation.ts`;
   - translations in both `en.ts` and `ru.ts`.

## Add a platform capability with providers

For something with interchangeable vendors: an LLM, payments, file storage,
geocoding, SMS. The platform owns the mechanism; a thin module owns how the
product uses it.

1. **Port** in `backend/internal/platform/<capability>/<capability>.go`: the
   smallest interface the product needs, in its own types.

   ```go
   package llm

   type Message struct{ Role, Content string }

   type Client interface {
       Complete(ctx context.Context, messages []Message) (string, error)
       // Stream calls onChunk for each part of the answer until it ends or ctx
       // is cancelled.
       Stream(ctx context.Context, messages []Message, onChunk func(text string)) error
   }
   ```

2. **Providers** next to it, one file each (`anthropic.go`, `openai.go`), plus
   `fake.go` for tests and development. Each has its own timeout and maps the
   vendor's errors to `apperror` (a 429 from the vendor is a 503 for us, not a
   500 that pages someone).
3. **Config.** A section in `platform/config` (`LLM_PROVIDER`, `LLM_API_KEY`,
   `LLM_MODEL`, `LLM_TIMEOUT`), validated in `validate()`: production refuses a
   missing key. Document every variable in `backend/.env.example`.
4. **Selection.** `llm.New(cfg.LLM) (llm.Client, error)` picks the provider by
   name; the composition root calls it once per process.
5. **Product module.** `internal/assistant/` consumes the port through a
   narrow interface of its own, counts usage per user, and owns prompts and
   history. Modules never import a vendor SDK.
6. **Limits.** Give the routes a [rate limit policy](#limit-an-expensive-route)
   keyed by identity; vendor calls cost money.
7. **Slow work** (embeddings, document parsing, long generations without a
   waiting user) goes to the [worker](#run-work-in-the-background).

## Add an external integration

A third party that calls us (webhooks) or that we call (sync, import).

1. **Adapter** in the owning module, `adapters/<vendor>.go`, behind a port the
   app layer declares. Keep vendor payloads out of `domain`.
2. **Webhook route** in the module's `routes.go`, registered on `api` without
   `requireAuth`. Verify the signature before reading the body as data, answer
   fast, and enqueue the work: the vendor retries on timeouts.
3. **Idempotency.** Vendors deliver twice. Store the event id with a unique
   constraint, or enqueue with `asynq.TaskID("<vendor>-event:<id>")` (see
   [one-off tasks](#run-work-in-the-background)).
4. **Outbound calls** run in the worker with a timeout and `asynq.MaxRetry`.
   Log at Warn while retries remain; the last failure logs at Error and reaches
   Sentry.
5. **Secrets** go to config and `.env.example`, never to code.

## Run work in the background

- **A job.** In the module's `jobs.go`: a task name, a payload struct, an
  enqueuer used by the API, and `RegisterJobHandlers(worker, ...)`. Wire the
  handler in `RegisterJobHandlers` in `internal/app/worker.go`. Return
  `asynq.SkipRetry` for input that will never succeed. `internal/auth/jobs.go`
  is the example.
- **A periodic task.** `RegisterPeriodicJobs(scheduler)` in the module's
  `jobs.go`, called from `internal/app/scheduler.go`. Keep the handler
  idempotent; one scheduler replica means no deduplication tricks
  (see [BACKEND.md](BACKEND.md#runtime)).
- **A one-off task** that must never repeat (one email per event): a fixed
  `asynq.TaskID`, `asynq.Retention` long enough to cover the producer's retries,
  and `asynq.ErrTaskIDConflict` treated as success.
- Rebuild `worker` (and `scheduler`) after changing handlers:
  `docker compose up --build -d worker scheduler`.

## Send an email

1. Add `templates/en/<name>.tmpl` and `templates/ru/<name>.tmpl` in
   `backend/internal/notifications/` with `subject`, `body` and optionally
   `action` and `outro` blocks. Plain text only; the layout adds the markup.
2. A render function and a job in `internal/notifications`, like
   `welcome.go` and the welcome task in `jobs.go`.
3. The producing module declares a `Notifier` port; `notifications.Enqueuer`
   implements it.
4. Check it in Mailpit (`http://localhost:8025`). Start-up fails if a locale is
   missing the template.

## Join account deletion

A module that stores user data takes part in `DELETE /api/auth/me`.

1. In `projectsapi`, declare what the deletion needs:

   ```go
   type AccountDeletion interface {
       DeleteUserProjects(ctx context.Context, tx database.Tx, userID int64) error
   }
   ```

   Run its SQL on `tx.Queries()` so it commits with the rest of the deletion.
2. Add a field to `usecase.AccountDeletionModules`
   (`internal/auth/app/usecase/delete_account.go`) and call it before
   `account.EraseIdentity`. A module may also refuse (return an `apperror`
   conflict) or publish after commit.
3. Pass the module in `AccountDeletion` in `NewServer`.
4. Writes that create user-owned rows call `database.RequireActiveUser(ctx, q, userID)`
   in the same transaction, so they cannot race a deletion.

## Limit an expensive route

1. Declare a `ratelimit.Policy` in the module's `ratelimits.go`
   (`internal/auth/ratelimits.go` is the example).
2. Attach it in `routes.go`: `r.POST("/answers", limit(answerPolicy), h.Answer)`.
3. Behind `requireAuth`, set `KeyBy: ratelimit.ByIdentity` so the allowance
   is per user. The global backstop still applies.

## Stream a response

Server-sent events for answers that arrive in parts.

**Backend.** Register the route on `streamAPI`: it has the stream timeout
instead of the request timeout and ends open streams when the server shuts
down. `httpx.Stream` runs your producer in its own goroutine with the request's
context and writes what it sends:

```go
func (h *Handler) Answer(c *gin.Context) {
    command, err := decodeAnswerCommand(c)
    if err != nil {
        httpx.WriteError(c, h.logger, err) // before the stream starts: a normal error
        return
    }
    _ = httpx.Stream(c, h.stream.KeepAlive, h.stream.MaxDuration, func(ctx context.Context, send httpx.Send) error {
        return h.mod.Answer(ctx, command, func(text string) {
            send(httpx.Event{Name: "chunk", Data: text})
        })
    })
}
```

- The producer uses only the `ctx` it is given, never `c`: Gin reuses the
  context object for another request once the handler returns.
- `send` returns false once the client has left; long loops stop on it or on
  `ctx.Done()`. Nothing is left running after a disconnect.
- An error the producer returns becomes an `error` event (5xx ones are logged
  and reach Sentry). A stream cut by `HTTP_STREAM_MAX_DURATION` simply ends, so
  send a final `done` event when the client must tell a complete answer from
  a cut one.
- Pass `cfg.HTTP.StreamKeepAlive` and `cfg.HTTP.StreamMaxDuration` to the
  handler. `GET /api/dev/stream` in `internal/app/server.go` is a running
  example. Add the path to the OpenAPI spec with `text/event-stream` as the
  response type.

**Frontend.** Wrap the stream in the entity's `api/` folder and abort it when
the component goes away. Stream failures are not shown by the HTTP client, so
the caller shows them:

```ts
// entities/assistant/api/answer.ts
export const streamAnswer = (question: string, signal: AbortSignal, onChunk: (text: string) => void) =>
  streamEvents("/v1/assistant/answers", {
    method: "POST",
    body: { question },
    signal,
    onEvent: (event) => {
      if (event.name === "chunk") onChunk(event.data as string);
    }
  });

// in a component
const noticeError = useErrorNotice();
useEffect(() => {
  const controller = new AbortController();
  streamAnswer(question, controller.signal, (text) => setAnswer((previous) => previous + text)).catch((error) =>
    noticeError(error, "assistant_answerFailed")
  );
  return () => controller.abort();
}, [question, noticeError]);
```

## Add organizations and memberships

For a SaaS where data belongs to a team rather than a person.

1. A `organizations` module: `organizations` and `organization_members`
   (`user_id`, `organization_id`, `role`) with a unique pair constraint.
2. Every tenant-owned table gets `organization_id` with a foreign key and an
   index; every query filters by it. Never trust an organization id from the
   client without checking membership in the app layer.
3. Resolve the actor's role once per request in the use case
   (`organizationsapi.Membership(ctx, organizationID, userID)`) and decide in a
   domain policy.
4. Account deletion: refuse while the user is the last owner, remove
   memberships otherwise.
5. Frontend: an `entities/organization` slice, the current organization in the
   URL (`/organizations/:organizationId/...`), and its id in every query key.
