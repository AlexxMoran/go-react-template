# Repository Guide

Shared working context for all coding agents. Read the relevant guide before
changing code: [backend](docs/BACKEND.md) or [frontend](docs/FRONTEND.md).
Within repository guidance, explicit task instructions take precedence; this
file sets shared principles and the relevant guide gives implementation details.
Code shows what exists, including exceptions. [docs/EXTENDING.md](docs/EXTENDING.md)
holds the recipes for adding modules, capabilities and integrations;
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) is the overview.

## Stack

Backend: Go 1.26, Gin, PostgreSQL, pgx/v5, sqlc, goose, JWT with rotating
refresh tokens, policy-based authorization, Redis/asynq, OpenAPI, Sentry.

Frontend: React 19, TypeScript, Vite, TanStack Query, MobX (session only),
Material UI, axios, Formik/Yup, i18next, OpenAPI-generated types, Vitest.

## Engineering Direction

- Prefer readable names, explicit control flow and the simplest design that
  handles the requirement. Add abstractions only when they remove concrete
  complexity; avoid speculative layers, generic frameworks and needless wrappers.
- Names are spelled out in full (`organization`, not `org`).
- Follow the nearest relevant project pattern for naming, dependencies,
  validation, errors and state. When patterns differ, choose the simplest one
  consistent with these guides and explain material deviations. Do not copy
  known defects or refactor unrelated code for consistency.
- Put complex orchestration in a named use case with one coherent outcome.
  It should read as a sequence of business steps. Extract domain decisions or
  cohesive responsibilities as it grows; avoid arbitrary size limits and chains
  of tiny helpers. Simple operations do not need a separate use-case layer.
- Design for growing data and concurrent work: bound lists and expensive work,
  avoid repeated I/O and handle competing updates or stale responses. Measure
  before adding caches or more elaborate optimizations.
- Keep comments rare and focused on non-obvious reasons. Preserve tool
  directives; regenerate generated files instead of editing them.

## Runtime Layout

Run the application through root Docker Compose (`make up` or `make up-d`).
It starts PostgreSQL, Redis, migrations, API, worker, scheduler, frontend and
Mailpit.

API, worker and scheduler are separate processes and separate images: `cmd/api`
only enqueues jobs, `cmd/worker` only consumes them, and `cmd/scheduler` owns
every periodic task and must run as a single replica.

Default URLs: frontend `http://localhost:4200`, API `http://localhost:3000`,
API docs `http://localhost:3000/docs`, Mailpit `http://localhost:8025`.

Frontend commands run in the frontend container. Go tests run with the host
toolchain; integration tests need Docker. See the relevant guide for commands.

## Architecture

- Backend is a modular monolith. Keep domain logic pure, transport in handlers,
  business validation and authorization in application code, and I/O in adapters.
  Cross-module imports use published `*api` packages. `internal/arch` tests
  enforce the boundaries.
- The API process never runs job handlers. Handlers belong to `cmd/worker`,
  schedules to `cmd/scheduler`; never start a scheduler from a worker replica.
- Frontend uses Feature-Sliced Design: `app` → `pages` → `features` →
  `entities` → `shared`, each importing only the layers below it. Server data
  goes through TanStack Query in `entities/*/api`. ESLint checks the boundaries.
  Keep page-specific logic close to its page.
- `backend/api/openapi.yaml` is the shared HTTP contract; frontend uses generated
  types from `frontend/src/shared/api/schema.d.ts`.

## Before and After Changes

1. Inspect the affected flow and a nearby implementation. Identify the expected
   behavior, its owner and the existing pattern to follow. Check boundaries,
   unnecessary complexity and growth in data or requests before editing.
2. Small changes need no formal plan. For larger changes, capture the research,
   intended behavior, design decisions and verification tasks in an OpenSpec
   change before implementation; follow [docs/OPENSPEC.md](docs/OPENSPEC.md).
   Resolve local architectural mismatches before coding; report broader issues
   separately.
3. Keep OpenAPI, migrations, generated code and affected documentation aligned
   with the change. Follow the relevant guide for the generation workflow.
4. Review the full diff for correctness, simplicity and consistency. Test changed
   behavior and relevant failure paths; check documentation-only changes for
   accuracy and links. Run the smallest useful checks and a manual pass where
   applicable. Fix regressions introduced by the change; report unrelated
   failures and unavailable checks without claiming they passed.

## Collaboration

- Complete clear, authorized tasks through implementation and verification.
  Do not pause for routine choices or request repeated approval. Ask when a
  missing product decision or material ambiguity changes behavior, ownership
  or scope; otherwise state reasonable assumptions and proceed.
- Keep changes within the task. Get approval for destructive actions, new
  dependencies or broader rewrites unless already explicitly authorized.
  Follow environment permission requirements; if blocked, finish independent
  work and report the specific remaining blocker.
- Preserve existing user changes. If a change is rejected, revert only the
  rejected edits, keeping prior and accepted work intact.
- Give brief updates during substantial work. Finish with what changed, why,
  verification results and material limitations, grouped by file or concern.
