# go-react-template

A production-shaped starting point for web products: a Go modular monolith and
a React frontend, with authentication, background jobs, streaming, deployment
and CI already in place. It carries no business logic beyond accounts, so it
fits a small AI assistant as well as a CRM or a SaaS for businesses: you start
with your own modules on day one.

## What you get

- **Backend** (Go 1.26, Gin, PostgreSQL with sqlc and goose): modular monolith
  with boundaries enforced by tests; API, worker and scheduler as separate
  processes on Redis/asynq; rate limiting in Redis; Sentry through the logger;
  emails rendered from per-locale templates; server-sent events ready for
  streaming answers.
- **Authentication**: registration, login, rotating refresh tokens in an
  httpOnly cookie, profile, password change, password reset by email, account
  deletion.
- **Frontend** (React 19, TypeScript, Vite, MUI): Feature-Sliced Design with
  lint-enforced layers, TanStack Query, typed API client generated from
  OpenAPI, a session that survives lost connections, a stream reader, en/ru
  translations, one themable design, Vitest logic and screen tests.
- **Runtime**: Docker Compose for development (with Mailpit), a production
  stack for one server behind Caddy with automatic HTTPS and daily backups,
  GitHub Actions for checks and image releases.
- **Docs for people and agents**: `AGENTS.md`, `CLAUDE.md` and guides that
  coding agents read before they change anything, plus recipes for growing
  the template.

## Quick start

```bash
make up        # first run creates backend/.env from the template
```

| Service | URL |
| --- | --- |
| Frontend | http://localhost:4200 |
| API | http://localhost:3000 |
| API docs | http://localhost:3000/docs |
| Mailpit | http://localhost:8025 |

Register, find the welcome email in Mailpit, sign in. `make help` lists the
other commands; host ports can be changed in a root `.env` (see `.env.example`).

## Make it yours

```bash
make rename MODULE=github.com/acme/billing NAME=billing
git diff   # review, then commit
```

It rewrites the Go module path, the project name in package files, compose,
database defaults, image names and titles. Then read
[docs/EXTENDING.md](docs/EXTENDING.md) and add your first module.

## Checks

```bash
make backend-test                 # unit tests, including architecture rules
make backend-test-integration     # PostgreSQL and Redis in testcontainers
docker compose exec frontend npm run check
docker compose exec frontend npm test
```

## Documentation

| | |
| --- | --- |
| [AGENTS.md](AGENTS.md) | principles and workflow shared by people and coding agents |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | processes, modules, layers, the contract |
| [docs/BACKEND.md](docs/BACKEND.md) | backend rules: module shape, jobs, errors, rate limits, streaming |
| [docs/FRONTEND.md](docs/FRONTEND.md) | frontend rules: layers, data, errors, theme, tests |
| [docs/EXTENDING.md](docs/EXTENDING.md) | recipes: modules, providers (LLM, payments), integrations, jobs, streaming, organizations |
| [docs/DEPLOY.md](docs/DEPLOY.md) | production on one server |
| [docs/OPENSPEC.md](docs/OPENSPEC.md) | how larger changes are specified |

## License

[MIT](LICENSE).
