FROM node:24-bookworm AS web-build
WORKDIR /src/web
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN corepack enable && pnpm install --frozen-lockfile
COPY web ./
COPY api /src/api
RUN pnpm run api:generate && pnpm run build

FROM golang:1.26-bookworm AS go-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web-build /src/web/build ./web/build
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM debian:bookworm-slim
ARG APP_VERSION=0.0.0-dev
ARG APP_COMMIT=dev
ARG APP_SOURCE_URL=Not configured
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        ca-certificates \
        curl \
        ffmpeg \
        mediainfo \
        mkvtoolnix \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=go-build /out/server /app/server
COPY --from=web-build /src/web/build /app/web
COPY scripts/container-healthcheck.sh /app/healthcheck.sh
ENV ADDR=:18080 \
    APP_ENV=production \
    WEB_DIR=/app/web \
    APP_VERSION=$APP_VERSION \
    APP_COMMIT=$APP_COMMIT \
    APP_SOURCE_URL=$APP_SOURCE_URL
EXPOSE 18080
HEALTHCHECK --interval=10s --timeout=4s --start-period=30s --retries=3 \
    CMD ["sh", "/app/healthcheck.sh"]
ENTRYPOINT ["/app/server"]
