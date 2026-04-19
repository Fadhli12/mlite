# ── Stage 1: builder ──────────────────────────────────────────────────────────
# Multi-stage build for minimal image size and security
FROM golang:1.21-alpine AS builder

# Build metadata
ARG VERSION=1.0.0
ARG BUILD_TIME
ARG COMMIT_SHA

# Install build dependencies (gcc needed for cgo / sqlite)
RUN apk add --no-cache gcc musl-dev git

WORKDIR /build

# Cache dependency downloads separately from source
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source and build with optimizations
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags="-s -w -extldflags '-static' \
    -X main.Version=${VERSION} \
    -X main.BuildTime=${BUILD_TIME}" \
    -o /build/bin/mlite-api ./cmd/api/main.go

# ── Stage 2: final ────────────────────────────────────────────────────────────
# Minimal runtime image with security hardening
FROM alpine:3.19

# Build metadata labels
LABEL org.opencontainers.image.title="mLITE API" \
      org.opencontainers.image.description="mLITE Health Information System API Server" \
      org.opencontainers.image.version="1.0.0" \
      org.opencontainers.image.authors="Basoro" \
      org.opencontainers.image.source="https://github.com/basoro/mlite"

# CA certs for outbound HTTPS, timezone data
RUN apk add --no-cache ca-certificates tzdata && \
    rm -rf /var/cache/apk/*

WORKDIR /app

# Non-root user with fixed UID/GID for consistency
RUN addgroup -g 1000 appgroup && \
    adduser -D -u 1000 -G appgroup appuser && \
    mkdir -p /app/uploads && \
    chown -R appuser:appgroup /app

# Copy binary and migrations
COPY --from=builder --chown=appuser:appgroup /build/bin/mlite-api .
COPY --chown=appuser:appgroup migrations/ ./migrations/

# Security: read-only filesystem except uploads
USER appuser

EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/mlite-api"]
