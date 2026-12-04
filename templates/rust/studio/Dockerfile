# syntax=docker/dockerfile:1
FROM node:24.22.3-bookworm-slim AS frontend

WORKDIR /build
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY resources ./resources
COPY public ./public
COPY vite.config.ts tsconfig.json ./
RUN npm run build

FROM rust:1.99.0-slim-bookworm AS backend

RUN apt-get update && apt-get install --no-install-recommends -y \
    build-essential ca-certificates cmake pkg-config \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /build
ENV CARGO_INCREMENTAL=0 CARGO_BUILD_BUILD_DIR=/build/target CARGO_BUILD_JOBS=4
COPY . .
COPY --from=frontend /build/public/build ./public/build
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    cargo build --release --locked \
    && package="$(sed -n 's/^name = "\([a-z][a-z0-9_-]*\)"$/\1/p' Cargo.toml | head -n 1)" \
    && test -n "$package" \
    && install -Dm 0755 "target/release/$package" /out/app

FROM debian:bookworm-slim AS runtime

RUN apt-get update && apt-get install --no-install-recommends -y \
    ca-certificates curl libgcc-s1 \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 10001 laravel \
    && useradd --uid 10001 --gid laravel --system --no-create-home laravel \
    && install -d -o laravel -g laravel /srv/app/storage /srv/app/storage/app /srv/app/storage/logs

WORKDIR /srv/app
COPY --from=backend /out/app /usr/local/bin/laravel-app
COPY --from=backend /build/public ./public
COPY resources/views ./resources/views

ENV APP_BASE_PATH=/srv/app \
    APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_CHANNEL=stderr \
    LOG_FORMAT=json
USER 10001:10001
EXPOSE 8000
HEALTHCHECK --interval=15s --timeout=3s --start-period=20s \
    CMD curl --fail --silent --output /dev/null "http://127.0.0.1:${SERVER_PORT}/up" || exit 1
ENTRYPOINT ["/usr/local/bin/laravel-app"]
