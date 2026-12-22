# Frontend Guide

Read this with [AGENTS.md](../AGENTS.md) before frontend changes. Shared
engineering principles and the stack are defined there.

## Runtime

Run the frontend and its tooling through Docker Compose as described in
`AGENTS.md`. Vite proxies `/api` to the backend container.
From the repository root, use the running frontend service:

```bash
docker compose exec frontend npm run check
docker compose exec frontend npm test
docker compose exec frontend npm run build
docker compose exec frontend npm run gen:api
```

After editing `backend/api/openapi.yaml`, regenerate types with
`npm run gen:api` inside the container, then run `npm run check`.

## Structure

The code follows Feature-Sliced Design. Each layer may import only the layers
below it:

```text
frontend/src/
  app/        starts the application: session, routes, layouts, providers
  pages/      one folder per route; composes features and entities
  features/   actions a person takes: authenticate
  entities/   business data and its views: session
  shared/     code with no business meaning: http client, query client, i18n,
              theme, small hooks, helpers, generic UI
```

- A slice (for example `entities/session`) is used only through its `index.ts`.
  Slices of the same layer do not import each other.
- Inside a slice: `api/` holds requests and queries, `model/` holds state,
  `lib/` holds pure functions, `ui/` holds components.
- Code used by one page stays in that page's folder. Move it down a layer only
  when a second user appears.
- ESLint (`eslint-plugin-boundaries`) checks these rules, so a wrong import
  fails `npm run check`.

## Data and Requests

- Server data is read and changed through TanStack Query. Each entity's `api/`
  folder exports `queryOptions`, query hooks and mutation hooks. Screens use
  these hooks; they never call the HTTP client.
- Only `entities/*/api` may import `httpClient` (`shared/api/http-client.ts`)
  and `streamEvents` (`shared/api/event-stream.ts`). Axios is not imported
  anywhere else.
- Data that belongs to the signed-in person uses `privateKey(viewerId, ...)` as
  its query key. Signing out or switching accounts calls `clearSessionData`,
  which removes all of it at once.
- The query client does not retry failed requests and does not refetch on tab
  focus. A failure is shown, and the person decides whether to try again.
- MobX is used only for `SessionService` (`entities/session`): the signed-in
  person and tokens. Everything loaded from the server is TanStack Query data.
- Use OpenAPI-generated types from `src/shared/api/schema.d.ts`.

## Streams

`streamEvents(path, { signal, onEvent })` reads server-sent events with the
session's token: a refused token is refreshed once and the stream reopened, a
second refusal ends the session. An `error` event rejects with its `ApiError`;
aborting the signal resolves quietly. Unlike `httpClient`, it never shows a
common message: the caller shows the failure with `useErrorNotice()`.
`EventSource` is not used because it cannot send the token. An entity wraps it in its `api/` folder and a component
aborts it on unmount; see [EXTENDING.md](EXTENDING.md#stream-a-response).

## Errors and Messages

- The HTTP client turns every failure into an `ApiError` with a `kind`:
  `network`, `server`, `request` or `cancelled`.
- By default the client shows the common message for network and server
  failures. A screen that shows its own message passes
  `errorNotice: "caller"` and uses `useErrorNotice()` to show it.
- Each failure shows one message, never two.
- Error keys from the backend are turned into text by `errorText` in
  `shared/lib/error-text.ts`.
- The session ends only when the server refuses the refresh token. A lost
  connection does not sign the person out.

## Forms and Language

- Forms use Formik with Yup schemas.
- Get the current language with `useLocale()`; do not compare
  `i18n.language` by hand.
- Each language file loads on demand. Every key must exist in both `en` and
  `ru`; a test checks this.

## Performance

Bound growing lists and avoid repeated requests. Load heavy screens on demand;
use profiling to justify additional memoization, caching or virtualization.
Review request triggers and state lifetime during planning, not only JSX size.

## Error Tracking

`src/app/error-tracking.ts` starts Sentry when the build has `VITE_SENTRY_DSN`;
development builds have none and report nothing. Unhandled errors and errors
caught by `AppErrorBoundary` are reported. Failed API requests are not: the
backend reports its own failures, and client errors or lost connections need
no action. Only the user id is attached. Keep secrets out of URL query strings:
the SDK is told not to collect them, and URL fragments are stripped.

## Styles

- One theme, `APP_THEME` in `shared/config/theme/`, built by `createAppTheme`
  from tokens. `AppLayout` renders `ShellBaseline` (page-wide text, links and
  focus ring) inside it. The fonts are the system stack; a project that wants
  its own adds a font package and changes `fonts` in `app-theme.ts`.
- Colours, gradients, card shadows and text styles live in the theme. Pages
  never write a colour as a number. Tokens: `surface.subtle|raised|header`,
  `attention` (what waits for an action), `gradient.brand` (the logo mark only)
  and `gradient.accent` (emphasis on a page), typography `eyebrow`, `data`
  (figures, dates, identifiers) and `brand` (the logo).
- `test/theme.test.mjs` checks WCAG AA contrast; a new colour pair that carries
  text goes there.
- Cards use a kind from the theme: `<Paper variant="section">` for a block of a
  page, `<Paper variant="tile">` for a card inside one. Corners come from the
  theme (16/12px), as do dialog and button corners. Smaller corners in `sx`:
  `borderRadius: 2` (8px).
- A label in capitals above a group uses `<Typography variant="eyebrow">`; a
  green status chip uses `<Chip variant="soft" color="success">`.
- Icons: Phosphor (`@phosphor-icons/react`, one import per icon). `AppLayout`
  sets size and weight through `IconContext`.
- Motion is feedback only: hover, press, 150ms at most, and none for people who
  ask their system for less motion.
- The layout has a phone tab bar under `sm`; pages keep room for it through the
  shell. Notices appear at the top centre so they never cover it.
- `FormCard` (`shared/ui/form-card`) frames short forms and the 404 and error
  screens. `pages/home` is the placeholder a project replaces first.
- Russian copy addresses the person with «вы».
- One-off layout (`flex`, `minWidth`, a margin) stays in `sx` next to the
  element.

## Tests

- `npm test` runs Vitest; CI requires it to pass.
- `test/*.test.mjs` checks logic: the HTTP client, the stream reader, session,
  queries and helpers.
- `test/screens/*.test.tsx` renders whole screens in jsdom with the real query
  client and a fake server (`answerRequests` in `render-with-app.tsx`).
- For async changes, test stale responses and cleanup. For changed screens,
  check loading, empty, error and success states. Lint and type checks do not
  replace these.

## Implementation Notes

- Keep route constants in `shared/constants/appRoutes.ts`.
- `StrictMode` is on: effects and state initializers run twice in development.
  Anything created once per page (like the session) must survive that.
- ESLint enforces `react-hooks/exhaustive-deps`, at most 150 lines per function
  and complexity 15. Split a function instead of switching a rule off.
- Prettier formats the code; run `npm run format` before committing.
- Avoid duplicating backend authorization logic in the UI. Use permissions from
  API responses to show or hide actions.
