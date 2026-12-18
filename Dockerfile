# Go API / worker image. Multi-stage, non-root.
#   deps        -> download modules (cached)
#   dev         -> hot-reload target run by docker-compose/Tilt (air)
#   build       -> compile static binaries
#   production  -> minimal runtime image with just the compiled api binary
#
# Build context is the repo root; only ./api is needed (see .dockerignore).

ARG GO_VERSION=1.26

# --- deps: module download layer, cached on go.mod/go.sum ---------------------
FROM golang:${GO_VERSION}-bookworm AS deps
WORKDIR /app
COPY api/go.mod api/go.sum ./
RUN go mod download

# --- dev: hot reload via air ("migrations"/"seeding" run cmd/* via `go run`) --
FROM deps AS dev
# Pinned module-agnostically so it doesn't bloat api/go.mod.
ARG AIR_VERSION=v1.68.0
RUN go install github.com/air-verse/air@${AIR_VERSION}
COPY api/ ./
# Run as non-root. The Go module/build caches must be writable; air writes its
# build output to /tmp (outside the bind-mounted /app) — see .air.toml.
RUN useradd --create-home --uid 10001 app \
 && chown -R app:app /app /go
USER app
EXPOSE 8000
CMD ["air", "-c", ".air.toml"]

# --- build: compile the binaries ---------------------------------------------
FROM deps AS build
COPY api/ ./
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -o /out/seed ./cmd/seed

# --- production: minimal non-root runtime ------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS production
COPY --from=build /out/api /app/api
EXPOSE 8000
ENTRYPOINT ["/app/api"]
