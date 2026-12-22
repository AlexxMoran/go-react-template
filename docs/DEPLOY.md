# Deploying to production

Production is one server running Docker Compose. The
[release workflow](../.github/workflows/release.yml) builds the images and
publishes them to GHCR when you push a version tag (`v*`). The server only
pulls them and runs [docker-compose.prod.yml](../docker-compose.prod.yml).

## What runs

```
internet ──443/80──► web (Caddy) ──/api/*──► api ──► db (Postgres)
                       │                      │ └──► redis
                       └── frontend files      worker, scheduler ──► db, redis

migrate ─► api, worker      (one-off job on every start)
backup  ─► ./backups        (daily pg_dump)
```

| Service | Image | Does |
| --- | --- | --- |
| `web` | `web` | Caddy: Let's Encrypt certificate, serves the frontend, proxies `/api`, security headers |
| `migrate` | `migrate` | applies migrations and exits |
| `api`, `worker`, `scheduler` | one image each | the application; `scheduler` runs as exactly one replica |
| `db` | `postgres:17` | database, volume `db-data` |
| `redis` | `redis:7-alpine` | job queue and rate limits, with a password and an append-only log |
| `backup` | `postgres:17` | daily `pg_dump` into `./backups`, kept `BACKUP_KEEP_DAYS` days |

Only `web` publishes ports (80 and 443). `/docs`, `/openapi.yaml`, `/metrics`
and the health endpoints are unreachable from the internet: Caddy proxies
`/api/*` alone. Each container keeps at most five 10 MB log files.

## Prepare the server

1. **A Linux server** with at least 2 vCPU and 4 GB RAM.
2. **Docker Engine** with the Compose plugin:
   ```bash
   curl -fsSL https://get.docker.com | sh
   ```
3. **Firewall:** open 22, 80 and 443 (TCP) and 443/UDP for HTTP/3. Database
   and Redis ports are not published.
4. **DNS:** point the domain's A record at the server **before the first
   start**, or Caddy cannot obtain a certificate.
5. **Image access.** GHCR packages are private by default. Create a GitHub
   personal access token with `read:packages` and run on the server:
   ```bash
   echo <TOKEN> | docker login ghcr.io -u <github-user> --password-stdin
   ```
   Or make the packages public in each package's settings on GitHub.

## First start

```bash
# on the server
sudo mkdir -p /opt/app

# from your machine, in the repository root
scp docker-compose.prod.yml <server>:/opt/app/
scp backend/.env.example <server>:/opt/app/.env

# on the server
cd /opt/app && chmod 600 .env
```

`.env` is the same template as in development. Compose reads it from the
directory of the compose file, both to fill in `docker-compose.prod.yml` and
as the environment of every backend service. Change every line its comment
marks `production`:

- `APP_ENV=production`, `LOG_LEVEL=info`;
- `IMAGE_PREFIX=ghcr.io/<owner>/<repo>`, `IMAGE_TAG=<version or sha-commit>`;
- `SITE_ADDRESS=<domain>`, `APP_PUBLIC_URL=https://<domain>`;
- `DB_USER`, `DB_PASSWORD`, `REDIS_PASSWORD`, `JWT_ACCESS_SECRET`, `JWT_REFRESH_SECRET`;
- `COOKIE_SECURE=true`;
- `MAIL_DRIVER=smtp`, `MAIL_FROM`, `SMTP_*`: a real SMTP service, usually port 587;
- `SENTRY_DSN`: the backend Sentry project's DSN (see "Errors"); empty turns
  reporting off.

`DB_HOST`, `REDIS_ADDR` and `TRUSTED_PROXIES` are set in
`docker-compose.prod.yml` and override `.env`. Generate secrets and passwords
with:

```bash
openssl rand -hex 32
```

Keep to hex: the database password goes into a connection URL. The application
refuses to start in production when:

- a `JWT_*` secret is shorter than 32 bytes or still a `change-me...` placeholder;
- `COOKIE_SECURE` is not `true`;
- `APP_PUBLIC_URL` is not `https`;
- `MAIL_DRIVER` is not `smtp` or `MAIL_FROM` is on a `.local` domain.

An alias saves repeating the flags:

```bash
alias dc='docker compose -f docker-compose.prod.yml'
```

Start:

```bash
dc pull
dc up -d
dc ps            # migrate Exited (0), the rest running/healthy
dc logs -f web   # shows the certificate being obtained
```

Every `up` applies pending migrations first; `api` and `worker` start after it
finishes.

## Releasing and updating

```bash
# on your machine
git tag v1.2.0 && git push --tags     # CI publishes the images

# on the server: set IMAGE_TAG=1.2.0 in .env
dc pull
dc up -d
```

Pin a version or `sha-<commit>` rather than `latest`, so a restart never picks
up an image you did not choose.

**Rolling back** means setting the previous `IMAGE_TAG` and running
`dc up -d`. Migrations do not roll back: production only moves forward. So
every migration must leave the schema working for the previous release as
well. Add columns in one release and drop the old ones in the next.

## Backups

`backup` writes `./backups/goapp-<date>.dump` daily and deletes copies older
than `BACKUP_KEEP_DAYS` days. The first copy is taken right at start.

**A copy on the same disk does not survive losing the server.** Ship
`/opt/app/backups` elsewhere: `rclone` to S3-compatible storage from cron, or
`rsync` to another machine.

Take a backup now:

```bash
dc exec backup sh -c 'pg_dump --format=custom --file=/backups/manual-$(date +%Y%m%d-%H%M%S).dump'
```

Restore:

```bash
dc stop api worker scheduler
dc exec -T db sh -c 'pg_restore --clean --if-exists -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < backups/goapp-<date>.dump
dc start api worker scheduler
```

Test a restore on another machine at least once. A backup nobody has restored
from is not a backup yet.

## Logs and diagnostics

```bash
dc logs -f api worker      # application logs
dc ps                      # state and health
dc exec db psql -U "$DB_USER" "$DB_NAME"
```

## Errors (Sentry)

Backend and frontend errors go to Sentry when DSNs are set. The backend sends
every Error-level log record; the same error at most once a minute and at most
60 events an hour per process, so Sentry shows the error and the logs show how
often. The frontend sends unhandled and render errors, not failed API requests.
Only the user id is attached; emails and phone numbers in error text are
masked.

Setup, once:

1. Create a Sentry organization. The CSP in [Caddyfile](../frontend/Caddyfile)
   allows `*.ingest.de.sentry.io` (EU region); for another region change the
   host there.
2. Create two projects: Go (backend) and React (frontend). In each, enable
   *Security & Privacy → Prevent Storing of IP Addresses*.
3. Put the Go project's DSN into `SENTRY_DSN` in the server's `.env`.
4. In GitHub (*Settings → Secrets and variables → Actions*):
   - variables `SENTRY_WEB_DSN` (React DSN), `SENTRY_ORG` and
     `SENTRY_WEB_PROJECT` (slugs);
   - secret `SENTRY_AUTH_TOKEN`, an organization token, used to upload source
     maps.

The frontend DSN is built into the `web` image, so after changing the variables
tag a new release. Source maps are uploaded to Sentry and removed from the
image; the site never serves them.

## Not included

- **Deploy from CI.** The server is updated by hand with the commands above.
- **Uptime monitoring.** Sentry will not notice the whole site being down; add
  an external ping of the domain.
- **Off-site backups** (see above).
