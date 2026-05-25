# ── Stage 1: build ──────────────────────────────────────────────────────────
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/server

# ── Stage 2: runtime ─────────────────────────────────────────────────────────
FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/server     ./server
COPY --from=builder /app/templates  ./templates
COPY --from=builder /app/migrations ./migrations

RUN mkdir -p /app/static/uploads

EXPOSE 8080
CMD ["./server"]
