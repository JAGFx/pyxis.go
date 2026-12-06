# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27.4
ARG NODE_VERSION=26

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
