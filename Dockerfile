# syntax=docker/dockerfile:1
# Multi-stage build: sqlc-generated code is committed, so the builder only needs Go.

FROM golang:1.27-alpine AS builder

WORKDIR /src

# Dependencies first so the module cache layer survives source edits.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
# CGO off produces a static binary for a distroless runtime.
RUN CGO_ENABLED=0 GOOS=linux go build \
      -trimpath \
      -ldflags="-s -w -X main.version=${VERSION}" \
      -o /out/api ./cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

# The API contract is served at /openapi.yaml, so it ships in the image. It MUST stay at
# app/api/openapi.yaml: internal/app reads the spec from the relative path "api/openapi.yaml"
# (see specFile), and WORKDIR is /app.
#
# The binaries therefore go in /app/bin, NOT /app/<name>. Copying the spec first creates the
# /app/api DIRECTORY, so `COPY /out/api /app/api` then deposits the binary *inside* it as
# /app/api/api and ENTRYPOINT fails with "is a directory: permission denied".
COPY --from=builder /src/docs/openapi.yaml /app/api/openapi.yaml
COPY --from=builder /out/api /app/bin/api
COPY --from=builder /out/migrate /app/bin/migrate
COPY --from=builder /out/seed /app/bin/seed

# LocalDisk root. Mount a volume here to keep uploads across container restarts.
VOLUME /app/data/media

USER nonroot:nonroot
EXPOSE 8080

ENV APP_ENV=production \
    HOST=0.0.0.0 \
    PORT=8080 \
    STORAGE_LOCAL_DIR=/app/data/media \
    MIGRATE_ON_BOOT=false

ENTRYPOINT ["/app/bin/api"]