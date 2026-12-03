# syntax=docker/dockerfile:1

# Build context is the repository root because the service module replaces
# `.../internal/platform` and `.../internal/contracts` with local directories:
#
#   docker build -f internal/services/catalogreadservice/Dockerfile .

FROM golang:1.27.4-alpine AS builder

WORKDIR /src

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOFLAGS=-mod=readonly

COPY internal/platform/go.mod internal/platform/go.sum ./internal/platform/
COPY internal/platform/testkit/go.mod internal/platform/testkit/go.sum ./internal/platform/testkit/
COPY internal/contracts/go.mod internal/contracts/go.sum ./internal/contracts/
COPY internal/services/catalogreadservice/go.mod internal/services/catalogreadservice/go.sum ./internal/services/catalogreadservice/

RUN --mount=type=cache,target=/go/pkg/mod \
    cd internal/services/catalogreadservice && go mod download

COPY internal/platform ./internal/platform
COPY internal/contracts ./internal/contracts
COPY internal/services/catalogreadservice ./internal/services/catalogreadservice

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd internal/services/catalogreadservice && \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/app ./cmd/app

FROM alpine:3.22 AS runtime

RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 appuser

WORKDIR /app

COPY --from=builder /out/app /app/app
COPY internal/services/catalogreadservice/config/config.development.json /app/config/config.development.json

ENV APP_ENV=development \
    CONFIG_PATH=/app/config

USER appuser

EXPOSE 7001 6004

ENTRYPOINT ["/app/app"]
