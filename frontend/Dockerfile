# syntax=docker/dockerfile:1

FROM node:22-alpine AS deps
WORKDIR /frontend
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci

# Development server with hot reload; compose mounts the sources over /frontend.
FROM deps AS dev
COPY . .
EXPOSE 4200
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]

FROM deps AS build
# The DSN is public and the image serves one deployment, so it is built in.
ARG VITE_SENTRY_DSN
ARG VITE_SENTRY_RELEASE
ARG SENTRY_ORG
ARG SENTRY_PROJECT
COPY . .
# A secret, not a build-arg: it must not stay in the image history. Without it
# the build skips source maps.
RUN --mount=type=secret,id=sentry_auth_token,env=SENTRY_AUTH_TOKEN npm run build

# The official Caddy image trails Go security releases, so Caddy is built here
# on the backend's Go version. Bump both together when Trivy reports Go issues.
FROM golang:1.26.11-alpine AS caddy
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go install github.com/caddyserver/xcaddy/cmd/xcaddy@v0.4.7 && \
    CGO_ENABLED=0 xcaddy build v2.11.7 --output /usr/bin/caddy --replace golang.org/x/net=golang.org/x/net@v0.62.0 \
      --replace github.com/go-jose/go-jose/v4=github.com/go-jose/go-jose/v4@v4.1.6

# Production: Caddy serves the built files, proxies /api to the backend and
# obtains the TLS certificate itself. Only its static binary is kept, on the
# same distroless base as the backend; Node and node_modules stay behind.
# Runs as root to bind ports 80 and 443, like the official Caddy image.
FROM gcr.io/distroless/static-debian12 AS web
COPY --from=caddy /usr/bin/caddy /usr/bin/caddy
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /frontend/dist /srv
ENV XDG_CONFIG_HOME=/config XDG_DATA_HOME=/data
EXPOSE 80 443 443/udp
ENTRYPOINT ["/usr/bin/caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]
