#!/usr/bin/env bash
# Start development environment: infrastructure + a single service.
set -euo pipefail

SERVICE="${1:-apigateway}"

echo "Starting infrastructure..."
docker compose up -d

echo "Waiting for PostgreSQL..."
until docker compose exec -T postgres pg_isready -U openclaw > /dev/null 2>&1; do
    sleep 1
done

echo "Waiting for Redis..."
until docker compose exec -T redis redis-cli ping > /dev/null 2>&1; do
    sleep 1
done

echo "Infrastructure ready. Starting $SERVICE..."
go run "./cmd/$SERVICE"
