# Multi-stage Dockerfile for OpenClaw services.
# Build any service by passing --build-arg SERVICE=<name>

# --- Build stage ---
FROM golang:1.22-alpine AS builder

ARG SERVICE=apigateway

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/service ./cmd/${SERVICE}

# --- Runtime stage ---
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/service .
COPY configs/ ./configs/

EXPOSE 8080 9090

ENTRYPOINT ["./service"]
