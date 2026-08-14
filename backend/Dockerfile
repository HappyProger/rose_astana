# syntax=docker/dockerfile:1

# ---- build ------------------------------------------------------------------
FROM golang:1.26-alpine AS build

WORKDIR /src

# Dependencies are copied and downloaded before the source, so editing a Go
# file does not invalidate the module cache layer.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

ARG VERSION=dev

# CGO is off so the result is a static binary that runs on a distroless image.
# -trimpath keeps build paths out of the binary; -s -w drop the symbol table
# and DWARF data, which is a meaningful size saving and no loss in production.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
        -trimpath \
        -ldflags="-s -w -X main.version=${VERSION}" \
        -o /out/api ./cmd/api

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

# The migration runner ships in the image so a deployment can apply the schema
# with nothing but the image itself. Its migrations are embedded via go:embed,
# so no source checkout or mounted directory is needed on the target host.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

# The Telegram bot is a separate process in the same image: the compose files
# run it by overriding the entrypoint. Shipping it with the API image keeps a
# single artifact to publish, and the two share the exact same codebase.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/bot ./cmd/bot

# The uploads directory has to exist in the image, even though a volume is
# mounted over it. Docker copies the image path's ownership into a named volume
# the first time it is populated; without this the volume is created root-owned
# and the nonroot process cannot write a single file to it. Distroless has no
# shell, so the directory is made here and copied across with the right owner.
RUN mkdir -p /out/uploads

# ---- runtime ----------------------------------------------------------------
# Distroless has no shell and no package manager, so a compromised process has
# almost nothing to work with. nonroot runs as uid 65532.
FROM gcr.io/distroless/static-debian12:nonroot AS runtime

WORKDIR /app

# The API talks to Postgres and Telegram over TLS and needs the trust store,
# which distroless static provides at this path.
COPY --from=build /out/api /app/api
COPY --from=build /out/seed /app/seed
COPY --from=build /out/migrate /app/migrate
COPY --from=build /out/bot /app/bot

# Migrations travel with the image so a deployment can apply them without a
# separate artifact.
COPY --from=build /src/migrations /app/migrations

COPY --from=build --chown=nonroot:nonroot /src/docs /app/docs

# Owned by the runtime user so the mounted volume inherits that ownership;
# see the note in the build stage.
COPY --from=build --chown=nonroot:nonroot /out/uploads /data/uploads

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/app/api"]
