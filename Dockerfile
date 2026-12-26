# syntax=docker/dockerfile:1
# Multi-stage build: sqlc-generated code is committed, so the builder only needs Go.

FROM golang:1.27-alpine AS builder

WORKDIR /src

# Dependencies first so the module cache layer survives source edits.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# The local-disk root, pre-created with the ownership the runtime user needs. Docker copies a
# declared VOLUME's directory out of the image when the volume is first created, so owning it
# here is what makes /app/data/media writable for the nonroot process. Without this the
# mountpoint is created root-owned and every upload fails with a bare "permission denied".
RUN mkdir -p /media && chown 65532:65532 /media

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
# app/docs/openapi.yaml: internal/app reads the spec from the relative path "docs/openapi.yaml"
# (see specFile), and WORKDIR is /app.
#
COPY --from=builder /src/docs/openapi.yaml /app/docs/openapi.yaml
# 65532 is nonroot in gcr.io/distroless/static-debian12.
COPY --from=builder --chown=65532:65532 /media /app/data/media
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