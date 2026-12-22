# Template Rebuild Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rebuild go-react-template as a domain-free skeleton on Garagey's production-tested backend platform, auth module, strict-FSD frontend, deployment and agent docs, with streaming (SSE) ready in the platform.

**Architecture:** Copy packages from Garagey (`~/Desktop/Workspace/-garagey` at `e5ed671`, called **G** below) into the template (`~/Desktop/Workspace/go-react-template`, called **T**), strip every domain reference, replace the old template code. New code is only: the streaming support (backend + frontend), the squashed migrations, the neutral theme, the rename script, and the docs that differ from G.

**Tech Stack:** Go 1.26 (toolchain go1.26.11), Gin, pgx/v5, sqlc, goose, asynq, go-redis, sentry-go, testcontainers; React 19, TypeScript 5.9, Vite 7, Vitest, MUI 7, TanStack Query, MobX (session only), Formik/Yup, i18next, Phosphor icons.

**Spec:** `docs/superpowers/specs/2026-12-22-template-rebuild-design.md`

## Global Constraints

- Go module path stays `github.com/yourorg/goapp`; every import copied from G is rewritten from `github.com/AlexxMoran/garagey` to it.
- Library versions are G's versions (`backend/go.mod`, `frontend/package.json` in G); add no dependency G does not have.
- Dropped frontend dependencies: all `@fontsource*`, `leaflet`, `react-leaflet`, `@types/leaflet`, `motion`.
- Nothing from G's domain survives: bookings, points, garage, cars, vehicles, organizations, legal, catalogs, workspace, phone, geocoding, text search, timezone, `CLIENT_THEME`, `BUSINESS_THEME`, «ты/вы» rules.
- Russian UI copy uses «вы». Docs, OpenSpec prose and comments are English.
- No speculative abstractions: no cache layer, no LLM interface, no plugin registry, no generic account-deletion interface.
- Comments are rare and explain non-obvious reasons only (G's style).
- Names are fully spelled out (`organization`, never `org`).
- Work on `main` in T; one commit per task; commit messages are plain English sentences, no co-author lines.
- Frontend commands run in the frontend container (`docker compose exec frontend …`) once Task 7 exists; before that, run them on the host with Node 22.

## Review Focus

1. A client disconnecting mid-stream → the producer sees a cancelled context and stops, `httpx.Stream` returns, the log level is Warn, not Error (Task 3: `TestStreamStopsWhenClientLeaves`).
2. An expired access token when a stream opens → the frontend refreshes once and reopens the stream; a second 401 ends the session (Task 6: `stream retries once after invalid_token`).
3. Two requests failing with `invalid_token` at the same moment → one refresh request, both retried (carried from G: `auth-refresh.test.mjs` "parallel refreshes share one request…"; Task 4).
4. Re-registering with the email of a deleted account → succeeds, because deletion anonymizes the email (Task 2: `TestAuth_DeletedAccountEmailCanRegisterAgain`).
5. `make rename` given a module path with dots and slashes (`github.com/acme-co/my.app`) → every file rewritten correctly, nothing half-replaced (Task 9: rename check on a throwaway clone with that exact path).

---

### Task 1: Backend shared kernel and platform

Replace T's platform with G's. At the end of this task the new packages build and pass their own tests; the rest of T's backend (old `app`, `auth`, `article`) is allowed to be broken until Task 2.

**Files:**
- Copy from G (rewrite imports): `backend/internal/apperror/`, `backend/internal/authz/`, `backend/internal/arch/`, `backend/internal/platform/{config,database,errortracking,health,httpx,jobs,logger,mail,metrics,middleware,ratelimit}/` (excluding `database/gen/`)
- Delete in T: `backend/pkg/`, `backend/internal/platform/authz/`, `backend/internal/platform/cache/`, `backend/coverage.out`, `backend/bin/`
- Modify: `backend/go.mod`, `backend/go.sum` (G's requirements and toolchain, T's module path), `backend/.golangci.yml` (take G's)

**Interfaces:**
- Produces: G's exported APIs unchanged, e.g. `apperror.As(err) (*AppError, bool)`, `httpx.WriteError(c *gin.Context, logger *slog.Logger, err error)`, `middleware.Timeout(d time.Duration) gin.HandlerFunc`, `config.Load() (config.Config, error)`, `jobs.Worker`, `jobs.Scheduler`, `ratelimit.Policy`.

- [ ] **Step 1: Copy the packages listed above from G and rewrite the module path in them**

- [ ] **Step 2: Strip `platform/config`**

Remove `LegalConfig`, `GeocodingConfig`, their fields on `Config`, their `Load` and `validate` branches and their tests. Keep App, HTTP, DB, Redis, JWT, Cookie, CORS, Mail/SMTP, RateLimit, TrustedProxies, Metrics, Jobs, Worker, Scheduler, ErrorTracking, Log. Default `DB_NAME` is `goapp`.

- [ ] **Step 3: Remove domain identifiers from tests and comments in the copied packages**

Run: `grep -rniE "garagey|booking|point|garage|vehicle|organization|legal|catalog|workspace|phone" backend/internal/apperror backend/internal/authz backend/internal/platform backend/internal/arch`
Expected: no hits except words like "endpoint" / "entry point".

- [ ] **Step 4: Update `internal/arch` module list**

The arch tests enumerate modules; leave only `auth`, `user`, `notifications`.

- [ ] **Step 5: Run the package tests**

Run: `cd backend && go test ./internal/apperror/... ./internal/authz/... ./internal/platform/...`
Expected: PASS (`database` may have nothing to test without `gen`; it must compile — if `database` references `gen`, defer its test to Task 2 and note it in the commit message).

- [ ] **Step 6: Commit** — `Bring the shared kernel and platform over from Garagey`

---

### Task 2: Schema, users, auth, notifications and the three processes

**Files:**
- Delete in T: `backend/internal/article/`, `backend/internal/auth/` (old), `backend/internal/user/` (old), `backend/internal/notifications/` (old), `backend/internal/app/` (old), `backend/cmd/seed/`, `backend/db/migrations/*`, `backend/db/queries/*`, `backend/test/integration/article_test.go`, `backend/test/integration/cache_test.go`, `backend/docker-compose.yml`
- Copy from G: `backend/internal/{auth,user,notifications}/`, `backend/internal/app/{app,api,server,worker,scheduler,readiness}.go`, `backend/cmd/{api,worker,scheduler,migrate}/`, `backend/test/testsupport/`, `backend/test/integration/{main_test,doc,auth_test,auth_http_test,jobs_test,notifications_test,migrations_test,openapi_test}.go`, `backend/api/embed.go`, `backend/sqlc.yaml`
- Create: `backend/db/migrations/00001_users.sql`, `00002_refresh_tokens.sql`, `00003_password_reset_tokens.sql`
- Create: `backend/db/queries/{users,refresh_tokens,password_reset_tokens}.sql` (G's queries minus removed columns)
- Regenerate: `backend/internal/platform/database/gen/`
- Rewrite: `backend/api/openapi.yaml` (G's auth/user paths and shared schemas only)

**Interfaces:**
- Consumes: Task 1 packages.
- Produces: `app.RunAPI(ctx) error`, `app.RunWorker(ctx) error`, `app.RunScheduler(ctx) error`, `app.NewServer(cfg, logger, pool, jobClient, limiter) http.Handler`; HTTP routes under `/api/auth/*` exactly as G's minus business mode; `usecase.AccountDeletionModules` as an empty struct.

- [ ] **Step 1: Write the squashed migrations**

`users`: G's final columns minus `phone`, `business_enabled`, `is_verified`, and minus anything only legal tables reference; keep `is_active`, `role`, `first_name`, `last_name`, `locale`, `deleted_at`, timestamps, unique index on email as in G. `refresh_tokens` and `password_reset_tokens`: G's final shape. Each file has goose `Up` and `Down`.

- [ ] **Step 2: Write the queries and regenerate**

Run: `make -C backend sqlc`
Expected: `gen/` contains only users, refresh tokens and password reset tokens.

- [ ] **Step 3: Strip auth and user**

Remove: legal acceptance (`LegalDocuments` port, `AcceptedDocuments`, `legalapi` import), phone (field, validation, duplicate-phone error, OpenAPI), business mode (`business_enabled`, its endpoint, `RequireBusinessMode`, `requireBusinessMode`), `is_verified`. Empty `AccountDeletionModules` and the calls on its fields in `delete_account.go`, keeping the transaction, password check and `EraseIdentity`.

- [ ] **Step 4: Strip notifications**

Delete `booking.go`, `booking_test.go`, `templates/{en,ru}/booking/`, booking parts of `common.tmpl` and `notificationsapi`. Keep welcome, password reset, password changed and the locale-completeness check. Russian templates use «вы».

- [ ] **Step 5: Strip the composition root**

`server.go`, `worker.go`, `scheduler.go` wire only auth, user, notifications. No `booking_composition.go`.

- [ ] **Step 6: Write the failing integration test for re-registration**

In `test/integration/auth_test.go`:

```go
func TestAuth_DeletedAccountEmailCanRegisterAgain(t *testing.T)
// register a@example.com → delete account with its password →
// register a@example.com again → no error, new user ID != old user ID
```

Also delete `TestAuth_RegisterDuplicatePhone` and the booking notification test.

- [ ] **Step 7: Run all backend checks**

Run: `cd backend && go build ./... && go test ./... && go test -tags=integration ./test/... && golangci-lint run`
Expected: all PASS, including `internal/arch` and the OpenAPI contract test.

- [ ] **Step 8: Commit** — `Rebuild auth, users and notifications on Garagey's module shape and split the processes`

---

### Task 3: Streaming support in the backend platform

**Files:**
- Create: `backend/internal/platform/httpx/stream.go`, `backend/internal/platform/httpx/stream_test.go`
- Modify: `backend/internal/platform/config/config.go` (+ test), `backend/internal/app/server.go`
- Create: `backend/internal/app/dev_stream.go`
- Test: `backend/test/integration/stream_test.go`, `backend/internal/app/server_test.go`

**Interfaces:**
- Produces:
  - `type httpx.Event struct { Name string; Data any }`
  - `func httpx.Stream(c *gin.Context, keepAlive time.Duration, maxDuration time.Duration, events <-chan httpx.Event) error` — the only writer of the response; sets `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no`; extends the write deadline to now+`maxDuration` with `http.ResponseController`; writes `event: <Name>\ndata: <json>\n\n` and flushes after each; writes `: keep-alive\n\n` every `keepAlive`; returns `nil` when `events` closes, `c.Request.Context().Err()` when the client leaves.
  - `func httpx.StreamError(err error) httpx.Event` — `Name: "error"`, `Data` = the same `errorBody` that `WriteError` renders.
  - Config: `HTTPConfig.StreamMaxDuration` (`HTTP_STREAM_MAX_DURATION`, default `10m`), `HTTPConfig.StreamKeepAlive` (`HTTP_STREAM_KEEP_ALIVE`, default `15s`).
  - In `NewServer`: two groups on the same prefix sharing one middleware slice (rate-limit backstop, `authenticate`) — `api := r.Group("/api", append(shared, middleware.Timeout(cfg.HTTP.RequestTimeout))...)` and `streamAPI := r.Group("/api", append(shared, middleware.Timeout(cfg.HTTP.StreamMaxDuration))...)`. `middleware.Timeout` is removed from `r.Use`. A module that streams receives `streamAPI.Group(...)` in its `RegisterRoutes`.
  - Dev-only route `GET /api/dev/stream?count=N` (registered only when `cfg.Env == "development"`): sends N events `tick` with `{"n": i}` 200ms apart.

- [ ] **Step 1: Write failing unit tests in `stream_test.go`**

```go
func TestStreamWritesEventsInOrderAndFlushes(t *testing.T)
// events "a" {"x":1}, "b" {"x":2} → body == "event: a\ndata: {\"x\":1}\n\nevent: b\ndata: {\"x\":2}\n\n"; headers as listed
func TestStreamSendsKeepAliveWhileIdle(t *testing.T)
// keepAlive 10ms, no events for 35ms then close → body contains ": keep-alive\n\n" at least twice
func TestStreamStopsWhenClientLeaves(t *testing.T)
// cancel request context after first event → Stream returns context.Canceled within 100ms
func TestStreamErrorRendersErrorBody(t *testing.T)
// StreamError(apperror.NotFound(...)) → Name "error", Data has message_key "not_found"
```

- [ ] **Step 2: Run — expect FAIL (undefined: httpx.Stream)**

Run: `cd backend && go test ./internal/platform/httpx/ -run Stream`

- [ ] **Step 3: Implement `stream.go` and the config fields**

- [ ] **Step 4: Run — expect PASS**

- [ ] **Step 5: Write the failing integration test in `stream_test.go` (integration)**

```go
func TestStream_DevRouteDeliversEventsBeyondRequestTimeout(t *testing.T)
// server with HTTP_REQUEST_TIMEOUT=300ms, env development; GET /api/dev/stream?count=5
// → 5 "tick" events received, last one after > 300ms, response 200
func TestStream_DevRouteAbsentInProduction(t *testing.T)
// env production → GET /api/dev/stream returns 404
```

And a unit test in `backend/internal/app/server_test.go` for the group split, which `NewServer` calls as `apiGroups(r *gin.Engine, cfg config.Config, shared []gin.HandlerFunc) (api, streamAPI *gin.RouterGroup)`:

```go
func TestAPIGroupsApplyTheirOwnTimeouts(t *testing.T)
// RequestTimeout 300ms, StreamMaxDuration 10m; a handler on each group records ctx.Deadline()
// → api deadline within 300ms of now, streamAPI deadline more than 9m away
```

- [ ] **Step 6: Implement the two groups and the dev route; run — expect PASS**

Run: `cd backend && go test ./... && go test -tags=integration ./test/... -run Stream`

- [ ] **Step 7: Commit** — `Let routes stream server-sent events past the request timeout`

---

### Task 4: Frontend tooling and shared layer

**Files:**
- Delete in T: `frontend/src/shared/services/`, `frontend/src/shared/hocs/`, `frontend/src/shared/hooks/use-root-service/`, `frontend/src/shared/types/*` except `main.types.ts` if G keeps it, `frontend/src/pages/users/`
- Copy from G: `frontend/{package.json,package-lock.json,eslint.config.js,eslint-resolver.cjs,.prettierrc*,.prettierignore,tsconfig*.json,vite.config.ts,index.html}`, `frontend/src/shared/api/{api-error,error-keys,http-client,query-client,viewer}.ts`, `frontend/src/shared/config/i18n/`, `frontend/src/shared/hooks/{use-debounced,use-error-notice,use-route-id}.ts`, `frontend/src/shared/lib/{error-text,navigation,contrast}.ts`, `frontend/src/shared/ui/{form-card,shell-baseline}/`, `frontend/test/{http-client,auth-refresh,query-client,navigation,translations,user-locale}.test.mjs`
- Create: `frontend/src/shared/config/theme/` (one theme), `frontend/test/theme.test.mjs` (adapted)

**Interfaces:**
- Produces: `httpClient`, `configureHttpClient(handlers: IHttpClientHandlers)`, `ApiError`, `TApiErrorKind`, `createQueryClient()`, `clearSessionData(queryClient)`, `privateKey(viewerId, ...key)`, `useViewerId()`, `errorText(...)`, `APP_THEME` (MUI theme with G's token structure: `palette.surface.{subtle,raised,header}`, `palette.attention`, typography variants `eyebrow`, `data`, `brand`, Paper variants `section`, `tile`).

- [ ] **Step 1: Copy files; in `package.json` set name `goapp-frontend`, drop the forbidden dependencies; `npm install` to refresh the lock file**

- [ ] **Step 2: Strip domain**

`error-keys.ts`: drop `LEGAL_*` keys. `query-client.ts`: drop `CATALOG_STALE_TIME`. i18n `en`/`ru`: keep only keys used by shared, session, authenticate, shell and the pages of Task 5. `eslint.config.js` boundaries: same layers, no domain-specific exceptions.

- [ ] **Step 3: Write the theme**

`shared/config/theme/index.ts` exports `APP_THEME`, built like G's themes on a neutral palette and the system font stack (`system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`; mono `ui-monospace, SFMono-Regular, Menlo, monospace`). `theme.test.mjs` checks WCAG AA (4.5:1 text, 3:1 large/UI) for every text/background pair of `APP_THEME`.

- [ ] **Step 4: Regenerate the API types**

Run: `cd frontend && npm run gen:api && git diff --stat src/shared/api/schema.d.ts`
Expected: schema contains only auth/user paths.

- [ ] **Step 5: Run the checks**

Run: `cd frontend && npm run format && npm run check && npm test`
Expected: PASS, including "parallel refreshes share one request so rotation cannot revoke the session" and the translation parity test.

- [ ] **Step 6: Commit** — `Bring over the frontend tooling and shared layer with a single neutral theme`

---

### Task 5: Session, authentication screens, shell and pages

**Files:**
- Delete in T: `frontend/src/app/`, `frontend/src/pages/` (old), `frontend/src/main.tsx` if G has none
- Copy from G (strip domain): `frontend/src/entities/session/`, `frontend/src/features/authenticate/`, `frontend/src/app/{index.tsx,create-session.ts,session-data-provider.tsx,error-tracking.ts,stale-build-reload.ts,error-boundary/,routes/}`, `frontend/src/app/layout/{app-shell,account-menu,language-switcher,brand}/`, `frontend/src/pages/{login,register,password-reset,profile,not-found}/`, `frontend/src/shared/constants/appRoutes.ts`, `frontend/test/{session,account-deletion}.test.mjs`, `frontend/test/screens/{render-with-app.tsx,routes.test.tsx,registration-form.test.tsx}`
- Create: `frontend/src/pages/home/index.tsx`, `frontend/test/screens/app-shell.test.tsx`

**Interfaces:**
- Consumes: Task 4 shared layer.
- Produces: `EAppRoutes { Home = "/", Login = "/login", Register = "/register", ForgotPassword = "/forgot-password", ResetPassword = "/reset-password", Profile = "/profile" }`; `SessionService`, `useSession()`, `sessionApi`.

- [ ] **Step 1: Copy and strip**

Remove: phone input and phone fields, legal acceptance checkboxes and `IDocumentAcceptanceDto`, business mode, workspace routes, client/workspace layouts, footer, garage and shop links. `AppShell` wraps all routes in `APP_THEME`: header with brand, account menu, language switcher; tab bar under `sm` with Home and Profile.

- [ ] **Step 2: Write the failing screen tests**

```tsx
// routes.test.tsx
test("anonymous visitor on / lands on /login")
test("signed-in person on / sees the home greeting with their first name")
// app-shell.test.tsx
test("account menu signs out and returns to /login")
test("language switcher changes visible copy to Russian")
```

- [ ] **Step 3: Run — expect FAIL; implement `pages/home` and the routes; run — expect PASS**

Run: `cd frontend && npm test`

- [ ] **Step 4: Run the checks**

Run: `cd frontend && npm run format && npm run check && npm test && npm run build`
Expected: PASS.

- [ ] **Step 5: Commit** — `Add session, sign-in screens, profile and the app shell`

---

### Task 6: Streaming reader in the frontend

**Files:**
- Create: `frontend/src/shared/api/event-stream.ts`
- Modify: `frontend/src/shared/api/http-client.ts` (export what the reader needs from the handlers)
- Test: `frontend/test/event-stream.test.mjs`

**Interfaces:**
- Consumes: `IHttpClientHandlers` from `http-client.ts`; the `/api/dev/stream` route of Task 3 for the manual check.
- Produces:
  - `interface IStreamEvent { name: string; data: unknown }`
  - `function parseEventStream(): { push(chunk: string): IStreamEvent[] }` — pure SSE parser: handles events split across chunks, ignores `:` comment lines, `data` parsed as JSON, missing `event:` means `"message"`.
  - `function streamEvents(path: string, options: { method?: "GET" | "POST"; body?: unknown; signal: AbortSignal; onEvent: (event: IStreamEvent) => void }): Promise<void>` — `fetch("/api" + path)` with the bearer token and credentials; on `401` with `message_key === "invalid_token"` calls `handlers.refreshToken()` once and retries, a second one calls `handlers.endSession()`; non-2xx otherwise rejects with `ApiError`; an `error` event rejects with `ApiError` built from its data; abort resolves silently.
  - ESLint boundaries: like `httpClient`, `streamEvents` may be imported only by `entities/*/api`.

- [ ] **Step 1: Write failing tests**

```js
test("parser joins an event split across two chunks")
test("parser skips keep-alive comments")
test("stream sends the bearer token and delivers events in order")
test("stream retries once after invalid_token")         // first fetch 401 invalid_token, refresh → token2, second fetch 200 → events delivered, Authorization "Bearer token2"
test("stream ends the session on a second invalid_token")
test("error event rejects with ApiError carrying its message_key")
test("abort resolves without calling onEvent again")
```

- [ ] **Step 2: Run — expect FAIL; implement; run — expect PASS**

Run: `cd frontend && npm test -- event-stream`

- [ ] **Step 3: Run the checks; commit** — `Read server-sent events with the session's token`

Run: `cd frontend && npm run check && npm test`

---

### Task 7: Containers, compose and production stack

**Files:**
- Copy from G and strip (no catalog, no seed): `backend/Dockerfile` (targets `api`, `worker`, `scheduler`, `migrate`), `frontend/Dockerfile` (dev + prod targets), `frontend/Caddyfile`, `docker-compose.yml`, `docker-compose.prod.yml`, `Makefile`, `backend/Makefile`, `backend/.env.example`, `.env.example`, `.gitignore`, `backend/.dockerignore`, `frontend/.dockerignore`
- Modify: `frontend/Caddyfile` — CSP without `tile.openstreetmap.org`; `encode` must not compress `text/event-stream`; `reverse_proxy` for `/api/*` with `flush_interval -1`

**Interfaces:**
- Produces: `make up`, `make up-d`, `make down`, `make clean`, `make logs`, `make backend-<target>`; compose services `db redis mailpit migrate api worker scheduler frontend`; prod services `db redis migrate api worker scheduler web backup`.

- [ ] **Step 1: Copy and strip; compose project and DB names use `goapp`**

- [ ] **Step 2: Bring the stack up from a clean state**

Run: `make clean && make up-d && docker compose ps`
Expected: api, worker, scheduler healthy; migrate exited 0.

- [ ] **Step 3: Manual pass on http://localhost:4200**

Register → welcome email in Mailpit (http://localhost:8025) → sign out → sign in → edit profile → change password (password-changed email) → forgot password → open link from Mailpit → set new password → sign in → delete account → sign-in with old credentials fails. Expected: each step behaves as described.

- [ ] **Step 4: Check streaming through both proxies**

Vite: `curl -N "http://localhost:4200/api/dev/stream?count=5"` → five `tick` events arriving ~200ms apart, not all at the end.
Caddy: `docker run --rm --network <compose network> -p 8080:80 -e SITE_ADDRESS=:80 -e API_UPSTREAM=api:3000 -v $PWD/frontend/Caddyfile:/etc/caddy/Caddyfile caddy:2` then `curl -N "http://localhost:8080/api/dev/stream?count=5"` → same, events arrive one by one.

- [ ] **Step 5: Validate the production compose file**

Run: `docker compose -f docker-compose.prod.yml config -q` with a `.env` made from `backend/.env.example`
Expected: exit 0.

- [ ] **Step 6: Commit** — `Run the stack as api, worker and scheduler and add the production setup`

---

### Task 8: Continuous integration

**Files:**
- Copy from G and adapt: `.github/workflows/backend.yml`, `.github/workflows/frontend.yml`, `.github/workflows/release.yml`, `.github/dependabot.yml`

- [ ] **Step 1: Adapt**

`frontend.yml`: format check, lint, typecheck, `npm test`, build, OpenAPI drift (`npm run gen:api` + `git diff --exit-code`). `release.yml`: builds all images on pull requests; publishes `api worker scheduler migrate frontend` to `ghcr.io/${GITHUB_REPOSITORY,,}/<name>` only on tags `v*` (no `branches` trigger for publishing). No catalog image.

- [ ] **Step 2: Lint the workflows**

Run: `docker run --rm -v "$PWD:/repo" -w /repo rhysd/actionlint:latest`
Expected: no findings.

- [ ] **Step 3: Commit** — `Check, test and release the template in CI`

---

### Task 9: Rename command

**Files:**
- Create: `scripts/rename.sh`, `scripts/rename-check.sh`
- Modify: `Makefile` (target `rename`)

**Interfaces:**
- Produces: `make rename MODULE=<go module path> NAME=<project name>`; `NAME` must match `^[a-z][a-z0-9-]*$`.

- [ ] **Step 1: Write `scripts/rename-check.sh` (the test)**

Clones the repo into a temp dir, runs `make rename MODULE=github.com/acme-co/my.app NAME=my-app` there, then asserts: no file contains `github.com/yourorg/goapp` or the word `goapp`; `backend/go.mod` first line is `module github.com/acme-co/my.app`; `frontend/package.json` name is `my-app-frontend`; `cd backend && go build ./... && go test ./...` passes; `make rename` on a dirty tree exits non-zero.

- [ ] **Step 2: Run it — expect FAIL (no rename target)**

- [ ] **Step 3: Implement `rename.sh`**

Refuses a dirty tree (`git status --porcelain`) and an invalid `NAME`. Rewrites, with the module path escaped for the replacement: Go imports in `*.go`, `backend/go.mod`, `backend/sqlc.yaml`, `package.json`/`package-lock.json` name, compose project, `DB_NAME` defaults, image names, README and `index.html` titles, the `.golangci.yml` local-prefixes setting. Then `go mod tidy`. Works with both BSD and GNU sed (use `perl -pi -e` to avoid the difference).

- [ ] **Step 4: Run the check — expect PASS; commit** — `Add a command that renames the project`

---

### Task 10: Documentation for people and agents

**Files:**
- Create from G, stripped: `CLAUDE.md`, `AGENTS.md`, `docs/BACKEND.md`, `docs/FRONTEND.md`, `docs/ARCHITECTURE.md`, `docs/DEPLOY.md`, `docs/OPENSPEC.md`, `openspec/config.yaml`, `openspec/changes/.gitkeep`
- Create: `docs/EXTENDING.md`, `LICENSE` (MIT, holder "go-react-template contributors"), `README.md` (rewritten)
- Rewrite: `backend/README.md`, `frontend/README.md` — short pointers to the docs
- Delete: `.claude/settings.local.json` if tracked

- [ ] **Step 1: Strip G's docs**

Remove from `AGENTS.md`: the catalog job, Garagey URLs/services not in T, MobX "point settings". From `BACKEND.md`: booking email example (replace with `welcome-email:<user_id>`-style example), point time zones. From `FRONTEND.md`: the two looks, car UI, Today/booking desk, «ты/вы», point settings; keep the token rules for the single theme. `openspec/config.yaml`: prose in English. Add the streaming rules to `BACKEND.md` (stream routes go on `streamAPI`, `httpx.Stream` is the only writer) and `FRONTEND.md` (`streamEvents` only from `entities/*/api`).

- [ ] **Step 2: Write `docs/EXTENDING.md`**

One section per recipe from the spec, each a numbered list of steps naming the files to touch: business module; platform capability with config-selected providers (LLM, payments, geocoding as examples); external integration (adapter + webhook + job); background and periodic jobs and one-off deduplicated tasks; an email; joining account deletion (add a field to `AccountDeletionModules`, call it in `delete_account.go`, wire it in `server.go`); a rate-limit policy; a streaming endpoint end to end (handler with `httpx.Stream` on `streamAPI`, entity API with `streamEvents`, component aborting on unmount); multi-tenancy as an organizations module.

- [ ] **Step 3: Check every path and command in the docs exists**

Run: `grep -ohE '\]\(([^)#]+)' README.md AGENTS.md CLAUDE.md docs/*.md | sed 's/](//' | grep -v '^http' | while read p; do [ -e "$p" ] || [ -e "docs/$p" ] || echo "missing $p"; done`
Expected: no output.

- [ ] **Step 4: Commit** — `Document the template for people and agents`

---

### Task 11: Final verification and cleanup

- [ ] **Step 1: Grep gate**

Run: `git grep -niE "garagey|booking|\bpoints?\b|garage|vehicle|organi[sz]ation|legal|catalog|workspace|phone|CLIENT_THEME|BUSINESS_THEME|alexx" -- ':!docs/superpowers' ':!docs/EXTENDING.md'`
Expected: every hit reviewed; only false positives remain ("endpoint", "entry point", "phone layout"). `docs/EXTENDING.md` hits are only the organizations recipe and provider examples.

- [ ] **Step 2: Full checks**

Run: `make backend-test && make backend-test-integration && (cd backend && golangci-lint run && go run golang.org/x/vuln/cmd/govulncheck@latest ./...) && docker compose exec frontend npm run check && docker compose exec frontend npm test && docker compose exec frontend npm run build && docker compose exec frontend npm run gen:api && git diff --exit-code frontend/src/shared/api/schema.d.ts && scripts/rename-check.sh`
Expected: all PASS.

- [ ] **Step 3: Remove the rebuild's own spec and plan**

Run: `git rm -r docs/superpowers`

- [ ] **Step 4: Commit** — `Finish the template rebuild`
