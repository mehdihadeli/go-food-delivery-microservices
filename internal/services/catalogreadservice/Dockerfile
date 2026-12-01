# syntax=docker/dockerfile:1

# Build context is the repository root because the service module replaces
# `.../internal/pkg` with the local `../../pkg` directory:
#
#   docker build -f internal/services/catalogreadservice/Dockerfile .

FROM golang:1.27.4-alpine AS builder

WORKDIR /src

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOFLAGS=-mod=readonly

COPY internal/pkg/go.mod internal/pkg/go.sum ./internal/pkg/
COPY internal/pkg/testkit/go.mod internal/pkg/testkit/go.sum ./internal/pkg/testkit/
COPY internal/services/catalogreadservice/go.mod internal/services/catalogreadservice/go.sum ./internal/services/catalogreadservice/

RUN --mount=type=cache,target=/go/pkg/mod \
    cd internal/services/catalogreadservice && go mod download

COPY internal/pkg ./internal/pkg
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
