FROM golang:1.27.3 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/server \
    ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/migrate \
    ./cmd/migrate

FROM alpine:3.24.3

# Alpine's tag does not move when its package repository publishes security
# fixes, so a pinned base image accumulates fixable CVEs. Upgrading here keeps
# the shared libraries current without tracking a rolling tag.
RUN apk upgrade --no-cache

RUN addgroup -S app && adduser -S -G app app

WORKDIR /app

COPY --from=build /out/server /app/server
COPY --from=build /out/migrate /app/migrate

RUN mkdir -p /app/data/profile-photos && chown -R app:app /app/data

USER app

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/app/server"]
