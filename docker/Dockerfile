# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27.4
ARG NODE_VERSION=26
ARG ALPINE_VERSION=3.25

FROM golang:${GO_VERSION}-bookworm AS go

# Toolchain shared by every target: Node (base image), Go (copied from the official image)
# and the Laravel CLI (pinned release, checksum taken from https://laravel.com/install.sh).
FROM node:${NODE_VERSION}-bookworm AS toolchain

ARG LARAVEL_CLI_VERSION=0.5.1
ARG LARAVEL_CLI_SHA256=9fadac74a7afda50156612535a4e40c4bd29a3d6023dba0985ba88c2f6c28350

COPY --from=go /usr/local/go /usr/local/go
ENV GOPATH=/go \
    GOTOOLCHAIN=local \
    PATH=/go/bin:/usr/local/go/bin:$PATH

RUN set -eux; \
    curl -fsSL -o /tmp/laravel-cli.tar.xz \
        "https://github.com/laravel/cli-releases/releases/download/v${LARAVEL_CLI_VERSION}/laravel-cli-x86_64-unknown-linux-gnu.tar.xz"; \
    echo "${LARAVEL_CLI_SHA256}  /tmp/laravel-cli.tar.xz" | sha256sum -c -; \
    mkdir /tmp/laravel-cli; \
    tar -xJf /tmp/laravel-cli.tar.xz --no-same-owner --strip-components 1 -C /tmp/laravel-cli; \
    install -m 0755 /tmp/laravel-cli/laravel /usr/local/bin/laravel; \
    rm -rf /tmp/laravel-cli /tmp/laravel-cli.tar.xz; \
    laravel --version

# Development: sources are mounted in /app and containers run with the host UID and GID,
# so the home and the Go caches are writable by any user (named volumes inherit these modes).
FROM toolchain AS dev

ENV HOME=/home/dev \
    GOCACHE=/home/dev/.cache/go-build \
    GOMODCACHE=/go/pkg/mod

RUN mkdir -p /home/dev/.cache/go-build /go/pkg/mod \
    && chmod -R 1777 /home/dev /go

WORKDIR /app
EXPOSE 8000 5173
CMD ["laravel", "dev"]

# Production: frontend assets, then a static binary (views and migrations embedded),
# served from an Alpine image next to public/ and storage/, as the deployment guide lays out.
FROM node:${NODE_VERSION}-bookworm-slim AS assets

WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

FROM go AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/app .

FROM alpine:${ALPINE_VERSION} AS prod

ARG VERSION=""
ARG REVISION=""
ARG CREATED=""
LABEL org.opencontainers.image.title="pyxis.go" \
      org.opencontainers.image.description="Pyxis, personal savings app, rewritten with Laravel for Go" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.source="https://github.com/JAGFx/pyxis.go" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}" \
      org.opencontainers.image.created="${CREATED}"

# tini forwards signals and reaps the scheduler's processes; the MariaDB client dumps the database
# before migrations (entrypoint.sh), its connector brings MySQL 8's caching_sha2_password.
RUN apk add --no-cache tini mariadb-client mariadb-connector-c \
    && addgroup -S -g 10001 pyxis && adduser -S -D -H -u 10001 -G pyxis pyxis

COPY --chmod=0755 docker/entrypoint.sh /usr/local/bin/entrypoint

WORKDIR /app
COPY --from=build /out/app ./app
COPY --from=assets /app/public ./public
# /backups: a mount point for BACKUP_DIR that a named volume inherits writable
RUN mkdir -p storage/app/private storage/app/public storage/framework/sessions storage/logs /backups \
    && chown -R pyxis:pyxis storage /backups

# Settings the skeleton's .env.example gives and the framework defaults differ on;
# APP_KEY, APP_URL and DATABASE_URL come from whoever runs the image.
ENV APP_NAME=Pyxis \
    APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    SESSION_DRIVER=database \
    CACHE_STORE=database

USER 10001:10001
EXPOSE 8000
ENTRYPOINT ["/sbin/tini", "--", "entrypoint"]
CMD ["./app"]
