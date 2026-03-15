#!/usr/bin/env bash
# Build all OpenClaw services.
set -euo pipefail

SERVICES=(apigateway agentmanager taskscheduler memory communication llmconnector auth monitoring)
BIN_DIR="bin"

mkdir -p "$BIN_DIR"

for svc in "${SERVICES[@]}"; do
    echo "Building $svc..."
    go build -o "$BIN_DIR/$svc" "./cmd/$svc"
done

echo "All services built successfully."
