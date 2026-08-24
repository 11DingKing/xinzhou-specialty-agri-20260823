FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -trimpath -ldflags='-s -w' -o /out/cooperative-server ./cmd/server

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates wget \
    && useradd --system --uid 10001 --create-home cooperative \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/cooperative-server /app/cooperative-server
ENV HTTP_ADDR=:8080 DATABASE_PATH=/data/lot-cooperative.db
RUN mkdir -p /data && chown cooperative:cooperative /data
USER cooperative
VOLUME ["/data"]
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s CMD wget -qO- http://127.0.0.1:8080/readyz || exit 1
ENTRYPOINT ["/app/cooperative-server"]
