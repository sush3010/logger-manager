FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/logger-manager ./cmd/main.go

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata bash curl tar gzip
RUN adduser -D -g '' appuser

WORKDIR /app
COPY --from=builder /app/logger-manager .

RUN mkdir -p /var/log/logger-manager/collected /tmp/logger-manager && \
    chown -R appuser:appuser /var/log/logger-manager /tmp/logger-manager

USER appuser
EXPOSE 8090

ENTRYPOINT ["./logger-manager"]
