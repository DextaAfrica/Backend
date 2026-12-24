# syntax=docker/dockerfile:1
# ==============================================================================
# Production image: multi-stage build producing a hardened, minimal,
# non-root Alpine runtime with container health checks and OCI metadata.
# ==============================================================================

# --- Build stage ---
FROM golang:1.26-alpine AS build
WORKDIR /src

ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_DATE=unknown

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildDate=${BUILD_DATE}" \
    -o /out/api ./cmd/api

# --- Runtime stage ---
FROM alpine:3.25 AS runtime

ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_DATE=unknown

LABEL org.opencontainers.image.title="Dexta Africa Backend API" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${COMMIT}" \
      org.opencontainers.image.created="${BUILD_DATE}" \
      org.opencontainers.image.source="https://github.com/DextaAfrica/Backend-Devops"

RUN apk add --no-cache ca-certificates tzdata wget && \
    addgroup -S -g 10001 appgroup && \
    adduser -S -u 10001 -G appgroup -h /app -s /sbin/nologin appuser

WORKDIR /app

COPY --from=build --chown=appuser:appgroup /out/api ./api
COPY --from=build --chown=appuser:appgroup /src/internal/db/migrations ./internal/db/migrations

USER appuser:appgroup
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1

ENTRYPOINT ["/app/api"]
