FROM golang:1.23-bookworm AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o pokeapi-auth .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    nftables \
    rsyslog \
    openssh-server \
    sudo \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /app/pokeapi-auth .
RUN mkdir -p /app/data

EXPOSE 8443
CMD ["/app/pokeapi-auth"]