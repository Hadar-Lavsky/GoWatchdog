# Stage 1: Build
FROM golang:1.21-alpine AS builder

RUN apk add --no-cache ca-certificates

WORKDIR /build

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s -extldflags '-static'" \
    -o /watchdog \
    ./cmd/watchdog

# Stage 2: Minimal runtime
FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /watchdog /watchdog

EXPOSE 8080

ENTRYPOINT ["/watchdog"]
